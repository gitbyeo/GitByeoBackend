package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
)

type Rice struct {
	ent.Rice
}

func NewRice(grade int) *Rice {
	return &Rice{
		Rice: ent.Rice{
			Grade: grade,
		},
	}
}
