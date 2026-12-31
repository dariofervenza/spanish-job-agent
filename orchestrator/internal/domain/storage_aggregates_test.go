package domain

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T { return &v }

func TestOfferContentHashIsDeterministicSourceScopedAndOrderInsensitive(t *testing.T) {
	base := Offer{
		CompanyID:         7,
		Title:             " Backend Developer ",
		Location:          ptr("Vigo"),
		SalarySignals:     ptr("30000-35000 EUR/year"),
		RequiredKnowledge: []string{"Go", "SQL"},
		Technologies:      []string{"Python", "Go"},
		SourcePortal:      "ingest",
		RawPayload:        "{}",
	}
	other := base
	other.SourcePortal = "infojobs"

	assert.Equal(t, base.ContentHash(), base.ContentHash(), "the hash is not deterministic")
	assert.NotEqual(t, base.ContentHash(), other.ContentHash(),
		"source_portal must be part of the hash input (cross-source duplicates stay separate)")
	reordered := base
	reordered.Technologies = []string{"Go", "Python"}
	reordered.RequiredKnowledge = []string{"SQL", "Go"}
	assert.Equal(t, base.ContentHash(), reordered.ContentHash(), "array order must not change the hash")
	retitled := base
	retitled.Title = "Senior Backend Developer"
	assert.NotEqual(t, base.ContentHash(), retitled.ContentHash(), "title must be part of the hash input")
	got, err := hex.DecodeString(base.ContentHash())
	require.NoError(t, err)
	assert.Len(t, got, 32, "ContentHash() must be 32-byte sha256 hex")
}

func TestNormalizeKeyTrimsAndLowercases(t *testing.T) {
	assert.Equal(t, "acme sl", NormalizeKey("  Acme SL "))
	assert.Equal(t, "", NormalizeKey(""), "the NULL-safe empty string")
}

func TestTypedConstraintErrorsAreSanitized(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{&DuplicateError{Entity: "company"}, "a company with these identifying values already exists"},
		{&ForeignKeyError{Reference: "company"}, "the referenced company does not exist"},
		{&InvalidValueError{Field: "offers.status"}, `"offers.status" is not an allowed value`},
		{&NotFoundError{Entity: "offer"}, "no such offer"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, c.err.Error(), "%T message", c.err)
	}
}
