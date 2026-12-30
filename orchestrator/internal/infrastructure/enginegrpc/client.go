// Package enginegrpc holds the gRPC client adapter implementing
// domain.AbstractEngine against the Rust engine's NormalizationService (#1's
// .proto — the single source of truth). All gRPC I/O lives here, never in
// domain or application.
package enginegrpc

import (
	"context"
	"log/slog"
	"net/url"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/enginev1"
)

// EngineClient is the AbstractEngine adapter over a gRPC connection.
type EngineClient struct {
	conn *grpc.ClientConn
	svc  enginev1.NormalizationServiceClient
}

var _ domain.AbstractEngine = (*EngineClient)(nil)

// NewClient dials the engine at address. The settings form is a
// scheme-bearing URL (#3's schema); grpc-go does not register the http
// scheme — passing "http://host:port" through mangles the dns target — so
// dialTarget strips the scheme before grpc.NewClient (plan-review Finding
// 1). The endpoint carries no auth (loopback/compose-internal per #3).
func NewClient(address string) (*EngineClient, error) {
	target, err := dialTarget(address)
	if err != nil {
		return nil, err
	}
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &EngineClient{conn: conn, svc: enginev1.NewNormalizationServiceClient(conn)}, nil
}

func dialTarget(address string) (string, error) {
	if strings.HasPrefix(address, "http://") || strings.HasPrefix(address, "https://") {
		parsed, err := url.Parse(address)
		if err != nil || parsed.Host == "" {
			return "", &domain.ValidationError{Message: "rust_engine.address is not a valid URL"}
		}
		return parsed.Host, nil
	}
	// Bare host:port (and any other grpc-target form) passes through.
	return address, nil
}

// NormalizeJobs normalizes many raw jobs. ONE list-only operation (the wire
// contract is a single NormalizeJobs RPC): the single-job case is a
// one-element batch — callers pass []string{raw} and index [0] after a nil
// error (the engine returns exactly one job or an error for a one-element
// batch). The raw job crosses as a JSON-string field (decided); the engine
// owns the normalization rules — Go never duplicates them. Fail-fast/atomic
// is the engine's guarantee: on error the adapter returns NO partial results.
// On success the results align to the input order.
func (c *EngineClient) NormalizeJobs(ctx context.Context, rawJobJSONs []string) ([]domain.NormalizedJob, error) {
	slog.Debug("normalize_jobs", "count", len(rawJobJSONs))
	resp, err := c.svc.NormalizeJobs(ctx, &enginev1.NormalizeJobsRequest{RawJobJsons: rawJobJSONs})
	if err != nil {
		return nil, mapStatusError(err)
	}
	jobs := make([]domain.NormalizedJob, 0, len(resp.GetJobs()))
	for _, job := range resp.GetJobs() {
		jobs = append(jobs, toNormalizedJob(job))
	}
	return jobs, nil
}

// Close closes the underlying connection.
func (c *EngineClient) Close() error { return c.conn.Close() }

func toNormalizedJob(job *enginev1.NormalizedJob) domain.NormalizedJob {
	return domain.NormalizedJob{
		Company:           job.GetCompany(),
		Position:          job.GetPosition(),
		Location:          job.Location, // nil stays nil (proto3 presence)
		Salary:            job.Salary,
		RequiredKnowledge: job.GetRequiredKnowledge(),
		Technologies:      job.GetTechnologies(),
	}
}

// mapStatusError is the status→typed-error table (flagged builder decision;
// #5 refines the INTERNAL split when the engine's error contract gains
// structure). The engine's validation message is meaningful and sanitized by
// #1's contract; dial text and internal details never leak.
func mapStatusError(err error) error {
	st, _ := status.FromError(err)
	if st == nil {
		return &domain.UnexpectedError{}
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return &domain.ValidationError{Message: st.Message()}
	case codes.Unavailable:
		return &domain.ModelUnavailableError{Message: "the Rust engine is unreachable"}
	case codes.DeadlineExceeded:
		return &domain.ModelTimeoutError{Message: "the Rust engine did not respond in time"}
	default:
		// Internal, Unknown, Unimplemented, … — generic, never the raw text.
		return &domain.UnexpectedError{}
	}
}
