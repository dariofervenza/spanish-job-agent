# AGENTS.md

Personal job-search assistant, built feature-by-feature from numbered specs.
Two binaries, one seven-layer DDD shape each:

- `engine/` — Rust gRPC server (crate `base-engine`). Stateless brain; never reads user files, never persists, never sends.
- `orchestrator/` — Go CLI `job-agent` (module `github.com/dariofervenza/spanish-job-agent/orchestrator`). Owns storage, portals, email.

Features #1–#6 are implemented (engine + orchestrator foundation, config/prompts, profile/CV, strata model client, Ent storage); #7+ are not. The CLI routes `daemon/review/send/ingest/track` to typed deferred errors until their features land. Spec #25 (agentic exploration) is proposal-only — no plan yet. Per-feature implementation ledgers: `.superpowers/sdd/<feature>/progress.md`.

## Before implementing a feature

- `docs/specs/N.name.md` is the authoritative contract; `docs/plans/N.name.md` is its TDD guide; `docs/reviews/` holds the QA of both. Specs win over plans on conflict. `docs/specs/6.storage.examples.md` mirrors the Ent schema — update it when `ent/schema/` changes.
- `docs/HANDOFF.md` is the master handoff: §3 lists the safety invariants every feature must preserve (only #21 sends, AI text never sent as-is, discretion fail-closed, no evasion, secrets point-of-use, one unit-of-work per multi-write use case), §4 lists cross-plan reconciliations that break builds if ignored. Its "current state" prose predates implementation (claims only the flat Feature-1 normalizer exists, nothing committed) — §3/§4 are the living parts.
- `docs/logging.md` is the house logging standard (stderr only, level table, no secrets).

## Commands

```sh
sh scripts/gen.sh       # generate Go gRPC stubs — REQUIRED before any go build/test/lint (see below)
sh scripts/gen-ent.sh   # generate Ent entities — same requirement
sh scripts/lint.sh      # all lint gates: both gens + Go (golangci-lint, gofmt -l, go vet) + Rust (fmt --check, clippy)
sh scripts/test.sh      # both gens + go test -count=1 ./... + cargo test
sh scripts/fmt.sh       # apply gofmt -w + cargo fmt
sh scripts/migrate.sh ../engine/config.yaml # explicit Ent migrate (idempotent operator/pre-deploy step)
sh scripts/clean-gen.sh # remove generated Go code (safe — gitignored, the gens rewrite them)
```

Per-language, run from the component directory:

```sh
# orchestrator/
go test ./...                                  # single test: go test ./internal/domain/ -run TestName
golangci-lint run ./... && gofmt -l . && go vet ./...

# engine/
cargo test                                     # single suite: cargo test --test normalization
cargo fmt --check
cargo clippy --all-targets -- -D warnings -W clippy::pedantic   # --all-targets is mandatory; plain clippy skips tests/
```

Rust CLI check: `cd engine && cargo run --quiet -- --health --config config.yaml` prints `ok`.
Go smoke: `cd orchestrator && go run ./cmd/job-agent --config ../engine/config.yaml config` prints `config valid`.

## Generated code (the top gotcha)

- `engine/proto/normalization.proto` is the single source of truth for the Rust↔Go contract. Change it only by reconciling both sides.
- Rust stubs compile at build time via `build.rs` (needs `protoc` 3.15+ on PATH, or set `PROTOC=/path/to/protoc`). Nothing generated is committed.
- TWO gitignored Go artifacts must exist before any `go build`/`test`/`lint`: the gRPC stubs in `orchestrator/internal/infrastructure/enginev1/` (`*.pb.go`) and the Ent entities in `orchestrator/ent/` (everything except the committed `ent/schema/` + `ent/generate.go`). A fresh clone cannot build until `sh scripts/gen.sh` + `sh scripts/gen-ent.sh` have run (from the **repo root** — the proto `//go:generate` hint does not work, repo-root-relative paths; Ent gen also works via `cd orchestrator && go generate ./ent`).
- Proto gen needs `buf`, `protoc-gen-go`, `protoc-gen-go-grpc` on PATH (install commands in `orchestrator/README.md`). Ent gen needs no plugins — `entc` is a `tool` directive in `go.mod`. `lint.sh`/`test.sh` run both gens; set `GEN=0` only if buf/plugins are unavailable.

## Hard conventions (enforced by tests, not just style)

- Seven layers in both binaries (`domain`/`dto`/`application`/`infrastructure`/`di`/`presentation`|`api`/`settings`). `di` is the ONLY composition root. Layer-import rules are enforced by architecture tests: `engine/tests/architecture.rs` and `orchestrator/internal/architecture/architecture_test.go`. Consequence: in-crate Rust imports must use absolute `crate::<layer>::` paths (the scanner depends on it); Go test fakes must live in layer-legal packages.
- Domain is pure and synchronous in both; async (Rust) lives only in `infrastructure`; no logging in pure domain code.
- Test placement differs by language on purpose: Rust puts unit tests in the impl file and integration tests in `tests/`; Go co-locates tests beside the implementation (testify `require`/`assert`).
- Multi-write use cases run in ONE unit of work (HANDOFF §3.13): inside a begun unit use ONLY `uow.X()` repositories (they never commit on their own); di-injected standalone repos commit per write. Sketch in `orchestrator/README.md`; semantics pinned by `internal/infrastructure/sqlite/uow_test.go`.
- stdout is CLI-contract output only (`ok`, `config valid`, JSON listings); logs go to stderr only; CLI errors are one line `error: …` on stderr + exit 1. Never log contract output, never log to stdout.
- No mocks or fake data in production code; no live network/model calls in the automated suite (fakes, temp SQLite, local fake servers).
- Rust docs: `//!` module header on every module, `///` on public items.

## Config and data

- Both binaries read the same `engine/config.yaml` (Go via `--config ../engine/config.yaml`). Sections are owned per binary — `rust_engine.listen` (Rust binds) and `rust_engine.address` (Go dials) describe the same server from two sides; keep them in sync. No key is loaded by both binaries.
- `developer_data/developer_profile.yaml` is a person-owned template; `developer_data/resume.docx` and `developer_data/.env` are gitignored real-person data — never commit or log their contents.
- Storage is Ent-native on `mattn/go-sqlite3` (owner amendment 2026-12-31, off GORM): **CGO is mandatory** (`CGO_ENABLED=1` + a C toolchain). No down-migrations — `Schema.Create` is idempotent on every Open, nothing is ever deleted. Schema rules (typed Go enums replace DB CHECKs; never `ON DELETE CASCADE`) are detailed in `orchestrator/README.md`.

## Diagrams

`docs/diagrams/` holds mermaid sources + rendered PNGs; re-render with `docs/diagrams/render.cjs` (Playwright).