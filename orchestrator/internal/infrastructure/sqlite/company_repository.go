package sqlite

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/company"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// companyRepository implements domain.AbstractCompanyRepository over Ent.
type companyRepository struct {
	repoBase
}

var _ domain.AbstractCompanyRepository = (*companyRepository)(nil)

// NewAbstractCompanyRepository builds the company repository over the store
// (the only construction path; di injects it into the port). Standalone: each
// write wraps itself in its own BEGIN IMMEDIATE transaction.
func NewAbstractCompanyRepository(store *Store) domain.AbstractCompanyRepository {
	return &companyRepository{repoBase{client: store.Client()}}
}

// Upsert coalesces on normalized_name (repository-derived — a
// consumer-supplied NormalizedName is ignored, BD 18): a dedup-key collision
// UPDATES the existing row (refreshing content + updated_at, preserving
// created_at), it never errors-and-duplicates nor silently drops (spec #6).
// created_at/updated_at are stamped by the repository (BD 18).
func (r *companyRepository) Upsert(ctx context.Context, c domain.Company) (domain.Company, error) {
	if err := r.guard(); err != nil {
		return domain.Company{}, err
	}
	classification, err := companyClassification(c.Classification)
	if err != nil {
		return domain.Company{}, err
	}
	var out domain.Company
	if err := r.withWrite(ctx, func(client *ent.Client) error {
		var err error
		out, err = coalesceCompany(ctx, client, c, classification)
		return err
	}); err != nil {
		return domain.Company{}, mapWriteError(err, "company", "")
	}
	return out, nil
}

// coalesceCompany is Upsert's transaction body: SELECT-then-write on
// normalized_name. _txlock=immediate makes the write a BEGIN IMMEDIATE, so
// the pair is race-safe — a concurrent coalescer waits, it never duplicates
// (the concurrency tests pin this).
func coalesceCompany(ctx context.Context, client *ent.Client, c domain.Company, classification company.Classification) (domain.Company, error) {
	now := timeNowUTC()
	key := normalizedCompanyName(c.Name)
	existing, err := client.Company.Query().Where(company.NormalizedNameEQ(key)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return domain.Company{}, err
	}
	if err == nil {
		// Rediscovery: refresh content + updated_at, preserve created_at.
		u := existing.Update().
			SetName(c.Name).
			SetClassification(classification).
			SetDomains(orEmpty(c.Domains)).
			SetTechStack(orEmpty(c.TechStack)).
			SetUpdatedAt(now)
		applyOpt(c.WhatTheyDo, u.SetWhatTheyDo, u.ClearWhatTheyDo)
		applyOpt(c.Location, u.SetLocation, u.ClearLocation)
		applyOpt(c.Website, u.SetWebsite, u.ClearWebsite)
		applyOpt(c.Provenance, u.SetProvenance, u.ClearProvenance)
		updated, err := u.Save(ctx)
		if err != nil {
			return domain.Company{}, err
		}
		return companyFromEnt(updated), nil
	}
	created, err := client.Company.Create().
		SetName(c.Name).
		SetNormalizedName(key).
		SetDomains(orEmpty(c.Domains)).
		SetClassification(classification).
		SetTechStack(orEmpty(c.TechStack)).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		SetNillableWhatTheyDo(c.WhatTheyDo).
		SetNillableLocation(c.Location).
		SetNillableWebsite(c.Website).
		SetNillableProvenance(c.Provenance).
		Save(ctx)
	if err != nil {
		return domain.Company{}, err
	}
	return companyFromEnt(created), nil
}

// GetByID returns the company or *domain.NotFoundError (never a zero value,
// never a leaked driver error).
func (r *companyRepository) GetByID(ctx context.Context, id int64) (domain.Company, error) {
	if err := r.guard(); err != nil {
		return domain.Company{}, err
	}
	e, err := r.client.Company.Get(ctx, int(id))
	if err != nil {
		return domain.Company{}, mapReadError(err, "company")
	}
	return companyFromEnt(e), nil
}

// List returns every company ordered by id ascending (deterministic).
func (r *companyRepository) List(ctx context.Context) ([]domain.Company, error) {
	if err := r.guard(); err != nil {
		return nil, err
	}
	entities, err := r.client.Company.Query().Order(ent.Asc(company.FieldID)).All(ctx)
	if err != nil {
		return nil, mapReadError(err, "company")
	}
	out := make([]domain.Company, 0, len(entities))
	for _, e := range entities {
		out = append(out, companyFromEnt(e))
	}
	return out, nil
}
