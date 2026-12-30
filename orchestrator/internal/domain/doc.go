// Package domain is the orchestrator's pure business core: aggregates,
// value objects, domain services, ports (interfaces), and typed errors.
//
// Purity rules: synchronous and pure — no I/O, no DB, no gRPC, no ORM, no
// serialization, no goroutines performing I/O. It imports nothing outward
// (only stdlib and its own subpackages); context.Context is allowed in port
// signatures per the spec's own sketch.
//
// Reserved aggregates later specs own — named here so later specs know the
// orchestrator owns them; their shape is out of foundation scope:
// ResearchRun (#17/#19), WorkerState/Checkpoint (#17), GraphEdge (#22),
// ProfileCVRef (#4).
package domain
