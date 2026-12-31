package di_test

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/di"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/settings"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func TestStorageCompositionOpensMigratesAndInjectsThePorts(t *testing.T) {
	path := writeConfig(t, "storage:\n  path: job-agent.db\n")
	s, err := settings.Load(path)
	require.NoError(t, err)
	storage, err := di.StorageFromSettings(s)
	require.NoError(t, err)
	t.Cleanup(func() { _ = storage.Store.Close() })

	// Every port is injected and backed by real SQLite (no production mocks).
	// The explicit conversions keep the compile-time pin (a field whose type
	// lost the port's method set fails to compile) without tripping
	// staticcheck's QF1011 (the type is inferred from the conversion).
	var _ = domain.AbstractCompanyRepository(storage.Companies)
	var _ = domain.AbstractOfferRepository(storage.Offers)
	var _ = domain.AbstractDraftRepository(storage.Drafts)
	var _ = domain.AbstractOutreachRepository(storage.Outreach)
	var _ = domain.AbstractResearchRunRepository(storage.Runs)
	var _ = domain.AbstractWorkerStateRepository(storage.WorkerState)
	var _ = domain.AbstractProfileCVRefRepository(storage.CVRefs)
	var _ = domain.AbstractActionProposalRepository(storage.Proposals)

	company, err := storage.Companies.Upsert(context.Background(),
		domain.Company{Name: "Acme SL", Classification: "active"})
	require.NoError(t, err)
	assert.NotZero(t, company.ID, "the composed store is not usable")
}

func TestStorageFailsStartupWithoutAPath(t *testing.T) {
	path := writeConfig(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n") // no storage section
	s, err := settings.Load(path)
	require.NoError(t, err, "#2's loader must stay green for configs without a storage section")
	assert.Empty(t, s.Storage.Path, "Storage.Path must be empty when the section is absent")
	_, err = di.StorageFromSettings(s)
	var validation *domain.ValidationError
	require.ErrorAs(t, err, &validation)
	assert.Contains(t, validation.Message, "storage.path")
}

func TestStorageCompositionLogsTheReadyLine(t *testing.T) {
	// The plan's logging section assigns StorageFromSettings one info line.
	// The old schema_version/migrations_applied fields died with the versioned
	// runner (Ent's idempotent Schema.Create has no versions — owner amendment
	// 3). The DB file path is NEVER part of the log (house rule). Execution
	// note: the line landed before this pin — recorded as a deviation from the
	// test-first ruling.
	path := writeConfig(t, "storage:\n  path: job-agent.db\n")
	s, err := settings.Load(path)
	require.NoError(t, err)

	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	first, err := di.StorageFromSettings(s)
	require.NoError(t, err)
	t.Cleanup(func() { _ = first.Store.Close() })
	assert.Contains(t, buf.String(), "storage ready")

	// Re-running startup is a no-op (Schema.Create is idempotent) and still
	// logs the ready line — the operator-facing signal on every start.
	buf.Reset()
	second, err := di.StorageFromSettings(s)
	require.NoError(t, err)
	t.Cleanup(func() { _ = second.Store.Close() })
	assert.Contains(t, buf.String(), "storage ready")
	assert.NotContains(t, buf.String(), filepath.Base(s.Storage.Path), "the DB file must never appear in logs")
}
