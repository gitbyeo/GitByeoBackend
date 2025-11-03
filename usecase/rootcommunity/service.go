package rootcommunity

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

type Service struct {
	repo Repository
}

func (s *Service) Get(ctx context.Context, ID *entity.ID) (*entity.RootCommunity, error) {
	return s.repo.Get(ctx, ID)
}

func (s *Service) List(ctx context.Context) ([]*entity.RootCommunity, error) {
	return s.repo.List(ctx)
}

func (s *Service) GetChildList(ctx context.Context, ID *entity.ID) ([]*entity.SubCommunity, error) {
	return s.repo.GetChildList(ctx, ID)
}

func (s *Service) Create(ctx context.Context, language string) (*entity.RootCommunity, error) {
	rc := entity.NewRootCommunity(language)
	return s.repo.Create(ctx, rc)
}

func (s *Service) Update(ctx context.Context, root *entity.RootCommunity) (*entity.RootCommunity, error) {
	return s.repo.Update(ctx, root)
}

func (s *Service) Delete(ctx context.Context, ID *entity.ID) error {
	return s.repo.Delete(ctx, ID)
}

func (s *Service) AddSubCommunity(ctx context.Context, ID *entity.ID, subID *entity.ID) (*entity.RootCommunity, error) {
	return s.repo.AddSubCommunity(ctx, ID, subID)
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
