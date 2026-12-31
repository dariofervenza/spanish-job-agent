package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ActionProposal holds the schema definition for the ActionProposal entity —
// #6's `action_proposals` audit table (#10 owns the allowlist + gate).
// Persisted for audit: an unattended run must be observable — what the model
// proposed, whether the gate allowed it, and what happened. Payload is opaque
// JSON text and never carries secrets/profile/CV content (producers sanitize
// before persisting). RunID NULL is legal (#10's non-run proposals) — the run
// edge is optional by default, so run_id is nullable. A denied row has no
// outcome. No updated_at — #10's RecordOutcome updates in place (a known choice,
// not an oversight).
type ActionProposal struct {
	ent.Schema
}

// Indexes of the ActionProposal — #6's DDL index on the run FK
// (CREATE INDEX action_proposals_run_idx ON action_proposals(run_id);
// ListByRun queries it). Restored 2026-12-31: index.Fields names the DECLARED
// run_id column (the earlier drop targeted index.Edges, which resolves the
// relation as O2M).
func (ActionProposal) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("run_id"),
	}
}

// Fields of the ActionProposal. run_id is the declared optional FK column to
// research_runs (a non-run proposal has NULL run_id); the run edge's .Field()
// links the REFERENCES to it. gate_decision + outcome are typed enums
// (restoring #6's CHECK constraints — allowed/denied, executed/failed/skipped
// — as Ent enums; the repository mapper validates + converts).
func (ActionProposal) Fields() []ent.Field {
	return []ent.Field{
		field.Int("run_id").Optional(),
		field.String("action_type"),
		field.String("payload"),
		field.Enum("gate_decision").Values("allowed", "denied"),
		field.String("gate_reason").Optional(),
		field.Enum("outcome").Values("executed", "failed", "skipped").Optional(),
		field.Time("created_at"),
	}
}

// Edges of the ActionProposal — edge.From("run") is the "belongs to" (M2O)
// side, so run_id lands ON action_proposals; .Ref("proposals") links to
// ResearchRun's edge.To, .Unique() marks the M2O. Edges are OPTIONAL by default,
// so a non-run proposal has NULL run_id.
func (ActionProposal) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("run", ResearchRun.Type).Ref("proposals").Unique().Field("run_id"),
	}
}
