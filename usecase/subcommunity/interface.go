package subcommunity

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

type Reader interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.SubCommunity, error)
	List(ctx context.Context) ([]*entity.SubCommunity, error)
}

type Writer interface {
	Create(ctx context.Context, sub *entity.SubCommunity) (*entity.SubCommunity, error)
	Update(ctx context.Context, sub *entity.SubCommunity) (*entity.SubCommunity, error)
	Delete(ctx context.Context, ID *entity.ID) error
}

type Repository interface {
	Reader
	Writer
}

type UseCase interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.SubCommunity, error)
	List(ctx context.Context) ([]*entity.SubCommunity, error)
	Create(ctx context.Context, subject string) (*entity.SubCommunity, error)
	Update(ctx context.Context, sub *entity.SubCommunity) (*entity.SubCommunity, error)
	Delete(ctx context.Context, ID *entity.ID) error
	GetParent(ctx context.Context, ID *entity.ID) (*entity.RootCommunity, error)
}
