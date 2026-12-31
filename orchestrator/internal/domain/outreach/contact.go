package outreach

import "time"

// ContactStatus is a contact's outreach lifecycle state. The value set is
// pinned by #6's `contacts.status` CHECK constraint; #19 owns the transitions
// and the dedup/cooldown rules (consumer logic), not the set. Terminal states
// (rejected/ghosted) are never re-outreached (#19).
type ContactStatus string

// The outreach lifecycle states #6's contacts.status CHECK allows.
const (
	ContactProposed  ContactStatus = "proposed"
	ContactSent      ContactStatus = "sent"
	ContactReplied   ContactStatus = "replied"
	ContactInterview ContactStatus = "interview"
	ContactOffer     ContactStatus = "offer"
	ContactRejected  ContactStatus = "rejected"
	ContactGhosted   ContactStatus = "ghosted"
)

// Contact is a tracked decision-maker (#6's `contacts` table) — the aggregate
// that supersedes the foundation's Outreach sketch. NormalizedEmail is the
// global dedup key, recomputed by the repository on every write (#6 BD 18).
// Lifecycle + tracking fields (Status, DraftID, ContactedAt, LastOutreachAt,
// OutcomeNotes) belong to #19/#21: a rediscovery must never reset them.
// Evidence is opaque JSON text (#9 owns the F12 evidence shape); the domain
// never serializes.
type Contact struct {
	ID              int64
	CompanyID       int64
	Name            *string
	Email           string
	NormalizedEmail string
	EligibleRole    string
	Evidence        string
	Status          ContactStatus
	DraftID         *int64
	ContactedAt     *time.Time
	LastOutreachAt  *time.Time
	OutcomeNotes    *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
