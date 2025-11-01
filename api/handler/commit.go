package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/api/dto"
	"github.com/janghanul090801/GitByeo/api/middleware"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/usecase/analysis"
	"github.com/janghanul090801/GitByeo/usecase/user"
)

func NewCommitHandler(app fiber.Router, analysisService analysis.UseCase, userService user.UseCase) {
	app.Get("/user/:id", getCommits(analysisService))
	app.Get("/:id", getCommitAnalysis(analysisService))

	private := app.Group("/private").Use(middleware.JwtMiddleware)
	private.Get("/", getMyCommits(analysisService))
	private.Patch("/:id", setIsPublic(analysisService))
}

func getMyCommits(analysisService analysis.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id := c.Locals("id").(uuid.UUID)

		commits, err := analysisService.GetListByUserID(ctx, &id)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		commitResponses := make([]presenter.Commit, len(commits))
		for i, commit := range commits {
			commitResponses[i] = *presenter.ToCommitResponse(commit)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   commitResponses,
			"error":  nil,
		})
	}
}
func getCommits(analysisService analysis.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id := c.Params("id")

		uuidID, err := uuid.Parse(id)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		commits, err := analysisService.GetListByUserID(ctx, &uuidID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		commitResponses := make([]presenter.Commit, len(commits))
		for i, commit := range commits {
			commitResponses[i] = *presenter.ToCommitResponse(commit)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   commitResponses,
			"error":  nil,
		})
	}
}
func getCommitAnalysis(analysisService analysis.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		id := c.Params("id")
		uuidID, err := uuid.Parse(id)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		commit, err := analysisService.Get(ctx, &uuidID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		files, err := analysisService.GetFilesByID(ctx, &uuidID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		fileResponses := make([]presenter.CommitFile, len(files))
		for i, file := range files {
			fileResponses[i] = *presenter.ToCommitFile(file)
		}

		analysisResponse := presenter.ToCommitAnalysis(commit, fileResponses)
		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   analysisResponse,
			"error":  nil,
		})
	}
}
func setIsPublic(analysisService analysis.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id := c.Params("id")
		uuidID, err := uuid.Parse(id)

		input := dto.SetIsPublicRequest{}
		err = c.BodyParser(&input)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		err = analysisService.SetIsPublic(ctx, &uuidID, input.IsPublic)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   nil,
			"error":  nil,
		})
	}
}
