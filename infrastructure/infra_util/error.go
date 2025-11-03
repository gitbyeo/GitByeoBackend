package infra_util

import "github.com/gofiber/fiber/v2"

func NewError(c *fiber.Ctx, status int, err error) error {
	return c.Status(status).JSON(&fiber.Map{
		"status": "error",
		"error":  err.Error(),
	})
}
