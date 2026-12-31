package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Contact holds the schema definition for the Contact entity — #6's `contacts`
// table (the tracked decision-maker; supersedes the foundation's Outreach).
// Typed enum replaces the old DB CHECK. normalized_email is the global dedup
// key; the repository stamps it (trim+lowercase) and applies first-wins on a
// company_id mismatch (a shared mailbox must not silently move a contact).
type Contact struct {
	ent.Schema
}

// Fields of the Contact. company_id (required FK, NOT NULL — #6 invariant 9)
// and draft_id (optional FK — the draft that produced this outreach) are
// declared FK columns; the company/draft edges' .Field() links the REFERENCES.
func (Contact) Fields() []ent.Field {
	return []ent.Field{
		field.Int("company_id"),
		field.Int("draft_id").Optional(),
		field.String("name").Optional(),
		field.String("email"),
		field.String("normalized_email").Unique(),
		field.String("eligible_role"),
		field.String("evidence").Default("{}"), // opaque JSON (F12 evidence); #9 owns the shape
		field.Enum("status").
			Values("proposed", "sent", "replied", "interview", "offer", "rejected", "ghosted").
			Default("proposed"),
		field.Time("contacted_at").Optional(),
		field.Time("last_outreach_at").Optional(), // cooldown anchor; the window is #19's
		field.String("outcome_notes").Optional(),
		field.Time("created_at"),
		field.Time("updated_at"),
	}
}

// Edges of the Contact — edge.From is the "belongs to" (M2O) side, so the FKs
// land ON contacts: company_id (.Ref("contacts")→Company, .Required() for #6
// invariant 9) + draft_id (.Ref("contacts")→Draft, optional — the draft that
// produced this outreach).
func (Contact) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("company", Company.Type).Ref("contacts").Unique().Required().Field("company_id"),
		edge.From("draft", Draft.Type).Ref("contacts").Unique().Field("draft_id"),
	}
}

// Indexes of the Contact — #6's DDL company_id FK index (ListByCompany is the
// cooldown query surface #19 consults). Restored 2026-12-31: index.Fields
// names the DECLARED company_id column (the earlier drop targeted index.Edges,
// which resolves the relation as O2M).
func (Contact) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("company_id"),
	}
}
