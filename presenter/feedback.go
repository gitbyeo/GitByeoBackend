package presenter

import (
	"github.com/google/uuid"
)

type Feedback struct {
	ID      uuid.UUID `json:"id"`
	Context string    `json:"context"`
}

func NewFeedback(id uuid.UUID, context string) *Feedback {
	return &Feedback{
		ID:      id,
		Context: context,
	}
}
