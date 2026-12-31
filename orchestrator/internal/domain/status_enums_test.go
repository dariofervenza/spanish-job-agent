package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The value sets below are pinned by #6 — originally DB CHECK constraints,
// now Ent typed enums (the owner's amendment) that MIRROR the engine's shared
// vocabulary (engine/src/domain/vocabulary/taxonomy.rs): a future "fix" to
// casing or spelling would break every stored row and diverge from the
// engine's enums, so the cross-spec contract is asserted here. The owning
// specs (#8/#18 offers, #20/#21 drafts, #19 outreach) own the TRANSITIONS
// (consumer logic), not these value sets.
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

func TestContactStatusValuesMatchTheStorageCheck(t *testing.T) {
	assertValues(t, "ContactStatus",
		[]string{"proposed", "sent", "replied", "interview", "offer", "rejected", "ghosted"},
		[]ContactStatus{ContactProposed, ContactSent, ContactReplied, ContactInterview, ContactOffer, ContactRejected, ContactGhosted})
}

// WorkMode and Classification mirror the ENGINE's shared vocabulary
// (engine/src/domain/vocabulary/taxonomy.rs — WorkMode / Classification);
// the value sets must stay in sync with the Rust enums.
func TestWorkModeValuesMatchTheEngineVocabulary(t *testing.T) {
	assertValues(t, "WorkMode",
		[]string{"remote", "hybrid", "on_site"},
		[]WorkMode{WorkModeRemote, WorkModeHybrid, WorkModeOnSite})
}

func TestClassificationValuesMatchTheEngineVocabulary(t *testing.T) {
	assertValues(t, "Classification",
		[]string{"active", "potential"},
		[]Classification{ClassificationActive, ClassificationPotential})
}

// assertValues pins an enum's constants to #6's CHECK list, in order.
func assertValues[T ~string](t *testing.T, enum string, want []string, got []T) {
	t.Helper()
	require.Len(t, got, len(want), "%s: constant count differs from the #6 CHECK", enum)
	for i, w := range want {
		assert.Equal(t, w, string(got[i]), "%s[%d]", enum, i)
	}
}
