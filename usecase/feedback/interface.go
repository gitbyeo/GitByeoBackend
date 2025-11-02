package feedback

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

type Reader interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.Feedback, error)
	GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Feedback, error)
	GetListByAnalysisID(ctx context.Context, analysisID *entity.ID) ([]*entity.Feedback, error)
	GetMentionedListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Feedback, error)
}

type Writer interface {
	Create(ctx context.Context, feedback *entity.Feedback, mentionID, parentID, userID, analysisID *entity.ID) (*entity.Feedback, error)
	Update(ctx context.Context, content string) (*entity.Feedback, error)
	Delete(ctx context.Context, ID *entity.ID) error
}

type Repository interface {
	Reader
	Writer
}

type UseCase interface {
	Get(ctx context.Context, ID *entity.ID) (*entity.Feedback, error)
	GetByAnalysisID(ctx context.Context, analysisID *entity.ID) ([]*entity.Feedback, error)
	GetByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Feedback, error)
	GetMentionedListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Feedback, error)
	Create(ctx context.Context, content string, mentionID, parentID, userID, analysisID *entity.ID) (*entity.Feedback, error)
	Update(ctx context.Context, content string, ID *entity.ID) (*entity.Feedback, error)
	Delete(ctx context.Context, ID *entity.ID) error
}
