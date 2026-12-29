package entity

import (
	"github.com/GitByeo/GitByeoBackend/ent"
)

type Feedback struct {
	ent.Feedback
}

func NewFeedback(content string) *Feedback {
	return &Feedback{
		ent.Feedback{
			Content: content,
		},
	}
}
