package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
)

type SubCommunity struct {
	ent.SubCommunity
}

func NewSubCommunity(subject string) *SubCommunity {
	return &SubCommunity{
		SubCommunity: ent.SubCommunity{
			Subject: subject,
		},
	}
}
