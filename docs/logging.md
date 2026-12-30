# Logging convention (house standard)

Every feature logs what it does, at the level the situation deserves — enough to
debug a running system from the log alone, without noisy trivia. This is the
reference every plan's "Meaningful logging" section and every implementer uses.

## Tools and channel

- **Go (`orchestrator/`):** `log/slog` (stdlib). The handler is installed once by
  `di.setupLogging` from `logging.level`; components call `slog.Debug/Info/Warn/Error`.
- **Rust (`engine/`):** `log` crate + `fern` backend, installed by `main.rs`
  (`init_logging`); components call `log::debug!/info!/warn!/error!`.
- **Channel: stderr only.** stdout is reserved for command *results* (the CLI
  contract: `config valid`, `ok`, JSON listings) and is never a log stream. The
  `error:` one-line diagnostics stay direct writes. Logs never replace contract
  output, and contract output is never logged.

## Levels — what belongs at each

| Level | Use for | Examples |
|---|---|---|
| `debug` | Per-request / per-item detail and internal state useful only when diagnosing. Off by default. | inbound batch size, dial target, routed subcommand, parsed-salary values |
| `info` | Lifecycle milestones and outcomes a operator would want in a healthy run. | server listening / drained, settings loaded, daemon cycle started/finished, N offers stored |
| `warn` | Recoverable or degraded situations the system handled but a human should see. | retry scheduled, rate-limit wait, unknown-salary flagged (kept, not discarded), connector backoff |
| `error` | Unexpected failures and operations that failed. | internal error, send failed, connector halt, migration failure |

Rules of thumb: a passing hot loop logs **nothing** at info; one lifecycle line per
milestone, not per step; `debug` carries the per-item detail that would drown info.

## Hard rules

1. **Never log secrets or sensitive text.** No credentials, no `env:` resolved
   values, no CV / profile / raw-personal text, no secret config values.
   Operational identifiers (counts, targets, statuses, ids) are fine.
2. **Track errors and unexpected situations.** Every failure path logs at
   `warn`/`error` with enough sanitized context to debug (what failed, where,
   the error class) — never the raw secret or an internal stack dump in a
   user-facing message.
3. **Log at the edges, keep the core pure.** Logging lives in entry points,
   infrastructure adapters, and transport (Go: `di`, `infrastructure`,
   `presentation`, `cmd`; Rust: `main`, `api`, `infrastructure`). Pure domain
   logic stays free of logging (Go domain is stdlib-pure; Rust domain is pure).
   A port implementation or its caller logs, not the aggregate.
4. **Not silly.** No per-line trivia, no "entering function X", no logging of
   values already in the return value. If a log line would be noise on a green
   run at info level, it belongs at debug or not at all.

## Per-feature expectation

Each feature plan carries a **"Meaningful logging"** section that lists, for that
feature: which milestones log at `info`, which conditions log at `warn`/`error`,
and what per-item detail sits at `debug` — following the table above. Implementers
match that section; reviewers check it exists and is sane.
