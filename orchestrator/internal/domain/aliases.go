package domain

// Concept-package re-exports. The aggregates now LIVE in concept subpackages
// (jobs/, profile/, company/, outreach/, discretion/) — that is the real home
// of each type. These aliases keep the `domain.X` surface intact so the ~20
// consumers and the domain tests keep compiling while they migrate onto the
// concept packages incrementally (each consumer can switch `domain.Offer` →
// `jobs.Offer` in its own commit). Pure aliases + constant/function re-exports;
// no logic, no I/O — domain purity is preserved.

import (
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/company"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/discretion"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/jobs"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/outreach"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain/profile"
)

// --- jobs (normalized_job.go, offer.go) ---

// NormalizedJob is re-exported from the jobs package.
type NormalizedJob = jobs.NormalizedJob

// NormalizeKey is re-exported from the jobs package (it owns the function:
// Offer.ContentHash — the only domain-layer consumer — cannot import this
// package without a cycle). The canonical surface for infrastructure.
var NormalizeKey = jobs.NormalizeKey

// Offer is re-exported from the jobs package.
type Offer = jobs.Offer

// OfferStatus is re-exported from the jobs package.
type OfferStatus = jobs.OfferStatus

// WorkMode is re-exported from the jobs package (mirrors the engine's shared
// vocabulary — engine/src/domain/vocabulary/taxonomy.rs).
type WorkMode = jobs.WorkMode

// Offer lifecycle states + work modes, re-exported from the jobs package.
const (
	OfferNew         = jobs.OfferNew
	OfferFiltered    = jobs.OfferFiltered
	OfferEvaluated   = jobs.OfferEvaluated
	OfferShortlisted = jobs.OfferShortlisted
	OfferDiscarded   = jobs.OfferDiscarded
	OfferApplied     = jobs.OfferApplied

	WorkModeRemote = jobs.WorkModeRemote
	WorkModeHybrid = jobs.WorkModeHybrid
	WorkModeOnSite = jobs.WorkModeOnSite
)

// --- profile (profile.go) ---

// DeveloperProfile is re-exported from the profile package.
type DeveloperProfile = profile.DeveloperProfile

// Identity is re-exported from the profile package.
type Identity = profile.Identity

// Links is re-exported from the profile package.
type Links = profile.Links

// EmploymentStatus is re-exported from the profile package.
type EmploymentStatus = profile.EmploymentStatus

// OrgEntry is re-exported from the profile package.
type OrgEntry = profile.OrgEntry

// Discretion is re-exported from the profile package.
type Discretion = profile.Discretion

// ExperienceItem is re-exported from the profile package.
type ExperienceItem = profile.ExperienceItem

// Project is re-exported from the profile package.
type Project = profile.Project

// EducationItem is re-exported from the profile package.
type EducationItem = profile.EducationItem

// Skill is re-exported from the profile package.
type Skill = profile.Skill

// Targets is re-exported from the profile package.
type Targets = profile.Targets

// SalaryMin is re-exported from the profile package.
type SalaryMin = profile.SalaryMin

// RoleFocus is re-exported from the profile package.
type RoleFocus = profile.RoleFocus

// CvFile is re-exported from the profile package.
type CvFile = profile.CvFile

// --- company (company.go) ---

// Company is re-exported from the company package.
type Company = company.Company

// Classification is re-exported from the company package (mirrors the
// engine's shared vocabulary — engine/src/domain/vocabulary/taxonomy.rs).
type Classification = company.Classification

// Company classifications, re-exported from the company package.
const (
	ClassificationActive    = company.ClassificationActive
	ClassificationPotential = company.ClassificationPotential
)

// --- outreach (draft.go, contact.go) ---

// Draft is re-exported from the outreach package.
type Draft = outreach.Draft

// Language is re-exported from the outreach package.
type Language = outreach.Language

// DraftStatus is re-exported from the outreach package.
type DraftStatus = outreach.DraftStatus

// Contact is re-exported from the outreach package (#6's contacts-table
// aggregate; it supersedes the foundation's Outreach sketch).
type Contact = outreach.Contact

// ContactStatus is re-exported from the outreach package.
type ContactStatus = outreach.ContactStatus

// Draft languages + draft/contact lifecycle states, re-exported from the
// outreach package.
const (
	LanguageES = outreach.LanguageES
	LanguageEN = outreach.LanguageEN

	DraftProposed   = outreach.DraftProposed
	DraftEdited     = outreach.DraftEdited
	DraftApproved   = outreach.DraftApproved
	DraftDeclined   = outreach.DraftDeclined
	DraftSent       = outreach.DraftSent
	DraftSendFailed = outreach.DraftSendFailed

	ContactProposed  = outreach.ContactProposed
	ContactSent      = outreach.ContactSent
	ContactReplied   = outreach.ContactReplied
	ContactInterview = outreach.ContactInterview
	ContactOffer     = outreach.ContactOffer
	ContactRejected  = outreach.ContactRejected
	ContactGhosted   = outreach.ContactGhosted
)

// --- discretion (discretion.go) ---

// DiscretionPolicy is re-exported from the discretion package.
type DiscretionPolicy = discretion.Policy

// OrganizationRef is re-exported from the discretion package.
type OrganizationRef = discretion.OrganizationRef

// ExclusionDecision is re-exported from the discretion package.
type ExclusionDecision = discretion.ExclusionDecision

// Discretion rule/entry identifiers, re-exported from the discretion package.
const (
	RuleCurrentEmployer  = discretion.RuleCurrentEmployer
	RuleDomain           = discretion.RuleDomain
	RuleName             = discretion.RuleName
	EntryCurrentEmployer = discretion.EntryCurrentEmployer
)

// NewDiscretionPolicy is re-exported from the discretion package; Go has no
// function aliases, so it is a var (calling it is identical).
var NewDiscretionPolicy = discretion.NewPolicy
