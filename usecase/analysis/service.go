package analysis

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/usecase/commitfile"
	"math/rand/v2"
	"time"
)

type Service struct {
	analysisRepo   Repository
	commitFileRepo commitfile.Repository
}

func (s *Service) GetFilesByID(ctx context.Context, ID *entity.ID) ([]*entity.CommitFile, error) {
	return s.commitFileRepo.GetListByAnalysisID(ctx, ID)
}

func (s *Service) Get(ctx context.Context, ID *entity.ID) (*entity.Analysis, error) {
	return s.analysisRepo.Get(ctx, ID)
}

func (s *Service) GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error) {
	return s.analysisRepo.GetListByUserID(ctx, userID)
}

func (s *Service) GetListByUserIDAndIsNotEnd(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error) {
	return s.analysisRepo.GetListByUserIDAndIsNotEnd(ctx, userID)
}

func (s *Service) SetIsPublic(ctx context.Context, ID *entity.ID, isPublic bool) error {
	return s.analysisRepo.SetIsPublic(ctx, ID, isPublic)
}

func (s *Service) SetIsEnd(ctx context.Context, ID *entity.ID, isEnd bool) error {
	return s.analysisRepo.SetIsEnd(ctx, ID, isEnd)
}

func (s *Service) GetScore(ctx context.Context, userID *entity.ID, day time.Time) (uint8, error) {

	_, err := s.analysisRepo.GetListByUserIDAndDay(ctx, userID, day)
	if err != nil {
		return 0, err
	}

	return uint8(rand.IntN(5) + 1), nil
}

func NewService(analysisRepo Repository, commitFileRepo commitfile.Repository) *Service {
	return &Service{
		analysisRepo:   analysisRepo,
		commitFileRepo: commitFileRepo,
	}
}
