// Package profileloader is the file-backed developer-profile source: it reads,
// strictly validates, and materializes developer_profile.yaml into the domain
// aggregate, implementing the domain's AbstractProfileSource port. The fs I/O +
// YAML parsing + strict schema validation live here; the typed aggregate and
// the discretion matching contract are domain.
//
// Decoupled from settings (strict hexagonal, mirroring Rust feature 3's
// FilePromptSource): di hands this adapter the settings-resolved profile path,
// and the file is decoded through this module's OWN private wire structs +
// yaml.v3 — so infrastructure imports NO settings type. Strictness comes from
// three layers, in order:
//
//  1. yaml.v3 with KnownFields(true) rejects unknown keys at every level and
//     malformed YAML; scalar type-strictness comes from strictString (its
//     UnmarshalYAML rejects any non-!!str scalar, so `name: 42` fails instead of
//     coercing to "42"). Decode failures are sanitized to ONE generic message —
//     yaml.v3's own errors embed value snippets and name Go struct types, not
//     YAML paths, so they are never echoed.
//  2. validator/v10 enforces the declarative rules (required, oneof enums, dive
//     into lists); its FieldError.Namespace() (via a yaml tag-name func) yields
//     the YAML field path, so validation errors are field-pathed + value-free.
//  3. Plain Go enforces the rest — date formats, the employed⇒employer gate, cv
//     extensions, the exclusion-entry rule, salary amount, link presence,
//     trimming, defaults, and the skills string-or-object union (a custom yaml
//     unmarshaler).
//
// The wire structs below are unexported infra helpers (NOT a dto-layer type):
// decode → validate → map to the pure domain aggregate, which never sees them.
package profileloader

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v3"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// YamlProfileSource loads + strictly validates developer_profile.yaml into the
// typed domain aggregate. It is stateless; the profile path is a Load argument.
type YamlProfileSource struct{}

// New builds a YAML-file profile source.
func New() *YamlProfileSource { return &YamlProfileSource{} }

var _ domain.AbstractProfileSource = (*YamlProfileSource)(nil)

// Load reads path, strict-validates + materializes the profile, resolves CV
// paths (relative entries against the profile's directory), and applies the
// .env overrides. Every failure is a *domain.ValidationError naming the field
// path + the rule — never a field value, never CV text, never a raw yaml error.
func (s *YamlProfileSource) Load(path string) (*domain.DeveloperProfile, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, validationError("profile path could not be resolved")
	}
	data, readErr := os.ReadFile(absPath)
	if readErr != nil {
		if errors.Is(readErr, os.ErrNotExist) {
			return nil, validationError("profile file not found: " + absPath)
		}
		// A directory or a permission-denied file is a READ failure, not a
		// missing one. The path is a reference — allowed; never file content.
		return nil, validationError("profile file unreadable: " + absPath)
	}
	wire, err := decodeProfile(data)
	if err != nil {
		return nil, err
	}
	profile, err := toDomain(wire)
	if err != nil {
		return nil, err
	}
	resolveCvPaths(profile, filepath.Dir(absPath))
	applyEnvOverrides(profile, filepath.Dir(absPath))
	return profile, nil
}

func validationError(message string) *domain.ValidationError {
	return &domain.ValidationError{Message: message}
}

// genericDecodeError is the ONE sanitized message for every yaml decode-level
// failure (malformed YAML, unknown key, scalar type mismatch). yaml.v3's own
// errors are never echoed: type errors embed value snippets and unknown-field
// errors name the Go struct, not the YAML path.
const genericDecodeError = "malformed YAML, unknown key, or invalid field type"

// decodeProfile decodes exactly one YAML document into the wire shape with
// strict unknown-key rejection + strict scalar typing.
func decodeProfile(data []byte) (*profileWire, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var wire profileWire
	if err := dec.Decode(&wire); err != nil {
		return nil, validationError(genericDecodeError)
	}
	// Exactly one document: a second Decode must hit io.EOF.
	if err := dec.Decode(&profileWire{}); err != io.EOF {
		return nil, validationError("multiple YAML documents are not allowed")
	}
	return &wire, nil
}

