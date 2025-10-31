package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"

	"github.com/google/uuid"
)

type Answer struct {
	ID         uuid.UUID `json:"id"`
	Context    string    `json:"context"`
	IsSelected bool      `json:"is_selected"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func ToAnswerResponse(a *entity.Answer) *Answer {
	if a == nil {
		return nil
	}
	return &Answer{
		ID:         a.ID,
		Context:    a.Context,
		IsSelected: a.IsSelected,
		CreatedAt:  a.CreatedAt,
		UpdatedAt:  a.UpdatedAt,
	}
}
