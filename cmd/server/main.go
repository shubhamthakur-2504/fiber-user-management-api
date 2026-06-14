package main

import (
    "log"
    "os"

    "github.com/gofiber/fiber/v3"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/routes"
)

func main() {
    app := fiber.New()

    // register routes
    routes.RegisterHealth(app)

    port := os.Getenv("PORT")
    if port == "" {
        port = "3000"
    }

    if err := app.Listen(":" + port); err != nil {
        log.Fatalf("failed to start server: %v", err)
    }
}
