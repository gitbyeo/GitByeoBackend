package main

import (
	"context"
	"fmt"
	_ "github.com/janghanul090801/GitByeo/api/docs"
	"github.com/janghanul090801/GitByeo/infrastructure/cron"
	"github.com/janghanul090801/GitByeo/usecase/event"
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
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/etag"
	"github.com/gofiber/fiber/v2/middleware/favicon"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	_ "github.com/lib/pq"
)

// @title			Fiber API
// @version		1.0
// @description	This is swagger for Fiber
// @host			localhost:3030
// @BasePath		/
func main() {

	config.LoadEnvironmentFile(".env")
	client := newDBClient()
	defer client.Close()

	// Creates a new Fiber instance.
	app := fiber.New(fiber.Config{
		AppName:      "Fiber Ent Clean Architecture",
		ServerHeader: "Fiber",
	})

	// Use global middlewares.
	app.Use(cors.New())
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
	rootCommunityRepository := repository.NewRootCommunityRepoEnt(client)
	subCommunityRepository := repository.NewSubCommunityRepoEnt(client)
	postRepository := repository.NewPostRepoEnt(client)
	commentRepository := repository.NewCommentRepoEnt(client)

	// Create all of our services.
	userService := user.NewService(userRepository)
	eventService := event.NewService(eventRepository, repositoryRepository, userRepository)
	communityService := community.NewService(rootCommunityRepository, subCommunityRepository, postRepository, commentRepository)

	// Cron job
	s := cron.NewScheduler(context.Background(), eventService, userService)
	s.RegisterJobs()
	go s.Run()

	api := app.Group("/api")

	// Prepare our endpoints for the API.
	handler.NewUserHandler(api.Group("/users"), userService, eventService)
	handler.NewAuthHandler(api.Group("/auth"), userService)
	handler.NewCommunityHandler(api.Group("/community"), communityService)

	// Prepare an endpoint for 'Not Found'.
	app.All("*", func(c *fiber.Ctx) error {
		errorMessage := fmt.Sprintf("Route '%s' does not exist in this API!", c.OriginalURL())

		return c.Status(fiber.StatusNotFound).JSON(&fiber.Map{
			"status":  "fail",
			"message": errorMessage,
		})
	})

	// Listen to port 3000.s
	log.Fatal(app.Listen(fmt.Sprintf(":%s", config.Env.APIPort)))
}

func newDBClient() *ent.Client {
	client, err := datastore.NewClient()
	if err != nil {
		log.Fatalf("failed opening Posgres client: %v", err)
	}

	return client
}
