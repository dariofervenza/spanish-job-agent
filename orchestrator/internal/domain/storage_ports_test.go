package domain

import (
	"reflect"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestPortsExposeExactlyTheSpecifiedSurface pins the eight port shapes and —
// via the absence of any "Delete"/"Remove" method — the no-deletion retention
// rule (#6 spec: there is no deletion policy in this feature).
func TestPortsExposeExactlyTheSpecifiedSurface(t *testing.T) {
	cases := []struct {
		port    any
		methods []string
	}{
		{(*AbstractCompanyRepository)(nil), []string{"GetByID", "List", "Upsert"}},
		{(*AbstractOfferRepository)(nil), []string{"GetByID", "ListByCompany", "ListByStatus", "Upsert"}},
		{(*AbstractDraftRepository)(nil), []string{"Create", "GetByID", "ListByStatus", "Update"}},
		{(*AbstractOutreachRepository)(nil), []string{"GetByID", "ListByCompany", "ListByStatus", "Upsert"}},
		{(*AbstractResearchRunRepository)(nil), []string{"Complete", "Fail", "GetByID", "List", "RecoverStale", "Start"}},
		{(*AbstractWorkerStateRepository)(nil), []string{"Get", "Save"}},
		{(*AbstractProfileCVRefRepository)(nil), []string{"List", "Upsert"}},
		{(*AbstractActionProposalRepository)(nil), []string{"Create", "ListByRun"}},
		{(*AbstractUnitOfWork)(nil), []string{
			"Begin", "Close", "Commit", "Companies", "Offers", "Drafts",
			"Outreach", "Runs", "WorkerState", "CVRefs", "Proposals",
		}},
	}
	for _, c := range cases {
		typ := reflect.TypeOf(c.port).Elem()
		got := make([]string, 0, typ.NumMethod())
		for i := 0; i < typ.NumMethod(); i++ {
			got = append(got, typ.Method(i).Name)
		}
		sort.Strings(got)
		want := append([]string(nil), c.methods...)
		sort.Strings(want)
		assert.Equal(t, want, got, "%s methods", typ.Name())
	}
}
