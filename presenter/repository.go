package presenter

import (
	"github.com/google/uuid"
)

type Repository struct {
	ID       uuid.UUID `json:"id"`
	GithubID int       `json:"github_id"`
	Name     string    `json:"name"`
	URL      *string   `json:"url,omitempty"`
}

func NewRepository(id uuid.UUID, githubID int, name string, url *string) *Repository {
	return &Repository{
		ID:       id,
		GithubID: githubID,
		Name:     name,
		URL:      url,
	}
}
