package sqlite_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEveryRepositoryRoundTripsAcrossCloseAndReopen is acceptance 4: every
// repository inserts, reads (by id + list), and re-reads across a DB
// close/reopen; JSON arrays round-trip as arrays ([] when empty), NULLs stay
// NULL, and enums persist.
func TestEveryRepositoryRoundTripsAcrossCloseAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job-agent.db")
	store := newTestStoreAt(t, path)
	ctx := context.Background()

	company, err := sqlite.NewAbstractCompanyRepository(store).Upsert(ctx, domain.Company{
		Name: "Acme SL", Classification: "active",
		Domains: []string{"acme.sl"}, TechStack: []string{"Go", "Python"},
	})
	require.NoError(t, err)
	offer, err := sqlite.NewAbstractOfferRepository(store).Upsert(ctx, domain.Offer{
		CompanyID: company.ID, Title: "Backend Developer", SourcePortal: "ingest",
		Technologies: []string{"Go"}, RawPayload: `{}`,
	})
	require.NoError(t, err)
	draft, err := sqlite.NewAbstractDraftRepository(store).Create(ctx, domain.Draft{
		CompanyID: company.ID, Recipient: "info@acme.sl", Language: "es", Body: "hola",
	})
	require.NoError(t, err)
	contact, err := sqlite.NewAbstractOutreachRepository(store).Upsert(ctx, domain.Contact{
		CompanyID: company.ID, Email: "Info@Acme.Sl", EligibleRole: "ceo", Evidence: `{}`,
	})
	require.NoError(t, err)
	runRepo := sqlite.NewAbstractResearchRunRepository(store)
	run, err := runRepo.Start(ctx)
	require.NoError(t, err)
	_, err = runRepo.Complete(ctx, run.ID, `{"offers":1}`)
	require.NoError(t, err)
	// A second run (left running) gives ResearchRun.List a real order check
	// (plan-review Finding 1).
	_, err = runRepo.Start(ctx)
	require.NoError(t, err)
	_, err = sqlite.NewAbstractWorkerStateRepository(store).Save(ctx, domain.WorkerState{
		Portal: "infojobs", Cursor: `{}`, TokenBucket: ptrStr(`{"tokens":0}`),
	})
	require.NoError(t, err)
	_, err = sqlite.NewAbstractProfileCVRefRepository(store).Upsert(ctx, domain.ProfileCVRef{
		Ref: "/home/owner/cv.pdf", SHA256: "abc", Format: "pdf",
	})
	require.NoError(t, err)
	_, err = sqlite.NewAbstractActionProposalRepository(store).Create(ctx, domain.ActionProposal{
		RunID: &run.ID, ActionType: "shortlist_offer", Payload: `{}`, GateDecision: "allowed",
	})
	require.NoError(t, err)

	require.NoError(t, store.Close())
	reopened := openTestStoreAt(t, path)

	gotCompany, err := sqlite.NewAbstractCompanyRepository(reopened).GetByID(ctx, company.ID)
	require.NoError(t, err)
	assert.Equal(t, "Acme SL", gotCompany.Name)
	assert.Len(t, gotCompany.TechStack, 2)
	assert.Nil(t, gotCompany.WhatTheyDo)
	assert.Nil(t, gotCompany.Location)
	gotOffer, err := sqlite.NewAbstractOfferRepository(reopened).GetByID(ctx, offer.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.OfferNew, gotOffer.Status)
	assert.Nil(t, gotOffer.Score)
	assert.Nil(t, gotOffer.ExternalID)
	assert.Len(t, gotOffer.Technologies, 1)
	// Ruling 2 (HANDOFF R3): the domain carries no ContentHash field — the
	// id-less offer's stored hash survives the reopen as a column.
	var contentHash sql.NullString
	require.NoError(t, reopened.SQLDB().QueryRow(
		"SELECT content_hash FROM offers WHERE id=?", offer.ID).Scan(&contentHash))
	assert.True(t, contentHash.Valid, "the id-less offer's content_hash survives the reopen")
	gotDraft, err := sqlite.NewAbstractDraftRepository(reopened).GetByID(ctx, draft.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DraftProposed, gotDraft.Status)
	assert.Nil(t, gotDraft.OfferID)
	assert.Nil(t, gotDraft.LastError)
	assert.Equal(t, 1, gotDraft.Revision)
	gotContact, err := sqlite.NewAbstractOutreachRepository(reopened).GetByID(ctx, contact.ID)
	require.NoError(t, err)
	assert.Equal(t, "info@acme.sl", gotContact.NormalizedEmail)
	assert.Nil(t, gotContact.DraftID)
	assert.Nil(t, gotContact.LastOutreachAt)
	assert.Equal(t, domain.ContactProposed, gotContact.Status)
	gotRun, err := sqlite.NewAbstractResearchRunRepository(reopened).GetByID(ctx, run.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.RunCompleted, gotRun.Status)
	assert.NotNil(t, gotRun.EndedAt)
	assert.Nil(t, gotRun.Error)
	gotState, err := sqlite.NewAbstractWorkerStateRepository(reopened).Get(ctx, "infojobs")
	require.NoError(t, err)
	require.NotNil(t, gotState.TokenBucket)
	assert.Equal(t, `{"tokens":0}`, *gotState.TokenBucket)
	assert.Nil(t, gotState.LastRunAt)
	refs, err := sqlite.NewAbstractProfileCVRefRepository(reopened).List(ctx)
	require.NoError(t, err)
	require.Len(t, refs, 1)
	assert.Equal(t, "/home/owner/cv.pdf", refs[0].Ref)
	assert.Equal(t, "pdf", refs[0].Format)
	proposals, err := sqlite.NewAbstractActionProposalRepository(reopened).ListByRun(ctx, run.ID)
	require.NoError(t, err)
	require.Len(t, proposals, 1)
	assert.Nil(t, proposals[0].Outcome)
	assert.Equal(t, "allowed", proposals[0].GateDecision)

	offers, err := sqlite.NewAbstractOfferRepository(reopened).ListByCompany(ctx, company.ID)
	require.NoError(t, err)
	assert.Len(t, offers, 1)
	var requiredKnowledge string
	require.NoError(t, reopened.SQLDB().QueryRow(
		"SELECT required_knowledge FROM offers WHERE id=?", offer.ID).Scan(&requiredKnowledge))
	assert.Equal(t, "[]", requiredKnowledge, "an empty JSON array must be stored as '[]'")

	// Plan-review Finding 1: the six List-surface methods the per-repository
	// tasks do not exercise — one call + count assertion each (AC4's "by id +
	// list" half).
	companies, err := sqlite.NewAbstractCompanyRepository(reopened).List(ctx)
	require.NoError(t, err)
	assert.Len(t, companies, 1)
	newOffers, err := sqlite.NewAbstractOfferRepository(reopened).ListByStatus(ctx, domain.OfferNew)
	require.NoError(t, err)
	assert.Len(t, newOffers, 1)
	proposedDrafts, err := sqlite.NewAbstractDraftRepository(reopened).ListByStatus(ctx, domain.DraftProposed)
	require.NoError(t, err)
	assert.Len(t, proposedDrafts, 1)
	companyContacts, err := sqlite.NewAbstractOutreachRepository(reopened).ListByCompany(ctx, company.ID)
	require.NoError(t, err)
	assert.Len(t, companyContacts, 1)
	proposedContacts, err := sqlite.NewAbstractOutreachRepository(reopened).ListByStatus(ctx, domain.ContactProposed)
	require.NoError(t, err)
	assert.Len(t, proposedContacts, 1)
	allRuns, err := sqlite.NewAbstractResearchRunRepository(reopened).List(ctx)
	require.NoError(t, err)
	require.Len(t, allRuns, 2)
	assert.Less(t, allRuns[0].ID, allRuns[1].ID, "List is ordered by id ascending")
}
