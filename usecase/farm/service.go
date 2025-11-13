package farm

import (
	"context"
	"errors"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/usecase/analysis"
	"time"
)

func sum3BitValuesMSB(data []byte) int {
	sum := 0
	totalBits := len(data) * 8
	bitPos := 0

	for bitPos+3 <= totalBits {
		byteIndex := bitPos / 8
		bitOffset := bitPos % 8

		var value byte
		if bitOffset <= 5 {
			value = (data[byteIndex] >> (8 - 3 - bitOffset)) & 0x07
		} else {
			bitsInFirstByte := 8 - bitOffset
			bitsInNextByte := 3 - bitsInFirstByte

			value = ((data[byteIndex] & ((1 << bitsInFirstByte) - 1)) << bitsInNextByte) |
				((data[byteIndex+1] >> (8 - bitsInNextByte)) & ((1 << bitsInNextByte) - 1))
		}

		sum += int(value)
		bitPos += 3
	}

	return sum
}

type Service struct {
	farmRepo        Repository
	analysisService analysis.UseCase
}

func (s *Service) GetRices(ctx context.Context, ID *entity.ID) (int, error) {
	farm, err := s.farmRepo.Get(ctx, ID)
	if err != nil {
		return 0, err
	}

	if farm.IsHarvested {
		return 0, errors.New("harvested")
	}

	farm.IsHarvested = true
	farm, err = s.farmRepo.Update(ctx, farm)
	if err != nil {
		return 0, err
	}

	result := sum3BitValuesMSB(farm.Rices)

	return result / 4, nil
}

func (s *Service) Get(ctx context.Context, ID *entity.ID) (*entity.Farm, error) {
	return s.farmRepo.Get(ctx, ID)
}

func (s *Service) GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Farm, error) {
	return s.farmRepo.GetListByUserID(ctx, userID)
}

func (s *Service) GetListByUserIDAndYear(ctx context.Context, userID *entity.ID, year int) ([]*entity.Farm, error) {
	return s.farmRepo.GetListByUserIDAndYear(ctx, userID, year)
}

func (s *Service) GetByUserIDAndYearAndMonth(ctx context.Context, userID *entity.ID, year int, month int8) (*entity.Farm, error) {
	f, err := s.farmRepo.GetByUserIDAndYearAndMonth(ctx, userID, year, month)
	if err != nil {
		if ent.IsNotFound(err) {
			return s.farmRepo.Create(ctx, entity.NewFarm(make([]byte, 14), year, month), userID)
		}
	}

	return f, err
}

func (s *Service) GetOldYearByUserID(ctx context.Context, userID *entity.ID) (int, error) {
	return s.farmRepo.GetOldYearByUserID(ctx, userID)
}

func (s *Service) List(ctx context.Context) ([]*entity.Farm, error) {
	return s.farmRepo.List(ctx)
}

func (s *Service) Create(ctx context.Context, year int, month int8, userID *entity.ID) (*entity.Farm, error) {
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

func (s *Service) GeneralFromHistory(ctx context.Context, userID *entity.ID) ([]*entity.Farm, error) {

	analyses, err := s.analysisService.GetListByUserIDAndIsNotEnd(ctx, userID)

	if err != nil {
		return nil, err
	}

	var score uint8
	farms := make([]*entity.Farm, len(analyses))
	for i, a := range analyses {
		score, err = s.analysisService.GetScore(ctx, &a.Edges.User.ID, a.GithubCreatedAt)
		if err != nil {
			return nil, err
		}
		f, err := s.farmRepo.GetByUserIDAndYearAndMonth(ctx, userID, a.GithubCreatedAt.Year(), int8(a.GithubCreatedAt.Month()))
		if err != nil && ent.IsNotFound(err) {
			f, err = s.Create(ctx, a.GithubCreatedAt.Year(), int8(a.GithubCreatedAt.Month()), userID)
			if err != nil {
				return nil, err
			}
		}

		farms[i], err = s.farmRepo.UpdateDay(ctx, &f.ID, uint8(a.GithubCreatedAt.Day()), score)
		if err != nil {
			return nil, err
		}

		if int8(time.Now().Month()) > f.Month {
			a.IsEnd = true
			err = s.analysisService.SetIsEnd(ctx, &a.ID, true)
		}
	}

	return farms, nil
}

func NewService(farmRepo Repository, analysisService analysis.UseCase) *Service {
	return &Service{
		farmRepo:        farmRepo,
		analysisService: analysisService,
	}
}
