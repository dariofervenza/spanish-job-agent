package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// UnitOfWork is #6's transaction boundary over an Ent transaction. The
// owner's pattern (no poison flag — rollback comes from the caller's checked
// early return + the deferred Close):
//
//	uow := sqlite.NewUnitOfWork(store)
//	uow.Begin(ctx)          // once — a BEGIN IMMEDIATE transaction (_txlock)
//	defer uow.Close()       // rolls back anything uncommitted
//	// run every operation, CHECKING ITS ERROR:
//	if err := uow.Companies().Upsert(ctx, c); err != nil {
//	    return err           // early return → the deferred Close rolls back
//	}
//	return uow.Commit()     // commit explicitly, ONCE, when it all succeeded
//
// The eight accessors hand out repositories enlisted in the unit's
// transaction (tx-bound Ent clients); before Begin they carry a nil client,
// so every operation refuses with errUnitOfWorkNotBegun — the unit owns the
// boundary, there is no silent per-write autocommit.
type UnitOfWork struct {
	store     *Store
	tx        *ent.Tx
	begun     bool
	committed bool
	closed    bool
}

var _ domain.AbstractUnitOfWork = (*UnitOfWork)(nil)

// NewUnitOfWork builds a unit over the store (the only construction path;
// Begin opens the store's Ent client into a transaction).
func NewUnitOfWork(store *Store) *UnitOfWork {
	return &UnitOfWork{store: store}
}

// Begin starts the transaction. It may be called once per unit (a second
// Begin — or a Begin after Close — is refused).
func (u *UnitOfWork) Begin(ctx context.Context) error {
	if u.begun || u.closed {
		return errors.New("unit of work already begun")
	}
	tx, err := u.store.Client().Tx(ctx)
	if err != nil {
		return &domain.UnexpectedError{}
	}
	u.tx, u.begun = tx, true
	return nil
}

// Commit commits the transaction — exactly once, after Begin, before Close.
// It is refused without Begin and after the first commit.
func (u *UnitOfWork) Commit() error {
	if !u.begun {
		return errUnitOfWorkNotBegun
	}
	if u.committed {
		return errors.New("unit of work already committed")
	}
	if err := u.tx.Commit(); err != nil {
		return &domain.UnexpectedError{}
	}
	u.committed = true
	return nil
}

// Close ends the unit: it rolls back an uncommitted transaction and is a
// no-op after Commit or without Begin. Idempotent — safe to defer right
// after Begin (the owner's pattern).
func (u *UnitOfWork) Close() error {
	if u.closed {
		return nil
	}
	u.closed = true
	if !u.begun || u.committed {
		return nil
	}
	if err := u.tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		return &domain.UnexpectedError{}
	}
	return nil
}

// client returns the unit's tx-bound Ent client, or nil before Begin — the
// repositories' guard turns that into errUnitOfWorkNotBegun.
func (u *UnitOfWork) client() *ent.Client {
	if u.tx == nil {
		return nil
	}
	return u.tx.Client()
}

// The eight accessors hand out repositories enlisted in the unit's
// transaction; each call builds the repository fresh over the current
// tx-bound client (nil before Begin — the guard refuses every operation).

// Companies returns the company repository enlisted in the unit.
func (u *UnitOfWork) Companies() domain.AbstractCompanyRepository {
	return &companyRepository{repoBase{client: u.client(), inUoW: true}}
}

// Offers returns the offer repository enlisted in the unit.
func (u *UnitOfWork) Offers() domain.AbstractOfferRepository {
	return &offerRepository{repoBase{client: u.client(), inUoW: true}}
}

// Drafts returns the draft repository enlisted in the unit.
func (u *UnitOfWork) Drafts() domain.AbstractDraftRepository {
	return &draftRepository{repoBase{client: u.client(), inUoW: true}}
}

// Outreach returns the contact repository enlisted in the unit.
func (u *UnitOfWork) Outreach() domain.AbstractOutreachRepository {
	return &contactRepository{repoBase{client: u.client(), inUoW: true}}
}

// Runs returns the research-run repository enlisted in the unit.
func (u *UnitOfWork) Runs() domain.AbstractResearchRunRepository {
	return &researchRunRepository{repoBase{client: u.client(), inUoW: true}}
}

// WorkerState returns the worker-state repository enlisted in the unit.
func (u *UnitOfWork) WorkerState() domain.AbstractWorkerStateRepository {
	return &workerStateRepository{repoBase{client: u.client(), inUoW: true}}
}

// CVRefs returns the profile-CV-ref repository enlisted in the unit.
func (u *UnitOfWork) CVRefs() domain.AbstractProfileCVRefRepository {
	return &profileCVRefRepository{repoBase{client: u.client(), inUoW: true}}
}

// Proposals returns the action-proposal repository enlisted in the unit.
func (u *UnitOfWork) Proposals() domain.AbstractActionProposalRepository {
	return &actionProposalRepository{repoBase{client: u.client(), inUoW: true}}
}
