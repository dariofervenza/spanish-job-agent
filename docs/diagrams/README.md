# Diagrams — evaluating the app: what it does, what it includes, how it works

Rendered from the 24 landed specs + blueprint (`docs/superpowers/specs/2026-12-28-ai-native-engine-orchestrator-design.md`); the full contract state and the implementation handoff are in `docs/HANDOFF.md`. Each diagram below is a markdown file with a mermaid source block (GitHub-renderable) + a Playwright-rendered PNG screenshot.

## What the app is

A personal, **autonomous job-search assistant** for a software developer (Python/Go/Rust) whose final goal is a software-developer job **at or above the configured salary floor, remote or hybrid, Vigo area** (Spain/EU primary; US startups secondary). It **runs on its own with minimal input**: left working in the morning, by night it has discovered real companies and job offers, structured them with AI, scored them against your profile/CV, and **proposed** email drafts. You review at night, discard what you don't like, put **your own touch** on drafts (AI text is never sent as-is), and explicitly approve and send. **Discretion is a hard requirement:** it never emails your current employer or its providers/affiliates, and it keeps the search private.

## What it includes

**Two binaries, one DDD shape each** (see 05):

| Binary | Role |
|---|---|
| **Rust `engine`** | The gRPC brain: model client to strata (qwen4, 1M ctx), normalization, extraction/structuring, evaluation/scoring, company research, action proposals, draft writing. **Stateless** — never reads user files, never persists, never sends, holds no credentials. Prompts in `engine/prompts/*.yaml` (nothing hardcoded). |
| **Go `job-agent`** | Orchestrator + data modelling + storage: the research-loop daemon, portal connectors with bot-avoidance, a single SQLite, the approval workflow + Gmail SMTP (the **only** send path), outreach tracking (lightweight ATS), settings, discretion policy. CLI now (`daemon · review · send · ingest · track · config`), Fyne GUI later. |

**The 24 features** (build order = dependency order), grouped:

