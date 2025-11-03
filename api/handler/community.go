package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/usecase/rootcommunity"
)

func NewCommunityHandler(app fiber.Router, service rootcommunity.UseCase) {
	app.Get("/", getList(service))
}

// @Summary 루트 커뮤니티 목록 조회
// @Description 루트 커뮤니티 목록을 조회합니다.
// @Tags Community
// @Success 200 {array} presenter.RootCommunity "Success"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /community/ [get]
func getList(service rootcommunity.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		list, err := service.List(ctx)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		rootCommunities := make([]presenter.RootCommunity, len(list))
		for i := range list {
			rootCommunities[i] = *presenter.ToRootCommunityResponse(list[i])
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   rootCommunities,
			"error":  nil,
		})
	}
}
