package routes

import (
    "database/sql"

    "github.com/gofiber/fiber/v3"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/handler"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/repository"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/service"
    "go.uber.org/zap"
)

// RegisterUsers registers CRUD user routes and wires service dependencies.
// The caller must provide an initialized sugared logger.
func RegisterUsers(app *fiber.App, db *sql.DB, sugar *zap.SugaredLogger) error {
    repo := repository.NewUserRepository(db)
    svc := service.NewUserService(repo, sugar)
    h := handler.NewUserHandler(svc, sugar)

    api := app.Group("/users")
    api.Post("/", h.Create)
    api.Get("/", h.List)
    api.Get("/:id", h.GetByID)
    api.Put("/:id", h.Update)
    api.Delete("/:id", h.Delete)

    return nil
}