// profileWire is the private YAML-file shape of developer_profile.yaml — an
// infra-layer helper, never exported and never a dto-layer type.
type profileWire struct {
	Identity         identityWire         `yaml:"identity"`
	Summary          strictString         `yaml:"summary"`
	EmploymentStatus employmentStatusWire `yaml:"employment_status"`
	Discretion       discretionWire       `yaml:"discretion"`
	Experience       []experienceWire     `yaml:"experience" validate:"dive"`
	Projects         []projectWire        `yaml:"projects" validate:"dive"`
	Education        []educationWire      `yaml:"education" validate:"dive"`
	Skills           []skillWire          `yaml:"skills" validate:"dive"`
	SpokenLanguages  []strictString       `yaml:"spoken_languages" validate:"dive,required"`
	Cv               []strictString       `yaml:"cv"`
	Targets          targetsWire          `yaml:"targets"`
}

type identityWire struct {
	Name         strictString `yaml:"name" validate:"required"`
	Headline     strictString `yaml:"headline"`
	BaseLocation strictString `yaml:"base_location"`
	Links        linksWire    `yaml:"links"`
}

// linksWire uses pointers so an absent link and a present-but-empty link are
// distinguishable: each is optional, but present must be non-empty.
type linksWire struct {
	GitHub    *strictString `yaml:"github"`
	LinkedIn  *strictString `yaml:"linkedin"`
	Portfolio *strictString `yaml:"portfolio"`
}

type employmentStatusWire struct {
	CurrentlyEmployed bool         `yaml:"currently_employed"`
	CurrentEmployer   orgEntryWire `yaml:"current_employer"`
}

// orgEntryWire is the shared {name, domains} entry shape of current_employer
// and excluded_organizations entries.
type orgEntryWire struct {
	Name    strictString   `yaml:"name"`
	Domains []strictString `yaml:"domains" validate:"dive,required"`
}

type discretionWire struct {
	ExcludedOrganizations []orgEntryWire `yaml:"excluded_organizations" validate:"dive"`
	ExclusionNotes        strictString   `yaml:"exclusion_notes"`
}

type experienceWire struct {
	Title        strictString   `yaml:"title"`
	Organization strictString   `yaml:"organization"`
	Start        *strictString  `yaml:"start"`
	End          *strictString  `yaml:"end"`
	Achievements []strictString `yaml:"achievements" validate:"dive,required"`
	Technologies []strictString `yaml:"technologies" validate:"dive,required"`
}

type projectWire struct {
	Name         strictString   `yaml:"name"`
	Description  strictString   `yaml:"description"`
	Technologies []strictString `yaml:"technologies" validate:"dive,required"`
	Link         *strictString  `yaml:"link"`
}

type educationWire struct {
	Degree      strictString  `yaml:"degree"`
	Institution strictString  `yaml:"institution"`
	Start       *strictString `yaml:"start"`
	End         *strictString `yaml:"end"`
}

// skillWire is the skills union: a bare non-empty string (shorthand) OR a
// {name, proficiency} object. The custom unmarshaler runs during decode, so it
// is the one place a yaml.Node is touched.
type skillWire struct {
	Name        strictString `yaml:"name" validate:"required"`
	Proficiency strictString `yaml:"proficiency"`
}

// UnmarshalYAML implements the string-or-object union.
func (s *skillWire) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Tag != "!!str" {
			return errors.New("skill must be a string")
		}
		name := strings.TrimSpace(node.Value)
		if name == "" {
			return errors.New("skill must be a non-empty string")
		}
		s.Name = strictString(name)
		return nil
	case yaml.MappingNode:
		// strictString fields keep the object branch type-strict like every
		// other string in the schema (`name: 42` fails, never coerces).
		var raw struct {
			Name        strictString `yaml:"name"`
			Proficiency strictString `yaml:"proficiency"`
		}
		if err := node.Decode(&raw); err != nil {
			return errors.New("invalid skill object")
		}
		s.Name = raw.Name
		s.Proficiency = raw.Proficiency
		return nil
	default:
		return errors.New("skill must be a string or {name, proficiency}")
	}
}

