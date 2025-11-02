package community

import (
	"context"

	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/ent"
)

// Repository is the contract between Repository and usecase
type Repository interface {
	// RootCommunity (Language) operations - READ ONLY for users
	GetRootCommunity(ctx context.Context, id int) (*ent.RootCommunity, error)
	GetRootCommunityByLanguage(ctx context.Context, language string) (*ent.RootCommunity, error)
	ListRootCommunities(ctx context.Context) ([]*ent.RootCommunity, error)

	// SubCommunity (Framework/Library) operations - Users can create/delete
	CreateSubCommunity(ctx context.Context, rootCommunityID int, subject string) (*ent.SubCommunity, error)
	GetSubCommunity(ctx context.Context, id int) (*ent.SubCommunity, error)
	ListSubCommunitiesByRoot(ctx context.Context, rootCommunityID int) ([]*ent.SubCommunity, error)
	UpdateSubCommunity(ctx context.Context, id int, subject string) (*ent.SubCommunity, error)
	DeleteSubCommunity(ctx context.Context, id int) error

	// Post operations
	CreatePost(ctx context.Context, authorID uuid.UUID, subCommunityID int, name, context string) (*ent.Post, error)
	GetPost(ctx context.Context, id int) (*ent.Post, error)
	ListPostsBySubCommunity(ctx context.Context, subCommunityID int, limit, offset int) ([]*ent.Post, error)
	UpdatePost(ctx context.Context, id int, name, context string) (*ent.Post, error)
	DeletePost(ctx context.Context, id int) error
	IncrementViewCount(ctx context.Context, id int) error
}

// UseCase is the contract between HTTP and usecase
type UseCase interface {
	// RootCommunity (Language) operations - READ ONLY for users
	GetRootCommunity(ctx context.Context, id int) (*ent.RootCommunity, error)
	GetRootCommunityByLanguage(ctx context.Context, language string) (*ent.RootCommunity, error)
	ListRootCommunities(ctx context.Context) ([]*ent.RootCommunity, error)

	// SubCommunity (Framework/Library) operations - Users can create/delete
	CreateSubCommunity(ctx context.Context, rootCommunityID int, subject string) (*ent.SubCommunity, error)
	GetSubCommunity(ctx context.Context, id int) (*ent.SubCommunity, error)
	ListSubCommunitiesByRoot(ctx context.Context, rootCommunityID int) ([]*ent.SubCommunity, error)
	UpdateSubCommunity(ctx context.Context, id int, subject string) (*ent.SubCommunity, error)
	DeleteSubCommunity(ctx context.Context, id int) error

	// Post operations
	CreatePost(ctx context.Context, authorID uuid.UUID, subCommunityID int, name, context string) (*ent.Post, error)
	GetPost(ctx context.Context, id int) (*ent.Post, error)
	ListPostsBySubCommunity(ctx context.Context, subCommunityID int, limit, offset int) ([]*ent.Post, error)
	UpdatePost(ctx context.Context, id int, name, context string) (*ent.Post, error)
	DeletePost(ctx context.Context, id int) error
}
