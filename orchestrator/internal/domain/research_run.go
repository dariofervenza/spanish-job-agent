package domain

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

// ResearchRun is one daemon research cycle (#6's `research_runs` table; #17
// owns the semantics). Error carries a SANITIZED class only (never internals);
// Summary is opaque JSON counts text (#17 owns the shape). No updated_at
// column — deliberate (#6 review minor note).
type ResearchRun struct {
	ID        int64
	Status    RunStatus
	StartedAt time.Time
	EndedAt   *time.Time
	Error     *string
	Summary   *string
}
