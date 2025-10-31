package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"time"
)

// Rice holds the schema definition for the Rice entity.
type Rice struct {
	ent.Schema
}

// Fields of the Rice.
func (Rice) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).StorageKey("id"),
		field.Int("grade").NonNegative().Max(5),
		field.Time("created_at").Default(time.Now).StorageKey("created_at"),
	}
}

// Edges of the Rice.
func (Rice) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("farm", Farm.Type).
			Ref("rices").
			Unique().
			Required(),
	}
}
