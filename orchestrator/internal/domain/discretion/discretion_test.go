package discretion

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/profile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fixtureA — employed; employer enforced implicitly; four explicit entries
// (one with an empty name that must be skipped by the name rule).
func fixtureA() *Policy {
	return NewPolicy(&profile.DeveloperProfile{
		EmploymentStatus: profile.EmploymentStatus{CurrentlyEmployed: true,
			CurrentEmployer: profile.OrgEntry{Name: "Acme", Domains: []string{"acme.com"}}},
		Discretion: profile.Discretion{ExcludedOrganizations: []profile.OrgEntry{
			{Name: "Acme Systems", Domains: []string{"acme.io"}},        // [0]
			{Name: "Northwind", Domains: []string{"northwind.example"}}, // [1]
			{Name: "Go"}, // [2]
			{Name: "", Domains: []string{"beta.example"}}, // [3] empty name must be skipped
		}},
	})
}

// TestDiscretionMatchingTable pins the spec's acceptance-6 matching contract
// with the spec's exact values: implicit employer first, dot-boundary domain
// suffix, whole-word bidirectional name matching, empty-entry skipping, and
// content-free Entry on every excluded decision.
func TestDiscretionMatchingTable(t *testing.T) {
	policy := fixtureA()
	tests := []struct {
		name string
		org  OrganizationRef
		want ExclusionDecision
	}{
		// current employer by NAME — `acme` entry vs `Acme Systems SL` candidate (implicit, checked first)
		{"employer name", OrganizationRef{Name: "Acme Systems SL"},
			ExclusionDecision{Excluded: true, Rule: "current_employer", Entry: "current_employer"}},
		// current employer by DOMAIN — acme.com excludes careers.acme.com (dot-boundary suffix)
		{"employer domain subdomain", OrganizationRef{Domains: []string{"careers.acme.com"}},
			ExclusionDecision{Excluded: true, Rule: "current_employer", Entry: "current_employer"}},
		{"employer domain exact", OrganizationRef{Domains: []string{"acme.com"}},
			ExclusionDecision{Excluded: true, Rule: "current_employer", Entry: "current_employer"}},
		// explicit entry, domain rule — [0] acme.io; NOTE: candidate "acme.io" must NOT match employer "acme.com"
		{"explicit entry domain", OrganizationRef{Domains: []string{"acme.io"}},
			ExclusionDecision{Excluded: true, Rule: "domain", Entry: "excluded_organizations[0]"}},
		// explicit entry, name rule — normalization: trim/lowercase/whitespace-collapse
		{"explicit entry name normalized", OrganizationRef{Name: "  NORTHWIND   TRADING  "},
			ExclusionDecision{Excluded: true, Rule: "name", Entry: "excluded_organizations[1]"}},
		// whole-word: `go` does NOT match `google`
		{"go does not match google", OrganizationRef{Name: "Google"}, ExclusionDecision{}},
		// whole-word: `macmer` passes for entry `acme` (employer name)
		{"macmer passes for acme", OrganizationRef{Name: "macmer"}, ExclusionDecision{}},
		// empty-name entry [3] must not vacuously match
		{"empty name entry skipped", OrganizationRef{Name: "ZZZ Corp"}, ExclusionDecision{}},
		{"empty-name entry domains still match", OrganizationRef{Domains: []string{"shop.beta.example"}},
			ExclusionDecision{Excluded: true, Rule: "domain", Entry: "excluded_organizations[3]"}},
		// notacme.com passes — no dot boundary
		{"notacme passes", OrganizationRef{Domains: []string{"notacme.com"}}, ExclusionDecision{}},
		// a clearly non-excluded org passes
		{"non-excluded org", OrganizationRef{Name: "Umbrella GmbH", Domains: []string{"umbrella.example"}},
			ExclusionDecision{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := policy.Check(tc.org)
			assert.Equal(t, tc.want, got)
			// CONTENT-FREE Entry on every excluded decision (the corrected spec's contract).
			if got.Excluded {
				assert.True(t,
					strings.HasPrefix(got.Entry, "excluded_organizations[") || got.Entry == "current_employer",
					"Entry %q is not a content-free identifier", got.Entry)
			}
		})
	}
}

