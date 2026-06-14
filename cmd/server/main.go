package main

import (
    "log"

    "github.com/gofiber/fiber/v3"
    "github.com/shubhamthakur-2504/fiber-user-management-api/db"
    "github.com/shubhamthakur-2504/fiber-user-management-api/config"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/logger"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/middleware"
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

    // initialize logger (production config)
    l, err := logger.New()
    if err != nil {
        log.Fatalf("failed to initialize logger: %v", err)
    }
    defer func() {
        _ = l.Sync()
    }()

    // register routes
    routes.RegisterHealth(app)

    // middleware: request id + logging
    app.Use(middleware.RequestLogger(l))

    if err := routes.RegisterUsers(app, conn, l); err != nil {
        log.Fatalf("failed to register user routes: %v", err)
    }

    port := cfg.Port

    log.Printf("starting server on :%s", port)
    if err := app.Listen(":" + port); err != nil {
        log.Fatalf("failed to start server: %v", err)
    }
}
