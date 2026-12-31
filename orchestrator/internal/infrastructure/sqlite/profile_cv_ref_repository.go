package sqlite

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/profilecvref"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// profileCVRefRepository implements domain.AbstractProfileCVRefRepository
// over Ent. References only — no CV-text column exists, and the repository
// never reads a CV file.
type profileCVRefRepository struct {
	repoBase
}

var _ domain.AbstractProfileCVRefRepository = (*profileCVRefRepository)(nil)

// NewAbstractProfileCVRefRepository builds the profile-CV-ref repository over
// the store.
func NewAbstractProfileCVRefRepository(store *Store) domain.AbstractProfileCVRefRepository {
	return &profileCVRefRepository{repoBase{client: store.Client()}}
}

// Upsert dedups on (ref, sha256) — a changed hash is a NEW row (change ⇒
// re-extract is the consumer rule). The collision refreshes updated_at only.
func (r *profileCVRefRepository) Upsert(ctx context.Context, ref domain.ProfileCVRef) (domain.ProfileCVRef, error) {
	if err := r.guard(); err != nil {
		return domain.ProfileCVRef{}, err
	}
	format, err := profileCVRefFormat(ref.Format)
	if err != nil {
		return domain.ProfileCVRef{}, err
	}
	var out domain.ProfileCVRef
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		var err error
		out, err = coalesceProfileCVRef(ctx, client, ref, format)
		return err
	}); err != nil {
		return domain.ProfileCVRef{}, mapWriteError(err, "profile_cv_ref", "")
	}
	return out, nil
}

// coalesceProfileCVRef is Upsert's transaction body: SELECT-then-write on the
// (ref, sha256) dedup key (_txlock=immediate makes the pair race-safe); the
// collision refreshes updated_at only, the insert stamps both timestamps.
func coalesceProfileCVRef(ctx context.Context, client *ent.Client, ref domain.ProfileCVRef, format profilecvref.Format) (domain.ProfileCVRef, error) {
	now := timeNowUTC()
	existing, err := client.ProfileCVRef.Query().
		Where(profilecvref.RefEQ(ref.Ref), profilecvref.Sha256EQ(ref.SHA256)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return domain.ProfileCVRef{}, err
	}
	if err == nil {
		updated, err := existing.Update().SetUpdatedAt(now).Save(ctx)
		if err != nil {
			return domain.ProfileCVRef{}, err
		}
		return profileCVRefFromEnt(updated), nil
	}
	created, err := client.ProfileCVRef.Create().
		SetRef(ref.Ref).
		SetSha256(ref.SHA256).
		SetFormat(format).
		SetFirstSeenAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		return domain.ProfileCVRef{}, err
	}
	return profileCVRefFromEnt(created), nil
}

// List returns every reference ordered by id ascending (deterministic).
func (r *profileCVRefRepository) List(ctx context.Context) ([]domain.ProfileCVRef, error) {
	if err := r.guard(); err != nil {
		return nil, err
	}
	entities, err := r.client.ProfileCVRef.Query().Order(ent.Asc(profilecvref.FieldID)).All(ctx)
	if err != nil {
		return nil, mapReadError(err, "profile_cv_ref")
	}
	out := make([]domain.ProfileCVRef, 0, len(entities))
	for _, e := range entities {
		out = append(out, profileCVRefFromEnt(e))
	}
	return out, nil
}
