// Package presentation is the transport layer: it parses arguments, builds
// exactly one DTO, calls the dispatcher, and maps acks/errors to user
// output. It never imports infrastructure.
package presentation

import (
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// MapError is the spec's exit-code table as code: success is handled by the
// caller (exit 0); ANY error exits 1 with an `error: <message>` diagnostic.
// Expected/business errors carry their meaningful message; anything
// unexpected (including wrapped or unknown errors) is generic and provably
// free of internals. Typed domain errors must be propagated unwrapped for
// this to classify them.
func MapError(err error) (code int, message string) {
	switch err.(type) {
	case *domain.ValidationError,
		*domain.ModelUnavailableError,
		*domain.ModelTimeoutError,
		*domain.InvalidModelOutputError,
		*domain.ModelRefusedError,
		*domain.CapabilityDeferredError:
		return 1, err.Error()
	default:
		return 1, domain.UnexpectedMessage
	}
}
