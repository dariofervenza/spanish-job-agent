package cvparsers_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/cvparsers"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/testfixtures"
)

const (
	pdfSentinel  = "SENTINEL-CV-PDF-7351"
	docxSentinel = "SENTINEL-CV-DOCX-2914"
)

// TestExtractPDFContainsSentinel pins acceptance 4 for PDF: a real generated
// fixture extracts to plain text containing its sentinel.
func TestExtractPDFContainsSentinel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cv.pdf")
	testfixtures.WriteMinimalPDF(t, path, pdfSentinel)
	text, err := cvparsers.New().Extract(context.Background(), path)
	require.NoError(t, err)
	assert.Contains(t, text, pdfSentinel)
}

// TestExtractDOCXContainsSentinel pins acceptance 4 for DOCX.
func TestExtractDOCXContainsSentinel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cv.docx")
	testfixtures.WriteMinimalDocx(t, path, docxSentinel)
	text, err := cvparsers.New().Extract(context.Background(), path)
	require.NoError(t, err)
	assert.Contains(t, text, docxSentinel)
}

// TestExtractFailureClasses pins acceptance 5 at the adapter level: each
// situation maps to its typed failure class, and the error never echoes file
// content (a sentinel inside the corrupt bytes must not appear).
func TestExtractFailureClasses(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name string
		path string
		prep func(t *testing.T, path string)
		want domain.CvFailureClass
	}{
		{"missing", filepath.Join(dir, "missing.pdf"), nil, domain.CvFailureNotFound},
		{"corrupt pdf bytes", filepath.Join(dir, "corrupt.pdf"),
			func(t *testing.T, p string) {
				// garbage bytes with a sentinel INSIDE — the error must not echo it
				require.NoError(t, os.WriteFile(p, []byte("not a pdf at all SENTINEL-INTERNAL-9001"), 0o600))
			}, domain.CvFailureCorrupt},
		{"unreadable (directory named .pdf)", filepath.Join(dir, "dir.pdf"),
			func(t *testing.T, p string) { require.NoError(t, os.Mkdir(p, 0o755)) },
			domain.CvFailureUnreadable},
		{"unsupported extension", filepath.Join(dir, "cv.txt"),
			func(t *testing.T, p string) { require.NoError(t, os.WriteFile(p, []byte("hello"), 0o600)) },
			domain.CvFailureExtractionFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.prep != nil {
				tc.prep(t, tc.path)
			}
			_, err := cvparsers.New().Extract(context.Background(), tc.path)
			var ce *domain.CvExtractionError
			require.ErrorAs(t, err, &ce)
			assert.Equal(t, tc.want, ce.Class)
			assert.NotContains(t, ce.Error(), "SENTINEL-INTERNAL-9001")
		})
	}
}

// TestExtractDOCXXORCompatFallback pins the real text-box export shape: an
// mc:AlternateContent mirror pair (mc:Choice + mc:Fallback) carries the same
// text twice for renderer compatibility; renderers ignore the fallback side,
// so extraction must too — the text surfaces exactly once.
func TestExtractDOCXXORCompatFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cv.docx")
	testfixtures.WriteMinimalDocxWithCompatFallback(t, path, docxSentinel)
	text, err := cvparsers.New().Extract(context.Background(), path)
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(text, docxSentinel), "the mc:Fallback mirror must not duplicate text")
	assert.Contains(t, text, "BEFORE")
	assert.Contains(t, text, "AFTER")
}

// TestExtractDOCXKeepsTabsAndBreaks pins the run-fidelity contract: w:tab
// survives as a tab and w:br as a newline, so tab-separated columns never
// glue into one word.
func TestExtractDOCXKeepsTabsAndBreaks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cv.docx")
	testfixtures.WriteMinimalDocxWithTabsAndBreaks(t, path, docxSentinel)
	text, err := cvparsers.New().Extract(context.Background(), path)
	require.NoError(t, err)
	assert.Contains(t, text, docxSentinel+"\tTABBED", "w:tab must survive as a tab")
	assert.Contains(t, text, "LINE\nBREAK", "w:br must survive as a newline")
}

// TestExtractRespectsCancelledContext pins the port discipline: cancellation
// propagates through the port as ctx.Err() unwrapped (an unexpected error, not
// a typed CV error).
func TestExtractRespectsCancelledContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cv.pdf")
	testfixtures.WriteMinimalPDF(t, path, pdfSentinel)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := cvparsers.New().Extract(ctx, path)
	assert.ErrorIs(t, err, context.Canceled)
}
