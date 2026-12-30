package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTypedErrorsCarryTheirMeaningfulMessage(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{&ValidationError{Message: "company must not be empty"}, "company must not be empty"},
		{&ModelUnavailableError{Message: "strata down"}, "strata down"},
		{&ModelTimeoutError{Message: "timed out"}, "timed out"},
		{&InvalidModelOutputError{Message: "unparseable"}, "unparseable"},
		{&ModelRefusedError{Message: "refused"}, "refused"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, c.err.Error())
	}
}

func TestCapabilityDeferredErrorNamesTheCapability(t *testing.T) {
	err := &CapabilityDeferredError{Capability: "daemon"}
	assert.Equal(t, "daemon is not implemented in this build", err.Error())
}

func TestUnexpectedErrorIsGenericAndDetailFree(t *testing.T) {
	err := &UnexpectedError{}
	assert.Equal(t, UnexpectedMessage, err.Error())
	assert.Equal(t, "internal job-agent error", UnexpectedMessage)
}
