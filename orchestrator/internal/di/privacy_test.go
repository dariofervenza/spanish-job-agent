package di

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/profileloader"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/testfixtures"
)

// Acceptance 9's sentinels: unique tokens planted in every profile surface a
// leak could come from (identity.name, summary, exclusion_notes, the
// name/domains of an excluded_organizations entry, and current_employer) plus
// a CV-content sentinel.
const (
	sentName   = "SENTINEL-NAME-81"
	sentSum    = "SENTINEL-SUM-82"
	sentNotes  = "SENTINEL-NOTES-83"
	sentOrg    = "SENTINEL-ORG-84"
	sentOrgDom = "sentineldom85.example"
	sentEmp    = "SENTINEL-EMP-86"
	sentEmpDom = "sentempdom87.example"
	sentCV     = "SENTINEL-CV-88"
)

func sentinelProfileBody(cvRefs string) string {
	return fmt.Sprintf(`
identity:
  name: %q
summary: %q
employment_status:
  currently_employed: true
  current_employer:
    name: %q
    domains: [%q]
discretion:
  excluded_organizations:
    - name: %q
      domains: [%q]
  exclusion_notes: %q
%s`, sentName, sentSum, sentEmp, sentEmpDom, sentOrg, sentOrgDom, sentNotes, cvRefs)
}

func allSentinels() []string {
	return []string{sentName, sentSum, sentNotes, sentOrg, sentOrgDom, sentEmp, sentEmpDom, sentCV}
}

func assertNoSentinel(t *testing.T, surface, s string) {
	t.Helper()
	for _, sent := range allSentinels() {
		assert.NotContains(t, s, sent, "%s leaks a sentinel", surface)
	}
}

// captureStreams swaps os.Stdout/os.Stderr for the duration of fn and returns
// everything written to either (the log surface: di logs to stderr).
func captureStreams(t *testing.T, fn func()) string {
	t.Helper()
	origOut, origErr := os.Stdout, os.Stderr
	rOut, wOut, errOut := os.Pipe()
	rErr, wErr, errErr := os.Pipe()
	require.NoError(t, errOut)
	require.NoError(t, errErr)
	os.Stdout, os.Stderr = wOut, wErr
	// Restore even if fn panics: a stuck swap-back would hang every later
	// test in the package instead of reporting the panic.
	defer func() { os.Stdout, os.Stderr = origOut, origErr }()
	done := make(chan string, 2)
	for _, r := range []io.Reader{rOut, rErr} {
		go func(r io.Reader) {
			var buf strings.Builder
			_, _ = io.Copy(&buf, r)
			done <- buf.String()
		}(r)
	}
	fn()
	_ = wOut.Close()
	_ = wErr.Close()
	return <-done + <-done
}

// TestPrivacySuccessPath pins acceptance 9 on the success path: a profile
// carrying sentinels everywhere loads, the CV sentinel text reaches ONLY the
// delivery boundary (Composition.CvTexts — the seam #7 feeds the engine
// payload from), and nothing sentinel-bearing reaches stdout/stderr/logs,
// warnings, or the ExclusionDecisions an audit row would carry (Rule + the
// content-free Entry only). The plan-review blocker-2 assertion (the
// materialized profile carries no sentinel) is deliberately ABSENT: the
// profile legitimately holds its own content — it is the data carrier, not a
// leak surface.
func TestPrivacySuccessPath(t *testing.T) {
	dir := t.TempDir()
	testfixtures.WriteMinimalDocx(t, filepath.Join(dir, "cv.docx"), sentCV) // real DOCX, sentinel content
	cfgPath := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(cfgPath, []byte("rust_engine:\n  address: \"http://127.0.0.1:50051\"\n"), 0o600))
	body := sentinelProfileBody("cv:\n  - \"cv.docx\"\n")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "developer_profile.yaml"), []byte(body), 0o600))

	var comp *Composition
	var err error
	written := captureStreams(t, func() { comp, err = Compose(cfgPath) })
	require.NoError(t, err)
	assertNoSentinel(t, "stdout/stderr during startup", written)
	assertNoSentinel(t, "warnings", fmt.Sprintf("%+v", comp.Warnings))

	// The exclusion decisions an audit row would carry: Rule + content-free
	// Entry ONLY — never the raw matched name/domain.
	d1 := comp.Policy.Check(domain.OrganizationRef{Name: sentOrg + " LLC", Domains: []string{"x." + sentOrgDom}})
	d2 := comp.Policy.Check(domain.OrganizationRef{Domains: []string{"jobs." + sentEmpDom}})
	for _, d := range []domain.ExclusionDecision{d1, d2} {
		require.True(t, d.Excluded, "sentinel org not excluded: %+v", d)
		assertNoSentinel(t, fmt.Sprintf("decision %+v", d), fmt.Sprintf("%+v", d))
	}
	assert.Equal(t, "excluded_organizations[0]", d1.Entry)
	assert.Equal(t, "current_employer", d2.Entry)

	// The ONLY permitted carrier of the CV text: the delivery boundary.
	require.Len(t, comp.CvTexts, 1)
	assert.Contains(t, comp.CvTexts[0].Text, sentCV)
}

// TestPrivacyValidationFailurePath pins acceptance 9 on the validation-failure
// path: the error names the field path + rule but never the offending value.
func TestPrivacyValidationFailurePath(t *testing.T) {
	body := strings.Replace(sentinelProfileBody(""), "summary:", "experience:\n  - end: \"SENTINEL-DATE-89\"\nsummary:", 1)
	path := filepath.Join(t.TempDir(), "developer_profile.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	_, err := profileloader.New().Load(path)
	var ve *domain.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Contains(t, ve.Message, "experience[0].end", "message must name the field path")
	assertNoSentinel(t, "validation error", ve.Message)
	assert.NotContains(t, ve.Message, "SENTINEL-DATE-89", "validation error echoes the value")
}

// TestPrivacyExtractionFailurePath pins acceptance 9 on the CV-degrade path:
// the warning names reference + class only (the ref is NOT a sentinel — refs/
// paths may appear in diagnostics per #6).
func TestPrivacyExtractionFailurePath(t *testing.T) {
	cfgPath := writeStartup(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n",
		strings.Replace(sentinelProfileBody(""), "summary:", "cv:\n  - \"cv-missing.pdf\"\nsummary:", 1))
	var comp *Composition
	var err error
	written := captureStreams(t, func() { comp, err = Compose(cfgPath) })
	require.NoError(t, err)
	assertNoSentinel(t, "stdout/stderr during degraded startup", written)
	require.Len(t, comp.Warnings, 1)
	assert.Equal(t, "cv-missing.pdf", comp.Warnings[0].Ref)
	assert.Equal(t, domain.CvFailureNotFound, comp.Warnings[0].Class)
	assertNoSentinel(t, "warning", fmt.Sprintf("%+v", comp.Warnings[0]))
}
