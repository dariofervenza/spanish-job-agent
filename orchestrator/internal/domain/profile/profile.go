// Package profile holds the person-owned DeveloperProfile aggregate and its
// value types (identity, targets, discretion, CV references). Pure data — the
// loader owns validation; the exclusion matching lives in the discretion package.
package profile

// DeveloperProfile is the person-owned source of truth for WHO the app is
// searching for and writing to: identity, background, skills, targets,
// discretion, and CV references (#4). It is materialized from
// developer_profile.yaml by the infrastructure profile loader and is pure data
// — no tags, no methods, no validation (schema validation lives in the loader;
// the discretion matching contract lives in DiscretionPolicy).
// developer_profile.yaml is person-owned and is NOT a config.yaml key (#3's
// person-owned boundary).
type DeveloperProfile struct {
	Identity         Identity
	Summary          string
	EmploymentStatus EmploymentStatus
	Discretion       Discretion
	Experience       []ExperienceItem
	Projects         []Project
	Education        []EducationItem
	Skills           []Skill
	SpokenLanguages  []string
	Targets          Targets
	Cv               []CvFile
}

// Identity maps to developer_profile.yaml's `identity` section.
type Identity struct {
	// Name maps to identity.name — the only unconditionally required field.
	Name string
	// Headline maps to identity.headline.
	Headline string
	// BaseLocation maps to identity.base_location.
	BaseLocation string
	// Links maps to identity.links.
	Links Links
}

// Links maps to identity.links (reference only, never scraped).
type Links struct {
	GitHub    string
	LinkedIn  string
	Portfolio string
}

// EmploymentStatus maps to developer_profile.yaml's `employment_status`.
type EmploymentStatus struct {
	// CurrentlyEmployed maps to employment_status.currently_employed — it arms
	// the implicit current_employer discretion rule.
	CurrentlyEmployed bool
	// CurrentEmployer maps to employment_status.current_employer.
	CurrentEmployer OrgEntry
}

// OrgEntry is the shared entry shape of current_employer AND
// excluded_organizations entries (the spec: "same entry shape … so matching is
// unambiguous"). It maps to a `current_employer` object or an
// `excluded_organizations` list item.
type OrgEntry struct {
	// Name maps to the entry's `name`.
	Name string
	// Domains maps to the entry's `domains`.
	Domains []string
}

// Discretion maps to developer_profile.yaml's `discretion` — the
// GDPR/discretion guardrail (never contact the current employer or its
// providers/affiliates).
type Discretion struct {
	// ExcludedOrganizations maps to discretion.excluded_organizations.
	ExcludedOrganizations []OrgEntry
	// ExclusionNotes maps to discretion.exclusion_notes.
	ExclusionNotes string
}

// ExperienceItem maps to an `experience` list item (may be sparse when a CV is
// provided — the CV is the final truth for fit).
type ExperienceItem struct {
	Title        string
	Organization string
	Start        string
	End          string
	Achievements []string
	Technologies []string
}

// Project maps to a `projects` list item.
type Project struct {
	Name         string
	Description  string
	Technologies []string
	Link         string
}

// EducationItem maps to an `education` list item.
type EducationItem struct {
	Degree      string
	Institution string
	Start       string
	End         string
}

// Skill maps to a `skills` list item; the string shorthand materializes
// Proficiency as "".
type Skill struct {
	Name        string
	Proficiency string
}

// Targets maps to developer_profile.yaml's `targets` — person-owned, NOT a
// config.yaml key (#3's boundary). Omitted fields materialize the confirmed
// product-goal defaults.
type Targets struct {
	SalaryMin   SalaryMin
	Locations   []string
	WorkModes   []string
	RoleFocus   RoleFocus
	Geographies []string
}

// SalaryMin maps to targets.salary_min (a placeholder floor; the owner's real
// floor is supplied via .env — see the infra profile loader).
type SalaryMin struct {
	Amount   float64
	Currency string
	Period   string
}

// RoleFocus maps to targets.role_focus.
type RoleFocus struct {
	Title        string
	Technologies []string
}

// CvFile maps to a `cv` list entry. Ref is the entry as listed in the YAML
// (diagnostics may name it); Path is the resolved absolute path.
type CvFile struct {
	Ref  string
	Path string
}
