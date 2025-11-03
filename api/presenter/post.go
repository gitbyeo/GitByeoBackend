package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"

	"github.com/google/uuid"
)

type Post struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Context   string    `json:"context"`
	ViewCount int       `json:"view_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToPostResponse(p *entity.Post) *Post {
	if p == nil {
		return nil
	}
	return &Post{
		ID:        p.ID,
		Name:      p.Name,
		Context:   p.Context,
		ViewCount: p.ViewCount,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}
