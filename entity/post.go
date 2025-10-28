package entity

import (
	"time"

	"github.com/janghanul090801/GitByeo/ent"
)

// Post is the model entity for the Post schema.
type Post struct {
	ent.Post
}

// NewPost creates a new post.
func NewPost(name string, context string, viewCount int) *Post {
	return &Post{
		ent.Post{
			Name:      name,
			Context:   context,
			ViewCount: viewCount,
			CreatedAt: time.Now(),
		},
	}
}
