package event

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

// Reader interface
type Reader interface {
	Get(ctx context.Context, id *entity.ID) (*entity.Event, error)
	GetByEventID(ctx context.Context, eventID string) (*entity.Event, error)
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
	GetEvent(ctx context.Context, id *entity.ID) (*entity.Event, error)
	GetByEventID(ctx context.Context, eventID string) (*entity.Event, error)
	ListEvents(ctx context.Context) ([]*entity.Event, error)
	ListUserEvents(ctx context.Context, userID *entity.ID) ([]*entity.Event, error)
	LoadEventsFromGithub(ctx context.Context, user *entity.User) error
}
