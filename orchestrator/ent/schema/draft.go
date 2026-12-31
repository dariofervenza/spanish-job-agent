package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Draft holds the schema definition for the Draft entity — #6's `drafts`
// table. Unified (company + OPTIONAL offer). Typed enums replace the old DB
// CHECK constraints (owner amendment); the lifecycle + F13 approval-binding
// fields are persisted faithfully — transitions are #21's, not the schema's.
type Draft struct {
	ent.Schema
}

// Fields of the Draft. company_id (required FK, NOT NULL — #6 invariant 9) and
// offer_id (optional FK — the unified draft's OPTIONAL offer) are declared FK
// columns; the company/offer edges' .Field() links the REFERENCES to them.
func (Draft) Fields() []ent.Field {
	return []ent.Field{
		field.Int("company_id"),
		field.Int("offer_id").Optional(),
		field.String("recipient"),
		field.String("subject").Default(""),
		field.String("body").Default(""),
		field.Enum("language").Values("es", "en"),
		field.Enum("status").
			Values("proposed", "edited", "approved", "declined", "sent", "send_failed").
			Default("proposed"),
		field.Int("revision").Default(1),
		field.Bool("human_touched").Default(false),
		field.Time("edited_at").Optional(),
		field.Int("approved_revision").Optional(),
		field.String("approved_recipient").Optional(),
		field.Int("send_attempts").Default(0),
		field.Time("sent_at").Optional(),
		field.String("last_error").Optional(), // sanitized class only; never SMTP creds
		field.Time("created_at"),
		field.Time("updated_at"),
	}
}

// Edges of the Draft — edge.From is the "belongs to" (M2O) side, so the FKs
// land ON drafts: company_id (.Ref("drafts")→Company, .Required() for #6
// invariant 9) + offer_id (.Ref("drafts")→Offer, optional — the unified draft's
// OPTIONAL offer). edge.To("contacts") is the "has many" side for Contact.draft
// (draft_id FK lands on contacts).
func (Draft) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("company", Company.Type).Ref("drafts").Unique().Required().Field("company_id"),
		edge.From("offer", Offer.Type).Ref("drafts").Unique().Field("offer_id"),
		edge.To("contacts", Contact.Type),
	}
}

// Indexes of the Draft — the status query index plus #6's DDL company_id FK
// index (ListByCompany... #6's drafts_company_idx; restored 2026-12-31:
// index.Fields names the DECLARED company_id column — the earlier drop
// targeted index.Edges, which resolves the relation as O2M).
func (Draft) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status"),
		index.Fields("company_id"),
	}
}
