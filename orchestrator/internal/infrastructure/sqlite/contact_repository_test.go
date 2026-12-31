package sqlite_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContactUpsertCoalesces(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractOutreachRepository(store)
	ctx := context.Background()
	companyID := seedCompany(t, store, "Acme SL")

	first, err := repo.Upsert(ctx, domain.Contact{
		CompanyID: companyID, Email: " Info@Acme.SL ", EligibleRole: "ceo", Evidence: `{"url":"a"}`,
	})
	require.NoError(t, err)
	assert.Equal(t, "info@acme.sl", first.NormalizedEmail)
	assert.False(t, first.CreatedAt.IsZero())
	assert.False(t, first.UpdatedAt.IsZero())

	second, err := repo.Upsert(ctx, domain.Contact{
		CompanyID: companyID, Email: "info@acme.sl", EligibleRole: "founder", Evidence: `{"url":"b"}`,
	})
	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID, "duplicate email duplicated the contact")
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM contacts").Scan(&n))
	assert.Equal(t, int64(1), n)
	assert.Equal(t, `{"url":"b"}`, second.Evidence, "coalesce did not refresh evidence")
}

func TestContactUpsertPreservesLifecycleAndTrackingFields(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractOutreachRepository(store)
	ctx := context.Background()
	companyID := seedCompany(t, store, "Acme SL")
	otherID := seedCompany(t, store, "Beta SL")

	created, err := repo.Upsert(ctx, domain.Contact{
		CompanyID: companyID, Email: "info@acme.sl", EligibleRole: "ceo",
	})
	require.NoError(t, err)
	// #21 recorded the send; #19 recorded a reply. A rediscovery under a
	// DIFFERENT company must not move the contact or reset its lifecycle.
	_, err = store.SQLDB().Exec(`UPDATE contacts SET status='replied', contacted_at='2026-01-01T00:00:00Z',
		last_outreach_at='2026-01-01T00:00:00Z', outcome_notes='they replied' WHERE id=?`, created.ID)
	require.NoError(t, err)

	got, err := repo.Upsert(ctx, domain.Contact{
		CompanyID: otherID, Email: "INFO@acme.sl", EligibleRole: "cto",
	})
	require.NoError(t, err)
	assert.Equal(t, domain.ContactReplied, got.Status, "a rediscovery must not reset the lifecycle")
	assert.Equal(t, companyID, got.CompanyID, "first wins on a company mismatch")
	assert.Equal(t, "ceo", got.EligibleRole, "first wins with company_id")
	require.NotNil(t, got.LastOutreachAt)
	assert.True(t, got.LastOutreachAt.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		"last_outreach_at = %v, want the cooldown anchor preserved", got.LastOutreachAt)
	require.NotNil(t, got.OutcomeNotes)
	assert.Equal(t, "they replied", *got.OutcomeNotes, "outcome_notes preserved")
}

func TestContactCooldownAnchorPersistsAndIsQueryable(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractOutreachRepository(store)
	ctx := context.Background()
	companyID := seedCompany(t, store, "Acme SL")
	_, err := repo.Upsert(ctx, domain.Contact{
		CompanyID: companyID, Email: "info@acme.sl", EligibleRole: "ceo",
	})
	require.NoError(t, err)
	// The anchor is written by #21/#19, not by Upsert — seed it directly and
	// prove it persists and is queryable per company (acceptance 6's storage
	// half; the window policy is #19's).
	_, err = store.SQLDB().Exec(
		`UPDATE contacts SET last_outreach_at='2026-02-01T00:00:00Z' WHERE company_id=?`, companyID)
	require.NoError(t, err)
	var lastOutreach sql.NullString
	require.NoError(t, store.SQLDB().QueryRow(
		"SELECT last_outreach_at FROM contacts WHERE company_id=?", companyID).Scan(&lastOutreach))
	assert.True(t, lastOutreach.Valid, "last_outreach_at must persist")
	assert.Equal(t, "2026-02-01T00:00:00Z", lastOutreach.String, "the anchor is queryable per company")
}
