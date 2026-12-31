package jobs

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"
	"time"
)

// OfferStatus is an offer's lifecycle state. The value set is pinned by #6's
// `offers.status` CHECK constraint; the transitions are consumer logic owned
// by #8 (scoring) / #18 (review), not here. Terminal states (#6 builder pin):
// applied and discarded (#18's OQ-13 may reopen discarded — storage enforces
// no transitions either way).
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

// NormalizeKey is the NULL-safe, case-insensitive normalization behind #6's
// dedup keys (`normalized_name`, `normalized_email`, `location_key`, and the
// location component of `content_hash`). The root domain package re-exports
// it as domain.NormalizeKey — the canonical surface for infrastructure —
// because this package owns it: Offer.ContentHash is the only domain-layer
// consumer, and it cannot import the root package (the aliases bridge
// imports this one, so the reverse edge would be a cycle).
func NormalizeKey(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// lowerNullable is NormalizeKey with a NULL pointer collapsing to "".
func lowerNullable(s *string) string {
	if s == nil {
		return ""
	}
	return NormalizeKey(*s)
}

// normalizedList trims/lowercases every element, drops empties, sorts, and
// joins with "," — the order-insensitive array form inside content_hash.
func normalizedList(items []string) string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if normalized := NormalizeKey(item); normalized != "" {
			out = append(out, normalized)
		}
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

// WorkMode is an offer's work arrangement (#6's `offers.work_mode`; NULL when
// the source states none). It MIRRORS the engine's shared vocabulary
// (engine/src/domain/vocabulary/taxonomy.rs — WorkMode): the two value sets
// must stay in sync (the engine's enum is exhaustive by intent — remote /
// hybrid / on_site, no escape variant).
type WorkMode string

// The work modes #6's offers.work_mode allows (the engine vocabulary's wire
// forms — lowercase snake_case).
const (
	WorkModeRemote WorkMode = "remote"
	WorkModeHybrid WorkMode = "hybrid"
	WorkModeOnSite WorkMode = "on_site"
)

// Offer is a job listing (#6's `offers` table) — ONE entity for positions;
// there is no separate "position" entity. Nullable columns are pointer types
// so NULL stays NULL (#6 acceptance 4); timestamps are time.Time in the
// domain and RFC3339 UTC TEXT in the DB; JSON arrays are []string. The
// derived dedup keys (LocationKey, and the content hash below) are recomputed
// by the repositories on every write — consumers never supply them (#6 BD 18).
type Offer struct {
	ID                int64
	CompanyID         int64
	Title             string
	Location          *string
	SalarySignals     *string
	URL               *string
	Provenance        *string
	LocationKey       string
	WorkMode          *WorkMode
	RequiredKnowledge []string
	Technologies      []string
	SourcePortal      string
	ExternalID        *string
	RawPayload        string
	Status            OfferStatus
	Score             *float64
	ScoreRationale    *string
	FirstSeenAt       time.Time
	LastSeenAt        time.Time
	UpdatedAt         time.Time
}

// ContentHash is sha256 over `source_portal` + normalized content, scoped per
// source so cross-source duplicates stay separate; it is NULL (not stored)
// when ExternalID is present — those offers dedup by (source_portal,
// external_id). The repositories derive it on every id-less write (HANDOFF
// §4 R3: consumers use this method; no field shadows it).
func (o Offer) ContentHash() string {
	parts := []string{
		o.SourcePortal, "\x00",
		NormalizeKey(o.Title), "\x00",
		strconv.FormatInt(o.CompanyID, 10), "\x00",
		lowerNullable(o.Location), "\x00",
		lowerNullable(o.SalarySignals), "\x00",
		normalizedList(o.RequiredKnowledge), "\x00",
		normalizedList(o.Technologies),
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "")))
	return hex.EncodeToString(sum[:])
}
