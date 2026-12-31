// Package settings loads the orchestrator's section of config.yaml into
// typed values. It is provisional by design: #3 owns the full strict schema,
// nested-key validation, enabled-gating, and [redacted] semantics. The
// foundation materializes only the keys it consumes (rust_engine.address,
// profile.path, logging.level), rejects unknown top-level sections — which
// is how the person-owned boundary (targets/discretion live in
// developer_profile.yaml, never config.yaml) is enforced mechanically — and
// validates the address. No secret value is ever read, resolved, or echoed.
package settings

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

const (
	// DefaultEngineAddress is #3's default for rust_engine.address.
	DefaultEngineAddress = "http://127.0.0.1:50051"
	// DefaultProfilePath is #3's default for profile.path.
	DefaultProfilePath = "developer_profile.yaml"
	// DefaultLogLevel is the operational logging level when logging.level
	// is absent (debug | info | warn | error).
	DefaultLogLevel = "info"
)

// sections are the top-level config.yaml sections #3's schema accepts
// (plus `logging`, the operational-logging section both binaries read).
var sections = map[string]bool{
	"model":       true,
	"prompts":     true,
	"portals":     true,
	"smtp":        true,
	"storage":     true,
	"rust_engine": true,
	"filters":     true,
	"daemon":      true,
	"profile":     true,
	"logging":     true,
}

// RustEngineSettings holds the Go-owned engine connection settings.
type RustEngineSettings struct {
	// Address is the scheme-bearing URL of the Rust engine (#3's form).
	Address string
}

// ProfileSettings holds the developer profile location.
type ProfileSettings struct {
	// Path is the resolved (absolute) developer_profile.yaml path.
	Path string
}

// StorageSettings holds the single SQLite database location (#6).
type StorageSettings struct {
	// Path is the resolved (absolute) SQLite file path. Empty when the
	// section is absent — the requirement (#3: storage.path required, no
	// default) is enforced at composition (di.StorageFromSettings), not here
	// (Builder decision 13).
	Path string
}

// LoggingSettings holds the operational logging configuration. The CLI's
// own output (results, `error:` diagnostics) is never logged.
type LoggingSettings struct {
	// Level is one of debug, info, warn, error (validated at load).
	Level string
}

// Settings are the Go-owned values materialized from config.yaml. The
// Rust-owned keys (model, prompts, rust_engine.listen) are accepted but
// never materialized here.
type Settings struct {
	RustEngine RustEngineSettings
	Profile    ProfileSettings
	Storage    StorageSettings
	Logging    LoggingSettings
}

// Load reads path, enforces the section boundary, and materializes the
// foundation keys with #3's defaults. It is the composition root's entry
// point for config: di calls it once at startup and hands values to the
// adapters that need them. The per-section work lives in small helpers
// (checkSections, loadRustEngine, loadProfile, loadLogging) so this stays a
// short sequential orchestrator.
//
// Errors are *domain.ValidationError with messages that name the offending
// key but never leak filesystem paths or config values.
func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Settings{}, &domain.ValidationError{Message: "config file not found"}
		}
		// A directory or a permission-denied file is a READ failure, not a
		// missing one — "not found" would send the owner hunting for a file
		// that is plainly there. No path is leaked either way.
		return Settings{}, &domain.ValidationError{Message: "config file could not be read"}
	}
	var file map[string]any
	if err := yaml.Unmarshal(data, &file); err != nil {
		return Settings{}, &domain.ValidationError{Message: "config.yaml is not valid YAML"}
	}
	if err := checkSections(file); err != nil {
		return Settings{}, err
	}

	dir := filepath.Dir(path)
	result := Settings{
		RustEngine: RustEngineSettings{Address: DefaultEngineAddress},
		Logging:    LoggingSettings{Level: DefaultLogLevel},
	}
	// The default profile path resolves against the config file's directory
	// too, so a bare config still points at a real location (#3's base).
	defaultPath, absErr := filepath.Abs(filepath.Join(dir, DefaultProfilePath))
	if absErr != nil {
		return Settings{}, &domain.UnexpectedError{}
	}
	result.Profile.Path = defaultPath

	if err := loadRustEngine(file, &result); err != nil {
		return Settings{}, err
	}
	if err := loadProfile(file, &result, dir); err != nil {
		return Settings{}, err
	}
	if err := loadStorage(file, &result, dir); err != nil {
		return Settings{}, err
	}
	if err := loadLogging(file, &result); err != nil {
		return Settings{}, err
	}
	return result, nil
}

