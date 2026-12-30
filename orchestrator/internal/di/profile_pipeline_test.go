package di

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/testfixtures"
)

// TestComposeExtractsBothCVs pins acceptance 4 at the pipeline level: a
// profile listing two CVs extracts both. The fixtures are REAL generated
// DOCX files, so the pipeline exercises the real parsers end to end.
func TestComposeExtractsBothCVs(t *testing.T) {
	cfg := writeStartup(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n",
		"identity:\n  name: \"Dario\"\ncv:\n  - \"cv_es.docx\"\n  - \"cv_en.docx\"\n")
	// The fixtures live beside the profile: cv paths resolve against the
	// DIRECTORY containing developer_profile.yaml (spec OQ-8).
	dir := filepath.Dir(cfg)
	testfixtures.WriteMinimalDocx(t, filepath.Join(dir, "cv_es.docx"), "SENTINEL-ES-CV")
	testfixtures.WriteMinimalDocx(t, filepath.Join(dir, "cv_en.docx"), "SENTINEL-EN-CV")
	comp, err := Compose(cfg)
	require.NoError(t, err)
	require.Len(t, comp.CvTexts, 2)
	assert.Equal(t, "cv_es.docx", comp.CvTexts[0].Ref)
	assert.Contains(t, comp.CvTexts[0].Text, "SENTINEL-ES-CV")
	assert.Equal(t, "cv_en.docx", comp.CvTexts[1].Ref)
	assert.Contains(t, comp.CvTexts[1].Text, "SENTINEL-EN-CV")
	assert.Empty(t, comp.Warnings, "a clean profile must produce no warnings")
}

// TestComposeCvDumpEnvGate pins the owner-requested inspection dump: CV text
// reaches the log stream ONLY when JOB_AGENT_CV_DUMP is set for the run. Off
// by default — the privacy invariant keeps the default log stream
// content-free, so the acceptance-9 sweep in privacy_test.go stays meaningful.
func TestComposeCvDumpEnvGate(t *testing.T) {
	cfg := writeStartup(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n",
		"identity:\n  name: \"Dario\"\ncv:\n  - \"cv.docx\"\n")
	testfixtures.WriteMinimalDocx(t, filepath.Join(filepath.Dir(cfg), "cv.docx"), "SENTINEL-DUMP-42")

	t.Run("off by default", func(t *testing.T) {
		written := captureStreams(t, func() { _, _ = Compose(cfg) })
		assert.NotContains(t, written, "SENTINEL-DUMP-42", "the default log stream must stay content-free")
	})
	t.Run("opt-in via env", func(t *testing.T) {
		t.Setenv("JOB_AGENT_CV_DUMP", "1")
		written := captureStreams(t, func() { _, _ = Compose(cfg) })
		assert.Contains(t, written, "SENTINEL-DUMP-42", "the opt-in dump must print every CV text")
	})
}

// TestComposeDegradesOnBadCVsWithoutCrashing pins acceptance 5 at the pipeline
// level: the profile still loads, the good CV still extracts, warnings name
// reference + class only (never content), and Compose returns NO error — a bad
// CV is a non-fatal per-file degrade.
func TestComposeDegradesOnBadCVsWithoutCrashing(t *testing.T) {
	cfg := writeStartup(t, "rust_engine:\n  address: \"http://127.0.0.1:50051\"\n",
		"identity:\n  name: \"Dario\"\ncv:\n  - \"good.docx\"\n  - \"missing.pdf\"\n  - \"corrupt.pdf\"\n")
	// The fixtures live beside the profile: cv paths resolve against the
	// DIRECTORY containing developer_profile.yaml (spec OQ-8).
	dir := filepath.Dir(cfg)
	testfixtures.WriteMinimalDocx(t, filepath.Join(dir, "good.docx"), "SENTINEL-GOOD")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "corrupt.pdf"),
		[]byte("garbage SENTINEL-GARBAGE-77"), 0o600))
	comp, err := Compose(cfg)
	require.NoError(t, err, "a bad CV must not be fatal")
	require.Len(t, comp.CvTexts, 1, "the good CV must still extract")
	assert.Equal(t, "good.docx", comp.CvTexts[0].Ref)
	require.Len(t, comp.Warnings, 2)
	assert.Equal(t, CvWarning{Ref: "missing.pdf", Class: domain.CvFailureNotFound}, comp.Warnings[0])
	assert.Equal(t, CvWarning{Ref: "corrupt.pdf", Class: domain.CvFailureCorrupt}, comp.Warnings[1])
	for _, w := range comp.Warnings {
		assert.NotContains(t, w.Ref, "SENTINEL", "warning leaks content")
	}
}
