package analysis

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/usecase/commitfile"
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

func (s *Service) SetIsPublic(ctx context.Context, ID *entity.ID, isPublic bool) error {
	return s.analysisRepo.SetIsPublic(ctx, ID, isPublic)
}

func NewService(analysisRepo Repository, commitFileRepo commitfile.Repository) *Service {
	return &Service{
		analysisRepo:   analysisRepo,
		commitFileRepo: commitFileRepo,
	}
}
