package cvparsers

import (
	"io"
	"os"

	"github.com/ledongthuc/pdf"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// pdfText extracts the plain text of an opened PDF. A container failure
// (header/xref parse) → corrupt; a failure inside an otherwise-opened document
// → extraction_failed (Ruling M). The library's own messages are never
// echoed — they may embed value snippets.
func pdfText(f *os.File, size int64, path string) (string, error) {
	r, err := pdf.NewReader(f, size)
	if err != nil {
		return "", cvError(domain.CvFailureCorrupt, path)
	}
	text, err := r.GetPlainText()
	if err != nil {
		return "", cvError(domain.CvFailureExtractionFailed, path)
	}
	data, err := io.ReadAll(text)
	if err != nil {
		return "", cvError(domain.CvFailureExtractionFailed, path)
	}
	return string(data), nil
}
