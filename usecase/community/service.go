package community

import (
	"context"

	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/ent"
)

type service struct {
	repo Repository
}

// NewService creates a new community service
func NewService(repo Repository) UseCase {
	return &service{repo: repo}
}

// RootCommunity operations - READ ONLY for users
func (s *service) GetRootCommunity(ctx context.Context, id int) (*ent.RootCommunity, error) {
	return s.repo.GetRootCommunity(ctx, id)
}

func (s *service) GetRootCommunityByLanguage(ctx context.Context, language string) (*ent.RootCommunity, error) {
	return s.repo.GetRootCommunityByLanguage(ctx, language)
}

func (s *service) ListRootCommunities(ctx context.Context) ([]*ent.RootCommunity, error) {
	return s.repo.ListRootCommunities(ctx)
}

// SubCommunity operations
func (s *service) CreateSubCommunity(ctx context.Context, rootCommunityID int, subject string) (*ent.SubCommunity, error) {
	return s.repo.CreateSubCommunity(ctx, rootCommunityID, subject)
}

func (s *service) GetSubCommunity(ctx context.Context, id int) (*ent.SubCommunity, error) {
	return s.repo.GetSubCommunity(ctx, id)
}

func (s *service) ListSubCommunitiesByRoot(ctx context.Context, rootCommunityID int) ([]*ent.SubCommunity, error) {
	return s.repo.ListSubCommunitiesByRoot(ctx, rootCommunityID)
}

func (s *service) UpdateSubCommunity(ctx context.Context, id int, subject string) (*ent.SubCommunity, error) {
	return s.repo.UpdateSubCommunity(ctx, id, subject)
}

func (s *service) DeleteSubCommunity(ctx context.Context, id int) error {
	return s.repo.DeleteSubCommunity(ctx, id)
}

// Post operations
func (s *service) CreatePost(ctx context.Context, authorID uuid.UUID, subCommunityID int, name, context string) (*ent.Post, error) {
	return s.repo.CreatePost(ctx, authorID, subCommunityID, name, context)
}

func (s *service) GetPost(ctx context.Context, id int) (*ent.Post, error) {
	// Increment view count when getting a post
	_ = s.repo.IncrementViewCount(ctx, id)
	return s.repo.GetPost(ctx, id)
}

func (s *service) ListPostsBySubCommunity(ctx context.Context, subCommunityID int, limit, offset int) ([]*ent.Post, error) {
	return s.repo.ListPostsBySubCommunity(ctx, subCommunityID, limit, offset)
}

func (s *service) UpdatePost(ctx context.Context, id int, name, context string) (*ent.Post, error) {
	return s.repo.UpdatePost(ctx, id, name, context)
}

func (s *service) DeletePost(ctx context.Context, id int) error {
	return s.repo.DeletePost(ctx, id)
}
