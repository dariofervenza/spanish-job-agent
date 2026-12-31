package sqlite_test

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedCompany upserts a company and returns its id (shared by Tasks 8, 9, 12,
// and 13).
func seedCompany(t *testing.T, store *sqlite.Store, name string) int64 {
	t.Helper()
	repo := sqlite.NewAbstractCompanyRepository(store)
	c, err := repo.Upsert(context.Background(), domain.Company{Name: name, Classification: "active"})
	require.NoError(t, err)
	return c.ID
}

func TestOfferUpsertStoresTwoDistinctIdlessOffersFromOneSource(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractOfferRepository(store)
	ctx := context.Background()
	companyID := seedCompany(t, store, "Acme SL")

	one := domain.Offer{CompanyID: companyID, Title: "Backend Developer", SourcePortal: "ingest", RawPayload: `{"a":1}`}
	two := one
	two.Title = "Data Engineer"
	for _, o := range []domain.Offer{one, two} {
		_, err := repo.Upsert(ctx, o)
		require.NoError(t, err)
	}
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM offers").Scan(&n))
	assert.Equal(t, int64(2), n,
		"two DISTINCT id-less offers from one source must BOTH store (no ('source','') collision)")
	var externalID sql.NullString
	require.NoError(t, store.SQLDB().QueryRow("SELECT external_id FROM offers WHERE title='Data Engineer'").Scan(&externalID))
	assert.False(t, externalID.Valid, "external_id must be NULL when the source supplies none, got %q", externalID.String)
}

func TestOfferUpsertCoalescesIdenticalIdlessContent(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractOfferRepository(store)
	ctx := context.Background()
	companyID := seedCompany(t, store, "Acme SL")

	offer := domain.Offer{CompanyID: companyID, Title: "Backend Developer", SourcePortal: "ingest", RawPayload: `{"a":1}`}
	first, err := repo.Upsert(ctx, offer)
	require.NoError(t, err)
	// Ruling 2 (HANDOFF R3): the domain carries no ContentHash field — the
	// stored hash is asserted as the DB column.
	var contentHash string
	require.NoError(t, store.SQLDB().QueryRow("SELECT content_hash FROM offers WHERE id=?", first.ID).Scan(&contentHash))
	assert.Len(t, contentHash, 64, "an id-less offer must carry a sha256 content_hash")

	// Re-ingesting byte-identical content coalesces: one row, not two.
	stored, err := repo.Upsert(ctx, offer)
	require.NoError(t, err)
	assert.Equal(t, first.ID, stored.ID, "identical id-less content must coalesce onto the same row")
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM offers").Scan(&n))
	assert.Equal(t, int64(1), n)

	// The hash covers the content fields, so changed content is a DIFFERENT
	// offer and stores as its own row — that is the corrected contract, not a
	// bug to paper over. Pinned here so no one "fixes" it by dropping a field
	// from the hash.
	changed := offer
	changed.Title = "Senior Backend Developer"
	second, err := repo.Upsert(ctx, changed)
	require.NoError(t, err)
	assert.NotEqual(t, first.ID, second.ID, "changed content must not coalesce onto the old content_hash")
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM offers").Scan(&n))
	assert.Equal(t, int64(2), n, "identical coalesced, changed stored separately")
}

func TestOfferUpsertKeepsCrossSourceDuplicatesSeparate(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractOfferRepository(store)
	ctx := context.Background()
	companyID := seedCompany(t, store, "Acme SL")

	base := domain.Offer{CompanyID: companyID, Title: "Backend Developer", SourcePortal: "ingest", RawPayload: `{}`}
	other := base
	other.SourcePortal = "infojobs"
	for _, o := range []domain.Offer{base, other} {
		_, err := repo.Upsert(ctx, o)
		require.NoError(t, err)
	}
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM offers").Scan(&n))
	assert.Equal(t, int64(2), n, "the same content from two sources must stay two rows (provenance preserved)")
}

func TestOfferUpsertCoalescesOnSourceAndExternalID(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractOfferRepository(store)
	ctx := context.Background()
	companyID := seedCompany(t, store, "Acme SL")

	ext := "ij-123"
	first := domain.Offer{CompanyID: companyID, Title: "Backend Developer", SourcePortal: "infojobs",
		ExternalID: &ext, RawPayload: `{}`}
	stored, err := repo.Upsert(ctx, first)
	require.NoError(t, err)
	var contentHash sql.NullString
	require.NoError(t, store.SQLDB().QueryRow("SELECT content_hash FROM offers WHERE id=?", stored.ID).Scan(&contentHash))
	assert.False(t, contentHash.Valid, "content_hash must be NULL when external_id is present")
	// Re-ingest the same listing with refreshed content: one row, last_seen_at
	// moved. (Seeded older first: RFC3339 is second-precision — BD 9.)
	_, err = store.SQLDB().Exec("UPDATE offers SET last_seen_at='2020-01-01T00:00:00Z' WHERE id=?", stored.ID)
	require.NoError(t, err)
	again := first
	again.Title = "Senior Backend Developer"
	updated, err := repo.Upsert(ctx, again)
	require.NoError(t, err)
	assert.Equal(t, stored.ID, updated.ID, "re-ingesting the same (source, external_id) must coalesce")
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM offers").Scan(&n))
	assert.Equal(t, int64(1), n)
	var lastSeen string
	require.NoError(t, store.SQLDB().QueryRow("SELECT last_seen_at FROM offers WHERE id=?", stored.ID).Scan(&lastSeen))
	assert.NotEqual(t, "2020-01-01T00:00:00Z", lastSeen, "coalesce must refresh last_seen_at")
}

func TestOfferUpsertPreservesStatusScoreAndFirstSeenAt(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractOfferRepository(store)
	ctx := context.Background()
	companyID := seedCompany(t, store, "Acme SL")

	ext := "ij-999"
	created, err := repo.Upsert(ctx, domain.Offer{CompanyID: companyID, Title: "Backend Developer",
		SourcePortal: "infojobs", ExternalID: &ext, RawPayload: `{}`})
	require.NoError(t, err)
	// The daemon scored and shortlisted it; a re-fetch must not undo that.
	_, err = store.SQLDB().Exec(
		"UPDATE offers SET status='shortlisted', score=87.5, score_rationale='fits', first_seen_at='2020-01-01T00:00:00Z' WHERE id=?",
		created.ID)
	require.NoError(t, err)

	again, err := repo.Upsert(ctx, domain.Offer{CompanyID: companyID, Title: "Backend Developer (updated)",
		SourcePortal: "infojobs", ExternalID: &ext, RawPayload: `{}`})
	require.NoError(t, err)
	assert.Equal(t, domain.OfferShortlisted, again.Status, "a rediscovery must not reset the lifecycle")
	require.NotNil(t, again.Score)
	assert.Equal(t, 87.5, *again.Score, "score preserved")
	assert.Equal(t, "2020-01-01", again.FirstSeenAt.Format("2006-01-02"), "first_seen_at preserved")
}

func TestConcurrentWritersWaitAndSucceed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job-agent.db")
	store := newTestStoreAt(t, path)
	// Two independent handles on one file = the daemon + CLI contention shape
	// the spec describes. busy_timeout makes the loser wait — never corrupt,
	// never lose a write.
	other := openTestStoreAt(t, path)
	const writers = 4

	// Plan-review Finding 5: AC9 says "concurrent readers + a writer" — one
	// reader goroutine repeats List during the write burst and must never error.
	var readErr error
	var readDone sync.WaitGroup
	readDone.Add(1)
	go func() {
		defer readDone.Done()
		repo := sqlite.NewAbstractCompanyRepository(store)
		for i := 0; i < 20; i++ {
			if _, err := repo.List(context.Background()); err != nil {
				readErr = err
				return
			}
		}
	}()

	var wg sync.WaitGroup
	errs := make([]error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			handle := store
			if i%2 == 1 {
				handle = other
			}
			_, errs[i] = sqlite.NewAbstractCompanyRepository(handle).Upsert(context.Background(),
				domain.Company{Name: fmt.Sprintf("Co %d", i), Classification: "active"})
		}(i)
	}
	wg.Wait()
	readDone.Wait()
	for i, err := range errs {
		assert.NoError(t, err, "writer %d failed instead of waiting", i)
	}
	assert.NoError(t, readErr, "reader failed during the write burst")
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM companies").Scan(&n))
	assert.Equal(t, int64(writers), n, "no lost writes")
}

func TestConcurrentDuplicateUpsertsKeepUniqueConstraints(t *testing.T) {
	store := newTestStore(t)
	const racers = 4
	var wg sync.WaitGroup
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// The pool pins a connection per write, so these genuinely contend.
			_, err := sqlite.NewAbstractCompanyRepository(store).Upsert(context.Background(),
				domain.Company{Name: "Same Name", Classification: "active"})
			assert.NoError(t, err, "racer")
		}()
	}
	wg.Wait()
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM companies").Scan(&n))
	assert.Equal(t, int64(1), n, "UNIQUE(normalized_name) must hold under concurrent duplicate inserts")
}
