package handlers

import (
	"context"
	"net/http"
	"time"

	"staj-case-study/db"
	"staj-case-study/models"
	"staj-case-study/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type registerReq struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Register(c *fiber.Ctx) error {
	var req registerReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "username, email and password are required"})
	}

	users := db.Database.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// check existing email
	count, _ := users.CountDocuments(ctx, bson.M{"email": req.Email})
	if count > 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "email already registered"})
	}

	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to hash"})
	}

	u := models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashed,
		CreatedAt:    time.Now(),
	}

	res, err := users.InsertOne(ctx, u)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create user"})
	}

	id := res.InsertedID.(primitive.ObjectID).Hex()
	token, _ := utils.GenerateToken(id)

	return c.Status(http.StatusCreated).JSON(fiber.Map{"id": id, "token": token})
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Login(c *fiber.Ctx) error {
	var req loginReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}

	users := db.Database.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var u models.User
	err := users.FindOne(ctx, bson.M{"email": req.Email}).Decode(&u)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}

	if err := utils.CheckPassword(u.PasswordHash, req.Password); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}

	token, _ := utils.GenerateToken(u.ID.Hex())
	// hide password hash in response
	u.PasswordHash = ""
	return c.JSON(fiber.Map{"token": token, "user": u})
}

func Me(c *fiber.Ctx) error {
	idstr := c.Locals("userID").(string)
	id, err := primitive.ObjectIDFromHex(idstr)
	if err != nil {
		return c.SendStatus(http.StatusUnauthorized)
	}

	users := db.Database.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var u models.User
	if err := users.FindOne(ctx, bson.M{"_id": id}).Decode(&u); err != nil {
		return c.SendStatus(http.StatusNotFound)
	}
	u.PasswordHash = ""
	return c.JSON(u)
}
