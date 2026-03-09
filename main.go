package main

import (
    "log"
    "os"
    "time"

    "staj-case-study/db"
    "staj-case-study/routes"

    "github.com/gofiber/fiber/v2"
)

func main() {
    // load env defaults
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    mongoURI := os.Getenv("MONGO_URI")
    if mongoURI == "" {
        log.Fatal("MONGO_URI is required in environment")
    }

    // connect to MongoDB
    if err := db.Connect(mongoURI); err != nil {
        log.Fatalf("failed to connect db: %v", err)
    }

    app := fiber.New(fiber.Config{
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 10 * time.Second,
    })

    routes.Setup(app)

    log.Printf("server running on :%s", port)
    log.Fatal(app.Listen(":" + port))
}
