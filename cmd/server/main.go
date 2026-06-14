package main

import (
    "log"

    "github.com/gofiber/fiber/v3"
    "github.com/shubhamthakur-2504/fiber-user-management-api/db"
    "github.com/shubhamthakur-2504/fiber-user-management-api/config"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/routes"
)

func main() {
    // load configuration (loads .env)
    cfg, _ := config.Load()

    app := fiber.New()

    // initialize database
    conn, err := db.Connect()
    if err != nil {
        log.Fatalf("failed to connect to db: %v", err)
    }
    log.Println("database connected")
    defer func() {
        conn.Close()
        log.Println("database connection closed")
    }()

    // register routes
    routes.RegisterHealth(app)

    port := cfg.Port

    log.Printf("starting server on :%s", port)
    if err := app.Listen(":" + port); err != nil {
        log.Fatalf("failed to start server: %v", err)
    }
}
