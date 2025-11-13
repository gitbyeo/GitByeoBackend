package community

import (
	"context"

	"github.com/janghanul090801/GitByeo/entity"
)

// Reader root community reader
type RootCommunityReader interface {
	Get(ctx context.Context, id *entity.ID) (*entity.RootCommunity, error)
	GetByLanguage(ctx context.Context, language string) (*entity.RootCommunity, error)
	List(ctx context.Context) ([]*entity.RootCommunity, error)
}

// Writer root community writer
type RootCommunityWriter interface {
	Create(ctx context.Context, e *entity.RootCommunity) (*entity.RootCommunity, error)
	Update(ctx context.Context, e *entity.RootCommunity) (*entity.RootCommunity, error)
	Delete(ctx context.Context, id *entity.ID) error
}

// RootCommunityRepository interface
type RootCommunityRepository interface {
	RootCommunityReader
	RootCommunityWriter
}

// Reader sub community reader
type SubCommunityReader interface {
	Get(ctx context.Context, id *entity.ID) (*entity.SubCommunity, error)
	GetByLanguageAndSubject(ctx context.Context, language, subject string) (*entity.SubCommunity, error)
	ListByLanguage(ctx context.Context, language string) ([]*entity.SubCommunity, error)
}

// Writer sub community writer
type SubCommunityWriter interface {
	Create(ctx context.Context, e *entity.SubCommunity) (*entity.SubCommunity, error)
	Update(ctx context.Context, e *entity.SubCommunity) (*entity.SubCommunity, error)
	Delete(ctx context.Context, id *entity.ID) error
}

// SubCommunityRepository interface
type SubCommunityRepository interface {
	SubCommunityReader
	SubCommunityWriter
}

// Reader post reader
type PostReader interface {
	Get(ctx context.Context, id *entity.ID) (*entity.Post, error)
	ListByRootCommunity(ctx context.Context, language string) ([]*entity.Post, error)
	ListBySubCommunity(ctx context.Context, language, subject string) ([]*entity.Post, error)
}

// Writer post writer
type PostWriter interface {
	Create(ctx context.Context, e *entity.Post) (*entity.Post, error)
	Update(ctx context.Context, e *entity.Post) (*entity.Post, error)
	Delete(ctx context.Context, id *entity.ID) error
}

// PostRepository interface
type PostRepository interface {
	PostReader
	PostWriter
}

// Reader comment reader
type CommentReader interface {
	Get(ctx context.Context, id *entity.ID) (*entity.Comment, error)
	ListByPost(ctx context.Context, postID entity.ID) ([]*entity.Comment, error)
}

// Writer comment writer
type CommentWriter interface {
	Create(ctx context.Context, e *entity.Comment) (*entity.Comment, error)
	Update(ctx context.Context, e *entity.Comment) (*entity.Comment, error)
	Delete(ctx context.Context, id *entity.ID) error
	IsSelectedToTrue(ctx context.Context, id *entity.ID) (*entity.Comment, error)
}

// CommentRepository interface
type CommentRepository interface {
	CommentReader
	CommentWriter
}
