package presenter

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	ID              uuid.UUID `json:"id"`
	GithubID        int       `json:"github_id"`
	GithubLogin     string    `json:"github_login"`
	GithubName      *string   `json:"github_name,omitempty"`
	GithubEmail     *string   `json:"github_email,omitempty"`
	GithubAvatarURL string    `json:"github_avatar_url"`
	GithubBio       *string   `json:"github_bio,omitempty"`
	GithubHTMLURL   string    `json:"github_html_url"`
	GithubCreatedAt time.Time `json:"github_created_at"`
	Badge           int       `json:"badge"`
	Rice            int       `json:"rice"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func NewUser(
	id uuid.UUID,
	githubID int,
	githubLogin string,
	githubName *string,
	githubEmail *string,
	githubAvatarURL string,
	githubBio *string,
	githubHTMLURL string,
	githubCreatedAt time.Time,
	badge int,
	rice int,
	createdAt time.Time,
	updatedAt time.Time,
) *User {
	return &User{
		ID:              id,
		GithubID:        githubID,
		GithubLogin:     githubLogin,
		GithubName:      githubName,
		GithubEmail:     githubEmail,
		GithubAvatarURL: githubAvatarURL,
		GithubBio:       githubBio,
		GithubHTMLURL:   githubHTMLURL,
		GithubCreatedAt: githubCreatedAt,
		Badge:           badge,
		Rice:            rice,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}
}
