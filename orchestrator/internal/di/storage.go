package di

import (
	"log/slog"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/settings"
)

// Storage is the wired persistence composition: the opened + schema-created
// store and the eight repository ports injected into their domain interfaces.
// di is the ONLY place the store is opened (spec #6 Migrations/Startup).
type Storage struct {
	Store       *sqlite.Store
	Companies   domain.AbstractCompanyRepository
	Offers      domain.AbstractOfferRepository
	Drafts      domain.AbstractDraftRepository
	Outreach    domain.AbstractOutreachRepository
	Runs        domain.AbstractResearchRunRepository
	WorkerState domain.AbstractWorkerStateRepository
	CVRefs      domain.AbstractProfileCVRefRepository
	Proposals   domain.AbstractActionProposalRepository
}

// StorageFromSettings opens the single SQLite database at storage.path and
// builds the eight repositories into their ports. Open brings the schema up
// to date itself (Ent's idempotent Schema.Create — the owner's amendment
// replaces #6's versioned migration runner; there are no schema versions
// anymore, and re-opening an existing file is a no-op). An empty path fails
// with a validation error naming storage.path (the requirement lives here,
// not in settings — Builder decision 13).
//
// di.Compose is deliberately untouched: no use case consumes the repositories
// yet (#12/#17 are the first writers); this is the persistence composition
// root they will call from their start paths (Builder decision 12 — changing
// Compose now would be speculative scaffolding and would touch #2's tested
// CLI contract).
func StorageFromSettings(s settings.Settings) (*Storage, error) {
	if s.Storage.Path == "" {
		return nil, &domain.ValidationError{Message: "storage.path is required"}
	}
	store, err := sqlite.Open(s.Storage.Path)
	if err != nil {
		// The message is already sanitized (no path, no driver internals).
		slog.Error("storage open failed", "error", err.Error())
		return nil, err
	}
	// The plan's logging section assigns this one info line. The old
	// schema_version/migrations_applied fields died with the versioned runner
	// (Schema.Create has no versions — owner amendment 3). The DB file path is
	// NEVER logged (house rule).
	slog.Info("storage ready")
	return &Storage{
		Store:       store,
		Companies:   sqlite.NewAbstractCompanyRepository(store),
		Offers:      sqlite.NewAbstractOfferRepository(store),
		Drafts:      sqlite.NewAbstractDraftRepository(store),
		Outreach:    sqlite.NewAbstractOutreachRepository(store),
		Runs:        sqlite.NewAbstractResearchRunRepository(store),
		WorkerState: sqlite.NewAbstractWorkerStateRepository(store),
		CVRefs:      sqlite.NewAbstractProfileCVRefRepository(store),
		Proposals:   sqlite.NewAbstractActionProposalRepository(store),
	}, nil
}
