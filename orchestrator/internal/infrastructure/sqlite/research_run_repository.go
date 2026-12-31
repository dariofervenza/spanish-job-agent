package sqlite

import (
	"context"
	"log/slog"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/researchrun"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// researchRunRepository implements domain.AbstractResearchRunRepository over
// Ent. RecoverStale is invoked EXPLICITLY by the daemon/CLI start path (#17);
// Open/Schema.Create never recover autonomously (Builder decision 11).
type researchRunRepository struct {
	repoBase
}

var _ domain.AbstractResearchRunRepository = (*researchRunRepository)(nil)

// NewAbstractResearchRunRepository builds the research-run repository over
// the store.
func NewAbstractResearchRunRepository(store *Store) domain.AbstractResearchRunRepository {
	return &researchRunRepository{repoBase{client: store.Client()}}
}

// Start inserts a `running` row stamped started_at (BD 18) and returns it.
func (r *researchRunRepository) Start(ctx context.Context) (domain.ResearchRun, error) {
	if err := r.guard(); err != nil {
		return domain.ResearchRun{}, err
	}
	now := timeNowUTC()
	var out domain.ResearchRun
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		created, err := client.ResearchRun.Create().
			SetStatus(researchrun.StatusRunning).
			SetStartedAt(now).
			Save(ctx)
		if err != nil {
			return err
		}
		out = researchRunFromEnt(created)
		return nil
	}); err != nil {
		return domain.ResearchRun{}, mapWriteError(err, "research_run", "")
	}
	return out, nil
}

// Complete closes a run: status=completed, ended_at stamped, summary stored
// (opaque JSON text; an empty string stores NULL).
func (r *researchRunRepository) Complete(ctx context.Context, id int64, summary string) (domain.ResearchRun, error) {
	return r.closeRun(ctx, id, domain.RunCompleted, true, summary)
}

// Fail closes a run: status=failed, ended_at stamped, cause stored (sanitized
// class only; an empty string stores NULL).
func (r *researchRunRepository) Fail(ctx context.Context, id int64, cause string) (domain.ResearchRun, error) {
	return r.closeRun(ctx, id, domain.RunFailed, false, cause)
}

// closeRun is Complete/Fail's shared mechanics: one transaction updating
// status + ended_at + the payload column (isSummary picks it), then the
// updated row comes back from the update itself. A missing id is the typed
// NotFoundError via the update's not-found.
func (r *researchRunRepository) closeRun(ctx context.Context, id int64, status domain.RunStatus, isSummary bool, payload string) (domain.ResearchRun, error) {
	if err := r.guard(); err != nil {
		return domain.ResearchRun{}, err
	}
	entStatus, err := runStatus(status)
	if err != nil {
		return domain.ResearchRun{}, err
	}
	now := timeNowUTC()
	var out domain.ResearchRun
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		u := client.ResearchRun.UpdateOneID(int(id)).
			SetStatus(entStatus).
			SetEndedAt(now)
		setRunPayload(u, isSummary, payload)
		updated, err := u.Save(ctx)
		if err != nil {
			return err
		}
		out = researchRunFromEnt(updated)
		return nil
	}); err != nil {
		return domain.ResearchRun{}, mapWriteError(err, "research_run", "")
	}
	return out, nil
}

// setRunPayload applies Complete/Fail's payload column: the sanitized class
// or summary text, with an empty string storing NULL (the schema's rule).
func setRunPayload(u *ent.ResearchRunUpdateOne, isSummary bool, payload string) {
	if isSummary {
		if payload == "" {
			u.ClearSummary()
		} else {
			u.SetSummary(payload)
		}
		return
	}
	if payload == "" {
		u.ClearError()
	} else {
		u.SetError(payload)
	}
}

// RecoverStale marks every committed `running` row `failed` with the sanitized
// class 'interrupted' (the superseded Feature-10 precedent the spec re-grounds)
// and returns how many were recovered. It is the daemon/CLI start path's call
// (#17) — storage never does it on open.
func (r *researchRunRepository) RecoverStale(ctx context.Context) (int64, error) {
	if err := r.guard(); err != nil {
		return 0, err
	}
	var recovered int64
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		n, err := client.ResearchRun.Update().
			Where(researchrun.StatusEQ(researchrun.StatusRunning)).
			SetStatus(researchrun.StatusFailed).
			SetError("interrupted").
			SetEndedAt(timeNowUTC()).
			Save(ctx)
		if err != nil {
			return err
		}
		recovered = int64(n)
		return nil
	}); err != nil {
		return 0, mapWriteError(err, "research_run", "")
	}
	// The plan's logging section assigns this a warn line: count + sanitized
	// class, never internals. A zero-count recovery is not notable (a green
	// run logs nothing).
	if recovered > 0 {
		slog.Warn("stale research runs recovered", "count", recovered, "class", "interrupted")
	}
	return recovered, nil
}

// GetByID returns the run or *domain.NotFoundError.
func (r *researchRunRepository) GetByID(ctx context.Context, id int64) (domain.ResearchRun, error) {
	if err := r.guard(); err != nil {
		return domain.ResearchRun{}, err
	}
	e, err := r.client.ResearchRun.Get(ctx, int(id))
	if err != nil {
		return domain.ResearchRun{}, mapReadError(err, "research_run")
	}
	return researchRunFromEnt(e), nil
}

// List returns every run ordered by id ascending (deterministic).
func (r *researchRunRepository) List(ctx context.Context) ([]domain.ResearchRun, error) {
	if err := r.guard(); err != nil {
		return nil, err
	}
	entities, err := r.client.ResearchRun.Query().Order(ent.Asc(researchrun.FieldID)).All(ctx)
	if err != nil {
		return nil, mapReadError(err, "research_run")
	}
	out := make([]domain.ResearchRun, 0, len(entities))
	for _, e := range entities {
		out = append(out, researchRunFromEnt(e))
	}
	return out, nil
}
