package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/api/dto"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/usecase/community"
)

func NewCommunityHandler(app fiber.Router, service *community.Service) {
	app.Get("/", listRootCommunities(service))

	private := app.Group("/private")
	private.Post("/", createRootCommunity(service))
	private.Post("/:language", createSubCommunity(service))
	private.Post("/:language/:subject", createPost(service))
	private.Post("/:language/:subject/:postID", createComment(service))
	private.Post("/comment/:commentID/reply", createReply(service))

	app.Get("/:language/sub", listSubCommunities(service))
	app.Get("/:language/:subject", getPosts(service))
}

// @Summary List root communities
// @Description Get list of all root communities (languages)
// @Tags Community
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /community [get]
func listRootCommunities(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		communities, err := service.ListRootCommunities(ctx)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(presenter.NewError(err))
		}

		responses := make([]presenter.RootCommunity, len(communities))
		for i, community := range communities {
			responses[i] = presenter.ToRootCommunityResponse(community)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   responses,
			"error":  nil,
		})
	}
}

// @Summary List sub communities
// @Description Get list of sub communities by language
// @Tags Community
// @Param language path string true "Programming language"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 404 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /api/community/{language}/sub [get]
func listSubCommunities(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		language := c.Params("language")

		communities, err := service.ListSubCommunitiesByLanguage(ctx, language)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(presenter.NewError(err))
		}

		responses := make([]presenter.SubCommunity, len(communities))
		for i, community := range communities {
			responses[i] = presenter.ToSubCommunityResponse(community)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   responses,
			"error":  nil,
		})
	}
}

// @Summary Get posts
// @Description Get posts by language and subject. For root community posts, use language as subject parameter.
// @Tags Community
// @Param language path string true "Programming language"
// @Param subject path string true "Framework/Library or language for root community"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 404 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /api/community/{language}/{subject} [get]
func getPosts(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		language := c.Params("language")
		subject := c.Params("subject")

		var posts []*entity.Post
		var err error

		// If language == subject, get root community posts
		if language == subject {
			posts, err = service.GetPostsByRootCommunity(ctx, language)
		} else {
			posts, err = service.GetPostsBySubCommunity(ctx, language, subject)
		}

		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(presenter.NewError(err))
		}

		responses := make([]presenter.Post, len(posts))
		for i, post := range posts {
			responses[i] = presenter.ToPostResponse(post)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   responses,
			"error":  nil,
		})
	}
}

// @Summary Create root community
// @Description Create a new root community (language)
// @Tags Community
// @Accept json
// @Produce json
// @Param body body dto.CreateRootCommunityRequest true "Root community info"
// @Success 201 {object} presenter.RootCommunity "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /api/community/private [post]
func createRootCommunity(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		var req dto.CreateRootCommunityRequest

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Invalid request body"))
		}

		req.Language = strings.TrimSpace(req.Language)
		if req.Language == "" {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Language is required"))
		}

		if len(req.Language) > 50 {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Language must be 50 characters or less"))
		}

		community, err := service.CreateRootCommunity(ctx, req.Language)
		if err != nil {
			if err == entity.ErrInvalidEntity {
				return c.Status(fiber.StatusConflict).JSON(presenter.NewErrorMessage("이미 추가된 커뮤니티 이름입니다"))
			}
			return c.Status(fiber.StatusInternalServerError).JSON(presenter.NewError(err))
		}

		return c.Status(fiber.StatusCreated).JSON(&fiber.Map{
			"status": "success",
			"data":   presenter.ToRootCommunityResponse(community),
			"error":  nil,
		})
	}
}

// @Summary Create sub community
// @Description Create a new sub community (framework/library)
// @Tags Community
// @Accept json
// @Produce json
// @Param language path string true "Programming language"
// @Param body body dto.CreateSubCommunityRequest true "Sub community info"
// @Success 201 {object} presenter.SubCommunity "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 404 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /api/community/private/{language} [post]
func createSubCommunity(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		language := c.Params("language")
		var req dto.CreateSubCommunityRequest

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Invalid request body"))
		}

		req.Subject = strings.TrimSpace(req.Subject)
		if req.Subject == "" {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Subject is required"))
		}

		if len(req.Subject) > 100 {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Subject must be 100 characters or less"))
		}

		community, err := service.CreateSubCommunity(ctx, language, req.Subject)
		if err != nil {
			if err == entity.ErrInvalidEntity {
				return c.Status(fiber.StatusConflict).JSON(presenter.NewErrorMessage("이미 추가된 커뮤니티 이름입니다"))
			}
			if err == entity.ErrNotFound {
				return c.Status(fiber.StatusNotFound).JSON(presenter.NewErrorMessage("Language not found"))
			}
			return c.Status(fiber.StatusInternalServerError).JSON(presenter.NewError(err))
		}

		return c.Status(fiber.StatusCreated).JSON(&fiber.Map{
			"status": "success",
			"data":   presenter.ToSubCommunityResponse(community),
			"error":  nil,
		})
	}
}