type targetsWire struct {
	SalaryMin   *salaryMinWire `yaml:"salary_min"`
	Locations   []strictString `yaml:"locations" validate:"dive,required"`
	WorkModes   []strictString `yaml:"work_modes" validate:"dive,oneof=remote hybrid on_site"`
	RoleFocus   *roleFocusWire `yaml:"role_focus"`
	Geographies []strictString `yaml:"geographies" validate:"dive,required"`
}

type salaryMinWire struct {
	Amount *float64 `yaml:"amount"`
	// Pointers distinguish an absent field (default) from a present-but-empty
	// one (schema error), like linksWire.
	Currency *strictString `yaml:"currency"`
	Period   *strictString `yaml:"period" validate:"omitempty,oneof=day month year"`
}

type roleFocusWire struct {
	Title        strictString   `yaml:"title"`
	Technologies []strictString `yaml:"technologies" validate:"dive,required"`
}

// strictString is a string that rejects any non-!!str YAML scalar (so `name: 42`
// fails instead of coercing to "42") and trims on the way in. A YAML null is
// treated as omitted (empty).
type strictString string

// UnmarshalYAML enforces scalar type-strictness + trimming.
func (s *strictString) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode && node.Tag == "!!null" {
		*s = ""
		return nil
	}
	if node.Kind != yaml.ScalarNode || node.Tag != "!!str" {
		return errors.New("expected a string")
	}
	*s = strictString(strings.TrimSpace(node.Value))
	return nil
}

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New()
	// Error namespaces use the YAML key, so FieldError.Namespace() maps straight
	// to the contract's field paths (identity.name, work_modes[0], …).
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("yaml"), ",", 2)[0]
		if name == "" || name == "-" {
			return fld.Name
		}
		return name
	})
	return v
}

