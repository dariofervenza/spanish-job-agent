// Package outreach holds the Draft and Contact aggregates and their
// CHECK-pinned lifecycle statuses + draft languages. Pure data.
package outreach

import "time"

// Language is a draft's language. The values are pinned by #6's
// `drafts.language` CHECK — IN ('es','en'), LOWERCASE — and #20's
// language-matching requirement (a draft is never stored outside es|en;
// detection's `other` is resolved to one of these before the draft exists).
// A named type so the storage CHECK and the drafting contract have one
// source in Go instead of two bare-string literals.
type Language string

// The two languages #6's drafts.language CHECK allows (lowercase).
const (
	LanguageES Language = "es"
	LanguageEN Language = "en"
)

// DraftStatus is a draft's lifecycle state. The value set is pinned by #6's
// `drafts.status` CHECK constraint; #20 (generation) and #21 (approval/send)
// own the transitions (consumer logic), not the set.
type DraftStatus string

// The draft lifecycle states #6's drafts.status CHECK allows.
const (
	DraftProposed   DraftStatus = "proposed"
	DraftEdited     DraftStatus = "edited"
	DraftApproved   DraftStatus = "approved"
	DraftDeclined   DraftStatus = "declined"
	DraftSent       DraftStatus = "sent"
	DraftSendFailed DraftStatus = "send_failed"
)

// Draft is an email draft (#6's `drafts` table). Unified: company + OPTIONAL
// offer (OfferID stays NULL for a company-only draft). #20 owns generation,
// #21 owns the approval lifecycle and the only send path — storage persists
// the lifecycle + F13 binding fields faithfully and enforces no transitions.
// Nullable columns are pointer types so NULL stays NULL.
type Draft struct {
	ID                int64
	CompanyID         int64
	OfferID           *int64
	Recipient         string
	Subject           string
	Body              string
	Language          Language
	Status            DraftStatus
	Revision          int
	HumanTouched      bool
	EditedAt          *time.Time
	ApprovedRevision  *int
	ApprovedRecipient *string
	SendAttempts      int
	SentAt            *time.Time
	LastError         *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
