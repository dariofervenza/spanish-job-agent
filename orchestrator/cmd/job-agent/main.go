// Command job-agent is the orchestrator's CLI entry point: it builds the
// composition root (di) and hands control to presentation.Run.
package main

import (
	"os"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/application"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/di"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/presentation"
)

func main() {
	// presentation.Run wires the application dispatcher; di.Compose returns the
	// full composition (dispatcher + profile + discretion policy), so the
	// dispatcher is extracted here at the edge.
	os.Exit(presentation.Run(func(configPath string) (*application.Dispatcher, error) {
		comp, err := di.Compose(configPath)
		if err != nil {
			return nil, err
		}
		return comp.Dispatcher, nil
	}, os.Args[1:], os.Stdout, os.Stderr))
}
