package enginegrpc

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/enginev1"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/settings"
)

type fakeEngineServer struct {
	enginev1.UnimplementedNormalizationServiceServer
	mu   sync.Mutex
	raws []string
	fail *status.Status
	n    int
}

func cannedJob(i int) *enginev1.NormalizedJob {
	loc := "Vigo"
	return &enginev1.NormalizedJob{
		Company:           fmt.Sprintf("job-%d", i),
		Position:          "Backend Developer",
		Location:          &loc,
		RequiredKnowledge: []string{"Go"},
	}
}

func (f *fakeEngineServer) NormalizeJobs(_ context.Context, in *enginev1.NormalizeJobsRequest) (*enginev1.NormalizeJobsResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raws := in.GetRawJobJsons()
	f.raws = append(f.raws, raws...)
	if f.fail != nil {
		return nil, f.fail.Err()
	}
	jobs := make([]*enginev1.NormalizedJob, 0, len(raws))
	for range raws {
		jobs = append(jobs, cannedJob(f.n))
		f.n++
	}
	return &enginev1.NormalizeJobsResponse{Jobs: jobs}, nil
}

func startFake(t *testing.T) (fake *fakeEngineServer, address string) {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0") // loopback only: no live network
	require.NoError(t, err)
	fake = &fakeEngineServer{}
	srv := grpc.NewServer() // plaintext: the endpoint carries no auth (#3's security note)
	enginev1.RegisterNormalizationServiceServer(srv, fake)
	go func() { _ = srv.Serve(lis) }() // Serve only errors on shutdown; the loop is fire-and-forget
	t.Cleanup(srv.Stop)
	address = lis.Addr().String()
	return
}

func newTestClient(t *testing.T, address string) *EngineClient {
	t.Helper()
	client, err := NewClient(address)
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	return client
}

// TestOneElementBatchCrossesTheRawJSONUnchanged covers the single-job case
// through the ONE list-only operation: a one-element batch carries the raw
// job unchanged and yields exactly one normalized job.
func TestOneElementBatchCrossesTheRawJSONUnchanged(t *testing.T) {
	fake, address := startFake(t)
	client := newTestClient(t, address)
	raw := `{"company":" Example SL ","position":"Backend Developer"}`
	jobs, err := client.NormalizeJobs(context.Background(), []string{raw})
	require.NoError(t, err)
	require.Len(t, fake.raws, 1)
	assert.Equal(t, raw, fake.raws[0], "the raw job must cross unchanged as a JSON string")
	require.Len(t, jobs, 1)
	job := jobs[0]
	assert.Equal(t, "job-0", job.Company)
	assert.Equal(t, "Backend Developer", job.Position)
	require.NotNil(t, job.Location)
	assert.Equal(t, "Vigo", *job.Location)
	require.Len(t, job.RequiredKnowledge, 1)
	assert.Equal(t, "Go", job.RequiredKnowledge[0])
}

func TestNormalizeJobsAlignsToInputOrder(t *testing.T) {
	_, address := startFake(t)
	client := newTestClient(t, address)
	jobs, err := client.NormalizeJobs(context.Background(), []string{`{"company":"A"}`, `{"company":"B"}`, `{"company":"C"}`})
	require.NoError(t, err)
	for i, job := range jobs {
		assert.Equal(t, fmt.Sprintf("job-%d", i), job.Company, "jobs[%d] order not preserved", i)
	}
}

func TestNormalizeJobsIsFailFastAtomic(t *testing.T) {
	fake, address := startFake(t)
	fake.fail = status.New(codes.InvalidArgument, "company must not be empty")
	client := newTestClient(t, address)
	jobs, err := client.NormalizeJobs(context.Background(), []string{`{"company":"A"}`, "{ not json"})
	var ve *domain.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Equal(t, "company must not be empty", ve.Message, "want the engine's validation message")
	assert.Nil(t, jobs, "a failed batch must return no partial results")
}

func TestUnavailableAndDeadlineExceededMapToTypedModelErrors(t *testing.T) {
	fake, address := startFake(t)
	client := newTestClient(t, address)
	fake.fail = status.New(codes.Unavailable, "strata down")
	_, err := client.NormalizeJobs(context.Background(), []string{"{}"})
	var unavailable *domain.ModelUnavailableError
	require.ErrorAs(t, err, &unavailable)
	assert.Equal(t, "the Rust engine is unreachable", unavailable.Message)

	fake.fail = status.New(codes.DeadlineExceeded, "deadline exceeded")
	_, err = client.NormalizeJobs(context.Background(), []string{"{}"})
	var timeout *domain.ModelTimeoutError
	require.ErrorAs(t, err, &timeout)
	assert.Equal(t, "the Rust engine did not respond in time", timeout.Message)
}

func TestInternalMapsToGenericUnexpected(t *testing.T) {
	fake, address := startFake(t)
	client := newTestClient(t, address)
	fake.fail = status.New(codes.Internal, "model output unparseable at /home/owner/secret key=hunter2")
	_, err := client.NormalizeJobs(context.Background(), []string{"{}"})
	var unexpected *domain.UnexpectedError
	require.ErrorAs(t, err, &unexpected)
	assert.Equal(t, domain.UnexpectedMessage, err.Error())
	for _, leak := range []string{"hunter2", "/home/owner", "unparseable"} {
		assert.NotContains(t, err.Error(), leak, "unexpected error must not leak internals")
	}
}

func TestUnreachableEngineMapsToModelUnavailable(t *testing.T) {
	client := newTestClient(t, "127.0.0.1:1") // nothing listening
	_, err := client.NormalizeJobs(context.Background(), []string{"{}"})
	var unavailable *domain.ModelUnavailableError
	require.ErrorAs(t, err, &unavailable)
}

// TestClientBuiltFromSettingsRoundTrips covers acceptance criterion 2's
// "started from settings" clause: the dial address comes from a config.yaml,
// exactly the way di.Compose feeds it in Task 6. The config carries the
// production scheme-bearing URL form (#3's schema); the adapter strips the
// scheme before dialing.
func TestClientBuiltFromSettingsRoundTrips(t *testing.T) {
	_, address := startFake(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	body := "rust_engine:\n  address: \"http://" + address + "\"\n"
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	s, err := settings.Load(path)
	require.NoError(t, err)
	client := newTestClient(t, s.RustEngine.Address)
	jobs, err := client.NormalizeJobs(context.Background(), []string{`{"company":"A"}`, `{"company":"B"}`})
	require.NoError(t, err)
	assert.Len(t, jobs, 2)
}
