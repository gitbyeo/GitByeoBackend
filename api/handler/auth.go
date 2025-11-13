package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/api/presenter"
	"github.com/janghanul090801/GitByeo/infrastructure/infra_util"
	"github.com/janghanul090801/GitByeo/infrastructure/jwt"
	"github.com/janghanul090801/GitByeo/pkg/util"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"io"
	"net/http"
	"os"
	"time"
)

func NewAuthHandler(app fiber.Router, userService user.UseCase) {
	app.Get("/github/oauth/callback", githubOauthCallback(userService))
	app.Get("/login", githubLogin())
}

// @Summary GitHub 로그인
// @Description GitHub OAuth 로그인을 시작합니다.
// @Tags Auth
// @Success 307
// @Router /auth/login [get]
func githubLogin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		redirectURL := fmt.Sprintf(
			"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=read:user%%20repo",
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
// @Router /auth/github/oauth/callback [get]
func githubOauthCallback(userService user.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// TODO: 아래 요청 로직 서비스로 빼기
		ctx := c.Context()

		// github 에 요청
		code := c.Query("code")
		if code == "" {
			return infra_util.NewError(c, fiber.StatusBadRequest, errors.New("code not generated"))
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
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}
		defer res.Body.Close()

		var tokenResp map[string]interface{}
		err = json.NewDecoder(res.Body).Decode(&tokenResp)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		fmt.Println("tokenResp", tokenResp)

		accessToken := tokenResp["access_token"].(string)
		userReq, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
		userReq.Header.Set("Authorization", "Bearer "+accessToken)
		userRes, _ := http.DefaultClient.Do(userReq)
		defer userRes.Body.Close()

		userBody, _ := io.ReadAll(userRes.Body)

		var ghUser map[string]interface{}
		err = json.Unmarshal(userBody, &ghUser)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		githubCreatedAt, _ := time.Parse(time.RFC3339, ghUser["created_at"].(string))
		u, err := userService.Create(ctx, int(ghUser["id"].(float64)), ghUser["login"].(string), ghUser["avatar_url"].(string), accessToken, ghUser["html_url"].(string), util.ToStringPtr(ghUser["name"]), util.ToStringPtr(ghUser["email"]), util.ToStringPtr(ghUser["bio"]), githubCreatedAt)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		response := presenter.ToUserResponse(u)

		t, err := jwt.GenerateJWT(u.ID)
		if err != nil {
			return infra_util.NewError(c, fiber.StatusInternalServerError, err)
		}

		c.Cookie(&fiber.Cookie{
			Name:     "access_token",
			Value:    t,
			Expires:  time.Now().Add(24 * time.Hour),
			HTTPOnly: true,
			Secure:   true,
			SameSite: "None",
			Path:     "/",
		})

		return c.Status(fiber.StatusCreated).JSON(&fiber.Map{
			"status": "success",
			"data":   response,
			"error":  nil,
		})
	}
}
