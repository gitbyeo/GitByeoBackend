package handler

import (
	"context"

	"github.com/janghanul090801/GitByeo/usecase/user"

	"github.com/gofiber/fiber/v2"
)

func NewUserHandler(app fiber.Router, ctx context.Context, service user.UseCase) {
	app.Get("/", listUser(ctx, service))
	app.Post("/", createUser(ctx, service))
	app.Put("/:id", updateUser(ctx, service))
	app.Delete("/:id", deleteUser(ctx, service))
	app.Get("/:id", getUser(ctx, service))
}

func createUser(ctx context.Context, service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return nil
	}
}
func listUser(ctx context.Context, service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		users, err := service.ListUsers(ctx)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(&fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   users,
		})
	}
}
func getUser(ctx context.Context, service user.UseCase) fiber.Handler    { return nil }
func updateUser(ctx context.Context, service user.UseCase) fiber.Handler { return nil }
func deleteUser(ctx context.Context, service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error { return nil }
}
