package sqlite_test

import (
	"context"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProfileCVRefUpsertDedupsOnRefAndHash(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractProfileCVRefRepository(store)
	ctx := context.Background()
	ref := domain.ProfileCVRef{Ref: "/home/owner/cv.pdf", SHA256: "abc123", Format: "pdf"}

	first, err := repo.Upsert(ctx, ref)
	require.NoError(t, err)
	second, err := repo.Upsert(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID, "the same (ref, sha256) duplicated")
	// A changed CV is a NEW reference row (change ⇒ re-extract is the consumer
	// rule).
	changed := ref
	changed.SHA256 = "def456"
	third, err := repo.Upsert(ctx, changed)
	require.NoError(t, err)
	assert.NotEqual(t, first.ID, third.ID, "a changed CV hash must not coalesce onto the old reference")
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM profile_cv_refs").Scan(&n))
	assert.Equal(t, int64(2), n)
}

func TestProfileCVRefStoresNoCVText(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractProfileCVRefRepository(store)
	_, err := repo.Upsert(context.Background(), domain.ProfileCVRef{
		Ref: "/home/owner/cv.pdf", SHA256: "abc", Format: "pdf",
	})
	require.NoError(t, err)
	// References only — the column inventory itself is the proof that no
	// CV-text column exists (the storage-side half of "no CV text is cached").
	for _, c := range columnNames(t, store, "profile_cv_refs") {
		assert.NotContains(t, []string{"content", "text", "body", "cv_text"}, c,
			"profile_cv_refs must store references only")
	}
}
