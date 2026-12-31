package sqlite

import (
	"errors"
	"strings"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// mapWriteError translates an Ent/SQLite write failure into a typed domain
// error by message substring (SQLite's constraint messages are stable; the
// mapping stays driver-agnostic). The mapped error carries ONLY the
// entity/reference/field name — never the colliding value, the SQL text, or
// driver internals (#6 privacy). Anything unexpected becomes the generic
// sanitized UnexpectedError.
//
// Errors the repositories already typed (the mappers' enum validation, a
// not-found reload, the not-begun guard) pass through untouched — only raw
// driver/ent errors are translated. The old CHECK-constraint branch died with
// the versioned SQL schema: typed Go enums (the owner's amendment) replace
// DB CHECKs, so an invalid enum never reaches the database.
func mapWriteError(err error, entity, reference string) error {
	if err == nil {
		return nil
	}
	switch err.(type) {
	case *domain.DuplicateError, *domain.ForeignKeyError, *domain.InvalidValueError,
		*domain.NotFoundError, *domain.UnexpectedError, *domain.ValidationError:
		return err
	}
	if errors.Is(err, errUnitOfWorkNotBegun) {
		return err
	}
	if ent.IsNotFound(err) {
		// Ent's not-found text carries the row id — never surface it; the
		// typed NotFoundError carries the entity name only (#6 privacy).
		return &domain.NotFoundError{Entity: entity}
	}
	message := err.Error()
	switch {
	case strings.Contains(message, "UNIQUE constraint failed"):
		return &domain.DuplicateError{Entity: entity}
	case strings.Contains(message, "FOREIGN KEY constraint failed"):
		return &domain.ForeignKeyError{Reference: reference}
	default:
		return &domain.UnexpectedError{}
	}
}

// mapReadError translates a read failure: a missing row is the typed
// NotFoundError (entity name only — Ent's not-found text carries the row id);
// anything else — including a corrupted column — is the generic sanitized
// UnexpectedError, never raw driver text (#6 privacy).
func mapReadError(err error, entity string) error {
	if ent.IsNotFound(err) {
		return &domain.NotFoundError{Entity: entity}
	}
	return &domain.UnexpectedError{}
}
