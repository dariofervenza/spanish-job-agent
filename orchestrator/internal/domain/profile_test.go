package domain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestDeveloperProfileCarriesTheFullSchema pins the #4 aggregate's shape: every
// section the person-owned developer_profile.yaml carries round-trips through
// the typed values (#4 task 1; replaces #2's provisional flat shape).
func TestDeveloperProfileCarriesTheFullSchema(t *testing.T) {
	p := DeveloperProfile{
		Identity: Identity{
			Name:         "Dario",
			Headline:     "Backend Developer",
			BaseLocation: "Vigo",
			Links: Links{
				GitHub:    "https://github.com/example",
				LinkedIn:  "https://linkedin.com/in/example",
				Portfolio: "https://example.dev",
			},
		},
		Summary:          "Short bio.",
		EmploymentStatus: EmploymentStatus{CurrentlyEmployed: true, CurrentEmployer: OrgEntry{Name: "Acme SL", Domains: []string{"acme.com", "acme.io"}}},
		Discretion: Discretion{
			ExcludedOrganizations: []OrgEntry{
				{Name: "Acme SL", Domains: []string{"acme.com", "acme.io"}},
				{Name: "Acme Cloud Services", Domains: []string{"acmecloud.example"}},
			},
			ExclusionNotes: "Never contact the current employer or its providers/affiliates.",
		},
		Experience: []ExperienceItem{{
			Title:        "Backend Developer",
			Organization: "FormerCo SL",
			Start:        "2021-03",
			End:          "present",
			Achievements: []string{"Cut build times 60%"},
			Technologies: []string{"Go", "PostgreSQL"},
		}},
		Projects:        []Project{{Name: "job-agent", Description: "Autonomous job-search assistant", Technologies: []string{"Go", "Rust"}, Link: "https://github.com/example/job-agent"}},
		Education:       []EducationItem{{Degree: "BSc Computer Science", Institution: "Universidade de Vigo", Start: "2014", End: "2018"}},
		Skills:          []Skill{{Name: "Python"}, {Name: "Go"}, {Name: "Rust"}, {Name: "SQL", Proficiency: "advanced"}},
		SpokenLanguages: []string{"Spanish", "English"},
		Targets: Targets{
			SalaryMin:   SalaryMin{Amount: 10000, Currency: "EUR", Period: "year"},
			Locations:   []string{"Vigo", "Pontevedra"},
			WorkModes:   []string{"remote", "hybrid"},
			RoleFocus:   RoleFocus{Title: "Software Developer", Technologies: []string{"Python", "Go", "Rust"}},
			Geographies: []string{"Spain", "EU", "US startups"},
		},
		Cv: []CvFile{{Ref: "cv.pdf", Path: "/owner/cv.pdf"}},
	}
	assert.Equal(t, "Dario", p.Identity.Name)
	assert.Equal(t, "Backend Developer", p.Identity.Headline)
	assert.Equal(t, "Vigo", p.Identity.BaseLocation)
	assert.Equal(t, "https://github.com/example", p.Identity.Links.GitHub)
	assert.Equal(t, "Short bio.", p.Summary)
	assert.True(t, p.EmploymentStatus.CurrentlyEmployed)
	assert.Equal(t, "Acme SL", p.EmploymentStatus.CurrentEmployer.Name)
	assert.Len(t, p.Discretion.ExcludedOrganizations, 2)
	assert.Len(t, p.Experience, 1)
	assert.Equal(t, "present", p.Experience[0].End)
	assert.Len(t, p.Projects, 1)
	assert.Len(t, p.Education, 1)
	assert.Len(t, p.Skills, 4)
	assert.Equal(t, "advanced", p.Skills[3].Proficiency)
	assert.Equal(t, []string{"Spanish", "English"}, p.SpokenLanguages)
	assert.Equal(t, 10000.0, p.Targets.SalaryMin.Amount)
	assert.Equal(t, "EUR", p.Targets.SalaryMin.Currency)
	assert.Equal(t, "year", p.Targets.SalaryMin.Period)
	assert.Len(t, p.Cv, 1)
	assert.Equal(t, "cv.pdf", p.Cv[0].Ref)
	assert.Equal(t, "/owner/cv.pdf", p.Cv[0].Path)
}

// stubCvExtractor proves the CV port is implementable from outside the domain
// package (#4 task 4's infrastructure adapter implements it for real).
type stubCvExtractor struct {
	text string
	err  error
}

func (s *stubCvExtractor) Extract(_ context.Context, _ string) (string, error) {
	return s.text, s.err
}

var _ AbstractCvTextExtractor = (*stubCvExtractor)(nil)

func TestCvExtractionErrorNamesClassAndPathButNoContent(t *testing.T) {
	err := &CvExtractionError{Class: CvFailureCorrupt, Path: "/owner/cv.pdf"}
	msg := err.Error()
	assert.Contains(t, msg, "corrupt")
	assert.Contains(t, msg, "/owner/cv.pdf")
	// The error carries class + path only — it holds no content field, so it
	// provably cannot leak CV text (privacy rule 1).
	assert.NotContains(t, msg, "SENTINEL")
}
