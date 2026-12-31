package outreach

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestDraftLanguageValuesMatchTheStorageCheck pins the cross-spec contract
// this type exists to express: #6's `drafts.language` CHECK is
// IN ('es','en') — LOWERCASE — and #20's drafting requirement rejects any
// language outside es|en. A future "fix" to ES/EN would break every draft
// against the CHECK, so the values are pinned here.
func TestDraftLanguageValuesMatchTheStorageCheck(t *testing.T) {
	assert.Equal(t, "es", string(LanguageES), "#6 CHECK: lowercase 'es'")
	assert.Equal(t, "en", string(LanguageEN), "#6 CHECK: lowercase 'en'")
}
