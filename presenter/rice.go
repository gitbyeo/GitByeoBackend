package presenter

import (
	"github.com/google/uuid"
	"time"
)

type Rice struct {
	ID        uuid.UUID `json:"id"`
	Grade     int       `json:"grade"`
	CreatedAt time.Time `json:"created_at"`
}

func NewRice(id uuid.UUID, grade int, createdAt time.Time) *Rice {
	return &Rice{
		ID:        id,
		Grade:     grade,
		CreatedAt: createdAt,
	}
}
