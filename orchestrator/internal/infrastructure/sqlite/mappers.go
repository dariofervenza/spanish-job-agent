package sqlite

import (
	"time"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/actionproposal"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/company"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/contact"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/draft"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/offer"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/profilecvref"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent/researchrun"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// The domain ↔ Ent-entity converters. Rules (#6 Task 5 + BD 18/19, adapted to
// the Ent-native migration): the repositories — not the callers — always
// recompute the derived keys (NormalizedName, NormalizedEmail, LocationKey,
// the content hash) from the plain fields on every write, so a consumer
// cannot supply a mismatched key; timestamps are stamped by the repositories
// in UTC (BD 9); JSON arrays are []string and Ent's JSON columns store them
// as arrays ([] when empty — the mapper never passes nil).
//
// Ent loads optional scalars as zero values, so the read direction maps
// ""/zero-time/0 back to NULL (nil) — Ent cannot distinguish a stored empty
// string from NULL, and the repositories are the only writers (they store
// NULL for unset optionals), so the distinction never matters in practice.
//
// Typed Go enums REPLACE the old DB CHECK constraints (owner amendment
// 2026-12-31): the write-direction enum converters below validate the domain
// value against the generated enum's value set and return the SANITIZED
// InvalidValueError (field path only — never the rejected value, #6 privacy;
// Ent's own validator text would carry the value).

// --- derived dedup keys (thin calls to domain.NormalizeKey — the single
// implementation — so the DB dedup keys, the location_key column, and the
// hash's location component can never drift apart) ---

func normalizedCompanyName(name string) string { return domain.NormalizeKey(name) }

func normalizedContactEmail(email string) string { return domain.NormalizeKey(email) }

func offerLocationKey(location *string) string {
	if location == nil {
		return ""
	}
	return domain.NormalizeKey(*location)
}

// offerContentHash derives the stored content hash: NULL when external_id is
// present (those offers dedup by (source_portal, external_id)); else the
// source-scoped sha256 from the domain method (HANDOFF §4 R3 — consumers use
// the method; no field shadows it).
func offerContentHash(o domain.Offer) *string {
	if o.ExternalID != nil {
		return nil
	}
	hash := o.ContentHash()
	return &hash
}

// --- enum converters (write direction: domain value → Ent enum, validated) ---

func companyClassification(c domain.Classification) (company.Classification, error) {
	v := company.Classification(c)
	switch v {
	case company.ClassificationActive, company.ClassificationPotential:
		return v, nil
	}
	return "", &domain.InvalidValueError{Field: "companies.classification"}
}

func offerStatus(s domain.OfferStatus) (offer.Status, error) {
	v := offer.Status(s)
	switch v {
	case offer.StatusNew, offer.StatusFiltered, offer.StatusEvaluated,
		offer.StatusShortlisted, offer.StatusDiscarded, offer.StatusApplied:
		return v, nil
	}
	return "", &domain.InvalidValueError{Field: "offers.status"}
}

// offerWorkMode maps the domain's nullable work mode; nil (and an empty
// value) stores NULL.
func offerWorkMode(m *domain.WorkMode) (*offer.WorkMode, error) {
	if m == nil || *m == "" {
		return nil, nil
	}
	v := offer.WorkMode(*m)
	switch v {
	case offer.WorkModeRemote, offer.WorkModeHybrid, offer.WorkModeOnSite:
		return &v, nil
	}
	return nil, &domain.InvalidValueError{Field: "offers.work_mode"}
}

// workModeFromEnt maps a loaded Ent work mode to the domain's nullable enum
// (NULL loads as the zero value → nil).
func workModeFromEnt(m offer.WorkMode) *domain.WorkMode {
	if m == "" {
		return nil
	}
	v := domain.WorkMode(m.String())
	return &v
}

func draftLanguage(s domain.Language) (draft.Language, error) {
	v := draft.Language(s)
	switch v {
	case draft.LanguageEs, draft.LanguageEn:
		return v, nil
	}
	return "", &domain.InvalidValueError{Field: "drafts.language"}
}

func draftStatus(s domain.DraftStatus) (draft.Status, error) {
	v := draft.Status(s)
	switch v {
	case draft.StatusProposed, draft.StatusEdited, draft.StatusApproved,
		draft.StatusDeclined, draft.StatusSent, draft.StatusSendFailed:
		return v, nil
	}
	return "", &domain.InvalidValueError{Field: "drafts.status"}
}

func contactStatus(s domain.ContactStatus) (contact.Status, error) {
	v := contact.Status(s)
	switch v {
	case contact.StatusProposed, contact.StatusSent, contact.StatusReplied,
		contact.StatusInterview, contact.StatusOffer, contact.StatusRejected,
		contact.StatusGhosted:
		return v, nil
	}
	return "", &domain.InvalidValueError{Field: "contacts.status"}
}

func runStatus(s domain.RunStatus) (researchrun.Status, error) {
	v := researchrun.Status(s)
	switch v {
	case researchrun.StatusRunning, researchrun.StatusCompleted, researchrun.StatusFailed:
		return v, nil
	}
	return "", &domain.InvalidValueError{Field: "research_runs.status"}
}

// profileCVRefFormat / gateDecision / outcomePtr restore #6's CHECK-constrained
// enums (format, gate_decision, outcome) as Ent enums: the domain keeps plain
// strings until #4/#10 own typed concepts, so the storage boundary validates
// (sanitized error, never the value) and converts.
func profileCVRefFormat(f string) (profilecvref.Format, error) {
	v := profilecvref.Format(f)
	switch v {
	case profilecvref.FormatPdf, profilecvref.FormatDocx:
		return v, nil
	}
	return "", &domain.InvalidValueError{Field: "profile_cv_refs.format"}
}

func gateDecision(g string) (actionproposal.GateDecision, error) {
	v := actionproposal.GateDecision(g)
	switch v {
	case actionproposal.GateDecisionAllowed, actionproposal.GateDecisionDenied:
		return v, nil
	}
	return "", &domain.InvalidValueError{Field: "action_proposals.gate_decision"}
}

func outcomePtr(o *string) (*actionproposal.Outcome, error) {
	if o == nil || *o == "" {
		return nil, nil
	}
	v := actionproposal.Outcome(*o)
	switch v {
	case actionproposal.OutcomeExecuted, actionproposal.OutcomeFailed, actionproposal.OutcomeSkipped:
		return &v, nil
	}
	return nil, &domain.InvalidValueError{Field: "action_proposals.outcome"}
}

// --- read direction: Ent entity → domain aggregate (total; the typed Ent
// columns make a decode failure impossible — corruption surfaces as a query
// error, which the repositories map to the sanitized UnexpectedError) ---

func companyFromEnt(e *ent.Company) domain.Company {
	return domain.Company{
		ID:             int64(e.ID),
		Name:           e.Name,
		NormalizedName: e.NormalizedName,
		Domains:        e.Domains,
		Classification: domain.Classification(e.Classification),
		WhatTheyDo:     nilIfEmpty(e.WhatTheyDo),
		TechStack:      e.TechStack,
		Location:       nilIfEmpty(e.Location),
		Website:        nilIfEmpty(e.Website),
		Provenance:     nilIfEmpty(e.Provenance),
		CreatedAt:      e.CreatedAt,
		UpdatedAt:      e.UpdatedAt,
	}
}

func offerFromEnt(e *ent.Offer) domain.Offer {
	return domain.Offer{
		ID:                int64(e.ID),
		CompanyID:         int64(e.CompanyID),
		Title:             e.Title,
		Location:          nilIfEmpty(e.Location),
		LocationKey:       e.LocationKey,
		SalarySignals:     nilIfEmpty(e.SalarySignals),
		URL:               nilIfEmpty(e.URL),
		Provenance:        nilIfEmpty(e.Provenance),
		WorkMode:          workModeFromEnt(e.WorkMode),
		RequiredKnowledge: e.RequiredKnowledge,
		Technologies:      e.Technologies,
		SourcePortal:      e.SourcePortal,
		ExternalID:        nilIfEmpty(e.ExternalID),
		RawPayload:        e.RawPayload,
		Status:            domain.OfferStatus(e.Status.String()),
		Score:             nilIfZeroFloat(e.Score),
		ScoreRationale:    nilIfEmpty(e.ScoreRationale),
		FirstSeenAt:       e.FirstSeenAt,
		LastSeenAt:        e.LastSeenAt,
		UpdatedAt:         e.UpdatedAt,
	}
}

func draftFromEnt(e *ent.Draft) domain.Draft {
	return domain.Draft{
		ID:                int64(e.ID),
		CompanyID:         int64(e.CompanyID),
		OfferID:           intToIDPtr(e.OfferID),
		Recipient:         e.Recipient,
		Subject:           e.Subject,
		Body:              e.Body,
		Language:          domain.Language(e.Language.String()),
		Status:            domain.DraftStatus(e.Status.String()),
		Revision:          e.Revision,
		HumanTouched:      e.HumanTouched,
		EditedAt:          nilIfZeroTime(e.EditedAt),
		ApprovedRevision:  nilIfZeroInt(e.ApprovedRevision),
		ApprovedRecipient: nilIfEmpty(e.ApprovedRecipient),
		SendAttempts:      e.SendAttempts,
		SentAt:            nilIfZeroTime(e.SentAt),
		LastError:         nilIfEmpty(e.LastError),
		CreatedAt:         e.CreatedAt,
		UpdatedAt:         e.UpdatedAt,
	}
}

func contactFromEnt(e *ent.Contact) domain.Contact {
	return domain.Contact{
		ID:              int64(e.ID),
		CompanyID:       int64(e.CompanyID),
		Name:            nilIfEmpty(e.Name),
		Email:           e.Email,
		NormalizedEmail: e.NormalizedEmail,
		EligibleRole:    e.EligibleRole,
		Evidence:        e.Evidence,
		Status:          domain.ContactStatus(e.Status.String()),
		DraftID:         intToIDPtr(e.DraftID),
		ContactedAt:     nilIfZeroTime(e.ContactedAt),
		LastOutreachAt:  nilIfZeroTime(e.LastOutreachAt),
		OutcomeNotes:    nilIfEmpty(e.OutcomeNotes),
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

func researchRunFromEnt(e *ent.ResearchRun) domain.ResearchRun {
	return domain.ResearchRun{
		ID:        int64(e.ID),
		Status:    domain.RunStatus(e.Status.String()),
		StartedAt: e.StartedAt,
		EndedAt:   nilIfZeroTime(e.EndedAt),
		Error:     nilIfEmpty(e.Error),
		Summary:   nilIfEmpty(e.Summary),
	}
}

func workerStateFromEnt(e *ent.WorkerState) domain.WorkerState {
	return domain.WorkerState{
		Portal:      e.Portal,
		Cursor:      e.Cursor,
		TokenBucket: nilIfEmpty(e.TokenBucket),
		LastRunAt:   nilIfZeroTime(e.LastRunAt),
		UpdatedAt:   e.UpdatedAt,
	}
}

func profileCVRefFromEnt(e *ent.ProfileCVRef) domain.ProfileCVRef {
	return domain.ProfileCVRef{
		ID:          int64(e.ID),
		Ref:         e.Ref,
		SHA256:      e.Sha256,
		Format:      e.Format.String(),
		FirstSeenAt: e.FirstSeenAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func actionProposalFromEnt(e *ent.ActionProposal) domain.ActionProposal {
	return domain.ActionProposal{
		ID:           int64(e.ID),
		RunID:        intToIDPtr(e.RunID),
		ActionType:   e.ActionType,
		Payload:      e.Payload,
		GateDecision: e.GateDecision.String(),
		GateReason:   nilIfEmpty(e.GateReason),
		Outcome:      nilIfEmpty(e.Outcome.String()),
		CreatedAt:    e.CreatedAt,
	}
}

// --- value helpers shared by the repositories' write paths ---

// orEmpty keeps a JSON array column an ARRAY: nil/empty → []string{} so the
// column stores [] (the spec's JSON-array rule), never null.
func orEmpty(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

// utcPtr normalizes a nullable consumer timestamp to UTC (#6: stored
// timestamps are RFC3339 UTC; repository-stamped times are already UTC).
func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := t.UTC()
	return &v
}

// applyOpt is the update builder's set-or-clear for one optional column: a
// refresh writes EVERY refreshed column, so nil must CLEAR the stale value
// (SetNillable would skip it and preserve the old one). The builders mutate
// in place; the returned builder is discarded by every caller.
func applyOpt[T, R any](v *T, set func(T) R, unset func() R) R {
	if v != nil {
		return set(*v)
	}
	return unset()
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nilIfZeroTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func nilIfZeroInt(i int) *int {
	if i == 0 {
		return nil
	}
	return &i
}

func nilIfZeroFloat(f float64) *float64 {
	if f == 0 {
		return nil
	}
	return &f
}

// intToIDPtr maps an Ent int id to the domain's nullable *int64 (0 = NULL).
func intToIDPtr(i int) *int64 {
	if i == 0 {
		return nil
	}
	v := int64(i)
	return &v
}

// idToIntPtr maps the domain's nullable *int64 id to the Ent *int create
// argument (nil stays nil → NULL column).
func idToIntPtr(i *int64) *int {
	if i == nil {
		return nil
	}
	v := int(*i)
	return &v
}
