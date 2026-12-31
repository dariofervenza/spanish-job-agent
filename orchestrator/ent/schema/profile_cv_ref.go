package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ProfileCVRef holds the schema definition for the ProfileCVRef entity — #6's
// `profile_cv_refs` table: the reference path as written in
// developer_profile.yaml + its content hash + format. References ONLY — no CV
// text is cached (a changed hash ⇒ the consumer re-extracts; #4 owns that rule,
// and a cache would be a sensitive at-rest copy). The (ref, sha256) pair is the
// DB-enforced dedup key.
type ProfileCVRef struct {
	ent.Schema
}

// Fields of the ProfileCVRef. format is a typed enum (restoring #6's CHECK
// constraint 'pdf','docx' as an Ent enum — the owner's amendment: typed
// enums replace DB CHECKs; the repository mapper validates + converts).
func (ProfileCVRef) Fields() []ent.Field {
	return []ent.Field{
		field.String("ref"),
		field.String("sha256"),
		field.Enum("format").Values("pdf", "docx"),
		field.Time("first_seen_at"),
		field.Time("updated_at"),
	}
}

// Indexes of the ProfileCVRef — the (ref, sha256) dedup key (review finding 1's
// cheap option: the schema matches the normative dedup table and the port's
// Upsert "(by ref+sha256)" contract).
func (ProfileCVRef) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("ref", "sha256").Unique(),
	}
}
