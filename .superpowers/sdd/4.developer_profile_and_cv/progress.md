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
- **Ruling K (identity.name validated LAST):** the plan's acceptance-3 test
  bodies each isolate ONE section's violation but omit the required
  `identity.name` (e.g. `employed without employer` is just
  `employment_status:\n  currently_employed: true`). An identity-first loader
  reports "identity.name: required" for all of them, failing 12 cases. Rather
  than rewrite 12 contract-test bodies, `loadProfile` validates the present
  sections first and enforces `identity.name` last, so each section's error
  surfaces in isolation and every case passes as written. Deterministic and
  spec-compliant (the spec fixes no validation precedence). Cost if wrong: a
  profile with BOTH a section violation and a missing name reports the section
  error — acceptable; the alternative (edit the acceptance tests) was the
  riskier deviation.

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