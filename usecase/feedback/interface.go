package feedback

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

type Reader interface {
	Get(ctx context.Context, ID entity.ID) (*entity.Feedback, error)
	GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Feedback, error)
	GetListByAnalysisID(ctx context.Context, analysisID *entity.ID) ([]*entity.Feedback, error)
}

type Writer interface {
	Create(ctx context.Context, feedback *entity.Feedback, userID *entity.ID, analysisID *entity.ID) (*entity.Feedback, error)
	Update(ctx context.Context, feedback *entity.Feedback) (*entity.Feedback, error)
	Delete(ctx context.Context, ID entity.ID) error
}

type Repository interface {
	Reader
	Writer
}
