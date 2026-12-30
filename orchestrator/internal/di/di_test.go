package di

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/enginegrpc"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func TestComposeWiresTheRealEngineAdapter(t *testing.T) {
	path := writeConfig(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n")
	dispatcher, err := Compose(path)
	require.NoError(t, err)
	_, ok := dispatcher.Engine().(*enginegrpc.EngineClient)
	assert.True(t, ok, "engine port = %T, want the real gRPC adapter", dispatcher.Engine())
}

func TestComposeFailsOnInvalidConfig(t *testing.T) {
	_, err := Compose(writeConfig(t, "targets:\n  salary: 45000\n"))
	var ve *domain.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Contains(t, ve.Message, "targets")
}

func TestComposeFailsOnMissingConfig(t *testing.T) {
	_, err := Compose(filepath.Join(t.TempDir(), "absent.yaml"))
	var ve *domain.ValidationError
	require.ErrorAs(t, err, &ve)
}
