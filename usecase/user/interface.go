package user

import (
	"context"
	"time"

	"github.com/janghanul090801/GitByeo/entity"
)

// Reader interface
type Reader interface {
	Get(ctx context.Context, id *entity.ID) (*entity.User, error)
	GetByGithubID(ctx context.Context, id int) (*entity.User, error)
	List(ctx context.Context) ([]*entity.User, error)
}

// Writer user writer
type Writer interface {
	Create(ctx context.Context, e *entity.User) (*entity.User, error)
	Update(ctx context.Context, e *entity.User) (*entity.User, error)
	Delete(ctx context.Context, id *entity.ID) error
}

// Repository interface
type Repository interface {
	Reader
	Writer
}

// UseCase interface
type UseCase interface {
	GetUser(ctx context.Context, id *entity.ID) (*entity.User, error)
	GetUserByGithubID(ctx context.Context, id int) (*entity.User, error)
	ListUsers(ctx context.Context) ([]*entity.User, error)
	CreateUser(ctx context.Context, githubID int, githubLogin, githubAvatarUrl, githubAccessToken, githubHtmlUrl string, githubName, githubEmail, githubBio *string, githubCreatedAt time.Time) (*entity.User, error)
	UpdateUser(ctx context.Context, e *entity.User) (*entity.User, error)
	DeleteUser(ctx context.Context, id *entity.ID) error
}
