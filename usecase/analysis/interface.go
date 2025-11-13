package analysis

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
	"time"
)

type Reader interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.Analysis, error)
	List(ctx context.Context) ([]*entity.Analysis, error)
	GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error)
	GetListByUserIDAndIsPublic(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error)
	GetListByUserIDAndIsNotEnd(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error)
	GetListByUserIDAndDay(ctx context.Context, userID *entity.ID, day time.Time) ([]*entity.Analysis, error)
}

type Writer interface {
	Create(ctx context.Context, anal *entity.Analysis, eventID *entity.ID, userID *entity.ID) (*entity.Analysis, error)
	Update(ctx context.Context, anal *entity.Analysis) (*entity.Analysis, error)
	Delete(ctx context.Context, ID *entity.ID) error
	SetIsPublic(ctx context.Context, ID *entity.ID, isPublic bool) error
	SetIsEnd(ctx context.Context, ID *entity.ID, isEnd bool) error
}

type Repository interface {
	Reader
	Writer
}

type UseCase interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.Analysis, error)
	GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error)
	GetFilesByID(ctx context.Context, ID *entity.ID) ([]*entity.CommitFile, error)
	SetIsPublic(ctx context.Context, ID *entity.ID, isPublic bool) error
	SetIsEnd(ctx context.Context, ID *entity.ID, isEnd bool) error
	GetScore(ctx context.Context, userID *entity.ID, day time.Time) (uint8, error)
	GetListByUserIDAndIsNotEnd(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error)
	HasCommitOnDate(ctx context.Context, ID *entity.ID, day time.Time) (bool, error)
}
