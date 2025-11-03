package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"time"
)

// SubCommunity holds the schema definition for the SubCommunity entity.
type SubCommunity struct {
	ent.Schema
}

// Fields of the SubCommunity.
func (SubCommunity) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).StorageKey("id"),
		field.String("subject").NotEmpty().Unique(),
		field.String("subject_real_name").NotEmpty(),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the SubCommunity.
func (SubCommunity) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("root_community", RootCommunity.Type).
			Ref("sub_community").
			Unique().
			Required(),
		edge.To("posts", Post.Type),
	}
}
