package middleware

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func AdminMiddleware(c *fiber.Ctx) error {
	val := c.Locals("is_admin")
	fmt.Printf("DEBUG: is_admin value: %v, type: %T\n", val, val)

	isAdmin, ok := val.(bool)
	if !ok || !isAdmin {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "Forbidden: Admin access required",
		})
	}
	return c.Next()
}
