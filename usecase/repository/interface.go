package repository

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

// Reader interface
type Reader interface {
	Get(ctx context.Context, id *entity.ID) (*entity.Repository, error)
	GetByGithubRepoID(ctx context.Context, GithubRepoID int) (*entity.Repository, error)
	List(ctx context.Context) ([]*entity.Repository, error)
	ListUser(ctx context.Context, userID *entity.ID) ([]*entity.Repository, error)
}

// Writer interface
type Writer interface {
	Create(ctx context.Context, repo *entity.Repository) (*entity.Repository, error)
}

type Repository interface {
	Reader
	Writer
}
