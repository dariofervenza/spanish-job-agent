# SDD ledger — plan: docs/plans/5.model_client_strata.md

Run scope: Tasks 1–5 (owner directive 2026-12-31). Tasks 6–11 remain.
Executor: inline, no subagents (owner). No git commands (owner): worktree/
branch/commit steps and the git-dependent sdd scripts are skipped; all work
stays uncommitted on disk; the ledger is the record.

## Setup rulings

- Ruling: owner's "we use testify in tests" maps to the Go orchestrator; the
  Rust engine has no testify — house convention (#1/#3, plan, AGENTS.md) is
  std `assert!`/`assert_eq!`/`matches!` in `#[test]`/`#[tokio::test]`. Engine
  tests follow that. Cost if wrong: owner meant a Rust assertion crate — none
  exists in this repo; would be a plan deviation.
- Ruling: clippy gate = `cargo clippy --all-targets -- -D warnings -W
  clippy::pedantic` (AGENTS.md hard convention; --all-targets subsumes the
  plan's plain form and also covers tests/).
- Ruling: #1's `meaningful()` helper takes `&DomainError`; the plan's Task 1
  snippet passes by value — adapted to `&DomainError::RateLimited { .. }`.
  Test-equivalent.
- Ruling: Task 3 Step 0 probe — strata IS deployed/running at 127.0.0.1:8080
  (model id `qwen4-35b-a3b-ud-q4_k_xl`, alias `qwen4`, ctx 1,048,576,
  loaded). The probe runs BEFORE the encoder is finalized.
  **Probe results (2026-12-31, ran during the framework debate):**
  - `POST /v1/chat/completions` → 200. `POST /v1/responses` → 200 (genuine
    OpenAI Responses object). `POST /v1/completions` (legacy) → 404. `/health`
    → 200. So strata = chat/completions + responses + models + health.
  - qwen4 is a REASONING model: emits `message.reasoning_content` (non-OpenAI)
    + top-level `timings`; `content` empty when the reasoning eats the
    `max_tokens` budget (max_tokens:8 → content ""; :64 → content "ok",
    reasoning_tokens:20). usage carries `completion_tokens_details.
    reasoning_tokens`, `prompt_tokens_details.cached_tokens`, `service_tier`.
  - vLLM extras accepted top-level (200): `top_k`/`min_p`/`repetition_penalty`/
    `presence_penalty`/`temperature`/`top_p`; `max_completion_tokens` accepted;
    reasoning shapes `reasoning:{effort}`, `reasoning_effort`,
    `chat_template_kwargs` all → 200 (accepted; "honored" not confirmed —
    200 ≠ applied). `message.refusal` ABSENT (strata never sends it).
  - Feature-5 impact: the encoder/parse must tolerate `reasoning_content` +
    `timings` (ignore extras); `Completion.content` stays the answer; the
    refusal-detection test mirrors the OpenAI `message.refusal` shape even
    though strata won't emit it (defensive). Part 1 = reqwest CONFIRMED (owner,
    2026-12-31) — plan builder decision #1 stands unchanged.
- Deps: async-trait resolves to locked 0.1.95 (cargo cache present, offline
  OK). reqwest: plan assumes 0.12; local cache holds 0.13.5 — decide at
  Task 3 against registry availability (plan leaves the version a builder
  confirmation).

## Pre-flight (tasks 1–5 shared interfaces)

- T1→T3: `domain::model::*` + `ModelClientPort` consumed by
  `StrataModelClient`; names/types fixed in T1 Interfaces. No conflict.
- T2→T3..T5: `fake_strata` harness API (start/Handle/Resp/CapturedRequest/
  closed_url) consumed by the client suite; harness std-only, suite adds
  serde_json. No conflict.
- T3→T4: T4 replaces T3's provisional `Unexpected` mapping with the typed
  table — planned sequence, no hidden dependency.
- T4→T5: T5 grows the ctor (2→3 args) + updates T4's timeout test and the
  `client_at` helper — planned sequence.
- T1 declares `ModelClientPort::stream`; the adapter impl lands in T6 (out
  of scope) — T1's model_port test uses a local fake implementing both
  methods. No conflict within scope.
- Domain purity: new `src/domain/model.rs` imports nothing; `ports.rs` gets
  `#[async_trait::async_trait]` — `async_trait::` is NOT in the forbidden
  token list. OK.
- nothing_hardcoded: new src files are scanned — no `qwen4`/`{{` literals in
  model.rs / model_client.rs / strata_wire.rs (tests/ excluded). OK.
- infra↛settings rule: the client imports only domain + reqwest + serde_json. OK.

## Task records

- Task 1: complete (no git — uncommitted on disk). Domain port + value types
  landed: `src/domain/model.rs` (Message/MessageRole, ToolDefinition, ToolCall,
  ReasoningEffort, SamplingParams, CompletionRequest, Usage, Completion — pure,
  no serde/HTTP/runtime); `ModelClientPort` in `src/domain/ports.rs`
  (async-trait; `complete` + `stream`; stream callback `&mut (dyn FnMut(String)
  + Send)` — the `+ Send` is required for async-trait's Send-boxed future);
  `DomainError::RateLimited` + Display arm; the RateLimited→RESOURCE_EXHAUSTED
  arm in `src/api/error_mapping.rs`; `async-trait = "0.1"` in Cargo.toml.
  Tests: `tests/model_port.rs` (port shape — local RecordingFake behind
  `Arc<dyn ModelClientPort>`), `tests/error_mapping.rs` += rate_limited case.
  GATE: full `cargo test` green (all packages, 0 fail), fmt clean, clippy
  --all-targets -D warnings -W pedantic clean.
  Plan-snippet adaptations (ruled): Usage+ToolCall derive PartialEq (Completion's
  derive forces it); `meaningful()` takes `&DomainError`; `request.clone()` in the
  test (the snippet moved a non-Copy value); stream callback `+ Send`; the three
  pedantic lints fixed (unused `mut`, doc backticks, `assert_eq!(x, vec![])` per
  the `assert_is_empty` lint's canonical fix).
- Task 2: complete (no git). Fake OpenAI-compatible server harness
  (tests/support/fake_strata.rs, std-only) + smoke tests (tests/fake_strata.rs).
  API per plan: `start(Vec<Resp>) -> Handle{url,addr,captured,last}`;
  `Resp::json/status/sse` + `.delayed/.close_early`; `CapturedRequest{method,
  path,headers(lowercased),body}`; `closed_url()`. Queue serves in order, last
  repeats when drained; every response `Connection: close` (deterministic
  order); SSE framed chunked, no auto-`[DONE]`; no shutdown API (threads die
  with the process). GATE: `cargo test --test fake_strata` → 7 passed; fmt
  clean; clippy --all-targets -D warnings -W pedantic clean.
  Ruling (harness dead_code strategy): the shared harness is `#[path]`-included
  per test target, so unused-per-target pub items would trip dead_code. Repo
  convention bans `#[allow]` in hand-written code (verified: only generated
  grpc uses allow). A throwaway probe confirmed `pub mod fake_strata` (vs
  private `mod`) EXEMPTS the harness's pub items from dead_code (reachable via
  a pub module). Every test file includes it as `pub mod fake_strata;`.
  Side effect: pub-reachable harness items become doc-lint-visible → added
  `# Panics` to `Handle::captured` (uses `.expect`).
  Ruling: plan said 4 smoke tests; kept 7 (added url_is_the_v1_base_of_addr,
  delayed_response_is_served_intact, close_early_omits_the_chunked_terminator)
  — they verify the knobs Tasks 4/6 depend on (delayed→timeout, close_early→
  mid-stream drop). With pub mod exempting dead_code they are bonus coverage,
  not dead_code avoidance.
  Plan-snippet lints fixed: needless_pass_by_value (handler takes `&Arc`),
  match_same_arms (`Ok(0) | Err(_)`), if_not_else (serve branches inverted),
  same_name_method avoided (Handle fields base_url/addr_str/requests; Resp
  field `code`).
- Task 3: complete (no git). StrataModelClient + wire codec. Files:
  `src/infrastructure/strata_wire.rs` (pub(crate) codec: `encode_request`
  [only-set params via skip_serializing_if; tools parameters_json parsed at
  the wire edge → Validation on bad JSON; role/effort mapped by reference],
  `parse_completion` [shape-only per OQ-7; by-value destructuring; content
  default ""; tool_calls verbatim; unknown fields ignored]);
  `src/infrastructure/model_client.rs` (`StrataModelClient::new(endpoint,
  timeout)` [http(s) scheme validation], `complete`→`run_complete` [POST
  {endpoint}/chat/completions; PROVISIONAL Unexpected mapping — Task 4
  replaces]); Cargo.toml += reqwest 0.13 (default native-tls — openssl 3.5.5
  present; json feature); infrastructure/mod.rs += the two modules.
  Tests: tests/model_client.rs (3). GATE: full `cargo test` 18/18 suites ok
  0 fail, fmt clean, clippy --all-targets -D warnings -W pedantic clean.
  Rulings: reqwest 0.13 not the plan's assumed 0.12 (cached + current; plan
  delegates the version; 0.13 renamed rustls-tls→rustls anyway; native-tls
  default since openssl present, rustls stays the docker fallback).
  `error_summary` + `WireMessageOut.refusal` deferred to Task 4 (first use —
  avoids per-target dead_code). Compile fixes: parse_completion destructures
  by value; role_wire/effort_wire take `&`. Clippy fixes: dropped redundant
  bare `#[must_use]` from new; WireUsage fields → prompt/completion/total
  with serde rename (struct_field_names — private struct; pub domain Usage
  exempt); doc "OpenAI"→"OpenAI-compatible" (doc_markdown).
- Task 4: complete (no git). Typed error mapping. `model_client.rs`:
  `map_transport` (is_timeout → ModelTimeout "model request timed out", else
  ModelUnavailable "model endpoint unreachable"), `map_status` (429 →
  RateLimited, 5xx → ModelUnavailable, other non-2xx → InvalidModelOutput;
  each appends `error_summary` when present); `run_complete` maps transport +
  status. `strata_wire.rs`: `error_summary` (OpenAI `{"error":{type,code,
  message}}` → "type: message", 200-char truncated, sanitized), `refusal_of`
  + a `refusal` field on WireMessageOut, and `parse_completion` checks
  refusal → ModelRefused {"model refused: {text}"}. Tests: += 8 (5xx,
  connection_refused, timeout, malformed, missing_required, refusal, 429,
  other_4xx) + `assert_meaningful_and_clean` helper. GATE: 11/11 model_client
  pass, fmt clean, clippy --all-targets clean.
  Rulings: helper `assert!(!text.is_empty())` → `assert_ne!(text, "")`
  (assert_is_empty lint, same adaptation as Task 1). error_summary + refusal
  landed here (first use — Task 3 deferred them to avoid dead_code). The
  malformed/missing-choices tests already passed in Task 3 (parse_completion
  maps shape failures → InvalidModelOutput); the 6 typed-mapping tests were
  the RED.
- Task 5: complete (no git). Bounded retries on 429/5xx (OQ-4).
  `model_client.rs`: `retry_base` field + `new(endpoint, timeout, retry_base)`;
  `run_complete` is now a bounded attempt loop (MAX_RETRIES=2 → at most 3
  attempts, backoff `retry_base * 2^attempt` 0-based, no jitter); `send_attempt`
  classifies a failure `AttemptFailure::{Retryable, Fatal}` — only a 429/5xx
  STATUS is retryable (`is_retryable_status`); transport/timeout/other-4xx/
  parse/refusal are Fatal (never retried); an `encode_request` failure (caller
  bug) fails fast outside the loop. A retried call that ultimately fails raises
  the SAME typed error (the last attempt's). Unary path only (streaming retries
  is Task 6 — out of scope). Tests: += 3 (transient_503_then_200_succeeds,
  retries_are_bounded_and_end_typed [3 captured], timeouts_are_not_retried
  [1 captured]); `client_at` + Task 4's timeout test updated to the 3-arg ctor.
  GATE: model_client 14/14, full suite 18/18 ok 0 fail, fmt clean, clippy
  --all-targets -D warnings -W pedantic clean.
- Post-Task-5 AUDIT FIX (owner-directed, before Task 6): the owner's
  duplication audit caught that Task 1's `domain/model.rs` redefined two
  types #3 had ALREADY placed in the domain layer. (1) `SamplingParams` was
  an exact duplicate of `domain/inference.rs::SamplingParams` (same six
  fields; inference's is the canonical Copy+PartialEq "resolved request's
  effective values", used by ResolvedPrompt/ModelSettings/TaskOverride).
  (2) `ReasoningEffort` (enum Low/Medium/High) name-collided with
  `domain/reasoning.rs::trait ReasoningEffort`, was semantically WRONG
  (qwen4 serves low/high/**xhigh** — no medium; the enum had Medium, lacked
  XHigh), and was redundant (#3 models reasoning as
  `inference::ReasoningSetting{effort:String}`, a validated wire spelling).
  Root cause: the plan assumed #3 would put these in a separate
  `prompts::types` layer (justifying a domain "mirror"); #3 actually landed
  them in domain/inference.rs + domain/reasoning.rs (same layer), and
  ResolvedPrompt (domain/prompt.rs — "the resolved request a later model
  client (#5) sends") already uses them. FIX: deleted both types from
  model.rs; `CompletionRequest` now uses `inference::SamplingParams` +
  `Option<inference::ReasoningSetting>`; strata_wire dropped `effort_wire`
  (sends `r.effort` — the validated string — directly); test retyped
  (`ReasoningSetting{effort:"medium"}`). Makes the planned
  ResolvedPrompt→CompletionRequest mapping (BD#4) a true field copy.
  GATE: full cargo test 18/18 ok 0 fail, fmt clean, clippy --all-targets
  clean. (The other 7 model.rs types — MessageRole/Message/ToolDefinition/
  ToolCall/CompletionRequest/Usage/Completion — audited clean, no dupes.)
- Owner directive (2026-12-31, mid-T6): MODULE SPLIT — `domain/model.rs` split
  into `domain/messages.rs` (MessageRole/Message/ToolDefinition/ToolCall) +
  `domain/completions.rs` (CompletionRequest/Usage/Completion); 6 consumers +
  mod.rs rewired; model.rs deleted. Verified green.
- Owner amendments (2026-12-31, after the strata probe): (1) CAPTURE
  `reasoning_content` into `Completion` — strata emits the chain-of-thought as
  a separate non-OpenAI field (probe: streaming `delta.reasoning_content`
  BEFORE `delta.content`; non-streaming `message.reasoning_content`;
  `usage.completion_tokens_details.reasoning_tokens` counts it; reasoning
  eats the `max_tokens` budget). (2) `enable_thinking` PASSTHROUGH —
  `CompletionRequest.enable_thinking: Option<bool>` → wire
  `chat_template_kwargs.enable_thinking` (probe: `false` → no reasoning,
  reasoning_tokens 0, direct answer). Probe also confirmed qwen4's effort
  vocabulary is low/high/xhigh (= `domain/reasoning.rs::Qwen4ReasoningEffort`,
  no medium) — validating the dedup. Spec #5 contract AMENDED (Input
  +enable_thinking; Output +reasoning_content; dated inline notes).
- Task 6: complete (no git). SSE streaming + `impl ModelClientPort` + per-index
  tool-call assembly. strata_wire: chunk DTOs (WireDelta carries content +
  tool_calls + reasoning_content) + `parse_chunk` + `StreamAccumulator`
  (pub(crate); `absorb(&str) -> Result<Option<String>>` returns the content
  fragment for on_delta, accumulates content/reasoning_content/per-index
  tool_calls/finish_reason/usage; `into_completion`) + `stream_options.
  include_usage` when streaming. model_client: `run_stream` (bytes_stream +
  tokio_stream::StreamExt; split `\n\n`; `data:` payload; `[DONE]`→done; else
  absorb+on_delta(content only); clean EOF w/o [DONE] → InvalidModelOutput;
  mid-stream transport → map_transport; non-2xx → map_status, NO retry) +
  `#[async_trait] impl ModelClientPort`. reqwest += "stream" feature
  (bytes_stream is gated). +5 streaming tests + streamed_reasoning_content.
- Task 7: complete (no git). Tool-calling passthrough (acceptance 3) — tests
  only: tools_are_carried_on_the_wire, response_tool_calls_surface_verbatim
  (arguments VERBATIM). Passed immediately (parity task; encoder/parser from
  T3). ToolDefinition import → domain::messages (split).
- Task 8: complete (no git). api_key point-of-use `env:` resolution. Ctor grows
  to `new(endpoint, api_key_env: Option<&str>, timeout, retry_base)`.
  Construction: Some(NAME) must resolve non-empty else Validation naming
  `model.api_key` (never value/NAME). `auth_header()` resolves per request
  (never cached) → `.header(AUTHORIZATION, "Bearer {v}")` on both paths;
  request-time lookup failure → Unexpected. Manual Debug (redacts the env
  NAME; references all fields for missing_fields_in_debug). +4 tests (bearer
  at point-of-use, no header when None, sentinel never in errors/Debug,
  fail-fast construction sanitized). client_at + timeout tests → 4-arg.
- Task 9: complete (no git). No client-side ceilings (acceptance 7) — tests
  only: multi_megabyte_payload_reaches_the_server_intact (~2.8MB untruncated),
  max_tokens_50000_is_forwarded_unclamped. Passed immediately (no ceilings).
- Task 10: complete (no git). di wiring — the ONLY construction site.
  `DEFAULT_MODEL_TIMEOUT`=600s + `DEFAULT_RETRY_BACKOFF`=1s;
  `ComposedEngine.model_client: Arc<dyn ModelClientPort>`;
  `build(&ModelSection) -> Result<ComposedEngine, DomainError>` translates
  SecretRef (Unset→None; Env(name)→Some) + constructs the client. main.rs:
  `di::build(&config.model)` fail-fast BEFORE health (validates model config
  in both modes); `serve(engine)`. grpc_contract `started()` →
  `build(&test_model_section()).unwrap()` (port 9, never dialed). +2 di tests
  (client reaches the fake via the Arc<dyn> port; fail-fast on invalid
  endpoint/unset env — `let Err(..) else` to dodge ComposedEngine:Debug).
- Task 11: complete (no git). Acceptance gate + layer-purity proof. Scanner
  coverage proven NON-vacuous: injected `use reqwest::Client;` into
  domain/completions.rs → `cargo test --test architecture` FAILED ("must not
  contain reqwest::") → removed → PASS. FULL GATE: cargo test 18/18 suites ok
  (model_client 34), fmt clean, clippy --all-targets -D warnings -W pedantic
  clean, health smoke `ok`.
- **FEATURE 5 COMPLETE** (tasks 1–11 + owner amendments + module split + spec
  amendment). The model client is unary+streaming, typed-error-mapped,
  bounded-retry, point-of-use-auth, tool-passthrough, ceiling-free, and
  di-wired — but NO capability consumes it yet (#7+ land later), and it is not
  exercised against a live strata in the suite (fake-only, per repo rule).