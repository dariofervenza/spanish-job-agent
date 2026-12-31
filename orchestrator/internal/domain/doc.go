// Package domain is the orchestrator's pure business core: aggregates,
// value objects, domain services, ports (interfaces), and typed errors.
//
// Purity rules: synchronous and pure — no I/O, no DB, no gRPC, no ORM, no
// serialization, no goroutines performing I/O. It imports nothing outward
// (only stdlib and its own subpackages); context.Context is allowed in port
// signatures per the spec's own sketch.
//
// Aggregate homes: the concept aggregates live in concept subpackages (jobs,
// profile, company, outreach, discretion) and are re-exported here by
// aliases.go so `domain.X` keeps resolving. #6's pipeline records that have
// no concept home — ResearchRun, WorkerState, ProfileCVRef, ActionProposal —
// live in this package. The foundation's reserved GraphEdge never becomes a
// type: #6 settled that graph edges are NOT materialized — #22 computes
// technology overlap at query time over the stored technologies/tech_stack
// columns.
package domain
