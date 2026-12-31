// Package testfixtures holds test-only fixture generators producing REAL
// file-format bytes (PDF 1.4 / DOCX). It is imported only by _test packages,
// never by production code: acceptance 10 requires the CV parsers to be real
// libraries exercised against real fixture files, and the spec's tests section
// explicitly allows "small committed or generated PDF/DOCX files" — generated
// keeps the repo binary-free and the tests offline.
package testfixtures

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"os"
	"strings"
	"testing"
)

// WriteMinimalPDF writes a valid minimal PDF 1.4 whose single page renders
// `text` (Helvetica 24pt) in one uncompressed content stream — enough for a
// deterministic text-extraction sentinel, nothing more.
func WriteMinimalPDF(t *testing.T, path, text string) {
	t.Helper()
	content := fmt.Sprintf("BT /F1 24 Tf 72 712 Td (%s) Tj ET", escapePDFString(text))
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] " +
			"/Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var buf strings.Builder
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, 0, len(objects))
	for i, obj := range objects {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xrefOffset := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(objects)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		len(objects)+1, xrefOffset)
	writeFile(t, path, []byte(buf.String()))
}

// docxWordNS is the WordprocessingML namespace used by the fixture writers.
const docxWordNS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

// WriteMinimalDocx writes a valid minimal DOCX (a zip of three OOXML parts)
// whose single paragraph carries `text` — enough for a deterministic
// text-extraction sentinel.
func WriteMinimalDocx(t *testing.T, path, text string) {
	t.Helper()
	var body strings.Builder
	writeParagraph(&body, text)
	writeDocxParts(t, path, docxDocument(body.String()))
}

// WriteMinimalDocxWithCompatFallback writes a minimal DOCX in the real
// text-box export shape (Canva/Word text boxes): `text` once inside an
// mc:AlternateContent's mc:Choice, mirrored once inside its mc:Fallback, plus
// unique BEFORE/AFTER paragraphs outside. Renderers honor Choice and ignore
// Fallback, so extraction must too — the text surfaces exactly once.
func WriteMinimalDocxWithCompatFallback(t *testing.T, path, text string) {
	t.Helper()
	var body strings.Builder
	body.WriteString(`<w:p><w:r><w:t>BEFORE</w:t></w:r></w:p>`)
	body.WriteString(`<mc:AlternateContent><mc:Choice Requires="wps">`)
	writeParagraph(&body, text)
	body.WriteString(`</mc:Choice><mc:Fallback>`)
	writeParagraph(&body, text)
	body.WriteString(`</mc:Fallback></mc:AlternateContent>`)
	body.WriteString(`<w:p><w:r><w:t>AFTER</w:t></w:r></w:p>`)
	writeDocxParts(t, path, docxDocument(body.String()))
}

// WriteMinimalDocxWithTabsAndBreaks writes a minimal DOCX whose paragraphs
// carry a tab run and a break run around the sentinel — the fixture for the
// w:tab / w:br fidelity test (real CVs lay columns out with tabs).
func WriteMinimalDocxWithTabsAndBreaks(t *testing.T, path, text string) {
	t.Helper()
	var body strings.Builder
	body.WriteString(`<w:p><w:r><w:t>`)
	_ = xml.EscapeText(&body, []byte(text))
	body.WriteString(`</w:t></w:r><w:r><w:tab/><w:t>TABBED</w:t></w:r></w:p>`)
	body.WriteString(`<w:p><w:r><w:t>LINE</w:t></w:r><w:r><w:br/><w:t>BREAK</w:t></w:r></w:p>`)
	writeDocxParts(t, path, docxDocument(body.String()))
}

func docxDocument(body string) string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="` + docxWordNS + `" xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006">` +
		`<w:body>` + body + `</w:body></w:document>`
}

func writeParagraph(b *strings.Builder, text string) {
	b.WriteString(`<w:p><w:r><w:t>`)
	_ = xml.EscapeText(b, []byte(text))
	b.WriteString(`</w:t></w:r></w:p>`)
}

// writeDocxParts zips the three minimal OOXML parts around documentXML.
func writeDocxParts(t *testing.T, path, documentXML string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(file)
	addEntry(t, zw, "[Content_Types].xml",
		`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
			`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`+
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`+
			`<Default Extension="xml" ContentType="application/xml"/>`+
			`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>`+
			`</Types>`)
	addEntry(t, zw, "_rels/.rels",
		`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>`+
			`</Relationships>`)
	addEntry(t, zw, "word/document.xml", documentXML)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func addEntry(t *testing.T, zw *zip.Writer, name, body string) {
	t.Helper()
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
}

// escapePDFString escapes the three characters that are special inside a PDF
// literal string (`%` is only special outside strings — never escape it).
func escapePDFString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`)
	return r.Replace(s)
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}
