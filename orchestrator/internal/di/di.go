// Package di is the ONLY composition root: it builds the object graph from
// settings alone — settings → infrastructure adapters → domain ports →
// application dispatcher → CLI. No other module may construct
// infrastructure; di is the only package outside infrastructure that
// imports it.
package di

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/application"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/cvparsers"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/enginegrpc"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/profileloader"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/settings"
)

// envCvDump opts a run into printing every extracted CV text to the log
// stream (the owner's inspection switch). See Compose.
const envCvDump = "JOB_AGENT_CV_DUMP"

// Composition is the wired application plus the person-owned profile context
// the later discretion consumers (#9/#10/#17/#20/#21) and the CV pipeline read
// from. di is the only place these are built.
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
	// CvTexts holds the successfully extracted CV texts, in cv-list order
	// (empty when the profile lists none). This is the seam spec #7's engine
	// carrier feeds the cv request field from — the ONLY permitted carrier of
	// raw CV text (privacy rule 2).
	CvTexts []CvText
	// Warnings holds the per-file CV degradations (reference + class only,
	// never content). They are DATA: the consumers (#17 daemon / #18 CLI)
	// surface them; the di edge also logs each degrade at warn.
	Warnings []CvWarning
}

// CvText is one successful CV extraction: the profile reference (the cv entry
// as listed in the YAML — a reference may appear in diagnostics) and the
// extracted plain text (content — never logged, never echoed).
type CvText struct {
	Ref  string
	Text string
}

// CvWarning is one per-file CV degradation: the profile reference + failure
// class ONLY (privacy: refs may appear in diagnostics, content never).
type CvWarning struct {
	Ref   string
	Class domain.CvFailureClass
}

// Compose loads the config at configPath (a missing/invalid config fails
// startup here, with a clear error, not at runtime), installs the
// process-wide structured logger at the configured level, loads + strictly
// validates the developer profile (fatal on any problem — spec #4 req 3:
// discretion and targets must be enforceable before the daemon runs), extracts
// every listed CV's text through the port (per-file degrade: a bad CV is a
// warning, never a crash), builds the ONE discretion policy from the profile,
// injects the real gRPC engine adapter into the domain port, and returns the
// composition.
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
		// The message is already sanitized (field path + rule, never a value);
		// logging it at error is the operator-facing signal for the fatal path.
		slog.Error("developer profile rejected", "error", err.Error())
		return nil, err
	}
	slog.Info("developer profile loaded", "path", s.Profile.Path)

	// CV ingestion: per-file degrade (spec #4's severity table) — a missing /
	// unreadable / corrupt CV yields a warning (reference + class only) and the
	// loop CONTINUES; the daemon does not crash on a bad CV.
	var extractor domain.AbstractCvTextExtractor = cvparsers.New()
	cvTexts := make([]CvText, 0, len(profile.Cv))
	warnings := make([]CvWarning, 0, len(profile.Cv))
	for _, cv := range profile.Cv {
		text, extractErr := extractor.Extract(context.Background(), cv.Path)
		if extractErr != nil {
			class := domain.CvFailureExtractionFailed
			var cvErr *domain.CvExtractionError
			if errors.As(extractErr, &cvErr) {
				class = cvErr.Class
			}
			warnings = append(warnings, CvWarning{Ref: cv.Ref, Class: class})
			slog.Warn("cv extraction failed", "ref", cv.Ref, "class", string(class))
			continue
		}
		cvTexts = append(cvTexts, CvText{Ref: cv.Ref, Text: text})
	}
	slog.Info("cv extraction complete", "extracted", len(cvTexts), "total", len(profile.Cv))
	// Opt-in owner inspection switch (owner request, 2026-12-31): with
	// JOB_AGENT_CV_DUMP set for the run, every extracted CV text is logged.
	// OFF by default — the privacy invariant keeps the default log stream
	// content-free (acceptance 9); CV text is sensitive personal data, so the
	// dump is a deliberate per-run choice, never a background behavior.
	if os.Getenv(envCvDump) != "" {
		slog.Info("cv texts dump (opt-in inspection)", "texts", cvTexts)
	}

	policy := domain.NewDiscretionPolicy(profile)
	// Sanitized milestones (docs/logging.md): the profile PATH may appear (#6);
	// content never. The policy line carries the exclusion COUNT + whether the
	// implicit employer rule is armed — never entry content.
	slog.Info("discretion policy active",
		"excluded_organizations", len(profile.Discretion.ExcludedOrganizations),
		"current_employer_rule", profile.EmploymentStatus.CurrentlyEmployed)

	engine, err := enginegrpc.NewClient(s.RustEngine.Address)
	if err != nil {
		return nil, err
	}
	slog.Debug("engine gRPC client ready", "target", s.RustEngine.Address)
	return &Composition{
		Dispatcher: application.NewDispatcher(engine),
		Profile:    profile,
		Policy:     policy,
		CvTexts:    cvTexts,
		Warnings:   warnings,
	}, nil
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
