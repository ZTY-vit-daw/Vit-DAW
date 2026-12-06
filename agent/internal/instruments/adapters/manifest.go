package adapters

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

// SchemaVersion is the manifest schema this package understands. Manifests
// declaring any other version fail closed on load (unknown future fields or
// semantics must not be silently interpreted).
const SchemaVersion = 1

// Loader types for PresetChannel.Loader. Exactly one per manifest; "blocked"
// is the honest terminal state for plugins whose presets cannot travel any
// known channel.
const (
	LoaderTranscribe  = "transcribe"
	LoaderProgramParam = "program-param"
	LoaderUICapture   = "ui-capture"
	LoaderBlocked     = "blocked"
)

// Health.RenderActivity states the known render liveness of the plugin.
const (
	RenderVerifiedAlive  = "verified_alive"
	RenderSilentObserved = "silent_observed"
	RenderUnverified     = "unverified"
)

// DynamicFamily.Behavior is the declared runtime behavior for non-static
// families (ct_none params re-typed at load): the fxp value writes as identity
// only when it already lies in [0,1], else honest out_of_range.
const BehaviorIdentityInRange = "identity_in_unit_range_else_out_of_range"

var (
	identifierRe   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	streamNameRe   = regexp.MustCompile(`^[a-z0-9_]+$`)
	familyRe       = regexp.MustCompile(`^[a-z0-9_]+$`)
	versionHashRe  = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	validLoaders   = map[string]bool{LoaderTranscribe: true, LoaderProgramParam: true, LoaderUICapture: true, LoaderBlocked: true}
	validKinds     = map[string]bool{string(KindFloat): true, string(KindEnum): true}
	validPolicies  = map[string]bool{string(PolicyRange): true, string(PolicyBitmask): true}
	validBehaviors = map[string]bool{BehaviorIdentityInRange: true}
	validRender    = map[string]bool{RenderVerifiedAlive: true, RenderSilentObserved: true, RenderUnverified: true}
)

// Identity anchors the manifest to one plugin build. VersionHash is computed
// over the canonical identity triple (identifier, vendor, plugin_version) so
// an edited manifest cannot claim another version's table without the hash
// disagreeing (载入即校验).
type Identity struct {
	Identifier    string `json:"identifier"`
	DisplayName   string `json:"display_name"`
	Vendor        string `json:"vendor"`
	PluginVersion string `json:"plugin_version"`
	Format        string `json:"format"`
	VersionHash   string `json:"version_hash"`
}

// PresetChannel declares how vendor presets travel into the parameter
// surface. LoaderTranscribe = file transcription (fxp/ffp parse → typed
// write plan); LoaderProgramParam = the plugin exposes program/param slots on
// the parameter face; LoaderUICapture = kernel save/state capture channel;
// LoaderBlocked = no known channel (honest terminal state).
type PresetChannel struct {
	Loader       string   `json:"loader"`
	PresetFormat string   `json:"preset_format,omitempty"`
	Transcript   string   `json:"transcript,omitempty"`
	Notes        []string `json:"notes,omitempty"`
}

// SurfaceMap is the interface translation table: how preset stream names
// reach the live kernel parameter surface.
type SurfaceMap struct {
	// Matching names the canonicalization rule that bridges stream names to
	// surface display names when no alias hits (e.g. "token-canonical-v1",
	// implemented by srcpreset).
	Matching string            `json:"matching"`
	Aliases  map[string]string `json:"aliases,omitempty"`
	// ControlTypes is the ordered (first match wins) internal-domain table:
	// fxp value → normalized 0..1 via (v-min)/(max-min) inside the control
	// type's own domain.
	ControlTypes []ControlType `json:"control_types"`
	// DynamicFamilies declares non-static families (ct_none re-typed at load)
	// that intentionally have no static entry.
	DynamicFamilies []DynamicFamily `json:"dynamic_families,omitempty"`
}

