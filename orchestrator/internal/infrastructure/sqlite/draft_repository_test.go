package sqlite_test

import (
	"context"
	"testing"
	"time"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDraftLifecycleFieldsPersistExactly(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractDraftRepository(store)
	companyID := seedCompany(t, store, "Acme SL")
	ctx := context.Background()

	created, err := repo.Create(ctx, domain.Draft{CompanyID: companyID, Recipient: "info@acme.sl", Language: "es"})
	require.NoError(t, err)
	assert.Equal(t, domain.DraftProposed, created.Status)
	assert.Equal(t, 1, created.Revision)
	assert.False(t, created.HumanTouched)
	assert.Zero(t, created.SendAttempts)
	assert.Nil(t, created.OfferID, "offer_id must stay NULL for a company-only (unified) draft")

	// edit → approve → send, exactly the #21 sequence; every field must survive.
	edited := created
	edited.Status = domain.DraftEdited
	edited.Revision = 2
	edited.HumanTouched = true
	edited.Body = "my own touch"
	edited.EditedAt = ptrTime(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	_, err = repo.Update(ctx, edited)
	require.NoError(t, err)

	approved := edited
	approved.Status = domain.DraftApproved
	approved.ApprovedRevision = ptrInt(2)
	approved.ApprovedRecipient = ptrStr("info@acme.sl")
	_, err = repo.Update(ctx, approved)
	require.NoError(t, err)

	sent := approved
	sent.Status = domain.DraftSent
	sent.SendAttempts = 1
	sent.SentAt = ptrTime(time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC))
	got, err := repo.Update(ctx, sent)
	require.NoError(t, err)
	assert.Equal(t, domain.DraftSent, got.Status)
	assert.Equal(t, 2, got.Revision)
	assert.True(t, got.HumanTouched)
	require.NotNil(t, got.ApprovedRevision)
	assert.Equal(t, 2, *got.ApprovedRevision)
	require.NotNil(t, got.ApprovedRecipient)
	assert.Equal(t, "info@acme.sl", *got.ApprovedRecipient)
	assert.Equal(t, 1, got.SendAttempts)
	require.NotNil(t, got.SentAt)
	assert.True(t, got.SentAt.Equal(*sent.SentAt), "sent_at = %v", got.SentAt)
	require.NotNil(t, got.EditedAt)
	assert.True(t, got.EditedAt.Equal(*edited.EditedAt), "edited_at = %v", got.EditedAt)
	assert.Equal(t, "my own touch", got.Body)
}

func TestEveryDraftStatusRoundTrips(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractDraftRepository(store)
	companyID := seedCompany(t, store, "Acme SL")
	ctx := context.Background()
	for _, status := range []domain.DraftStatus{
		domain.DraftProposed, domain.DraftEdited, domain.DraftApproved,
		domain.DraftDeclined, domain.DraftSent, domain.DraftSendFailed,
	} {
		d, err := repo.Create(ctx, domain.Draft{CompanyID: companyID, Recipient: "a@b.c", Language: "en", Status: status})
		require.NoError(t, err, "status %q", status)
		got, err := repo.GetByID(ctx, d.ID)
		require.NoError(t, err)
		assert.Equal(t, status, got.Status, "status round-trip")
	}
}

func TestInvalidLanguageRejectedByTypedEnum(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractDraftRepository(store)
	companyID := seedCompany(t, store, "Acme SL")
	// The typed Go enum replaces the DB CHECK (owner amendment): the mapper
	// validates and returns the sanitized typed error.
	_, err := repo.Create(context.Background(), domain.Draft{
		CompanyID: companyID, Recipient: "a@b.c", Language: "fr",
	})
	var invalid *domain.InvalidValueError
	require.ErrorAs(t, err, &invalid, "an invalid enum must come back typed, not raw")
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM drafts").Scan(&n))
	assert.Zero(t, n, "an invalid enum must not be stored")
}

func TestDeclineIsATransitionNotADeletion(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractDraftRepository(store)
	companyID := seedCompany(t, store, "Acme SL")
	ctx := context.Background()
	d, err := repo.Create(ctx, domain.Draft{CompanyID: companyID, Recipient: "a@b.c", Language: "es"})
	require.NoError(t, err)
	declined := d
	declined.Status = domain.DraftDeclined
	_, err = repo.Update(ctx, declined)
	require.NoError(t, err)
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM drafts").Scan(&n))
	assert.Equal(t, int64(1), n, "no-deletion retention: a decline is a transition")
	got, err := repo.GetByID(ctx, d.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DraftDeclined, got.Status)
}
