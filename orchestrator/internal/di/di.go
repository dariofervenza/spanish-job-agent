// Package di is the ONLY composition root: it builds the object graph from
// settings alone — settings → infrastructure adapters → domain ports →
// application dispatcher → CLI. No other module may construct
// infrastructure; di is the only package outside infrastructure that
// imports it.
package di

import (
	"log/slog"
	"os"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/application"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/enginegrpc"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/profileloader"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/settings"
)

// Composition is the wired application plus the person-owned profile context
// the later discretion consumers (#9/#10/#17/#20/#21) and the CV pipeline (#5)
// read from. di is the only place these are built.
type Composition struct {
	// Dispatcher is the wired application dispatcher (the real engine port
	// injected).
	Dispatcher *application.Dispatcher
	// Profile is the validated, materialized developer profile.
	Profile *domain.DeveloperProfile
	// Policy is the ONE discretion policy, built from the profile and injected
	// for every consumer that could contact an organization (never
	// re-implemented per feature).
	Policy *domain.DiscretionPolicy
}

// Compose loads the config at configPath (a missing/invalid config fails
// startup here, with a clear error, not at runtime), installs the
// process-wide structured logger at the configured level, loads + strictly
// validates the developer profile (fatal on any problem — spec #4 req 3:
// discretion and targets must be enforceable before the daemon runs), builds
// the ONE discretion policy from it, injects the real gRPC engine adapter into
// the domain port, and returns the composition.
//
// di resolves the profile path (settings owns profile.path) and hands it to
// the infrastructure profile source through the AbstractProfileSource port —
// the source imports no settings type (strict hexagonal). Reading settings is
// the composition root's duty: the dispatcher and policy hold no settings.
// Config + profile validation is startup itself — the `config` subcommand's
// only job is to certify that this load succeeded.
func Compose(configPath string) (*Composition, error) {
	s, err := settings.Load(configPath)
	if err != nil {
		return nil, err
	}
	setupLogging(s.Logging.Level)
	slog.Debug("settings loaded", "logging.level", s.Logging.Level)

	var source domain.AbstractProfileSource = profileloader.New()
	profile, err := source.Load(s.Profile.Path)
	if err != nil {
		return nil, err
	}
	policy := domain.NewDiscretionPolicy(profile)
	// Sanitized milestones (docs/logging.md): the profile PATH may appear (#6);
	// content never. The policy line carries the exclusion COUNT + whether the
	// implicit employer rule is armed — never entry content.
	slog.Info("developer profile loaded", "path", s.Profile.Path)
	slog.Info("discretion policy active",
		"excluded_organizations", len(profile.Discretion.ExcludedOrganizations),
		"current_employer_rule", profile.EmploymentStatus.CurrentlyEmployed)

	engine, err := enginegrpc.NewClient(s.RustEngine.Address)
	if err != nil {
		return nil, err
	}
	slog.Debug("engine gRPC client ready", "target", s.RustEngine.Address)
	return &Composition{Dispatcher: application.NewDispatcher(engine), Profile: profile, Policy: policy}, nil
}

// setupLogging installs the structured logger on stderr — stdout is the CLI
// contract surface (results and `error:` diagnostics), never a log stream.
// settings.Load validates the level, so the default arm is unreachable in
// practice; Info keeps the mapping total.
func setupLogging(level string) {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slogLevel})))
}
