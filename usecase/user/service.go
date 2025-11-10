package user

import (
	"context"
	"github.com/janghanul090801/GitByeo/usecase/farm"
	"github.com/janghanul090801/GitByeo/usecase/github"
	"time"

	"github.com/janghanul090801/GitByeo/entity"
)

// Service interface
type Service struct {
	repo          Repository
	farmService   farm.UseCase
	githubService github.UseCase
}

// NewService create a new use case
func NewService(r Repository, farmService farm.UseCase, githubService github.UseCase) UseCase {
	return &Service{
		repo:          r,
		farmService:   farmService,
		githubService: githubService,
	}
}

// Get a user by ID
func (s *Service) Get(ctx context.Context, id *entity.ID) (*entity.User, error) {
	return s.repo.Get(ctx, id)
}

// GetByGithubID Get a user by GitHub ID
func (s *Service) GetByGithubID(ctx context.Context, id int) (*entity.User, error) {
	return s.repo.GetByGithubID(ctx, id)
}

// List users
func (s *Service) List(ctx context.Context) ([]*entity.User, error) {
	return s.repo.List(ctx)
}

// Create a user
func (s *Service) Create(ctx context.Context, githubID int, githubLogin, githubAvatarUrl, githubAccessToken, githubHtmlUrl string, githubName, githubEmail, githubBio *string, githubCreatedAt time.Time) (*entity.User, error) {

	ex, err := s.repo.GetByGithubID(ctx, githubID)
	if err == nil {
		return ex, err
	}

	e := entity.NewUser(githubID, githubLogin, githubName, githubEmail, githubAvatarUrl, githubAccessToken, githubBio, githubHtmlUrl, githubCreatedAt)
	e, err = s.repo.Create(ctx, e)
	if err != nil {
		return nil, err
	}

	err = s.githubService.LoadFromGithub(ctx, e)
	if err != nil {
		return nil, err
	}

	err = s.githubService.SaveCommitDetail(ctx, &e.ID)
	if err != nil {
		return nil, err
	}

	_, err = s.farmService.GeneralFromHistory(ctx, &e.ID)
	if err != nil {
		return nil, err
	}

	return e, nil
}

// Update a user
func (s *Service) Update(ctx context.Context, e *entity.User) (*entity.User, error) {
	return s.repo.Update(ctx, e)
}

// Delete a user
func (s *Service) Delete(ctx context.Context, id *entity.ID) error {
	u, err := s.Get(ctx, id)
	if u == nil {
		return err
	}
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}
