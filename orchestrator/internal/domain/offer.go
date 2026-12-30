package domain

// OfferStatus is an offer's lifecycle state. The value set is pinned by #6's
// `offers.status` CHECK constraint; the transitions are consumer logic owned
// by #8 (scoring) / #18 (review), not here.
type OfferStatus string

// The offer lifecycle states #6's offers.status CHECK allows.
const (
	OfferNew         OfferStatus = "new"
	OfferFiltered    OfferStatus = "filtered"
	OfferEvaluated   OfferStatus = "evaluated"
	OfferShortlisted OfferStatus = "shortlisted"
	OfferDiscarded   OfferStatus = "discarded"
	OfferApplied     OfferStatus = "applied"
)

// Offer is a position. Contract-level only: the authoritative schema,
// validation rules, and persistence belong to the storage spec (#6), which
// owns the NormalizedJob → Offer mapping. IDs are plain strings (#6 owns
// the schema); Status is a #6 CHECK-pinned enum (#8/#18 own the transitions).
type Offer struct {
	ID                string
	CompanyID         string
	Title             string
	Location          string
	Salary            string
	RequiredKnowledge []string
	Technologies      []string
	// Provenance is the offer's origin/audit trail: which portal or source
	// found it, the URL, discovery type/name/domain, the ingest path. #6
	// splits origin across several columns (source_portal, external_id,
	// content_hash, url, raw_payload, provenance JSON); the foundation
	// carries it as one contract-level string for #6 to refine. It is a
	// structured/JSON blob, not a fixed value set — so a string is correct.
	Provenance string
	Status     OfferStatus
}