// toDomain validates the wire shape, enforces the business rules, and maps it to
// the pure domain aggregate (materializing the documented defaults). Each
// section maps in its own helper to keep cyclomatic complexity bounded.
func toDomain(wire *profileWire) (*domain.DeveloperProfile, error) {
	if err := validate.Struct(wire); err != nil {
		return nil, validationError(validationMessage(err))
	}
	p := &domain.DeveloperProfile{}
	for _, step := range []func(*profileWire, *domain.DeveloperProfile) error{
		mapIdentity, mapEmployment, mapDiscretion, mapBackground, mapGoals, mapCv,
	} {
		if err := step(wire, p); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func mapIdentity(wire *profileWire, p *domain.DeveloperProfile) error {
	p.Identity = domain.Identity{
		Name:         string(wire.Identity.Name),
		Headline:     string(wire.Identity.Headline),
		BaseLocation: string(wire.Identity.BaseLocation),
	}
	links, err := mapLinks(wire.Identity.Links)
	if err != nil {
		return err
	}
	p.Identity.Links = links
	return nil
}

func mapLinks(w linksWire) (domain.Links, error) {
	fields := []struct {
		path  string
		value *strictString
	}{
		{"identity.links.github", w.GitHub},
		{"identity.links.linkedin", w.LinkedIn},
		{"identity.links.portfolio", w.Portfolio},
	}
	for _, f := range fields {
		if f.value != nil && *f.value == "" {
			return domain.Links{}, validationError(f.path + ": must be a non-empty string")
		}
	}
	return domain.Links{
		GitHub:    derefString(w.GitHub),
		LinkedIn:  derefString(w.LinkedIn),
		Portfolio: derefString(w.Portfolio),
	}, nil
}

func mapEmployment(wire *profileWire, p *domain.DeveloperProfile) error {
	p.EmploymentStatus = domain.EmploymentStatus{
		CurrentlyEmployed: wire.EmploymentStatus.CurrentlyEmployed,
		CurrentEmployer:   mapOrgEntry(wire.EmploymentStatus.CurrentEmployer),
	}
	if p.EmploymentStatus.CurrentlyEmployed {
		emp := p.EmploymentStatus.CurrentEmployer
		if emp.Name == "" && len(emp.Domains) == 0 {
			return validationError("employment_status.current_employer: required when currently_employed is true (at least one non-empty name or domain)")
		}
	}
	return nil
}

func mapDiscretion(wire *profileWire, p *domain.DeveloperProfile) error {
	entries := make([]domain.OrgEntry, 0, len(wire.Discretion.ExcludedOrganizations))
	for i, e := range wire.Discretion.ExcludedOrganizations {
		entry := mapOrgEntry(e)
		if entry.Name == "" && len(entry.Domains) == 0 {
			return validationError(fmt.Sprintf("discretion.excluded_organizations[%d]: must have at least one non-empty name or domain", i))
		}
		entries = append(entries, entry)
	}
	p.Discretion = domain.Discretion{ExcludedOrganizations: entries, ExclusionNotes: string(wire.Discretion.ExclusionNotes)}
	return nil
}

func mapBackground(wire *profileWire, p *domain.DeveloperProfile) error {
	p.Experience = make([]domain.ExperienceItem, 0, len(wire.Experience))
	for i, e := range wire.Experience {
		item, err := mapExperience(&e, i)
		if err != nil {
			return err
		}
		p.Experience = append(p.Experience, item)
	}
	p.Projects = make([]domain.Project, 0, len(wire.Projects))
	for _, proj := range wire.Projects {
		p.Projects = append(p.Projects, domain.Project{
			Name:         string(proj.Name),
			Description:  string(proj.Description),
			Technologies: stringSlice(proj.Technologies),
			Link:         derefString(proj.Link),
		})
	}
	p.Education = make([]domain.EducationItem, 0, len(wire.Education))
	for i, ed := range wire.Education {
		item, err := mapEducation(ed, i)
		if err != nil {
			return err
		}
		p.Education = append(p.Education, item)
	}
	p.Skills = make([]domain.Skill, 0, len(wire.Skills))
	for _, s := range wire.Skills {
		p.Skills = append(p.Skills, domain.Skill{Name: string(s.Name), Proficiency: string(s.Proficiency)})
	}
	if len(wire.SpokenLanguages) == 0 {
		p.SpokenLanguages = []string{"Spanish", "English"}
	} else {
		p.SpokenLanguages = stringSlice(wire.SpokenLanguages)
	}
	return nil
}

func mapGoals(wire *profileWire, p *domain.DeveloperProfile) error {
	targets, err := mapTargets(&wire.Targets)
	if err != nil {
		return err
	}
	p.Targets = targets
	return nil
}

func mapCv(wire *profileWire, p *domain.DeveloperProfile) error {
	p.Cv = make([]domain.CvFile, 0, len(wire.Cv))
	for i, ref := range wire.Cv {
		switch strings.ToLower(filepath.Ext(string(ref))) {
		case ".pdf", ".docx":
			p.Cv = append(p.Cv, domain.CvFile{Ref: string(ref)})
		default:
			return validationError(fmt.Sprintf("cv[%d]: must end in .pdf or .docx", i))
		}
	}
	return nil
}

func mapOrgEntry(e orgEntryWire) domain.OrgEntry {
	return domain.OrgEntry{Name: string(e.Name), Domains: stringSliceOrNil(e.Domains)}
}

func mapExperience(e *experienceWire, i int) (domain.ExperienceItem, error) {
	start, err := mapDate(e.Start, fmt.Sprintf("experience[%d].start", i), false)
	if err != nil {
		return domain.ExperienceItem{}, err
	}
	end, err := mapDate(e.End, fmt.Sprintf("experience[%d].end", i), true)
	if err != nil {
		return domain.ExperienceItem{}, err
	}
	return domain.ExperienceItem{
		Title:        string(e.Title),
		Organization: string(e.Organization),
		Start:        start,
		End:          end,
		Achievements: stringSlice(e.Achievements),
		Technologies: stringSlice(e.Technologies),
	}, nil
}

func mapEducation(e educationWire, i int) (domain.EducationItem, error) {
	start, err := mapDate(e.Start, fmt.Sprintf("education[%d].start", i), false)
	if err != nil {
		return domain.EducationItem{}, err
	}
	end, err := mapDate(e.End, fmt.Sprintf("education[%d].end", i), true)
	if err != nil {
		return domain.EducationItem{}, err
	}
	return domain.EducationItem{
		Degree:      string(e.Degree),
		Institution: string(e.Institution),
		Start:       start,
		End:         end,
	}, nil
}

const dateRule = "must be a date (YYYY, YYYY-MM, YYYY-MM-DD)"

func mapDate(n *strictString, path string, isEnd bool) (string, error) {
	if n == nil {
		return "", nil
	}
	v := strings.TrimSpace(string(*n))
	if v == "" {
		return "", validationError(path + ": " + dateRule)
	}
	if isEnd && strings.EqualFold(v, "present") {
		return "present", nil
	}
	if !datePattern.MatchString(v) {
		return "", validationError(path + ": " + dateRule)
	}
	return v, nil
}

func mapTargets(w *targetsWire) (domain.Targets, error) {
	t := domain.Targets{
		SalaryMin:   domain.SalaryMin{Amount: 10000, Currency: "EUR", Period: "year"},
		Locations:   []string{"Vigo", "Pontevedra"},
		WorkModes:   []string{"remote", "hybrid"},
		RoleFocus:   domain.RoleFocus{Title: "Software Developer", Technologies: []string{"Python", "Go", "Rust"}},
		Geographies: []string{"Spain", "EU", "US startups"},
	}
	if w.SalaryMin != nil {
		sm, err := mapSalaryMin(*w.SalaryMin)
		if err != nil {
			return t, err
		}
		t.SalaryMin = sm
	}
	if w.RoleFocus != nil {
		t.RoleFocus = mapRoleFocus(*w.RoleFocus)
	}
	if len(w.Locations) > 0 {
		t.Locations = stringSlice(w.Locations)
	}
	if len(w.WorkModes) > 0 {
		t.WorkModes = stringSlice(w.WorkModes)
	}
	if len(w.Geographies) > 0 {
		t.Geographies = stringSlice(w.Geographies)
	}
	return t, nil
}

func mapSalaryMin(w salaryMinWire) (domain.SalaryMin, error) {
	s := domain.SalaryMin{Amount: 10000, Currency: "EUR", Period: "year"}
	if w.Amount != nil {
		amount := *w.Amount
		if math.IsInf(amount, 0) || math.IsNaN(amount) || amount <= 0 {
			return s, validationError("targets.salary_min.amount: must be a number greater than 0")
		}
		s.Amount = amount
	}
	if w.Currency != nil {
		if *w.Currency == "" {
			return s, validationError("targets.salary_min.currency: must be a non-empty string")
		}
		s.Currency = string(*w.Currency)
	}
	if w.Period != nil {
		if *w.Period == "" {
			return s, validationError("targets.salary_min.period: must be one of day, month, year")
		}
		s.Period = string(*w.Period)
	}
	return s, nil
}

func mapRoleFocus(w roleFocusWire) domain.RoleFocus {
	rf := domain.RoleFocus{Title: "Software Developer", Technologies: []string{"Python", "Go", "Rust"}}
	if w.Title != "" {
		rf.Title = string(w.Title)
	}
	if len(w.Technologies) > 0 {
		rf.Technologies = stringSlice(w.Technologies)
	}
	return rf
}

func stringSlice(items []strictString) []string {
	out := make([]string, 0, len(items))
	for _, s := range items {
		out = append(out, string(s))
	}
	return out
}

func stringSliceOrNil(items []strictString) []string {
	if items == nil {
		return nil
	}
	return stringSlice(items)
}

func derefString(s *strictString) string {
	if s == nil {
		return ""
	}
	return string(*s)
}

// validationMessage maps the FIRST validator error to a sanitized, field-pathed
// message: the YAML path (Namespace minus the root struct name) + the rule. The
// field's VALUE is never read (fe.Value() would leak it).
func validationMessage(err error) string {
	var verl validator.ValidationErrors
	if errors.As(err, &verl) && len(verl) > 0 {
		fe := verl[0]
		_, path, _ := strings.Cut(fe.Namespace(), ".")
		if path == "" {
			path = fe.Field()
		}
		return path + ": " + ruleMessage(fe)
	}
	return genericDecodeError
}

func ruleMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "required"
	case "oneof":
		return "must be one of " + strings.ReplaceAll(fe.Param(), " ", ", ")
	default:
		return "invalid"
	}
}

