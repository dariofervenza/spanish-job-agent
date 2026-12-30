// Package application holds the use cases and the dispatcher. It never
// imports infrastructure or presentation; it reaches the outside world
// only through injected domain ports. Settings are read by di at
// composition and handed as values to the adapters that need them; the
// dispatcher holds no settings and performs no file I/O. Each handler
// receives ONE input DTO and returns an ack DTO; typed domain errors are
// returned unwrapped so the CLI can classify them.
package application

import (
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/dto"
)

// Dispatcher routes DTOs to the foundation's handlers. It routes, it does
// not decide: no rule lives here, and it holds no state beyond the injected
// ports.
type Dispatcher struct {
	engine domain.AbstractEngine
}

// NewDispatcher builds the dispatcher from injected ports.
func NewDispatcher(engine domain.AbstractEngine) *Dispatcher {
	return &Dispatcher{engine: engine}
}

// Engine is the seam later specs' use cases reach the engine through (the
// foundation's handlers do not call it yet); di's wiring is observable
// through it.
func (d *Dispatcher) Engine() domain.AbstractEngine { return d.engine }

// HandleCommand routes one command DTO. The five skeleton subcommands
// return the typed capability-deferred error; unknown/empty commands are
// validation errors.
func (d *Dispatcher) HandleCommand(command dto.Command) (dto.Ack, error) {
	switch c := command.(type) {
	case dto.DeferredCommand:
		if c.Subcommand == "" {
			return nil, &domain.ValidationError{Message: "unknown command"}
		}
		return nil, &domain.CapabilityDeferredError{Capability: c.Subcommand}
	default:
		return nil, &domain.ValidationError{Message: "unknown command"}
	}
}

// HandleEvent routes one event DTO. No event exists in the foundation's
// scope, so every event is a validation error.
func (d *Dispatcher) HandleEvent(_ dto.Event) (dto.Ack, error) {
	return nil, &domain.ValidationError{Message: "no events are handled yet"}
}

// HandleQuery routes one read-only query DTO. No query exists in the
// foundation's scope — config validation is a composition duty (di loads
// the settings; the `config` subcommand certifies that load), not an
// application behavior — so every query is a validation error. The first
// real query (#17's daemon status, then #18/#19 listings, #22's graph)
// registers here in the feature that owns it, and proves the ack path.
func (d *Dispatcher) HandleQuery(_ dto.Query) (dto.Ack, error) {
	return nil, &domain.ValidationError{Message: "no queries are handled yet"}
}
