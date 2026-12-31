# AI-Native Job-Search Assistant — Spec/Plan/Review Handoff

> **Date:** 2026-12-29. **State: the entire spec → plan → review phase is COMPLETE.**
>
> This is the handoff for the product owner (who delegated the work autonomously and asked that every guess be flagged for confirmation at plan-impl time). It is the single place to read to understand: what was built, what the reviews corrected, and **everything to confirm or fix when implementation begins**.
>
> **No git commands were run at any point** (the owner manages sources). All work is uncommitted on disk.

---

## 1. What was built (the doc set)

A coherent, grounded, AI-native redesign of the repo into **two binaries** (Rust `engine` gRPC brain + Go `job-agent` orchestrator/storage), fully specified, planned, and reviewed:

| Artifact | Location | Count |
|---|---|---|
| **Specs** (authoritative contracts) | `docs/specs/N.feature_name.md` | **24** (1–24) |
| **Implementation plans** (TDD guides) | `docs/plans/N.feature_name.md` | **24** (1–24) |
| **Spec reviews** | `docs/reviews/N.feature_name.spec_review.md` | **24** |
| **Plan reviews** | `docs/reviews/N.feature_name.plan_review.md` | **24** |
| **Blueprint** (the grounding design) | `docs/superpowers/specs/2026-12-28-ai-native-engine-orchestrator-design.md` | 1 |
| **Superseded** (preserved, not deleted) | `docs/{specs,plans,reviews}/superseded/` | old 0–15 specs, 14 plans, 28 reviews |

**How to read the set:** the **spec** is the contract (what to build); the **plan** is the implementation guide (TDD tasks with contract-pinning tests); the **spec_review** is the fresh-eyes QA of the spec; the **plan_review** is the fresh-eyes QA of the plan. Specs were corrected during their reviews; plans were *not* rewritten (plan-level findings are flagged in the reviews for the implementer — see §4).

**The 24 features (build order = dependency order):** 1 engine_foundation · 2 orchestrator_foundation · 3 config_and_prompts · 4 developer_profile_and_cv · 5 model_client_strata · 6 storage · 7 ai_extraction_structuring · 8 offer_evaluation_scoring · 9 company_research_discovery · 10 action_proposals_allowlist · 11 connector_framework_bot_avoidance · 12 ingest_fetch_extract · 13 infojobs_connector · 14 tecnoempleo_connector · 15 indeed_connector · 16 linkedin_connector · 17 research_loop_daemon · 18 review_interface_cli · 19 outreach_contact_tracking · 20 email_draft_generation · 21 approval_workflow_gmail_smtp · 22 similarity_graph · 23 fyne_gui · 24 deployment_docker_compose.

---

## 2. The review phase earned its keep — ALL 24 specs had genuine issues, corrected

Every one of the 24 spec reviews surfaced a real problem (a cross-spec contradiction, a stale reference, a schema flaw, a privacy leak, an ownership gap, or an untestable requirement). Each was **fixed in the spec** (the class that propagates to consumers/plans). Resolution log:

