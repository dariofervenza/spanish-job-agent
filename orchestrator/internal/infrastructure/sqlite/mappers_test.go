package sqlite

import (
	"testing"
	"time"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/actionproposal"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/company"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/contact"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/draft"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/offer"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/profilecvref"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/researchrun"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEntMappersConvertEveryEntity pins the Ent-entity → domain converters:
// every same-typed field carries a DISTINCT value so a transposition (e.g.
// FirstSeenAt ↔ LastSeenAt) fails the pin, NULL-loaded zero values become
// nil pointers, and enums cast back to their domain string forms. The WRITE
// direction (the repository builders: set-or-clear, stamps, coalesce) is
// pinned end-to-end by the repository tests.
func TestEntMappersConvertEveryEntity(t *testing.T) {
	t.Run("company", func(t *testing.T) {
		e := &ent.Company{
			ID: 1, Name: "Acme SL", NormalizedName: "acme sl",
			Domains: []string{"acme.sl"}, Classification: company.ClassificationActive,
			WhatTheyDo: "research", TechStack: []string{"Go", "Python"},
			Location: "Vigo", Website: "https://acme.sl", Provenance: "{}",
			CreatedAt: tsAt(1), UpdatedAt: tsAt(2),
		}
		want := domain.Company{
			ID: 1, Name: "Acme SL", NormalizedName: "acme sl",
			Domains: []string{"acme.sl"}, Classification: "active",
			WhatTheyDo: pStr("research"), TechStack: []string{"Go", "Python"},
			Location: pStr("Vigo"), Website: pStr("https://acme.sl"), Provenance: pStr("{}"),
			CreatedAt: tsAt(1), UpdatedAt: tsAt(2),
		}
		assert.Equal(t, want, companyFromEnt(e))
	})

	t.Run("company zero-valued optionals read as NULL", func(t *testing.T) {
		e := &ent.Company{ID: 2, Name: "Beta SL", NormalizedName: "beta sl",
			Domains: []string{}, Classification: company.ClassificationPotential,
			TechStack: []string{}, CreatedAt: tsAt(1), UpdatedAt: tsAt(2)}
		got := companyFromEnt(e)
		assert.Nil(t, got.WhatTheyDo)
		assert.Nil(t, got.Location)
		assert.Nil(t, got.Website)
		assert.Nil(t, got.Provenance)
	})

	t.Run("offer", func(t *testing.T) {
		e := &ent.Offer{
			ID: 3, CompanyID: 1, Title: "Backend Developer", Location: "Vigo",
			LocationKey: "vigo", WorkMode: offer.WorkModeRemote,
			SalarySignals:     "30000-35000 EUR/year",
			RequiredKnowledge: []string{"Go", "SQL"},
			Technologies:      []string{"Python", "Go"}, SourcePortal: "ingest",
			ExternalID: "ij-123", ContentHash: "abc", URL: "https://x/job/1",
			RawPayload: "{}", Provenance: `{"src":"ingest"}`,
			Status: offer.StatusEvaluated, Score: 87.5, ScoreRationale: "fits",
			FirstSeenAt: tsAt(1), LastSeenAt: tsAt(2), UpdatedAt: tsAt(3),
		}
		want := domain.Offer{
			ID: 3, CompanyID: 1, Title: "Backend Developer", Location: pStr("Vigo"),
			LocationKey: "vigo", WorkMode: pWM(domain.WorkModeRemote),
			SalarySignals:     pStr("30000-35000 EUR/year"),
			RequiredKnowledge: []string{"Go", "SQL"},
			Technologies:      []string{"Python", "Go"}, SourcePortal: "ingest",
			ExternalID: pStr("ij-123"), RawPayload: "{}",
			URL: pStr("https://x/job/1"), Provenance: pStr(`{"src":"ingest"}`),
			Status: domain.OfferEvaluated, Score: pF(87.5), ScoreRationale: pStr("fits"),
			FirstSeenAt: tsAt(1), LastSeenAt: tsAt(2), UpdatedAt: tsAt(3),
		}
		assert.Equal(t, want, offerFromEnt(e))
	})

	t.Run("offer zero-valued optionals read as NULL", func(t *testing.T) {
		e := &ent.Offer{ID: 4, CompanyID: 1, Title: "T", SourcePortal: "ingest",
			RawPayload: "{}", RequiredKnowledge: []string{}, Technologies: []string{},
			Status: offer.StatusNew, FirstSeenAt: tsAt(1), LastSeenAt: tsAt(2), UpdatedAt: tsAt(3)}
		got := offerFromEnt(e)
		assert.Nil(t, got.Location)
		assert.Nil(t, got.WorkMode)
		assert.Nil(t, got.SalarySignals)
		assert.Nil(t, got.ExternalID)
		assert.Nil(t, got.URL)
		assert.Nil(t, got.Provenance)
		assert.Nil(t, got.Score)
		assert.Nil(t, got.ScoreRationale)
	})

	t.Run("draft", func(t *testing.T) {
		e := &ent.Draft{
			ID: 5, CompanyID: 1, OfferID: 7, Recipient: "info@acme.sl", Subject: "hola",
			Body: "my touch", Language: draft.LanguageEs, Status: draft.StatusEdited,
			Revision: 2, HumanTouched: true, EditedAt: tsAt(3), ApprovedRevision: 2,
			ApprovedRecipient: "bound@acme.sl", SendAttempts: 1, SentAt: tsAt(4),
			LastError: "timeout", CreatedAt: tsAt(1), UpdatedAt: tsAt(2),
		}
		want := domain.Draft{
			ID: 5, CompanyID: 1, OfferID: pI64(7), Recipient: "info@acme.sl", Subject: "hola",
			Body: "my touch", Language: domain.LanguageES, Status: domain.DraftEdited,
			Revision: 2, HumanTouched: true, EditedAt: pTime(tsAt(3)), ApprovedRevision: pI(2),
			ApprovedRecipient: pStr("bound@acme.sl"), SendAttempts: 1, SentAt: pTime(tsAt(4)),
			LastError: pStr("timeout"), CreatedAt: tsAt(1), UpdatedAt: tsAt(2),
		}
		assert.Equal(t, want, draftFromEnt(e))
	})

	t.Run("draft zero-valued optionals read as NULL", func(t *testing.T) {
		e := &ent.Draft{ID: 6, CompanyID: 1, Recipient: "a@b.c",
			Language: draft.LanguageEn, Status: draft.StatusProposed, Revision: 1,
			CreatedAt: tsAt(1), UpdatedAt: tsAt(2)}
		got := draftFromEnt(e)
		assert.Nil(t, got.OfferID)
		assert.Nil(t, got.EditedAt)
		assert.Nil(t, got.ApprovedRevision)
		assert.Nil(t, got.ApprovedRecipient)
		assert.Nil(t, got.SentAt)
		assert.Nil(t, got.LastError)
	})

	t.Run("contact", func(t *testing.T) {
		e := &ent.Contact{
			ID: 8, CompanyID: 1, Name: "Jane Doe", Email: "Info@Acme.Sl",
			NormalizedEmail: "info@acme.sl", EligibleRole: "ceo", Evidence: `{"url":"a"}`,
			Status: contact.StatusReplied, DraftID: 5, ContactedAt: tsAt(3),
			LastOutreachAt: tsAt(4), OutcomeNotes: "they replied",
			CreatedAt: tsAt(1), UpdatedAt: tsAt(2),
		}
		want := domain.Contact{
			ID: 8, CompanyID: 1, Name: pStr("Jane Doe"), Email: "Info@Acme.Sl",
			NormalizedEmail: "info@acme.sl", EligibleRole: "ceo", Evidence: `{"url":"a"}`,
			Status: domain.ContactReplied, DraftID: pI64(5), ContactedAt: pTime(tsAt(3)),
			LastOutreachAt: pTime(tsAt(4)), OutcomeNotes: pStr("they replied"),
			CreatedAt: tsAt(1), UpdatedAt: tsAt(2),
		}
		assert.Equal(t, want, contactFromEnt(e))
	})

	t.Run("research run", func(t *testing.T) {
		e := &ent.ResearchRun{
			ID: 9, Status: researchrun.StatusCompleted, StartedAt: tsAt(1),
			EndedAt: tsAt(2), Error: "interrupted", Summary: `{"offers":3}`,
		}
		want := domain.ResearchRun{
			ID: 9, Status: domain.RunCompleted, StartedAt: tsAt(1), EndedAt: pTime(tsAt(2)),
			Error: pStr("interrupted"), Summary: pStr(`{"offers":3}`),
		}
		assert.Equal(t, want, researchRunFromEnt(e))
	})

	t.Run("worker state", func(t *testing.T) {
		e := &ent.WorkerState{
			ID: 10, Portal: "infojobs", Cursor: `{"page":2}`, TokenBucket: `{"tokens":0}`,
			LastRunAt: tsAt(2), UpdatedAt: tsAt(3),
		}
		want := domain.WorkerState{
			Portal: "infojobs", Cursor: `{"page":2}`, TokenBucket: pStr(`{"tokens":0}`),
			LastRunAt: pTime(tsAt(2)), UpdatedAt: tsAt(3),
		}
		assert.Equal(t, want, workerStateFromEnt(e))
	})

	t.Run("profile cv ref", func(t *testing.T) {
		e := &ent.ProfileCVRef{
			ID: 11, Ref: "/home/owner/cv.pdf", Sha256: "abc123", Format: profilecvref.FormatPdf,
			FirstSeenAt: tsAt(1), UpdatedAt: tsAt(2),
		}
		want := domain.ProfileCVRef{
			ID: 11, Ref: "/home/owner/cv.pdf", SHA256: "abc123", Format: "pdf",
			FirstSeenAt: tsAt(1), UpdatedAt: tsAt(2),
		}
		assert.Equal(t, want, profileCVRefFromEnt(e))
	})

	t.Run("action proposal", func(t *testing.T) {
		e := &ent.ActionProposal{
			ID: 12, RunID: 9, ActionType: "shortlist_offer", Payload: `{"offer_id":1}`,
			GateDecision: actionproposal.GateDecisionAllowed, GateReason: "rule ok",
			Outcome: actionproposal.OutcomeExecuted, CreatedAt: tsAt(1),
		}
		want := domain.ActionProposal{
			ID: 12, RunID: pI64(9), ActionType: "shortlist_offer", Payload: `{"offer_id":1}`,
			GateDecision: "allowed", GateReason: pStr("rule ok"), Outcome: pStr("executed"),
			CreatedAt: tsAt(1),
		}
		assert.Equal(t, want, actionProposalFromEnt(e))

		// A non-run proposal keeps NULL run_id (Ent loads 0).
		e.RunID = 0
		e.GateReason, e.Outcome = "", ""
		got := actionProposalFromEnt(e)
		assert.Nil(t, got.RunID)
		assert.Nil(t, got.GateReason)
		assert.Nil(t, got.Outcome)
	})
}

// TestMapperDerivedKeysAreRecomputed pins BD 18: the repositories recompute
// the derived dedup keys from the plain fields, so a consumer-supplied
// mismatched key can never reach the DB.
func TestMapperDerivedKeysAreRecomputed(t *testing.T) {
	assert.Equal(t, "acme sl", normalizedCompanyName("  Acme SL "))
	assert.Equal(t, "info@acme.sl", normalizedContactEmail(" Info@Acme.SL "))

	o := domain.Offer{Title: "Backend", Location: pStr("  Vigo "), SourcePortal: "ingest"}
	assert.Equal(t, "vigo", offerLocationKey(o.Location))
	assert.Equal(t, "", offerLocationKey(nil))
	hash := offerContentHash(o)
	require.NotNil(t, hash)
	assert.Len(t, *hash, 64, "id-less offer carries the 64-char sha256 hex")
	assert.Equal(t, o.ContentHash(), *hash, "the stored hash is the domain method's")

	ext := "ij-123"
	withExt := o
	withExt.ExternalID = &ext
	assert.Nil(t, offerContentHash(withExt), "content_hash must be NULL when external_id is present")
}

// TestEnumConvertersValidateAgainstTheEntValueSet pins the typed-enum
// replacement for the DB CHECK constraints (owner amendment): a domain value
// outside the set is the SANITIZED InvalidValueError — the message carries
// the field path, never the rejected value (#6 privacy; Ent's own validator
// text would carry it).
func TestEnumConvertersValidateAgainstTheEntValueSet(t *testing.T) {
	v, err := companyClassification("active")
	require.NoError(t, err)
	assert.Equal(t, company.ClassificationActive, v)

	_, err = companyClassification("bogus")
	require.Error(t, err)
	var invalid *domain.InvalidValueError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, "companies.classification", invalid.Field)
	assert.NotContains(t, err.Error(), "bogus", "the rejected value must never surface")

	remote := domain.WorkModeRemote
	wm, err := offerWorkMode(&remote)
	require.NoError(t, err)
	require.NotNil(t, wm)
	assert.Equal(t, offer.WorkModeRemote, *wm)
	nilMode, err := offerWorkMode(nil)
	require.NoError(t, err)
	assert.Nil(t, nilMode, "nil work mode stores NULL")
	_, err = offerWorkMode(pWM("teleport"))
	require.ErrorAs(t, err, &invalid)

	_, err = offerStatus(domain.OfferApplied)
	require.NoError(t, err)
	_, err = offerStatus("teleport")
	require.ErrorAs(t, err, &invalid)

	_, err = draftLanguage(domain.LanguageEN)
	require.NoError(t, err)
	_, err = draftLanguage("fr")
	require.ErrorAs(t, err, &invalid)

	_, err = draftStatus(domain.DraftSendFailed)
	require.NoError(t, err)
	_, err = draftStatus("teleport")
	require.ErrorAs(t, err, &invalid)

	_, err = contactStatus(domain.ContactGhosted)
	require.NoError(t, err)
	_, err = contactStatus("teleport")
	require.ErrorAs(t, err, &invalid)

	_, err = runStatus(domain.RunRunning)
	require.NoError(t, err)
	_, err = runStatus("teleport")
	require.ErrorAs(t, err, &invalid)

	// The #6 CHECK enums restored as Ent enums (format, gate_decision,
	// outcome): the domain keeps plain strings until #4/#10 own typed
	// concepts, so the storage boundary validates.
	pdf, err := profileCVRefFormat("pdf")
	require.NoError(t, err)
	assert.Equal(t, profilecvref.FormatPdf, pdf)
	_, err = profileCVRefFormat("epub")
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, "profile_cv_refs.format", invalid.Field)

	denied, err := gateDecision("denied")
	require.NoError(t, err)
	assert.Equal(t, actionproposal.GateDecisionDenied, denied)
	_, err = gateDecision("maybe")
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, "action_proposals.gate_decision", invalid.Field)

	skipped, err := outcomePtr(pStr("skipped"))
	require.NoError(t, err)
	require.NotNil(t, skipped)
	assert.Equal(t, actionproposal.OutcomeSkipped, *skipped)
	nilOutcome, err := outcomePtr(nil)
	require.NoError(t, err)
	assert.Nil(t, nilOutcome, "a denied row has no outcome (NULL)")
	_, err = outcomePtr(pStr("teleport"))
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, "action_proposals.outcome", invalid.Field)
}

func tsAt(day int) time.Time                 { return time.Date(2026, 1, day, 3, 4, 5, 0, time.UTC) }
func pStr(s string) *string                  { return &s }
func pTime(t time.Time) *time.Time           { return &t }
func pI(i int) *int                          { return &i }
func pI64(i int64) *int64                    { return &i }
func pF(f float64) *float64                  { return &f }
func pWM(m domain.WorkMode) *domain.WorkMode { return &m }
