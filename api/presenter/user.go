package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"
)

// User data
type User struct {
	ID              entity.ID `json:"id"`
	GitHubID        int       `json:"github_id"`
	GitHubLogin     string    `json:"github_login"`
	GitHubName      string    `json:"github_name,nullable"`
	GitHubEmail     string    `json:"github_email,nullable"`
	GitHubAvatarUrl string    `json:"github_avatar_url"`
	GitHubBio       string    `json:"github_bio"`
	GitHubHtmlUrl   string    `json:"github_html_url"`
	GitHubCreatedAt time.Time `json:"github_created_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
