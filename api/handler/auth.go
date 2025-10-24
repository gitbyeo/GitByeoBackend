package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"io"
	"net/http"
	"os"
	"time"
)

func NewAuthHandler(app fiber.Router, ctx context.Context, userService user.UseCase) {
	app.Get("/github/app/callback", func(c *fiber.Ctx) error { return nil })
	app.Get("/github/oauth/callback", githubOauthCallback(ctx, userService))
	app.Get("/login", githubLogin(ctx))
	app.Get("/installGithubApp", githubAppInstall(ctx))
}

func toStringPtr(v interface{}) *string {
	if v == nil {
		return nil
	}
	str := fmt.Sprintf("%v", v)
	if str == "" || str == "<nil>" {
		return nil
	}
	return &str
}

func githubLogin(c context.Context) fiber.Handler {
	return func(c *fiber.Ctx) error {
		redirectURL := fmt.Sprintf(
			"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s",
			os.Getenv("OAUTH_CLIENT_ID"),
			os.Getenv("OAUTH_REDIRECT_URL"),
		)
		return c.Redirect(redirectURL, http.StatusTemporaryRedirect)
	}
}

// @Summary GitHub OAuth 콜백
// @Description GitHub OAuth 콜백을 처리하고 사용자 정보를 생성하거나 업데이트합니다.
// @Tags Auth
// @Param code query string true "GitHub에서 반환된 인증 코드"
// @Success 201 {object} presenter.User "Success"
// @Failure 400 {object} presenter.ErrorResponse "Error"
// @Failure 500 {object} presenter.ErrorResponse "Error"
// @Router /github/oauth/callback [get]
func githubOauthCallback(ctx context.Context, userService user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// github 에 요청
		code := c.Query("code")
		if code == "" {
			return c.Status(fiber.StatusBadRequest).JSON(&fiber.Map{
				"status": "error",
				"error":  "Code not provided",
			})
		}

		tokenUrl := "https://github.com/login/oauth/access_token"
		data := map[string]string{
			"client_id":     os.Getenv("OAUTH_CLIENT_ID"),
			"client_secret": os.Getenv("OAUTH_CLIENT_SECRET"),
			"code":          code,
		}
		body, _ := json.Marshal(data)

		req, _ := http.NewRequest("POST", tokenUrl, bytes.NewBuffer(body))
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", "application/json")

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(&fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}
		defer res.Body.Close()

		var tokenResp map[string]interface{}
		err = json.NewDecoder(res.Body).Decode(&tokenResp)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(&fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}
		accessToken := tokenResp["access_token"].(string)
		userReq, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
		userReq.Header.Set("Authorization", "Bearer "+accessToken)
		userRes, _ := http.DefaultClient.Do(userReq)
		defer userRes.Body.Close()

		userBody, _ := io.ReadAll(userRes.Body)

		var ghUser map[string]interface{}
		err = json.Unmarshal(userBody, &ghUser)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(&fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		// create or update
		_, err = userService.GetUserByGithubID(ctx, int(ghUser["id"].(float64)))
		if err == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(&fiber.Map{
				"status": "error",
				"error":  entity.ErrGithubIDAlreadyRegistered.Error(),
			})
		}

		githubCreatedAt, _ := time.Parse(time.RFC3339, ghUser["created_at"].(string))
		u, err := userService.CreateUser(ctx, int(ghUser["id"].(float64)), ghUser["login"].(string), ghUser["avatar_url"].(string), accessToken, ghUser["html_url"].(string), toStringPtr(ghUser["name"]), toStringPtr(ghUser["email"]), toStringPtr(ghUser["bio"]), githubCreatedAt)
		fmt.Println("im a live")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(&fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		response := presenter.ToResponse(u)

		return c.Status(fiber.StatusCreated).JSON(&fiber.Map{
			"status": "success",
			"data":   response,
			"error":  nil,
		})
	}
}

func githubAppInstall(c context.Context) fiber.Handler {
	return func(c *fiber.Ctx) error {
		appName := "Gitbyeo"
		installURL := fmt.Sprintf("https://github.com/apps/%s/installations/new", appName)
		return c.Redirect(installURL, 302)
	}
}
