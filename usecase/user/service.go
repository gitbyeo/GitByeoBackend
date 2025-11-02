package user

import (
	"context"
	"time"

	"github.com/janghanul090801/GitByeo/entity"
)

// Service interface
type Service struct {
	repo Repository
}

// NewService create a new use case
func NewService(r Repository) UseCase {
	return &Service{
		repo: r,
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
	return s.repo.Create(ctx, e)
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
