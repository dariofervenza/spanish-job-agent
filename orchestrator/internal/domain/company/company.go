// Package company holds the Company aggregate (a discovered employer). Pure
// data — discovery (#9) and storage (#6) own the rest. Decision-maker contacts
// are the outreach package's Contact aggregate (#6's `contacts` table), not a
// field here; the discretion exclusion list is person-owned YAML (#4), never
// a column.
package company

import "time"

// Classification is a company's hiring status (#6's `companies.classification`).
// It MIRRORS the engine's shared vocabulary (engine/src/domain/vocabulary/
// taxonomy.rs — Classification): the two value sets must stay in sync.
type Classification string

// The classifications #6's companies.classification allows (the engine
// vocabulary's wire forms — lowercase snake_case).
const (
	// ClassificationActive — operating / hiring now.
	ClassificationActive Classification = "active"
	// ClassificationPotential — not hiring now, but a target.
	ClassificationPotential Classification = "potential"
)

// Company is a discovered employer (#6's `companies` table). Nullable columns
// are pointer types so NULL stays NULL; NormalizedName is the dedup key,
// recomputed by the repository on every write (#6 BD 18) — consumers never
// supply it. Domains are exactly the fields DiscretionPolicy.Check consumes
// (#6 privacy rule 1); the exclusion list itself lives in the person-owned
// developer_profile.yaml, never in the DB.
type Company struct {
	ID             int64
	Name           string
	NormalizedName string
	Domains        []string
	Classification Classification
	WhatTheyDo     *string
	TechStack      []string
	Location       *string
	Website        *string
	Provenance     *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
