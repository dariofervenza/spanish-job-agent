package schema

import (
	entsql "entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// WorkerState holds the schema definition for the WorkerState entity — #6's
// `worker_state` table (one daemon checkpoint row; #17 owns the cadence +
// semantics). OWNER AMENDMENT (2026-12-31): #6's `portal TEXT PRIMARY KEY`
// becomes an int autoincrement id + a UNIQUE portal — Ent requires an int id.
// Portal stays the dedup key: one row per portal AND reserved '#'-prefixed
// non-portal keys for cycle-level state (#17's OQ-2). Cursor and TokenBucket
// are opaque JSON text (#17/#11 own their semantics).
type WorkerState struct {
	ent.Schema
}

// Annotations — #6's table name is `worker_state` (singular); Ent's default
// pluralization would rename it to `worker_states`. The spec's table name
// wins (the tests, the privacy column scan, and the spec's DDL all name it).
func (WorkerState) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entsql.Table("worker_state"),
	}
}

// Fields of the WorkerState.
func (WorkerState) Fields() []ent.Field {
	return []ent.Field{
		field.String("portal").Unique(),
		field.String("cursor").Default("{}"),
		field.String("token_bucket").Optional(),
		field.Time("last_run_at").Optional(),
		field.Time("updated_at"),
	}
}
