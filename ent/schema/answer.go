package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"time"
)

// Answer holds the schema definition for the Answer entity.
type Answer struct {
	ent.Schema
}

// Fields of the Answer.
func (Answer) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().StorageKey("id"),
		field.String("context").NotEmpty(),
		field.Int("depth").Default(0).Min(0).Max(1),
		field.Bool("is_selected").Default(false),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the Answer.
func (Answer) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("author", User.Type).
			Ref("answers").
			Unique().
			Required(),
		edge.From("post", Post.Type).
			Ref("answers").
			Unique().
			Required(),

		edge.From("parent", Answer.Type).
			Ref("replies").
			Unique(),

		edge.To("replies", Answer.Type),
	}
}
