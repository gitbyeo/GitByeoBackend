package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
	"time"
)

type Event struct {
	ent.Event
}

func NewEvent(eventID string, eventType string, payload map[string]any, public bool, githubCreatedAt time.Time) *Event {
	return &Event{
		Event: ent.Event{
			EventID:         eventID,
			Type:            eventType,
			Payload:         payload,
			Public:          public,
			GithubCreatedAt: githubCreatedAt,
		},
	}
}
