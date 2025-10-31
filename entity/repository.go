package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
)

type Repository struct {
	ent.Repository
}

func NewRepository(githubID int, name string, url *string) *Repository {
	return &Repository{
		Repository: ent.Repository{
			GithubID: githubID,
			Name:     name,
			URL:      url,
		},
	}
}
