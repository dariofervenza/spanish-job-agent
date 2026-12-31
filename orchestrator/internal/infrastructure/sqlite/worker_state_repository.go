package sqlite

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/workerstate"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// workerStateRepository implements domain.AbstractWorkerStateRepository over
// Ent (one daemon checkpoint row per portal — and per reserved '#'-prefixed
// non-portal key; #17 owns that fact).
type workerStateRepository struct {
	repoBase
}

var _ domain.AbstractWorkerStateRepository = (*workerStateRepository)(nil)

// NewAbstractWorkerStateRepository builds the worker-state repository over
// the store.
func NewAbstractWorkerStateRepository(store *Store) domain.AbstractWorkerStateRepository {
	return &workerStateRepository{repoBase{client: store.Client()}}
}

// Get returns the checkpoint row for a portal key or *domain.NotFoundError.
func (r *workerStateRepository) Get(ctx context.Context, portal string) (domain.WorkerState, error) {
	if err := r.guard(); err != nil {
		return domain.WorkerState{}, err
	}
	e, err := r.client.WorkerState.Query().Where(workerstate.PortalEQ(portal)).Only(ctx)
	if err != nil {
		return domain.WorkerState{}, mapReadError(err, "worker_state")
	}
	return workerStateFromEnt(e), nil
}

// Save upserts on the portal key, refreshing cursor/token_bucket/last_run_at
// as supplied by the caller plus a repository-stamped updated_at (BD 18).
func (r *workerStateRepository) Save(ctx context.Context, s domain.WorkerState) (domain.WorkerState, error) {
	if err := r.guard(); err != nil {
		return domain.WorkerState{}, err
	}
	var out domain.WorkerState
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		var err error
		out, err = coalesceWorkerState(ctx, client, s)
		return err
	}); err != nil {
		return domain.WorkerState{}, mapWriteError(err, "worker_state", "")
	}
	return out, nil
}

// coalesceWorkerState is Save's transaction body: SELECT-then-write on the
// unique portal key (_txlock=immediate makes the pair race-safe).
func coalesceWorkerState(ctx context.Context, client *ent.Client, s domain.WorkerState) (domain.WorkerState, error) {
	now := timeNowUTC()
	existing, err := client.WorkerState.Query().Where(workerstate.PortalEQ(s.Portal)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return domain.WorkerState{}, err
	}
	if err == nil {
		u := existing.Update().
			SetCursor(s.Cursor).
			SetUpdatedAt(now)
		applyOpt(s.TokenBucket, u.SetTokenBucket, u.ClearTokenBucket)
		applyOpt(utcPtr(s.LastRunAt), u.SetLastRunAt, u.ClearLastRunAt)
		updated, err := u.Save(ctx)
		if err != nil {
			return domain.WorkerState{}, err
		}
		return workerStateFromEnt(updated), nil
	}
	created, err := client.WorkerState.Create().
		SetPortal(s.Portal).
		SetCursor(s.Cursor).
		SetUpdatedAt(now).
		SetNillableTokenBucket(s.TokenBucket).
		SetNillableLastRunAt(utcPtr(s.LastRunAt)).
		Save(ctx)
	if err != nil {
		return domain.WorkerState{}, err
	}
	return workerStateFromEnt(created), nil
}
