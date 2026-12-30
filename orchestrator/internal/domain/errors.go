package domain

import "fmt"

// UnexpectedMessage is the fixed generic message for unexpected failures.
// It carries no detail, so it provably cannot leak internals or credentials.
const UnexpectedMessage = "internal job-agent error"

// ValidationError is an expected/business error: argument, config, or
// payload validation. The message is meaningful and caller-safe.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// ModelUnavailableError surfaces the engine's model_unavailable category
// (strata unreachable / down, or the engine itself unreachable).
type ModelUnavailableError struct {
	Message string
}

func (e *ModelUnavailableError) Error() string { return e.Message }

// ModelTimeoutError surfaces the engine's model_timeout category.
type ModelTimeoutError struct {
	Message string
}

func (e *ModelTimeoutError) Error() string { return e.Message }

// InvalidModelOutputError surfaces the engine's invalid_model_output
// category (response could not be parsed/structured).
type InvalidModelOutputError struct {
	Message string
}

func (e *InvalidModelOutputError) Error() string { return e.Message }

// ModelRefusedError surfaces the engine's model_refused category.
type ModelRefusedError struct {
	Message string
}

func (e *ModelRefusedError) Error() string { return e.Message }

// CapabilityDeferredError is the typed error the skeleton subcommands
// return until their owning specs land — honest, never fake data.
type CapabilityDeferredError struct {
	Capability string
}

func (e *CapabilityDeferredError) Error() string {
	return fmt.Sprintf("%s is not implemented in this build", e.Capability)
}

// UnexpectedError is an unexpected failure whose details must never reach
// the user: Error() returns the fixed generic message.
type UnexpectedError struct{}

func (e *UnexpectedError) Error() string { return UnexpectedMessage }

// CvFailureClass categorizes a CV extraction failure (spec #4 requires at
// least not-found, unreadable/corrupt, and extraction-failed). It is a
// reference-safe label — never file content.
type CvFailureClass string

const (
	// CvFailureNotFound is the class for a referenced CV file that does not exist.
	CvFailureNotFound CvFailureClass = "not_found"
	// CvFailureUnreadable is the class for a CV file that exists but cannot be
	// opened/read (or the path is a directory).
	CvFailureUnreadable CvFailureClass = "unreadable"
	// CvFailureCorrupt is the class for a CV file that opened but is not a valid
	// PDF/DOCX container.
	CvFailureCorrupt CvFailureClass = "corrupt"
	// CvFailureExtractionFailed is the class for a valid container whose text
	// extraction failed (or an unsupported extension).
	CvFailureExtractionFailed CvFailureClass = "extraction_failed"
)

// CvExtractionError is a typed CV-extraction failure. It carries the failure
// class + the file PATH (a reference — paths may appear in diagnostics per #6)
// and no content field, so it provably cannot leak CV text (privacy rule 1).
type CvExtractionError struct {
	Class CvFailureClass
	Path  string
}

func (e *CvExtractionError) Error() string {
	return "cv extraction failed (" + string(e.Class) + "): " + e.Path
}
