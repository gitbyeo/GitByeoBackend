package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"

	"github.com/google/uuid"
)

type RootCommunity struct {
	ID               uuid.UUID `json:"id"`
	Language         string    `json:"language"`
	LanguageRealName string    `json:"language_real_name"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func ToRootCommunityResponse(rc *entity.RootCommunity) *RootCommunity {
	if rc == nil {
		return nil
	}
	return &RootCommunity{
		ID:               rc.ID,
		Language:         rc.Language,
		LanguageRealName: rc.LanguageRealName,
		CreatedAt:        rc.CreatedAt,
		UpdatedAt:        rc.UpdatedAt,
	}
}
