package domain

import "context"

type fakeEngine struct{}

func (fakeEngine) NormalizeJobs(context.Context, []string) ([]NormalizedJob, error) {
	return nil, nil
}

type fakeRepo struct{}

var (
	_ AbstractEngine             = fakeEngine{}
	_ AbstractOfferRepository    = fakeRepo{}
	_ AbstractCompanyRepository  = fakeRepo{}
	_ AbstractDraftRepository    = fakeRepo{}
	_ AbstractOutreachRepository = fakeRepo{}
	_ AbstractWorkerStateStore   = fakeRepo{}
	_ AbstractPortalConnector    = fakeRepo{}
	_ AbstractMailer             = fakeRepo{}
	_ AbstractUnitOfWork         = fakeRepo{}
)
