package entity

import "github.com/janghanul090801/GitByeo/ent"

type Farm struct {
	ent.Farm
}

func NewFarm() *Farm {
	return &Farm{
		Farm: ent.Farm{},
	}
}
