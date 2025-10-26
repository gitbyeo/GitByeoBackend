package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
	"time"
)

type Event struct {
	ent.Event
}

func NewEvent(eventID, eventType string, payload map[string]any, createdAt time.Time, public bool) *Event {
	return &Event{
		ent.Event{
			EventID:   eventID,
			Type:      eventType,
			Payload:   payload,
			CreatedAt: createdAt,
			Public:    public,
		},
	}
}