// ControlType is one ordered conversion-table entry: a stream-name pattern
// anchored to a control type with its internal domain.
type ControlType struct {
	Pattern string  `json:"pattern"`
	CT      string  `json:"ct"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Kind    Kind    `json:"kind"`
	Policy  Policy  `json:"policy"`
	// Anchor cites the source evidence (file:line of both verified versions).
	Anchor string `json:"anchor"`
}

// DynamicFamily is a declared boundary for a family without a static domain.
type DynamicFamily struct {
	Pattern  string `json:"pattern"`
	Reason   string `json:"reason"`
	Behavior string `json:"behavior"`
	Anchor   string `json:"anchor,omitempty"`
}

// RangeCharacter annotates the plugin's usable range and character (音域与性格标注).
type RangeCharacter struct {
	Range string   `json:"range"`
	Notes []string `json:"notes,omitempty"`
}

// Health is the known-condition face: render activity plus honest gaps that
// any consumer must keep disclosing.
type Health struct {
	RenderActivity string   `json:"render_activity"`
	VerifiedAt     string   `json:"verified_at,omitempty"`
	KnownGaps      []string `json:"known_gaps,omitempty"`
	Notes          []string `json:"notes,omitempty"`
}

// Provenance is the share-ready attribution block. Signature is a slot for a
// future signing scheme; this card fixes the field, not the scheme.
type Provenance struct {
	Author    string `json:"author"`
	Source    string `json:"source"`
	Created   string `json:"created"`
	Signature string `json:"signature,omitempty"`
}

// Manifest is one instrument adapter manifest (schema_version 1).
type Manifest struct {
	SchemaVersion  int            `json:"schema_version"`
	Identity       Identity       `json:"identity"`
	PresetChannel  PresetChannel  `json:"preset_channel"`
	SurfaceMap     SurfaceMap     `json:"surface_map"`
	Families       []string       `json:"families"`
	RangeCharacter RangeCharacter `json:"range_character"`
	Health         Health         `json:"health"`
	Provenance     Provenance     `json:"provenance"`

	// table is the compiled control-type table, attached by Validate.
	table *Table
}

// Table returns the compiled control-type table (non-nil after ParseManifest /
// Validate; nil only for hand-built manifests that never passed validation).
func (m *Manifest) Table() *Table { return m.table }

// AliasMap returns the stream-name → surface param_id alias table (nil-safe).
func (m *Manifest) AliasMap() map[string]string { return m.SurfaceMap.Aliases }

// ComputeVersionHash derives the manifest version hash from the identity
// triple. The NUL separators make field-boundary splices impossible.
func ComputeVersionHash(identifier, vendor, pluginVersion string) string {
	sum := sha256.Sum256([]byte(identifier + "\x00" + vendor + "\x00" + pluginVersion))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// NormalizeIdentifier canonicalizes a plugin display name or identifier to
// manifest identifier form: lowercase, non-alphanumeric runs collapsed to a
// single hyphen. "Surge XT" → "surge-xt".
func NormalizeIdentifier(name string) string {
	out := make([]rune, 0, len(name))
	prevDash := false
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			out = append(out, r)
			prevDash = false
		case r >= 'A' && r <= 'Z':
			out = append(out, r-'A'+'a')
			prevDash = false
		default:
			if !prevDash && len(out) > 0 {
				out = append(out, '-')
				prevDash = true
			}
		}
	}
	for len(out) > 0 && out[len(out)-1] == '-' {
		out = out[:len(out)-1]
	}
	return string(out)
}

// ParseManifest parses and fully validates one manifest document. The
// returned manifest carries its compiled control-type table.
func ParseManifest(data []byte) (*Manifest, error) {
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("manifest json: %w", err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

// LoadManifestFile reads and validates one manifest file from disk.
func LoadManifestFile(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest %q: %w", path, err)
	}
	m, err := ParseManifest(data)
	if err != nil {
		return nil, fmt.Errorf("manifest %q: %w", path, err)
	}
	return m, nil
}

// Validate checks the full schema (载入即校验) and attaches the compiled
// control-type table. Every rule here is a fail-closed gate: a manifest that
// cannot fully validate is unusable, never partially trusted.
func (m *Manifest) Validate() error {
	if m.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported schema_version %d (want %d)", m.SchemaVersion, SchemaVersion)
	}
	id := m.Identity
	if !identifierRe.MatchString(id.Identifier) {
		return fmt.Errorf("identity.identifier %q is not canonical (lowercase alnum, hyphen-separated)", id.Identifier)
	}
	if NormalizeIdentifier(id.Identifier) != id.Identifier {
		return fmt.Errorf("identity.identifier %q is not normalized", id.Identifier)
	}
	if id.DisplayName == "" || id.Vendor == "" || id.PluginVersion == "" || id.Format == "" {
		return fmt.Errorf("identity: display_name/vendor/plugin_version/format must all be non-empty")
	}
	want := ComputeVersionHash(id.Identifier, id.Vendor, id.PluginVersion)
	if !versionHashRe.MatchString(id.VersionHash) {
		return fmt.Errorf("identity.version_hash %q is not a sha256:<64hex> digest", id.VersionHash)
	}
	if id.VersionHash != want {
		return fmt.Errorf("identity.version_hash mismatch: declared %s, computed %s over (identifier, vendor, plugin_version) — manifest edited or corrupted", id.VersionHash, want)
	}

	pc := m.PresetChannel
	if !validLoaders[pc.Loader] {
		return fmt.Errorf("preset_channel.loader %q not in {%s|%s|%s|%s}", pc.Loader, LoaderTranscribe, LoaderProgramParam, LoaderUICapture, LoaderBlocked)
	}
	if pc.Loader == LoaderTranscribe && (pc.PresetFormat == "" || pc.Transcript == "") {
		return fmt.Errorf("preset_channel: transcribe loader requires preset_format and transcript schema")
	}

	sm := m.SurfaceMap
	if sm.Matching == "" {
		return fmt.Errorf("surface_map.matching must name the canonicalization rule")
	}
	targets := make(map[string]string, len(sm.Aliases))
	for stream, target := range sm.Aliases {
		if !streamNameRe.MatchString(stream) {
			return fmt.Errorf("surface_map.aliases: stream key %q is not a normalized stream name", stream)
		}
		if target == "" {
			return fmt.Errorf("surface_map.aliases: stream %q maps to an empty target", stream)
		}
		if prev, dup := targets[target]; dup {
			return fmt.Errorf("surface_map.aliases: streams %q and %q map to the same target %q", prev, stream, target)
		}
		targets[target] = stream
	}
	if len(sm.ControlTypes) == 0 {
		return fmt.Errorf("surface_map.control_types must not be empty")
	}
	table, err := CompileControlTypes(sm.ControlTypes)
	if err != nil {
		return fmt.Errorf("surface_map.control_types: %w", err)
	}
	for i, dyn := range sm.DynamicFamilies {
		if dyn.Pattern == "" || dyn.Reason == "" {
			return fmt.Errorf("surface_map.dynamic_families[%d]: pattern and reason must be non-empty", i)
		}
		if !validBehaviors[dyn.Behavior] {
			return fmt.Errorf("surface_map.dynamic_families[%d]: behavior %q not supported", i, dyn.Behavior)
		}
	}
	if len(m.Families) == 0 {
		return fmt.Errorf("families must list at least one instrument family tag")
	}
	for _, fam := range m.Families {
		if !familyRe.MatchString(fam) {
			return fmt.Errorf("families: tag %q is not a normalized family token (lowercase [a-z0-9_])", fam)
		}
	}
	if m.RangeCharacter.Range == "" {
		return fmt.Errorf("range_character.range must be non-empty")
	}
	if !validRender[m.Health.RenderActivity] {
		return fmt.Errorf("health.render_activity %q not in {verified_alive|silent_observed|unverified}", m.Health.RenderActivity)
	}
	if m.Provenance.Author == "" || m.Provenance.Source == "" || m.Provenance.Created == "" {
		return fmt.Errorf("provenance: author/source/created must all be non-empty (share-ready attribution)")
	}
	m.table = table
	return nil
}
