package main

import (
	"context"
	"errors"
	"fmt"
	_ "github.com/GitByeo/GitByeoBackend/api/docs"
	"github.com/GitByeo/GitByeoBackend/infrastructure/cron"
	"github.com/GitByeo/GitByeoBackend/infrastructure/infra_util"
	"github.com/GitByeo/GitByeoBackend/usecase/ai"
	"github.com/GitByeo/GitByeoBackend/usecase/analysis"
	"github.com/GitByeo/GitByeoBackend/usecase/event"
	"github.com/GitByeo/GitByeoBackend/usecase/farm"
	"github.com/GitByeo/GitByeoBackend/usecase/feedback"
	"github.com/GitByeo/GitByeoBackend/usecase/github"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"log"

	"github.com/gofiber/swagger"

	"github.com/GitByeo/GitByeoBackend/api/handler"
	"github.com/GitByeo/GitByeoBackend/ent"
	"github.com/GitByeo/GitByeoBackend/infrastructure/ent/datastore"
	"github.com/GitByeo/GitByeoBackend/infrastructure/ent/repository"
	"github.com/GitByeo/GitByeoBackend/pkg/config"
	"github.com/GitByeo/GitByeoBackend/usecase/community"
	"github.com/GitByeo/GitByeoBackend/usecase/user"

	_ "github.com/GitByeo/GitByeoBackend/ent/runtime"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/etag"
	"github.com/gofiber/fiber/v2/middleware/favicon"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	_ "github.com/lib/pq"
)

// @title			Fiber API
// @version		1.0
// @description	This is swagger for Fiber
// @host			gitbyeo.juyoungk09.dev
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

	api := app.Group("/api")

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
