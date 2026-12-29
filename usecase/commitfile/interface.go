package commitfile

import (
	"context"
	"github.com/GitByeo/GitByeoBackend/entity"
)

type Reader interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.CommitFile, error)
	List(ctx context.Context) ([]*entity.CommitFile, error)
	GetListByAnalysisID(ctx context.Context, ID *entity.ID) ([]*entity.CommitFile, error)
	GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.CommitFile, error)
}

type Writer interface {
	Create(ctx context.Context, commitFile *entity.CommitFile, analID *entity.ID) (*entity.CommitFile, error)
	Delete(ctx context.Context, ID *entity.ID) error
}

type Repository interface {
	Reader
	Writer
}
