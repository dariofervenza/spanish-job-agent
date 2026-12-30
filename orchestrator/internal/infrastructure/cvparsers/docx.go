package cvparsers

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// docxNS is the WordprocessingML namespace. The walker matches w:t / w:p by
// FULL name (Ruling L — plan-review finding 6), so a same-named element in
// another namespace is never captured.
const docxNS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

// documentPart is the DOCX part that carries the body text.
const documentPart = "word/document.xml"

// mcFallbackName identifies the fallback side of an mc:AlternateContent pair:
// it MIRRORS the mc:Choice content for legacy renderers, which ignore it — so
// extraction skips it too. Real text-box DOCXs (Canva/Word exports) mirror
// every text box, doubling naive extractions (the walker's first real-file
// bug: 327 mirrored w:t nodes in the owner's CV).
var mcFallbackName = xml.Name{
	Space: "http://schemas.openxmlformats.org/markup-compatibility/2006",
	Local: "Fallback",
}

// docxText extracts the text of an opened DOCX: the w:t runs of
// word/document.xml, one paragraph per line. Zip/container/XML-structure
// failures → corrupt; a failure inside an otherwise-healthy document →
// extraction_failed (Ruling M).
func docxText(f *os.File, size int64, path string) (string, error) {
	zr, err := zip.NewReader(f, size)
	if err != nil {
		return "", cvError(domain.CvFailureCorrupt, path)
	}
	doc, err := openDocumentPart(zr)
	if err != nil {
		return "", cvError(domain.CvFailureCorrupt, path)
	}
	// A close error carries nothing the failure class does not.
	defer func() { _ = doc.Close() }()
	return walkDocx(doc, path)
}

// openDocumentPart locates and opens word/document.xml inside the zip.
func openDocumentPart(zr *zip.Reader) (io.ReadCloser, error) {
	for _, entry := range zr.File {
		if entry.Name != documentPart {
			continue
		}
		return entry.Open()
	}
	return nil, errors.New("document part missing")
}

// walkDocx streams the document part, collecting the CharData of w:t elements
// (Ruling L's full-name match) and writing a newline at each w:p end.
func walkDocx(doc io.Reader, path string) (string, error) {
	var b strings.Builder
	var stack []xml.Name
	dec := xml.NewDecoder(doc)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", docxDecodeError(err, path)
		}
		collectDocxToken(&b, &stack, tok)
	}
	return b.String(), nil
}

// docxDecodeError maps a decoder failure: malformed XML is a corrupt document;
// any other failure is extraction inside an otherwise-healthy container
// (Ruling M). The library's own message is never echoed.
func docxDecodeError(err error, path string) error {
	var syntaxErr *xml.SyntaxError
	if errors.As(err, &syntaxErr) {
		return cvError(domain.CvFailureCorrupt, path)
	}
	return cvError(domain.CvFailureExtractionFailed, path)
}

// collectDocxToken appends w:t text to b and tracks the element stack; a w:p
// end writes a paragraph newline. Names match on the FULL xml.Name (Ruling
// L), and mc:Fallback mirrors are skipped (renderers ignore them).
func collectDocxToken(b *strings.Builder, stack *[]xml.Name, tok xml.Token) {
	textName := xml.Name{Space: docxNS, Local: "t"}
	paraName := xml.Name{Space: docxNS, Local: "p"}
	switch el := tok.(type) {
	case xml.StartElement:
		*stack = append(*stack, el.Name)
		// Layout runs carry no CharData: emit the character they stand for so
		// tab-separated columns and forced breaks never glue words.
		if !inFallback(*stack) {
			writeRunLayout(b, el.Name)
		}
	case xml.EndElement:
		if captures(*stack, paraName) {
			_, _ = b.WriteString("\n")
		}
		if len(*stack) > 0 {
			*stack = (*stack)[:len(*stack)-1]
		}
	case xml.CharData:
		if captures(*stack, textName) {
			_, _ = b.Write(el)
		}
	}
}

// captures reports whether element n is the element whose text/newline the
// walker keeps right now (top of the stack, not inside an mc:Fallback mirror).
func captures(stack []xml.Name, n xml.Name) bool {
	return !inFallback(stack) && topOf(stack) == n
}

// writeRunLayout emits the character a layout run element stands for:
// w:tab → tab, w:br / w:cr → newline. Any other element writes nothing.
func writeRunLayout(b *strings.Builder, n xml.Name) {
	switch n {
	case xml.Name{Space: docxNS, Local: "tab"}:
		_, _ = b.WriteString("\t")
	case xml.Name{Space: docxNS, Local: "br"}, xml.Name{Space: docxNS, Local: "cr"}:
		_, _ = b.WriteString("\n")
	}
}

// inFallback reports whether any stack element is the mc:Fallback side of an
// AlternateContent pair.
func inFallback(stack []xml.Name) bool {
	for _, n := range stack {
		if n == mcFallbackName {
			return true
		}
	}
	return false
}

// topOf returns the stack's top element, or the zero name when empty (which
// never equals a w:t/w:p name — an empty stack captures nothing).
func topOf(stack []xml.Name) xml.Name {
	if len(stack) == 0 {
		return xml.Name{}
	}
	return stack[len(stack)-1]
}
