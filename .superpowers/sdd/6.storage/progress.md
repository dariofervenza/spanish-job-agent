# SDD ledger — plan: docs/plans/6.storage.md

Mode: inline execution (executing-plans), NO subagents (owner instruction), NO git commands
(owner manages sources; every change stays uncommitted on disk). Commit steps are skipped;
this ledger + the test runs are the record. Final review = SELF-review (owner forbade
subagents) — weaker than a fresh reviewer; owner decides if enough.
Spec (authority): docs/specs/6.storage.md (corrected: nullable external_id + source-scoped
content_hash). Reviews: docs/reviews/6.storage.{spec,plan}_review.md.
Tests: testify (owner instruction; house style) — the plan's plain-testing code is
translated with values/cases preserved exactly.

## Pre-flight conflict scan (plan vs repo state) + rulings

The plan (2026-12-29) predates the Go domain reorg (concept packages + aliases bridge),
the module move to orchestrator/ (HANDOFF §2), and the landing of #3/#4/#5. Rulings:

- Tasks 1/2 (domain layout) | Ruling: the plan's flat `internal/domain/*.go` file map is
  stale — aggregates map onto the concept packages: Offer→jobs/offer.go (replaces the #2
  sketch), Company→company/company.go, Draft→outreach/draft.go, Contact+ContactStatus→
  outreach/contact.go (supersedes Outreach/Status; outreach/outreach.go deleted). The four
  NEW aggregates (ResearchRun/WorkerState/ProfileCVRef/ActionProposal) live in the ROOT
  domain package — doc.go already names them reserved root aggregates and no concept home
  exists. Bridge updated accordingly (Contact→outreach.Contact; ContactStatus + Contact*
  constants replace Outreach*; NormalizeKey var). Cost if wrong: moving the four root types
  into a future concept folder is a trivial refactor (bridge shields consumers).
- Task 1 (HANDOFF §4 R3) | Ruling: Offer keeps the ContentHash() METHOD, no field (field +
  same-named method won't compile; #12 consumes the method; BD 18 says repositories recompute
  derived keys, so a consumer-set field would be meaningless). Plan tests that read
  `o.ContentHash` as a FIELD assert the DB column via SQL instead. Cost if wrong: a consumer
  wanting the stored hash recomputes via the method (identical value) or reads the column.
