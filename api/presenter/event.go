package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID        uuid.UUID      `json:"id"`
	EventID   string         `json:"event_id"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	Public    bool           `json:"public"`
	CreatedAt time.Time      `json:"created_at"`
}

func ToEventResponse(e *entity.Event) *Event {
	if e == nil {
		return nil
	}
	return &Event{
		ID:        e.ID,
		EventID:   e.EventID,
		Type:      e.Type,
		Payload:   e.Payload,
		Public:    e.Public,
		CreatedAt: e.CreatedAt,
	}
}
