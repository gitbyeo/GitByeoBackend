package farm

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

type Service struct {
	farmRepo Repository
}

func (s *Service) Get(ctx context.Context, ID *entity.ID) (*entity.Farm, error) {
	return s.farmRepo.Get(ctx, ID)
}

func (s *Service) GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Farm, error) {
	return s.farmRepo.GetListByUserID(ctx, userID)
}

func (s *Service) GetListByUserIDAndYear(ctx context.Context, userID *entity.ID, year int8) ([]*entity.Farm, error) {
	return s.farmRepo.GetListByUserIDAndYear(ctx, userID, year)
}

func (s *Service) List(ctx context.Context) ([]*entity.Farm, error) {
	return s.farmRepo.List(ctx)
}

func (s *Service) Create(ctx context.Context, year, month int8, userID *entity.ID) (*entity.Farm, error) {
	f := entity.NewFarm(make([]byte, 14), year, month)
	return s.farmRepo.Create(ctx, f, userID)
}

func (s *Service) Update(ctx context.Context, farm *entity.Farm) (*entity.Farm, error) {
	return s.farmRepo.Update(ctx, farm)
}

func (s *Service) Delete(ctx context.Context, ID *entity.ID) error {
	return s.farmRepo.Delete(ctx, ID)
}

func (s *Service) UpdateDay(ctx context.Context, ID *entity.ID, day, grade uint8) (*entity.Farm, error) {
	return s.farmRepo.UpdateDay(ctx, ID, day, grade)
}

func NewService(farmRepo Repository) *Service {
	return &Service{farmRepo: farmRepo}
}
