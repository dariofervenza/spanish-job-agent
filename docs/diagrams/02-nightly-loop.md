# 02 — How it WORKS: the autonomous night loop + the human gate

The daemon (#17) is deterministic Go orchestration — it schedules, sequences, checkpoints, caps, and dedups; the AI parts (scoring, research, proposals, drafting) are invoked through the engine's gRPC port. The loop runs morning→night with minimal input. The human lane is the other half of the promise: the owner reviews at night, resolves what the daemon held, puts their own touch on drafts, and explicitly approves + sends. **Nothing is ever sent automatically.**

```mermaid
flowchart TD
    subgraph AUTO["AUTONOMOUS — daemon (#17): deterministic orchestration; AI through the engine port; no mocks, no manual nudging"]
        START["daemon start — single-writer lock · RecoverStale marks a crashed run failed · opens a research_runs row"]
        P1["PHASE 1 · DISCOVER — portals in the FIXED order InfoJobs → Tecnoempleo → Indeed → LinkedIn; skip disabled / halted / cap-reached portals (zero requests); connectors fetch through the gate (#11) and store via the pipeline (#12) — offers land status='new'"]
        P2["PHASE 2 · SCORE pending — Go deterministic pre-filter (location · work-mode · salary floor · discard lists · role focus): a certain fail → status='filtered' with ZERO model calls; survivors → ScoreOffer (#8); disposition: discard auto-applies, shortlist/needs_review are HELD at 'evaluated' for the owner"]
        P3["PHASE 3 · PROPOSE — ProposeActions (#10): the engine proposes + gates (fixed allowlist); Go intake re-checks discretion (check 6) + writes the audit row, then executes allowed INTERNAL actions; mark_offer_applied is HELD (recorded skipped) — the human path; per-run cap 25 proposals, confidence floor 0.6"]
        P4["PHASE 4 · RESEARCH (conditional) — request_company_research proposals + offer-derived seeds → ResearchCompany / IdentifyContacts (#9); the F12 + discretion gate DROPS excluded orgs at the Go boundary before persistence"]
        P5["PHASE 5 · DRAFT — offers with score ≥ draft_score_bar (70), within the per-run draft cap (10), non-excluded, non-cooldown → DraftEmail (#20) → drafts rows status='proposed', human_touched=0, revision 1 — NEVER sent"]
        COMMIT["PHASE 6 · COMMIT — checkpoint worker_state (cursor · token bucket · cycle progress) after every portal outcome + at commit; wait cycle_interval_seconds (1800)"]
        START --> P1 --> P2 --> P3 --> P4 --> P5 --> COMMIT
        COMMIT -->|"next cycle; after a restart the bucket resumes DRAINED — a restart never grants more budget"| START
        COOLDOWN["#19 cooldown/dedup consult — READ-ONLY: the daemon never writes outreach state (#21 records sent + dates)"]
        COOLDOWN -.-> P3
        COOLDOWN -.-> P5
    end
    subgraph HUMAN["HUMAN — the night review (#18) decides; #21 is the only send path"]
        REVIEW["review — night summary: last run · held decision queue (offers at 'evaluated') · held mark-applied proposals · proposed drafts · denied-proposal counts · halted portals (never hidden — listed WITH the discretion flag)"]
        RESOLVE["Resolve held items: shortlist · discard · applied (the owner's statement — the app has no ground truth; outreach recording hands off to track)"]
        DRAFTDECIDE["Drafts: decline (terminal) or advance (a pure handoff to #21 — #18 never sends/approves/edits)"]
        TOUCH["EDIT — the owner's touch: human_touched=1 · revision+1 · edited_at (the AI proposal is prefilled as a base — 'AI text is never sent as-is')"]
        APPROVE["APPROVE — binds approved_revision + approved_recipient (F13); requires human_touched=1; approval itself never sends"]
        SENDS["SEND — #21 re-validates the binding against the CURRENT draft, then discretion (#4) + F12 (#9, fail closed), then claims the attempt and does the SMTP I/O — what was approved == what is re-checked == what is sent"]
        TRACK["track — record replies/outcomes (replied · interview · offer · rejected · ghosted); terminal states are never re-outreached; cooldown anchor last_outreach_at refreshed on send"]
        REVIEW --> RESOLVE
        REVIEW --> DRAFTDECIDE --> TOUCH --> APPROVE --> SENDS --> TRACK
    end
    P5 -->|"proposed drafts await the night review"| REVIEW
    COMMIT -->|"run status via #6 queries — no IPC, works whether or not the daemon is running"| REVIEW
    TRACK -.->|"cooldown + dedup feed the next run's gating"| COOLDOWN
```
