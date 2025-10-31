package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/usecase/event"
	"github.com/janghanul090801/GitByeo/usecase/user"
)

func NewUserHandler(app fiber.Router, service user.UseCase, eventService event.UseCase) {
	app.Get("/", listUser(service))
	app.Get("/commit", commitLoad(eventService))
	app.Delete("/:id", deleteUser(service))
	app.Get("/:id", getUser(service, eventService))
}
func listUser(service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		users, err := service.List(ctx)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(&fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		userResponses := make([]presenter.User, len(users))
		for i, user := range users {
			userResponses[i] = *presenter.ToUserResponse(user)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   userResponses,
		})
	}
}
func getUser(service user.UseCase, eventService event.UseCase) fiber.Handler {
	return nil
}
func deleteUser(service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error { return nil }
}
func commitLoad(service event.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := service.SaveCommitDetail(c.Context())
		return c.JSON(err)
	}
}
