// Package dto holds the input/output data contracts shared by the
// presentation and application layers: events, commands, queries (input;
// queries are read-only) and acks (return). Pure data — no business logic.
package dto

// Command is the input DTO type HandleCommand accepts. Command, Event,
// Query, and Ack are open marker types (no methods), so tests can define
// test-only DTOs and later specs can add real ones without changing the
// dispatcher's signatures; the dispatcher type-switches them and rejects
// unknown/empty DTOs with a validation error.
type Command any

// Event is an input DTO for HandleEvent; no event exists in the
// foundation's scope yet.
type Event any

// Query is a read-only input DTO for HandleQuery; queries mutate nothing.
type Query any

// Ack is the output DTO every handler returns.
type Ack any