| # | Spec-review verdict | Genuine issue found → fixed in spec |
|---|---|---|
| 1 | CHANGES REQUESTED | raw-job-as-JSON-string + fail-fast/atomic batch left open vs #2's decided contract → adopted #2's contract |
| 2 | APPROVED (minor) | stale targets/discretion-as-config-keys vs #3's person-owned boundary → deferred to #3's ownership table |
| 3 | APPROVED | "nine prompt files" → **ten** (identify_contacts landed); + amendments landed during the loop (identify_contacts task, `filters.draft_score_bar`, the `daemon` section, `daemon.outreach_cooldown_days`) |
| 4 | CHANGES REQUESTED | `ExclusionDecision.Entry` ("the matched entry") contradicted the privacy rule → made **content-free** (rule label/index) + sentinel sweep |
| 5 | CHANGES REQUESTED | rate_limited (5th error) + validation-split left open vs 5 consumers → **settled** (rate_limited → RESOURCE_EXHAUSTED; client=shape / capability=semantics) |
| 6 | CHANGES REQUESTED | offers dedup DDL unimplementable (`external_id NOT NULL DEFAULT ''` collides on `('ingest','')`; `content_hash` undefined) → `external_id` **nullable** + `content_hash` defined; + `score_rationale` column (#8) + draft-transition refinement (#21) |
| 7 | APPROVED (minor) | rate_limited "proposed" → settled + gRPC-status acceptance; partial-extraction now **requires a resolvable company** (#6 NOT NULL / #12 fail-closed) |
| 8 | CHANGES REQUESTED | 5 blockers: R1 `location_missing` fail → unknown-flag ("unknown ≠ fail"); stale #6/#3 refs; acceptance 8 reframed; `pre_filter_flags` → prompt path specified; #11→#22 citation |
| 9 | APPROVED (minor) | 6 fixes: evidence-fallback contradiction removed (F12 evidence mandatory); `is_company` gate + test; discretion acceptance scoped to Go consumer; no-personal-data enforcement; persistence-timing resolved; identify_contacts landed |
| 10 | APPROVED (minor) | 3 fixes: gate input carries profile/CV text (hygiene scan); acceptance 3 full denial matrix + first-match-wins; acceptance 8 scopes auto-execution (mark_offer_applied HELD-for-#18) |
| 11 | CHANGES REQUESTED | 2 blockers: gate-order **halt/cap short-circuit FIRST**; FetchResponse (raw) vs FetchResult (stored) separated; + **redirect-safety** requirement (added during #16's review); gate-order propagation fixed across #12–#17 |
| 12 | CHANGES REQUESTED | companies.raw_payload claim (offers-only); stale `('ingest','')` collision; **URL query-string secret sanitization** (privacy); signal_rate_limited mapping; #7 citation |
| 13 | APPROVED (minor) | 6 fixes: software-dev **scoping mechanism + fallback**; per-record malformed granularity; URL sanitization; OQ-5 reframe (no job_type column); criterion 13 → #17; company_id fail-closed proof |
| 14 | CHANGES REQUESTED | missed 5 of #13's inheritance items (drafted from the pre-correction template) → mirrored #13 |
| 15 | CHANGES REQUESTED | missed 5 inheritance items → mirrored #13/#14 + Indeed-specifics (aggressive anti-bot; fetch-time location scoping) |
| 16 | CHANGES REQUESTED | missed 5 inheritance items + **redirect-bypass of the F12 no-profile-scraping boundary** (a 30x redirect into a /in/ profile) → mirrored + redirect-bypass closed + #11 redirect-safety dependency |
| 17 | CHANGES REQUESTED | 3 blockers: daemon-settings stale vs #3's landed `daemon` section; #19/#20 read-only boundary; error-classification table **split into nine classes** (detection halts / credential fails-before-request / helper escalates / response typed-failure) |
| 18 | CHANGES REQUESTED | 2 blockers: **owner-action halt clear/extend unowned** (#11+#17 delegate to #18) → claimed (`review halts`/`review resume`); human-touch attribution #20→**#21** (3 places); + OQ reframes + new OQ-14 (run-status scoping) |
| 19 | CHANGES REQUESTED | 2 blockers: cooldown-setting stale vs #3's landed `daemon.outreach_cooldown_days`; transition table **lacked the re-outreach edge** → added (field-refresh, not status regression; terminal never re-outreached); + OQ-14/OQ-15 |
| 20 | CHANGES REQUESTED | recipient-validation assumed the engine echoes a recipient, but #3's `draft_email` prompt declares none → **Go stores its OWN resolved recipient authoritatively** (the echo is optional defense-in-depth); + mismatch-rejection acceptance; + the L191 "future spec" staleness (fixed in the closing pass) |
| 21 | APPROVED (minor) | stale #6-lifecycle description (approve only from edited/send_failed, requires human_touched=1); acceptance 8/10 "settled OQ" wording; header "future specs" → "landed specs" |
| 22 | APPROVED (minor) | 3 wording contradictions: validation "missing flag → error" vs the `--min-score` default 0.5; acceptance 10 "no hardcoded threshold" vs the default literal; acceptance 5/6 "settled" for open OQs; + OQ-1 alignment + OQ-11 (membership) + the rounded-vs-unrounded fixture |
| 23 | APPROVED (minor) | **halt-surfacing omitted** (#18 owns `review halts`/`review resume` — ban-avoidance) → claimed; never-drive-the-daemon now **source-scanned** (acceptance 13); config edit/reload **deferred** (no landed spec owns it); Fyne build-isolation tied to the entry-point decision; + OQ-12 (config editor scope) |
| 24 | APPROVED (minor) | engine implying it **mounts profile/CV** (contradicts #4 "Rust never reads user files" — least-privilege) → engine mounts NEITHER; config-discovery mechanism stated; + table required-fields, `extra_hosts` scoped to rust-engine, strata-reachability-is-runtime, OQ-12 lock-restart deadlock, enabled-gating |

**Plan reviews:** 18 APPROVED WITH MINOR NOTES (0 blockers); 6 CHANGES REQUESTED (#4, #7, #12, #13, #18, #22) — **all plan-level findings, flagged in the reviews, not rewritten into the plans** (per the "solve problems later in implementation" directive; rewriting 1000+ line plans × 24 isn't sustainable). The 6 CHANGES-REQUESTED items are in §4 (REQUIRED reconciliations) where they're cross-plan; the rest are in each plan's own review.

**Post-implementation amendments (owner review, 2026-12-30):**

- **#1 wire contract — merged the two RPCs into ONE list-only RPC** (`NormalizeJobs`): the single case is a one-element batch; the atomicity/order contract is identical for every N; N=0 → empty output (pinned clause). #1's spec carries the dated amendment in its "gRPC API contract" section. **#2's `EnginePort` is unchanged** — its adapter maps `NormalizeJob` onto a one-element batch (the port boundary is what made the merge cheap); #2's spec needs no edit.
- **Leveled logging landed in both binaries** (owner review): a `logging:` section (`level: debug|info|warn|error`, default `info`; invalid → startup error naming `logging.level`) in the shared `config.yaml`, read by BOTH binaries. Rust: `log`+`fern` → stderr; Go: `log/slog` (stdlib) → stderr, installed by `di.Compose`. **CLI contract output stays direct writes** (health `ok` on stdout, `error:` diagnostics on stderr, `config valid`) — results/diagnostics, not logs; stdout is never a log stream. ⚠️ **Flag for #3:** this adds a tenth top-level section beyond #3's nine — #3's schema owner must absorb `logging` (and its Go-side acceptance list already does).
- **Go module moved to `orchestrator/`** (owner review, 2026-12-30): each component now has a dedicated folder (`engine/` Rust, `orchestrator/` Go). Module path is now `github.com/dariofervenza/spanish-job-agent/orchestrator` (resolves plan #2's BD#1 alternative); every import path, the proto `go_package`, and `engine/proto/buf.gen.yaml`'s `out:` were updated and the Go code regenerated. #2's spec fixed no module location (its OQ-1 left it open), so no spec edit; run Go commands from `orchestrator/` (`go test ./...`, `go run ./cmd/job-agent --config ../engine/config.yaml config`).

---

## 3. The safety invariants that span the set (the implementer's spine — preserve these)

These are the load-bearing guarantees, each proven by a named test in the relevant plan(s). Do not let an implementation break them:

1. **#21 is the ONLY send path** — #10 permanently excludes email-send from the model allowlist; #17/#18/#19/#20 each have a no-send acceptance criterion (contract-scanned); the send use case is reachable only from a human `send` command; the engine holds no SMTP/credentials.
2. **"Never send AI text as-is"** — enforced twice (#6's refined lifecycle refuses `proposed→approved`; approve AND send require `human_touched=1`). Honest limit: `human_touched` records the owner's edit *act*, not a textual diff.
3. **F13 no-bait-and-switch** — approval binds `approved_revision` + `approved_recipient`; the binding is re-validated immediately before SMTP I/O; a post-approval edit revokes it. approved == re-checked == sent.
4. **Discretion + F12 last-gate (fail-closed)** — at send, the recipient's org is re-checked against #4's DiscretionPolicy + the recipient's F12 eligibility (#9); engine-unreachable → fail closed. Never email the current employer or its providers/affiliates.
5. **Bot-detection / ban-avoidance** — #11's gate order (halt/cap short-circuit FIRST → robots → daily-cap → bucket → spacing+jitter → fetch → signal); **no evasion** (no proxy/fingerprint/CAPTCHA-solving); **redirect-safety** (never blindly follow into an unauthorized scope); halted portals issue zero requests; **drained-resume** (a restart never grants more budget).
6. **Secrets point-of-use** — `env:` refs resolved only by the owning adapter; never in config echoes (`[redacted]`), logs, images, or storage; sentinel-provable.
7. **DDD layer purity (both binaries)** — api/presentation ↛ infrastructure; application ↛ infrastructure (uses domain ports) & ↛ api; infrastructure → domain; `di` is the sole composition root; domain sync/pure, async confined to infra; AST architecture tests enforce it.
8. **All four connectors share ONE `PortalConnector` port** (#11) — no bespoke per-portal interface (the owner's explicit rule).
9. **`offers.company_id NOT NULL`** — a no-resolvable-company offer is rejected `content_not_extractable` (fail-closed), never stored unlinked.
10. **The graph (#22) is read-only + query-time** — no materialized edges (#6 OQ-11), no writes, deterministic (no model calls).
11. **The GUI (#23) never sends, never drives the daemon, never rebuilds a service** — it binds the same dispatcher use cases; #21 remains the only send path.
12. **No mocks / no fake data in production; zero live calls in the automated suite** (fakes + a real temp SQLite + local fake servers; production hits real portals/strata/Gmail).
13. **Multi-write use cases run in ONE unit of work (#6)** — the application service gets the UoW from its factory, `Begin`s, `defer Close`s, CHECKS every operation's error and returns early on it, and `Commit`s exactly once at the end. Repositories enlisted in a begun unit never commit on their own (the unit owns commit/rollback), so a failure mid-use-case rolls back every earlier write — two writes are atomic together, and "commit after the first" cannot happen. Standalone repositories (the ports di injects) commit per write: fine for single-write flows, but two standalone calls are NOT atomic across calls. Inside a unit use ONLY the unit's repositories (`uow.X()`); mixing in a di repository breaks the unit's atomicity. The lifecycle + rollback semantics are pinned by `internal/infrastructure/sqlite/uow_test.go`; the consumption sketch lives in `orchestrator/README.md` ("Unit of work") and spec #6's Amendments §7. (#12/#17 are the first consumers.)

---

## 4. REQUIRED plan-impl reconciliations (cross-plan — fix these FIRST)

These are plan-level contradictions/gaps that **break production or compilation** if not reconciled. The specs are correct; the *plans* disagree with each other or with the corrected specs. Each plan's own review flags it; this consolidates them so they're unmissable.

| # | Issue | Where | Fix at plan-impl |
|---|---|---|---|
| **R1** | **Prompt-variable contradiction (PRODUCTION-BREAKING).** #7's extraction use case supplies `{{content}}` (maps `raw_content`→`content`), but #3's plan declares `{{offer}}`/`{{company}}` for extract_offer/extract_company/detect_language — and #3's canonical vocabulary doesn't even list `content`. Under #7's fail-fast "declared-but-unsupplied" rule, **every real extraction call fails** while #7's `{{content}}` fixtures stay green. | `docs/plans/3.config_and_prompts.md` (L631 + the prompt templates) vs `docs/plans/7.ai_extraction_structuring.md` (L535/L553) | Align the extraction prompts' declared variables with what #7 supplies: either #3 declares `{{content}}` for extract_offer/extract_company/detect_language (+ adds `content` to the canonical vocabulary), or #7 supplies `offer`/`company`. The `draft_email` prompts are already aligned (#3's BD #5 declares separate `{{profile}}`+`{{cv}}` matching #20). |
| **R2** | **#11 redirect-safety gap (ToS/BAN-RISK).** #11's plan L1031 says "redirects follow (net/http default)" — the OLD blind-follow behavior. The corrected #11 spec REQUIRES redirect-safety (the gate must not blindly follow into an unauthorized scope); #16's F12 no-profile-scraping boundary depends on it (#16's plan has `TestRedirectToProfileIsNeverFollowed` with a dependency Guard on #11). | `docs/plans/11.connector_framework_bot_avoidance.md` (L1031) | Add a redirect-safety task to #11's plan (a redirect policy in the HTTP gate — don't blindly follow into an unauthorized scope; assert via a 30x-to-profile fixture). #16's plan Guard will catch it if missed, but #11 should own it. |
| **R3** | **#6 ContentHash field/method collision (WON'T COMPILE).** #6's plan declares BOTH a `ContentHash *string` field AND a `ContentHash()` method on `domain.Offer` — Go forbids both. #12 consumes the *method* and adapts. | `docs/plans/6.storage.md` (domain.Offer) | Pick one: the field OR the method (or rename the method, e.g. `ComputeContentHash()`). #12's plan already adapts to the method — confirm which lands. |
| **R4** | **#13/#14/#15 daily-cap defect (R1 in those reviews).** The `runPace`/daily-cap test has a multi-page-vs-single-page issue inherited across the three connector plans (#13 → #14 → #15). | `docs/plans/13.infojobs_connector.md`, `14.tecnoempleo_connector.md`, `15.indeed_connector.md` | Fix the daily-cap/runPace test consistently in all three (the defect is shared; fix the root once). |
| **R5** | **#18 held-`mark_offer_applied` target not persisted (SILENT NO-OP).** #18's plan Task 5 resolves the held row by "the row whose target offer matches," but #10's intake + #6's `action_proposals` persist **no target** (payload `{}`; no target column) → the resolution silently no-ops and resolved items never leave the held count. | `docs/plans/18.review_interface_cli.md` (Task 5) vs #10/#6 | Coordinate #10/#17 to persist the target (e.g. payload `{"offer_id":N}`), or adopt #18's OQ-8 alternative (the row stays `skipped`; the offer's status is the record). |
| **R6** | **#20 `ResolveDraftLanguage` low-confidence threshold (UNFLAGGED hidden assumption).** The plan's own test requires a low-confidence threshold that is pinned nowhere. | `docs/plans/20.email_draft_generation.md` | Pin the threshold (a #3 setting or a named constant) — it's required by the plan's test but currently unpinned. |

---

## 5. Consolidated plan-impl flags (confirm at implementation)

Every spec flags its open questions "to confirm at plan-impl time"; every plan collects its assumptions in a "Builder decisions" section. The product owner is absent, so **each is assumed + flagged — confirm or flip as needed**. The highest-attention items per spec:

- **#1/#2 (foundations):** the EnginePort return-shape seam (#2 returns `domain.NormalizedJob`, not `Offer` — the engine can't know Offer identity); the gRPC address wire-form + the architecture-test scan roots (#2 plan-review flagged 2 test-correctness findings).
- **#3 (config):** the 5 required pre-impl fixes in its plan-review (a reasoning-field gap, daemon-bounds validation, a HashMap-vs-struct inconsistency, two cross-task test/fixture breakages, a forward-compat decision); the model id (`qwen4` — must match what strata serves); the rate-limit defaults (conservative placeholders, tuned per-portal in #13–16).
- **#4 (profile):** the 2 test-code blockers in its plan-review (an `os` import inside `internal/domain/` violates #2's purity rule → relocate; a self-contradictory sentinel assertion → delete); the schema example (add certifications/salary-flexibility/notice-period/visa if wanted).
- **#5 (model client):** the strata wire-shape probe (confirm the exact request/response shape against the local strata); the streaming-usage test gap.
- **#6 (storage):** BD-1's offline-dependency gap (the proxy-dependent driver + CGO fallback — `glebarez`/`modernc` not in the module cache); the 6 recommended improvements; the ContentHash collision (R3).
- **#7 (extraction):** the 3 plan-review blockers (Task-3 drop arithmetic; missing test anchors incl. `offer_without_company`; the cross-plan prompt contradiction R1).
- **#8 (scoring):** the classify-orphan decision (#8 does NOT consume the `classify` task — the pre-filter reads normalized offer fields; revive-path flagged); the score-bar default (70/100 — controls how many drafts auto-propose overnight; tune later); the `role_focus_miss` softening (a Java-only role still weighs via the model — "your CV says the final truth").
- **#9 (research):** the swapped expected-value vector in a Task-5 test (EmailUnsourced/EvidenceMissing — a one-line fix); the F12 free-mail blocklist (a starting constant; refinement = a deliberate spec change).
- **#10 (allowlist):** the 2 recommendations (Task-3 profile/CV→GateContext wiring; Task-11 NotFoundError-branch/unknown-kind arm).
- **#11 (connector framework):** the 5 pre-impl fixes F1–F5 (robots-token test expectations; a false #6 premise breaking compilation; `di` not exposing Load/View; gzip disabling transparent decompression; the restart-budget invariant needing a consumer obligation) + the redirect-safety gap (R2).
- **#12 (ingest):** the 2 plan-review blockers (the escalate-once-to-render precondition contradicts #11's ClassifyResponse mapping a 2xx JS-shell to SignalOK; the kind-fallback synthesizes a generic `content_not_extractable` that swallows the engine's `content_too_large`).
- **#13–16 (connectors):** the title-trap (the post-filter MUST match on position/title — #13's plan prose said "no title matching" but its code/spec correctly match; #14–16 avoid it); the R1 daily-cap defect (R4); the per-portal connection method (API/HTTP/Playwright) + rate limits + terms review are **investigation-not-assumption** at impl time (you provide valid accounts); #15/#16 fetch-time location scoping (Indeed/LinkedIn are global — scope at fetch to avoid burning the scarcest budget).
- **#17 (daemon):** Task 2's `ApplyDisposition` maps score-path `shortlist→shortlisted`, contradicting spec req 8's hold posture + the plan's own Task 4 (local fix); the shortlist-drain ambiguity (auto-executing `shortlist_offer` can drain #18's queue — the plan pins the spec's auto-execute + flags the HOLD recommendation); the cycle-composition / checkpoint-schema / research-trigger / persistent-engine-posture builder decisions.
- **#18 (review CLI):** the held-`mark_offer_applied` target (R5); the conditional `UpdateStatus` + the #17 coordination (#6's Upsert preserves status on coalesce); the #21 decline dependency (must land for production `review decline`).
- **#19 (tracking):** the "concurrent daemon writer" misnomer; the "#18 consumes via the port" overstatement; the company-derived discretion flag (no contact-level column); the Go `daemon` settings materialization coordination (#2 left it unmaterialized).
- **#20 (drafting):** the `ResolveDraftLanguage` threshold (R6); the `cv` coordination (BD 14 — #3's plan BD #5 already pre-resolves it by declaring separate `{{profile}}`+`{{cv}}`); the echo-comparison-semantics divergence; the stored-language-authority clarification.
- **#21 (approval/send — SAFETY-CRITICAL):** the double-send window (BD 8 — real, mitigated by the single-owner CLI; the strict fix is correctly deferred as a #6 amendment); the F12 re-check's contact role/evidence input availability (BD 21 — a thin cross-spec coordination thread); the `contact_not_linked` #21-side reason code (BD 9 — extends #9's enum); the #3/#2 `smtp` settings materialization (BD 20); the `--editor` temp-file format.
- **#22 (graph):** the `OfferRepository.List` overlap with #18 (reuse-if-landed — confirm which lands first); the domain/dto node split; the membership filter (OQ-11 — include all by default).
- **#23 (GUI — LATER PHASE):** the config *display* surface is unowned (#3 OQ-10 defers it; #2 lands only validate-only) — extend the deferral flag; the `ListDrafts`/`DraftDetail`/`DeclineDraft` method-name collision between Tasks 3/4; the entry-point/build-isolation decision (OQ-1 — a same-module `gui` subcommand drags Fyne into the v1 build).
- **#24 (deployment):** the profile/CV mount mechanism (clarify so a naive whole-dir mount can't violate the engine-never-mounts invariant — the plan's guard catches it); the approach A/B + strata-bind decision (OQ-1 — load-bearing); the lock mechanism (OQ-12 — restart-safe, no deadlock).

---

## 6. Deferred contingent amendments (flagged, NOT landed — decide at impl)

These were deliberately **not** landed (they're contingent on per-portal investigation or owner preference). They stay flagged:

- **#3 connector credential-shape amendments** (#13–16 OQ-2): whether a portal turns out public (no username/password env-pair) may require a #3 schema amendment. Depends on the per-portal connection-method investigation.
- **#6 `disposition` column** (#18 OQ-4): the one-queue default stands (shortlist/needs_review both park at `evaluated`; score + score_rationale inform; the owner is the final gate). A discrete `disposition` column is a contingent #6 amendment.
- **#2 `graph` subcommand** (#22 OQ-1): the graph is exposed via `HandleQuery` (consumed by #18/#9/#17); an optional dedicated `graph` CLI is a #2-skeleton extension, flagged not landed.
- **#6 draft `disposition`/events table** (#19 OQ-5/OQ-8): the single-contact-row default stands (YAGNI); a multi-touch events table is a contingent #6 amendment.
- **#6 send-claim/in-flight marker** (#21 OQ-8): the residual cross-process double-send window is honestly flagged; a claim/in-flight marker would be a #6 amendment, not assumed.
- **#1 transient Rust `JobStore` retirement** (owner decision 2026-12-30, review finding 3): the engine's in-memory store is unbounded by design (tens of KB per portal-scale night) and is a Feature-1 parity artifact + test observation seam. **#6's spec/plan do not currently mention it** — when #6 lands Go/SQLite as the durable store, its implementer must decide cap-or-remove the Rust store (removal is the owner's stated preference once offers are stored in SQLite). The store's doc comment carries the same flag.

---

## 7. Where to start implementing

The plans are written against the **planned state** of their predecessors (the repo still holds only the flat Feature-1 Rust normalizer in `engine/src/lib.rs`). Build in dependency order (#1 → #24); each plan's header lists its dependencies + the atomic task-ordering. The first real milestone is **#13 (InfoJobs connector)** — the first point the app reads *real* job offers. The full system is functional only when all 24 land (per the owner: "once all plans are implemented it should be functional — I leave it working in the morning and have my results at night").

**Final goal (the app's purpose):** a software-developer job at or above the configured salary floor, remote/hybrid, Vigo area — discovered autonomously (max exploration of Spain/EU + US startups beyond LinkedIn), scored against your profile, with personalized language-matched (ES/EN) outreach drafts that you explicitly edit + approve + send (never automatic), while never targeting your current employer or its providers/affiliates (discretion).

---

*Prepared as the capstone of the 24-spec reviews/plans phase. All 24 specs corrected + coherent; all 24 plans produced; all 48 reviews written. Skipped/unchecked: no code was written or run, no git, no live network/portal/model/SMTP/docker calls (spec/plan/review phase only). Material risk: the plans assume their predecessors land first — if a predecessor renames a port or signal type, the contract-pinning tests need the identifier reconciled (the mappings/contracts are unaffected). The §4 REQUIRED reconciliations must be done first at implementation.*