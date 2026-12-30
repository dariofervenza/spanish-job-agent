# Base Engine

The Rust `engine` crate foundation for the AI-native redesign: a resident gRPC server serving the `NormalizationService` (ONE list-only RPC, fail-fast/atomic; the single case is a one-element batch) over the seven-layer DDD scaffold, preserving Feature 1's job-normalization behavior exactly. Rust is stateless w.r.t. durable storage — an in-memory, transient `JobStore` sits behind a domain port; Go owns SQLite.

It does not use portals, credentials, a GUI, persistent storage, or email sending. The model client and the remaining engine services (extraction, scoring, research, drafting, proposals) land in later features beside normalization.

## Run

From this directory:

```sh
cd /home/dario/spanish-job-agent/engine
cargo run --quiet                                  # resident gRPC server
cargo run --quiet -- --health --config config.yaml # health/debug mode: prints ok
```

Arguments: `--config PATH` (default `config.yaml`), `--health`. There is no file-argument normalization mode — that Feature-1 interface is retired; the server is the only production interface. CLI-surface errors keep the Feature-1 convention: nonzero exit, empty stdout, stderr beginning `error:`.

Configuration: the engine binary loads and strictly validates the WHOLE `config.yaml` against the shared schema (feature #3 — both binaries enforce the same contract), then materializes only its owned runtime keys: `rust_engine.listen` (`host:port`, port 1–65535; the spec default `0.0.0.0:50051` materializes when the section is absent) and the shared `logging.level` (`debug`/`info`/`warn`/`error`, default `info`). A malformed or invalid file fails startup with a clear sanitized error naming the field path — never a secret value. At startup every mapped prompt file is also validated (fail-fast, spec #3 req 6). Logs go to **stderr** — stdout is reserved for CLI contract output (the health `ok` and the `error:` diagnostic convention), which is never logged. The Go orchestrator reads the same file and the same `logging.level`.

Build note: the `.proto` contract is compiled by `tonic-prost-build`, which requires `protoc` (3.15+). If `protoc` is not on `PATH`, set `PROTOC=/path/to/protoc` for cargo builds.

## Layout (the seven layers)

- `proto/normalization.proto` — the single source of truth for the Rust↔Go contract; the raw job crosses as a JSON-string field.
- `src/domain/` — pure, synchronous: the `Job` aggregate, `RawJob` + normalization rules, the `TaskType` capability registry (feature #3), the prompt-resolution policy + its value objects (`prompt`, `inference`, `reasoning`), typed `DomainError` (validation plus the four model-failure categories), and the ports (`RawJobParser`, `JobStorePort`, `PromptSource`). No I/O, no async runtime, no serialization.
- `src/infrastructure/` — the real adapters: JSON parser, mutex-guarded in-memory store, the file-backed prompt loader (`prompt_loader`, behind the `AbstractPromptSource` port), gRPC server runtime/bootstrap. All async lives here.
- `src/dto/` + `src/application/` — pure data contracts (commands/queries/events in, acks out) and the dispatcher (`handle_command` / `handle_event` / `handle_query`) with the normalization use case. Batch normalization is fail-fast/atomic: every job is parsed and normalized before any is stored, so one invalid job fails the whole call with no partial results or store writes.
- `src/api/` — transport-only tonic handlers and the error mapping: validation → `INVALID_ARGUMENT`; `model_unavailable` → `UNAVAILABLE`; `model_timeout` → `DEADLINE_EXCEEDED`; `invalid_model_output` / `model_refused` → `INTERNAL` (meaningful message); unexpected infrastructure error → `INTERNAL` (fixed generic message, never internals).
- `src/di/` — the ONLY composition root: settings → infrastructure adapters → domain ports → application dispatcher → api server.
- `src/settings/` — the strict whole-file `config.yaml` schema (feature #3's contract: one module per section under `orchestrator_params/`, the `env:` secret grammar in `secret`, the section-validation rules in `validation`) + the engine's typed settings (`EngineSettings`) + the loaders (`load_config`, `load_engine_settings`).
- The Rust prompt system (feature #3) is split by layer, not kept in one folder: the pure task→prompt→model resolution policy + value objects in `src/domain/prompt.rs` (with `inference` + `reasoning`), the file loader (fail-fast structural validation of every mapped `prompts/*.yaml`) in `src/infrastructure/prompt_loader.rs`, and the settings→domain wiring + `load_prompt_store` in `src/di/`. Infrastructure imports no settings type (the architecture scanner enforces it).

Import rules (enforced by `tests/architecture.rs`, which analyzes actual dependencies): `api` ↛ `infrastructure`; `application` ↛ `infrastructure` or `api`; `infrastructure` → `domain` and ↛ `settings`; `di` → everything; `domain` imports nothing outward. Style rule the scanner depends on: absolute `crate::<layer>::` paths for all in-crate imports.

## Normalization rules (preserved from Feature 1)

- The root must be a JSON object; unknown input fields are ignored.
- `company` and `position` are required non-empty strings after trimming surrounding whitespace.
- `location` and `salary` are optional. Missing or explicit `null` normalize to null; present values are trimmed.
- `required_knowledge` and `technologies` are optional string lists. Missing, `null`, or empty lists normalize to `[]`.
- List entries are trimmed and deduplicated case-insensitively; the first spelling and input order are preserved.
- No inference: locations are not geocoded, salaries are not currency-converted, missing values are not filled in.
- Malformed JSON, invalid field types, or missing/empty required fields are errors: the call returns a gRPC error status with a meaningful message and no normalized payload.

Worked example (must hold via gRPC exactly as it held via CLI): `samples/job.json` normalizes to

```json
{"company":"Example SL","position":"Backend Developer","location":"Vigo","salary":"30000-35000 EUR/year","required_knowledge":["Go","SQL"],"technologies":["Go","PostgreSQL"]}
```

The normalized record is also kept in the transient in-memory `JobStore` (Feature 1 parity); the store is lost on process exit and is observable only through the `di`-injected port in tests — the gRPC surface exposes no read endpoint.

## Test

```sh
cargo test
cargo test --test normalization   # Feature-1 parity through the new layers
cargo test --test grpc_contract   # contract + di-wired server tests
cargo test --test architecture    # layer-import dependency analysis
```

Expected: all tests pass. Production code contains no mocks or fake data; tests use local fakes and real temp files.

### Test layout convention

Tests are split by what they prove — Rust's two standard patterns, each where it earns its place:

- **Unit tests live in the implementation file** (a `#[cfg(test)] mod tests` at the bottom of e.g. `src/domain/job.rs` or an infrastructure adapter) — they test a module's own behavior, including private internals.
- **Integration tests live in `tests/`** — cargo compiles each file there as a *separate crate* linking `base_engine`, so they prove the crate works from outside: they enforce the `pub` surface (a `tests/` file fails to compile if something needed publicly isn't), cover cross-layer wiring (the di-wired gRPC contract tests span settings → di → infrastructure → api over a real socket), and run process-level checks (`tests/cli.rs` spawns the real binary; `tests/architecture.rs` scans the source tree as an outside observer).

Rule of thumb: **private behavior → impl file; public surface, cross-layer, or process-level → `tests/`.** (The Go orchestrator co-locates its tests beside the implementation instead — Go's idiom, where location carries no unit/integration meaning.)

## Format and lint

```sh
cargo fmt --check
cargo clippy --all-targets -- -D warnings -W clippy::pedantic
```

Expected: exit code 0 with no formatting or Clippy warnings. (`--all-targets` is required: plain `cargo clippy` lints only lib+bin and would silently skip every `tests/` file — a real warning class lived there once already.)

Generated-code note: the crate's only lint suppression is a module-scoped `#![allow(clippy::pedantic)]` on the `grpc` module in `src/lib.rs`, which wraps the prost/tonic codegen artifact (the artifact carries per-item `#[allow(clippy::all)]`, but `pedantic` is a separate group it cannot satisfy). No hand-written code uses any lint ignore.

## Rust documentation conventions

Following the scheduler Rust conventions:

- Start each Rust source module with a `//!` module header.
- Document public items with `///` Rustdoc comments, including public structs, functions, methods, and fields where useful.
- Use `//` for private implementation notes.
- Use full human-readable names rather than abbreviations.
- Keep documentation accurate when behavior changes.

## Ignored files

`engine/.gitignore` excludes Cargo's `/target/` build output, local `.env` and `.vscode/` state, and `*.rs.bk` editor backups. `Cargo.lock` is intentionally retained for reproducible binary builds; source, tests, samples, and this README are not ignored.
