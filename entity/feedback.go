package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
)

type Feedback struct {
	ent.Feedback
}

func NewFeedback(context string) *Feedback {
	return &Feedback{
		ent.Feedback{
			Context: context,
		},
	}
}
