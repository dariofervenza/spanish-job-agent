package sqlite_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	sentinelCVRef   = "SENTINEL-CV-PATH-7f3a"
	sentinelPayload = "SENTINEL-PAYLOAD-9c1e"
	sentinelError   = "SENTINEL-ERROR-2b8d"
	sentinelEnv     = "SENTINEL-ENV-CREDENTIAL-4d6f"
)

// TestSensitiveSentinelsNeverReachLogs is acceptance 12's first half: entities
// carrying unique sentinel tokens in sensitive fields must not leak those
// tokens into logs/stdout/stderr on a success OR an error path.
func TestSensitiveSentinelsNeverReachLogs(t *testing.T) {
	// Capture FIRST: the assertions are about everything this test writes.
	readOut, readErrOut := captureOutputs(t)
	store := newTestStore(t)
	ctx := context.Background()

	cvRefs := sqlite.NewAbstractProfileCVRefRepository(store)
	_, err := cvRefs.Upsert(ctx, domain.ProfileCVRef{
		Ref: sentinelCVRef, SHA256: "abc", Format: "pdf",
	})
	require.NoError(t, err)
	proposals := sqlite.NewAbstractActionProposalRepository(store)
	_, err = proposals.Create(ctx, domain.ActionProposal{
		ActionType: "shortlist_offer", Payload: sentinelPayload, GateDecision: "allowed",
	})
	require.NoError(t, err)
	runs := sqlite.NewAbstractResearchRunRepository(store)
	run, err := runs.Start(ctx)
	require.NoError(t, err)
	_, err = runs.Fail(ctx, run.ID, sentinelError)
	require.NoError(t, err)
	// An error path: a typed-enum rejection (the Ent enum validator replaced
	// the DB CHECK — owner amendment). The sanitized error carries only the
	// field path, never the rejected value.
	companies := sqlite.NewAbstractCompanyRepository(store)
	_, err = companies.Upsert(ctx, domain.Company{Name: sentinelPayload, Classification: "bogus"})
	require.Error(t, err, "expected a typed-enum rejection")

	stdout, stderr := readOut(), readErrOut()
	for _, leak := range []string{sentinelCVRef, sentinelPayload, sentinelError} {
		assert.NotContains(t, stdout, leak, "a sensitive sentinel leaked into stdout")
		assert.NotContains(t, stderr, leak, "a sensitive sentinel leaked into stderr")
	}
}

// TestNoCredentialColumnExists is acceptance 12's second half, storage's half:
// the schema has no column that could hold a credential, and nothing in the
// startup + write path persists a secret-resolution value. Secret DETECTION
// stays with the producers (connectors, ingest #12, #10) — review finding 5.
func TestNoCredentialColumnExists(t *testing.T) {
	t.Setenv("SMTP_PASSWORD", sentinelEnv)
	t.Setenv("INFOJOBS_PASSWORD", sentinelEnv)
	path := filepath.Join(t.TempDir(), "job-agent.db")
	store := newTestStoreAt(t, path)

	// A full startup + write cycle through the production composition.
	companyID := seedCompany(t, store, "Acme SL")
	_, err := sqlite.NewAbstractOfferRepository(store).Upsert(context.Background(), domain.Offer{
		CompanyID: companyID, Title: "Backend Developer", SourcePortal: "ingest", RawPayload: `{}`,
	})
	require.NoError(t, err)

	for _, table := range []string{"companies", "offers", "drafts", "contacts",
		"research_runs", "worker_state", "profile_cv_refs", "action_proposals"} {
		for _, col := range columnNames(t, store, table) {
			// token_bucket is #11's rate-limit state (normative, OQ-10) — NOT
			// a credential; the plan's word list collided with the schema's
			// own column, so exactly this one is exempted.
			if col == "token_bucket" {
				continue
			}
			for _, secret := range []string{"password", "secret", "token", "credential", "api_key", "apikey"} {
				assert.NotContains(t, col, secret, "table %s has credential-like column", table)
			}
		}
	}
	// Plan-review Finding 4: under WAL a persisted secret would land in the
	// -wal sidecar until checkpoint — checkpoint (truncate) first so the file
	// scan is airtight.
	_, err = store.SQLDB().Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	require.NoError(t, err)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(data), sentinelEnv, "a secret-resolution value reached the database file")
}

// captureOutputs swaps os.Stdout/os.Stderr for temp files for the duration of
// the test and returns readers for what was written (restored in t.Cleanup).
// Call the readers once, at the end — writes after that are not captured.
func captureOutputs(t *testing.T) (readOut, readErrOut func() string) {
	t.Helper()
	oldStdout, oldStderr := os.Stdout, os.Stderr
	outFile, err := os.CreateTemp(t.TempDir(), "stdout-*")
	require.NoError(t, err)
	errFile, err := os.CreateTemp(t.TempDir(), "stderr-*")
	require.NoError(t, err)
	os.Stdout, os.Stderr = outFile, errFile
	t.Cleanup(func() {
		os.Stdout, os.Stderr = oldStdout, oldStderr
		_ = outFile.Close()
		_ = errFile.Close()
	})
	readOut = func() string {
		_ = outFile.Sync()
		data, readErr := os.ReadFile(outFile.Name())
		require.NoError(t, readErr)
		return string(data)
	}
	readErrOut = func() string {
		_ = errFile.Sync()
		data, readErr := os.ReadFile(errFile.Name())
		require.NoError(t, readErr)
		return string(data)
	}
	return readOut, readErrOut
}
