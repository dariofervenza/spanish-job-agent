package sqlite_test

import (
	"context"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestActionProposalRoundTripAndNullableRunID(t *testing.T) {
	store := newTestStore(t)
	runs := sqlite.NewAbstractResearchRunRepository(store)
	run, err := runs.Start(context.Background())
	require.NoError(t, err)
	repo := sqlite.NewAbstractActionProposalRepository(store)
	ctx := context.Background()

	allowed, err := repo.Create(ctx, domain.ActionProposal{
		RunID: &run.ID, ActionType: "shortlist_offer", Payload: `{"offer_id":1}`,
		GateDecision: "allowed", Outcome: ptrStr("executed"),
	})
	require.NoError(t, err)
	denied, err := repo.Create(ctx, domain.ActionProposal{
		ActionType: "send_email", Payload: `{"draft_id":1}`, GateDecision: "denied",
	})
	require.NoError(t, err)
	require.NotNil(t, allowed.RunID)
	assert.Equal(t, run.ID, *allowed.RunID)
	require.NotNil(t, allowed.Outcome)
	assert.Equal(t, "executed", *allowed.Outcome)
	assert.Nil(t, denied.RunID, "a non-run proposal keeps NULL run_id")
	assert.Nil(t, denied.Outcome, "a denied row has no outcome")
	assert.Nil(t, denied.GateReason)
	got, err := repo.ListByRun(ctx, run.ID)
	require.NoError(t, err)
	require.Len(t, got, 1, "ListByRun returns exactly the run's proposal")
	assert.Equal(t, allowed.ID, got[0].ID)
}
