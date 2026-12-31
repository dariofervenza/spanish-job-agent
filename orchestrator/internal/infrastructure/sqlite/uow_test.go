package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newUoWTestStore opens a migrated store at an explicit path so the tests can
// also read the file through a SECOND handle (the isolation/visibility
// assertions).
func newUoWTestStore(t *testing.T) (path string, store *sqlite.Store) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "job-agent.db")
	return path, newTestStoreAt(t, path)
}

func TestUnitOfWorkCommitsAccumulatedWritesOnceAtTheEnd(t *testing.T) {
	path, store := newUoWTestStore(t)
	uow := sqlite.NewUnitOfWork(store)
	defer func() { _ = uow.Close() }() // after Commit this is a no-op — the deferred pattern (errcheck consumes the error)
	ctx := context.Background()
	require.NoError(t, uow.Begin(ctx))

	company, err := uow.Companies().Upsert(ctx, domain.Company{
		Name: "Acme SL", Classification: "active",
	})
	require.NoError(t, err)
	_, err = uow.Offers().Upsert(ctx, domain.Offer{
		CompanyID: company.ID, Title: "Backend Developer", SourcePortal: "ingest", RawPayload: `{}`,
	})
	require.NoError(t, err)
	_, err = uow.Drafts().Create(ctx, domain.Draft{
		CompanyID: company.ID, Recipient: "info@acme.sl", Language: "es",
	})
	require.NoError(t, err)

	require.NoError(t, uow.Commit())

	// All three accumulated writes are visible to a fresh handle — exactly
	// one transaction, committed once at the end.
	reopened := openTestStoreAt(t, path)
	for table := range map[string]int64{"companies": 1, "offers": 1, "drafts": 1} {
		var n int64
		require.NoError(t, reopened.SQLDB().QueryRow("SELECT COUNT(*) FROM "+table).Scan(&n))
		assert.Equal(t, int64(1), n, table)
	}
}

func TestUnitOfWorkErrorMidOperationRollsBackViaTheDeferredClose(t *testing.T) {
	path, store := newUoWTestStore(t)
	uow := sqlite.NewUnitOfWork(store)
	defer func() { _ = uow.Close() }() // the owner pattern; errcheck consumes the error
	ctx := context.Background()
	require.NoError(t, uow.Begin(ctx))

	_, err := uow.Companies().Upsert(ctx, domain.Company{
		Name: "Acme SL", Classification: "active",
	})
	require.NoError(t, err)
	// An offer with an unknown company fails the FK mid-operation.
	_, err = uow.Offers().Upsert(ctx, domain.Offer{
		CompanyID: 999999, Title: "Ghost", SourcePortal: "ingest", RawPayload: `{}`,
	})
	require.Error(t, err)
	var fk *domain.ForeignKeyError
	require.ErrorAs(t, err, &fk)

	// The owner's pattern (no poison flag): the caller CHECKS each error and
	// RETURNS EARLY — the deferred Close rolls the whole unit back. The unit
	// itself stays clean; rollback is the deferred Close's job, not a
	// "Commit refuses" mechanism.
	require.NoError(t, uow.Close())

	reopened := openTestStoreAt(t, path)
	var n int64
	require.NoError(t, reopened.SQLDB().QueryRow("SELECT COUNT(*) FROM companies").Scan(&n))
	assert.Zero(t, n, "an error mid-operation rolls the whole unit back")
}

func TestUnitOfWorkDeferredCloseRollsBackUncommittedWrites(t *testing.T) {
	path, store := newUoWTestStore(t)
	uow := sqlite.NewUnitOfWork(store)
	defer func() { _ = uow.Close() }() // the owner pattern; errcheck consumes the error
	ctx := context.Background()
	require.NoError(t, uow.Begin(ctx))

	_, err := uow.Companies().Upsert(ctx, domain.Company{
		Name: "Acme SL", Classification: "active",
	})
	require.NoError(t, err)
	// No Commit: Close (the deferred pattern) rolls everything back.
	require.NoError(t, uow.Close())

	reopened := openTestStoreAt(t, path)
	var n int64
	require.NoError(t, reopened.SQLDB().QueryRow("SELECT COUNT(*) FROM companies").Scan(&n))
	assert.Zero(t, n, "an uncommitted unit rolls back on Close")
}

func TestUnitOfWorkEnlistedReadsSeeOwnUncommittedWrites(t *testing.T) {
	_, store := newUoWTestStore(t)
	uow := sqlite.NewUnitOfWork(store)
	defer func() { _ = uow.Close() }() // the owner pattern; errcheck consumes the error
	ctx := context.Background()
	require.NoError(t, uow.Begin(ctx))

	company, err := uow.Companies().Upsert(ctx, domain.Company{
		Name: "Acme SL", Classification: "active",
	})
	require.NoError(t, err)
	// The unit's OWN read sees its uncommitted write:
	got, err := uow.Companies().GetByID(ctx, company.ID)
	require.NoError(t, err)
	assert.Equal(t, "Acme SL", got.Name)
	// A handle outside the unit does NOT see it (uncommitted):
	standalone := sqlite.NewAbstractCompanyRepository(store)
	_, err = standalone.GetByID(ctx, company.ID)
	var notFound *domain.NotFoundError
	require.ErrorAs(t, err, &notFound, "uncommitted writes stay invisible outside the unit")
}

func TestUnitOfWorkWriteBeforeBeginFails(t *testing.T) {
	_, store := newUoWTestStore(t)
	uow := sqlite.NewUnitOfWork(store)
	defer func() { _ = uow.Close() }() // the owner pattern; errcheck consumes the error
	ctx := context.Background()
	// A write before Begin is refused — writes must accumulate in a begun
	// unit (the unit owns the boundary; no silent per-write autocommit).
	_, err := uow.Companies().Upsert(ctx, domain.Company{
		Name: "Acme SL", Classification: "active",
	})
	require.Error(t, err)
	assert.Equal(t, "unit of work not begun", err.Error())
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM companies").Scan(&n))
	assert.Zero(t, n, "nothing reached the store before Begin")
	// Commit before Begin is also refused:
	require.Error(t, uow.Commit())
}

func TestUnitOfWorkLifecycleGuards(t *testing.T) {
	_, store := newUoWTestStore(t)
	ctx := context.Background()

	// Begin twice is refused:
	uow := sqlite.NewUnitOfWork(store)
	require.NoError(t, uow.Begin(ctx))
	require.Error(t, uow.Begin(ctx))
	require.NoError(t, uow.Commit())
	// A second Commit is refused (commit exactly once):
	require.Error(t, uow.Commit())
	// Close after Commit is a no-op:
	assert.NoError(t, uow.Close())

	// Close before Begin is a no-op; Commit without Begin is refused:
	fresh := sqlite.NewUnitOfWork(store)
	assert.NoError(t, fresh.Close())
	require.Error(t, fresh.Commit())
}
