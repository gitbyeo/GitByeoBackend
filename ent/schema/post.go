package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Post holds the schema definition for the Post entity.
type Post struct {
	ent.Schema
}

// Fields of the Post.
func (Post) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Unique(),
		field.Text("content").
			NotEmpty().
			Comment("Post content"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Post.
func (Post) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("root_community", RootCommunity.Type).
			Ref("posts").
			Unique(),
		edge.From("sub_community", SubCommunity.Type).
			Ref("posts").
			Unique(),
		edge.From("author", User.Type).
			Ref("posts").
			Required().
			Unique(),
		edge.To("comments", Comment.Type),
		edge.To("answers", Answer.Type),
	}
}
