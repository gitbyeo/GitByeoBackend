package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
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
