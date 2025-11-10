package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"
)

// ErrorResponse represents an error response
type ErrorResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

// NewError creates a new error response
func NewError(err error) ErrorResponse {
	return ErrorResponse{
		Status: "error",
		Error:  err.Error(),
	}
}

// NewErrorMessage creates a new error response with a custom message
func NewErrorMessage(message string) ErrorResponse {
	return ErrorResponse{
		Status: "error",
		Error:  message,
	}
}

// User data
type User struct {
	ID              entity.ID `json:"id"`
	GithubID        int       `json:"github_id"`
	GithubLogin     string    `json:"github_login"`
	GithubName      *string   `json:"github_name"`
	GithubEmail     *string   `json:"github_email"`
	GithubAvatarUrl string    `json:"github_avatar_url"`
	GithubBio       *string   `json:"github_bio"`
	GithubHtmlUrl   string    `json:"github_html_url"`
	GithubCreatedAt time.Time `json:"github_created_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func ToResponse(user *entity.User) User {
	return User{
		ID:              user.ID,
		GithubID:        user.GithubID,
		GithubLogin:     user.GithubLogin,
		GithubName:      user.GithubName,
		GithubEmail:     user.GithubEmail,
		GithubAvatarUrl: user.GithubAvatarURL,
		GithubBio:       user.GithubBio,
		GithubHtmlUrl:   user.GithubHTMLURL,
		GithubCreatedAt: user.GithubCreatedAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	}
}