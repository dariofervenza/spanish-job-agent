package application_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/application"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/dto"
)

type fakeEngine struct{ calls int }

func (f *fakeEngine) NormalizeJobs(context.Context, []string) ([]domain.NormalizedJob, error) {
	f.calls++
	return nil, nil
}

func TestDeferredSubcommandReturnsTypedError(t *testing.T) {
	d := application.NewDispatcher(&fakeEngine{})
	_, err := d.HandleCommand(dto.DeferredCommand{Subcommand: "daemon"})
	var deferred *domain.CapabilityDeferredError
	require.ErrorAs(t, err, &deferred)
	assert.Equal(t, "daemon", deferred.Capability)
}

type testOnlyEvent struct{}

func TestHandleEventHasNoEventInScope(t *testing.T) {
	d := application.NewDispatcher(&fakeEngine{})
	_, err := d.HandleEvent(testOnlyEvent{})
	var ve *domain.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Equal(t, "no events are handled yet", ve.Message)
}

// TestUnknownCommandAndQueryAreValidationError pins the foundation's honest
// status: no real event or query DTO exists in scope, so both handlers reject
// everything with typed validation errors. The first real query (#17's daemon
// status) is what proves HandleQuery's accept path.
func TestUnknownCommandAndQueryAreValidationError(t *testing.T) {
	d := application.NewDispatcher(&fakeEngine{})
	for _, cmd := range []dto.Command{struct{}{}, dto.DeferredCommand{}} {
		_, err := d.HandleCommand(cmd)
		assert.Error(t, err, "unknown/empty command must not be accepted")
	}
	_, err := d.HandleQuery(struct{}{})
	assert.Error(t, err, "unknown query must not be accepted")
}
