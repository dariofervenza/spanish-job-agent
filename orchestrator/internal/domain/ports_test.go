package domain

import "context"

type fakeEngine struct{}

func (fakeEngine) NormalizeJobs(context.Context, []string) ([]NormalizedJob, error) {
	return nil, nil
}

type fakeRepo struct{}

var (
	_ AbstractEngine          = fakeEngine{}
	_ AbstractPortalConnector = fakeRepo{}
	_ AbstractMailer          = fakeRepo{}
)
