package handler

import (
	"context"
	"github.com/gofiber/fiber/v2"
)

func NewAuthHandler(app fiber.Router, ctx context.Context) {
	app.Get("/github/app/callback", func(c *fiber.Ctx) error { return nil })
	app.Get("/github/oauth/callback", func(c *fiber.Ctx) error { return nil })
}
