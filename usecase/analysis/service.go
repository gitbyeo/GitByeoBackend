package analysis

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/usecase/commitfile"
	"time"
)

type Service struct {
	analysisRepo   Repository
	commitFileRepo commitfile.Repository
}

func (s *Service) HasCommitOnDate(ctx context.Context, ID *entity.ID, day time.Time) (bool, error) {
	list, err := s.analysisRepo.GetListByUserIDAndDay(ctx, ID, day)
	if err != nil {
		return false, err
	}

	return len(list) > 0, nil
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

	var score uint8

	analyses, err := s.analysisRepo.GetListByUserIDAndDay(ctx, userID, day)
	if err != nil {
		return 0, err
	}

	score = uint8(len(analyses) / 2)

	for _, analysis := range analyses {
		if analysis.Additions > 500 {
			score++
		}
	}

	if score > 5 {
		score = 5
	}

	return score, nil
}

func NewService(analysisRepo Repository, commitFileRepo commitfile.Repository) *Service {
	return &Service{
		analysisRepo:   analysisRepo,
		commitFileRepo: commitFileRepo,
	}
}
