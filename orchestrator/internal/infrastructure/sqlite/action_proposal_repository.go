package sqlite

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/actionproposal"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// actionProposalRepository implements domain.AbstractActionProposalRepository
// over Ent (the audit trail; #10 owns the allowlist + gate).
type actionProposalRepository struct {
	repoBase
}

var _ domain.AbstractActionProposalRepository = (*actionProposalRepository)(nil)

// NewAbstractActionProposalRepository builds the action-proposal repository
// over the store.
func NewAbstractActionProposalRepository(store *Store) domain.AbstractActionProposalRepository {
	return &actionProposalRepository{repoBase{client: store.Client()}}
}

// Create inserts an audit row (created_at stamped — BD 18). RunID NULL is
// legal (#10's non-run proposals); a denied row has no outcome.
func (r *actionProposalRepository) Create(ctx context.Context, p domain.ActionProposal) (domain.ActionProposal, error) {
	if err := r.guard(); err != nil {
		return domain.ActionProposal{}, err
	}
	gate, err := gateDecision(p.GateDecision)
	if err != nil {
		return domain.ActionProposal{}, err
	}
	outcome, err := outcomePtr(p.Outcome)
	if err != nil {
		return domain.ActionProposal{}, err
	}
	now := timeNowUTC()
	var out domain.ActionProposal
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		created, err := client.ActionProposal.Create().
			SetActionType(p.ActionType).
			SetPayload(p.Payload).
			SetGateDecision(gate).
			SetCreatedAt(now).
			SetNillableRunID(idToIntPtr(p.RunID)).
			SetNillableGateReason(p.GateReason).
			SetNillableOutcome(outcome).
			Save(ctx)
		if err != nil {
			return err
		}
		out = actionProposalFromEnt(created)
		return nil
	}); err != nil {
		return domain.ActionProposal{}, mapWriteError(err, "action_proposal", "research_run")
	}
	return out, nil
}

// ListByRun returns the run's proposals ordered by id ascending.
func (r *actionProposalRepository) ListByRun(ctx context.Context, runID int64) ([]domain.ActionProposal, error) {
	if err := r.guard(); err != nil {
		return nil, err
	}
	entities, err := r.client.ActionProposal.Query().
		Where(actionproposal.RunIDEQ(int(runID))).
		Order(ent.Asc(actionproposal.FieldID)).All(ctx)
	if err != nil {
		return nil, mapReadError(err, "action_proposal")
	}
	out := make([]domain.ActionProposal, 0, len(entities))
	for _, e := range entities {
		out = append(out, actionProposalFromEnt(e))
	}
	return out, nil
}
