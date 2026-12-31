package sqlite_test

import (
	"context"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkerStateRoundTripsAndHoldsAReservedCycleRow(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractWorkerStateRepository(store)
	ctx := context.Background()

	saved, err := repo.Save(ctx, domain.WorkerState{
		Portal: "infojobs", Cursor: `{"page":2}`, TokenBucket: ptrStr(`{"tokens":0}`),
	})
	require.NoError(t, err)
	assert.Equal(t, "infojobs", saved.Portal)
	assert.Equal(t, `{"page":2}`, saved.Cursor)
	require.NotNil(t, saved.TokenBucket)
	assert.Equal(t, `{"tokens":0}`, *saved.TokenBucket)
	assert.False(t, saved.UpdatedAt.IsZero())

	// #17's cycle-level state fits the same table under a reserved '#' key.
	cycle, err := repo.Save(ctx, domain.WorkerState{
		Portal: "#cycle", Cursor: `{"cycle":3,"stop_requested":false}`,
	})
	require.NoError(t, err)
	got, err := repo.Get(ctx, "#cycle")
	require.NoError(t, err)
	assert.Equal(t, cycle.Cursor, got.Cursor)
	assert.Equal(t, "#cycle", got.Portal)
}

func TestWorkerStateSaveCoalesces(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractWorkerStateRepository(store)
	ctx := context.Background()
	_, err := repo.Save(ctx, domain.WorkerState{Portal: "infojobs", Cursor: `{"page":1}`})
	require.NoError(t, err)
	_, err = repo.Save(ctx, domain.WorkerState{Portal: "infojobs", Cursor: `{"page":2}`})
	require.NoError(t, err)
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM worker_state").Scan(&n))
	assert.Equal(t, int64(1), n, "one checkpoint row per key")
	got, err := repo.Get(ctx, "infojobs")
	require.NoError(t, err)
	assert.Equal(t, `{"page":2}`, got.Cursor, "the resumed value")
}
