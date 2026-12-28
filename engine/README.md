# Base Engine

`base-engine` is a Rust 2021 local JSON normalization CLI. It reads exactly one job-posting JSON file, validates and normalizes it, keeps the normalized record in an in-memory `JobStore`, and prints one compact JSON object followed by a newline.

It does not use a network, portals, credentials, a GUI, persistent storage, a Go orchestrator, or email sending.

## Layout

- `src/lib.rs`: `Job`, `normalize_json`, and `JobStore`.
- `src/main.rs`: argument/file handling, error reporting, and stdout.
- `samples/job.json`: the worked example.
- `tests/`: library tests, real-binary CLI tests, and error fixtures.

## Run

From this directory:

```sh
cd /home/dario/spanish-job-agent/engine
cargo run --quiet -- samples/job.json
```

Expected exit code: `0`. Expected stderr: empty. Expected stdout, followed by a newline:

```json
{"company":"Example SL","position":"Backend Developer","location":"Vigo","salary":"30000-35000 EUR/year","required_knowledge":["Go","SQL"],"technologies":["Go","PostgreSQL"]}
```

Exactly one JSON file argument is required. On an argument, read, parse, validation, or serialization error, the command exits nonzero, writes no normalized stdout, and writes a nonempty message beginning with `error:` to stderr.

For example:

```sh
cargo run --quiet -- tests/fixtures/malformed.json
cargo run --quiet -- tests/fixtures/missing_required.json
cargo run --quiet -- tests/fixtures/invalid_type.json
cargo run --quiet -- tests/fixtures/non_object.json
```

Each of these error cases exits nonzero with empty stdout and an `error:` diagnostic on stderr. Exact serde error wording is not part of the CLI contract.

## Input and normalization rules

- The root must be a JSON object; unknown input fields are ignored.
- `company` and `position` are required non-empty strings after trimming surrounding whitespace.
- `location` and `salary` are optional. Missing or explicit `null` values serialize as JSON `null`; present values are trimmed.
- `required_knowledge` and `technologies` are optional string lists. Missing, `null`, or empty lists normalize to `[]`.
- List entries are trimmed and deduplicated case-insensitively. The first spelling and input order are preserved.
- Missing values are not inferred; locations are not geocoded and salaries are not currency-converted.

## Test

```sh
cargo test
cargo test --test normalization
cargo test --test cli
cargo test sample_normalization
```

The suite covers the worked example, optional/null values, list normalization, unknown fields, invalid input, the in-memory store, and real CLI exit/stdout/stderr behavior. Expected result: all tests pass.

## Format and lint

These are non-mutating checks:

```sh
cargo fmt --check
cargo clippy -- -D warnings -W clippy::pedantic
```

Expected result: exit code `0` with no formatting or Clippy warnings. Use `cargo fmt` only when you intentionally want to apply formatting.

## Rust documentation conventions

Following the scheduler Rust conventions:

- Start each Rust source module with a `//!` module header.
- Document public items with `///` Rustdoc comments, including public structs, functions, methods, and fields where useful.
- Use `//` for private implementation notes.
- Use full human-readable names rather than abbreviations.
- Keep documentation accurate when behavior changes.

## Ignored files

`engine/.gitignore` excludes Cargo's `/target/` build output, local `.env` and `.vscode/` state, and `*.rs.bk` editor backups. `Cargo.lock` is intentionally retained for reproducible binary builds; source, tests, samples, and this README are not ignored.
