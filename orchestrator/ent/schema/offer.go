package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Offer holds the schema definition for the Offer entity — #6's `offers`
// table. ONE entity for job listings (no separate "position"). Typed enums
// replace the old DB CHECK constraints (owner amendment 2026-12-31). Dedup:
// (source_portal, external_id) when external_id is set, else the source-scoped
// content_hash (NULL when external_id is present) — the repository derives both.
type Offer struct {
	ent.Schema
}

// Fields of the Offer. company_id is the declared FK column to companies (the
// company edge's .Field("company_id") links the REFERENCES to it); required, so
// NOT NULL (#6 invariant 9). Ent types it int (the id type); the repository
// mapper converts to/from the domain's int64.
func (Offer) Fields() []ent.Field {
	return []ent.Field{
		field.Int("company_id"),
		field.String("title"),
		field.String("location").Optional(),
		field.String("location_key").Default(""),
		field.Enum("work_mode").
			Values("remote", "hybrid", "on_site").
			Optional(),
		field.String("salary_signals").Optional(),
		field.JSON("required_knowledge", []string{}),
		field.JSON("technologies", []string{}),
		field.String("source_portal"),
		field.String("external_id").Optional(),
		field.String("content_hash").Optional().Unique(),
		field.String("url").Optional(),
		field.String("raw_payload"),
		field.String("provenance").Optional(),
		field.Enum("status").
			Values("new", "filtered", "evaluated", "shortlisted", "discarded", "applied").
			Default("new"),
		field.Float("score").Optional(),
		field.String("score_rationale").Optional(),
		field.Time("first_seen_at"),
		field.Time("last_seen_at"),
		field.Time("updated_at"),
	}
}

// Edges of the Offer — edge.From("company") is the "belongs to" (M2O) side, so
// the FK company_id lands ON offers; .Ref("offers") links to Company's edge.To,
// .Unique() marks the M2O, and .Required() preserves #6 invariant 9 (company_id
// NOT NULL; an offer is never stored unlinked — edges are optional by default).
// edge.To("drafts") is the "has many" side for Draft.offer (offer_id FK lands on
// drafts). The repository also rejects a non-positive company_id fail-closed.
func (Offer) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("company", Company.Type).Ref("offers").Unique().Required().Field("company_id"),
		edge.To("drafts", Draft.Type),
	}
}

// Indexes of the Offer — the (source_portal, external_id) dedup key and the
// status query index, plus #6's DDL company_id FK index (ListByCompany
// queries it). Restored 2026-12-31: index.Fields names the DECLARED company_id
// column (the earlier drop targeted index.Edges, which resolves the relation
// as O2M); FK enforcement comes from the edge either way.
func (Offer) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("source_portal", "external_id").Unique(),
		index.Fields("status"),
		index.Fields("company_id"),
	}
}
