package entity

import (
	"github.com/GitByeo/GitByeoBackend/ent"
)

type Answer struct {
	ent.Answer
}

func NewAnswer(context string, isSelected bool) *Answer {
	return &Answer{
		Answer: ent.Answer{
			Context:    context,
			IsSelected: isSelected,
		},
	}
}
