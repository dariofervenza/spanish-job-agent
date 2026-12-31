package sqlite_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/require"
)

// openTestStoreAt opens a store at an explicit path (tests that reopen or read
// the file keep the path in a local variable — no hidden test state). Open
// brings the schema up to date itself (Ent's idempotent Schema.Create — the
// owner's amendment replaces the versioned Migrate runner).
func openTestStoreAt(t *testing.T, path string) *sqlite.Store {
	t.Helper()
	store, err := sqlite.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func openTestStore(t *testing.T) *sqlite.Store {
	t.Helper()
	return openTestStoreAt(t, filepath.Join(t.TempDir(), "job-agent.db"))
}

// newTestStore opens a fresh store (every repository task's starting point).
func newTestStore(t *testing.T) *sqlite.Store {
	t.Helper()
	return openTestStore(t)
}

// newTestStoreAt is newTestStore at an explicit path (the concurrency and
// reopen tests need the path).
func newTestStoreAt(t *testing.T, path string) *sqlite.Store {
	t.Helper()
	return openTestStoreAt(t, path)
}

func pragma(t *testing.T, store *sqlite.Store, name string) string {
	t.Helper()
	var v string
	err := store.SQLDB().QueryRow("PRAGMA " + name).Scan(&v)
	require.NoError(t, err, "PRAGMA %s", name)
	return v
}

// columnNames returns the table's column names (PRAGMA table_info) — the
// schema-introspection surface the privacy / no-CV-text tests pin. It was
// lost with the GORM models test; the Ent migration relocates it here.
func columnNames(t *testing.T, store *sqlite.Store, table string) []string {
	t.Helper()
	rows, err := store.SQLDB().Query("PRAGMA table_info(" + table + ")")
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var (
			cid     int
			name    string
			ctype   string
			notNull int
			defVal  any
			pk      int
		)
		require.NoError(t, rows.Scan(&cid, &name, &ctype, &notNull, &defVal, &pk))
		names = append(names, name)
	}
	require.NoError(t, rows.Err())
	return names
}

// Pointer helpers shared by every sqlite_test file (the domain entities use
// pointers for every nullable column so NULL stays NULL).
func ptrStr(s string) *string        { return &s }
func ptrTime(t time.Time) *time.Time { return &t }
func ptrInt(i int) *int              { return &i }
