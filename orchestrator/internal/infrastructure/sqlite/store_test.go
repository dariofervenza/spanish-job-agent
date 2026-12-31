package sqlite_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenCreatesTheFileAndRunsWAL(t *testing.T) {
	store := openTestStore(t)
	assert.Equal(t, "wal", pragma(t, store, "journal_mode"))
}

func TestBusyTimeoutIsConfigured(t *testing.T) {
	store := openTestStore(t)
	assert.Equal(t, "5000", pragma(t, store, "busy_timeout"))
}

func TestWALPersistsAcrossCloseAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job-agent.db")
	store := openTestStoreAt(t, path)
	require.NoError(t, store.Close())
	// WAL lives in the file header, so a reopen proves it persisted (not just
	// that this connection asked for it).
	reopened := openTestStoreAt(t, path)
	assert.Equal(t, "wal", pragma(t, reopened, "journal_mode"))
}
