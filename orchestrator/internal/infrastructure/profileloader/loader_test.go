package profileloader_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/infrastructure/profileloader"
)

func writeProfile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "developer_profile.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func loadP(t *testing.T, path string) (*domain.DeveloperProfile, error) {
	t.Helper()
	return profileloader.New().Load(path)
}

func loadErr(t *testing.T, body string) *domain.ValidationError {
	t.Helper()
	_, err := loadP(t, writeProfile(t, body))
	var ve *domain.ValidationError
	require.ErrorAs(t, err, &ve)
	return ve
}

func TestNormativeExampleLoads(t *testing.T) {
	p, err := loadP(t, "testdata/developer_profile.example.yaml")
	require.NoError(t, err)
	assert.Equal(t, "Dario", p.Identity.Name)
	assert.Equal(t, "Backend Developer — Python/Go/Rust", p.Identity.Headline)
	assert.Equal(t, "Vigo", p.Identity.BaseLocation)
	assert.Equal(t, "https://github.com/example", p.Identity.Links.GitHub)
	assert.Equal(t, "Acme SL", p.EmploymentStatus.CurrentEmployer.Name)
	assert.Len(t, p.Discretion.ExcludedOrganizations, 2)
	assert.NotEmpty(t, p.Discretion.ExclusionNotes)
	require.Len(t, p.Experience, 1)
	assert.Equal(t, "present", p.Experience[0].End)
	require.Len(t, p.Skills, 4)
	assert.Equal(t, "SQL", p.Skills[3].Name)
	assert.Equal(t, "advanced", p.Skills[3].Proficiency)
	assert.Equal(t, "", p.Skills[0].Proficiency, "shorthand materializes without proficiency")
	assert.Len(t, p.SpokenLanguages, 2)
	assert.Equal(t, 10000.0, p.Targets.SalaryMin.Amount)
	dir, dirErr := filepath.Abs("testdata")
	require.NoError(t, dirErr)
	require.Len(t, p.Cv, 2)
	assert.Equal(t, "cv.pdf", p.Cv[0].Ref)
	assert.Equal(t, filepath.Join(dir, "cv.pdf"), p.Cv[0].Path, "cv refs resolve against the profile dir")
}

func TestOmittedFieldsMaterializeDocumentedDefaults(t *testing.T) {
	p, err := loadP(t, writeProfile(t, "identity:\n  name: \"Dario\"\n"))
	require.NoError(t, err)
	// Acceptance 1, verbatim defaults — and the materialized profile omits
	// nothing: every field set, the profile's own slices non-nil.
	assert.Equal(t, "", p.Identity.Headline)
	assert.Equal(t, "", p.Identity.BaseLocation)
	assert.Equal(t, "", p.Summary)
	assert.Equal(t, domain.Links{}, p.Identity.Links)
	assert.False(t, p.EmploymentStatus.CurrentlyEmployed)
	assert.Equal(t, domain.OrgEntry{}, p.EmploymentStatus.CurrentEmployer)
	assert.NotNil(t, p.Discretion.ExcludedOrganizations)
	assert.Len(t, p.Discretion.ExcludedOrganizations, 0)
	assert.Equal(t, "", p.Discretion.ExclusionNotes)
	assert.NotNil(t, p.Experience, "optional lists must materialize as non-nil empty slices")
	assert.NotNil(t, p.Projects)
	assert.NotNil(t, p.Education)
	assert.NotNil(t, p.Skills)
	assert.NotNil(t, p.Cv)
	want := domain.Targets{
		SalaryMin:   domain.SalaryMin{Amount: 10000, Currency: "EUR", Period: "year"},
		Locations:   []string{"Vigo", "Pontevedra"},
		WorkModes:   []string{"remote", "hybrid"},
		RoleFocus:   domain.RoleFocus{Title: "Software Developer", Technologies: []string{"Python", "Go", "Rust"}},
		Geographies: []string{"Spain", "EU", "US startups"},
	}
	assert.Equal(t, want, p.Targets)
	assert.Equal(t, []string{"Spanish", "English"}, p.SpokenLanguages)
}

