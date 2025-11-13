package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"fmt"
	"github.com/google/uuid"
)

// Farm holds the schema definition for the Farm entity.
type Farm struct {
	ent.Schema
}

// Fields of the Farm.
func (Farm) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().StorageKey("id"),

		// 0 : 빈칸, 1~5 : 벼 단계
		field.Bytes("rices").Default([]byte{0}).Validate(func(b []byte) error {
			if len(b) != 14 {
				return fmt.Errorf("rices must be exactly 14 bytes")
			}
			return nil
		}),
		field.Int("year").NonNegative(),
		field.Int8("month").NonNegative(),
		field.Bool("isHarvested").Default(false),
	}
}

// Edges of the Farm.
func (Farm) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("farm").
			Unique().
			Required(),
	}
}
