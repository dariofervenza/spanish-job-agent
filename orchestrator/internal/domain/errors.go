package domain

import "fmt"

// UnexpectedMessage is the fixed generic message for unexpected failures.
// It carries no detail, so it provably cannot leak internals or credentials.
const UnexpectedMessage = "internal job-agent error"

// ValidationError is an expected/business error: argument, config, or
// payload validation. The message is meaningful and caller-safe.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// ModelUnavailableError surfaces the engine's model_unavailable category
// (strata unreachable / down, or the engine itself unreachable).
type ModelUnavailableError struct {
	Message string
}

func (e *ModelUnavailableError) Error() string { return e.Message }

// ModelTimeoutError surfaces the engine's model_timeout category.
type ModelTimeoutError struct {
	Message string
}

func (e *ModelTimeoutError) Error() string { return e.Message }

// InvalidModelOutputError surfaces the engine's invalid_model_output
// category (response could not be parsed/structured).
type InvalidModelOutputError struct {
	Message string
}

func (e *InvalidModelOutputError) Error() string { return e.Message }

// ModelRefusedError surfaces the engine's model_refused category.
type ModelRefusedError struct {
	Message string
}

func (e *ModelRefusedError) Error() string { return e.Message }

// CapabilityDeferredError is the typed error the skeleton subcommands
// return until their owning specs land — honest, never fake data.
type CapabilityDeferredError struct {
	Capability string
}

func (e *CapabilityDeferredError) Error() string {
	return fmt.Sprintf("%s is not implemented in this build", e.Capability)
}

// UnexpectedError is an unexpected failure whose details must never reach
// the user: Error() returns the fixed generic message.
type UnexpectedError struct{}

func (e *UnexpectedError) Error() string { return UnexpectedMessage }
