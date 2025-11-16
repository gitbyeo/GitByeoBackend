package handler

import (
	"errors"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/api/dto"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/usecase/community"
)

func NewCommunityHandler(app fiber.Router, service *community.Service, userService user.UseCase) {

	private := app.Group("/private")
	private.Post("/", createRootCommunity(service))
	private.Post("/w/:id", selectComment(service, userService))
	private.Post("/:language", createSubCommunity(service))
	private.Post("/:language/:subject", createPost(service))
	private.Post("/:language/:subject/:postID", createComment(service))
	private.Post("/comment/:commentID/reply", createReply(service))

	app.Get("/", listRootCommunities(service))
	app.Get("/:language/sub", listSubCommunities(service))
	app.Get("/:language/:subject", getPosts(service))
}

// @Summary Select Comment
// @Description Select own post's comment
// @Tags Community
// @Param id path string true "Comment ID"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 404 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /community/private/w/{id} [post]
func selectComment(service *community.Service, userService user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		userID := c.Locals("id").(entity.ID)

		commentID, err := entity.StringToID(c.Params("commentID"))
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		comm, err := service.GetComment(ctx, &commentID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		postAuthor := comm.Edges.Post.Edges.Author
		if postAuthor.ID != userID {
			return infra_util.NewError(c, fiber.StatusForbidden, errors.New("not author"))
		}

		comm, err = service.SetIsSelectedToTrue(ctx, &commentID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		u := comm.Edges.Author
		u.Rice++
		_, err = userService.Update(ctx, &entity.User{User: *u})
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		currentUser, err := userService.Get(ctx, &userID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		currentUser.Rice--
		_, err = userService.Update(ctx, currentUser)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		return c.Status(fiber.StatusOK).JSON(&fiber.Map{
			"status": "success",
			"data":   comm,
			"error":  nil,
		})
	}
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
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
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
// @Router /community/{language}/sub [get]
func listSubCommunities(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		language := c.Params("language")

		communities, err := service.ListSubCommunitiesByLanguage(ctx, language)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusNotFound, err)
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
// @Router /community/{language}/{subject} [get]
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
			return infra_util.NewError(c, fiber.StatusNotFound, err)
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
// @Router /community/private [post]
func createRootCommunity(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		var req dto.CreateRootCommunityRequest

		if err := c.BodyParser(&req); err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		req.Language = strings.TrimSpace(req.Language)
		if req.Language == "" {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("language is required"))
		}

		if len(req.Language) > 50 {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("language must be 50 characters or less"))
		}

		community, err := service.CreateRootCommunity(ctx, req.Language)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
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
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("invalid request body"))
		}

		req.Subject = strings.TrimSpace(req.Subject)
		if req.Subject == "" {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("subject is required"))
		}

		if len(req.Subject) > 100 {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("subject must be 100 characters or less"))
		}

		community, err := service.CreateSubCommunity(ctx, language, req.Subject)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusNotFound, err)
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
// @Router /community/private/{language}/{subject} [post]
func createPost(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		language := c.Params("language")
		subject := c.Params("subject")
		var req dto.CreatePostRequest

		if err := c.BodyParser(&req); err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("invalid request body"))
		}

		req.Content = strings.TrimSpace(req.Content)
		if req.Content == "" {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("content is required"))
		}

		if len(req.Content) > 10000 {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("content must be 10000 characters or less"))
		}

		authorID := c.Locals("id").(entity.ID)

		var post *entity.Post
		var err error

		// If language == subject, create post in root community
		if language == subject {
			post, err = service.CreatePostInRootCommunity(ctx, language, req.Content, authorID)
		} else {
			post, err = service.CreatePostInSubCommunity(ctx, language, subject, req.Content, authorID)
		}

		if err != nil {
			return infra_util.NewError(c, fiber.StatusNotFound, err)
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
// @Router /community/private/{language}/{subject}/{postID} [post]
func createComment(service *community.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		postIDStr := c.Params("postID")
		var req dto.CreateCommentRequest

		if err := c.BodyParser(&req); err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("invalid request body"))
		}

		req.Content = strings.TrimSpace(req.Content)
		if req.Content == "" {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("content is required"))
		}

		if len(req.Content) > 2000 {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("content must be 2000 characters or less"))
		}

		postID, err := uuid.Parse(postIDStr)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		authorID := c.Locals("id").(entity.ID)

		comment, err := service.CreateComment(ctx, &postID, req.Content, authorID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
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
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("invalid request body"))
		}

		req.Content = strings.TrimSpace(req.Content)
		if req.Content == "" {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("content is required"))
		}

		if len(req.Content) > 2000 {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("content must be 2000 characters or less"))
		}

		commentID, err := uuid.Parse(commentIDStr)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusBadRequest, err)
		}

		// TODO: Get user ID from auth context
		authorID := uuid.New()

		reply, err := service.CreateReply(ctx, commentID, req.Content, authorID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		return c.Status(fiber.StatusCreated).JSON(&fiber.Map{
			"status": "success",
			"data":   presenter.ToCommentResponse(reply),
			"error":  nil,
		})
	}
}
