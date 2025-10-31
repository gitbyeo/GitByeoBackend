package rootcommunity

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

type Reader interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.RootCommunity, error)
	List(ctx context.Context) ([]*entity.RootCommunity, error)
	GetChildList(ctx context.Context, ID *entity.ID) ([]*entity.SubCommunity, error)
}

type Writer interface {
	Create(ctx context.Context, root *entity.RootCommunity) (*entity.RootCommunity, error)
	Update(ctx context.Context, root *entity.RootCommunity) (*entity.RootCommunity, error)
	Delete(ctx context.Context, ID *entity.ID) error
	AddSubCommunity(ctx context.Context, ID *entity.ID, subID *entity.ID) (*entity.RootCommunity, error)
}

type Repository interface {
	Reader
	Writer
}

type UseCase interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.RootCommunity, error)
	List(ctx context.Context) ([]*entity.RootCommunity, error)
	GetChildList(ctx context.Context, ID *entity.ID) ([]*entity.SubCommunity, error)
	Create(ctx context.Context, language string) (*entity.RootCommunity, error)
	Update(ctx context.Context, root *entity.RootCommunity) (*entity.RootCommunity, error)
	Delete(ctx context.Context, ID *entity.ID) error
	AddSubCommunity(ctx context.Context, ID *entity.ID, subID *entity.ID) (*entity.RootCommunity, error)
}
