package handler

import (
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/api/dto"
	"github.com/janghanul090801/GitByeo/api/middleware"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/usecase/analysis"
	"github.com/janghanul090801/GitByeo/usecase/feedback"
)

func NewCommitHandler(app fiber.Router, analysisService analysis.UseCase, feedbackService feedback.UseCase) {
	private := app.Group("/private").Use(middleware.JwtMiddleware)
	private.Get("/", getMyCommits(analysisService))
	private.Post("/analysis/:id", postFeedback(feedbackService))
	private.Patch("/:id", setIsPublic(analysisService))

	app.Get("/user/:id", getCommits(analysisService))
	app.Get("/analysis/:id/feedback", getFeedbacks(feedbackService))
	app.Get("/analysis/:id", getCommitAnalysis(analysisService))
}

// @Summary 내 커밋 목록 조회
// @Description 내가 작성한 커밋 목록을 조회합니다.
// @Tags Commit
// @Security BearerAuth
// @Success 200 {array} presenter.Commit "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /commit/private/ [get]
func getMyCommits(analysisService analysis.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id := c.Locals("id").(entity.ID)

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

// @Summary 특정 사용자의 커밋 목록 조회
// @Description 특정 사용자가 작성한 커밋 목록을 조회합니다.
// @Tags Commit
// @Param id path string true "사용자 ID"
// @Success 200 {array} presenter.Commit "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /commit/user/{id} [get]
func getCommits(analysisService analysis.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := entity.StringToID(c.Params("id"))

		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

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

// @Summary 커밋 분석 결과 조회
// @Description 특정 커밋의 분석 결과를 조회합니다.
// @Tags Commit
// @Param id path string true "커밋 ID"
// @Success 200 {object} presenter.CommitAnalysis "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /commit/analysis/{id} [get]
func getCommitAnalysis(analysisService analysis.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := entity.StringToID(c.Params("id"))
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		commit, err := analysisService.Get(ctx, &id)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		files, err := analysisService.GetFilesByID(ctx, &id)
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

// @Summary 커밋 공개 여부 설정
// @Description 특정 커밋의 공개 여부를 설정합니다.
// @Tags Commit
// @Security BearerAuth
// @Param id path string true "커밋 ID"
// @Param body body dto.SetIsPublicRequest true "Request Body"
// @Success 200 {object} presenter.SuccessResponse "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 403 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /commit/private/{id} [patch]
func setIsPublic(analysisService analysis.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := entity.StringToID(c.Params("id"))
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		a, err := analysisService.Get(ctx, &id)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		userID := c.Locals("id").(entity.ID)

		if userID != a.Edges.User.ID {
			return infra_util.NewError(c, fiber.StatusForbidden, errors.New("user is not allowed"))
		}

		input := dto.SetIsPublicRequest{}
		err = c.BodyParser(&input)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		err = analysisService.SetIsPublic(ctx, &id, input.IsPublic)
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

// @Summary 피드백 목록 조회
// @Description 특정 커밋 분석에 대한 피드백 목록을 조회합니다.
// @Tags Commit
// @Param id path string true "커밋 분석 ID"
// @Success 200 {array} presenter.Feedback "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /commit/analysis/{id}/feedback [get]
func getFeedbacks(feedbackService feedback.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := entity.StringToID(c.Params("id"))
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		feedbacks, err := feedbackService.GetByAnalysisID(ctx, &id)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		feedbackResponses := make([]presenter.Feedback, len(feedbacks))
		for i, fb := range feedbacks {
			feedbackResponses[i] = *presenter.ToFeedbackResponse(fb)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   feedbackResponses,
			"error":  nil,
		})
	}
}

// @Summary 피드백 작성
// @Description 특정 커밋 분석에 대한 피드백을 작성합니다.
// @Tags Commit
// @Security BearerAuth
// @Param id path string true "커밋 분석 ID"
// @Param parentID query string false "부모 피드백 ID"
// @Param body body dto.CreateFeedbackRequest true "Request Body"
// @Success 201 {object} presenter.Feedback "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /commit/private/analysis/{id} [post]
func postFeedback(feedbackService feedback.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		analysisID, err := entity.StringToID(c.Params("id"))
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		var nilableParentID *entity.ID
		parentID := c.Query("parentID", "")
		if parentID == "" {
			nilableParentID = nil
		} else {
			tmp, err := entity.StringToID(parentID)
			if err != nil {
				return infra_util.NewError(c, fiber.StatusBadRequest, err)
			}
			nilableParentID = &tmp
		}

		input := dto.CreateFeedbackRequest{}
		err = c.BodyParser(&input)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		userID := c.Locals("id").(entity.ID)

		fb, err := feedbackService.Create(ctx, input.Content, input.Mention, nilableParentID, &userID, &analysisID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		fb, err = feedbackService.Get(ctx, &fb.ID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		feedbackResponse := presenter.ToFeedbackResponse(fb)
		return c.Status(fiber.StatusCreated).JSON(&fiber.Map{
			"status": "success",
			"data":   feedbackResponse,
			"error":  nil,
		})
	}
}
