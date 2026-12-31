package sqlite_test

import (
	"bytes"
	"context"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResearchRunLifecycle(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractResearchRunRepository(store)
	ctx := context.Background()

	run, err := repo.Start(ctx)
	require.NoError(t, err)
	assert.Equal(t, domain.RunRunning, run.Status)
	assert.False(t, run.StartedAt.IsZero())
	assert.Nil(t, run.EndedAt)
	completed, err := repo.Complete(ctx, run.ID, `{"offers":3}`)
	require.NoError(t, err)
	assert.Equal(t, domain.RunCompleted, completed.Status)
	require.NotNil(t, completed.EndedAt)
	require.NotNil(t, completed.Summary)
	assert.Equal(t, `{"offers":3}`, *completed.Summary)

	// Plan-review minor note: an empty summary stores NULL (not "").
	other, err := repo.Start(ctx)
	require.NoError(t, err)
	emptySummary, err := repo.Complete(ctx, other.ID, "")
	require.NoError(t, err)
	assert.Nil(t, emptySummary.Summary, "an empty summary must store NULL")
}

func TestRecoverStaleMarksRunningAsFailed(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractResearchRunRepository(store)
	ctx := context.Background()

	// A run committed by a process that then "crashed": still running.
	crashed, err := repo.Start(ctx)
	require.NoError(t, err)
	// A run that finished normally must NOT be touched.
	done, err := repo.Start(ctx)
	require.NoError(t, err)
	_, err = repo.Complete(ctx, done.ID, "")
	require.NoError(t, err)

	recovered, err := repo.RecoverStale(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), recovered, "only the crashed run is recovered")
	got, err := repo.GetByID(ctx, crashed.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.RunFailed, got.Status)
	require.NotNil(t, got.Error)
	assert.Equal(t, "interrupted", *got.Error, "the sanitized class")
	assert.NotNil(t, got.EndedAt, "a recovered run must have an ended_at")
}

func TestRecoverStaleLogsWarningWithCount(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractResearchRunRepository(store)
	ctx := context.Background()
	_, err := repo.Start(ctx)
	require.NoError(t, err)

	// The plan's logging section assigns RecoverStale a warn line (count +
	// sanitized class); capture the default handler to pin it.
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	recovered, err := repo.RecoverStale(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(1), recovered)
	assert.Contains(t, buf.String(), "stale research runs recovered")
	assert.Contains(t, buf.String(), "count=1")
}

func TestOpenDoesNotRecoverStaleRuns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job-agent.db")
	store := newTestStoreAt(t, path)
	repo := sqlite.NewAbstractResearchRunRepository(store)
	ctx := context.Background()
	_, err := repo.Start(ctx)
	require.NoError(t, err)
	// Reopen the file: storage must NOT autonomously rewrite committed state
	// (recovery is the daemon/CLI start path's job, #17).
	require.NoError(t, store.Close())
	reopened := openTestStoreAt(t, path)
	got, err := sqlite.NewAbstractResearchRunRepository(reopened).GetByID(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, domain.RunRunning, got.Status, "recovery is the start path's job, #17")
}
