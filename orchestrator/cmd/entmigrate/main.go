// Command entmigrate applies the Ent schema (Schema.Create — idempotent) to
// the storage database named by --config and exits. It is the explicit
// migrate step for #6: the app also migrates on Open, but deployment (#24)
// and operators need a way to bring the schema up to date without starting
// the app. scripts/migrate.sh wraps this command.
//
// Success signal: the di "storage ready" line on stderr (house logging
// standard); stdout stays contract-free. Failures are one line on stderr +
// exit 1 (the CLI error convention — the messages are already sanitized: no
// path, no driver internals).
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/di"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/settings"
)

func main() {
	configPath := flag.String("config", "", "path to config.yaml (reads storage.path)")
	flag.Parse()
	if *configPath == "" {
		fmt.Fprintln(os.Stderr, "error: --config is required")
		os.Exit(1)
	}
	s, err := settings.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	storage, err := di.StorageFromSettings(s)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if err := storage.Store.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
