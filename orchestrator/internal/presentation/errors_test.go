package presentation_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/presentation"
)

func TestMapErrorCoversTheExitCodeTable(t *testing.T) {
	meaningful := []error{
		&domain.ValidationError{Message: "unknown subcommand: bogus"},
		&domain.ModelUnavailableError{Message: "the Rust engine is unreachable"},
		&domain.ModelTimeoutError{Message: "the Rust engine did not respond in time"},
		&domain.InvalidModelOutputError{Message: "response could not be parsed"},
		&domain.ModelRefusedError{Message: "the model refused the task"},
		&domain.CapabilityDeferredError{Capability: "daemon"},
	}
	for _, err := range meaningful {
		code, message := presentation.MapError(err)
		assert.Equal(t, 1, code)
		assert.NotEmpty(t, message)
		assert.NotEqual(t, domain.UnexpectedMessage, message, "must be meaningful, not generic")
	}
}

func TestMapErrorIsGenericForUnexpectedAndUnknownErrors(t *testing.T) {
	leaked := errors.New("dial tcp 10.0.0.5:50051: password=hunter2 at /home/owner/config.yaml")
	for _, err := range []error{&domain.UnexpectedError{}, leaked} {
		code, message := presentation.MapError(err)
		assert.Equal(t, 1, code)
		assert.Equal(t, domain.UnexpectedMessage, message)
		for _, leak := range []string{"hunter2", "10.0.0.5", "/home/owner"} {
			assert.NotContains(t, message, leak)
		}
	}
}
