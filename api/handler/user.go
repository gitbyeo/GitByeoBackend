package handler

import (
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/api/middleware"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/usecase/analysis"
	"github.com/janghanul090801/GitByeo/usecase/event"
	"github.com/janghanul090801/GitByeo/usecase/farm"
	"github.com/janghanul090801/GitByeo/usecase/github"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"time"
)

func NewUserHandler(app fiber.Router, service user.UseCase, githubService github.UseCase, eventService event.UseCase, farmService farm.UseCase, analysisService analysis.UseCase) {
	private := app.Group("/private").Use(middleware.JwtMiddleware)
	private.Get("/me", getMe(service))
	private.Delete("/:id", deleteUser(service))

	app.Get("/", listUser(service))
	app.Get("/commit", commitLoad(service, githubService, farmService, analysisService))
	app.Get("/events", getEvents(eventService))
	app.Get("/:id", getUser(service))
}

// @Summary 사용자 정보 조회
// @Description 특정 사용자의 정보를 조회합니다.
// @Tags User
// @Security BearerAuth
// @Success 200 {object} presenter.SuccessResponse "Success"
// @Failure 403 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /users/private/me [get]
func getMe(service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		userID := c.Locals("id").(entity.ID)
		u, err := service.Get(ctx, &userID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		userResponse := presenter.ToUserResponse(u)
		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   userResponse,
			"error":  nil,
		})
	}
}

// @Summary 사용자 목록 조회
// @Description 모든 사용자 목록을 조회합니다.
// @Tags User
// @Success 200 {array} presenter.User "Success"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /users/ [get]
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

// @Summary 사용자 정보 조회
// @Description 특정 사용자의 정보를 조회합니다.
// @Tags User
// @Security ApiKeyAuth
// @Param id path string true "사용자 ID"
// @Success 200 {object} presenter.User "Success"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /users/{id} [get]
func getUser(service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		id, err := entity.StringToID(c.Params("id"))
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}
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

// @Summary 사용자 정보 삭제
// @Description 특정 사용자의 정보를 삭제합니다.
// @Tags User
// @Security BearerAuth
// @Param id path string true "사용자 ID"
// @Success 200 {object} presenter.SuccessResponse "Success"
// @Failure 403 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /users/private/{id} [delete]
func deleteUser(service user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		id := c.Locals("id").(entity.ID)

		userID, err := entity.StringToID(c.Params("id"))
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		if id != userID {
			return infra_util.NewError(c, fiber.StatusForbidden, errors.New("user is not allowed"))
		}

		err = service.Delete(ctx, &userID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"error":  nil,
		})
	}
}

// @Summary 커밋 로드
// @Description GitHub에서 커밋을 로드합니다.
// @Tags User
// @Success 200
// @Router /users/commit [get]
func commitLoad(service user.UseCase, githubService github.UseCase, farmService farm.UseCase, analysisService analysis.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		var score uint8
		now := time.Now()

		users, _ := service.List(ctx)
		for _, u := range users {

			err := githubService.SaveCommitDetail(ctx, &u.ID)
			if err != nil {
				return errors.New("Failed to save commit detail: " + err.Error())
			}

			f, err := farmService.GetByUserIDAndYearAndMonth(ctx, &u.ID, now.Year(), int8(now.Month()))
			if err != nil {
				return errors.New("Failed to get farm: " + err.Error())
			}
			score, err = analysisService.GetScore(ctx, &u.ID, now)
			_, err = farmService.UpdateDay(ctx, &f.ID, uint8(now.Day())-1, score)

		}

		return nil
	}
}

// @Summary 이벤트 목록 조회
// @Description 모든 이벤트 목록을 조회합니다.
// @Tags User
// @Success 200 {array} presenter.Event "Success"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /users/events [get]
func getEvents(service event.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		events, err := service.List(ctx)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		eventResponses := make([]presenter.Event, len(events))
		for i, e := range events {
			eventResponses[i] = *presenter.ToEventResponse(e)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   eventResponses,
			"error":  nil,
		})
	}
}
