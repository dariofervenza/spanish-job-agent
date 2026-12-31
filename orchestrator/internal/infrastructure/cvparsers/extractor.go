// Package cvparsers is the deterministic CV-text extraction adapter: it
// implements the domain's AbstractCvTextExtractor port over real PDF and DOCX
// files. This is format parsing, not AI — the AI structuring/understanding of
// the text is spec #7. Per file it returns the extracted plain text verbatim
// or a *domain.CvExtractionError carrying the failure class + path (never
// content, and never a library error message, which may embed value snippets).
package cvparsers

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// CvExtractor extracts text from CV files. It is stateless; the path is an
// Extract argument.
type CvExtractor struct{}

// New builds a CV text extractor.
func New() *CvExtractor { return &CvExtractor{} }

var _ domain.AbstractCvTextExtractor = (*CvExtractor)(nil)

// Extract reads the CV at path and returns the extracted plain text verbatim.
// Failures are *domain.CvExtractionError carrying class + path only — never
// content: missing → not_found; an open failure or a directory → unreadable
// (the directory case is deterministic even when tests run as root); a
// container-parse failure → corrupt; a failure inside an otherwise-healthy
// container, or an unsupported extension → extraction_failed. ctx
// cancellation propagates through the port unwrapped (#2's port discipline).
func (e *CvExtractor) Extract(ctx context.Context, path string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	st, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", cvError(domain.CvFailureNotFound, path)
		}
		return "", cvError(domain.CvFailureUnreadable, path)
	}
	if st.IsDir() {
		return "", cvError(domain.CvFailureUnreadable, path)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", cvError(domain.CvFailureUnreadable, path)
	}
	// The parsers read from the handle; a close error carries nothing the
	// failure class does not (the repo's explicit-ignore precedent).
	defer func() { _ = f.Close() }()
	switch strings.ToLower(filepath.Ext(path)) {
	case ".pdf":
		return pdfText(f, st.Size(), path)
	case ".docx":
		return docxText(f, st.Size(), path)
	default:
		return "", cvError(domain.CvFailureExtractionFailed, path)
	}
}

// cvError builds the typed failure. It carries class + path only — it holds no
// content field, so it provably cannot leak CV text (privacy rule 1).
func cvError(class domain.CvFailureClass, path string) error {
	return &domain.CvExtractionError{Class: class, Path: path}
}
