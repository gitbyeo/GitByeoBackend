package entity

import (
	"time"

	"github.com/janghanul090801/GitByeo/ent"
)

// SubCommunity is the model entity for the SubCommunity schema.
type SubCommunity struct {
	ent.SubCommunity
}

// NewSubCommunity creates a new sub community.
func NewSubCommunity(subject string) *SubCommunity {
	return &SubCommunity{
		ent.SubCommunity{
			Subject:   subject,
			CreatedAt: time.Now(),
		},
	}
}
