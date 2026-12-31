package sqlite_test

import (
	"context"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOfferWithUnknownCompanyIDFailsFK(t *testing.T) {
	store := newTestStore(t)
	repo := sqlite.NewAbstractOfferRepository(store)
	_, err := repo.Upsert(context.Background(), domain.Offer{
		CompanyID: 999999, Title: "Ghost", SourcePortal: "ingest", RawPayload: `{}`,
	})
	var fk *domain.ForeignKeyError
	require.ErrorAs(t, err, &fk, "an offer with an unknown company_id must fail typed")
	assert.Equal(t, "company", fk.Reference)
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM offers").Scan(&n))
	assert.Zero(t, n, "an offer with an unknown company_id must not be stored")
}

func TestDeletingReferencedCompanyFails(t *testing.T) {
	store := newTestStore(t)
	companyID := seedCompany(t, store, "Acme SL")
	// The company is "referenced" only once a child row exists (the plan's
	// transcribed test omitted this setup — deleting an UNreferenced company
	// succeeds, which is not the contract).
	_, err := sqlite.NewAbstractOfferRepository(store).Upsert(context.Background(), domain.Offer{
		CompanyID: companyID, Title: "Backend Developer", SourcePortal: "ingest", RawPayload: `{}`,
	})
	require.NoError(t, err)
	// SQLite's default FK action is NO ACTION (behaviorally RESTRICT for
	// immediate constraints): deleting a referenced row fails while a child
	// row exists.
	_, err = store.SQLDB().Exec("DELETE FROM companies WHERE id=?", companyID)
	require.Error(t, err, "deleting a referenced company must fail (no ON DELETE CASCADE)")
	var n int64
	require.NoError(t, store.SQLDB().QueryRow("SELECT COUNT(*) FROM companies").Scan(&n))
	assert.Equal(t, int64(1), n, "no-deletion retention")
}

func TestNoCascadeInSchema(t *testing.T) {
	store := newTestStore(t)
	// The schema-level half of the no-deletion rule (the port-surface half is
	// pinned by TestPortsExposeExactlyTheSpecifiedSurface): FKs protect
	// referential integrity, they do not enable cascades. Ent's SQLite DDL
	// emits ON DELETE NO ACTION for required FKs and ON DELETE SET NULL for
	// optional ones — never CASCADE (a child row is never silently removed).
	for _, table := range []string{"offers", "drafts", "contacts", "action_proposals"} {
		var ddl string
		require.NoError(t, store.SQLDB().QueryRow(
			"SELECT sql FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&ddl))
		assert.NotContains(t, ddl, "ON DELETE CASCADE", "table %s must not enable cascades", table)
	}
}