var datePattern = regexp.MustCompile(`^\d{4}$|^\d{4}-\d{2}$|^\d{4}-\d{2}-\d{2}$`)

// resolveCvPaths sets each CvFile's Path: an absolute Ref passes through, a
// relative one resolves against the profile file's directory (spec OQ-8).
func resolveCvPaths(profile *domain.DeveloperProfile, profileDir string) {
	for i := range profile.Cv {
		ref := profile.Cv[i].Ref
		if filepath.IsAbs(ref) {
			profile.Cv[i].Path = ref
			continue
		}
		profile.Cv[i].Path = filepath.Join(profileDir, ref)
	}
}

// applyEnvOverrides layers the trusted owner .env (beside the profile) over the
// materialized placeholders. Overrides run AFTER strict validation + default
// materialization, so the schema is never weakened; a missing/unreadable .env
// is a no-op (placeholders stand — fresh-clone safe). An absent/blank/unparseable
// value leaves its placeholder.
func applyEnvOverrides(profile *domain.DeveloperProfile, profileDir string) {
	data, err := os.ReadFile(filepath.Join(profileDir, ".env"))
	if err != nil {
		return
	}
	env := parseEnv(string(data))
	if v, ok := envValue(env, "DEVELOPER_NAME"); ok {
		profile.Identity.Name = v
	}
	if v, ok := envValue(env, "BASE_LOCATION"); ok {
		profile.Identity.BaseLocation = v
	}
	if v, ok := envValue(env, "CURRENT_EMPLOYER"); ok {
		profile.EmploymentStatus.CurrentEmployer.Name = v
	}
	// The employer's domain: the .env supplies the real domain, which the
	// discretion policy then excludes (and its subdomains). It replaces the
	// (placeholder) YAML domains — .env is the owner's authoritative real value.
	if v, ok := envValue(env, "CURRENT_EMPLOYER_DOMAIN"); ok {
		profile.EmploymentStatus.CurrentEmployer.Domains = []string{v}
	}
	if v, ok := envValue(env, "SALARY_MIN"); ok {
		if amount, ok := parsePositiveFloat(v); ok {
			profile.Targets.SalaryMin.Amount = amount
		}
	}
}

// envValue returns a .env value and whether it is present and non-empty (a
// blank value leaves its placeholder).
func envValue(env map[string]string, key string) (string, bool) {
	v, ok := env[key]
	return v, ok && v != ""
}

// parsePositiveFloat parses a finite value > 0 (the .env SALARY_MIN guard).
func parsePositiveFloat(s string) (float64, bool) {
	amount, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(amount, 0) || math.IsNaN(amount) || amount <= 0 {
		return 0, false
	}
	return amount, true
}

// parseEnv parses KEY=VALUE lines (skipping # comments and blanks; trimming;
// stripping one layer of matching quotes).
func parseEnv(data string) map[string]string {
	env := make(map[string]string)
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		env[strings.TrimSpace(key)] = stripQuotes(strings.TrimSpace(value))
	}
	return env
}

func stripQuotes(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[0] == s[len(s)-1] {
		return s[1 : len(s)-1]
	}
	return s
}
