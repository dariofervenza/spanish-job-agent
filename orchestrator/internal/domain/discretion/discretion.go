// Package discretion holds Policy — the ONE pure, synchronous, no-I/O domain
// service that decides whether a candidate organization is excluded (never
// contacted). Consulted, never re-implemented, by every feature that could lead
// to contacting an organization.
package discretion

import (
	"fmt"
	"strings"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/profile"
)

// OrganizationRef is a candidate organization (from research/portals) checked
// against the discretion policy before any contact could happen.
type OrganizationRef struct {
	Name    string
	Domains []string // company domains known from research/portals
}

// ExclusionDecision is the policy's verdict on a candidate organization.
// Rule ∈ {"current_employer", "domain", "name", ""}. Entry is CONTENT-FREE:
// the literal "current_employer" (implicit rule) or the matched entry's index
// "excluded_organizations[i]" (0-based, file order) — NEVER the raw matched
// name/domain (privacy rule 1: discretion content never appears in
// logs/diagnostics/audit/errors).
type ExclusionDecision struct {
	Excluded bool
	Rule     string
	Entry    string
}

// The Rule/Entry identifiers — the audit-row vocabulary #10 persists.
const (
	// RuleCurrentEmployer: the implicit current-employer rule matched.
	RuleCurrentEmployer = "current_employer"
	// RuleDomain: an exclusion entry's domain rule matched.
	RuleDomain = "domain"
	// RuleName: an exclusion entry's name rule matched.
	RuleName = "name"
	// EntryCurrentEmployer: the content-free Entry reported for an
	// implicit-employer match.
	EntryCurrentEmployer = "current_employer"
)

// Policy is the ONE pure, synchronous, no-I/O domain service that
// decides whether a candidate organization is excluded (never contacted). It is
// built from a VALID profile — the loader's fail-fast guarantees validity, so
// there is no "empty policy" runtime state — and is consulted, never
// re-implemented, by every feature that could lead to contacting an
// organization (#9/#10/#17/#20/#21 and the send gate). Exclusion matching lives
// ONLY here ("prompts advise, the policy decides").
type Policy struct {
	employed bool
	employer profile.OrgEntry
	entries  []profile.OrgEntry
}

// NewPolicy snapshots the profile's match data (the discretionary
// entries are copied so later profile mutation cannot alter a live policy).
func NewPolicy(p *profile.DeveloperProfile) *Policy {
	return &Policy{
		employed: p.EmploymentStatus.CurrentlyEmployed,
		employer: p.EmploymentStatus.CurrentEmployer,
		entries:  append([]profile.OrgEntry(nil), p.Discretion.ExcludedOrganizations...),
	}
}

// Check reports whether org is excluded. Evaluation order (pinned for
// diagnostics determinism): the implicit current_employer is checked FIRST
// (only when CurrentlyEmployed), then excluded_organizations in file order;
// within one entry the domain rule is checked before the name rule; first match
// wins. An implicit-employer match reports Rule/Entry = "current_employer" (the
// underlying matcher — domain/name — is NOT reported). Empty
// (post-normalization) entry names/domains are skipped by their rule — never a
// vacuous match.
func (p *Policy) Check(org OrganizationRef) ExclusionDecision {
	if p.employed {
		if _, ok := entryRule(p.employer, org); ok {
			return ExclusionDecision{Excluded: true, Rule: RuleCurrentEmployer, Entry: EntryCurrentEmployer}
		}
	}
	for i, entry := range p.entries {
		if rule, ok := entryRule(entry, org); ok {
			return ExclusionDecision{Excluded: true, Rule: rule, Entry: fmt.Sprintf("excluded_organizations[%d]", i)}
		}
	}
	return ExclusionDecision{}
}

// entryRule reports which rule matched entry against org (the domain rule is
// checked before the name rule), or ("", false) when neither matched.
func entryRule(entry profile.OrgEntry, org OrganizationRef) (string, bool) {
	for _, d := range entry.Domains {
		for _, c := range org.Domains {
			if domainMatches(d, c) {
				return RuleDomain, true
			}
		}
	}
	if nameMatches(entry.Name, org.Name) {
		return RuleName, true
	}
	return "", false
}

// domainMatches reports whether an exclusion-entry domain d matches a candidate
// domain c: c == d, or c ends with "."+d, or d ends with "."+c (dot-boundary
// suffix in either direction — subdomains and parent domains are the same org
// family). acme.com excludes careers.acme.com and acme.com, but NOT
// notacme.com (no dot boundary). Empty domains are skipped.
func domainMatches(d, c string) bool {
	d, c = normalize(d), normalize(c)
	if d == "" || c == "" {
		return false
	}
	return c == d || strings.HasSuffix(c, "."+d) || strings.HasSuffix(d, "."+c)
}

// nameMatches reports whether an exclusion-entry name N matches a candidate
// name C at whole-word boundaries in either direction: normalized N appears in
// normalized C as a contiguous run of whole words, or vice versa. Word EQUALITY
// (not substring) is what makes `go` NOT match `google` and `macmer` pass for
// `acme`. Empty names are skipped.
func nameMatches(entryName, candName string) bool {
	entryWords := strings.Fields(normalize(entryName))
	candWords := strings.Fields(normalize(candName))
	if len(entryWords) == 0 || len(candWords) == 0 {
		return false
	}
	return containsRun(candWords, entryWords) || containsRun(entryWords, candWords)
}

// containsRun reports whether needle appears in haystack as a CONTIGUOUS run of
// whole words (a sliding window).
func containsRun(haystack, needle []string) bool {
	if len(needle) > len(haystack) {
		return false
	}
	for start := 0; start <= len(haystack)-len(needle); start++ {
		match := true
		for i := range needle {
			if haystack[start+i] != needle[i] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// normalize trims, lowercases, and collapses internal whitespace runs to a
// single space — the matching contract's normalization, applied to both sides.
func normalize(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(s))), " ")
}
