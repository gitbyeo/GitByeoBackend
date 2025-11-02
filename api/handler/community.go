package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/usecase/community"
)

// NewCommunityHandler creates and registers community routes
func NewCommunityHandler(app fiber.Router, service community.UseCase) {
	// RootCommunity (Language) routes - READ ONLY for users
	app.Get("/languages", listRootCommunities(service))
	app.Get("/languages/:id", getRootCommunity(service))
	// Note: Language creation/deletion should be done by admins only
	// Use database seeding or migration for initial languages

	// SubCommunity (Framework/Library) routes - Only accessible through language
	// Users can create/update/delete subcommunities under a language
	app.Post("/languages/:rootId/subjects", createSubCommunity(service))
	app.Put("/languages/:rootId/subjects/:id", updateSubCommunity(service))
	app.Delete("/languages/:rootId/subjects/:id", deleteSubCommunity(service))
	// Note: GET operations for subcommunities are done through language endpoints

	// Post routes - Only accessible through subcommunity (via language)
	app.Get("/languages/:rootId/subjects/:subjectId/posts", listPostsBySubCommunity(service))
	app.Post("/languages/:rootId/subjects/:subjectId/posts", createPost(service))
	app.Get("/posts/:id", getPost(service))
	app.Put("/posts/:id", updatePost(service))
	app.Delete("/posts/:id", deletePost(service))
}

// RootCommunity handlers
func listRootCommunities(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		communities, err := service.ListRootCommunities(ctx)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		responses := make([]presenter.RootCommunityResponse, len(communities))
		for i, rc := range communities {
			responses[i] = presenter.ToRootCommunityResponse(rc)
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "success",
			"data":   responses,
		})
	}
}

func getRootCommunity(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid ID",
			})
		}

		rc, err := service.GetRootCommunity(ctx, id)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status": "error",
				"error":  "Root community not found",
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "success",
			"data":   presenter.ToRootCommunityResponse(rc),
		})
	}
}

// SubCommunity handlers
func createSubCommunity(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		rootId, err := strconv.Atoi(c.Params("rootId"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid root community ID",
			})
		}

		type request struct {
			Subject string `json:"subject"`
		}

		var req request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid request body",
			})
		}

		if req.Subject == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Subject is required",
			})
		}

		sc, err := service.CreateSubCommunity(ctx, rootId, req.Subject)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"status": "success",
			"data":   presenter.ToSubCommunityResponse(sc),
		})
	}
}

func updateSubCommunity(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid ID",
			})
		}

		type request struct {
			Subject string `json:"subject"`
		}

		var req request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid request body",
			})
		}

		if req.Subject == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Subject is required",
			})
		}

		sc, err := service.UpdateSubCommunity(ctx, id, req.Subject)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "success",
			"data":   presenter.ToSubCommunityResponse(sc),
		})
	}
}

func deleteSubCommunity(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid ID",
			})
		}

		if err := service.DeleteSubCommunity(ctx, id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "success",
			"message": "Sub community deleted successfully",
		})
	}
}

// Post handlers
func listPostsBySubCommunity(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		// Validate rootId exists
		rootId, err := strconv.Atoi(c.Params("rootId"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid root community ID",
			})
		}

		subjectId, err := strconv.Atoi(c.Params("subjectId"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid subject ID",
			})
		}

		// Verify that the subcommunity belongs to the root community
		sc, err := service.GetSubCommunity(ctx, subjectId)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status": "error",
				"error":  "Subcommunity not found",
			})
		}

		if sc.Edges.RootCommunity == nil || sc.Edges.RootCommunity.ID != rootId {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Subcommunity does not belong to the specified language",
			})
		}

		limit := c.QueryInt("limit", 20)
		offset := c.QueryInt("offset", 0)

		posts, err := service.ListPostsBySubCommunity(ctx, subjectId, limit, offset)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		responses := make([]presenter.PostListResponse, len(posts))
		for i, p := range posts {
			responses[i] = presenter.ToPostListResponse(p)
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "success",
			"data":   responses,
		})
	}
}

func createPost(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		// Validate rootId exists
		rootId, err := strconv.Atoi(c.Params("rootId"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid root community ID",
			})
		}

		subjectId, err := strconv.Atoi(c.Params("subjectId"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid subject ID",
			})
		}

		// Verify that the subcommunity belongs to the root community
		sc, err := service.GetSubCommunity(ctx, subjectId)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status": "error",
				"error":  "Subcommunity not found",
			})
		}

		if sc.Edges.RootCommunity == nil || sc.Edges.RootCommunity.ID != rootId {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Subcommunity does not belong to the specified language",
			})
		}

		type request struct {
			Name     string `json:"name"`
			Context  string `json:"context"`
			AuthorID string `json:"author_id"`
		}

		var req request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid request body",
			})
		}

		if req.Name == "" || req.Context == "" || req.AuthorID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Name, context, and author_id are required",
			})
		}

		authorUUID, err := uuid.Parse(req.AuthorID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid author ID format",
			})
		}

		post, err := service.CreatePost(ctx, authorUUID, subjectId, req.Name, req.Context)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"status": "success",
			"data":   presenter.ToPostResponse(post),
		})
	}
}

func getPost(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid ID",
			})
		}

		post, err := service.GetPost(ctx, id)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status": "error",
				"error":  "Post not found",
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "success",
			"data":   presenter.ToPostResponse(post),
		})
	}
}

func updatePost(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid ID",
			})
		}

		type request struct {
			Name     string `json:"name"`
			Context  string `json:"context"`
			AuthorID string `json:"author_id"`
		}

		var req request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid request body",
			})
		}

		if req.Name == "" || req.Context == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Name and context are required",
			})
		}

		if req.AuthorID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Author ID is required for authorization",
			})
		}

		// Get existing post to check ownership
		existingPost, err := service.GetPost(ctx, id)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status": "error",
				"error":  "Post not found",
			})
		}

		// Verify author
		requestAuthorID, err := uuid.Parse(req.AuthorID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid author ID format",
			})
		}

		if existingPost.Edges.Author == nil || existingPost.Edges.Author.ID != requestAuthorID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"status": "error",
				"error":  "You are not authorized to update this post",
			})
		}

		post, err := service.UpdatePost(ctx, id, req.Name, req.Context)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "success",
			"data":   presenter.ToPostResponse(post),
		})
	}
}

func deletePost(service community.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid ID",
			})
		}

		type request struct {
			AuthorID string `json:"author_id"`
		}

		var req request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid request body",
			})
		}

		if req.AuthorID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Author ID is required for authorization",
			})
		}

		// Get existing post to check ownership
		existingPost, err := service.GetPost(ctx, id)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status": "error",
				"error":  "Post not found",
			})
		}

		// Verify author
		requestAuthorID, err := uuid.Parse(req.AuthorID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  "Invalid author ID format",
			})
		}

		if existingPost.Edges.Author == nil || existingPost.Edges.Author.ID != requestAuthorID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"status": "error",
				"error":  "You are not authorized to delete this post",
			})
		}

		if err := service.DeletePost(ctx, id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "success",
			"message": "Post deleted successfully",
		})
	}
}
