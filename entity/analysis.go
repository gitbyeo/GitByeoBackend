package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
)

type Analysis struct {
	ent.Analysis
}

func NewAnalysis(context string, additions int, deletions int) *Analysis {
	return &Analysis{
		Analysis: ent.Analysis{
			Context:   context,
			Additions: additions,
			Deletions: deletions,
		},
	}
}
