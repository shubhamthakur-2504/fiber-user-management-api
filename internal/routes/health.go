package routes

import (
    "github.com/gofiber/fiber/v3"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/handler"
)

// RegisterHealth registers the healthcheck endpoint on the given Fiber app.
func RegisterHealth(app *fiber.App) {
    app.Get("/health", handler.Health)
}
