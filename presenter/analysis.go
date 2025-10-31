package presenter

import (
	"github.com/google/uuid"
	"time"
)

type Analysis struct {
	ID        uuid.UUID `json:"id"`
	Context   string    `json:"context"`
	Additions int       `json:"additions"`
	Deletions int       `json:"deletions"`
	CreatedAt time.Time `json:"created_at"`
}

func NewAnalysis(id uuid.UUID, context string, additions int, deletions int, createdAt time.Time) *Analysis {
	return &Analysis{
		ID:        id,
		Context:   context,
		Additions: additions,
		Deletions: deletions,
		CreatedAt: createdAt,
	}
}