- **Foundations (1–3):** Rust engine foundation (gRPC + DDD + normalization parity) · Go orchestrator foundation (DDD + CLI skeleton + `EnginePort`) · shared `config.yaml` + the prompt system (10 canonical tasks, `env:` secret grammar).
- **Data + AI (4–10):** developer profile + CV ingestion + `DiscretionPolicy` (#4) · the strata model client (#5) · single SQLite storage (#6) · AI extraction + context assembly (#7) · hybrid offer scoring: Go pre-filter + AI `ScoreOffer` (#8) · company research/discovery + F12 decision-maker identification (#9) · action proposals behind a fixed deterministic allowlist (#10).
- **Fetching (11–16):** the bot-avoidance fetch framework — token buckets, spacing+jitter, daily caps, robots, detection halts, Playwright helper (#11) · the shared ingest pipeline (#12) · the four real connectors, one at a time: InfoJobs → Tecnoempleo → Indeed → LinkedIn (#13–16), all implementing ONE `PortalConnector` port.
- **Autonomy + human surfaces (17–21):** the research-loop daemon (#17) · the night-review CLI (#18) · outreach/contact tracking + cooldown/dedup (#19) · AI draft generation (unified, language-matched ES/EN, personalized) (#20) · the approval workflow + Gmail SMTP — the only send path (#21).
- **Extras (22–24):** the read-only similarity graph (query-time Jaccard over stored technologies) (#22) · the Fyne GUI — later phase, a second presentation that never sends (#23) · the docker-compose deployment (#24).

## How it works (one paragraph)

The daemon runs cycles: **discover** (portals sequentially through the ban-avoidance gate → store offers `status='new'`) → **score** pending offers (cheap deterministic pre-filter first — zero model spend on certain rejects — then AI `ScoreOffer`; `discard` auto-applies, `shortlist`/`needs_review` are HELD for you) → **propose** (the model proposes actions; a fixed allowlist + discretion re-check gate them; only internal actions auto-execute) → **research** conditionally (companies/decision-makers, F12-gated, discretion-dropped) → **draft** (above the score bar, within the per-run cap, never cooldowned → `proposed` drafts) → **commit** (checkpoint; restart resumes drained). Then you: `review` the night's output, resolve held items, **edit** drafts (your touch), **approve** (bound to revision + recipient), **send** (#21 re-checks discretion + F12 fail-closed, then SMTP), and `track` outcomes. Per-run caps (≤10 drafts, ≤25 proposals) mean you never wake up to hundreds.

## The guarantees (the spine — an implementation must not break these)

1. **#21 is the ONLY send path** — no automatic sending anywhere; the model can never trigger a send (permanently excluded from the allowlist); every no-send claim is source/contract-scanned.
2. **"Never send AI text as-is"** — approve AND send require `human_touched=1`; `proposed→approved` is refused (the honest limit: it records the edit ACT, not a textual diff).
3. **F13 no-bait-and-switch** — approval binds id + revision + recipient, re-validated immediately before SMTP I/O; a post-approval edit revokes it.
4. **Discretion + F12 last-gate, fail-closed** — the recipient's org is re-checked against `DiscretionPolicy` + F12 eligibility at draft and send; engine unreachable ⇒ not sendable. Never the current employer or its providers/affiliates.
5. **Ban-avoidance supremacy** — halt/cap short-circuit first; a detection halts the portal (never evade/solve/hot-retry); no proxies/fingerprint rotation; halted portals issue zero requests; a restart never grants more budget (drained resume).
6. **Secrets point-of-use** — `env:` refs resolved only by the owning adapter; never in config echoes (`[redacted]`), logs, images, or storage; sentinel-provable.
7. **DDD purity, AST-enforced** — presentation↛infrastructure, application↛infrastructure, domain pure/sync, `di` the sole composition root; all four connectors share ONE port.
8. **No mocks / no fake data in production; zero live calls in the automated suite** — fakes + a real temp SQLite + loopback servers in tests; real portals/strata/Gmail in production (live portal verification is a documented, gated, manual procedure after a terms review).
9. **`offers.company_id NOT NULL` fail-closed** — an offer with no resolvable company is rejected, never stored unlinked.
10. **The graph (#22) is read-only + query-time; the GUI (#23) never sends and never drives the daemon.**

## The diagrams

| # | File | Screenshot | Shows |
|---|---|---|---|
| 01 | [01-system-overview.md](01-system-overview.md) | [PNG](01-system-overview.png) | **What it is / what it includes** — the two binaries, their layers' responsibilities, strata, portals, Gmail, mounted files, and where the safety walls sit |
| 02 | [02-nightly-loop.md](02-nightly-loop.md) | [PNG](02-nightly-loop.png) | **How it works** — the autonomous cycle (discover → score → propose → research → draft → commit) and the human night-review lane (resolve → edit → approve → send → track) |
| 03 | [03-draft-safety.md](03-draft-safety.md) | [PNG](03-draft-safety.png) | **What it guarantees** — the draft state machine: the only send path, the human-touch gate, F13 binding, the send-time re-checks |
| 04 | [04-fetch-gate.md](04-fetch-gate.md) | [PNG](04-fetch-gate.png) | **The ban-avoidance gate** — the request gate order, signal classification, the two halt exits, drained resume, the no-evasion posture |
| 05 | [05-ddd-layers.md](05-ddd-layers.md) | [PNG](05-ddd-layers.png) | **How it's built** — the seven-layer DDD shape in both binaries, import rules, the gRPC boundary, the shared connector port |
| 06 | [06-deployment.md](06-deployment.md) | [PNG](06-deployment.png) | **How it ships** — the compose topology, the `127.0.0.1` subtlety + mandatory endpoint override, volumes, env-file secrets, health/drained-resume |

## Re-rendering the PNGs

`render.cjs` (in this directory) renders every `NN-*.md` mermaid block to `NN-*.png` (deviceScaleFactor 2, white background) using Playwright + mermaid v11.

```bash
# one-time deps (kept OUT of the repo — install wherever you like):
mkdir -p /tmp/opencode/mermaid-render && cd /tmp/opencode/mermaid-render
npm init -y && npm i playwright && npx playwright install chromium
curl -sO https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.min.js   # optional: offline rendering

# render (from the repo root):
NODE_PATH=/tmp/opencode/mermaid-render/node_modules \
MERMAID_JS=/tmp/opencode/mermaid-render/mermaid.min.js \
node docs/diagrams/render.cjs docs/diagrams
```

Without `MERMAID_JS` it loads mermaid from the CDN at render time. Each diagram is validated with `mermaid.parse` before rendering, so a syntax error fails loudly instead of producing a broken PNG.
