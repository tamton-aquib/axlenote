package handlers

import (
	"os"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) GetConfig(c *fiber.Ctx) error {
	currency := os.Getenv("APP_CURRENCY")
	if currency == "" {
		currency = "₹"
	}

	unit := os.Getenv("METRICS_UNIT")
	if unit == "" {
		unit = "km"
	}

	return c.JSON(fiber.Map{
		"currency":      currency,
		"metrics_unit":  unit,
		"auth_enabled":  isAuthEnabled(),
	})
}
