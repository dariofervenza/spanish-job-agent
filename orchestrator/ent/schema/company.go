package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Company holds the schema definition for the Company entity — #6's
// `companies` table (the dedup key is normalized_name; domains/tech_stack are
// JSON arrays; the discretion exclusion list is NOT stored here — #4 policy +
// person-owned YAML).
type Company struct {
	ent.Schema
}

// Fields of the Company.
func (Company) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.String("normalized_name").Unique(),
		field.JSON("domains", []string{}),
		field.Enum("classification").Values("active", "potential"),
		field.String("what_they_do").Optional(),
		field.JSON("tech_stack", []string{}),
		field.String("location").Optional(),
		field.String("website").Optional(),
		field.String("provenance").Optional(),
		field.Time("created_at"),
		field.Time("updated_at"),
	}
}

// Edges of the Company — the "has many" (O2M) side; each child declares the
// matching edge.From back-reference (.Ref) that puts the company_id FK ON the
// child. No FK column lands on companies.
func (Company) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("offers", Offer.Type),
		edge.To("drafts", Draft.Type),
		edge.To("contacts", Contact.Type),
	}
}
