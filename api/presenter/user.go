package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"
)

type User struct {
	ID              entity.ID `json:"id"`
	GithubID        int       `json:"github_id"`
	GithubLogin     string    `json:"github_login"`
	GithubName      *string   `json:"github_name"`
	GithubEmail     *string   `json:"github_email"`
	GithubAvatarURL string    `json:"github_avatar_url"`
	GithubBio       *string   `json:"github_bio"`
	GithubHTMLURL   string    `json:"github_html_url"`
	GithubCreatedAt time.Time `json:"github_created_at"`
	Badge           int       `json:"grade"`
	Rices           int       `json:"rices"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func ToUserResponse(u *entity.User) *User {
	if u == nil {
		return nil
	}
	return &User{
		ID:              u.ID,
		GithubID:        u.GithubID,
		GithubLogin:     u.GithubLogin,
		GithubName:      u.GithubName,
		GithubEmail:     u.GithubEmail,
		GithubAvatarURL: u.GithubAvatarURL,
		GithubBio:       u.GithubBio,
		GithubHTMLURL:   u.GithubHTMLURL,
		GithubCreatedAt: u.GithubCreatedAt,
		Badge:           u.Badge,
		Rices:           u.Rice,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}
