// Package domain is the orchestrator's pure business core: aggregates,
// value objects, domain services, ports (interfaces), and typed errors.
//
// Purity rules: synchronous and pure — no I/O, no DB, no gRPC, no ORM, no
// serialization, no goroutines performing I/O. It imports nothing outward
// (only stdlib and its own subpackages); context.Context is allowed in port
// signatures per the spec's own sketch.
//
// Module layout (one concept per folder, the Rust engine's domain/ shape):
//
//	company/     Company + Classification          outreach/   Draft + Contact (+ their enums)
//	cvref/       ProfileCVRef                      ports/      EVERY port boundary (engine, CV,
//	discretion/  DiscretionPolicy (yaml-fed)                 profile, connectors, mailer, unit
//	jobs/        NormalizedJob + Offer (+ enums)             of work, the 8 storage repositories)
//	profile/     DeveloperProfile (yaml-fed)       proposal/   ActionProposal (audit trail)
//	research/    ResearchRun (+ RunStatus)         checkpoint/ WorkerState (daemon checkpoints)
//
// The concept packages are the real homes; aliases.go re-exports every type
// and constant here so the `domain.X` surface keeps resolving while consumers
// migrate onto the concept packages at their own pace. The error taxonomy
// (errors.go) and the three cross-cutting pin tests stay at the package root
// (the taxonomy is cross-concept, like the Rust engine's domain/error.rs);
// the Foundation's reserved GraphEdge never becomes a type: #6 settled that
// graph edges are NOT materialized — #22 computes technology overlap at query
// time over the stored technologies/tech_stack columns.
package domain
