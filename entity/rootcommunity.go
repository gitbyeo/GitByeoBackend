package entity

import (
	"time"

	"github.com/janghanul090801/GitByeo/ent"
)

// RootCommunity is the model entity for the RootCommunity schema.
type RootCommunity struct {
	ent.RootCommunity
}

// NewRootCommunity creates a new root community.
func NewRootCommunity(language string) *RootCommunity {
	return &RootCommunity{
		ent.RootCommunity{
			Language:  language,
			CreatedAt: time.Now(),
		},
	}
}
