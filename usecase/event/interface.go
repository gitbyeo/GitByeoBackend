package event

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

// Reader interface
type Reader interface {
	Get(ctx context.Context, id *entity.ID) (*entity.Event, error)
	GetByEventID(ctx context.Context, eventID string) (*entity.Event, error)
	GetPushEventList(ctx context.Context) ([]*entity.Event, error)
	GetPushEventListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Event, error)
	List(ctx context.Context) ([]*entity.Event, error)
	ListUser(ctx context.Context, userID *entity.ID) ([]*entity.Event, error)
}

// Writer interface
type Writer interface {
	Create(ctx context.Context, event *entity.Event, repoID *entity.ID, actorID *entity.ID) (*entity.Event, error)
}

type Repository interface {
	Reader
	Writer
}

type UseCase interface {
	Get(ctx context.Context, id *entity.ID) (*entity.Event, error)
	GetByID(ctx context.Context, eventID string) (*entity.Event, error)
	GetCommitsByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Event, error)
	List(ctx context.Context) ([]*entity.Event, error)
	ListUserEvents(ctx context.Context, userID *entity.ID) ([]*entity.Event, error)
	LoadFromGithub(ctx context.Context, user *entity.User) error
	SaveCommitDetail(ctx context.Context) error
}
