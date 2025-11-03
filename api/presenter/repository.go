package presenter

import (
	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/entity"
)

type Repository struct {
	ID       uuid.UUID `json:"id"`
	GithubID int       `json:"github_id"`
	Name     string    `json:"name"`
	URL      *string   `json:"url"`
}

func ToRepositoryResponse(r *entity.Repository) *Repository {
	if r == nil {
		return nil
	}
	return &Repository{
		ID:       r.ID,
		GithubID: r.GithubID,
		Name:     r.Name,
		URL:      r.URL,
	}
}
