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

// Draft is an email draft. Contract-level only: #20 owns generation, #21
// owns the approval lifecycle and the only send path. ApprovalStatus (mapped
// to #6's `drafts.status`) is a CHECK-pinned enum; #20/#21 own the
// transitions. CompanyID is required, OfferID optional (#20/#21).
type Draft struct {
	ID             string
	Revision       int
	CompanyID      string
	OfferID        string
	Recipient      string
	Subject        string
	Body           string
	Language       Language
	ApprovalStatus DraftStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
