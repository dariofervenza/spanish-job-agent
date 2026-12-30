# 01 — System overview: what the app IS and what it INCLUDES

A personal **autonomous job-search assistant** for a software developer. Its final goal: a software-developer job **at or above the configured salary floor, remote or hybrid, Vigo area** (Python/Go/Rust; the CV is the final truth for fit). Left running in the morning, by night it has discovered real companies + job offers, structured them with AI, scored them against your profile, and **proposed** email drafts — you review, personalize, and explicitly approve + send. **Discretion is a hard requirement:** it never emails your current employer or its providers/affiliates.

Two binaries, one DDD shape each: the **Rust `engine`** (gRPC brain — stateless: never reads user files, never persists, never sends, holds no credentials) and the **Go `job-agent`** (orchestration + data modelling + storage; CLI now, Fyne GUI later). Everything below is the v1 contract; the full state lives in `docs/HANDOFF.md` + the 24 specs.

```mermaid
flowchart TB
    owner["Owner — you: searching for a software-dev job (at or above the configured salary floor, remote/hybrid, Vigo area); discretion is a hard requirement (never email the current employer or its providers/affiliates)"]

    subgraph HOST["One machine — dev (plain processes) or prod (docker compose — see 06)"]
        subgraph GO["Go orchestrator — job-agent binary: orchestration + data modelling + storage"]
            CLI["CLI v1 — subcommands: daemon · review · send · ingest · track · config"]
            GUI["Fyne GUI — later phase; a SECOND presentation over the SAME services; never sends, never drives the daemon"]
            DAEMON["Research-loop daemon (#17) — the autonomous morning→night engine (see 02)"]
            CONN["Portal connectors (#13–16) — ONE shared PortalConnector port (owner's DDD rule); software-dev offers only"]
            GATE["Bot-avoidance fetch gate (#11) — token bucket · spacing+jitter · daily caps · robots · detection halts (see 04)"]
            PIPE["Shared pipeline (#12) — fetch → normalize/extract → dedup → store; STORE-ONLY (no scoring/proposals/drafting)"]
            POLICY["DiscretionPolicy (#4) + F12 policy (#9) — single implementations, consulted at every gate, never re-implemented"]
            DB[("Single SQLite (#6) — offers · companies · contacts · drafts · research_runs · action_proposals · worker_state")]
            SEND["Approval workflow + Gmail SMTP adapter (#21) — THE ONLY send path; per-draft human edit → approve → send (see 03)"]
        end
        subgraph ENGINE["Rust engine — gRPC brain: stateless (never reads user files, never persists, never sends, holds no credentials)"]
            SVC["Services — normalization (#1) · extraction (#7) · scoring (#8) · research (#9) · action proposals (#10) · drafting (#20)"]
            MC["Model client (#5) — OpenAI-compatible; typed errors; consumes already-resolved values (no prompt/config knowledge)"]
            SVC --> MC
        end
        MOUNTS["Mounted, never baked: config.yaml · engine/prompts · developer_profile.yaml · CV · SQLite volume"]
    end

    STRATA[("strata — local OpenAI-compatible server (qwen4: 1M ctx / 50K out) on the host — the central brain endpoint")]
    PORTALS["Real portals, sequential, one at a time: InfoJobs → Tecnoempleo → Indeed → LinkedIn (no mocks; live verification gated on a documented terms review)"]
    GMAIL["Gmail SMTP — app password (OAuth2 later); sends only explicitly approved, human-touched drafts"]

    owner -->|"night review: decide · personalize · approve · send"| CLI
    owner -.->|"later phase"| GUI
    CLI --> DAEMON
    CLI --> SEND
    DAEMON -->|"drives sequentially through the gate"| CONN
    CONN --> GATE
    GATE -->|"gated HTTP, or Playwright render for JS pages"| PORTALS
    CONN -->|"fetched content"| PIPE
    PIPE -->|"upsert + dedup"| DB
    DAEMON -->|"gRPC — score · propose · research · draft (profile/CV text travels in the request payload)"| SVC
    PIPE -->|"gRPC — ExtractOffer / ExtractCompany"| SVC
    MC -->|"chat completions (endpoint overridden in compose — see 06)"| STRATA
    SEND -->|"only after human approve; discretion + F12 re-checked fail-closed immediately before I/O"| GMAIL
    MOUNTS --> GO
    POLICY -.->|"gates pursuit — research output · proposal intake · draft · send"| DAEMON
    POLICY -.-> SEND
```
