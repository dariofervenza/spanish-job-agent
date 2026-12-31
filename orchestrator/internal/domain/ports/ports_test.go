package ports

import (
	"context"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/jobs"
)

type fakeEngine struct{}

func (fakeEngine) NormalizeJobs(context.Context, []string) ([]jobs.NormalizedJob, error) {
	return nil, nil
}

type fakeRepo struct{}

type stubCvExtractor struct {
	text string
	err  error
}

func (s *stubCvExtractor) Extract(_ context.Context, _ string) (string, error) {
	return s.text, s.err
}

var (
	_ AbstractEngine          = fakeEngine{}
	_ AbstractPortalConnector = fakeRepo{}
	_ AbstractMailer          = fakeRepo{}
	_ AbstractCvTextExtractor = (*stubCvExtractor)(nil)
)