- Task 1 (NormalizeKey home) | Ruling: lives in jobs/offer.go, NOT the root domain package —
  root imports jobs (bridge), so jobs cannot import root (import cycle); jobs is the only
  DOMAIN consumer (ContentHash); infra mappers reach it through the bridge var
  (domain.NormalizeKey; precedent: NewDiscretionPolicy). Single implementation — no parallel
  normalizers (plan-review minor note). discretion.normalize stays separate (different
  contract: whitespace-collapsing matching normalization, #4-owned). Cost if wrong: jobs
  owns a helper its name suggests is generic.
- Task 2 (port names) | Ruling: ALL eight ports carry the Abstract* prefix
  (AbstractResearchRunRepository / AbstractWorkerStateRepository / AbstractProfileCVRefRepository /
  AbstractActionProposalRepository — the plan's table lists four without it; house convention
  per ports.go + #5's ModelClientPort→AbstractModelClient rename wins). Constructors mirror:
  NewAbstract<X>Repository. AbstractWorkerStateStore→AbstractWorkerStateRepository (BD 20);
  ports_test.go's five repo assertions are DELETED per Task 2 Step 4 — BD 20's "rename in
  ports_test.go" reading is the plan-review Finding 2 contradiction; deletion is correct
  (an empty fakeRepo cannot satisfy a method-surface port). Cost if wrong: cosmetic.
- Task 2 (kept ports) | Ruling: keep ALL six non-storage placeholders (plan named three;
  #4 landed AbstractCvTextExtractor / AbstractProfileSource / AbstractUnitOfWork after the
  plan was written). Only the five storage placeholders are deleted.
- Task 1 (Draft.Language) | Ruling: keep the named Language type (es/en, pinned by
  draft_test.go) instead of the plan's bare `string` — strictly better, zero test churn
  (untyped constants assign).
- All tasks (import paths) | Ruling: module path is
  github.com/dariofervenza/spanish-job-agent/orchestrator (HANDOFF §2 module move,
  2026-12-30); the plan's import paths lack /orchestrator. Fixed in every transcribed file.
- Task 14 (settings) | Ruling per BD 13: storage.path optional at the settings layer,
  required at composition (di.StorageFromSettings → *domain.ValidationError naming
  storage.path). #2's loader tests (configs without a storage section) stay green.
- Task 6 (unit of work) | Ruling: AbstractUnitOfWork stays EMPTY in #6 (plan logging
  section: "empty interface for now"); every repository write goes through withWrite = one
  BEGIN IMMEDIATE transaction per operation (spec: per-write autocommit forbidden ✓).
  Accumulate-until-explicit-commit semantics have no consumer yet (#17 is first) — not
  built now (speculative scaffolding). Cost if wrong: #17 adds the UoW surface when it lands.
- Tasks 10/14 (logging) | Ruling: implement the two log lines the plan's "Meaningful
  logging" section assigns that fit the pinned signatures — StorageFromSettings info
  "storage ready" (schema_version + migrations_applied) and RecoverStale warn (count +
  'interrupted') — each test-first. SKIP the withWrite rollback warn: the pinned signature
  carries no repository name, no task defines the reason-class derivation, and the typed
  domain error carries the information; #17's UoW owns boundary logging. Cost if wrong:
  rollback events are only visible via returned errors until #17.
- Tasks 4/7/9/12/13 (plan-review fixes folded) | Ruling: fold the review's recommended
  improvements — F1 six untested List methods (extend the round-trip test with one call +
  count/order assertion each), F3 vacuous trailing COMMIT in the IMMEDIATE test (replace
  with: fresh BEGIN IMMEDIATE on the other conn SUCCEEDS after the first commits, then
  ROLLBACK), F4 WAL sidecar (PRAGMA wal_checkpoint(TRUNCATE) before scanning the DB file),
  F5 AC9 "readers + a writer" (add a reader goroutine to TestConcurrentWritersWaitAndSucceed),
  minor note (assert Complete(id, "") stores NULL summary).
- §6 deferral (Rust transient JobStore) | Ruling: DEFER cap-or-remove. The owner's stated
  preference (remove) is conditioned on "offers are stored in SQLite"; #6 lands schema +
  repositories but NO producer writes offers yet (#12/#17 are the first writers). Removing
  now would break #1's normalization parity and its tests (the store is the di-observation
  seam) for zero gain. Revisit when the first offer-writing consumer lands. The store's doc
  comment already carries the flag (HANDOFF §6). Cost if wrong: the unbounded in-memory
  store persists a few more features — process-lifetime, tens of KB per portal-scale night.
- Task 3 (BD 1 driver pins) | Ruling: proxy REACHABLE (`go list -m -versions
  github.com/glebarez/sqlite` returned v1.0.0…v1.11.0), so the settled no-CGO pair
  (glebarez/sqlite + modernc.org/sqlite) is used; the CGO mattn fallback is not needed.

## Task log

Task 1: complete (no git — owner rule; tests: `go test ./internal/domain/` → ok, gofmt clean,
go vet clean, full `go test ./...` green). RED watched: 11 undefined symbols (ResearchRun,
WorkerState, ProfileCVRef, ActionProposal, ContactStatus, Contact*, ContentHash method,
NormalizeKey, typed errors). Implemented per rulings 1-3, 5-6: Offer/Company/Draft full
shapes in concept packages; Contact+ContactStatus supersedes Outreach/Status (outreach.go
deleted); four pipeline records in root domain; NormalizeKey in jobs + bridge var; method-only
ContentHash; errors.go += Duplicate/ForeignKey/InvalidValue/NotFound; aliases.go + doc.go
updated. Note: write tool dropped trailing newlines — gofmt -w applied (remember for later
tasks).

Task 2: complete (tests: `go test ./internal/domain/` → ok, gofmt/vet clean). RED watched:
4 undefined ports (the other 4 existed as empty placeholders — method-set assertion would
have failed them at runtime). Implemented per ruling 4: all eight ports Abstract*-prefixed
in storage_ports.go with consumer doc comments + the pinned conventions (ctx first, value
entities, id-ascending lists, NotFoundError, coalescing Upsert, typed errors, NO delete);
ports.go lost the five placeholders (AbstractWorkerStateStore→AbstractWorkerStateRepository);
ports_test.go lost the five repo assertions (plan-review Finding 2 / BD 20 contradiction —
deletion is correct).

Task 3: complete (tests: `go test ./internal/infrastructure/sqlite/` → 5/5 ok, gofmt/vet
clean, full suite green). RED watched: undefined Store/Open. Mechanism EMPIRICALLY proven on
glebarez/sqlite v1.11.0 + gorm v1.31.2 + modernc v1.23.1 (pins recorded in go.mod via go mod
tidy): second BEGIN IMMEDIATE fails BUSY while a write tx is open; fresh BEGIN IMMEDIATE
succeeds post-commit (plan-review Finding 3's replacement for the vacuous COMMIT assertion);
foreign_keys=1 on the pinned conn; WAL persists across close/reopen; busy_timeout=5000.
Implementation notes: (a) logger.New needs gorm's logger.Writer — used log.New(io.Discard)
wrapping at Silent level (Silent = nothing formatted; discard writer = belt-and-braces);
(b) gorm's db.DB() asserts ConnPool is *sql.DB — unusable after the pool swap; Store.sqlDB
comes from pool.DB instead. immediatePool uses a NAMED DB field (embedding would promote
(*sql.DB).Begin and re-open the deferred branch); immediateTx execs COMMIT/ROLLBACK on the
pinned conn, idempotent via a done flag. Compile-time assertions pin ConnPool/ConnPoolBeginner/
TxCommitter. Deferred minors (ruling 12 scope extended): per-item debug log lines (migration
detail, per-write counts, lock waits) — #17-era operator detail, untested by any task step.

Task 4: complete (tests: `go test ./internal/infrastructure/sqlite/` → 9/9 ok — 5 Task-3 +
4 migration; gofmt/vet clean). RED watched: undefined Migrate/CurrentVersion/Down. BD-2
EMPIRICALLY SETTLED: glebarez/modernc accept multi-statement Exec (0001_init.up.sql ran as
one Exec; no statement splitting needed). Plan transcription bug fixed twice: GORM's
Exec returns *gorm.DB (error via .Error) — the plan's database/sql-style (res, err) form
does not compile; every later task's transcribed Exec calls use .Error. Runner details:
schema_migrations is runner-owned (CREATE IF NOT EXISTS; init down drops it — round-trip
proves Migrate recreates it); unpaired up-without-down rejected for ALL migrations before
applying any; newer-version + script failures sanitized (version/name only, no SQL/paths);
Down is dev/test-only (DELETE row + exec down in one tx). Deferred minors (ruling 12 scope):
per-migration debug log lines.

Task 5: complete (tests: `go test ./internal/infrastructure/sqlite/` → 13/13 ok, gofmt/vet
clean). RED watched: undefined AllModels/converters. Rulings: (a) plan's `OfferStatusNew`
constant name → landed bridge name `OfferNew` wins (#2's names, pinned by status_enums_test);
(b) drift-check plan gap — GORM AutoMigrate's `autoincrement` PKs make SQLite create the
internal `sqlite_sequence` table (absent from the raw DDL; AUTOINCREMENT itself invisible in
pragma_table_info as the plan predicted) → inventory skips it alongside runner-owned
schema_migrations; (c) mapper round-trip identity holds for NORMALIZED inputs (nil arrays
store "[]" and read back []string{} — the spec's pinned JSON rule), test inputs normalized;
(d) TDD addition beyond the plan: mappers get their own internal test file (the plan left
converters untested until Task 6) — round-trip per entity + derived-key recompute + sanitized
decode failures. Models: human_touched int64 (no bool — DataTypeOf would drift), explicit
column/not-null/primaryKey/index tags, no CHECK/default/FK ownership (migration-owned).

Task 6: complete (tests: `go test ./internal/infrastructure/sqlite/` → 16/16 ok, gofmt/vet
clean). RED watched: undefined NewAbstractCompanyRepository. Plan test defect fixed: the
coalesce test's second input "ACME S.L." normalizes to "acme s.l." ≠ "acme sl" (would NOT
coalesce) → "ACME SL" (intent preserved). mapConstraintError: UNIQUE→DuplicateError,
FOREIGN KEY→ForeignKeyError, CHECK→InvalidValueError (field extracted from SQLite's
"CHECK constraint failed: table.column" message, entity fallback), anything else→
UnexpectedError — never raw driver text. withWrite lives on Store (open.go — the File Map
didn't name a home; it is the Store's transaction helper). Repository stamps created_at/
updated_at (BD 18); upsert reloads the row by the dedup key after ON CONFLICT (GORM does not
reliably return the rowid through DO UPDATE).

Task 7: complete (tests: `go test ./internal/infrastructure/sqlite/` → 23/23 ok, gofmt/vet
clean; the two concurrency tests ALSO run clean under `-race` — the immediatePool/immediateTx
mechanism is race-free). RED watched: undefined NewAbstractOfferRepository. The corrected
dedup contract is pinned by the 4-case matrix + the preserve-test; Ruling 2 applied: the
plan's `first.ContentHash` field assertions became DB-column assertions (sql.NullString /
LEN 64). Finding 5 folded: TestConcurrentWritersWaitAndSucceed now runs a reader goroutine
(repeated List) alongside the 4 writers. Plan transcription fixes: GORM Exec .Error form;
test inputs keep the plan's values otherwise.

Task 8: complete (tests: `go test ./internal/infrastructure/sqlite/` → 27/27 ok, gofmt/vet
clean). RED watched: undefined NewAbstractDraftRepository. Two plan transcription bugs fixed
in the test: `sent.SentAt.Time` (*time.Time has no .Time) → `*sent.SentAt`; missing ctx in
the invalid-enum test → context.Background(). Update persists the explicit mutable-column
list via GORM Select (zero values included — human_touched false, empty subject, NULL
offer_id); created_at/id never touched; missing id → NotFoundError via the reload.

Task 9: complete (tests: `go test ./internal/infrastructure/sqlite/` → 30/30 ok, gofmt/vet
clean). RED watched: undefined NewAbstractOutreachRepository. First-wins coalesce (BD 8) +
lifecycle/tracking preservation pinned; status/evidence defaults set explicitly before
Create (contacts.status has NO DB default — GORM zero-skip would violate NOT NULL).

Task 10: complete (tests: `go test ./internal/infrastructure/sqlite/` → 34/34 ok, gofmt/vet
clean). RED watched: undefined NewAbstractResearchRunRepository. Review minor note folded:
Complete(id, "") stores NULL summary (asserted). Ruling 12's second log line implemented +
test-first: RecoverStale warns with count + 'interrupted' class (only when count > 0 — a
green run logs nothing). closeRun uses map-based Updates (empty-string→NULL without GORM
zero-skip); Start returns the model directly (GORM sets the autoincrement id on plain
inserts — no reload needed).

Task 11: complete (tests: `go test ./internal/infrastructure/sqlite/` → 39/39 ok, gofmt/vet
clean). RED watched: undefined NewAbstractWorkerState/ProfileCVRef/ActionProposalRepository.
WorkerState.Save upserts on the portal PK refreshing cursor/token_bucket/last_run_at as
supplied + stamped updated_at; '#cycle' reserved row round-trips (BD 4). ProfileCVRef
coalesces on (ref, sha256) preserving first_seen_at; no-CV-text proven by column inventory.
ActionProposal Create stamps created_at; denied/non-run rows keep NULL run_id/outcome/
gate_reason.

Task 12: complete (tests: `go test ./internal/infrastructure/sqlite/` → 43/43 ok, gofmt/vet
clean; no production code — pins only, as the plan states). Plan defects fixed:
TestDeletingReferencedCompanyFails seeded NO child row (deleting an unreferenced company
succeeds — the test would fail by construction) → now Upserts an offer first; the
round-trip's `gotOffer.ContentHash == nil` clause is impossible under R3 AND inverted (an
id-less offer stores a NON-NULL hash) → replaced with a SQL content_hash-survives check.
Finding 1 folded: six List-surface methods exercised + a second run for a real id-order
assertion on ResearchRun.List. Optional schema-level no-cascade pin added
(TestNoCascadeInSchema). Plan's discrimination check DONE: with BOTH FK pragma layers
disabled (DSN + BeginTx — belt-and-braces, so one alone keeps FK on), the FK tests FAIL →
restored → green again. The tests are not vacuous.

Task 13: complete (tests: package 45/45 ok, gofmt/vet clean; pins pass immediately — pin
task, no production code, as the plan states). Plan defects ruled: (a) the credential-word
list's "token" collides with the schema's own normative worker_state.token_bucket (#11
rate-limit state, OQ-10) → exactly that column exempted with a comment; (b) plan-review
Finding 4 folded: PRAGMA wal_checkpoint(TRUNCATE) before scanning the DB file.
captureOutputs = temp-file swap (pipes race; files don't). Which half discriminates (the
plan asked for the record): the column-inventory half is the real discriminator (fails the
moment a credential column is added); the sentinel half guards direct-write leaks (GORM's
silent logger + no bound-value logging mean even Info-level GORM logging would not emit
sentinels — the plan itself acknowledges this).

Task 14: complete (FULL GATE: `go test ./...` all 11 packages ok — 136 top-level tests;
`gofmt -l .` clean; `go vet ./...` clean; `golangci-lint run ./...` **0 issues**).
settings.StorageSettings + loadStorage (optional at this layer, required at composition —
BD 13) + 3 settings tests; di.Storage + StorageFromSettings (open → migrate → inject the
eight ports; "storage ready" info line with schema_version + migrations_applied; empty path
→ ValidationError naming storage.path; Compose untouched per BD 12) + 3 di tests.

Lint ruling (house gate vs plan convention): gocritic hugeParam (performance tag, 80-byte
default) flagged 20 sites — the spec's entity shapes (88–280 bytes) pass by value per the
plan's pinned port convention. Ruling: documented config exception in .golangci.yml
(hugeParam sizeThreshold: 300 — still flags genuinely enormous parameters) over (a) a
~60-site pointer refactor (would change the plan's pinned by-value port surface AND add nil
failure modes value semantics don't have) or (b) 20+ nolint comments (no house precedent;
"no silent exclusions" spirit). Cost if wrong: an accidental >300-byte by-value parameter
slips lint (egregious anyway). Remaining lint fixed properly: cyclop Migrations →
parseMigrationFile extraction; unnamedResult → named results; rangeValCopy ×4 → index loops;
errcheck ×8 (tests) → explicit `_ =`; staticcheck QF1011 ×8 → explicit-conversion pins
(`var _ = domain.X(storage.Y)` keeps the compile-time pin).

Final review: self-review (no subagent tool — owner forbade subagents). Weaker than a fresh
reviewer; the owner decides whether that is enough. Package = the full on-disk change set
(no git → no diff range). Checks run: DDL fidelity vs the spec Schema block (8 entity tables,
6 indexes, 0 ON DELETE in DDL — the single grep match is a comment; every UNIQUE/CHECK/
DEFAULT/REFERENCES verified); mapper round-trip pins STRENGTHENED with distinct per-field
values (the first pass used identical timestamps — a transposition-blind gap the self-review
found; strengthened pins pass → mappers carry no transposition); a stray blank line in
pool.go's pragmas (sed artifact) removed; the "storage ready" log line pinned
(TestStorageCompositionLogsTheReadyLine — the line landed BEFORE its pin: recorded as a
deviation from ruling 12's test-first commitment); §6 Rust JobStore flag verified present in
engine source (in_memory_job_store.rs). Findings: Critical 0, Important 0 open (the two
found — transposition-blind pins, unpinned log line — fixed during the pass), Minor 0 open.
Declined to judge: per-item debug log lines (migration detail, per-write counts, lock waits)
— #17-era operator detail no task step or acceptance criterion requires; withWrite rollback
warn — the pinned signature carries no repository name (#17's UoW owns boundary logging).
Workspace kept (no git → the ledger IS the record; Feature-5 precedent).