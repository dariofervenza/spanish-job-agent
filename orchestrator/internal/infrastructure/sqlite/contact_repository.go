package sqlite

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/contact"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// contactRepository implements domain.AbstractOutreachRepository over Ent.
// Upsert dedups on normalized_email (global — one ATS record per email).
type contactRepository struct {
	repoBase
}

var _ domain.AbstractOutreachRepository = (*contactRepository)(nil)

// NewAbstractOutreachRepository builds the contact repository over the store.
func NewAbstractOutreachRepository(store *Store) domain.AbstractOutreachRepository {
	return &contactRepository{repoBase{client: store.Client()}}
}

// Upsert coalesces on normalized_email (repository-derived — BD 18).
// FIRST-WINS (Builder decision 8, closing the spec review's unflagged OQ):
// company_id and eligible_role are NOT rewritten on collision — a shared
// holding-company mailbox must not silently move a tracked contact between
// companies (reassignment is an explicit #19 action). Lifecycle + tracking
// fields (status, draft_id, contacted_at, last_outreach_at, outcome_notes)
// and created_at are preserved: a rediscovery must not reset `replied` back
// to `proposed`.
func (r *contactRepository) Upsert(ctx context.Context, c domain.Contact) (domain.Contact, error) {
	if err := r.guard(); err != nil {
		return domain.Contact{}, err
	}
	status := c.Status
	if status == "" {
		status = domain.ContactProposed
	}
	entStatus, err := contactStatus(status)
	if err != nil {
		return domain.Contact{}, err
	}
	var out domain.Contact
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		var err error
		out, err = coalesceContact(ctx, client, c, entStatus)
		return err
	}); err != nil {
		return domain.Contact{}, mapWriteError(err, "contact", "company")
	}
	return out, nil
}

// coalesceContact is Upsert's transaction body: SELECT-then-write on
// normalized_email; the collision refreshes name/email/evidence/updated_at
// only (the first-wins + preserve rules above).
func coalesceContact(ctx context.Context, client *ent.Client, c domain.Contact, status contact.Status) (domain.Contact, error) {
	now := timeNowUTC()
	key := normalizedContactEmail(c.Email)
	existing, err := client.Contact.Query().Where(contact.NormalizedEmailEQ(key)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return domain.Contact{}, err
	}
	if err == nil {
		u := existing.Update().
			SetEmail(c.Email).
			SetEvidence(orEvidence(c.Evidence)).
			SetUpdatedAt(now)
		applyOpt(c.Name, u.SetName, u.ClearName)
		updated, err := u.Save(ctx)
		if err != nil {
			return domain.Contact{}, err
		}
		return contactFromEnt(updated), nil
	}
	evidence := orEvidence(c.Evidence)
	created, err := client.Contact.Create().
		SetCompanyID(int(c.CompanyID)).
		SetEmail(c.Email).
		SetNormalizedEmail(key).
		SetEligibleRole(c.EligibleRole).
		SetEvidence(evidence).
		SetStatus(status).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		SetNillableName(c.Name).
		SetNillableDraftID(idToIntPtr(c.DraftID)).
		SetNillableContactedAt(utcPtr(c.ContactedAt)).
		SetNillableLastOutreachAt(utcPtr(c.LastOutreachAt)).
		SetNillableOutcomeNotes(c.OutcomeNotes).
		Save(ctx)
	if err != nil {
		return domain.Contact{}, err
	}
	return contactFromEnt(created), nil
}

// orEvidence applies the schema's evidence rule: an empty opaque-JSON string
// stores "{}" (the column default), never "".
func orEvidence(evidence string) string {
	if evidence == "" {
		return "{}"
	}
	return evidence
}

// GetByID returns the contact or *domain.NotFoundError.
func (r *contactRepository) GetByID(ctx context.Context, id int64) (domain.Contact, error) {
	if err := r.guard(); err != nil {
		return domain.Contact{}, err
	}
	e, err := r.client.Contact.Get(ctx, int(id))
	if err != nil {
		return domain.Contact{}, mapReadError(err, "contact")
	}
	return contactFromEnt(e), nil
}

// ListByCompany returns the contacts of one company, ordered by id (the
// cooldown query surface #19 consults).
func (r *contactRepository) ListByCompany(ctx context.Context, companyID int64) ([]domain.Contact, error) {
	if err := r.guard(); err != nil {
		return nil, err
	}
	entities, err := r.client.Contact.Query().
		Where(contact.CompanyIDEQ(int(companyID))).
		Order(ent.Asc(contact.FieldID)).All(ctx)
	if err != nil {
		return nil, mapReadError(err, "contact")
	}
	return contactsFromEnts(entities), nil
}

// ListByStatus returns the contacts in an outreach state, ordered by id.
func (r *contactRepository) ListByStatus(ctx context.Context, status domain.ContactStatus) ([]domain.Contact, error) {
	if err := r.guard(); err != nil {
		return nil, err
	}
	entities, err := r.client.Contact.Query().
		Where(contact.StatusEQ(contact.Status(status))).
		Order(ent.Asc(contact.FieldID)).All(ctx)
	if err != nil {
		return nil, mapReadError(err, "contact")
	}
	return contactsFromEnts(entities), nil
}

func contactsFromEnts(entities []*ent.Contact) []domain.Contact {
	out := make([]domain.Contact, 0, len(entities))
	for _, e := range entities {
		out = append(out, contactFromEnt(e))
	}
	return out
}
