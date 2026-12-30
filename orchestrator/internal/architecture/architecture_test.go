// Package architecture holds the AST layer-purity and domain-purity tests.
//
// The scanner parses every .go file under internal/ and cmd/ — including
// _test.go (the spec's literal "every .go file") — with go/parser, maps
// each import path to its layer by path prefix, builds the edge set, and
// fails on any forbidden edge. Test-only fakes therefore live in layer-legal
// packages: the fake engine server is in internal/infrastructure/enginegrpc
// (infrastructure's own subpackage), and port fakes are test-local types.
//
// Scan roots are anchored to the module root (orchestrator/, one level up
// from internal/): `go test` runs each test binary with CWD = the package
// directory (orchestrator/internal/architecture/), so the relative
// "internal"/"cmd" roots are resolved against ../.. once (plan-review
// Finding 2).
package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const modulePath = "github.com/dariofervenza/spanish-job-agent/orchestrator"

var layers = []string{"application", "di", "domain", "dto", "infrastructure", "presentation", "settings"}

type edge struct{ from, to string }

// repoRoot anchors the scan to the module root, orchestrator/ (the test binary's CWD
// is the package directory internal/architecture/).
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	return root
}

// layerOfDir maps a file's directory RELATIVE TO THE REPO ROOT to its
// layer; cmd/ counts as presentation.
func layerOfDir(path string) (string, bool) {
	parts := strings.Split(filepath.ToSlash(path), "/")
	if parts[0] == "cmd" {
		return "presentation", true
	}
	if len(parts) >= 2 && parts[0] == "internal" {
		for _, layer := range layers {
			if parts[1] == layer {
				return layer, true
			}
		}
	}
	return "", false
}

// layerOfImport maps an import path to its layer.
func layerOfImport(importPath string) (string, bool) {
	for _, layer := range layers {
		prefix := modulePath + "/internal/" + layer
		if importPath == prefix || strings.HasPrefix(importPath, prefix+"/") {
			return layer, true
		}
	}
	if strings.HasPrefix(importPath, modulePath+"/cmd/") {
		return "presentation", true
	}
	return "", false
}

// edgesFromSource extracts a file's layer edges; used by the real scan and
// by the non-vacuity test.
func edgesFromSource(from, source string) []edge {
	file, err := parser.ParseFile(token.NewFileSet(), "synthetic.go", source, parser.ImportsOnly)
	if err != nil {
		return nil
	}
	var edges []edge
	for _, spec := range file.Imports {
		target, ok := layerOfImport(strings.Trim(spec.Path.Value, `"`))
		if ok && target != from {
			edges = append(edges, edge{from: from, to: target})
		}
	}
	return edges
}

func scan(t *testing.T) []edge {
	t.Helper()
	root := repoRoot(t)
	var edges []edge
	for _, sub := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, sub), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			from, ok := layerOfDir(rel)
			if !ok {
				return nil // non-layer packages (e.g. this test-only package)
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			edges = append(edges, edgesFromSource(from, string(source))...)
			return nil
		})
		require.NoError(t, err)
	}
	return edges
}

func has(edges []edge, from, to string) bool {
	for _, e := range edges {
		if e.from == from && e.to == to {
			return true
		}
	}
	return false
}

func TestNoForbiddenLayerEdges(t *testing.T) {
	edges := scan(t)
	// Non-vacuity on the REAL tree: the walk must find the known-legal
	// di → infrastructure edge (di.go imports enginegrpc). Its absence can
	// only mean scan()'s walk/layer-mapping broke — which would make every
	// check below pass vacuously on a tree that could contain violations.
	require.True(t, has(edges, "di", "infrastructure"),
		"scan found no di → infrastructure edge: the walk or layer mapping is broken (the purity gate would be vacuous)")
	assert.False(t, has(edges, "presentation", "infrastructure"),
		"presentation (incl. cmd/job-agent) must not import infrastructure")
	assert.False(t, has(edges, "application", "infrastructure"),
		"application must not import infrastructure")
	assert.False(t, has(edges, "application", "presentation"),
		"application must not import presentation")
	for _, e := range edges {
		assert.NotEqual(t, "domain", e.from, "domain must import nothing outward, found domain -> %s", e.to)
		if e.to == "infrastructure" {
			assert.Equal(t, "di", e.from, "only di may import infrastructure, found %s -> infrastructure", e.from)
		}
	}
}

func TestDomainImportsNothingOutwardAndHasNoIO(t *testing.T) {
	for _, path := range domainFiles(t) {
		// Test files are test-only: they may use test deps (testify) and
		// temp files. The purity rule governs the SHIPPED domain production
		// code, so _test.go is exempt from the stdlib-only / no-IO check
		// (scheduler-rs's purity guard likewise only constrains production
		// layer edges, letting its domain tests use testify).
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		source, err := os.ReadFile(path)
		require.NoError(t, err)
		file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ImportsOnly)
		require.NoError(t, err)
		for _, spec := range file.Imports {
			importPath := strings.Trim(spec.Path.Value, `"`)
			if strings.HasPrefix(importPath, modulePath+"/internal/domain") {
				continue
			}
			if !isStdlib(importPath) {
				assert.Fail(t, "domain imports nothing outward", "%s imports non-stdlib %q", path, importPath)
				continue
			}
			for _, forbidden := range []string{
				"os", "os/exec", "net", "net/http", "net/url", "database/sql", "syscall",
				"encoding/json", "encoding/xml",
			} {
				if importPath == forbidden {
					assert.Fail(t, "domain performs no I/O and no serialization", "%s imports %q", path, importPath)
				}
			}
		}
	}
}

func isStdlib(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

func domainFiles(t *testing.T) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(filepath.Join(repoRoot(t), "internal", "domain"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".go") {
			out = append(out, path)
		}
		return err
	})
	require.NoError(t, err)
	return out
}

func TestScannerDetectsAForbiddenEdge(t *testing.T) {
	source := "package application\n\nimport (\n\t\"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/enginegrpc\"\n)\n\nvar _ = enginegrpc.EngineClient{}\n"
	assert.True(t, has(edgesFromSource("application", source), "application", "infrastructure"),
		"the scanner did not detect an application -> infrastructure edge (it is vacuous)")
}
