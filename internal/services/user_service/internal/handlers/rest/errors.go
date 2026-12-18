package rest

import (
	"github.com/gofiber/fiber/v2"
)

func errorJSON(c *fiber.Ctx, code int, msg string) error {
	return c.Status(code).JSON(fiber.Map{"error": msg})
}
