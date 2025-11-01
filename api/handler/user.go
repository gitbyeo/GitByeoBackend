package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/api/middleware"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/usecase/event"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"log"
)

func NewUserHandler(app fiber.Router, service user.UseCase, eventService event.UseCase) {
	app.Get("/", listUser(service))
	app.Get("/commit", commitLoad(service, eventService))

	private := app.Group("/private").Use(middleware.JwtMiddleware)

	private.Get("/:id", getUser(service))
	private.Delete("/:id", deleteUser(service))
}
func listUser(service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		users, err := service.List(ctx)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		userResponses := make([]presenter.User, len(users))
		for i, u := range users {
			userResponses[i] = *presenter.ToUserResponse(u)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   userResponses,
		})
	}
}
func getUser(service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		id := c.Locals("id").(entity.ID)
		u, err := service.Get(ctx, &id)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		userResponse := *presenter.ToUserResponse(u)
		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   userResponse,
			"error":  nil,
		})
	}
}
func deleteUser(service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		id := c.Locals("id").(entity.ID)
		err := service.Delete(ctx, &id)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"error":  nil,
		})
	}
}
func commitLoad(service user.UseCase, eventService event.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		users, _ := service.List(ctx)
		for _, u := range users {
			err := eventService.LoadFromGithub(ctx, u)
			if err != nil {
				log.Printf("Failed to load events: %v", err)
			}
		}

		err := eventService.SaveCommitDetail(ctx)
		if err != nil {
			log.Printf("Failed to save commit: %v", err)
		}

		return nil
	}
}