// checkSections enforces the top-level section boundary: any key outside the
// known schema fails startup. targets/discretion are called out because they
// are person-owned (developer_profile.yaml), never config.yaml keys.
func checkSections(file map[string]any) error {
	for key := range file {
		if sections[key] {
			continue
		}
		message := "unknown config.yaml section: " + key
		if key == "targets" || key == "discretion" {
			message += " (person-owned: lives in developer_profile.yaml)"
		}
		return &domain.ValidationError{Message: message}
	}
	return nil
}

// loadRustEngine materializes the Go-owned rust_engine.address into s.
func loadRustEngine(file map[string]any, s *Settings) error {
	section, ok := file["rust_engine"]
	if !ok {
		return nil
	}
	mapping, ok := section.(map[string]any)
	if !ok {
		return &domain.ValidationError{Message: "rust_engine must be a mapping"}
	}
	address, ok := mapping["address"]
	if !ok {
		return nil
	}
	text, ok := address.(string)
	if !ok {
		return &domain.ValidationError{Message: "rust_engine.address must be a string"}
	}
	if err := validateAddress(text); err != nil {
		return err
	}
	s.RustEngine.Address = text
	return nil
}

// loadProfile materializes profile.path into s: relative paths resolve
// against dir, absolute paths are used as-is (filepath.Join(dir, "/abs")
// would wrongly nest an absolute path under the config dir). The file is NOT
// required to exist and is NOT parsed — #4 owns profile loading/validation.
func loadProfile(file map[string]any, s *Settings, dir string) error {
	section, ok := file["profile"]
	if !ok {
		return nil
	}
	mapping, ok := section.(map[string]any)
	if !ok {
		return &domain.ValidationError{Message: "profile must be a mapping"}
	}
	value, ok := mapping["path"]
	if !ok {
		return nil
	}
	text, ok := value.(string)
	if !ok || text == "" {
		return &domain.ValidationError{Message: "profile.path must be a non-empty string"}
	}
	if filepath.IsAbs(text) {
		s.Profile.Path = filepath.Clean(text)
		return nil
	}
	resolved, absErr := filepath.Abs(filepath.Join(dir, text))
	if absErr != nil {
		return &domain.UnexpectedError{}
	}
	s.Profile.Path = resolved
	return nil
}

// loadStorage materializes storage.path into s: relative paths resolve
// against dir (the config file's directory, #3's path rule), absolute paths
// are used as-is. The section is OPTIONAL at this layer — #2's loader is
// already tested with configs that carry no storage section — but a present
// section with a missing/empty/non-string path is rejected naming the key.
// The requirement (#3: storage.path required, no default) is enforced at
// composition instead (di.StorageFromSettings); when #3's Go-side strict
// materializer lands, this check moves up into Load and stays as
// belt-and-braces (Builder decision 13).
func loadStorage(file map[string]any, s *Settings, dir string) error {
	section, ok := file["storage"]
	if !ok {
		return nil
	}
	mapping, ok := section.(map[string]any)
	if !ok {
		return &domain.ValidationError{Message: "storage must be a mapping"}
	}
	value, ok := mapping["path"]
	if !ok {
		return &domain.ValidationError{Message: "storage.path must be a non-empty string"}
	}
	text, ok := value.(string)
	if !ok || text == "" {
		return &domain.ValidationError{Message: "storage.path must be a non-empty string"}
	}
	if filepath.IsAbs(text) {
		s.Storage.Path = filepath.Clean(text)
		return nil
	}
	resolved, absErr := filepath.Abs(filepath.Join(dir, text))
	if absErr != nil {
		return &domain.UnexpectedError{}
	}
	s.Storage.Path = resolved
	return nil
}

// loadLogging materializes logging.level into s.
func loadLogging(file map[string]any, s *Settings) error {
	section, ok := file["logging"]
	if !ok {
		return nil
	}
	mapping, ok := section.(map[string]any)
	if !ok {
		return &domain.ValidationError{Message: "logging must be a mapping"}
	}
	value, ok := mapping["level"]
	if !ok {
		return nil
	}
	text, ok := value.(string)
	if !ok {
		return &domain.ValidationError{Message: "logging.level must be a string"}
	}
	switch text {
	case "debug", "info", "warn", "error":
		s.Logging.Level = text
		return nil
	default:
		return &domain.ValidationError{Message: "logging.level must be one of debug, info, warn, error"}
	}
}

func validateAddress(address string) error {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return &domain.ValidationError{Message: "rust_engine.address must be an http:// URL with a host"}
	}
	// https is rejected, not silently downgraded: the gRPC client always
	// dials plaintext (insecure credentials; the engine is loopback/
	// compose-internal), so accepting https would let the config claim
	// encryption the wire does not provide. Real TLS is a later feature.
	if parsed.Scheme != "http" {
		return &domain.ValidationError{Message: "rust_engine.address must be http — https/TLS is not supported (the engine serves plaintext)"}
	}
	return nil
}