func TestExplicitTargetsOverrideFieldByField(t *testing.T) {
	// Acceptance 7: explicit values override field-by-field; omitted sub-fields
	// still default.
	p, err := loadP(t, writeProfile(t, `
identity:
  name: "Dario"
targets:
  salary_min:
    amount: 60000
  work_modes: ["on_site"]
  geographies: ["Portugal"]
`))
	require.NoError(t, err)
	assert.Equal(t, 60000.0, p.Targets.SalaryMin.Amount)
	assert.Equal(t, "EUR", p.Targets.SalaryMin.Currency)
	assert.Equal(t, "year", p.Targets.SalaryMin.Period)
	assert.Equal(t, []string{"on_site"}, p.Targets.WorkModes)
	assert.Equal(t, []string{"Vigo", "Pontevedra"}, p.Targets.Locations, "locations must keep defaults")
	assert.Equal(t, []string{"Portugal"}, p.Targets.Geographies)
	assert.Equal(t, "Software Developer", p.Targets.RoleFocus.Title, "role_focus must keep default")
}

// TestInvalidProfilesFieldPathedErrors pins the semantic validation cases of
// acceptance 2 + 3: the error names the field path and the rule, and never the
// value. These are the rules validator/v10 and plain Go enforce (required, the
// employed⇒employer gate, dates, cv extensions, link presence), so they keep a
// field path. Each section body carries a valid identity.name because
// validator/v10 checks it first (struct field order) — without it every case
// would report "identity.name: required" instead of the section under test.
func TestInvalidProfilesFieldPathedErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantPath   string // substring the error must name
		wantRule   string // substring naming the violated rule
		wantAbsent string // the field's value / content — must NEVER appear
	}{
		{"missing name", "summary: \"SENTINEL-SUM-1\"\n", "identity.name", "required", "SENTINEL-SUM-1"},
		{"blank name", "identity:\n  name: \"   \"\n", "identity.name", "required", "   "},
		{"employed without employer", "identity:\n  name: \"Dario\"\nemployment_status:\n  currently_employed: true\n", "employment_status.current_employer", "required", ""},
		{"employer entry all empty", "identity:\n  name: \"Dario\"\nemployment_status:\n  currently_employed: true\n  current_employer:\n    name: \"\"\n    domains: []\n", "employment_status.current_employer", "non-empty", ""},
		{"exclusion entry neither", "identity:\n  name: \"Dario\"\ndiscretion:\n  excluded_organizations:\n    - name: \"\"\n      domains: []\n", "discretion.excluded_organizations[0]", "non-empty", ""},
		{"bad end date", "identity:\n  name: \"Dario\"\nexperience:\n  - end: \"28/03/2021\"\n", "experience[0].end", "date", "28/03/2021"},
		{"empty end date", "identity:\n  name: \"Dario\"\nexperience:\n  - end: \"\"\n", "experience[0].end", "date", ""},
		{"bad cv extension", "identity:\n  name: \"Dario\"\ncv:\n  - \"cv.doc\"\n", "cv[0]", ".pdf", "cv.doc"},
		{"empty link value", "identity:\n  name: \"Dario\"\n  links:\n    github: \"\"\n", "identity.links.github", "non-empty", ""},
		{"empty salary currency", "identity:\n  name: \"Dario\"\ntargets:\n  salary_min:\n    currency: \"\"\n", "targets.salary_min.currency", "non-empty", ""},
		{"empty salary period", "identity:\n  name: \"Dario\"\ntargets:\n  salary_min:\n    period: \"\"\n", "targets.salary_min.period", "one of", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ve := loadErr(t, tc.body)
			if tc.wantPath != "" {
				assert.Contains(t, ve.Message, tc.wantPath, "message must name the field path")
			}
			if tc.wantRule != "" {
				assert.Contains(t, ve.Message, tc.wantRule, "message must state the rule")
			}
			if tc.wantAbsent != "" {
				assert.NotContains(t, ve.Message, tc.wantAbsent, "message must never echo the value")
			}
		})
	}
}

