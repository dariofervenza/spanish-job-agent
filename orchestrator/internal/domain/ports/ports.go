// Package ports holds every domain port boundary: the engine, CV-extraction,
// profile-source, portal-connector, mailer and unit-of-work ports, plus the
// eight storage repository ports (#6). Pure interfaces — the adapters live in
// infrastructure; di is the only composition root.
package ports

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
// are owned by the named specs, not this one. (The five storage repository
// placeholders that lived here moved to storage_ports.go — #6 gave them their
// surfaces; AbstractWorkerStateStore became AbstractWorkerStateRepository.)
//
// HOUSE NAMING CONVENTION: domain ports (Go interfaces / Rust traits) are
// prefixed `Abstract` (AbstractEngine, AbstractOfferRepository, …) so an
// abstraction is recognizable at a glance and concrete adapters never carry
// the prefix. The single-job case of a list-only operation is a one-element
// batch (see AbstractEngine); there are no separate single-item methods.

// AbstractPortalConnector is the portal fetch boundary (connector specs #11–#16;
// ONE shared port for all connectors — the owner's DDD rule).
type AbstractPortalConnector interface{}

// AbstractMailer is the send boundary for approved drafts (email spec #21 — the
// only send path).
type AbstractMailer interface{}

// AbstractUnitOfWork is the transaction boundary the repositories enlist in
// (storage spec #6 owns the commit/rollback surface and repository
// enlistment). Unit-of-work rule — the owner's pattern:
//
//	uow := factory()
//	uow.Begin(ctx)          // start the transaction (once)
//	defer uow.Close()       // rolls back anything uncommitted
//	// run every operation, CHECKING ITS ERROR:
//	if err := uow.Companies().Upsert(...); err != nil {
//	    return err           // early return → the deferred Close rolls back
//	}
//	...
//	return uow.Commit()     // commit explicitly, ONCE, when it all succeeded
//
// An error produced in the middle returns early, so the deferred Close rolls
// the whole unit back — no partial write survives an operation that did not
// commit. Commit is called exactly once, at the end of a complete transaction.
type AbstractUnitOfWork interface {
	// Begin starts the transaction. It may be called once per unit.
	Begin(ctx context.Context) error
	// Commit commits the transaction exactly once (after Begin, before Close).
	Commit() error
	// Close ends the unit: it rolls back an uncommitted transaction and is a
	// no-op after Commit or without Begin. Safe to defer right after Begin.
	Close() error
	// The eight repositories, enlisted in the unit's transaction.
	Companies() AbstractCompanyRepository
	Offers() AbstractOfferRepository
	Drafts() AbstractDraftRepository
	Outreach() AbstractOutreachRepository
	Runs() AbstractResearchRunRepository
	WorkerState() AbstractWorkerStateRepository
	CVRefs() AbstractProfileCVRefRepository
	Proposals() AbstractActionProposalRepository
}
