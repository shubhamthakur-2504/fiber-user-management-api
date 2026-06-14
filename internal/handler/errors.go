package handler

import (
    "errors"

    "github.com/gofiber/fiber/v3"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/models"
    "go.uber.org/zap"
)

// HandleError inspects domain errors using errors.Is and sends uniform HTTP responses
func HandleError(c fiber.Ctx, log *zap.SugaredLogger, err error) error {
    if err == nil {
        return nil
    }
    // include request id from locals if present
    reqID, _ := c.Locals("requestId").(string)

    switch {
    case errors.Is(err, models.ErrNotFound):
        log.Warnw("Resource target missing", "error", err, "request_id", reqID)
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "The requested user record could not be found",
            "request_id": reqID,
        })

    case errors.Is(err, models.ErrInvalidInput):
        log.Warnw("Validation barrier triggered", "error", err, "request_id", reqID)
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": err.Error(),
            "request_id": reqID,
        })

    case errors.Is(err, models.ErrAlreadyExists):
        log.Warnw("Conflict", "error", err, "request_id", reqID)
        return c.Status(fiber.StatusConflict).JSON(fiber.Map{
            "error": "A user record with those parameters already exists",
            "request_id": reqID,
        })

    default:
        log.Errorw("Internal system error caught in transport layer", "error", err, "request_id", reqID)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Internal server error. Please try again later.",
            "request_id": reqID,
        })
    }
}
