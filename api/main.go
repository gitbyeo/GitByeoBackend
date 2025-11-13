package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v2/middleware/cors"
	_ "github.com/janghanul090801/GitByeo/api/docs"
	"github.com/janghanul090801/GitByeo/infrastructure/cron"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/usecase/ai"
	"github.com/janghanul090801/GitByeo/usecase/analysis"
	"github.com/janghanul090801/GitByeo/usecase/event"
	"github.com/janghanul090801/GitByeo/usecase/farm"
	"github.com/janghanul090801/GitByeo/usecase/feedback"
	"github.com/janghanul090801/GitByeo/usecase/github"
	"log"

	"github.com/gofiber/swagger"

	"github.com/janghanul090801/GitByeo/api/handler"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/infrastructure/ent/datastore"
	"github.com/janghanul090801/GitByeo/infrastructure/ent/repository"
	"github.com/janghanul090801/GitByeo/pkg/config"
	"github.com/janghanul090801/GitByeo/usecase/community"
	"github.com/janghanul090801/GitByeo/usecase/user"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/etag"
	"github.com/gofiber/fiber/v2/middleware/favicon"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	_ "github.com/janghanul090801/GitByeo/ent/runtime"
	_ "github.com/lib/pq"
)

// @title			Fiber API
// @version		1.0
// @description	This is swagger for Fiber
// @host			13.209.189.170
// @BasePath		/api
func main() {

	config.LoadEnvironmentFile(".env")
	client := newDBClient()
	defer client.Close()

	// Creates a new Fiber instance.
	app := fiber.New(fiber.Config{
		AppName:      "Gitbyeo Backend",
		ServerHeader: "Fiber",
	})

	// Use global middlewares.
	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return true
		},
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
	}))
	app.Use(compress.New())
	app.Use(etag.New())
	app.Use(favicon.New())
	app.Use(limiter.New(limiter.Config{
		Max: 100,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(&fiber.Map{
				"status":  "fail",
				"message": "You have requested too many in a single time-frame! Please wait another minute!",
			})
		},
	}))
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(requestid.New())

	app.Get("/docs/*", swagger.HandlerDefault)

	// Create repositories.
	userRepository := repository.NewUserRepoEnt(client)
	eventRepository := repository.NewEventRepoEnt(client)
	repositoryRepository := repository.NewRepoRepositoryEnt(client)
	analysisRepository := repository.NewAnalysisRepoEnt(client)
	commitFileRepository := repository.NewCommitFileRepoEnt(client)
	feedbackRepository := repository.NewFeedbackRepo(client)
	farmRepository := repository.NewFarmRepo(client)
	rootCommunityRepository := repository.NewRootCommunityRepoEnt(client)
	subCommunityRepository := repository.NewSubCommunityRepoEnt(client)
	postRepository := repository.NewPostRepoEnt(client)
	commentRepository := repository.NewCommentRepoEnt(client)

	// Create services.
	aiService := ai.NewService()
	eventService := event.NewService(eventRepository)
	githubService := github.NewService(eventRepository, repositoryRepository, analysisRepository, commitFileRepository, aiService)
	analysisService := analysis.NewService(analysisRepository, commitFileRepository)
	feedbackService := feedback.NewService(feedbackRepository)
	farmService := farm.NewService(farmRepository, analysisService)
	userService := user.NewService(userRepository, farmService, githubService)
	// Create all of our services.
	communityService := community.NewService(rootCommunityRepository, subCommunityRepository, postRepository, commentRepository)

	// Cron job
	s := cron.NewScheduler(context.Background(), githubService, userService, farmService, analysisService)
	s.RegisterJobs()
	go s.Run()

	api := app.Group("/")

	// Register Handler
	handler.NewUserHandler(api.Group("/users"), userService, githubService, eventService, farmService, analysisService)
	handler.NewAuthHandler(api.Group("/auth"), userService)
	handler.NewCommitHandler(api.Group("/commit"), analysisService, feedbackService)
	handler.NewFarmHandler(api.Group("/farms"), farmService, userService)
	handler.NewCommunityHandler(api.Group("/community"), communityService, userService)

	// Prepare an endpoint for 'Not Found'.
	app.All("*", func(c *fiber.Ctx) error {
		notFoundErr := errors.New(fmt.Sprintf("Route '%s' does not exist in this API!", c.OriginalURL()))

		return infra_util.NewError(c, fiber.StatusNotFound, notFoundErr)
	})

	// Listen to port from .env
	log.Fatal(app.Listen(fmt.Sprintf(":%s", config.Env.APIPort)))
}

func newDBClient() *ent.Client {
	client, err := datastore.NewClient()
	if err != nil {
		log.Fatalf("failed opening Posgres client: %v", err)
	}

	return client
}
