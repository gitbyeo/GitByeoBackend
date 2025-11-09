package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// SubCommunity holds the schema definition for the SubCommunity entity.
type SubCommunity struct {
	ent.Schema
}

// Fields of the SubCommunity.
func (SubCommunity) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Unique(),
		field.String("subject").
			NotEmpty().
			Comment("Framework or library name (e.g., Fiber, React, Django)"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the SubCommunity.
func (SubCommunity) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("root_community", RootCommunity.Type).
			Ref("sub_communities").
			Required().
			Unique(),
		edge.To("posts", Post.Type),
	}
}

// Indexes of the SubCommunity.
func (SubCommunity) Indexes() []ent.Index {
	return []ent.Index{
		// Composite unique index on (root_community_id, subject)
		index.Fields("subject").
			Edges("root_community").
			Unique(),
	}
}
