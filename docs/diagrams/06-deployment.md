# 06 — How it SHIPS: docker-compose deployment (#24 — the contract; artifacts are deployment-phase)

Two containers on a user-defined bridge: `rust-engine` (gRPC) + `go-orchestrator` (`job-agent daemon start`). The deployment subtlety #24 exists to resolve: **inside a container, `127.0.0.1` is the container, NOT the host** — so strata (on the host) is reached via Approach A (bridge + `extra_hosts: host.docker.internal:host-gateway`, scoped to `rust-engine` only) with a **mandatory** `model.endpoint` override carried as a plain literal in the mounted config (it cannot be an `env:` ref — #3's grammar). The single SQLite lives on a persistent volume (never `docker compose down -v`); profile/CV are mounted **only** on `go-orchestrator` (the engine never reads user files — least privilege); secrets come from a gitignored env-file, resolved at point-of-use by the owning adapter, never baked or logged. A container restart resumes the daemon **drained** — a restart never grants more fetch budget. Dev (the owner launches Rust independently) works with #3's defaults unchanged — the compose overrides are additive.

```mermaid
flowchart TB
    subgraph HOST["The host (single machine; dev runs the same binaries with #3's defaults — compose overrides are additive)"]
        STRATA[("strata — OpenAI-compatible (qwen4) — PREREQUISITE: must bind the docker-gateway-reachable interface (e.g. 0.0.0.0:8080), NOT loopback-only")]
        CFG["Config mount — config.yaml + engine/prompts; carries the MANDATORY model.endpoint override as a plain literal (http://host.docker.internal:8080/v1 — cannot be an env: ref, #3 grammar)"]
        PROFCV["developer_profile.yaml + CV — SENSITIVE; mounted ONLY on go-orchestrator; the engine container mounts NEITHER (Rust never reads user files — least privilege)"]
        VOL[("SQLite volume — persistent; survives restart/recreation; NEVER docker compose down -v (it would wipe the DB); WAL files live on the volume")]
        ENVF["env-file (gitignored) — SMTP_PASS · INFOJOBS_PASS · STRATA_KEY …; config carries env:NAME refs only; values resolved at point-of-use by the owning adapter"]
        subgraph BRIDGE["User-defined bridge network"]
            subgraph RE["rust-engine container"]
                ENGBIN["engine binary — binds 0.0.0.0:50051 (Rust-owned listen); port NOT published (no-auth gRPC stays compose-internal); healthcheck = TCP probe; multi-stage image, no secret in any layer; extra_hosts host.docker.internal:host-gateway scoped to THIS service only"]
            end
            subgraph GO["go-orchestrator container"]
                JOB["job-agent daemon start (FOREGROUND — the container exits if the main process exits) — dials http://rust-engine:50051 by SERVICE NAME; depends_on rust-engine healthy (+ bounded UNAVAILABLE retry); Node/Playwright helper in-container; helper secrets via inherited env (never args/IPC)"]
            end
        end
    end
    ENGBIN -->|"model.endpoint override → the HOST's strata (the 127.0.0.1 subtlety this resolves)"| STRATA
    JOB -->|"service-name DNS on the bridge"| ENGBIN
    CFG -.-> ENGBIN
    CFG -.-> JOB
    PROFCV -.->|"only here"| JOB
    VOL -.-> JOB
    ENVF -.->|"container env → point-of-use; never baked into an image layer, never logged ([redacted])"| ENGBIN
    ENVF -.-> JOB
```
