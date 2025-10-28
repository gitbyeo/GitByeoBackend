package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"time"
)

// RootCommunity holds the schema definition for the RootCommunity entity.
type RootCommunity struct {
	ent.Schema
}

// Fields of the RootCommunity.
func (RootCommunity) Fields() []ent.Field {
	return []ent.Field{
		field.String("language").NotEmpty(),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the RootCommunity.
func (RootCommunity) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("sub_community", SubCommunity.Type),
	}
}
