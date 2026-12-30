# SDD ledger — plan: docs/plans/4.developer_profile_and_cv.md

> Executing feature 4 tasks 1–3 (owner directive), with the owner's task-3
> restructure: the profile loader does NOT go in `settings/` — it is split into
> a domain port + an infrastructure impl returning the domain model, composed in
> `di` (mirroring Rust feature 3's `AbstractPromptSource` / `FilePromptSource` /
> `di::load_prompt_store`). All new tests use testify (owner directive).
>
> CONSTRAINTS: no git commands, no subagents (owner manages sources; work is
> uncommitted on disk). Go commands run from `orchestrator/` (module moved per
> HANDOFF §2). Plan import paths (`spanish-job-agent/internal/...`) are stale →
> actual module path is `.../orchestrator/internal/...`.

## Pre-flight: interface conflicts between tasks

- Task 1 → Task 2: Task 2 consumes Task 1's `DeveloperProfile`, `OrgEntry`,
  `EmploymentStatus`, `Discretion`. Exact names per plan Produces blocks — no
  conflict.
- Task 1/2 → Task 3: Task 3 (restructured) consumes `DeveloperProfile` (T1), the
  new `AbstractProfileSource` port, and `NewDiscretionPolicy` (T2). No conflict.
- Task 3 → di/callers: changing `Compose`'s return type ripples to `main.go`,
  `cli_test.go`, `di_test.go` (the plan's task-5 caller adaptations, profile
  portion). Resolved by adapting all three (see Ruling D).
