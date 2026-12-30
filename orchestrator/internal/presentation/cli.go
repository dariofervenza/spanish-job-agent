package presentation

import (
	"fmt"
	"io"
	"strings"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/application"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/dto"
)

// Compose builds the wired application from the config path. di.Compose is
// the real one; tests inject fakes.
type Compose func(configPath string) (*application.Dispatcher, error)

// defaultConfigPath is the config file used when --config is absent.
const defaultConfigPath = "config.yaml"

// subcommands are the six the foundation routes; the five deferred ones end
// in the typed capability-deferred error until their specs land (#12/#17/
// #18/#19/#21).
var subcommands = []string{"daemon", "review", "send", "ingest", "track", "config"}

// Run parses args, routes command DTOs to the dispatcher, and maps
// acks/errors to the output/exit convention: success → result on stdout +
// exactly one newline with empty stderr, exit 0; any error → empty stdout,
// stderr "error: <message>" + exactly one newline, exit 1. Usage errors
// never compose/wire anything. The `config` subcommand routes no DTO: it
// certifies the settings load that compose performs for every subcommand
// (validation is startup, not an application behavior).
func Run(compose Compose, args []string, stdout, stderr io.Writer) int {
	configPath, sub, rest, err := parseArgs(args)
	if err != nil {
		return fail(stderr, err)
	}
	if !knownSubcommand(sub) {
		return fail(stderr, &domain.ValidationError{Message: "unknown subcommand: " + sub})
	}

	// `config` takes no arguments — a usage error must not compose/wire
	// anything (the invariant cli_test pins for every usage error), so this
	// is checked before compose runs.
	if sub == "config" && len(rest) > 0 {
		return fail(stderr, &domain.ValidationError{Message: "config takes no arguments"})
	}

	dispatcher, err := compose(configPath)
	if err != nil {
		return fail(stderr, err)
	}

	switch sub {
	case "config":
		// compose already loaded and validated the settings — that is
		// exactly what "config valid" certifies.
		// Best-effort CLI output: a stdout write failure is not actionable.
		_, _ = fmt.Fprintln(stdout, "config valid")
		return 0
	default:
		// The deferred subcommands' arguments are NOT validated (no grammar
		// is defined until their specs land), so the invocation always ends
		// in the typed deferred error — honest, never fake data.
		if _, err := dispatcher.HandleCommand(dto.DeferredCommand{Subcommand: sub}); err != nil {
			return fail(stderr, err)
		}
		return 0 // unreachable today: the dispatcher always defers
	}
}

func knownSubcommand(sub string) bool {
	for _, known := range subcommands {
		if known == sub {
			return true
		}
	}
	return false
}

func parseArgs(args []string) (configPath, sub string, rest []string, err error) {
	configPath = defaultConfigPath
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--config":
			if i+1 >= len(args) {
				return "", "", nil, &domain.ValidationError{Message: "--config requires a path"}
			}
			i++
			configPath = args[i]
		case strings.HasPrefix(arg, "--config="):
			configPath = strings.TrimPrefix(arg, "--config=")
		case strings.HasPrefix(arg, "-"):
			return "", "", nil, &domain.ValidationError{Message: "unknown flag: " + arg}
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) == 0 {
		return "", "", nil, &domain.ValidationError{
			Message: "expected one of: daemon, review, send, ingest, track, config",
		}
	}
	return configPath, positional[0], positional[1:], nil
}

func fail(stderr io.Writer, err error) int {
	_, message := MapError(err)
	// Best-effort CLI diagnostic; a stderr write failure is not actionable.
	_, _ = fmt.Fprintf(stderr, "error: %s\n", message)
	return 1
}
