package presenter

import (
	"github.com/google/uuid"
	"time"
)

type RootCommunity struct {
	ID               uuid.UUID `json:"id"`
	Language         string    `json:"language"`
	LanguageRealName string    `json:"language_real_name"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func NewRootCommunity(id uuid.UUID, language string, languageRealName string, createdAt time.Time, updatedAt time.Time) *RootCommunity {
	return &RootCommunity{
		ID:               id,
		Language:         language,
		LanguageRealName: languageRealName,
		CreatedAt:        createdAt,
		UpdatedAt:        updatedAt,
	}
}