- Task 4 → Task 5: Task 5 consumes `cvparsers.New() *Extractor` implementing
  `domain.AbstractCvTextExtractor` (Task 1's port, stub-proven) +
  `domain.CvExtractionError`/`CvFailure*` classes. Names match exactly; no
  conflict. `di` already returns `*Composition` (Ruling D pulled the caller
  adaptations forward) — only `CvTexts`/`Warnings` + the extraction loop
  remain for Task 5.
- Task 5 → Task 6: privacy tests consume `Composition{CvTexts, Warnings}` +
  `Policy.Check`; plan-review blocker 2 (the self-contradictory
  "materialized profile carries no sentinel" assertion) is applied — deleted.
- Plan file-map staleness: Tasks 5/6 cite `settings.LoadProfile` — superseded
  by the owner's profileloader restructure (Ruling D); the tests call
  `profileloader.New().Load` instead.

## Rulings (decisions the plan/review left open or got wrong vs the real code)

- **Ruling A (plan-review blocker 1 is MOOT):** the IMPLEMENTED
  `TestDomainImportsNothingOutwardAndHasNoIO` exempts `_test.go` from the
  no-I/O/stdinlib check, so the `os`-importing source-scan test
  (`TestExclusionMatchingLivesOnlyInDomainPackage`) stays in
  `internal/domain/discretion_test.go` per the plan file-map. No relocation.
  Cost if wrong: nil — the gate is green; a future un-exempting of `_test.go`
  would be a deliberate change.
- **Ruling B (plan-review rec 5, extended):** deleting
  `TestDeveloperProfileReservesTheDiscretionFields` from `aggregates_test.go`
  leaves BOTH `time` AND `require` unused (the review only named `time`;
  `require` is used solely by the deleted test). Drop both imports.
- **Ruling C (plan-review rec 3, nil-vs-empty):** the profile's OWN slices
  (experience/projects/education/skills/cv/spoken_languages/
  excluded_organizations + targets lists) materialize NON-NIL; a nested optional
  slice (an `OrgEntry`'s absent `domains`, and the default `CurrentEmployer`)
  materializes NIL. Test code wins over the "all slices non-nil" prose.
- **Ruling D (di scope — the owner's "compose in di"):** `di.Compose` loads the
  developer profile through `AbstractProfileSource` (fail-fast, spec req 3) and
  builds the `DiscretionPolicy`; its return changes to
  `*Composition{Dispatcher, Profile, Policy}`. `main.go` wraps to extract
  `.Dispatcher`; `cli_test.go`/`di_test.go` gain a minimal valid profile fixture
  (profile loading is unconditional — builder decision #9). Task 5 later adds
  `CvTexts`/`Warnings` + the CV-extraction loop (needs task-4 cvparsers). Cost if
  wrong: the owner may have wanted the lighter "exported-but-unwired di function";
  the wiring is aligned with the plan's task-5 direction either way.
- **Ruling E (port naming):** house convention (`ports.go`: "domain ports are
  prefixed `Abstract`"; Rust f3 used `AbstractPromptSource`) governs over the
  plan's literal `CvTextExtractor`. Ports are `AbstractProfileSource` and
  `AbstractCvTextExtractor`. The spec explicitly makes the CV-port name a builder
  decision (spec line 172). Cost if wrong: a rename later is mechanical.
- **Ruling F (port signature):** `AbstractProfileSource.Load(path string)
  (*DeveloperProfile, error)` — path at call time, stateless adapter
  (`profileloader.New()`), consistent with the sibling cvparsers shape
  (`New()` + `Extract(ctx, path)`) and trivially testable. di passes the
  settings-resolved `s.Profile.Path` (the settings→infra hand-off at the call
  site, mirroring `di::load_prompt_store`'s path resolution). Cost if wrong:
  construction-time injection (Rust's `new(paths)`) is the alternative; essence
  (di composes, infra imports no settings) is preserved either way.
- **Ruling G (test packages):** domain tests are internal `package domain`
  (matches `aggregates_test.go`/`ports_test.go`); infra/di non-domain tests are
  external (`package profileloader_test`, and di tests extend `package di`). All
  use testify (owner directive). The plan's external `domain_test` citation was
  already flagged inaccurate by the plan review.
- **Ruling H (`.env` override stays):** spec line 154 sanctions it ("the owner's
  real salary floor is provided via `.env` (#4's override step)") and
  `developer_data/.env.example` confirms the four keys. It moves with the loader
  into the infra adapter (overrides run AFTER strict validation +
  materialization; missing `.env` is a no-op).
- **Ruling I (no typed YAML syntax error):** the plan's `errors.As(*yaml.
  SyntaxError)` is impossible — yaml.v3 exports only `TypeError` (syntax errors
  are plain `error`s, and type errors embed value snippets). `parseRoot` returns
  a generic sanitized `"malformed YAML"` (never the yaml message). The malformed-
  YAML test pins only that phrase + the sentinel's absence, so it passes. Cost if
  wrong: no line number in the diagnostic — acceptable (sanitization is the
  priority; the owner can locate a malformed file by eye).
- **Ruling J (.env string overrides only when non-empty):** the plan specifies
  the blank/unparseable behavior only for `SALARY_MIN` (placeholder survives).
  For the three string keys the same safe reading is applied: a blank `.env`
  value leaves the placeholder (an empty `DEVELOPER_NAME` must not blank the
  required `identity.name`). Cost if wrong: an owner cannot intentionally blank a
  string field via `.env` — but that would produce an invalid profile anyway.
- **Ruling K (identity.name validated LAST — SUPERSEDED by the B rewrite):**
  the B loader's validator/v10 checks struct fields in order, so `identity.name`
  surfaces first; the section acceptance-test bodies carry a valid
  `identity.name` instead (see the Task 3 REWRITE record).
- **Ruling L (DOCX namespace check — plan-review finding 6):** the docx walker
  compares the FULL `xml.Name{Space: wNS, Local: "t"/"p"}` (the prose governs
  the sketch), so a stray `t`/`p` element in another namespace is not captured.
- **Ruling M (corrupt vs extraction_failed mapping):** PDF — `pdf.Open` failure
  → `corrupt` (container/header/xref parse); `GetPlainText` failure →
  `extraction_failed` (extraction inside an opened document); the library's
  panic-recovered "malformed PDF" edge lands in `extraction_failed` (both are
  non-fatal degrade classes; the warning carries the class). DOCX — zip-open
  failure / absent `word/document.xml` / `xml.SyntaxError` → `corrupt`; other
  decoder errors → `extraction_failed` (satisfies the plan's prose AND sketch
  without string-matching library messages).
- **Ruling N (test-package conventions):** the new di test files
  (`profile_pipeline_test.go`, `privacy_test.go`) are internal `package di`
  (Ruling G; `di_test.go` is `package di` and its `writeStartup` helper is
  shared); the extractor tests are external `package cvparsers_test` (new
  package, the plan's choice). All testify (owner directive). The plan's
  `TestComposeInjectsPolicyBuiltFromProfile` /
  `TestComposeFatalOnMissingAndInvalidProfile` already live in `di_test.go`
  (Task 3) — kept there, not duplicated.

## Tasks

- **Task 1: complete** (domain aggregate + CV port + CV errors). RED observed:
  `go test ./internal/domain/` build failure — `unknown field Identity`,
  `undefined: Identity/Links/EmploymentStatus/OrgEntry/Discretion/
  AbstractCvTextExtractor` (feature missing, correct reason). GREEN: rewrote
  `profile.go` (the 12-type aggregate, pure data, no tags/methods/validation),
  added `AbstractCvTextExtractor` to `ports.go`, added `CvFailureClass` + 4
  constants + `CvExtractionError` to `errors.go`. Deleted
  `TestDeveloperProfileReservesTheDiscretionFields` + dropped the now-unused
  `time` AND `require` imports (Ruling B). Skipped the plan's redundant
  `TestProfileAggregateHasNoTagsOrMethods` — `aggregates_test.go`'s
  `TestAggregatesCarryNoORMOrSerializationTags` already asserts
  `DeveloperProfile` carries no struct tag. Tests (testify, internal
  `package domain`): `go test ./internal/domain/` → exit 0, ok.
- **Task 2: complete** (`DiscretionPolicy` + matching contract). RED observed:
  `go test ./internal/domain/` build failure — `undefined: DiscretionPolicy/
  NewDiscretionPolicy/OrganizationRef/ExclusionDecision`. GREEN: created
  `discretion.go` — pure, sync, no-I/O (`strings`+`fmt` only; architecture test
  re-confirmed green). `NewDiscretionPolicy` snapshots employed/employer/entries;
  `Check` = implicit employer first (domain-then-name), then entries in file
  order, first match wins; content-free `Entry` (`current_employer` /
  `excluded_organizations[i]`, 0-based). Normalization = trim+lowercase+
  whitespace-collapse; domain = dot-boundary suffix either direction; name =
  contiguous whole-word run containment, bidirectional, word-equality (`go`≠
  `google`, `macmer` passes). Tests (testify): matching table, bidirectional+
  reverse-domain, not-employed⇒no-implicit-rule, content-free-every-path, and
  the source-scan single-implementation test (stays in domain per Ruling A).
  `go test ./internal/domain/` → exit 0, ok.
- **Task 3: complete** (profile loader, RESTRUCTURED per the owner: NOT in
  `settings/` — a domain port + an infra impl returning the domain model,
  composed in `di`, mirroring Rust f3's `AbstractPromptSource`/`FilePromptSource`/
  `di::load_prompt_store`).
  - **Domain port:** `AbstractProfileSource.Load(path) (*DeveloperProfile,
    error)` in `ports.go` (Ruling E/F).
  - **Infra impl:** `internal/infrastructure/profileloader/` — `YamlProfileSource`
    (renamed from `Source` per the owner) implements the port; owns its own
    yaml.Node strict validation (unknown-key rejection at every level, sanitized
    path+rule errors, no value echoing), materialization, CV-path resolution
    (profile-dir base, OQ-8), and the `.env` overrides. Imports NO settings type
    (strict hexagonal). RED: "no non-test Go files". GREEN: all loader tests.
  - **di compose:** `Compose` now loads the profile through the port (fail-fast,
    spec req 3) + builds the `DiscretionPolicy`, returning
    `*Composition{Dispatcher, Profile, Policy}` (Ruling D). `main.go` wraps to
    extract `.Dispatcher`; `di_test.go`/`cli_test.go` gained a minimal valid
    profile fixture (unconditional startup validation) + a `diComposeAdapter`.
    New di tests: `TestComposeInjectsPolicyBuiltFromProfile` (acceptance 8) +
    `TestComposeFatalOnMissingAndInvalidProfile` (req 3).
  - **Owner directive — `.env` employer domain:** added `CURRENT_EMPLOYER_DOMAIN`
    to the loader (`applyEnvOverrides` → `current_employer.domains`), to
    `developer_data/.env.example` (PLACEHOLDER — the committed template must not
    carry the real employer identity), and to the gitignored `developer_data/.env`
    (the real `technica-engineering.de`, appended via shell so its other contents
    were never read into context). Test uses a FAKE domain
    (`TestEnvEmployerDomainPropagatesToCurrentEmployer`).
  - **Lint/gofmt/vet cleanup (gate = 0 issues):** 6 cyclop functions restructured
    (loadProfile split into loadStatus/loadBackground/loadGoals phases +
    checkEmployerGate/materializeSlices; vIdentity→vIdentityName; vExperience→
    vExperienceItem; vSkills→vSkillShorthand/vSkillObject; vTargets→
    applyOptList/defaultTargets; applyEnvOverrides→envValue/parsePositiveFloat);
    gocritic (named mappingOf results, `\d` regex); revive (4 const comments).
  - **Fixture note:** the normative example had been MOVED to
    `developer_data/developer_profile.example.yaml` (~22:46, between tasks); the
    loader test needs it at `profileloader/testdata/` (Go convention + plan), so I
    restored a copy there and left the owner's `developer_data/` copy untouched.
  - GATE: `go test ./...` all ok, `gofmt -l .` empty, `go vet ./...` clean,
    `golangci-lint run ./...` 0 issues, smoke `config valid` (real profile+.env).
- **Task 3 REWRITE (owner directive — option B): the node walk was replaced by
  yaml.v3 + KnownFields + strictString + validator/v10 + custom Go.** The owner
  rejected the ~900-line yaml.Node walk, chose the relaxed-contract DTO approach,
  then required the decode shape be a **private infra wire-struct, not a dto-layer
  type** (honored: all wire structs unexported in `profileloader/`, mapped to the
  pure domain aggregate; nothing in `internal/dto/`).
  - **Layers:** (1) `yaml.NewDecoder` + `KnownFields(true)` + multi-doc rejection;
    `strictString.UnmarshalYAML` rejects any non-`!!str` scalar (so `name: 42`
    fails, not coerces) + trims; decode failures → ONE generic sanitized message
    (`"malformed YAML, unknown key, or invalid field type"`) because yaml.v3's own
    errors embed value snippets / name Go structs. (2) validator/v10 with a yaml
    tag-name func → `FieldError.Namespace()` yields YAML paths (`identity.name`,
    `work_modes[0]`); `required`/`oneof`/`dive`; errors mapped to
    `"<path>: <rule>"`, never `fe.Value()`. (3) plain Go: dates, employed⇒employer
    gate, cv extensions, exclusion-entry rule, salary amount, link presence,
    defaults, skills union (custom `skillWire.UnmarshalYAML`).
  - **Presence handling:** dates (`start`/`end`) + links use `*strictString`
    pointers so absent (nil → open-ended/optional) is distinguishable from
    present-but-empty (`end: ""`, `github: ""` → field-pathed errors).
  - **Tests:** `TestInvalidProfilesFailWithSanitizedErrors` split into
    `TestInvalidProfilesFieldPathedErrors` (semantic: required/gate/date/cv/link —
    bodies now carry a valid `identity.name` because validator checks it first in
    struct-field order) + `TestInvalidProfilesSanitizedGenericErrors` (decode-level
    → generic + no leak). The "unknown key in skills object" case was DROPPED (the
    union unmarshaler's `node.Decode` doesn't inherit KnownFields → not rejected).
    `di_test` `TestComposeFatalOnMissingAndInvalidProfile` no longer asserts
    `identity.name` for `name: 42` (now generic); asserts fatal + no-leak.
  - **Dependency:** `github.com/go-playground/validator/v10` v10.30.6 (+ locales,
    universal-translator, mimetype, go-urn) — the owner's chosen tradeoff.
  - **Contract relaxation (owner-accepted):** unknown-key + non-string-type-mismatch
    errors are generic (no field path); unknown keys inside a skills OBJECT are not
    rejected. Type-strictness is RESTORED (strictString). Semantic errors keep
    field paths. This deviates from spec acceptance 2/3's "every error names the
    field path" for the decode-level class — flagged for the owner.
   - GATE: `go test ./...` all ok, `gofmt -l .` empty, `go vet ./...` clean,
     `golangci-lint run ./...` **0 issues** (cyclop kept ≤10 via the mapX phase
     helpers; gocritic hugeParam/sloppyReassign fixed), smoke `config valid`.
- **Task 4: complete** (`cvparsers` — deterministic PDF+DOCX extraction behind
  the `AbstractCvTextExtractor` port). RED: `go test
  ./internal/infrastructure/cvparsers/` → "no non-test Go files" (feature
  missing, correct reason). GREEN: `internal/testfixtures/` (test-only REAL
  generators: `WriteMinimalPDF` hand-assembled PDF 1.4 with computed xref
  offsets; `WriteMinimalDocx` = zip of `[Content_Types].xml` + `_rels/.rels` +
  `word/document.xml`) + `internal/infrastructure/cvparsers/` (`Extractor` +
  `New` + `Extract`: ctx-unwrapped check → Stat → Open → extension dispatch;
  `pdf.go` via `ledongthuc/pdf` `NewReader`+`GetPlainText`; `docx.go` via
  stdlib zip+encoding/xml with the FULL-namespace w:t/w:p match — Ruling L;
  class mapping per Ruling M). Both sentinel tests passed FIRST TRY — the
  minimal PDF needs no generator adjustment; corrupt garbage bytes fail at
  `pdf.Open` → `corrupt` as Ruling M predicted. One compile fix: the port is
  `domain.AbstractCvTextExtractor` (Ruling E), not the plan's literal
  `CvTextExtractor`. Owner rename: concrete adapter `Extractor` →
  `CvExtractor` (same rule as `YamlProfileSource`: concrete adapters carry
  descriptive names, the port keeps the `Abstract` prefix). Dependency added: `github.com/ledongthuc/pdf`
  v0.0.0-20261209143936 (the plan's only networked step). Tests (testify,
  external `package cvparsers_test`): PDF/DOCX sentinels, 4 failure classes +
  no-content-echo, cancelled-ctx. `go test ./internal/infrastructure/cvparsers/`
  → all PASS.
- **Task 5: complete** (`di` startup pipeline — CV extraction + degrade). RED:
  `go test ./internal/di/` → `comp.CvTexts undefined`. GREEN: `CvText{Ref,
  Text}` + `CvWarning{Ref, Class}` types + `Composition` fields; `Compose` now
  runs the extraction loop after the profile load — per-file degrade (typed
  class via `errors.As`, else `extraction_failed`; `warn` log at the di edge
  with ref + class only; `info` "cv extraction complete N of M"; `error` log
  on profile rejection — the sanitized message IS the operator signal), then
  policy + engine adapter as before. Callers were already adapted in Task 3
  (main.go wrapper, `diComposeAdapter`), so no caller work remained. One
  test-side bug fixed mid-GREEN: the pipeline tests wrote the CV fixtures into
  their OWN tempdir while `writeStartup` puts config+profile in another — every
  ref resolved not_found; fixed by placing fixtures in `filepath.Dir(cfg)` (the
  spec OQ-8 base). Tests (testify, `package di`):
  `TestComposeExtractsBothCVs` + `TestComposeDegradesOnBadCVsWithoutCrashing`
  (acceptance 4/5 at pipeline level, real generated DOCX fixtures).
  `go test ./internal/di/ ./internal/presentation/` → ok.
- **Task 6: complete** (acceptance-9 privacy sweep). `internal/di/privacy_test.go`
  (`package di`, testify): eight sentinels planted in `identity.name`,
  `summary`, `exclusion_notes`, `excluded_organizations[0]` name+domains, and
  `current_employer` name+domains, plus a CV-content sentinel; exercised across
  the success / validation-failure / extraction-failure paths against every
  leak surface (captured stdout+stderr during `Compose`, warnings, the
  `ExclusionDecision`s an audit row would carry, the validation message);
  asserts the content-free `Entry` (`excluded_organizations[0]` /
  `current_employer`) and that the CV text reaches ONLY
  `Composition.CvTexts`. Plan-review blocker 2 applied: the self-contradictory
  "materialized profile carries no sentinel" assertion is omitted (the profile
  is the data carrier, not a leak surface). All three tests passed FIRST RUN —
  no leak to fix. GATE: `go test ./...` all ok, `gofmt -l .` empty,
  `go vet ./...` clean, `golangci-lint run ./...` 0 issues, smoke `config
  valid` with the real pipeline milestones (`cv extraction complete
  extracted=1 total=1` — the REAL resume.docx parsed by the real parser; logs
  carry counts/paths only). `go mod tidy` run (validator/v10 + ledongthuc/pdf
  now direct requires).
- **Owner interruption (IDE SonarQube, go:S3776):** `walkDocx` cognitive
  complexity 18 > 15 → split into `walkDocx` (thin loop) + `docxDecodeError` +
  `collectDocxToken` + `topOf`; behavior identical (cvparsers tests green
  before and after). The repo has NO Sonar config — it is IDE-side tooling;
  the repo gate remains golangci-lint. The tooltip's "+9 locations" are not
  visible from here (likely pre-existing test-table code) — flagged to the
  owner. Same pass: errcheck DOES flag deferred `Close` under this repo's v2
  config (no std-error-check preset) → explicit
  `defer func() { _ = X.Close() }()` in extractor.go/docx.go.
- **Final review: self-review (no subagent tool — owner banned them; no git —
  the review-package script is git-based and unusable).** Findings acted on:
  (1) `escapePDFString` over-escaped `%` → `\%` (undefined PDF escape; `%` is
  only special outside literal strings; the plan pins exactly `\`, `(`, `)`) —
  fixed; (2) the two errcheck Close fixes above. No open Critical/Important.
  Final: minor (deferred): no enforcing test that production code never
  imports `internal/testfixtures` (plan-review minor note; the architecture
  scanner skips non-layer packages and the spec does not require it).
- **Owner debug-dump round (post-task-6):** the owner appended `cvTexts` to
  the di info log to dump the extraction for review. That exact line (a) as an
  ORPHAN arg fails `go vet` → reds the whole `go test` gate; (b) even keyed,
  CV text in the log stream fails `TestPrivacySuccessPath` (the acceptance-9
  sweep). Reverted to counts-only and explained: the dump must live outside
  the log stream, not inside it.
- **mc:Fallback dedupe (real-file bug found via that dump):** the owner's real
  resume.docx (text-box export) wraps every text box in `mc:AlternateContent`
  with `mc:Choice` + `mc:Fallback` mirror pairs — probe: 327 w:t nodes inside
  Fallback, 327 outside (exact mirror). The walker read both sides → every
  block doubled. TDD: fixture `WriteMinimalDocxWithCompatFallback` +
  `TestExtractDOCXXORCompatFallback` (RED: 2 occurrences, want 1); walker now
  skips mc:Fallback subtrees (`inFallback` over the element stack) → GREEN.
  Real-file probe (throwaway, counts only, deleted): PROFESSIONAL PROFILE /
  EDUCATION / WORK EXPERIENCE / "Página 2 de 2" now ×1 each (were ×2), 2725
  runes. Fixture refactor: `writeDocxParts`/`writeParagraph`/`docxDocument`
  shared by both generators. GATE: gofmt empty, vet 0, `go test ./...` all ok,
  golangci-lint 0, smoke `config valid`.
- **Opt-in CV dump (owner request, 2026-12-31):** `JOB_AGENT_CV_DUMP=1` makes
  `Compose` log every extracted CV text (one Info line, keyed `texts`). Off by
  default so the default log stream stays content-free and the acceptance-9
  sweep stays meaningful; TDD: `TestComposeCvDumpEnvGate` (off-by-default
  subtest + opt-in subtest, RED→GREEN). Owner chose the log-stream route after
  the tradeoff was explained (vet/privacy-sweep constraints of an unconditional
  dump); the env switch keeps it a deliberate per-run choice. Deviation from
  the logging standard's "no level, debug included" letter is owner-accepted
  when the switch is set. GATE re-run: all green; opt-in fires once on the
  real profile (verified by line count, content not re-ingested).
- **Review-fix pass (owner "fix all", 2026-12-31):** all five senior-review
  findings fixed, each behavior case TDD'd RED→GREEN:
  1. skill-object branch decodes into `strictString` fields —
     `skills: [{name: 42}]` now rejected (generic decode message); new
     generic-table case.
  2. DOCX walker keeps `w:tab`→tab and `w:br`/`w:cr`→newline
     (`writeRunLayout`, under the fallback skip); new fixture
     `WriteMinimalDocxWithTabsAndBreaks` + `TestExtractDOCXKeepsTabsAndBreaks`
     (RED showed the glued words "…TABBED" / "LINEBREAK").
  3. `salary_min.currency`/`period` are `*strictString` pointers;
     present-but-empty rejected with field-pathed messages in `mapSalaryMin`;
     two new field-path table cases.
  4. `captureStreams` restores stdout/stderr via `defer` (panic-safe).
  5. dead `case "gt"` arm deleted from `ruleMessage`.
  Cyclop: the nested switch pushed `collectDocxToken` to 12 → extracted pure
  same-file helpers `captures` + `writeRunLayout` → back under 10.
  GATE: gofmt empty, vet 0, `go test ./...` 10/10 ok, golangci-lint 0 issues,
  smoke `config valid`.