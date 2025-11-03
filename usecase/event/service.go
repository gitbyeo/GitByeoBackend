package event

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

// 삭제할수도

type Service struct {
	repo Repository
}

func NewService(repo Repository) UseCase {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Get(ctx context.Context, id *entity.ID) (*entity.Event, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) GetByID(ctx context.Context, eventID string) (*entity.Event, error) {
	return s.repo.GetByEventID(ctx, eventID)
}

func (s *Service) GetCommitsByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Event, error) {
	return s.repo.GetPushEventListByUserID(ctx, userID)
}

func (s *Service) List(ctx context.Context) ([]*entity.Event, error) {
	return s.repo.List(ctx)
}

func (s *Service) ListUserEvents(ctx context.Context, userID *entity.ID) ([]*entity.Event, error) {
	return s.repo.ListUser(ctx, userID)
}
