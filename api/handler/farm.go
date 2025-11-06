package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/api/middleware"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/usecase/farm"
	"strconv"
)

func NewFarmHandler(app fiber.Router, farmService farm.UseCase) {

	private := app.Group("/private").Use(middleware.JwtMiddleware)
	private.Get("/:year", getMyFarm(farmService))

	app.Get("/:id/:year", getFarm(farmService))
}

// @Summary 내 텃밭 조회
// @Description 내 텃밭 정보를 조회합니다.
// @Tags Farm
// @Security ApiKeyAuth
// @Param year path int true "연도"
// @Success 200 {array} presenter.Farm "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /farms/private/{year} [get]
func getMyFarm(farmService farm.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		year := c.Params("year")
		yearInt, err := strconv.Atoi(year)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		userID := c.Locals("id").(entity.ID)

		farms, err := farmService.GetListByUserIDAndYear(ctx, &userID, yearInt)

		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		farmResponses := make([]presenter.Farm, len(farms))
		for i, f := range farms {
			farmResponses[i] = *presenter.ToFarmResponse(f)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   farmResponses,
			"error":  nil,
		})
	}
}

// @Summary 사용자 텃밭 조회
// @Description 특정 사용자의 텃밭 정보를 조회합니다.
// @Tags Farm
// @Param id path string true "사용자 ID"
// @Param year path int true "연도"
// @Success 200 {array} presenter.Farm "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /farms/{id}/{year} [get]
func getFarm(farmService farm.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		year := c.Params("year")
		yearInt, err := strconv.Atoi(year)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		userID, err := entity.StringToID(c.Params("id"))
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		farms, err := farmService.GetListByUserIDAndYear(ctx, &userID, yearInt)

		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		farmResponses := make([]presenter.Farm, len(farms))
		for i, f := range farms {
			farmResponses[i] = *presenter.ToFarmResponse(f)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   farmResponses,
			"error":  nil,
		})
	}
}
