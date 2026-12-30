# 05 — How it's BUILT: the DDD layer shape (identical in both binaries)

Both binaries carry the same seven layers (`dto · domain · application · api/presentation · infrastructure · di · settings`), enforced by AST architecture tests (Go: `go/parser`; Rust: a literal-dependency scanner) that scan every `.go`/`.rs` file **including tests**. The import rules: `api`/`presentation` ↛ `infrastructure`; `application` ↛ `infrastructure` and ↛ `api`/`presentation`; `infrastructure` → `domain` (implements ports); `di` → everything (the SOLE composition root); `domain` imports nothing outward, stays sync + pure (async confined to infrastructure). The `.proto` is the single source of truth for the Go↔Rust contract; Go depends on the `EnginePort` domain interface, never on gRPC directly. All four portal connectors implement the SAME `PortalConnector` port — no bespoke per-portal interface (the owner's explicit rule).

```mermaid
flowchart TB
    subgraph RUST["Rust engine — the brain (api = gRPC)"]
        direction TB
        RAPI["api/ — tonic gRPC handlers: transport only; DTO in → application → ack/status out; maps errors → status codes; never imports infrastructure"]
        RAPP["application/ — dispatcher (handle_command/handle_event/handle_query) + use cases: context assembly, semantic validation, resolution; never imports infrastructure/api"]
        RDOM["domain/ — Job aggregate, normalization rules, ports (traits), typed errors (model_unavailable · model_timeout · invalid_model_output · model_refused · rate_limited · content_not_extractable · content_too_large) — SYNC + PURE: no I/O, no serde, no async"]
        RINFRA["infrastructure/ — strata model client, JSON adapters, in-memory store, gRPC server runtime — ALL async lives here; implements domain ports; imports domain"]
        RDI["di/ — the SOLE composition root: settings → adapters → ports → dispatcher → server"]
        RDTO["dto/ — commands · queries · events · acks (pure data contracts)"]
        RAPI -->|"one DTO in, ack out"| RAPP
        RAPP -->|"domain models via ports"| RDOM
        RINFRA -->|"implements ports"| RDOM
        RDI ==>|"constructs + injects"| RAPP
        RDI ==> RINFRA
        RAPP -.->|"shared contracts"| RDTO
    end
    subgraph GO["Go orchestrator — job-agent (presentation = CLI now, Fyne GUI later)"]
        direction TB
        GPRES["presentation/ — CLI v1 (+ GUI later): parses args → ONE DTO → dispatcher → maps acks/errors → output (exit 0/1, error: convention); never imports infrastructure"]
        GAPP["application/ — dispatcher HandleCommand/HandleEvent/HandleQuery → acks; use cases (review · track · send · ingest · daemon · drafting flow); presentation-agnostic — no CLI/GUI types leak in"]
        GDOM["domain/ — Offer · Company · Draft · Contact · DeveloperProfile aggregates, DiscretionPolicy, transition rules, ports, typed errors — pure + sync"]
        GINFRA["infrastructure/ — SQLite/GORM repositories, gRPC engine client, connectors + fetch gate, SMTP adapter, Playwright client, CV parsers — ALL I/O here; implements domain ports"]
        GDI["di/ — the SOLE composition root"]
        GDTO["dto/ — commands · queries · acks"]
        GPRES -->|"one DTO in, ack out"| GAPP
        GAPP -->|"domain models via ports"| GDOM
        GINFRA -->|"implements ports"| GDOM
        GDI ==>|"constructs + injects"| GAPP
        GDI ==> GINFRA
        GAPP -.->|"shared contracts"| GDTO
    end
    GINFRA -.->|"gRPC — the .proto is the SINGLE source of truth; Go depends on the EnginePort domain interface, never on gRPC directly"| RAPI
```
