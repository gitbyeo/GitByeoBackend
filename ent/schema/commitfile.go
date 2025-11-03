package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// CommitFile holds the schema definition for the CommitFile entity.
type CommitFile struct {
	ent.Schema
}

// Fields of the CommitFile.
func (CommitFile) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().StorageKey("id"),
		field.String("filename").NotEmpty(),
		field.String("status").NotEmpty(),
		field.Int("addition").NonNegative(),
		field.Int("deletion").NonNegative(),
		field.String("patch").NotEmpty(),
	}
}

// Edges of the CommitFile.
func (CommitFile) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("analysis", Analysis.Type).
			Ref("files").
			Unique().
			Required(),
	}
}
