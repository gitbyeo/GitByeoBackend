package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Feedback holds the schema definition for the Feedback entity.
type Feedback struct {
	ent.Schema
}

// Fields of the Feedback.
func (Feedback) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).StorageKey("id"),
		field.String("context").NotEmpty(),
		field.Int("depth").Default(0).Min(0).Max(1),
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
	}
}
