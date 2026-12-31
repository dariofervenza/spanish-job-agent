package ports

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/checkpoint"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/company"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/cvref"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/jobs"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/outreach"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/proposal"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/research"
)

// The eight storage repository ports (#6). Conventions pinned for every port:
// ctx first; entities by value; List* methods return []T ordered by id
// ascending (deterministic); a missing row from any Get* returns
// *NotFoundError; Upsert COALESCES (a dedup-key collision updates the
// existing row — it never errors-and-duplicates nor silently drops);
// constraint violations come back as typed domain errors, never a raw driver
// error; and NO port exposes a delete (no-deletion retention — #6 spec). Each
// consumer spec extends its own repository with the queries it needs.
//
// Derived dedup keys (NormalizedName, NormalizedEmail, LocationKey, the offer
// content hash) are recomputed by the repositories from the plain fields on
// every write — consumer-supplied values for those columns are ignored (#6
// BD 18). Timestamps are stamped by the repositories (consumers never pass
// them); the domain stays clock-free.

// AbstractCompanyRepository persists companies (#6's companies table).
// Upsert dedups by NormalizedName (repository-recomputed): a rediscovery
// updates the row, never duplicates it. Consumers: ingest #12, research #9,
// the daemon #17.
type AbstractCompanyRepository interface {
	Upsert(ctx context.Context, c company.Company) (company.Company, error)
	GetByID(ctx context.Context, id int64) (company.Company, error)
	List(ctx context.Context) ([]company.Company, error)
}

// AbstractOfferRepository persists offers (#6's offers table). Upsert dedups
// by (source_portal, external_id) when the source supplies an external_id,
// else by the source-scoped content hash (Offer.ContentHash — NULL-stored
// when external_id is present); a rediscovery coalesces and preserves
// status/score/score_rationale/first_seen_at. Consumers: ingest #12, the
// connectors #13–#16, scoring #8, the daemon #17.
type AbstractOfferRepository interface {
	Upsert(ctx context.Context, o jobs.Offer) (jobs.Offer, error)
	GetByID(ctx context.Context, id int64) (jobs.Offer, error)
	ListByStatus(ctx context.Context, status jobs.OfferStatus) ([]jobs.Offer, error)
	ListByCompany(ctx context.Context, companyID int64) ([]jobs.Offer, error)
}

// AbstractDraftRepository persists drafts (#6's drafts table). Create inserts
// (status defaults to proposed, revision to 1); Update persists every mutable
// column — the binding/revocation/transition rules are #21's, storage
// persists faithfully and enforces nothing. Consumers: drafting #20, the
// approval/send workflow #21, review #18.
type AbstractDraftRepository interface {
	Create(ctx context.Context, d outreach.Draft) (outreach.Draft, error)
	GetByID(ctx context.Context, id int64) (outreach.Draft, error)
	Update(ctx context.Context, d outreach.Draft) (outreach.Draft, error)
	ListByStatus(ctx context.Context, status outreach.DraftStatus) ([]outreach.Draft, error)
}

// AbstractOutreachRepository persists contacts (#6's contacts table). Upsert
// dedups by NormalizedEmail (global): company_id/eligible_role are FIRST-WINS
// on a mismatch (a shared holding-company mailbox must not silently move a
// tracked contact), and lifecycle/tracking fields are preserved. Consumers:
// research #9 (F12 contacts), tracking #19, send #21.
type AbstractOutreachRepository interface {
	Upsert(ctx context.Context, c outreach.Contact) (outreach.Contact, error)
	GetByID(ctx context.Context, id int64) (outreach.Contact, error)
	ListByCompany(ctx context.Context, companyID int64) ([]outreach.Contact, error)
	ListByStatus(ctx context.Context, status outreach.ContactStatus) ([]outreach.Contact, error)
}

// AbstractResearchRunRepository persists research runs (#6's research_runs
// table). RecoverStale marks committed `running` rows `failed` with the
// sanitized class 'interrupted' — invoked EXPLICITLY by the daemon/CLI start
// path (#17), never autonomously by storage on open. Consumers: the daemon
// #17, review #18.
type AbstractResearchRunRepository interface {
	Start(ctx context.Context) (research.Run, error)
	Complete(ctx context.Context, id int64, summary string) (research.Run, error)
	Fail(ctx context.Context, id int64, cause string) (research.Run, error)
	RecoverStale(ctx context.Context) (int64, error)
	GetByID(ctx context.Context, id int64) (research.Run, error)
	List(ctx context.Context) ([]research.Run, error)
}

// AbstractWorkerStateRepository persists daemon checkpoints (#6's
// worker_state table). Portal is a free-form key: one row per portal AND
// reserved '#'-prefixed non-portal keys for cycle-level state (#17's OQ-2,
// closed without a schema amendment). Save upserts on the key, refreshing
// cursor/token_bucket/last_run_at as supplied by the caller (#17 owns that
// fact) plus a repository-stamped updated_at. Consumers: the daemon #17,
// the connector framework #11.
type AbstractWorkerStateRepository interface {
	Get(ctx context.Context, portal string) (checkpoint.WorkerState, error)
	Save(ctx context.Context, s checkpoint.WorkerState) (checkpoint.WorkerState, error)
}

// AbstractProfileCVRefRepository persists profile CV references (#6's
// profile_cv_refs table). Upsert dedups on (ref, sha256) — a changed hash is
// a NEW row (change ⇒ re-extract is the consumer rule). References only: the
// repository has no CV-text column and never reads a CV file. Consumers:
// profile #4, ingestion #12, the daemon #17.
type AbstractProfileCVRefRepository interface {
	Upsert(ctx context.Context, r cvref.ProfileCVRef) (cvref.ProfileCVRef, error)
	List(ctx context.Context) ([]cvref.ProfileCVRef, error)
}

// AbstractActionProposalRepository persists the action-proposal audit trail
// (#6's action_proposals table; #10 owns the allowlist + gate). RunID NULL is
// legal (#10's non-run proposals); a denied row has no outcome. Consumers:
// proposals #10, review #18, the daemon #17.
type AbstractActionProposalRepository interface {
	Create(ctx context.Context, p proposal.ActionProposal) (proposal.ActionProposal, error)
	ListByRun(ctx context.Context, runID int64) ([]proposal.ActionProposal, error)
}
