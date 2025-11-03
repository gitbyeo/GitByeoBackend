package feedback

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

type Service struct {
	feedbackRepo Repository
}

func (s *Service) Get(ctx context.Context, ID *entity.ID) (*entity.Feedback, error) {
	return s.feedbackRepo.Get(ctx, ID)
}

func (s *Service) GetByAnalysisID(ctx context.Context, analysisID *entity.ID) ([]*entity.Feedback, error) {
	return s.feedbackRepo.GetListByAnalysisID(ctx, analysisID)
}

func (s *Service) GetByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Feedback, error) {
	return s.feedbackRepo.GetListByUserID(ctx, userID)
}

func (s *Service) GetMentionedListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Feedback, error) {
	return s.feedbackRepo.GetMentionedListByUserID(ctx, userID)
}

func (s *Service) Create(ctx context.Context, content string, mentionID, parentID, userID, analysisID *entity.ID) (*entity.Feedback, error) {
	fb := entity.NewFeedback(content)
	return s.feedbackRepo.Create(ctx, fb, mentionID, parentID, userID, analysisID)
}

func (s *Service) Update(ctx context.Context, content string, ID *entity.ID) (*entity.Feedback, error) {
	return s.feedbackRepo.Update(ctx, content)
}

func (s *Service) Delete(ctx context.Context, ID *entity.ID) error {
	return s.feedbackRepo.Delete(ctx, ID)
}

func NewService(f Repository) *Service {
	return &Service{
		feedbackRepo: f,
	}
}
