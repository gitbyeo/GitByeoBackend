package presenter

import (
	"github.com/google/uuid"
	"time"
)

type Event struct {
	ID        uuid.UUID      `json:"id"`
	EventID   string         `json:"event_id"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	CreatedAt time.Time      `json:"created_at"`
	Public    bool           `json:"public"`
}

func NewEvent(id uuid.UUID, eventID string, eventType string, payload map[string]any, createdAt time.Time, public bool) *Event {
	return &Event{
		ID:        id,
		EventID:   eventID,
		Type:      eventType,
		Payload:   payload,
		CreatedAt: createdAt,
		Public:    public,
	}
}
