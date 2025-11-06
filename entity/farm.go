package entity

import "github.com/janghanul090801/GitByeo/ent"

type Farm struct {
	ent.Farm
}

func NewFarm(rices []byte, year int, month int8) *Farm {
	return &Farm{
		Farm: ent.Farm{
			Rices: rices,
			Year:  year,
			Month: month,
		},
	}
}
