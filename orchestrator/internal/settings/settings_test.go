package settings_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/settings"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func validationMessage(t *testing.T, err error) string {
	t.Helper()
	var ve *domain.ValidationError
	require.ErrorAs(t, err, &ve)
	return ve.Message
}

func TestValidConfigLoadsGoSettings(t *testing.T) {
	path := writeConfig(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\nprofile:\n  path: developer_profile.yaml\n")
	s, err := settings.Load(path)
	require.NoError(t, err)
	assert.Equal(t, "http://127.0.0.1:50051", s.RustEngine.Address)
	assert.Equal(t, filepath.Join(filepath.Dir(path), "developer_profile.yaml"), s.Profile.Path)
}

func TestMissingOptionalKeysMaterializeDefaults(t *testing.T) {
	path := writeConfig(t, "model:\n  default_model: qwen4\n") // Rust-owned section: parsed, not materialized
	s, err := settings.Load(path)
	require.NoError(t, err)
	assert.Equal(t, settings.DefaultEngineAddress, s.RustEngine.Address)
	assert.Equal(t, filepath.Join(filepath.Dir(path), settings.DefaultProfilePath), s.Profile.Path)
}

func TestPersonOwnedSectionsFailStartup(t *testing.T) {
	for _, section := range []string{"targets", "discretion", "bogus"} {
		_, err := settings.Load(writeConfig(t, section+": {}\n"))
		assert.Contains(t, validationMessage(t, err), section)
	}
}

func TestInvalidEngineAddressFailsStartup(t *testing.T) {
	_, err := settings.Load(writeConfig(t, "rust_engine:\n  address: \"not-a-url\"\n"))
	assert.Contains(t, validationMessage(t, err), "rust_engine.address")
}

func TestMissingConfigFileFailsStartup(t *testing.T) {
	_, err := settings.Load(filepath.Join(t.TempDir(), "absent.yaml"))
	validationMessage(t, err) // a *domain.ValidationError, however the read failed
}

// TestAbsoluteProfilePathIsUsedAsIs pins a correctness fix: a RELATIVE
// profile.path resolves against the config file's directory, but an ABSOLUTE
// one must be used as-is. filepath.Join(dir, "/abs") would wrongly nest the
// absolute path under the config dir, producing a path that does not exist
// (#4 would then fail to load the profile).
func TestAbsoluteProfilePathIsUsedAsIs(t *testing.T) {
	path := writeConfig(t, "profile:\n  path: /opt/profiles/dev.yaml\n")
	s, err := settings.Load(path)
	require.NoError(t, err)
	assert.Equal(t, "/opt/profiles/dev.yaml", s.Profile.Path, "absolute path must be unchanged")
}

// TestHttpsEngineAddressFailsStartup pins the https-downgrade fix: the gRPC
// client always dials plaintext, so an https:// address is rejected at load
// rather than silently dialed unencrypted.
func TestHttpsEngineAddressFailsStartup(t *testing.T) {
	_, err := settings.Load(writeConfig(t, "rust_engine:\n  address: \"https://127.0.0.1:50051\"\n"))
	assert.Contains(t, validationMessage(t, err), "rust_engine.address")
}

// TestUnreadableConfigIsNotReportedAsNotFound pins the read-error fix: a
// directory (or unreadable file) is a READ failure, not "not found".
func TestUnreadableConfigIsNotReportedAsNotFound(t *testing.T) {
	_, err := settings.Load(t.TempDir()) // a directory: ReadFile fails with EISDIR
	assert.NotContains(t, validationMessage(t, err), "not found")
}

func TestLoggingLevelLoadsAndDefaults(t *testing.T) {
	s, err := settings.Load(writeConfig(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\nlogging:\n  level: \"debug\"\n"))
	require.NoError(t, err)
	assert.Equal(t, "debug", s.Logging.Level)

	s, err = settings.Load(writeConfig(t, "model:\n  default_model: qwen4\n"))
	require.NoError(t, err)
	assert.Equal(t, settings.DefaultLogLevel, s.Logging.Level)
}

func TestInvalidLoggingLevelFailsStartup(t *testing.T) {
	_, err := settings.Load(writeConfig(t, "logging:\n  level: \"verbose\"\n"))
	assert.Contains(t, validationMessage(t, err), "logging.level")
}

func TestStoragePathMaterializes(t *testing.T) {
	path := writeConfig(t, "storage:\n  path: job-agent.db\n")
	s, err := settings.Load(path)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(filepath.Dir(path), "job-agent.db"), s.Storage.Path,
		"relative storage.path resolves against the config directory (#3's path rule)")
}

func TestStoragePathAbsentStaysEmpty(t *testing.T) {
	path := writeConfig(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n")
	s, err := settings.Load(path)
	require.NoError(t, err, "#2's loader must stay green for configs without a storage section")
	assert.Empty(t, s.Storage.Path, "Storage.Path must be empty when the section is absent")
}

func TestStoragePathPresentButEmptyFails(t *testing.T) {
	_, err := settings.Load(writeConfig(t, "storage:\n  path: \"\"\n"))
	assert.Contains(t, validationMessage(t, err), "storage.path")
}