// TestInvalidProfilesSanitizedGenericErrors pins the acceptance decode-level
// cases: yaml.v3's own errors embed value snippets (type errors) or name the Go
// struct rather than the YAML path (unknown fields), so every decode failure is
// sanitized to ONE generic message and the case's sentinel value never appears.
func TestInvalidProfilesSanitizedGenericErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantAbsent string // the field's value / content — must NEVER appear
	}{
		{"name wrong type", "identity:\n  name: 42\n", "42"},
		{"malformed yaml", "identity: [broken SENTINEL-MALFORMED-2\n", "SENTINEL-MALFORMED-2"},
		{"unknown top-level", "hobbies:\n  - chess\n", "chess"},
		{"experience wrong type", "experience: \"SENTINEL-TYPE-3\"\n", "SENTINEL-TYPE-3"},
		{"salary amount string", "targets:\n  salary_min:\n    amount: \"SENTINEL-AMT-4\"\n", "SENTINEL-AMT-4"},
		{"bad skills item", "skills:\n  - 42\n", "42"},
		{"unknown key in identity", "identity:\n  name: \"Dario\"\n  nickname: \"SENTINEL-KEY-5\"\n", "SENTINEL-KEY-5"},
		{"unknown key in exclusion entry", "discretion:\n  excluded_organizations:\n    - name: \"Acme\"\n      phone: \"SENTINEL-KEY-6\"\n", "SENTINEL-KEY-6"},
		{"unknown key in role_focus", "targets:\n  role_focus:\n    title: \"Dev\"\n    level: \"SENTINEL-KEY-7\"\n", "SENTINEL-KEY-7"},
		{"skill name wrong type", "identity:\n  name: \"Dario\"\nskills:\n  - name: 42\n", "42"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ve := loadErr(t, tc.body)
			assert.Contains(t, ve.Message, "malformed YAML", "decode failures sanitize to the generic message")
			assert.NotContains(t, ve.Message, tc.wantAbsent, "message must never echo the value")
		})
	}
}

func TestMissingAndUnreadableProfileAreFatalSanitized(t *testing.T) {
	_, err := loadP(t, filepath.Join(t.TempDir(), "absent.yaml"))
	var ve *domain.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Contains(t, ve.Message, "absent.yaml", "the reference (a path) may appear")
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "dev.yaml"), 0o755)) // a directory is unreadable as a file
	_, err = loadP(t, filepath.Join(dir, "dev.yaml"))
	require.ErrorAs(t, err, &ve)
}

func TestStringsTrimmedAndListOrderPreserved(t *testing.T) {
	p, err := loadP(t, writeProfile(t, `
identity:
  name: "  Dario  "
discretion:
  excluded_organizations:
    - name: "Beta"
    - name: "Alpha"
    - name: "Beta"
`))
	require.NoError(t, err)
	assert.Equal(t, "Dario", p.Identity.Name, "name is trimmed")
	got := []string{}
	for _, e := range p.Discretion.ExcludedOrganizations {
		got = append(got, e.Name)
	}
	assert.Equal(t, []string{"Beta", "Alpha", "Beta"}, got, "order + duplicates preserved")
}

func TestCvPathsResolveAgainstProfileDir(t *testing.T) {
	// Spec OQ-8 pinned: CV paths resolve against the DIRECTORY CONTAINING the
	// profile, not the process CWD — so move the CWD.
	dirA := t.TempDir() // profile dir
	dirB := t.TempDir() // unrelated CWD
	profile := filepath.Join(dirA, "developer_profile.yaml")
	body := "identity:\n  name: \"Dario\"\ncv:\n  - \"cv.pdf\"\n  - \"/abs/cv_en.pdf\"\n  - \"CV.PDF\"\n"
	require.NoError(t, os.WriteFile(profile, []byte(body), 0o600))
	t.Chdir(dirB) // restores the original CWD automatically at test end (Go ≥ 1.24)
	p, err := loadP(t, profile)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dirA, "cv.pdf"), p.Cv[0].Path)
	assert.Equal(t, "cv.pdf", p.Cv[0].Ref)
	assert.Equal(t, "/abs/cv_en.pdf", p.Cv[1].Path, "absolute pass-through")
	assert.Equal(t, filepath.Join(dirA, "CV.PDF"), p.Cv[2].Path, "case-insensitive extension accepted")
}

