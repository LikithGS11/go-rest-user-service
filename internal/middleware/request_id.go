package middleware

import (
	"github.com/example/user-api/internal/logger"
	"github.com/google/uuid"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

const RequestIDHeader = "X-Request-ID"

func RequestID(c *fiber.Ctx) error {
	id := c.Get(RequestIDHeader)
	if id == "" {
		id = uuid.New().String()
	}
	c.Set(RequestIDHeader, id)
	c.Locals("requestID", id)
	return c.Next()
}

func Logger(c *fiber.Ctx) error {
	start := c.Context().Time()
	
	requestID := c.Get(RequestIDHeader)
	l := logger.Logger().With(
		zap.String("request_id", requestID),
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
	)

	l.Info("request started",
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
	)

	err := c.Next()

	duration := c.Context().Time().Sub(start)
	
	l.Info("request completed",
		zap.Int("status", c.Response().StatusCode()),
		zap.String("duration_ms", duration.String()),
	)

	return err
}