// @Summary Create post
// @Description Create a new post in a community
// @Tags Community
// @Accept json
// @Produce json
// @Param language path string true "Programming language"
// @Param subject path string true "Framework/Library or language for root community"
// @Param body body dto.CreatePostRequest true "Post content"
// @Success 201 {object} presenter.Post "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 404 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /api/community/private/{language}/{subject} [post]
func createPost(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		language := c.Params("language")
		subject := c.Params("subject")
		var req dto.CreatePostRequest

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Invalid request body"))
		}

		req.Content = strings.TrimSpace(req.Content)
		if req.Content == "" {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Content is required"))
		}

		if len(req.Content) > 10000 {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Content must be 10000 characters or less"))
		}

		// TODO: Get user ID from auth context
		// For now, using a dummy UUID - this should be replaced with actual auth
		authorID := uuid.New()

		var post *entity.Post
		var err error

		// If language == subject, create post in root community
		if language == subject {
			post, err = service.CreatePostInRootCommunity(ctx, language, req.Content, authorID)
		} else {
			post, err = service.CreatePostInSubCommunity(ctx, language, subject, req.Content, authorID)
		}

		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(presenter.NewError(err))
		}

		return c.Status(fiber.StatusCreated).JSON(&fiber.Map{
			"status": "success",
			"data":   presenter.ToPostResponse(post),
			"error":  nil,
		})
	}
}

// @Summary Create comment
// @Description Create a new comment on a post
// @Tags Community
// @Accept json
// @Produce json
// @Param language path string true "Programming language"
// @Param subject path string true "Framework/Library"
// @Param postID path string true "Post ID"
// @Param body body dto.CreateCommentRequest true "Comment content"
// @Success 201 {object} presenter.Comment "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 404 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /api/community/private/{language}/{subject}/{postID} [post]
func createComment(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		postIDStr := c.Params("postID")
		var req dto.CreateCommentRequest

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Invalid request body"))
		}

		req.Content = strings.TrimSpace(req.Content)
		if req.Content == "" {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Content is required"))
		}

		if len(req.Content) > 2000 {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Comment must be 2000 characters or less"))
		}

		postID, err := uuid.Parse(postIDStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Invalid post ID"))
		}

		// TODO: Get user ID from auth context
		authorID := uuid.New()

		comment, err := service.CreateComment(ctx, postID, req.Content, authorID)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(presenter.NewError(err))
		}

		return c.Status(fiber.StatusCreated).JSON(&fiber.Map{
			"status": "success",
			"data":   presenter.ToCommentResponse(comment),
			"error":  nil,
		})
	}
}

// @Summary Create reply
// @Description Create a reply to a comment
// @Tags Community
// @Accept json
// @Produce json
// @Param commentID path string true "Comment ID"
// @Param body body dto.CreateReplyRequest true "Reply content"
// @Success 201 {object} presenter.Comment "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 404 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /api/community/private/comment/{commentID}/reply [post]
func createReply(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		commentIDStr := c.Params("commentID")
		var req dto.CreateReplyRequest

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Invalid request body"))
		}

		req.Content = strings.TrimSpace(req.Content)
		if req.Content == "" {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Content is required"))
		}

		if len(req.Content) > 2000 {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Reply must be 2000 characters or less"))
		}

		commentID, err := uuid.Parse(commentIDStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Invalid comment ID"))
		}

		// TODO: Get user ID from auth context
		authorID := uuid.New()

		reply, err := service.CreateReply(ctx, commentID, req.Content, authorID)
		if err != nil {
			if err == entity.ErrNotFound {
				return c.Status(fiber.StatusNotFound).JSON(presenter.NewErrorMessage("Comment not found"))
			}
			if err == entity.ErrInvalidEntity {
				return c.Status(fiber.StatusBadRequest).JSON(presenter.NewErrorMessage("Cannot reply to a reply. Only top-level comments can be replied to"))
			}
			return c.Status(fiber.StatusInternalServerError).JSON(presenter.NewError(err))
		}

		return c.Status(fiber.StatusCreated).JSON(&fiber.Map{
			"status": "success",
			"data":   presenter.ToCommentResponse(reply),
			"error":  nil,
		})
	}
}
