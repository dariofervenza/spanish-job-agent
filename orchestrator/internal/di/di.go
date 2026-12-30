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
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/enginegrpc"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/settings"
)

// Compose loads the config at configPath (a missing/invalid config fails
// startup here, with a clear error, not at runtime), installs the
// process-wide structured logger at the configured level, injects the real
// gRPC adapter into the domain port, and returns the wired dispatcher.
// Reading settings is the composition root's duty: di loads them once and
// hands values to the adapters that need them (the engine address); the
// dispatcher holds no settings. Config validation is startup itself — the
// `config` subcommand's only job is to certify that this load succeeded.
func Compose(configPath string) (*application.Dispatcher, error) {
	s, err := settings.Load(configPath)
	if err != nil {
		return nil, err
	}
	setupLogging(s.Logging.Level)
	slog.Debug("settings loaded", "logging.level", s.Logging.Level)
	engine, err := enginegrpc.NewClient(s.RustEngine.Address)
	if err != nil {
		return nil, err
	}
	slog.Debug("engine gRPC client ready", "target", s.RustEngine.Address)
	return application.NewDispatcher(engine), nil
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
