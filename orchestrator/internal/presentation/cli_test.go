package presentation_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/application"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/di"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/presentation"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	// Profile loading is unconditional at startup (builder decision #9), so
	// every config fixture needs a minimal valid profile beside it.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "developer_profile.yaml"), []byte("identity:\n  name: \"Dario\"\n"), 0o600))
	return path
}

// diComposeAdapter adapts di.Compose (which returns the full composition:
// dispatcher + profile + discretion policy) to the presentation.Compose
// signature, which wants just the dispatcher.
func diComposeAdapter(configPath string) (*application.Dispatcher, error) {
	comp, err := di.Compose(configPath)
	if err != nil {
		return nil, err
	}
	return comp.Dispatcher, nil
}

// fakeCompose returns a dispatcher wired with local fakes and records calls.
func fakeCompose(t *testing.T) (compose *presentation.Compose, calls *int) {
	t.Helper()
	n := 0
	var c presentation.Compose = func(string) (*application.Dispatcher, error) {
		n++
		return application.NewDispatcher(fakeEngine{}), nil
	}
	compose = &c
	calls = &n
	return
}

type fakeEngine struct{}

func (fakeEngine) NormalizeJobs(context.Context, []string) ([]domain.NormalizedJob, error) {
	return nil, nil
}

func run(t *testing.T, compose presentation.Compose, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	code = presentation.Run(compose, args, &outBuf, &errBuf)
	stdout = outBuf.String()
	stderr = errBuf.String()
	return
}

func assertErrorConvention(t *testing.T, code int, stdout, stderr string) {
	t.Helper()
	assert.Equal(t, 1, code)
	assert.Empty(t, stdout, "stdout must be empty on error, got %q", stdout)
	assert.True(t, strings.HasPrefix(stderr, "error:"), "stderr = %q, want error: <message>", stderr)
	assert.Equal(t, 1, strings.Count(stderr, "\n"), "stderr = %q, want exactly one newline", stderr)
}

func TestConfigPrintsConfigValidWithOneNewline(t *testing.T) {
	compose, _ := fakeCompose(t)
	code, stdout, stderr := run(t, *compose, "config")
	require.Zero(t, code)
	assert.Equal(t, "config valid\n", stdout)
	assert.Empty(t, stderr)
}

func TestConfigEndToEndLoadsSettingsThroughDI(t *testing.T) {
	path := writeConfig(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n")
	code, stdout, stderr := run(t, diComposeAdapter, "config", "--config", path)
	require.Zero(t, code)
	assert.Equal(t, "config valid\n", stdout)
	assert.Empty(t, stderr)
}

func TestConfigRejectsBadConfigEndToEnd(t *testing.T) {
	path := writeConfig(t, "discretion:\n  employed: true\n")
	code, stdout, stderr := run(t, diComposeAdapter, "config", "--config", path)
	assertErrorConvention(t, code, stdout, stderr)
	assert.Contains(t, stderr, "discretion", "want it to name the person-owned section")
}

func TestDeferredSubcommandsReturnTypedErrorNotFakeData(t *testing.T) {
	for _, sub := range []string{"daemon", "review", "send", "ingest", "track"} {
		compose, _ := fakeCompose(t)
		code, stdout, stderr := run(t, *compose, sub)
		assertErrorConvention(t, code, stdout, stderr)
		assert.Equal(t, "error: "+sub+" is not implemented in this build\n", stderr)
	}
}

func TestNoArgumentsIsUsageError(t *testing.T) {
	compose, calls := fakeCompose(t)
	code, stdout, stderr := run(t, *compose)
	assertErrorConvention(t, code, stdout, stderr)
	assert.Zero(t, *calls, "a usage error must not compose/wire anything")
}

func TestUnknownSubcommandIsUsageError(t *testing.T) {
	compose, calls := fakeCompose(t)
	code, stdout, stderr := run(t, *compose, "bogus")
	assertErrorConvention(t, code, stdout, stderr)
	assert.Contains(t, stderr, "bogus")
	assert.Zero(t, *calls)
}

func TestUnknownFlagIsUsageError(t *testing.T) {
	compose, _ := fakeCompose(t)
	code, stdout, stderr := run(t, *compose, "config", "--bogus")
	assertErrorConvention(t, code, stdout, stderr)
	assert.Contains(t, stderr, "--bogus")
}

func TestConfigRejectsPositionalArguments(t *testing.T) {
	compose, calls := fakeCompose(t)
	code, stdout, stderr := run(t, *compose, "config", "show")
	assertErrorConvention(t, code, stdout, stderr)
	assert.Zero(t, *calls, "a usage error must not compose/wire anything")
}

func TestConfigFlagWithoutValueIsUsageError(t *testing.T) {
	compose, calls := fakeCompose(t)
	code, stdout, stderr := run(t, *compose, "--config")
	assertErrorConvention(t, code, stdout, stderr)
	assert.Contains(t, stderr, "--config requires a path")
	assert.Zero(t, *calls)
}

func TestUnexpectedFailureLeaksNothing(t *testing.T) {
	// Settings errors now originate in Compose (the application performs no
	// file I/O), so the unexpected failure is injected there.
	var compose presentation.Compose = func(string) (*application.Dispatcher, error) {
		return nil, &domain.UnexpectedError{}
	}
	code, stdout, stderr := run(t, compose, "config")
	assertErrorConvention(t, code, stdout, stderr)
	assert.Equal(t, "error: "+domain.UnexpectedMessage+"\n", stderr)
}

func TestSecretsNeverReachOutput(t *testing.T) {
	path := writeConfig(t, "smtp:\n  password: env:SMTP_PASS\n")
	code, stdout, stderr := run(t, diComposeAdapter, "config", "--config", path)
	require.Zero(t, code)
	assert.Equal(t, "config valid\n", stdout)
	for _, leak := range []string{"SMTP_PASS", "env:"} {
		assert.NotContains(t, stdout, leak)
		assert.NotContains(t, stderr, leak)
	}
}
