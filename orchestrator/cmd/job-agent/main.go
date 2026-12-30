// Command job-agent is the orchestrator's CLI entry point: it builds the
// composition root (di) and hands control to presentation.Run.
package main

import (
	"os"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/di"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/presentation"
)

func main() {
	os.Exit(presentation.Run(di.Compose, os.Args[1:], os.Stdout, os.Stderr))
}
