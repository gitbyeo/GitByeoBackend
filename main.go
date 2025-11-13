package main

import (
	"context"
	"fmt"
	"github.com/janghanul090801/GitByeo/pkg/config"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"log"
	"os"
)

func main() {
	config.LoadEnvironmentFile(".env")

	ctx := context.Background()
	patches := "@@ -5,4 +5,4 @@ VITE_ENABLE_EMAIL_AUTH=false\\n \\n # API Configuration\\n # Backend API base URL\\n-VITE_API_URL=http://localhost:3000/api/n+VITE_API_URL=halloween-personality-test-alb-1706605114.ap-northeast-2.elb.amazonaws.com/api\n@@ -1,27 +1,25 @@\\n package handler\\n \\n import (\\n-\\t\"context\"\\n-\\n \\t\"fiberent/api/presenter\"\\n \\t\"fiberent/entity\"\\n \\t\"fiberent/usecase/user\"\\n \\n \\t\"github.com/gofiber/fiber/v2\"\\n )\\n \\n-func NewUserHandler(app fiber.Router, ctx context.Context, service user.UseCase) {\\n-\\tapp.Post(\"/\", createUser(ctx, service))\\n-\\tapp.Get(\"/\", listUsers(ctx, service))\\n-\\tapp.Get(\"/:userId\", getUser(ctx, service))\\n-\\tapp.Post(\"/:userId\", updateUser(ctx, service))\\n-\\tapp.Delete(\"/:userId\", deleteUser(ctx, service))\\n-\\tapp.Post(\"/:userId/pets\", ownPets(ctx, service))\\n+func NewUserHandler(app fiber.Router, service user.UseCase) {\\n+\\tapp.Post(\"/\", createUser(service))\\n+\\tapp.Get(\"/\", listUsers(service))\\n+\\tapp.Get(\"/:userId\", getUser(service))\\n+\\tapp.Post(\"/:userId\", updateUser(service))\\n+\\tapp.Delete(\"/:userId\", deleteUser(service))\\n+\\tapp.Post(\"/:userId/pets\", ownPets(service))\\n }\\n \\n-func createUser(ctx context.Context, service user.UseCase) fiber.Handler {\\n+func createUser(service user.UseCase) fiber.Handler {\\n \\treturn func(c fiber.Ctx) error {\\n-\\n+\\t\\tctx := c.Context()\\n \\t\\tvar userentity.User\\n \\t\\terr := c.BodyParser(&user)\\n \\n@@ -56,8 +54,9 @@ func createUser(ctx context.Context, service user.UseCase) fiber.Handler {\\n \\t}\\n }\\n \\n-func getUser(ctx context.Context, service user.UseCase) fiber.Handler {\\n+func getUser(service user.UseCase) fiber.Handler {\\n \\treturn func(c fiber.Ctx) error {\\n+\\t\\tctx := c.Context()\\n \\t\\tid, err := entity.StringToID(c.Params(\"userId\"))\\n \\n \\t\\tif err != nil {\\n@@ -89,8 +88,9 @@ func getUser(ctx context.Context, service user.UseCase) fiber.Handler {\\n \\t}\\n }\\n \\n-func updateUser(ctx context.Context, service user.UseCase) fiber.Handler {\\n+func updateUser(service user.UseCase) fiber.Handler {\\n \\treturn func(cfiber.Ctx) error {\\n+\\t\\tctx := c.Context()\\n \\n \\t\\tid, err := entity.StringToID(c.Params(\"userId\"))\\n \\n@@ -136,8 +136,9 @@ func updateUser(ctx context.Context, service user.UseCase) fiber.Handler {\\n \\t}\\n }\\n \\n-func deleteUser(ctx context.Context, service user.UseCase) fiber.Handler {\\n+func deleteUser(service user.UseCase) fiber.Handler {\\n \\treturn func(c fiber.Ctx) error {\\n+\\t\\tctx := c.Context()\\n \\n \\t\\tid, err := entity.StringToID(c.Params(\"userId\"))\\n \\t\\tif err != nil {\\n@@ -164,8 +165,10 @@ func deleteUser(ctx context.Context, service user.UseCase) fiber.Handler {\\n \\t}\\n }\\n \\n-func listUsers(ctx context.Context, service user.UseCase) fiber.Handler {\\n+func listUsers(service user.UseCase) fiber.Handler {\\n \\treturn func(cfiber.Ctx) error {\\n+\\t\\tctx := c.Context()\\n+\\n \\t\\tusers, err := service.ListUsers(ctx)\\n \\t\\tif err != nil {\\n \\t\\t\\treturn c.Status(fiber.StatusBadRequest).JSON(&fiber.Map{\\n@@ -194,8 +197,9 @@ func listUsers(ctx context.Context, service user.UseCase) fiber.Handler {\\n \\t}\\n }\\n \\n-func ownPets(ctx context.Context, service user.UseCase) fiber.Handler {\\n+func ownPets(service user.UseCase) fiber.Handler {\\n \\treturn func(c *fiber.Ctx) error {\\n+\\t\\tctx := c.Context()\\n \\n \\t\\tid, err := entity.StringToID(c.Params(\"userId\"))\\n\n"

	if len(patches) > 1000 {
		patches = patches[:1000]
	}

	client := openai.NewClient(option.WithAPIKey(
		os.Getenv("OPENAI_API_KEY"),
	))

	resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModelGPT4o,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage("Analyze this code in about 500 characters and in Korean: " + patches),
		},
	})
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println(resp.Choices[0].Message.Content)
}
