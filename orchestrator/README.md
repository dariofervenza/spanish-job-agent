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

## Code generation (Ent entities)

The persistence layer (feature #6) is **Ent-native** (the owner's 2026-12-31
migration off GORM — see the spec's "Amendments" section). The schema
definitions under `ent/schema/` are the **source of truth** and are committed;
[entc](https://entgo.io) generates the entity packages into `ent/` — those
generated files are **gitignored** (same rule as the gRPC stubs: only
`ent/schema/` + `ent/generate.go` are committed). Regenerate after any schema
change:

```sh
sh scripts/gen-ent.sh              # or, from orchestrator/: go generate ./ent
sh scripts/clean-gen.sh            # removes the generated files again
```

The entc codegen is a module tool directive (`tool entgo.io/ent/cmd/entc` in
`go.mod`) — no separate plugin install; you need the Go toolchain and a warm
module cache (or network) on the first run. `scripts/test.sh` / `scripts/lint.sh`
run it in their generate group (set `GEN=0` to skip).

### Migrations

There is no versioned SQL runner anymore (owner amendment: no down-migrations).
Ent's runtime `Schema.Create` is **idempotent** and runs on every
`sqlite.Open` (the di composition root), so re-opening an existing database is
a no-op and nothing is ever deleted. For an explicit pre-deploy / operator
migrate step:

```sh
sh scripts/migrate.sh ../engine/config.yaml   # runs cmd/entmigrate
```

### Driver + invariants (CGO is mandatory)

The driver is `mattn/go-sqlite3` — Ent's first-party SQLite path — so **CGO is
mandatory** (`CGO_ENABLED=1`; a C toolchain is needed to build, and deployment
#24 needs gcc for cross-builds). This reverses #6's original no-CGO preference
(Ent has no first-party no-CGO SQLite path). The #6 invariants ride on the DSN
in `internal/infrastructure/sqlite/open.go`: `_fk=1` (FK enforcement),
`_txlock=immediate` (every transaction is a BEGIN IMMEDIATE — single-writer),
`_journal_mode=WAL`, `_busy_timeout=5000` (contention waits, never corrupts).

### Unit of work

Repositories enlist in a transaction through the unit of work — the owner's
pattern (`Begin` → `defer Close` → checked operations → explicit `Commit`):

```go
uow := sqlite.NewUnitOfWork(store)
uow.Begin(ctx)
defer func() { _ = uow.Close() }() // rolls back anything uncommitted
if err := uow.Companies().Upsert(ctx, c); err != nil {
    return err                     // early return → deferred Close rolls back
}
// ... more operations, checking each error ...
return uow.Commit()                // commit explicitly, once
```

A write before `Begin` is refused (`unit of work not begun`) — the unit owns
the boundary, there is no silent per-write autocommit. Standalone repositories
(the ports di injects) wrap each write in their own BEGIN IMMEDIATE
transaction. Upsert **coalesces** via SELECT-then-write inside the
transaction (not Ent's feature-flagged `sql/upsert`) — race-safe because every
Ent Tx is a BEGIN IMMEDIATE.

### Typed enums, not DB CHECKs

Owner amendment: the generated Go enums replace #6's DB CHECK constraints.
The repository mappers validate enum values against the generated value set
and reject an out-of-set value with the sanitized `domain.InvalidValueError`
(field path only — never the rejected value). The schema has no CHECK
constraints; optional FKs get `ON DELETE SET NULL` (required FKs:
`NO ACTION`) — never `ON DELETE CASCADE` (no-deletion retention).
