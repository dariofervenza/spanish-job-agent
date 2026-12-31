// Package company holds the Company aggregate (a discovered employer) and its
// decision-maker Contacts. Pure data — discovery (#9) and storage (#6) own the rest.
package company

// Company is a discovered employer. Contract-level only; the research spec
// (#9) owns discovery and the storage spec (#6) owns the schema. Excluded
// is the spec's "discretion flags" placeholder — #4 owns the
// DiscretionPolicy that computes it.
type Company struct {
	ID             string
	Name           string
	WhatTheyDo     string
	Location       string
	BusinessEmail  string
	Technologies   []string
	DecisionMakers []Contact
	Excluded       bool
}

// Contact is a decision-maker at a Company (#9 identifies them under F12;
// #19 tracks outreach to them).
type Contact struct {
	ID            string
	CompanyID     string
	Name          string
	Role          string
	BusinessEmail string
}
