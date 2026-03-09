package routes


import (
    "staj-case-study/handlers"
    "staj-case-study/middlewares"

    "github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
    api := app.Group("/api")

    api.Post("/register", handlers.Register)
    api.Post("/login", handlers.Login)

    auth := api.Group("/", middlewares.RequireAuth)
    auth.Get("/me", handlers.Me)

    // events
    auth.Post("/events", handlers.CreateEvent)
    auth.Get("/events/:id", handlers.GetEvent)
    auth.Put("/events/:id", handlers.UpdateEvent)
    auth.Delete("/events/:id", handlers.DeleteEvent)
    auth.Post("/events/:id/join", handlers.JoinEvent)
    auth.Post("/events/:id/leave", handlers.LeaveEvent)
    auth.Get("/my-events", handlers.MyEvents)
}
