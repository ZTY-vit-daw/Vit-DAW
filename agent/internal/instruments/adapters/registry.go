package adapters

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Registry lookup behavior (card 467, user ruling on the three carriers):
// the built-in manifests are embedded into the binary; a machine-local
// manifest directory (env VIT_ADAPTER_MANIFEST_DIR) may override entries by
// identifier, because installed plugin versions differ per machine.
const manifestDirEnv = "VIT_ADAPTER_MANIFEST_DIR"

//go:embed *.manifest.json
var embeddedFS embed.FS

// EmbeddedManifests parses every built-in *.manifest.json next to this file.
// Embedded manifests are compile-time data; a corrupt one is a build defect
// and fails loudly here.
func EmbeddedManifests() ([]*Manifest, error) {
	entries, err := fs.ReadDir(embeddedFS, ".")
	if err != nil {
		return nil, fmt.Errorf("embedded manifests: %w", err)
	}
	out := make([]*Manifest, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".manifest.json") {
			continue
		}
		data, err := embeddedFS.ReadFile(entry.Name())
		if err != nil {
			return nil, fmt.Errorf("embedded manifest %s: %w", entry.Name(), err)
		}
		m, err := ParseManifest(data)
		if err != nil {
			return nil, fmt.Errorf("embedded manifest %s: %w", entry.Name(), err)
		}
		out = append(out, m)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no embedded manifests found")
	}
	return out, nil
}

// DefaultRegistry builds the runtime registry: built-in embedded manifests,
// overridden by machine-local manifests from VIT_ADAPTER_MANIFEST_DIR (same
// identifier replaces the built-in; an invalid local manifest fails the whole
// registry — 载入即校验 applies to overrides too). A fresh registry per call
// keeps env overrides test-injectable and costs milliseconds.
func DefaultRegistry() (*Registry, error) {
	builtins, err := EmbeddedManifests()
	if err != nil {
		return nil, err
	}
	r, err := NewRegistry(builtins)
	if err != nil {
		return nil, err
	}
	if dir := strings.TrimSpace(os.Getenv(manifestDirEnv)); dir != "" {
		if err := r.RegisterDir(dir); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Registry holds validated manifests keyed by canonical identifier (plus
// their display-name aliases for lookup).
type Registry struct {
	mu        sync.Mutex
	byID      map[string]*Manifest
	byDisplay map[string]string // normalized display name -> identifier
}

// NewRegistry builds a registry seeded with the given manifests (nil seed =
// empty registry; use DefaultRegistry for the built-ins).
func NewRegistry(seed []*Manifest) (*Registry, error) {
	r := &Registry{byID: map[string]*Manifest{}, byDisplay: map[string]string{}}
	for _, m := range seed {
		if err := r.Register(m); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Register validates and inserts one manifest. Re-registering an identifier
// replaces the entry (machine-local override semantics).
func (r *Registry) Register(m *Manifest) error {
	if m == nil {
		return fmt.Errorf("register nil manifest")
	}
	if err := m.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	id := m.Identity.Identifier
	// Re-registering an identifier replaces the entry (machine-local override
	// semantics); version drift on replacement surfaces through Select's
	// version gate, not through a silent swap here.
	r.byID[id] = m
	r.byDisplay[NormalizeIdentifier(m.Identity.DisplayName)] = id
	return nil
}

// RegisterDir loads every *.manifest.json in dir (non-recursive). A missing
// directory is an error, so callers cannot mistake an empty override set for
// success.
func (r *Registry) RegisterDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("manifest dir %q unavailable: %w", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".manifest.json") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		m, err := LoadManifestFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if err := r.Register(m); err != nil {
			return err
		}
	}
	return nil
}

// MatchStatus is the version-gate outcome of Select.
type MatchStatus string

const (
	// MatchExact: manifest found and the reported plugin version matches
	// (or was not reported — VersionChecked=false, honest unknown).
	MatchExact MatchStatus = "exact"
	// MatchVersionMismatch: the live plugin reports a different version than
	// the manifest was built against → cheap surface-diff review degrade.
	MatchVersionMismatch MatchStatus = "version_mismatch"
	// MatchUnknown: no manifest for this plugin → the preset-level task
	// routes to the build-a-manifest flow, never to guessed parameters.
	MatchUnknown MatchStatus = "unknown"
)

// ReconcilePlan is the version-drift degrade interface (stub in card 467):
// a mismatch routes to a cheap surface diff review — never to a silent
// rebuild, and never to trusting stale aliases.
type ReconcilePlan struct {
	Required bool
	Mode     string
	Note     string
}

// ReconcileSurfaceDiffReview is the mode constant for the stub.
const ReconcileSurfaceDiffReview = "surface_diff_review"

// MatchResult is Select's outcome.
type MatchResult struct {
	Status         MatchStatus
	VersionChecked bool
	Manifest       *Manifest
	Reconcile      ReconcilePlan
}

// Select resolves the manifest for one plugin instance by its host-reported
// display name (or identifier), version-gated. version=="" means the caller
// could not learn the live version: the manifest still applies (typed
// read-back discipline guards every write) but VersionChecked stays false so
// the result is honestly flagged, never silently "verified".
func (r *Registry) Select(displayNameOrID, version string) MatchResult {
	if r == nil {
		return MatchResult{Status: MatchUnknown}
	}
	r.mu.Lock()
	id, ok := r.byID[NormalizeIdentifier(displayNameOrID)]
	if !ok {
		id, ok = r.byID[r.byDisplay[NormalizeIdentifier(displayNameOrID)]]
	}
	r.mu.Unlock()
	if !ok {
		return MatchResult{Status: MatchUnknown}
	}
	res := MatchResult{Manifest: id, VersionChecked: version != ""}
	if version == "" {
		res.Status = MatchExact
		return res
	}
	if NormalizeIdentifier(version) == NormalizeIdentifier(id.Identity.PluginVersion) {
		res.Status = MatchExact
		return res
	}
	res.Status = MatchVersionMismatch
	res.VersionChecked = true
	res.Reconcile = ReconcilePlan{
		Required: true,
		Mode:     ReconcileSurfaceDiffReview,
		Note: fmt.Sprintf(
			"manifest %s built for plugin version %s, live plugin reports %s: run the cheap surface diff review (get_plugin_parameters vs manifest aliases/control types) before trusting the alias table; do not rebuild from scratch",
			id.Identity.Identifier, id.Identity.PluginVersion, version),
	}
	return res
}

// Identifiers returns the registered identifiers in sorted order.
func (r *Registry) Identifiers() []string {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.byID))
	for id := range r.byID {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}
