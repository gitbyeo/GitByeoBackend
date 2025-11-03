package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"time"
)

// Analysis holds the schema definition for the Analysis entity.
type Analysis struct {
	ent.Schema
}

// Fields of the Analysis.
func (Analysis) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().StorageKey("id"),
		field.String("context").NotEmpty(), // ai 설명
		field.String("commit_message"),
		field.String("repository_name").NotEmpty(),
		field.String("branch_name").NotEmpty(),
		field.Int("additions").NonNegative(),
		field.Int("deletions").NonNegative(),
		field.Bool("is_public").Default(true),
		field.Bool("is_analyzed").Default(false),
		field.Time("github_created_at"),
		field.Time("created_at").Default(time.Now).StorageKey("created_at"),
	}
}

// Edges of the Analysis.
func (Analysis) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("analysis").
			Unique().
			Required(),
		edge.To("event", Event.Type).
			Unique().Required(),
		edge.To("files", CommitFile.Type),
		edge.To("feedback", Feedback.Type),
	}
}
