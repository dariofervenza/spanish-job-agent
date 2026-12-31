// Package jobs holds the job-posting domain types: the engine's NormalizedJob
// normalization output and the Offer aggregate with its CHECK-pinned status.
package jobs

// NormalizedJob is the engine's normalization output (#1's Job shape).
//
// It carries no Offer identity (id, companyID, status, provenance) because
// the engine cannot know them; the use case and storage (#6) fill those and
// map NormalizedJob to the Offer aggregate. Location and Salary are
// pointers so proto3 presence distinguishes null from empty string (they
// mirror #1's `optional string location/salary`).
type NormalizedJob struct {
	Company           string
	Position          string
	Location          *string
	Salary            *string
	RequiredKnowledge []string
	Technologies      []string
}
