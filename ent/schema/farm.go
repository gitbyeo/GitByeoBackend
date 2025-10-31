package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
)

// Farm holds the schema definition for the Farm entity.
type Farm struct {
	ent.Schema
}

// Fields of the Farm.
func (Farm) Fields() []ent.Field {
	return []ent.Field{}
}

// Edges of the Farm.
func (Farm) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("farm").
			Unique().
			Required(),
		edge.To("rices", Rice.Type),
	}
}
