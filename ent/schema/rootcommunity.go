package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"time"
)

// RootCommunity holds the schema definition for the RootCommunity entity.
type RootCommunity struct {
	ent.Schema
}

// Fields of the RootCommunity.
func (RootCommunity) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).StorageKey("id"),
		field.String("language").NotEmpty().Unique(),
		field.String("language_real_name").NotEmpty(),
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
