package middleware

import (
    "time"

    "github.com/gofiber/fiber/v3"
    "github.com/google/uuid"
    "go.uber.org/zap"
)

// RequestLogger returns a middleware that injects X-Request-ID, logs request duration, and attaches the id to context locals.
func RequestLogger(log *zap.SugaredLogger) fiber.Handler {
    return func(c fiber.Ctx) error {
        reqID := uuid.New().String()
        c.Set("X-Request-ID", reqID)
        c.Locals("requestId", reqID)

        start := time.Now()
        err := c.Next()
        duration := time.Since(start)

        // try to get status code
        status := 0
        if resp := c.Response(); resp != nil {
            status = resp.StatusCode()
        }

        log.Infow("request",
            "method", c.Method(),
            "path", c.Path(),
            "status", status,
            "request_id", reqID,
            "duration_ms", duration.Milliseconds(),
        )

        return err
    }
}
