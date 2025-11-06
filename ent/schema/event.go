package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"time"
)

// Event holds the schema definition for the Event entity.
type Event struct {
	ent.Schema
}

// Fields of the Event.
func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().StorageKey("id"),
		field.String("event_id").Unique(),
		field.String("type").NotEmpty(),
		field.JSON("payload", map[string]any{}),
		field.Time("github_created_at"),
		field.Bool("is_analyzed").Default(false),
		field.Time("created_at").Default(time.Now),
		field.Bool("public"),
	}
}

// Edges of the Event.
func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("actor", User.Type).
			Ref("events").
			Unique(),
		edge.From("repo", Repository.Type).
			Ref("events").
			Unique(),
		edge.From("analysis", Analysis.Type).
			Ref("event").
			Unique(),
	}
}
