package domain

import "context"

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
	NormalizeJobs(ctx context.Context, rawJobJSONs []string) ([]NormalizedJob, error)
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
