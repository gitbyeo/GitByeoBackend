package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// RootCommunity holds the schema definition for the RootCommunity entity.
type RootCommunity struct {
	ent.Schema
}

// Fields of the RootCommunity.
func (RootCommunity) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Unique(),
		field.String("language").
			NotEmpty().
			Unique().
			Comment("Programming language name (e.g., Go, Python, JavaScript)"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the RootCommunity.
func (RootCommunity) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("sub_communities", SubCommunity.Type),
		edge.To("posts", Post.Type),
	}
}
