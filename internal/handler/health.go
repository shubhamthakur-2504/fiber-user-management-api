package handler

import "github.com/gofiber/fiber/v3"

// Health returns a simple JSON health status.
func Health(c fiber.Ctx) error {
    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "status": "ok",
    })
}