// fixtureB — NOT employed; one explicit entry. Tests bidirectional name
// matching, the reverse dot-boundary direction, and normalization.
func fixtureB() *Policy {
	return NewPolicy(&profile.DeveloperProfile{
		Discretion: profile.Discretion{ExcludedOrganizations: []profile.OrgEntry{
			{Name: "Acme Systems", Domains: []string{"careers.acme.com"}}, // [0]
		}},
	})
}

func TestBidirectionalNameAndReverseDomain(t *testing.T) {
	policy := fixtureB()
	// bidirectional: entry `Acme Systems` excludes candidate `Acme` (candidate appears in entry)
	assert.Equal(t, ExclusionDecision{Excluded: true, Rule: "name", Entry: "excluded_organizations[0]"},
		policy.Check(OrganizationRef{Name: "Acme"}))
	// reverse dot-boundary: entry domain careers.acme.com excludes candidate acme.com (d ends with "."+c)
	assert.Equal(t, ExclusionDecision{Excluded: true, Rule: "domain", Entry: "excluded_organizations[0]"},
		policy.Check(OrganizationRef{Domains: []string{"acme.com"}}))
	// forward direction from the spec: careers.acme.com excludes sub.careers.acme.com
	assert.True(t, policy.Check(OrganizationRef{Domains: []string{"sub.careers.acme.com"}}).Excluded)
	// notacme.com passes
	assert.False(t, policy.Check(OrganizationRef{Domains: []string{"notacme.com"}}).Excluded)
}

// TestNoImplicitEmployerWhenNotEmployed pins fixture C: employer data present
// but currently_employed: false ⇒ NO implicit employer rule.
func TestNoImplicitEmployerWhenNotEmployed(t *testing.T) {
	policy := NewPolicy(&profile.DeveloperProfile{
		EmploymentStatus: profile.EmploymentStatus{CurrentlyEmployed: false,
			CurrentEmployer: profile.OrgEntry{Name: "Acme", Domains: []string{"acme.com"}}},
	})
	assert.False(t, policy.Check(OrganizationRef{Name: "Acme Corp", Domains: []string{"acme.com"}}).Excluded,
		"currently_employed: false must not enforce the employer")
}

func TestEntryIsContentFreeOnEveryPath(t *testing.T) {
	// Acceptance 9's discretion surface: raw entry values (here: the owner's
	// employer identity and an exclusion-entry name/domain) must NEVER appear in
	// an ExclusionDecision.
	policy := fixtureA()
	decisions := []ExclusionDecision{
		policy.Check(OrganizationRef{Name: "Acme Systems SL"}),                // implicit employer
		policy.Check(OrganizationRef{Domains: []string{"careers.acme.com"}}),  // implicit employer
		policy.Check(OrganizationRef{Domains: []string{"acme.io"}}),           // [0]
		policy.Check(OrganizationRef{Name: "northwind trading"}),              // [1]
		policy.Check(OrganizationRef{Domains: []string{"shop.beta.example"}}), // [3]
	}
	forbidden := []string{"Acme", "acme.com", "acme.io", "Northwind", "northwind.example", "beta.example"}
	for _, d := range decisions {
		require.True(t, d.Excluded, "expected exclusion: %+v", d)
		rendered := fmt.Sprintf("%+v", d)
		for _, f := range forbidden {
			assert.NotContains(t, rendered, f, "decision %q leaks raw entry value %q", rendered, f)
		}
	}
}

func TestExclusionMatchingLivesOnlyInDomainPackage(t *testing.T) {
	// Acceptance 8's source-level assertion: ExclusionDecisions are produced ONLY
	// by the domain policy package. A per-feature re-implementation would
	// construct them itself. (The scan targets `ExclusionDecision{`
	// construction, not the `excluded_organizations[i]` text — the loader
	// legitimately emits that text inside FIELD-PATH error messages, which
	// privacy rule 1 explicitly allows.)
	err := filepath.WalkDir("../../../", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if strings.Contains(filepath.ToSlash(path), "internal/domain/") {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(data), "ExclusionDecision{") {
			t.Errorf("%s constructs ExclusionDecisions outside the domain policy package", path)
		}
		return nil
	})
	require.NoError(t, err)
}
