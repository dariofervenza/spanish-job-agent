package domain

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/jobs"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/profile"
)

// AbstractEngine is the live gRPC-client boundary to the Rust engine's
// NormalizationService (#1's .proto — the single source of truth). ONE
// list-only operation mirrors the merged wire contract: the single-job case
// is a one-element batch (the engine returns exactly one job or an error, so
// callers index [0] after a nil error). The raw job crosses as a JSON string
// (decided); normalization is fail-fast/atomic: one invalid job fails the
// whole call with no partial results (decided). ctx cancellation propagates
// through the port into the adapter (the async-boundary rule). More engine
// services (extraction, scoring, research, drafting, proposals) sit beside
// this port later.
type AbstractEngine interface {
	NormalizeJobs(ctx context.Context, rawJobJSONs []string) ([]jobs.NormalizedJob, error)
}

// AbstractCvTextExtractor extracts the plain text of one CV file (PDF or DOCX).
// The infrastructure adapter owns the deterministic format parsing (#4 — not
// AI; AI structuring/understanding of the text is #7). Per file it returns the
// extracted text verbatim or a *CvExtractionError carrying the failure class +
// path (never content). ctx cancellation propagates through the port into the
// adapter (#2's port discipline).
type AbstractCvTextExtractor interface {
	Extract(ctx context.Context, path string) (string, error)
}

// AbstractProfileSource loads the person-owned developer profile. The
// infrastructure adapter owns the file I/O + strict schema validation and
// returns the typed domain aggregate; di constructs the adapter with the
// settings-resolved profile path (settings owns profile.path, so the adapter
// itself imports no settings type). Every failure is a *domain.ValidationError
// naming the field path + the rule — never a field value. A later feature may
// serve the profile from elsewhere behind the same port.
type AbstractProfileSource interface {
	Load(path string) (*profile.DeveloperProfile, error)
}

// The declared boundaries below are empty interfaces: the foundation fixes
// that they exist as domain ports, injectable via di. Their method surfaces
// are owned by the named specs, not this one.
//
// HOUSE NAMING CONVENTION: domain ports (Go interfaces / Rust traits) are
// prefixed `Abstract` (AbstractEngine, AbstractOfferRepository, …) so an
// abstraction is recognizable at a glance and concrete adapters never carry
// the prefix. The single-job case of a list-only operation is a one-element
// batch (see AbstractEngine); there are no separate single-item methods.

// AbstractOfferRepository is the Offer persistence boundary (storage spec #6).
type AbstractOfferRepository interface{}

// AbstractCompanyRepository is the Company persistence boundary (storage spec #6).
type AbstractCompanyRepository interface{}

// AbstractDraftRepository is the Draft persistence boundary (storage spec #6).
type AbstractDraftRepository interface{}

// AbstractOutreachRepository is the Outreach persistence boundary (storage spec #6).
type AbstractOutreachRepository interface{}

// AbstractWorkerStateStore is the daemon checkpoint boundary (research-loop spec #17).
type AbstractWorkerStateStore interface{}

// AbstractPortalConnector is the portal fetch boundary (connector specs #11–#16;
// ONE shared port for all connectors — the owner's DDD rule).
type AbstractPortalConnector interface{}

// AbstractMailer is the send boundary for approved drafts (email spec #21 — the
// only send path).
type AbstractMailer interface{}

// AbstractUnitOfWork is the transaction boundary the repositories enlist in
// (storage spec #6 owns the commit/rollback surface and repository
// enlistment). Unit-of-work rule: repository writes ACCUMULATE in the unit;
// the use case COMMITS at the end of the operation when it explicitly
// commits, and the unit ROLLS BACK by default otherwise — no partial write
// survives an operation that did not commit.
type AbstractUnitOfWork interface{}
