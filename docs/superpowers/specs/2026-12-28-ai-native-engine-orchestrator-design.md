# AI-Native Job Agent — Consolidated Design

> **Date:** 2026-12-28
> **Status:** proposed design for approval.
> **Supersedes:** `docs/specs/0–15` and `docs/plans/1–14` (marked superseded, not deleted, once the new specs land). The old docs were AI-proposed from a loose prompt; this design is grounded and confirmed feature-by-feature with the product owner.

## Intent and why

A personal, **autonomous** job-search assistant for a software developer (Python/Go/Rust) whose **final goal** is a software-developer job paying **at or above the configured salary floor, remote or hybrid, in the Vigo area** (Spain/EU primary; US startups secondary). The app is the intermediate step toward a better job than the current one.

The app **runs on its own with minimal input**: leave it working in the morning; by night it has discovered real companies and job offers, structured them with AI, scored them against your profile, and **proposed email drafts**. You review at night, discard what you don't like, put **your own touch** on drafts (AI text is never sent as-is), and explicitly approve and send.

The **model endpoint is the central brain**: a locally deployed **strata** server (OpenAI-compatible at `http://127.0.0.1:8080/v1`, up to 1M context — `qwen4`: 1,048,576 ctx / 50K output, tool-calling). The brain ingests large amounts of unstructured data (offers, company info, decision-makers, your CV), outputs structured/filtered/categorized information, evaluates and scores offers, discovers companies, proposes actions, and writes email drafts.

**Hybrid AI principle:** AI where data is unstructured or judgment is needed; deterministic code where it is cheap and certain (filters, storage, scheduling, rate limits, approval gates, contact dedup). Not fully deterministic, not fully AI.

**Discretion is a hard requirement.** You may be employed. The app must **never** send emails to your current employer or its providers/affiliates, and must keep your search private. The profile declares employed status and an exclusion list; research and drafting exclude them.

**Two binaries, one DDD shape each:**

| Binary | Role |
|---|---|
| **Rust `engine`** | The brain. gRPC server: model client, context assembly for the 1M window, extraction/structuring of unstructured data, evaluation, scoring, company research, draft writing, action proposals. Prompts in `engine/prompts/` (YAML, nothing hardcoded). |
| **Go `job-agent`** | Orchestrator + data modelling + storage. Presentation (CLI now, Fyne GUI later), daemon loop, portal connectors with bot-avoidance rate limiting, single SQLite, approval workflow, outreach tracking, Gmail SMTP send. |

## Goals

- Continuous, unattended morning-to-night runs: discover → extract → score → propose drafts, **no mocks**.
- **Final-goal-driven scoring:** at or above the configured salary floor, remote/hybrid Vigo, software-dev (Python/Go/Rust), evaluated against your profile/CV.
- **Discover real companies and decision-makers** (Spain/EU + US startups) beyond what portals/LinkedIn list.
- **Human-in-the-loop:** review, discard, personalize drafts, explicitly approve and send. Never automatic sending.
- **Full outreach tracking:** contact dates, replies/outcomes, spam and duplicate avoidance.
- Clean DDD layering in both binaries; the model is central but gated, never holds credentials, never sends.
- Configurable prompts, models, and profile via YAML + CV files; nothing hardcoded.
- docker-compose deployment (both containers); strata reachable from containers on the host.

## Non-goals

- No automatic **sending, approving, or portal contact/application**. Drafts are auto-*proposed*; sending is always an explicit human action.
- No personal-data harvesting; role-based **business emails only** (the old F12 safety policy survives).
- No LinkedIn profile scraping (highest ban risk + ToS).
- No all-at-once portal implementation — **one portal at a time**, sequentially.
- No mocks or fake data in production (tests may use local fakes for determinism).
- No web dashboard; the GUI is a native Fyne desktop app, a later phase.
- No Rust persistence — Rust is transient/stateless w.r.t. durable storage; Go owns SQLite.

## Anti-goals (failure even if it "works")

- Triggering bot detection or getting accounts banned.
- Sending email without per-draft explicit approval.
- **Emailing your current employer or excluded companies** (discretion breach).
- Waking you up to hundreds of drafts (per-run caps).
- Leaking credentials/secrets into prompts, logs, storage, or output.
- Hardcoding prompts, model parameters, or profile content.
- Coupling domain logic to transport/infrastructure (layer-purity violation).

