package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"time"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().StorageKey("id"),
		field.Int("github_id").Unique(),
		field.String("github_login").NotEmpty(),
		field.String("github_name").Nillable().Optional(),
		field.String("github_email").Nillable().Optional(),
		field.String("github_avatar_url").NotEmpty(),
		field.String("github_access_token").NotEmpty().Sensitive(),
		field.String("github_bio").Nillable().Optional(),
		field.String("github_html_url").NotEmpty(),
		field.Time("github_created_at"),
		field.Int("badge").Default(1).NonNegative(),
		field.Int("rice").Default(0).NonNegative(),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("farm", Farm.Type),
		edge.To("events", Event.Type),
		edge.To("posts", Post.Type),
		edge.To("answers", Answer.Type),
		edge.To("analysis", Analysis.Type),
		edge.To("feedback", Feedback.Type),
		edge.From("mentioned", Feedback.Type).
			Ref("mention"),
		edge.To("comments", Comment.Type),
	}
}
