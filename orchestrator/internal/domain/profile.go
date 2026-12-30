package domain

// DeveloperProfile reserves the discretion-relevant fields the orchestrator
// needs to enforce exclusions. The remaining groups — identity, background,
// skills, preferences/targets, links, CV refs — are #4's schema; the
// foundation resolves the profile PATH only (#4 owns loading, validation,
// and the DiscretionPolicy). developer_profile.yaml is person-owned and is
// NOT a config.yaml key (#3's person-owned boundary).
type DeveloperProfile struct {
	Employed          bool
	CurrentEmployer   string
	ExcludedCompanies []string
}
