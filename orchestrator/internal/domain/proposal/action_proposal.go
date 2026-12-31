// Package proposal holds the ActionProposal aggregate — #6's
// `action_proposals` audit table (#10 owns the allowlist + gate).
package proposal

import "time"

// ActionProposal is one model-proposed action and its gate verdict
// (#6's `action_proposals` audit table; #10 owns the allowlist + gate).
// Persisted for audit: an unattended run must be observable — what the model
// proposed, whether the allowlist gate allowed it, and what happened. Payload
// is opaque JSON text and never carries secrets/profile/CV content (producers
// sanitize before persisting). RunID NULL is legal (#10's non-run proposals);
// a denied row has no outcome. No updated_at — #10's RecordOutcome updates
// in place (a known choice, not an oversight).
type ActionProposal struct {
	ID           int64
	RunID        *int64
	ActionType   string
	Payload      string
	GateDecision string
	GateReason   *string
	Outcome      *string
	CreatedAt    time.Time
}
