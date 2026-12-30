package domain

import "time"

// OutreachStatus is an outreach's lifecycle state. The value set is pinned by
// #6's `contacts.status` CHECK constraint; #19 owns the transitions and the
// dedup/cooldown rules (consumer logic), not the set. Terminal states
// (rejected/ghosted) are never re-outreached (#19).
type OutreachStatus string

// The outreach lifecycle states #6's contacts.status CHECK allows.
const (
	OutreachProposed  OutreachStatus = "proposed"
	OutreachSent      OutreachStatus = "sent"
	OutreachReplied   OutreachStatus = "replied"
	OutreachInterview OutreachStatus = "interview"
	OutreachOffer     OutreachStatus = "offer"
	OutreachRejected  OutreachStatus = "rejected"
	OutreachGhosted   OutreachStatus = "ghosted"
)

// Outreach records contact with a company about a draft. Contract-level
// only: #19 owns the transition rules, dedup window, and tracking; #21
// records sent outcomes.
type Outreach struct {
	ID           string
	CompanyID    string
	DraftID      string
	ContactedAt  time.Time
	Status       OutreachStatus
	OutcomeNotes string
}
