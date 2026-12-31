package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ResearchRun holds the schema definition for the ResearchRun entity — #6's
// `research_runs` table (one daemon research cycle; #17 owns the semantics).
// Typed enum replaces the old DB CHECK constraint (owner amendment 2026-12-31).
// Error carries a SANITIZED class only (never internals); Summary is opaque
// JSON counts text (#17 owns the shape). No updated_at column — deliberate (#6
// review minor note).
type ResearchRun struct {
	ent.Schema
}

// Fields of the ResearchRun.
func (ResearchRun) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("status").Values("running", "completed", "failed"),
		field.Time("started_at"),
		field.Time("ended_at").Optional(),
		field.String("error").Optional(),
		field.String("summary").Optional(),
	}
}

// Edges of the ResearchRun — the "has many" (O2M) side for ActionProposal.run;
// the run_id FK lands ON action_proposals (the child's edge.From back-reference).
func (ResearchRun) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("proposals", ActionProposal.Type),
	}
}