## Final goal, developer profile, and discretion

**Final goal:** software-developer job, **at or above the configured salary floor, remote or hybrid, Vigo area**; Python/Go/Rust focus. Your CV is the final truth for fit. The app optimizes discovery, scoring, and outreach toward this.

**Developer profile — `developer_profile.yaml`** (the AI's knowledge of who you are; proposed minimal set, you extend):
- **Identity:** name, headline, location, languages.
- **Background:** summary bio, years of experience, education, completed projects, employment history.
- **Skills:** languages, technologies (Python/Go/Rust, etc.), frameworks, tools.
- **Preferences:** target role, salary expectation (the configured floor), work mode (remote/hybrid), target locations (Vigo), sectors.
- **Discretion:** employed status (employed / not), **current employer + exclusion list** (employer and its providers/affiliates) — never targeted by outreach.
- **Links:** GitHub, portfolio, LinkedIn URL (reference only, not scraped).

**CV ingestion:** accept **PDF and Word (.docx)** CVs; parse to text and fold into the AI context for scoring/drafting. The profile YAML is the structured truth; the CV adds depth. Nothing hardcoded.

**Language matching:** emails are written in the language that fits the recipient — **Spanish for a fully Spanish company, English when the offer/company is English**. The brain detects offer/company language and the draft prompt follows.

**Borrow freely:** ideas may be copied or inspired from existing working job-seeking applications (online/GitHub) — the aim is the best possible app.

## Constraints

- **strata:** local OpenAI-compatible, `http://127.0.0.1:8080/v1`; no API key in config (loopback), but an `env:`-ref key is allowed for safety. Model + sampling params (temperature, top_p, top_k, min_p, penalties) switchable per task via config.
- **Gmail SMTP:** app password now (requires 2FA), OAuth2 later (in the roadmap). Sent from Go infrastructure only after approval.
- **SQLite:** single Go-owned database, ORM + migrations.
- **Portals:** InfoJobs (official API) → Tecnoempleo → Indeed → LinkedIn. Real, sequential, no mocks. Valid accounts provided by the owner; bot-avoidance mandatory (spaced requests, token buckets, limits, jitter).
- **Deployment:** docker-compose with both containers; host networking so containers reach strata on the host.
- **DDD layering** identical in Rust and Go (Go layers under `internal/`, entry points in `cmd/`).

## Approaches considered

| Decision | Options | Picked | Why |
|---|---|---|---|
| Go↔Rust transport | (a) stateless CLI subprocess; (b) resident localhost HTTP; (c) **gRPC service** | **(c) gRPC** | Typed `.proto` contract, streaming, persistent process — the honest shape of a central brain. |
| DTO placement | in `domain/`; in `application/`; **dedicated `dto/` layer** | **`dto/` layer** | Keeps `domain/` pure business; `dto/` shared by api/presentation and application. |
| AI vs deterministic | full-deterministic; full-AI; **hybrid** | **hybrid** | Unstructured data makes deterministic-only impossible; AI-only is overkill/unsafe. |
| Candidate context | profile YAML only; **YAML + CV docs**; full ATS | **YAML + CV ingestion** | Structured profile for targeting; CV depth for personalization; no heavy ATS. |
| Playwright runtime | (a) **Node/TS helper**; (b) Rust `headless_chrome`; (c) Python | **(a) Node helper** | No official Rust/Go Playwright bindings; robust for bot-avoidance. Spawned by Go only for JS-rendered portals. |
| Storage | split files; **single SQLite** | **single SQLite** | Simpler, transactional, one writer. ORM + migrations behind repository ports. |
| Fetch ownership | Go; Rust | **Go** | Fetching is I/O/orchestration-adjacent; Rust stays the brain. |
| Drafting | manual-only; **auto-proposed, human-sent** | **auto-proposed + gated** | Matches "results at night"; sending stays explicit. |

## Architecture — DDD layers (both binaries)

Layers (Rust crate modules / Go `internal/` packages):

- **`dto/`** — events, commands, queries, acks. Input DTOs: events, commands, queries (queries read-only). Return DTO: **acks**. Pure data contracts, no business logic.
- **`domain/`** — pure business: aggregates, value objects, entities, domain services, **ports**, **custom typed domain errors**. No clients, no I/O, no async-runtime concerns. **Sync and pure.**
- **`application/`** — use cases + a dispatcher. Receives ONE input DTO via `handle_command` / `handle_event` / `handle_query`; builds domain models, calls model methods or port-backed infrastructure; **returns acks**. Never imports infrastructure or api/presentation; uses domain ports for dependency inversion.
- **`api/`** (Rust: gRPC) / **`presentation/`** (Go: CLI now, Fyne GUI later) — transport/presentation only. Rust api maps propagated errors → status codes; API-scoped errors are validation/connection only. Go presentation maps acks/errors → user output. Never imports infrastructure.
- **`infrastructure/`** — real dependencies: model client (Rust), SQLite/ORM (Go), SMTP (Go), gRPC client to Rust (Go), Playwright-helper client (Go), CV parsers, config loader. Implements domain ports. Imports domain. **Async lives here** (Rust tokio + tonic).
- **`di/`** — the ONLY composition root. Instantiates application services and injects real infrastructure into domain ports. The only place infrastructure is imported (besides its own implementation).
- **`settings/`** — configuration loading (YAML). Each binary loads its section of `config.yaml` + `developer_profile.yaml`.

**Import rules:** api/presentation ↛ infrastructure (calls application; may import domain/dto for types but acts through application). application ↛ infrastructure (uses domain ports); ↛ api/presentation. infrastructure → domain. di → everything. domain imported anywhere; domain imports nothing outward. Flow: `api/presentation → application → domain ← infrastructure (port-backed)`; `dto` shared by api and application.

**Error flow:** errors raised at their source layer (domain errors custom-typed with custom messages; infra errors in infra; occasionally application), propagated up, mapped at api/presentation. Expected/business errors (incl. model failures) → meaningful message; unexpected infra → generic, never leak internals.

**Async boundary:** domain sync/pure; async (tokio/tonic) confined to infrastructure. Ports may be async; domain logic never awaits I/O.

**Single sources of truth:** the `.proto` is the Rust↔Go contract; `config.yaml` + `developer_profile.yaml` + `engine/prompts/*.yaml` are behavior. No duplicated schemas.

## The Rust engine (brain)

- **gRPC server** (`engine` binary). Services: normalization, extraction/structuring, evaluation/scoring, research, draft generation, action proposal.
- **Model client (infrastructure):** OpenAI-compatible chat completions to strata; streaming; tool-calling; per-task model + sampling params; timeouts/retries; typed model errors (`model_unavailable`, `model_timeout`, `invalid_model_output`, `model_refused`).
- **Context assembly:** pack offers, company data, **the developer profile + parsed CV**, and history into the 1M window; chunk, dedupe, keep provenance; **detect offer/company language** for language-matched drafting.
- **Prompts:** `engine/prompts/*.yaml` — one file per task (`extract_offer`, `extract_company`, `evaluate_offer`, `score_offer`, `research_company`, `draft_email`, `classify`, `propose_actions`). Config maps task → prompt + model + params. Prompts reference the profile; **nothing hardcoded**.
- **Action proposals:** the model proposes actions; application validates against a deterministic **action allowlist** before execution; external side effects (email send) require human approval.
- **Normalization (kept from Feature 1):** job normalization/list-dedup, exposed via gRPC (one-job and batch).
- **Research scope:** Spain/EU + US startups, **software developers only**; decision-maker discovery via company websites, blogs/posts, and web search through the bot-avoidance framework; **F12 safety policy** (business email only, eligible roles — CEO/founder/owner/managing director/general manager/director, evidence per contact, no personal-data harvesting); **no LinkedIn scraping**.

## The Go orchestrator (`job-agent`)

- **Presentation** (`cmd/job-agent` + `internal/presentation`): CLI now with subcommands (`daemon`, `review`, `send`, `ingest`, `track`, `config`); Fyne GUI later. Maps acks/errors → output.
- **Daemon/worker:** the continuous research loop — schedule cycles, call Rust via gRPC, fetch portals, store results, respect rate limits, checkpoint/resume, stop gracefully. **Contact dedup + spam avoidance** (track contacted companies/dates). Propose drafts with a configurable score bar and per-run cap.
- **Connectors** (infrastructure): one per portal, sequential. Plain HTTP first (httpx-like); Node Playwright helper for JS-rendered portals. **Bot-avoidance:** token buckets, spaced requests, per-portal limits, jitter, respect robots/ToS. Accounts via env/config refs; never in prompts/logs.
- **Ingest:** `job-agent ingest <url|file|text>` — fetch a pasted link/post (HTTP, or Playwright when rendered), structure with AI, store as an offer/company with provenance. Shares the fetch+extract pipeline with connectors. Secondary to autonomous discovery.
- **Storage** (infrastructure): single SQLite via ORM + migrations, behind repository ports. Tables: companies, positions/offers, research runs, email drafts, **outreach/contact tracking (status, dates, replies)**, graph edges, worker state/checkpoints, profile/CV references. Domain models stay pure; repositories map ORM ↔ domain.
- **Approval workflow** (application/domain): draft → edit → decline → approve → send. Per-draft approval bound to id + revision + recipient. Never automatic send. Drafts are auto-proposed by the daemon but human-gated.
- **Outreach tracking:** record contact dates and outcomes (proposed → sent → replied → interview → offer → rejected → ghosted) with manual input of replies; consult it to avoid duplicate/spam outreach. Full tracking and control (a lightweight ATS).
- **Gmail SMTP** (infrastructure): app password (env/config ref); OAuth2 later. Sends only approved drafts.
- **Settings** (`internal/settings/`): loads `config.yaml` + `developer_profile.yaml`.

## Hybrid AI principle (concrete)

- **Deterministic:** filters, storage, scheduling, rate limits, approval gates, validation, normalization, **contact dedup/spam avoidance**.
- **AI:** extraction/structuring of unstructured data, evaluation, scoring, company research, language detection, draft writing, action proposals.
- **Gate:** model proposes → deterministic validation (allowlist + policy) → execution; external side effects need human approval.

## Functional inventory (for sign-off)

| # | Capability | Owner | Kind |
|---|---|---|---|
| 1 | Job normalization + list dedup | Rust engine | deterministic |
| 2 | Developer profile + CV ingestion (PDF/Word) | Go settings + Rust context | deterministic + AI |
| 3 | Offer extraction from unstructured web/post/blog | Rust brain | AI |
| 4 | Company extraction/structuring (what they do, tech, people/CEOs) | Rust brain | AI |
| 5 | Company discovery beyond portals/LinkedIn (Spain/EU + US startups) | Rust brain + Go fetch | AI + deterministic |
| 6 | Offer evaluation / scoring / ranking vs profile (at/above the salary floor, Vigo, Python/Go/Rust) | Rust brain | AI (+ deterministic pre-filter) |
| 7 | Offer-level + list-level dedup | Rust engine | deterministic |
| 8 | Language detection + language-matched drafting (ES/EN) | Rust brain | AI |
| 9 | Action proposals (gated by allowlist) | Rust brain | AI, gated |
| 10 | Email draft generation (unified company + optional offer; reusable proposal, human touch) | Rust brain | AI |
| 11 | Approval workflow (edit/decline/approve/send) | Go | deterministic + human |
| 12 | Gmail SMTP send (after approval; app password, OAuth2 later) | Go infra | deterministic, human-triggered |
| 13 | Outreach + contact tracking (dates, replies/outcomes, spam/dup avoidance) | Go | deterministic |
| 14 | Portal connectors (InfoJobs, Tecnoempleo, Indeed, LinkedIn) | Go fetch + Rust structure | deterministic + AI |
| 15 | Bot-avoidance rate limiting (token buckets, jitter, limits) | Go | deterministic |
| 16 | Research loop / daemon (schedule, checkpoint, resume, draft caps) | Go | deterministic |
| 17 | Generic ingest (URL/file/text) + shared fetch/extract pipeline | Go + Rust | deterministic + AI |
| 18 | SQLite storage (companies/positions/runs/drafts/outreach/graph/state) | Go | deterministic |
| 19 | Config + prompts + profile (YAML) | `settings/` + `engine/prompts/` | deterministic |
| 20 | Review interface (CLI now, Fyne GUI later) | Go presentation | deterministic |
| 21 | Similarity graph (technology overlap) | Go (read-only) | deterministic |
| 22 | Discretion enforcement (employer/exclusion list never targeted) | Go policy + Rust prompts | deterministic |

## Portal order + bot-avoidance

InfoJobs (official API) → Tecnoempleo → Indeed → LinkedIn. One at a time. Per portal, pick the real method (official API / plain HTTP / Playwright + HTML). Token buckets, spaced requests, limits, jitter. Accounts via env/config refs. **Software-dev offers only.** Continuous run, overnight review.

## Email workflow

draft → edit → decline → approve → send. **Unified drafts** (company + optional offer); recipient = researched role-based **business email**. **Auto-proposed** during runs (configurable score bar + per-run cap), **never sent automatically**; you personalize (your touch) then explicitly approve/send. **Language-matched** (ES/EN). App password (OAuth2 later). **Outreach tracked** (dates, outcomes). Current employer + exclusion list never targeted.

## Config & prompts

- **`config.yaml`** (single, sectioned): `model` (endpoint, model, sampling, per-task overrides), `prompts` (task → file), `portals` (account refs, rate limits, toggles), `smtp` (ref), `storage` (sqlite path), `filters` (allowed_areas, policies, discard), `targets` (salary at/above the configured floor, locations Vigo, work mode, role focus), `discretion` (exclusion-list source), `rust_engine` (address), `profile` (path to `developer_profile.yaml`).
- **`developer_profile.yaml`:** profile + CV file refs + discretion (employed status, employer/exclusions) + targets.
- **`engine/prompts/*.yaml`:** one file per task; no hardcoded params.
- The `settings/` layer loads the relevant section per binary.

## Outreach & contact tracking

Track every contacted company: date, draft id, status (proposed/sent/replied/interview/offer/rejected/ghosted), outcome notes. **Manual input of replies** ("let me record what they answered"). The daemon consults this to avoid duplicate/spam outreach. Full tracking and control (a lightweight ATS).

## Deployment (docker-compose)

- Two services: `rust-engine` (gRPC server) + `go-orchestrator`. Bridge network; Go reaches Rust via the service name.
- strata on the host: containers reach it via `network_mode: host` (Linux) or `extra_hosts: host.docker.internal`.
- SQLite + `developer_profile.yaml` + CV files on named/config volumes (Go container).
- Secrets (Gmail app password, portal account creds, any strata key) via env / env-file — never baked into images or logged.
- Playwright helper: inside the Go container or a sidecar, only for rendered portals.
- A final deployment spec is included.

## What's left to the builder

- Exact `.proto` contract (services/messages) for Rust↔Go.
- ORM choice + migration tooling (proposed: **GORM + migrations** behind repository ports; alternatives Ent/sqlc).
- CV parser libraries (PDF + DOCX) for Rust or Go infra.
- Exact subcommand set + CLI/GUI screen list.
- Per-portal connector specs (InfoJobs first).
- Action-allowlist contents; outreach-status enum; contact-dedup window.
- Graph compute ownership (Go light vs Rust).
- Checkpoint/resume schema for the daemon; prompt-file schemas.

## My calls (delegated "how" — correct me)

- **ORM:** GORM + migrations behind repository ports (domain models pure). Alternative: Ent or sqlc.
- **Playwright:** Node/TS helper spawned by Go, only for JS-rendered portals; plain HTTP otherwise.
- **Layout:** Rust `engine` gRPC binary; Go `job-agent` binary with subcommands (`daemon`, `review`, `send`, `ingest`, `track`, `config`); Fyne GUI later as another cmd/subcommand.
- **Config:** single `config.yaml` (sectioned) + `developer_profile.yaml`; YAML prompts in `engine/prompts/`.
- **Graph:** stays Go (light, read-only over SQLite) — flagged if you want it in Rust.
- **Docker:** host networking for strata reachability; SQLite/profile/CV volumes; env secrets.
- **CV parsing:** PDF + DOCX → text, folded into context (library choice is a builder call).
