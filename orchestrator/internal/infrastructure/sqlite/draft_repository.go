package sqlite

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/draft"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// draftRepository implements domain.AbstractDraftRepository over Ent.
// Storage persists the lifecycle + F13 binding fields faithfully and enforces
// no transitions — the binding/revocation/transition rules are #21's.
type draftRepository struct {
	repoBase
}

var _ domain.AbstractDraftRepository = (*draftRepository)(nil)

// NewAbstractDraftRepository builds the draft repository over the store.
func NewAbstractDraftRepository(store *Store) domain.AbstractDraftRepository {
	return &draftRepository{repoBase{client: store.Client()}}
}

// Create inserts a draft (stamping created_at/updated_at — BD 18). Status
// defaults to proposed, revision to 1 when the caller leaves them zero;
// offer_id stays NULL when unset (unified drafts).
func (r *draftRepository) Create(ctx context.Context, d domain.Draft) (domain.Draft, error) {
	if err := r.guard(); err != nil {
		return domain.Draft{}, err
	}
	language, err := draftLanguage(d.Language)
	if err != nil {
		return domain.Draft{}, err
	}
	status := d.Status
	if status == "" {
		status = domain.DraftProposed
	}
	entStatus, err := draftStatus(status)
	if err != nil {
		return domain.Draft{}, err
	}
	revision := d.Revision
	if revision == 0 {
		revision = 1
	}
	now := timeNowUTC()
	var out domain.Draft
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		created, err := client.Draft.Create().
			SetCompanyID(int(d.CompanyID)).
			SetRecipient(d.Recipient).
			SetSubject(d.Subject).
			SetBody(d.Body).
			SetLanguage(language).
			SetStatus(entStatus).
			SetRevision(revision).
			SetHumanTouched(d.HumanTouched).
			SetSendAttempts(d.SendAttempts).
			SetCreatedAt(now).
			SetUpdatedAt(now).
			SetNillableOfferID(idToIntPtr(d.OfferID)).
			SetNillableEditedAt(utcPtr(d.EditedAt)).
			SetNillableApprovedRevision(d.ApprovedRevision).
			SetNillableApprovedRecipient(d.ApprovedRecipient).
			SetNillableSentAt(utcPtr(d.SentAt)).
			SetNillableLastError(d.LastError).
			Save(ctx)
		if err != nil {
			return err
		}
		out = draftFromEnt(created)
		return nil
	}); err != nil {
		return domain.Draft{}, mapWriteError(err, "draft", "company")
	}
	return out, nil
}

// Update persists every mutable column (never id/created_at) and stamps
// updated_at; a missing id comes back as *domain.NotFoundError via the
// update's not-found. The explicit set list is correct here: #21 owns the
// transition rules and supplies the full entity; storage never guesses a
// partial patch (and every refreshed optional column is set-or-cleared, so a
// nil never leaves a stale value).
func (r *draftRepository) Update(ctx context.Context, d domain.Draft) (domain.Draft, error) {
	if err := r.guard(); err != nil {
		return domain.Draft{}, err
	}
	language, err := draftLanguage(d.Language)
	if err != nil {
		return domain.Draft{}, err
	}
	entStatus, err := draftStatus(d.Status)
	if err != nil {
		return domain.Draft{}, err
	}
	now := timeNowUTC()
	var out domain.Draft
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		u := client.Draft.UpdateOneID(int(d.ID)).
			SetCompanyID(int(d.CompanyID)).
			SetRecipient(d.Recipient).
			SetSubject(d.Subject).
			SetBody(d.Body).
			SetLanguage(language).
			SetStatus(entStatus).
			SetRevision(d.Revision).
			SetHumanTouched(d.HumanTouched).
			SetSendAttempts(d.SendAttempts).
			SetUpdatedAt(now)
		applyOpt(idToIntPtr(d.OfferID), u.SetOfferID, u.ClearOfferID)
		applyOpt(utcPtr(d.EditedAt), u.SetEditedAt, u.ClearEditedAt)
		applyOpt(d.ApprovedRevision, u.SetApprovedRevision, u.ClearApprovedRevision)
		applyOpt(d.ApprovedRecipient, u.SetApprovedRecipient, u.ClearApprovedRecipient)
		applyOpt(utcPtr(d.SentAt), u.SetSentAt, u.ClearSentAt)
		applyOpt(d.LastError, u.SetLastError, u.ClearLastError)
		updated, err := u.Save(ctx)
		if err != nil {
			return err
		}
		out = draftFromEnt(updated)
		return nil
	}); err != nil {
		return domain.Draft{}, mapWriteError(err, "draft", "company")
	}
	return out, nil
}

// GetByID returns the draft or *domain.NotFoundError.
func (r *draftRepository) GetByID(ctx context.Context, id int64) (domain.Draft, error) {
	if err := r.guard(); err != nil {
		return domain.Draft{}, err
	}
	e, err := r.client.Draft.Get(ctx, int(id))
	if err != nil {
		return domain.Draft{}, mapReadError(err, "draft")
	}
	return draftFromEnt(e), nil
}

// ListByStatus returns the drafts in a lifecycle state, ordered by id.
func (r *draftRepository) ListByStatus(ctx context.Context, status domain.DraftStatus) ([]domain.Draft, error) {
	if err := r.guard(); err != nil {
		return nil, err
	}
	entities, err := r.client.Draft.Query().
		Where(draft.StatusEQ(draft.Status(status))).
		Order(ent.Asc(draft.FieldID)).All(ctx)
	if err != nil {
		return nil, mapReadError(err, "draft")
	}
	out := make([]domain.Draft, 0, len(entities))
	for _, e := range entities {
		out = append(out, draftFromEnt(e))
	}
	return out, nil
}
