package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The value sets below are pinned by #6's CHECK constraints (offers.status,
// drafts.status, contacts.status) — the spec calls lifecycle states "explicit
// enums with CHECK constraints" (#6 req 5). These tests pin the Go enums to
// those exact strings: a future "fix" to casing or spelling would break every
// row against the DB CHECK, so the cross-spec contract is asserted here. The
// owning specs (#8/#18 offers, #20/#21 drafts, #19 outreach) own the
// TRANSITIONS (consumer logic), not these value sets.
func TestOfferStatusValuesMatchTheStorageCheck(t *testing.T) {
	assertValues(t, "OfferStatus",
		[]string{"new", "filtered", "evaluated", "shortlisted", "discarded", "applied"},
		[]OfferStatus{OfferNew, OfferFiltered, OfferEvaluated, OfferShortlisted, OfferDiscarded, OfferApplied})
}

func TestDraftStatusValuesMatchTheStorageCheck(t *testing.T) {
	assertValues(t, "DraftStatus",
		[]string{"proposed", "edited", "approved", "declined", "sent", "send_failed"},
		[]DraftStatus{DraftProposed, DraftEdited, DraftApproved, DraftDeclined, DraftSent, DraftSendFailed})
}

func TestOutreachStatusValuesMatchTheStorageCheck(t *testing.T) {
	assertValues(t, "OutreachStatus",
		[]string{"proposed", "sent", "replied", "interview", "offer", "rejected", "ghosted"},
		[]OutreachStatus{OutreachProposed, OutreachSent, OutreachReplied, OutreachInterview, OutreachOffer, OutreachRejected, OutreachGhosted})
}

// assertValues pins an enum's constants to #6's CHECK list, in order.
func assertValues[T ~string](t *testing.T, enum string, want []string, got []T) {
	t.Helper()
	require.Len(t, got, len(want), "%s: constant count differs from the #6 CHECK", enum)
	for i, w := range want {
		assert.Equal(t, w, string(got[i]), "%s[%d]", enum, i)
	}
}
