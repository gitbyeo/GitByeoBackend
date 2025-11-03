package subcommunity

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/usecase/rootcommunity"
)

type Service struct {
	repo     Repository
	rootRepo rootcommunity.Repository
}

func (s *Service) Get(ctx context.Context, ID *entity.ID) (*entity.SubCommunity, error) {
	return s.repo.Get(ctx, ID)
}

func (s *Service) List(ctx context.Context) ([]*entity.SubCommunity, error) {
	return s.repo.List(ctx)
}

func (s *Service) Create(ctx context.Context, subject string) (*entity.SubCommunity, error) {
	sc := entity.NewSubCommunity(subject)
	return s.repo.Create(ctx, sc)
}

func (s *Service) Update(ctx context.Context, sub *entity.SubCommunity) (*entity.SubCommunity, error) {
	return s.repo.Update(ctx, sub)
}

func (s *Service) Delete(ctx context.Context, ID *entity.ID) error {
	return s.repo.Delete(ctx, ID)
}

func (s *Service) GetParent(ctx context.Context, ID *entity.ID) (*entity.RootCommunity, error) {
	sub, err := s.repo.Get(ctx, ID)
	if err != nil {
		return nil, err
	}

	root, err := s.rootRepo.Get(ctx, &sub.ID)
	if err != nil {
		return nil, err
	}

	return root, nil
}

func NewService(repo Repository, rootRepo rootcommunity.Repository) *Service {
	return &Service{
		repo:     repo,
		rootRepo: rootRepo,
	}
}
