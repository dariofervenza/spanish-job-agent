// Package outreach holds the Draft and Outreach aggregates and their
// CHECK-pinned lifecycle statuses + draft languages. Pure data.
package outreach

import "time"

// Status is an outreach's lifecycle state. The value set is pinned by
// #6's `contacts.status` CHECK constraint; #19 owns the transitions and the
// dedup/cooldown rules (consumer logic), not the set. Terminal states
// (rejected/ghosted) are never re-outreached (#19).
type Status string

// The outreach lifecycle states #6's contacts.status CHECK allows.
const (
	OutreachProposed  Status = "proposed"
	OutreachSent      Status = "sent"
	OutreachReplied   Status = "replied"
	OutreachInterview Status = "interview"
	OutreachOffer     Status = "offer"
	OutreachRejected  Status = "rejected"
	OutreachGhosted   Status = "ghosted"
)

// Outreach records contact with a company about a draft. Contract-level
// only: #19 owns the transition rules, dedup window, and tracking; #21
// records sent outcomes.
type Outreach struct {
	ID           string
	CompanyID    string
	DraftID      string
	ContactedAt  time.Time
	Status       Status
	OutcomeNotes string
}
