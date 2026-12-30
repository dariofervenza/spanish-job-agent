# orchestrator — Go job-agent

The Go orchestrator of the AI-native job-search assistant: the CLI + application
layer that drives the Rust `engine` (feature 1) over gRPC and, in later features,
the portals / storage / email capabilities. Seven-layer DDD under `internal/`
(`domain` / `application` / `dto` / `settings` / `di` / `infrastructure` /
`presentation`) with the entry point at `cmd/job-agent`.

## Run

From `orchestrator/`:

```sh
go run ./cmd/job-agent --config ../engine/config.yaml config   # prints: config valid
go test ./...
```

## Lint and test

Tests use [testify](https://github.com/stretchr/testify) (`require`/`assert`),
matching the scheduler-rs house style. The lint gate is golangci-lint with a
strict config (`.golangci.yml`: staticcheck + gocritic + revive + cyclop,
tests linted, generated `*_pb.go` excluded — the same policy as
scheduler-rs/data_backend):

```sh
golangci-lint run ./...   # strong lint; must report 0 issues
go test ./...             # tests
gofmt -l .                # formatting (empty = clean)
go vet ./...              # vet
```

All four must be clean before a change is considered done.

## Code generation (gRPC stubs)

The Go gRPC client/server stubs under `internal/infrastructure/enginev1/` are
**generated** from the shared contract `engine/proto/normalization.proto` (the
single source of truth, owned by the Rust engine side). They are **gitignored** —
never commit them; regenerate after any `.proto` change.

### Dependencies needed to generate

| Tool | Why | Install |
|---|---|---|
| `buf` | protobuf build tool; bundles its own protoc, so a **system protoc is NOT required** | `brew install bufbuild/buf/buf`, or GitHub releases |
| `protoc-gen-go` | emits the message structs | `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest` |
| `protoc-gen-go-grpc` | emits the service client/server stubs | `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest` |

The two plugins are Go programs: install them with the Go toolchain and make sure
`$(go env GOPATH)/bin` is on your `PATH`.

### Generate

Run from the **repo root** (the template's `out:` paths are repo-root-relative):

```sh
buf generate engine/proto --template engine/proto/buf.gen.yaml
```

Output lands in `orchestrator/internal/infrastructure/enginev1/`
(`normalization.pb.go`, `normalization_grpc.pb.go`).

**Run this before `go build` / `go test` on a fresh clone:** the generated files
are not in git, so a bare clone has no enginev1 package until you generate. The
`//go:generate` line inside the enginev1 package is a hint only — `go generate`
executes it from the package directory, where the repo-root-relative paths do not
resolve, so use the command above from the repo root.
