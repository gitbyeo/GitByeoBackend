package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
)

type RootCommunity struct {
	ent.RootCommunity
}

func NewRootCommunity(language string) *RootCommunity {
	return &RootCommunity{
		RootCommunity: ent.RootCommunity{
			Language: language,
		},
	}
}
