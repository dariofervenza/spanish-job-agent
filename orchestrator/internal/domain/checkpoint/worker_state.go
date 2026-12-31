// Package checkpoint holds the WorkerState aggregate — #6's `worker_state`
// table (one daemon checkpoint row per portal AND the reserved '#'-prefixed
// non-portal keys; #17 owns the cadence + semantics).
package checkpoint

import "time"

// WorkerState is one daemon checkpoint row (#6's `worker_state` table; #17
// owns the cadence + semantics). Portal is a free-form checkpoint key: one row
// per portal AND reserved non-portal keys namespaced with a '#' prefix (e.g.
// "#cycle" for #17's cycle-level state — #6's accommodation closing #17's
// OQ-2 without a schema amendment). Cursor and TokenBucket are opaque JSON
// text (#17/#11 own their semantics; the bucket resumes drained per #11).
type WorkerState struct {
	Portal      string
	Cursor      string
	TokenBucket *string
	LastRunAt   *time.Time
	UpdatedAt   time.Time
}
