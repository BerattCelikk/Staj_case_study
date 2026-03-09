package handlers

import (
	"context"
	"net/http"
	"time"

	"staj-case-study/db"
	"staj-case-study/models"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type createEventReq struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	Date        time.Time `json:"date"`
	Capacity    int       `json:"capacity"`
}

func CreateEvent(c *fiber.Ctx) error {
	var req createEventReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}

	if req.Title == "" || req.Capacity <= 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "title and positive capacity required"})
	}

	if req.Date.Before(time.Now()) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "event date must be in the future"})
	}

	userID := c.Locals("userID").(string)
	uid, _ := primitive.ObjectIDFromHex(userID)

	ev := models.Event{
		Title:        req.Title,
		Description:  req.Description,
		Location:     req.Location,
		Date:         req.Date,
		Capacity:     req.Capacity,
		CreatorID:    uid,
		Participants: []primitive.ObjectID{},
		CreatedAt:    time.Now(),
	}

	coll := db.Database.Collection("events")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := coll.InsertOne(ctx, ev)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create event"})
	}

	id := res.InsertedID.(primitive.ObjectID).Hex()
	return c.Status(http.StatusCreated).JSON(fiber.Map{"id": id})
}

func GetEvent(c *fiber.Ctx) error {
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	coll := db.Database.Collection("events")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var ev models.Event
	if err := coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&ev); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(ev)
}

type updateEventReq struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Location    *string    `json:"location"`
	Date        *time.Time `json:"date"`
	Capacity    *int       `json:"capacity"`
}

func UpdateEvent(c *fiber.Ctx) error {
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	var req updateEventReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}

	coll := db.Database.Collection("events")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var ev models.Event
	if err := coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&ev); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	}

	userID := c.Locals("userID").(string)
	if ev.CreatorID.Hex() != userID {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "only creator can modify"})
	}

	update := bson.M{}
	if req.Title != nil {
		update["title"] = *req.Title
	}
	if req.Description != nil {
		update["description"] = *req.Description
	}
	if req.Location != nil {
		update["location"] = *req.Location
	}
	if req.Date != nil {
		if req.Date.Before(time.Now()) {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "event date must be future"})
		}
		update["date"] = *req.Date
	}
	if req.Capacity != nil {
		if *req.Capacity < len(ev.Participants) {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "capacity less than current participants"})
		}
		update["capacity"] = *req.Capacity
	}

	if len(update) == 0 {
		return c.SendStatus(http.StatusBadRequest)
	}

	_, err = coll.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$set": update})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "update failed"})
	}
	return c.SendStatus(http.StatusOK)
}

func DeleteEvent(c *fiber.Ctx) error {
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	coll := db.Database.Collection("events")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var ev models.Event
	if err := coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&ev); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	}

	userID := c.Locals("userID").(string)
	if ev.CreatorID.Hex() != userID {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "only creator can delete"})
	}

	_, err = coll.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "delete failed"})
	}
	return c.SendStatus(http.StatusNoContent)
}

func JoinEvent(c *fiber.Ctx) error {
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	userID := c.Locals("userID").(string)
	uid, _ := primitive.ObjectIDFromHex(userID)

	coll := db.Database.Collection("events")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var ev models.Event
	if err := coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&ev); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	}

	// already participant?
	for _, p := range ev.Participants {
		if p == uid {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "already joined"})
		}
	}

	if len(ev.Participants) >= ev.Capacity {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "capacity full"})
	}

	_, err = coll.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$push": bson.M{"participants": uid}})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to join"})
	}
	return c.SendStatus(http.StatusOK)
}

func LeaveEvent(c *fiber.Ctx) error {
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	userID := c.Locals("userID").(string)
	uid, _ := primitive.ObjectIDFromHex(userID)

	coll := db.Database.Collection("events")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = coll.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$pull": bson.M{"participants": uid}})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to leave"})
	}
	return c.SendStatus(http.StatusOK)
}

func MyEvents(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	uid, _ := primitive.ObjectIDFromHex(userID)

	coll := db.Database.Collection("events")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// events created by user
	createdCur, err := coll.Find(ctx, bson.M{"creator_id": uid})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to query"})
	}
	var created []models.Event
	if err := createdCur.All(ctx, &created); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to decode"})
	}

	// events joined by user
	joinedCur, err := coll.Find(ctx, bson.M{"participants": uid})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to query"})
	}
	var joined []models.Event
	if err := joinedCur.All(ctx, &joined); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to decode"})
	}

	return c.JSON(fiber.Map{"created": created, "joined": joined})
}
