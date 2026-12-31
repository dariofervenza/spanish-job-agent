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

// writeConfig writes a config.yaml + a minimal valid developer_profile.yaml side
// by side and returns the config path. Profile loading is unconditional at
// startup (builder decision #9), so every config fixture needs a valid profile
// beside it.
func writeConfig(t *testing.T, body string) string {
	t.Helper()
	return writeStartup(t, body, "identity:\n  name: \"Dario\"\n")
}

// writeStartup writes a config.yaml + the given developer_profile.yaml side by
// side (the default profile.path resolves against the config dir) and returns
// the config path. An empty profileBody writes no profile (the missing-profile
// case).
func writeStartup(t *testing.T, configBody, profileBody string) string {
	t.Helper()
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(cfg, []byte(configBody), 0o600))
	if profileBody != "" {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "developer_profile.yaml"), []byte(profileBody), 0o600))
	}
	return cfg
}

func TestComposeWiresTheRealEngineAdapter(t *testing.T) {
	path := writeConfig(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n")
	comp, err := Compose(path)
	require.NoError(t, err)
	_, ok := comp.Dispatcher.Engine().(*enginegrpc.EngineClient)
	assert.True(t, ok, "engine port = %T, want the real gRPC adapter", comp.Dispatcher.Engine())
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

// TestComposeInjectsPolicyBuiltFromProfile pins acceptance 8 at the di level:
// consumers get the ONE discretion policy, built from the profile and injected
// via di — never a per-feature copy.
func TestComposeInjectsPolicyBuiltFromProfile(t *testing.T) {
	cfg := writeStartup(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n",
		"identity:\n  name: \"Dario\"\n"+
			"employment_status:\n  currently_employed: true\n  current_employer:\n    name: \"Acme\"\n    domains: [\"acme.com\"]\n")
	comp, err := Compose(cfg)
	require.NoError(t, err)
	require.NotNil(t, comp.Profile)
	require.NotNil(t, comp.Policy)
	excluded := comp.Policy.Check(domain.OrganizationRef{Name: "Acme Systems SL"})
	assert.True(t, excluded.Excluded, "the current employer must be flagged")
	assert.Equal(t, "current_employer", excluded.Rule)
	assert.False(t, comp.Policy.Check(domain.OrganizationRef{Name: "Umbrella GmbH"}).Excluded,
		"a non-excluded org must pass")
}

// TestComposeFatalOnMissingAndInvalidProfile pins spec #4 req 3: the profile is
// fatal on any problem, before the engine adapter is built, with a sanitized
// error (never the value).
func TestComposeFatalOnMissingAndInvalidProfile(t *testing.T) {
	cfg := writeStartup(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n", "") // no profile
	_, err := Compose(cfg)
	var ve *domain.ValidationError
	require.ErrorAs(t, err, &ve, "a missing profile must be a fatal validation error")

	invalid := writeStartup(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n", "identity:\n  name: 42\n")
	_, err = Compose(invalid)
	require.ErrorAs(t, err, &ve)
	// name: 42 is a decode-level type error (strictString rejects the !!int
	// scalar), so it sanitizes to the generic message — fatal, never echoing the
	// value. Field-pathed messages for the semantic errors are pinned in the
	// profileloader tests.
	assert.NotContains(t, ve.Message, "42", "the sanitized error must not echo the value")
}