func TestEnvOverridesPlaceholderFields(t *testing.T) {
	// (a) profile + .env → the four fields carry the .env values.
	dir := t.TempDir()
	profile := filepath.Join(dir, "developer_profile.yaml")
	body := "identity:\n  name: \"Placeholder\"\n  base_location: \"Placeholder City\"\n" +
		"employment_status:\n  currently_employed: true\n  current_employer:\n    name: \"Placeholder Employer\"\n"
	require.NoError(t, os.WriteFile(profile, []byte(body), 0o600))
	env := "DEVELOPER_NAME=\"Real Name\"\nBASE_LOCATION=\"Real City\"\nCURRENT_EMPLOYER=\"Real Employer\"\nSALARY_MIN=55000\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte(env), 0o600))
	p, err := loadP(t, profile)
	require.NoError(t, err)
	assert.Equal(t, "Real Name", p.Identity.Name)
	assert.Equal(t, "Real City", p.Identity.BaseLocation)
	assert.Equal(t, "Real Employer", p.EmploymentStatus.CurrentEmployer.Name)
	assert.Equal(t, 55000.0, p.Targets.SalaryMin.Amount)
}

func TestMissingEnvLeavesPlaceholders(t *testing.T) {
	// (b) profile without .env → placeholders stand (fresh-clone safe).
	dir := t.TempDir()
	profile := filepath.Join(dir, "developer_profile.yaml")
	require.NoError(t, os.WriteFile(profile, []byte("identity:\n  name: \"Placeholder\"\n"), 0o600))
	p, err := loadP(t, profile)
	require.NoError(t, err)
	assert.Equal(t, "Placeholder", p.Identity.Name)
	assert.Equal(t, 10000.0, p.Targets.SalaryMin.Amount, "the placeholder floor stands")
}

func TestGarbageEnvSalaryLeavesPlaceholder(t *testing.T) {
	// (c) a .env with a garbage SALARY_MIN → the placeholder amount survives
	// (no crash, no partial override).
	dir := t.TempDir()
	profile := filepath.Join(dir, "developer_profile.yaml")
	require.NoError(t, os.WriteFile(profile, []byte("identity:\n  name: \"Placeholder\"\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte("SALARY_MIN=not-a-number\n"), 0o600))
	p, err := loadP(t, profile)
	require.NoError(t, err)
	assert.Equal(t, 10000.0, p.Targets.SalaryMin.Amount)
}

func TestEnvEmployerDomainPropagatesToCurrentEmployer(t *testing.T) {
	// The owner's .env supplies the current employer's domain, which the loader
	// propagates into current_employer.domains — the discretion policy then
	// excludes that org and its subdomains. A FAKE domain is used here on
	// purpose: the real employer identity lives only in the gitignored .env,
	// never in a committed test.
	dir := t.TempDir()
	profile := filepath.Join(dir, "developer_profile.yaml")
	body := "identity:\n  name: \"Placeholder\"\n" +
		"employment_status:\n  currently_employed: true\n  current_employer:\n    name: \"Placeholder Employer\"\n"
	require.NoError(t, os.WriteFile(profile, []byte(body), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte("CURRENT_EMPLOYER_DOMAIN=employer.example.com\n"), 0o600))
	p, err := loadP(t, profile)
	require.NoError(t, err)
	assert.Equal(t, []string{"employer.example.com"}, p.EmploymentStatus.CurrentEmployer.Domains)
}
