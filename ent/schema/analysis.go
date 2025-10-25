package schema

import "entgo.io/ent"

// Analysis holds the schema definition for the Analysis entity.
type Analysis struct {
	ent.Schema
}

// Fields of the Analysis.
func (Analysis) Fields() []ent.Field {
	return nil
}

// Edges of the Analysis.
func (Analysis) Edges() []ent.Edge {
	return nil
}
