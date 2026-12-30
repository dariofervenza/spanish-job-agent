package dto

// DeferredCommand is the skeleton command the five not-yet-implemented
// subcommands (daemon/review/send/ingest/track) route through; the
// dispatcher answers it with the typed capability-deferred error. Each
// owning spec (#12/#17/#18/#19/#21) replaces it with a real command DTO.
type DeferredCommand struct {
	Subcommand string
}
