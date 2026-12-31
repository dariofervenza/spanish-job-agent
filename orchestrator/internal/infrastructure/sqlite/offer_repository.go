package sqlite

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/offer"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// offerRepository implements domain.AbstractOfferRepository over Ent, with
// the corrected #6 dedup contract: (source_portal, external_id) when the
// source supplies an external_id, else the source-scoped content_hash (NULL
// stored when external_id is present, so cross-source duplicates stay separate
// and id-less offers never collide on ('source',"")).
type offerRepository struct {
	repoBase
}

var _ domain.AbstractOfferRepository = (*offerRepository)(nil)

// NewAbstractOfferRepository builds the offer repository over the store.
func NewAbstractOfferRepository(store *Store) domain.AbstractOfferRepository {
	return &offerRepository{repoBase{client: store.Client()}}
}

// Upsert coalesces on the dedup key picked by ExternalID (repository-derived
// location_key + content_hash — consumer-supplied keys are ignored, BD 18);
// created/seen/updated timestamps are stamped here (BD 18). Status defaults to
// new when the caller leaves it empty.
func (r *offerRepository) Upsert(ctx context.Context, o domain.Offer) (domain.Offer, error) {
	if err := r.guard(); err != nil {
		return domain.Offer{}, err
	}
	status := o.Status
	if status == "" {
		status = domain.OfferNew
	}
	entStatus, err := offerStatus(status)
	if err != nil {
		return domain.Offer{}, err
	}
	workMode, err := offerWorkMode(o.WorkMode)
	if err != nil {
		return domain.Offer{}, err
	}
	var out domain.Offer
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		var err error
		out, err = coalesceOffer(ctx, client, o, entStatus, workMode)
		return err
	}); err != nil {
		return domain.Offer{}, mapWriteError(err, "offer", "company")
	}
	return out, nil
}

// coalesceOffer is Upsert's transaction body: SELECT-then-write on the dedup
// key (_txlock=immediate makes the pair race-safe). The refresh column set is
// the GORM-era contract: content + last_seen_at refresh; the lifecycle
// (status, score, score_rationale, first_seen_at) and the dedup-key columns
// (external_id, source_portal, content_hash) are PRESERVED — a rediscovery
// must not reset the lifecycle or undo the daemon's scoring (spec #6
// acceptance 5 + BD 8's preserve rule).
func coalesceOffer(ctx context.Context, client *ent.Client, o domain.Offer, status offer.Status, workMode *offer.WorkMode) (domain.Offer, error) {
	now := timeNowUTC()
	var existing *ent.Offer
	var err error
	if o.ExternalID != nil {
		existing, err = client.Offer.Query().
			Where(offer.SourcePortalEQ(o.SourcePortal), offer.ExternalIDEQ(*o.ExternalID)).Only(ctx)
	} else {
		existing, err = client.Offer.Query().Where(offer.ContentHashEQ(o.ContentHash())).Only(ctx)
	}
	if err != nil && !ent.IsNotFound(err) {
		return domain.Offer{}, err
	}
	if err == nil {
		u := existing.Update().
			SetTitle(o.Title).
			SetLocationKey(offerLocationKey(o.Location)).
			SetCompanyID(int(o.CompanyID)).
			SetRequiredKnowledge(orEmpty(o.RequiredKnowledge)).
			SetTechnologies(orEmpty(o.Technologies)).
			SetRawPayload(o.RawPayload).
			SetLastSeenAt(now).
			SetUpdatedAt(now)
		applyOpt(o.Location, u.SetLocation, u.ClearLocation)
		applyOpt(workMode, u.SetWorkMode, u.ClearWorkMode)
		applyOpt(o.SalarySignals, u.SetSalarySignals, u.ClearSalarySignals)
		applyOpt(o.URL, u.SetURL, u.ClearURL)
		applyOpt(o.Provenance, u.SetProvenance, u.ClearProvenance)
		updated, err := u.Save(ctx)
		if err != nil {
			return domain.Offer{}, err
		}
		return offerFromEnt(updated), nil
	}
	created, err := client.Offer.Create().
		SetCompanyID(int(o.CompanyID)).
		SetTitle(o.Title).
		SetLocationKey(offerLocationKey(o.Location)).
		SetSourcePortal(o.SourcePortal).
		SetStatus(status).
		SetRequiredKnowledge(orEmpty(o.RequiredKnowledge)).
		SetTechnologies(orEmpty(o.Technologies)).
		SetRawPayload(o.RawPayload).
		SetFirstSeenAt(now).
		SetLastSeenAt(now).
		SetUpdatedAt(now).
		SetNillableExternalID(o.ExternalID).
		SetNillableContentHash(offerContentHash(o)).
		SetNillableLocation(o.Location).
		SetNillableSalarySignals(o.SalarySignals).
		SetNillableURL(o.URL).
		SetNillableProvenance(o.Provenance).
		SetNillableWorkMode(workMode).
		Save(ctx)
	if err != nil {
		return domain.Offer{}, err
	}
	return offerFromEnt(created), nil
}

// GetByID returns the offer or *domain.NotFoundError.
func (r *offerRepository) GetByID(ctx context.Context, id int64) (domain.Offer, error) {
	if err := r.guard(); err != nil {
		return domain.Offer{}, err
	}
	e, err := r.client.Offer.Get(ctx, int(id))
	if err != nil {
		return domain.Offer{}, mapReadError(err, "offer")
	}
	return offerFromEnt(e), nil
}

// ListByStatus returns the offers in a lifecycle state, ordered by id.
func (r *offerRepository) ListByStatus(ctx context.Context, status domain.OfferStatus) ([]domain.Offer, error) {
	if err := r.guard(); err != nil {
		return nil, err
	}
	entities, err := r.client.Offer.Query().
		Where(offer.StatusEQ(offer.Status(status))).
		Order(ent.Asc(offer.FieldID)).All(ctx)
	if err != nil {
		return nil, mapReadError(err, "offer")
	}
	return offersFromEnts(entities), nil
}

// ListByCompany returns the offers of one company, ordered by id.
func (r *offerRepository) ListByCompany(ctx context.Context, companyID int64) ([]domain.Offer, error) {
	if err := r.guard(); err != nil {
		return nil, err
	}
	entities, err := r.client.Offer.Query().
		Where(offer.CompanyIDEQ(int(companyID))).
		Order(ent.Asc(offer.FieldID)).All(ctx)
	if err != nil {
		return nil, mapReadError(err, "offer")
	}
	return offersFromEnts(entities), nil
}

func offersFromEnts(entities []*ent.Offer) []domain.Offer {
	out := make([]domain.Offer, 0, len(entities))
	for _, e := range entities {
		out = append(out, offerFromEnt(e))
	}
	return out
}
