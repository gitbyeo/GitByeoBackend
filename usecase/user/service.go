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
func NewService(r Repository) *Service {
	return &Service{
		repo: r,
	}
}

// GetUser Get a user by ID
func (s *Service) GetUser(ctx context.Context, id *entity.ID) (*entity.User, error) {
	return s.repo.Get(ctx, id)
}

// GetUserByGithubID Get a user by GitHub ID
func (s *Service) GetUserByGithubID(ctx context.Context, id int) (*entity.User, error) {
	return s.repo.GetByGithubID(ctx, id)
}

// ListUsers List users
func (s *Service) ListUsers(ctx context.Context) ([]*entity.User, error) {
	return s.repo.List(ctx)
}

// CreateUser Create a user
func (s *Service) CreateUser(ctx context.Context, githubID int, githubLogin, githubAvatarUrl, githubAccessToken, githubHtmlUrl string, githubName, githubEmail, githubBio *string, githubCreatedAt time.Time) (*entity.User, error) {

	_, err := s.repo.GetByGithubID(ctx, githubID)
	if err == nil {
		return nil, entity.ErrGithubIDAlreadyRegistered
	}

	e, err := entity.NewUser(githubID, githubLogin, githubAvatarUrl, githubAccessToken, githubHtmlUrl, githubName, githubEmail, githubBio, githubCreatedAt)
	if err != nil {
		return e, err
	}
	return s.repo.Create(ctx, e)
}

// UpdateUser Update a user
func (s *Service) UpdateUser(ctx context.Context, e *entity.User) (*entity.User, error) {

	e.UpdatedAt = time.Now()
	return s.repo.Update(ctx, e)
}

// DeleteUser Delete a user
func (s *Service) DeleteUser(ctx context.Context, id *entity.ID) error {
	u, err := s.GetUser(ctx, id)
	if u == nil {
		return entity.ErrNotFound
	}
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}
