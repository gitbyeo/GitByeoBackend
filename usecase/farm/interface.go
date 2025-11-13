package farm

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

type Reader interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.Farm, error)
	GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Farm, error)
	GetListByUserIDAndYear(ctx context.Context, userID *entity.ID, year int) ([]*entity.Farm, error)
	GetByUserIDAndYearAndMonth(ctx context.Context, userID *entity.ID, year int, month int8) (*entity.Farm, error)
	GetOldYearByUserID(ctx context.Context, userID *entity.ID) (int, error)
	List(ctx context.Context) ([]*entity.Farm, error)
}

type Writer interface {
	Create(ctx context.Context, farm *entity.Farm, userID *entity.ID) (*entity.Farm, error)
	Update(ctx context.Context, farm *entity.Farm) (*entity.Farm, error)
	Delete(ctx context.Context, ID *entity.ID) error
	UpdateDay(ctx context.Context, ID *entity.ID, day, grade uint8) (*entity.Farm, error)
}

type Repository interface {
	Reader
	Writer
}

type UseCase interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.Farm, error)
	GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Farm, error)
	GetListByUserIDAndYear(ctx context.Context, userID *entity.ID, year int) ([]*entity.Farm, error)
	GetByUserIDAndYearAndMonth(ctx context.Context, userID *entity.ID, year int, month int8) (*entity.Farm, error)
	GetOldYearByUserID(ctx context.Context, userID *entity.ID) (int, error)
	GetRices(ctx context.Context, ID *entity.ID) (int, error)
	List(ctx context.Context) ([]*entity.Farm, error)
	Create(ctx context.Context, year int, month int8, userID *entity.ID) (*entity.Farm, error)
	Update(ctx context.Context, farm *entity.Farm) (*entity.Farm, error)
	Delete(ctx context.Context, ID *entity.ID) error
	UpdateDay(ctx context.Context, ID *entity.ID, day, grade uint8) (*entity.Farm, error)
	GeneralFromHistory(ctx context.Context, userID *entity.ID) ([]*entity.Farm, error)
}
