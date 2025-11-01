package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/usecase/analysis"
	"github.com/janghanul090801/GitByeo/usecase/user"
)

func NewCommitHandler(app fiber.Router, analysisService analysis.UseCase, userService user.UseCase) {
	app.Get("/", getMyCommits(analysisService, userService))
}

func getMyCommits(analysisService analysis.UseCase, userService user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		users, _ := userService.List(ctx)

		commits, err := analysisService.GetListByUserID(ctx, &users[0].ID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		return c.JSON(commits)
	}
}
