package presenter

import (
	"github.com/google/uuid"
	"time"
)

type Post struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Context   string    `json:"context"`
	ViewCount int       `json:"view_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewPost(id uuid.UUID, name string, context string, viewCount int, createdAt time.Time, updatedAt time.Time) *Post {
	return &Post{
		ID:        id,
		Name:      name,
		Context:   context,
		ViewCount: viewCount,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}
