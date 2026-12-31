// Package research holds the ResearchRun aggregate — #6's `research_runs`
// table (one daemon research cycle; #17 owns the semantics).
package research

import "time"

// RunStatus is a research run's lifecycle state, pinned by #6's
// `research_runs.status` CHECK constraint. The daemon (#17) owns the
// transitions; storage persists state faithfully.
type RunStatus string

// The run lifecycle states #6's research_runs.status CHECK allows.
const (
	RunRunning   RunStatus = "running"
	RunCompleted RunStatus = "completed"
	RunFailed    RunStatus = "failed"
)

// Run is one daemon research cycle (#6's `research_runs` table; #17
// owns the semantics; the domain root re-exports it as `ResearchRun` — the
// spec's name). Error carries a SANITIZED class only (never internals);
// Summary is opaque JSON counts text (#17 owns the shape). No updated_at
// column — deliberate (#6 review minor note).
type Run struct {
	ID        int64
	Status    RunStatus
	StartedAt time.Time
	EndedAt   *time.Time
	Error     *string
	Summary   *string
}
