//go:generate buf generate engine/proto --template engine/proto/buf.gen.yaml

// Package enginev1 holds the Go client/server generated from
// engine/proto/normalization.proto — #1's .proto is the single source of
// truth for the Rust↔Go contract; there is no hand-written duplicate schema.
// The generated code is GITIGNORED (never committed): regenerate after any
// .proto change with `buf generate engine/proto --template
// engine/proto/buf.gen.yaml` from the repo root, and run that before
// go build/go test on a fresh clone (see orchestrator/README.md).
//
// Amended 2026-12-30: ONE list-only RPC — the single case is a one-element
// batch.
package enginev1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGeneratedContractMatchesTheProto pins the generated Go surface to #1's
// .proto: raw jobs cross as JSON-string fields and the optional
// location/salary keep proto3 presence.
func TestGeneratedContractMatchesTheProto(t *testing.T) {
	batch := NormalizeJobsRequest{RawJobJsons: []string{`{"company":" Example SL ","position":"Backend Developer"}`, `{"company":"Acme"}`}}
	require.Len(t, batch.GetRawJobJsons(), 2)
	assert.Equal(t, `{"company":" Example SL ","position":"Backend Developer"}`, batch.GetRawJobJsons()[0],
		"raw jobs did not cross as JSON-string fields")

	loc, salary := "Vigo", "30000-35000 EUR/year"
	job := NormalizedJob{Company: "Example SL", Position: "Backend Developer", Location: &loc, Salary: &salary}
	// proto3 presence lives on the field (GetLocation() dereferences safely).
	require.NotNil(t, job.Location, "optional location lost its presence")
	assert.Equal(t, "Vigo", *job.Location)

	assert.Equal(t, "/engine.v1.NormalizationService/NormalizeJobs", NormalizationService_NormalizeJobs_FullMethodName)

	var server NormalizationServiceServer = UnimplementedNormalizationServiceServer{}
	_ = server
}
