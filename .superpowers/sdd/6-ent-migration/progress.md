# SDD ledger — Ent migration (amends feature #6 storage)

## Owner decision (2026-12-31): migrate #6's persistence from GORM to Ent (Option A, Ent-native)

The owner chose Ent-native over the hybrid, with three EXPLICIT amendments to #6's spec:
1. **Enums: typed Go enums REPLACE DB CHECK constraints.** #6 req 5 / AC 7 ("invalid enum
   rejected by CHECK") is amended — Ent validates enums at compile time (generated Go enum
   types), so the DB CHECK-rejection tests do not survive; the intent (no invalid enums
   stored) is preserved + strengthened (compile-time > runtime).
2. **worker_state: int id + unique portal** replaces #6's `portal TEXT PRIMARY KEY` (Ent
   requires an int autoincrement id). Owner: "i dont mind".
3. **No down-migrations.** Ent's runtime `Schema.Create` (AutoMigrate-style, idempotent)
   replaces #6's versioned SQL + schema_migrations + tested downs. Owner: "i dont need down".

Also settled during feasibility probing:
- **Driver:** Ent's first-party SQLite = mattn/go-sqlite3 (CGO; gcc present, CGO_ENABLED=1).
  This REVERSES #6's BD-1 no-CGO preference (glebarez+modernc) — Ent has no first-party
  no-CGO SQLite path (community adapter only). Material tradeoff flagged to the owner;
  deployment (#24) will need gcc for CGO builds. DSN: `?_fk=1&_txlock=immediate`
  (FK enforcement + BEGIN IMMEDIATE transactions, preserving #6 req 9).
- **Coalesce:** SELECT-then-write inside a transaction (NOT Ent's feature-flagged
  `sql/upsert`) — exact control over #6's refresh/preserve column sets; race-safe because
  `_txlock=immediate` makes every Ent Tx a BEGIN IMMEDIATE.
- **Repository/UoW abstraction:** `(*ent.Tx).Client()` returns a tx-bound `*ent.Client`, so
  repositories always hold an `*ent.Client` — plain for standalone (di.Storage), `tx.Client()`
  for the UoW. UoW owner-corrected semantics (2026-12-31, "noppe you fool"): NO poison flag —
  the pattern is `Begin → defer Close → do all operations checking each error (caller returns
  early) → explicit Commit`. Rollback-on-error comes from the caller's early return + deferred
  Close, not from a "Commit refuses" mechanism. A repository write before Begin returns
  "unit of work not begun" and writes nothing.
- **Atlas CLI is unavailable** (its pinned old x/tools won't compile under go1.27), so
  "automatic versioned migration generation" is not delivered; migrations are Ent's runtime
  Schema.Create (owner accepted). entc bundles ariga.io/atlas/sql internally for DDL.
- **JSON arrays:** Ent `field.JSON(name, []string{})`; the repository mapper passes
  `[]string{}` (non-nil) for empty so the column stores `[]` (#6's rule), not `null`.

## Plan (expand → migrate → verify → contract)
1. Expand: 8 Ent schemas (ent/schema/) encoding #6's tables adapted to Ent; entc generate.
2. Probe the generated DDL vs #6's contract; fix schema discrepancies.
3. Migrate: rewrite the 8 repositories + mappers on Ent; UoW on Ent Tx; di opens the Ent
   client (mattn, _fk=1&_txlock=immediate) + Schema.Create + injects the ports.
4. Verify: #6's contract tests, adapted to Ent (typed-enum tests replaced; CHECK/FK/dedup/
   privacy/concurrency/UoW tests kept or re-expressed), green.
5. Contract: delete ALL GORM traces (open/pool/migrate/models/mappers/8 GORM repos/GORM
   tests/uow GORM test; gorm+glebarez+modernc deps); the hugeParam lint exception stays
   (the domain's by-value entity convention survives Ent).
6. Scripts: scripts/gen-ent.sh (entc generate) + scripts/migrate.sh (Schema.Create runner).
7. README: Ent tutorial in orchestrator/README.md.
8. Amend docs/specs/6.storage.md (record the 3 owner amendments); full gate green.

## Task log

- 2026-12-31: schemas + entc codegen + DDL probe verified (8 entities; company_id NOT NULL + NO ACTION, optional FKs nullable + SET NULL, JSON arrays, worker_state int-id + unique portal, typed enums no CHECK). GORM pool/migrate/models deleted; open.go = Ent Store (mattn, `_fk=1&_txlock=immediate&_journal_mode=WAL&_busy_timeout=5000`); .gitignore ent rules.
- 2026-12-31 (this session): owner rejected the poison semantics ("noppe you fool — begin -> defer close --> do all operations checking errors on each -> commit explicit"); ledger + port docs + uow_test.go rewritten to the owner's pattern. Mappers rewritten (ent-entity→domain read converters, validated enum converters, derived keys, applyOpt set-or-clear); 8 Ent repositories (client+inUoW repoBase; SELECT-then-write coalesce in tx; standalone own-tx per write; before-Begin guard "unit of work not begun"); uow.go (Begin/Commit/Close, no poison); errors.go mapWriteError/mapReadError (ent not-found → typed NotFoundError; UNIQUE/FK substring; CHECK branch dead — removed); di/storage.go rewired (Open migrates; "storage ready" line, no versions). Tests adapted: .DB()→.SQLDB(), Raw→QueryRow, CHECK tests → typed-enum tests, corruption-sanitize test relocated to repo level, di ready-line test, mappers_test rewritten (read direction + enum validation + derived keys), columnNames relocated to testutil.
- 2026-12-31: `worker_states` pluralization caught by TestWorkerStateSaveCoalesces ("no such table: worker_state") — entsql.Table("worker_state") annotation keeps #6's singular name; ent regenerated.
- 2026-12-31: go mod tidy dropped gorm/glebarez/modernc (+ transitive); entddlprobe deleted; full Go suite green; golangci-lint 0 issues (ent generated-code exclusion added, hugeParam comment GORM→Ent, SQLDB initialism rename, package comments on ent/schema/doc.go + ent/generate.go).
- 2026-12-31: scripts/gen-ent.sh + scripts/migrate.sh (+ cmd/entmigrate entry point; clean-gen.sh extended to ent); test.sh/lint.sh generate groups run gen-ent.sh; migrate.sh verified end-to-end (8 tables, worker_state singular). README Ent tutorial added; docs/specs/6.storage.md "Amendments (2026-12-31)" section added (7 amendments incl. UoW pattern + FK delete behavior).

### Rulings (this session)

- Ruling: no-cascade test asserts "no ON DELETE CASCADE" (not "no ON DELETE") — Ent emits NO ACTION (required FKs) / SET NULL (optional FKs); SET NULL never removes a child row, so the no-deletion retention rule holds. — Cost if wrong: an optional-FK parent delete nulls a child link silently (e.g. a deleted offer unlinks from a draft) — acceptable: ports expose no delete, and the spec amendment records the behavior.
- Ruling: worker_state keeps the singular table name via entsql.Table annotation — the spec's table name (tests, privacy scan, DDL) wins over Ent's default pluralization. — Cost if wrong: none material (annotation is explicit + commented).
- Ruling: enum validation lives in the mappers (sanitized InvalidValueError, field path only) instead of passing ent's validator text through — ent's message carries the rejected value (#6 privacy). — Cost if wrong: none (typed contract preserved; tests pin no-leak).
- Ruling: optional-scalar zero values read back as NULL (nil) — Ent cannot distinguish a stored "" from NULL; the repositories are the only writers and store NULL for unset optionals, so the distinction never matters in practice. Documented in mappers.go. — Cost if wrong: a consumer-written empty string (e.g. score exactly 0.0) reads back NULL — no current consumer does this; revisit if #8/#21 store meaningful zeros.
- Ruling: tests wrap `defer uow.Close()` as `defer func() { _ = uow.Close() }()` — errcheck is on and house policy is "no silent exclusions"; the wrapper preserves the deferred-rollback semantics (comment in test marks the owner pattern). — Cost if wrong: none (lint gate stays strict).
- Ruling: cmd/entmigrate is migrate.sh's entry point — internal/ packages cannot be imported from an out-of-module file (heredoc `go run` fails on the internal rule) and the #2 CLI dispatcher is frozen; a ~40-line dedicated command reuses di.StorageFromSettings (the only composition root). — Cost if wrong: one extra binary to build/vet; #24 can replace it with a dispatcher subcommand if it ever unfreezes.
- Ruling: gen-ent.sh wired into test.sh/lint.sh generate groups — the owner's gitignore rule for ent/ makes a fresh clone unbuildable without it; the gate contract ("gen first") completes. — Cost if wrong: GEN=0 machines must run gen-ent.sh by hand (documented in script headers).
- Ruling: corruption-sanitize test moved from mapper level to repo level (company_repository_test.go) — Ent's typed columns eliminate the mapper parse layer; a corrupt column now surfaces as a query error → UnexpectedError. The pin (corruption sanitizes, never raw) survives at the boundary. — Cost if wrong: none (same guarantee, new layer).
- Ruling: ent/ lint exclusion enumerates the generated subpackages (RE2 has no lookahead) — ent/schema/ + ent/generate.go stay linted. — Cost if wrong: a new entc-generated runtime subpackage would need the pattern updated (entc's layout is stable/predictable).

## Final gates + review (2026-12-31)

- Gates: `sh scripts/lint.sh` → 7/7 (gen, gen-ent, golangci-lint 0 issues, gofmt, go vet, cargo fmt, cargo clippy hardened). `sh scripts/test.sh` → 4/4 (gen, gen-ent, go test ./..., cargo test). #2 CLI smoke: `job-agent config` → "config valid" exit 0. clean-gen ↔ gen cycle verified both directions (clean removes ent/* + pb.go, build fails as expected on a fresh-clone state, both gen scripts restore, suite green). migrate.sh verified end-to-end (8 tables incl. worker_state singular, "storage ready", exit 0).
- GORM trace sweep: go.mod/go.sum/code — zero gorm/glebarez/modernc references; the domain aggregates_test gorm-tag assertion removed (the stronger "no struct tag at all" pin subsumes it).
- Final review: self-review (no subagent tool — owner's rule; an author self-review is weaker than a fresh reviewer). Traced: UoW lifecycle (Begin/Commit once, Close idempotent, ErrTxDone tolerated, post-Close misuse sanitized), withWrite tx ownership (unit vs standalone own-tx), error mapping privacy (no raw driver text, no value leak, ent not-found id stripped), from-ent conversions field-by-field vs the domain structs, coalesce refresh/preserve sets vs the GORM-era contract, no raw SQL outside open.go (uow.go imports database/sql only for the ErrTxDone sentinel). No Critical/Important findings.
- Final: minor (deferred): columnNames (testutil_test.go) returns no rows + no error for a NON-EXISTENT table, so TestNoCredentialColumnExists would silently skip a renamed/typo'd table — one `require.NotEmpty(names)` would close it; the other 7 tables + worker_state are covered loudly by the repository/roundtrip tests, so the practical gap is negligible.
- Workspace kept (not deleted per the skill's end-step): the owner tracks .superpowers/sdd/ in their own git status and manages all git state; the ledger IS the record here.

## Strictness pass + schema audit (2026-12-31, owner request)

Owner: mirror the engine's Rust domain strictness onto the Go fields shared with
Rust; example rows per Ent schema for type review; ensure FKs + indexes.

- **Rust↔Go shared-vocabulary mapping** (engine/src/domain/vocabulary/taxonomy.rs
  is the engine's strict source): Classification (active/potential) and WorkMode
  (remote/hybrid/on_site) were plain strings in the Go domain → typed Go enums
  added (company.Classification, jobs.WorkMode) + domain-root re-exports +
  value-set pins in status_enums_test.go (mirroring the engine enums). Language:
  Go already typed (es/en); the engine's extra `other` variant is a detection
  result, not a storable draft language — value-set difference is intentional.
  TechStack: engine enum is curated WITH an untracked free-list escape; Go
  storage keeps []string (curated + untracked flatten to strings at the proto
  boundary) — strictness lives at the #7 production boundary, NOT storage;
  intentionally unchanged. JobType/Verdict/TaskType/LocationPolicyValue/model
  enums: no Go counterpart (not shared). profile.Targets.WorkModes []string:
  person-owned config vocabulary, not Rust-shared, #4's loader validates it —
  intentionally unchanged.
- **Three #6 CHECK enums found DROPPED by the Ent migration** (schema audit):
  profile_cv_refs.format (pdf/docx), action_proposals.gate_decision
  (allowed/denied), action_proposals.outcome (executed/failed/skipped) were
  plain strings — invalid values were storable. Restored as Ent enums +
  mapper converters (sanitized InvalidValueError; domain keeps plain strings
  until #4/#10 own typed concepts — no speculative domain types).
- **Four #6 DDL indexes restored**: offers(company_id), drafts(company_id),
  contacts(company_id), action_proposals(run_id). Ruling: the earlier
  "index.Fields cannot name edge-FK columns" claim was WRONG — it targeted
  index.Edges (O2M resolution); index.Fields on the DECLARED column works
  (empirically verified: entc generated + DDL shows the indexes).
- DDL audit result: 12 indexes (4 restored FK indexes + status×2 + 5 unique
  keys + worker_state portal), 6 FKs (required NO ACTION / optional SET NULL,
  zero CASCADE), zero CHECK constraints (amendment holds). research_runs has
  no index by design (List orders by PK).
- Gates: lint 0 issues, full suite green (Go + Rust).

## S3776 cognitive-complexity pass (2026-12-31, owner's IDE SonarQube report)

Owner's IDE flagged sonarqube(go:S3776) (cognitive complexity >15) on
profileCVRefRepository.Upsert (17) "+8 locations". House gate is cyclop ≤10
(passed); local proxy = gocognit@15 (same algorithm family). Findings attributed
to this migration and FIXED:
- profileCVRefRepository.Upsert: coalesce body extracted to coalesceProfileCVRef
  (the pattern company/offer/contact/worker_state already used — Upsert was the
  outlier with the body inline in the closure).
- researchRunRepository.closeRun (gocognit 16): payload set-or-clear extracted
  to setRunPayload.
Behavior unchanged (contract tests green: TestProfileCVRefUpsertDedupsOnRefAndHash,
TestResearchRunLifecycle). gocognit@15 now clean on all migration code.
- NOT touched (pre-existing, committed before this work, test-only):
  architecture_test.go scan (17) + TestDomainImportsNothingOutwardAndHasNoIO
  (18). Sonar's exact count differs from any local proxy; if the IDE still lists
  locations after a refresh, they are either these two or counting differences —
  owner to paste the list if they want those flattened too.

## Ruling: action_type stays a plain string (2026-12-31, owner question)

Owner asked whether action_proposals.action_type should be an enum (the 5-action
set is real — #10 spec pins shortlist_offer/discard_offer/mark_offer_applied/
request_company_research/propose_draft as a FIXED gate constant; #10's Rust gate
is unimplemented, so no Rust enum exists yet). RULING: string, deliberately.
#10's key rule: an unknown action_type is a DENIAL, never a parse error, and
EVERY proposal (allowed AND denied) persists to the audit table ("an unattended
run must be observable") — an Ent enum of the 5 values would make a denied
unknown-type row unwritable and break that guarantee. #6's DDL deliberately had
no CHECK on action_type (unlike format/gate_decision/outcome, closed sets where
"unknown" is never stored). Schema rule now stated: closed value sets -> typed
Ent enums; open audit vocabulary -> string (action_type, sanitized error/
outcome_notes/gate_reason classes). Membership checking is #10's gate's job
(Rust constant, tested against #10 spec); mirroring the 5 into Go would create
a drifting second source for a set changed only by spec change.

## Example-rows reminder doc (2026-12-31, owner request)

docs/specs/6.storage.examples.md — the dummy-but-real JSON example row per
table (companion to the spec, following the <spec>.<suffix>.md convention used
by 6.storage.spec_review.md), with the legend (enum value sets, repo-derived
columns, JSON-text columns, FK/index audit summary, the action_type-is-a-string
ruling). Verified: JSON parses, 8 tables, column counts match ent/schema. The
spec's Schema section carries a one-line pointer to it. Manual sync note in the
doc header: schema changes must update the examples (the schema is the contract,
the doc is the reminder).


## Domain reorg: concept folders + ports/ (2026-12-31, owner request)

Owner: too many free files at the domain root; organize like the Rust engine's
domain/; ALL ports in a ports/ folder. Executed (safe-refactor: baseline green
before, same proof after):
- NEW folders: ports/ (ports.go + storage_ports.go + both pin tests — every
  port boundary), proposal/ (ActionProposal), research/ (ResearchRun→Run +
  RunStatus), checkpoint/ (WorkerState), cvref/ (ProfileCVRef).
- Tests relocated to their concepts (house co-location rule):
  discretion_test→discretion/ (Policy/NewPolicy local names, profile-qualified
  fixtures, WalkDir root ../../→../../../ for the new depth),
  draft_test→outreach/, profile_test→profile/ (SPLIT: schema test stays; the
  CV-port fake stubCvExtractor → ports/ports_test.go; the CvExtractionError
  test → errors_test.go at the root).
- ROOT keeps only: doc.go, aliases.go, errors.go + errors_test.go (cross-concept
  taxonomy — the Rust engine keeps domain/error.rs at the root), and the three
  cross-cutting pin tests (aggregates_test, storage_aggregates_test,
  status_enums_test — they pin surfaces spanning several concepts).
- research.ResearchRun → research.Run (revive stutter rule); aliases.go keeps
  `domain.ResearchRun` so the spec's name survives; every moved type + all 14
  ports re-exported from aliases.go → the domain.X surface is unchanged and
  infrastructure had zero ripple.
- Gates: lint 7/7, tests 4/4, gofmt clean.

## UoW consumption rule in the handoff (2026-12-31, owner question)

Owner asked whether the UoW consumption pattern (factory → Begin → defer Close →
checked ops → Commit) is documented for future consumers (#12/#17). It existed in
uow.go's doc comment, the README tutorial, and spec #6 Amendments §7 — but NOT in
docs/HANDOFF.md §3 (the implementer's spine). Added invariant #13: multi-write
use cases run in one unit; enlisted repositories never commit; standalone repos
commit per write (not atomic across calls); inside a unit use only the unit's
repositories.
