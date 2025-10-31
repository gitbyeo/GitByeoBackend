package presenter

import (
	"github.com/google/uuid"
	"time"
)

type Answer struct {
	ID         uuid.UUID `json:"id"`
	Context    string    `json:"context"`
	IsSelected bool      `json:"is_selected"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func NewAnswer(id uuid.UUID, context string, isSelected bool, createdAt time.Time, updatedAt time.Time) *Answer {
	return &Answer{
		ID:         id,
		Context:    context,
		IsSelected: isSelected,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}
}
