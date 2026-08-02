package handlers

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) HealthCheck(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.PingContext(ctx); err != nil {
		return c.Status(503).JSON(fiber.Map{
			"status":  "error",
			"message": "Database unreachable",
		})
	}

	return c.JSON(fiber.Map{
		"status":  "ok",
		"message": "AxleNote API is running",
	})
}
