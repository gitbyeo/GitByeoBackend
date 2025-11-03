package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"time"
)

// Feedback holds the schema definition for the Feedback entity.
type Feedback struct {
	ent.Schema
}

// Fields of the Feedback.
func (Feedback) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().StorageKey("id"),
		field.String("content").NotEmpty(),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the Feedback.
func (Feedback) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("author", User.Type).
			Ref("feedback").
			Unique().
			Required(),

		edge.From("parent", Feedback.Type).
			Ref("replies").
			Unique(),

		edge.To("replies", Feedback.Type),

		edge.From("analysis", Analysis.Type).
			Ref("feedback").
			Unique().
			Required(),

		edge.To("mention", User.Type).Unique(),
	}
}
