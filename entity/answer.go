package entity

import (
	"time"

	"github.com/janghanul090801/GitByeo/ent"
)

// Answer is the model entity for the Answer schema.
type Answer struct {
	ent.Answer
}

// NewAnswer creates a new answer.
func NewAnswer(context string, isSelected bool) *Answer {
	return &Answer{
		ent.Answer{
			Context:    context,
			IsSelected: isSelected,
			CreatedAt:  time.Now(),
		},
	}
}
