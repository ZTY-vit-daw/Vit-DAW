package harness

// preset_wire_test.go — SRC-PRESET-CHAT-WIRE-1 (461) zero-stack tests for the
// instrument-preset tool face. The kernel is a fake whose parameter surface
// evolves with set_plugin_param writes exactly like the real VitPluginGrabber
// face (value = min + normalized * (max - min)), so the read-back verification
// discipline is exercised end-to-end offline. The Surge factory root is
// redirected to a temp dir via VIT_SURGE_FACTORY_ROOT (the instruments
// package override) — the real on-disk factory tree is never touched.

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"vit-daw-agent/internal/shadow"
	"vit-daw-agent/internal/srcpreset"
)

type presetFakeKernel struct {
	mu sync.Mutex

	// liveSurface models the kernel parameter face; rows carry min/max and a
	// current normalized value.
	liveSurface []liveSurfaceRow
	writes      []map[string]any
	saveCalls   int

	// fault injection
	failWriteParamID string
	failSave         bool
}

type liveSurfaceRow struct {
	ParamID    string
	Name       string
	Min        float64
	Max        float64
	Discrete   bool
	NumSteps   int
	Normalized float64
}

func (f *presetFakeKernel) SendCommand(ctx context.Context, cmd map[string]any) (map[string]any, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	command := firstString(cmd, "cmd")
	switch command {
	case "get_plugin_parameters":
		rows := make([]map[string]any, 0, len(f.liveSurface))
		for _, row := range f.liveSurface {
			rows = append(rows, map[string]any{
				"param_id":         row.ParamID,
				"name":             row.Name,
				"value":            row.Min + row.Normalized*(row.Max-row.Min),
				"normalized_value": row.Normalized,
				"min":              row.Min,
				"max":              row.Max,
				"is_discrete":      row.Discrete,
				"num_steps":        row.NumSteps,
			})
		}
		return map[string]any{"status": "ok", "parameters": rows}, "", nil
	case "set_plugin_param":
		if f.failWriteParamID != "" && firstString(cmd, "param_id") == f.failWriteParamID {
			return map[string]any{"status": "error", "message": "injected write failure"}, "", nil
		}
		f.writes = append(f.writes, presetCloneCmd(cmd))
		paramID := firstString(cmd, "param_id")
		value, _ := numberValueFromMap(cmd, "value")
		for i := range f.liveSurface {
			if f.liveSurface[i].ParamID == paramID {
				f.liveSurface[i].Normalized = value
			}
		}
		return map[string]any{"status": "ok"}, "", nil
	case "save_project":
		if f.failSave {
			return map[string]any{"status": "error", "message": "injected save failure"}, "", nil
		}
		f.saveCalls++
		return map[string]any{"status": "ok"}, "", nil
	default:
		return map[string]any{"status": "ok"}, "", nil
	}
}

// fakeTypedValue returns the typed value the fake surface currently reports
// for one parameter (value = min + normalized*(max-min)).
func (f *presetFakeKernel) fakeTypedValue(paramID string) float64 {
	for _, row := range f.liveSurface {
		if row.ParamID == paramID {
			return row.Min + row.Normalized*(row.Max-row.Min)
		}
	}
	return 0
}

// writeTestPresetFile lays out a minimal chunk-header .fxp (CcnK/FPCh + sub3
// XML) in the requested category dir and returns the absolute path. Layout
// mirrors ParsePresetBytes: "CcnK"@0, "FPCh"@8, fxID@12, "sub3"@16, XML size
// @20, XML@24.
func writeTestPresetFile(t *testing.T, root, category, name string, paramsXML string) string {
	t.Helper()
	dir := filepath.Join(root, category)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir category: %v", err)
	}
	xml := "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<surgepatch>\n  <meta name=\"" + name + "\" category=\"" + category + "\" author=\"tester\"/>\n  <parameters>\n" + paramsXML + "  </parameters>\n</surgepatch>"

	buf := make([]byte, 0, 24+len(xml))
	buf = append(buf, "CcnK"...)
	buf = binary.LittleEndian.AppendUint32(buf, uint32(16+len(xml)))
	buf = append(buf, "FPCh"...)
	buf = append(buf, "cjs3"...)
	buf = append(buf, "sub3"...)
	buf = binary.LittleEndian.AppendUint32(buf, uint32(len(xml)))
	buf = append(buf, xml...)

	path := filepath.Join(dir, name+".fxp")
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		t.Fatalf("write preset file: %v", err)
	}
	return path
}

func presetParamXML(name string, paramType int, value float64) string {
	return fmt.Sprintf("    <%s type=\"%d\" value=\"%s\"/>\n", name, paramType, fmtFloat(value))
}

func presetCloneCmd(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func setFactoryRoot(t *testing.T, root string) {
	t.Helper()
	t.Setenv("VIT_SURGE_FACTORY_ROOT", root)
}

func fmtFloat(value float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.10f", value), "0"), ".")
}

// testSurfaceRows are the fake kernel's live rows, shaped to bridge the test
// preset's stream names through the srcpreset token rules:
// scene_active↔Scene Active, a_volume↔A Volume, a_filter1_cutoff↔A Filter 1
// Cutoff, a_noise↔A Noise (typed 5 lands out of [0,1] → demoted
// out_of_range); b_volume has no B row (unmatched).
//
// Rows carry the typed domains the real VitPluginGrabber face reports
// (459 §4): value = min + normalized * (max - min) reproduces the transcript
// typed value only when the row min/max match the stream's control-type
// domain. a_filter1_cutoff is classified ct_freq_audible_with_tunability
// [-60, 70] (465 conversion contract; the 461-era 0..1 row silently broke
// typed read-back on main after 465 landed — fixture corrected by 467).
func testSurfaceRows() []liveSurfaceRow {
	return []liveSurfaceRow{
		{ParamID: "p_scene_active", Name: "Scene Active", Min: 0, Max: 1, Discrete: true, NumSteps: 2},
		{ParamID: "p_a_volume", Name: "A Volume", Min: 0, Max: 1},
		{ParamID: "p_a_filter1_cutoff", Name: "A Filter 1 Cutoff", Min: -60, Max: 70},
		{ParamID: "p_a_noise", Name: "A Noise", Min: 0, Max: 1},
	}
}

func testPresetParamsXML() string {
	return presetParamXML("scene_active", 0, 1) +
		presetParamXML("a_volume", 2, 0.7) +
		presetParamXML("a_filter1_cutoff", 2, 0.55) +
		presetParamXML("b_volume", 2, 0.4) + // unmatched: no B row on the fake surface
		presetParamXML("a_noise", 2, 5) // out_of_range: typed 5 outside [0,1]
}

// ---- preset.list -----------------------------------------------------------

func TestPresetListClassEnumerationAndSummary(t *testing.T) {
	root := t.TempDir()
	setFactoryRoot(t, root)
	writeTestPresetFile(t, root, "Basses", "Deep Bass 1", presetParamXML("a_volume", 2, 0.5))
	writeTestPresetFile(t, root, "Basses", "Sub Bass 2", presetParamXML("a_volume", 2, 0.5))
	writeTestPresetFile(t, root, "Plucks", "Harp Dreams", presetParamXML("a_volume", 2, 0.5))

	h := NewWithSender(&presetFakeKernel{}, nil, nil)

	// Class word rules resolve 贝斯 → bass → Basses category patches.
	result, err := h.presetList(context.Background(), map[string]any{"query": "贝斯"})
	if err != nil {
		t.Fatalf("presetList(贝斯): %v", err)
	}
	if result["available"] != true || result["count"] != 2 {
		t.Fatalf("bass enumeration expected 2 rows, got available=%v count=%v result=%v", result["available"], result["count"], result)
	}
	if result["resolved_class"] != "bass" {
		t.Fatalf("resolved_class = %v want bass", result["resolved_class"])
	}
	rows := result["rows"].([]map[string]any)
	for _, row := range rows {
		if row["category"] != "Basses" || row["header_ok"] != true {
			t.Fatalf("row = %+v want Basses with valid header", row)
		}
	}

	// Keyword filter across categories.
	result, err = h.presetList(context.Background(), map[string]any{"keyword": "harp"})
	if err != nil {
		t.Fatalf("presetList(keyword): %v", err)
	}
	if result["count"] != 1 {
		t.Fatalf("keyword harp expected 1 row, got %v", result)
	}

	// No filter at all → category summary.
	result, err = h.presetList(context.Background(), map[string]any{})
	if err != nil {
		t.Fatalf("presetList(summary): %v", err)
	}
	if result["summary"] != true {
		t.Fatalf("empty filter must return the category summary, got %v", result)
	}
	if result["patch_count"] != 3 {
		t.Fatalf("summary patch_count = %v want 3", result["patch_count"])
	}

	// A class without a factory category (strings) is an honest empty, not a guess.
	result, err = h.presetList(context.Background(), map[string]any{"query": "小提琴"})
	if err != nil {
		t.Fatalf("presetList(小提琴): %v", err)
	}
	if result["count"] != 0 || result["degrade"] == nil {
		t.Fatalf("strings query must degrade honestly with zero rows, got %v", result)
	}
	if !strings.Contains(fmt.Sprint(result["degrade_note"]), "如实") {
		t.Fatalf("degrade note must be honest, got %v", result["degrade_note"])
	}

	// An unresolvable query degrades with no_instrument_class semantics.
	result, err = h.presetList(context.Background(), map[string]any{"query": "qzonx"})
	if err != nil {
		t.Fatalf("presetList(qzonx): %v", err)
	}
	if result["degrade"] != "no_instrument_class" {
		t.Fatalf("unresolvable query degrade = %v want no_instrument_class", result["degrade"])
	}
}

func TestPresetListUnreadableRootDegradesHonest(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-factory-root")
	setFactoryRoot(t, missing)
	h := NewWithSender(&presetFakeKernel{}, nil, nil)
	result, err := h.presetList(context.Background(), map[string]any{"query": "piano"})
	if err != nil {
		t.Fatalf("presetList on unreadable root: %v", err)
	}
	if result["available"] != false || result["degrade"] != "surge_factory_index_unavailable" {
		t.Fatalf("unreadable root must degrade honestly, got %v", result)
	}
}

// ---- preset.load -----------------------------------------------------------

func newPresetLoadFixture(t *testing.T) (*Harness, *presetFakeKernel, string) {
	t.Helper()
	root := t.TempDir()
	setFactoryRoot(t, root)
	path := writeTestPresetFile(t, root, "Keys", "Test Tone", testPresetParamsXML())
	fake := &presetFakeKernel{liveSurface: testSurfaceRows()}
	h := NewWithSender(fake, nil, nil)
	return h, fake, path
}

func TestPresetLoadTypedWritesVerifiedAndSaved(t *testing.T) {
	h, fake, path := newPresetLoadFixture(t)
	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-1",
		"plugin_id":   "pl-surge",
		"preset_path": path,
	})
	if err != nil {
		t.Fatalf("presetLoad: %v", err)
	}
	if result["loaded"] != true || result["saved"] != true {
		t.Fatalf("load must complete and save, got %v", result)
	}
	if result["planned_steps"] != 3 || result["verified_steps"] != 3 {
		t.Fatalf("expected 3 planned/verified steps (bridged), got planned=%v verified=%v result=%v", result["planned_steps"], result["verified_steps"], result)
	}
	if fake.saveCalls != 1 {
		t.Fatalf("exactly one save_project expected, got %d", fake.saveCalls)
	}
	if len(fake.writes) != 3 {
		t.Fatalf("3 typed writes expected, got %d: %+v", len(fake.writes), fake.writes)
	}
	for _, write := range fake.writes {
		if write["confirmed"] != true {
			t.Fatalf("every set_plugin_param must carry confirmed=true (kernel guard face): %+v", write)
		}
		if firstString(write, "cmd") != "set_plugin_param" {
			t.Fatalf("writes must be set_plugin_param, got %v", write["cmd"])
		}
	}
	// Typed read-back proof: the written surface values equal the transcript's
	// typed values (the plan normalized typed→normalized; the fake kernel maps
	// it back exactly).
	if got := fake.fakeTypedValue("p_a_volume"); diff(got, 0.7) {
		t.Fatalf("a_volume typed read-back = %v want 0.7", got)
	}
	if got := fake.fakeTypedValue("p_a_filter1_cutoff"); diff(got, 0.55) {
		t.Fatalf("a_filter1_cutoff typed read-back = %v want 0.55", got)
	}
	if got := fake.fakeTypedValue("p_scene_active"); diff(got, 1) {
		t.Fatalf("scene_active typed read-back = %v want 1", got)
	}
	// The bridge report discloses the honest gap rows.
	bridge := result["bridge"].(map[string]any)
	if bridge["unmatched"] != 1 || bridge["out_of_range"] != 1 {
		t.Fatalf("bridge must report 1 unmatched (b_volume) + 1 out_of_range (a_noise typed 5 outside [0,1]), got %v", bridge)
	}
	preset := result["preset"].(map[string]any)
	if preset["name"] != "Test Tone" || preset["category"] != "Keys" {
		t.Fatalf("preset identity = %v", preset)
	}
}

func diff(a, b float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d > 1e-9
}

func TestPresetLoadReadBackMismatchStopsWithoutSave(t *testing.T) {
	_, fake, path := newPresetLoadFixture(t)
	// The wrapper kernel displaces one parameter's typed read-back value, so
	// the read-back check fails on the first step (tolerance 1e-3).
	wrapper := &presetPerturbKernel{
		inner:          fake,
		perturbParamID: "p_scene_active",
		perturbBy:      0.5,
	}
	h2 := NewWithSender(wrapper, nil, nil)
	result, err := h2.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-1",
		"plugin_id":   "pl-surge",
		"preset_path": path,
	})
	if err != nil {
		t.Fatalf("presetLoad fault run: %v", err)
	}
	if result["loaded"] != false {
		t.Fatalf("failed read-back must not report loaded, got %v", result)
	}
	if fake.saveCalls != 0 {
		t.Fatalf("a failed load must never save the project, got %d saves", fake.saveCalls)
	}
	if result["verified_steps"] != 0 {
		t.Fatalf("first-step mismatch must disclose 0 verified steps, got %v", result)
	}
	detail := fmt.Sprint(result["failure_detail"])
	if !strings.Contains(detail, "read-back") {
		t.Fatalf("failure detail must name the read-back failure: %s", detail)
	}
}

// presetPerturbKernel wraps a fake kernel and displaces one parameter's typed
// read-back value, simulating a real kernel that fails to hold the write.
type presetPerturbKernel struct {
	inner          *presetFakeKernel
	perturbParamID string
	perturbBy      float64
}

func (w *presetPerturbKernel) SendCommand(ctx context.Context, cmd map[string]any) (map[string]any, string, error) {
	reply, raw, err := w.inner.SendCommand(ctx, cmd)
	if firstString(cmd, "cmd") == "get_plugin_parameters" && w.perturbParamID != "" {
		rows, _ := reply["parameters"].([]map[string]any)
		for _, row := range rows {
			if firstString(row, "param_id") == w.perturbParamID {
				if value, ok := numberValueFromMap(row, "value"); ok {
					row["value"] = value + w.perturbBy
				}
			}
		}
	}
	return reply, raw, err
}

func TestPresetLoadNoBridgeableParametersZeroWrites(t *testing.T) {
	root := t.TempDir()
	setFactoryRoot(t, root)
	// The preset's stream names share no canonical token with the surface.
	path := writeTestPresetFile(t, root, "Keys", "Alien Tone", presetParamXML("zzz_unknown_param", 2, 0.5))
	fake := &presetFakeKernel{liveSurface: testSurfaceRows()}
	h := NewWithSender(fake, nil, nil)
	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-1",
		"plugin_id":   "pl-surge",
		"preset_path": path,
	})
	if err != nil {
		t.Fatalf("presetLoad no-bridge: %v", err)
	}
	if result["loaded"] != false || result["degrade"] != "no_bridgeable_parameters" {
		t.Fatalf("zero bridge must degrade honestly, got %v", result)
	}
	if len(fake.writes) != 0 || fake.saveCalls != 0 {
		t.Fatalf("zero bridge must produce zero writes and zero saves, got writes=%d saves=%d", len(fake.writes), fake.saveCalls)
	}
}

func TestPresetLoadMissingArgsHonestErrors(t *testing.T) {
	h, _, path := newPresetLoadFixture(t)
	if _, err := h.presetLoad(context.Background(), map[string]any{}); err == nil {
		t.Fatal("presetLoad without track_id must error")
	}
	if _, err := h.presetLoad(context.Background(), map[string]any{"track_id": "tr-1"}); err == nil {
		t.Fatal("presetLoad without preset_path must error")
	}
	if _, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-1",
		"preset_path": path + ".missing",
	}); err == nil {
		t.Fatal("presetLoad with an unreadable preset file must error honestly")
	}
	// A nonexistent plugin on a healthy surface is rejected through the
	// kernel status, not silently bridged.
	h3 := NewWithSender(&presetGhostKernel{}, nil, nil)
	if _, err := h3.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-1",
		"plugin_id":   "pl-ghost",
		"preset_path": path,
	}); err == nil {
		t.Fatal("presetLoad against a plugin with no parameter rows must error honestly")
	}
}

// presetGhostKernel accepts writes but exposes an empty parameter surface.
type presetGhostKernel struct{}

func (g *presetGhostKernel) SendCommand(ctx context.Context, cmd map[string]any) (map[string]any, string, error) {
	if firstString(cmd, "cmd") == "get_plugin_parameters" {
		return map[string]any{"status": "ok", "parameters": []map[string]any{}}, "", nil
	}
	return map[string]any{"status": "ok"}, "", nil
}

func TestPresetLoadSaveFailureDisclosedNotSilent(t *testing.T) {
	h, fake, path := newPresetLoadFixture(t)
	fake.failSave = true
	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-1",
		"plugin_id":   "pl-surge",
		"preset_path": path,
	})
	if err != nil {
		t.Fatalf("presetLoad save-fault: %v", err)
	}
	if result["loaded"] != false || result["saved"] != false {
		t.Fatalf("failed save must disclose loaded=false saved=false, got %v", result)
	}
	if result["verified_steps"] != 3 {
		t.Fatalf("all writes verified but the save failed — verified steps stay honest: %v", result["verified_steps"])
	}
	if _, ok := result["preset"]; ok {
		t.Fatal("a failed save must not publish the preset identity as loaded")
	}
}

// ---- preset.current --------------------------------------------------------

func TestPresetCurrentHonestEmptyWithoutRecord(t *testing.T) {
	h, _, _ := newPresetLoadFixture(t)
	result, err := h.presetCurrent(context.Background(), map[string]any{"track_id": "tr-1", "plugin_id": "pl-surge"})
	if err != nil {
		t.Fatalf("presetCurrent: %v", err)
	}
	if result["available"] != false || result["degrade"] != "not_loaded_in_session" {
		t.Fatalf("no record must be an honest empty, got %v", result)
	}
	if !strings.Contains(fmt.Sprint(result["degrade_note"]), "不编造") {
		t.Fatalf("degrade note must forbid fabrication, got %v", result["degrade_note"])
	}
}

func TestPresetCurrentReturnsSessionRecord(t *testing.T) {
	h, _, _ := newPresetLoadFixture(t)
	h.recordPresetLoad(presetLoadRecord{
		TrackID:      "tr-1",
		PluginID:     "pl-surge",
		PresetName:   "Test Tone",
		Category:     "Keys",
		Path:         "C:/factory/Keys/Test Tone.fxp",
		WrittenSteps: 3,
	})
	result, err := h.presetCurrent(context.Background(), map[string]any{"track_id": "tr-1", "plugin_id": "pl-surge"})
	if err != nil {
		t.Fatalf("presetCurrent: %v", err)
	}
	if result["available"] != true {
		t.Fatalf("session record must be available, got %v", result)
	}
	preset := result["preset"].(map[string]any)
	if preset["name"] != "Test Tone" || preset["category"] != "Keys" {
		t.Fatalf("preset identity = %v", preset)
	}
	if result["source"] != "session_record" {
		t.Fatalf("source must disclose the session-record provenance, got %v", result["source"])
	}
}

func TestPresetCurrentNilShadowDegradesHonestly(t *testing.T) {
	h, _, _ := newPresetLoadFixture(t)
	// No plugin_id and a nil shadow → the track's actual instrument cannot be
	// resolved, so preset.current reports no_project_state instead of assuming
	// Surge XT (FIX-PRESET-FACE-JUICY-SF-1: the project may be Juicy SF).
	result, err := h.presetCurrent(context.Background(), map[string]any{"track_id": "tr-1"})
	if err != nil {
		t.Fatalf("presetCurrent: %v", err)
	}
	if result["available"] != false || result["degrade"] != "no_project_state" {
		t.Fatalf("missing plugin id with nil shadow must degrade, got %v", result)
	}
}

// ---- surface row narrowing -------------------------------------------------

func TestPresetSurfaceRowsNarrowed(t *testing.T) {
	fake := &presetFakeKernel{liveSurface: testSurfaceRows()}
	h := NewWithSender(fake, nil, nil)
	rows, err := h.presetSurfaceRows(context.Background(), "tr-1", "pl-surge")
	if err != nil {
		t.Fatalf("presetSurfaceRows: %v", err)
	}
	if len(rows) != 4 {
		t.Fatalf("4 surface rows expected, got %d", len(rows))
	}
	// Rows land as srcpreset.SurfaceRow so BuildWritePlan consumes them
	// unchanged (459 typed channel contract).
	var first srcpreset.SurfaceRow = rows[0]
	if first.ParamID != "p_scene_active" || !first.IsDiscrete {
		t.Fatalf("first row = %+v", first)
	}
}

func TestPresetSurfaceRowsEmptyHonestError(t *testing.T) {
	h := NewWithSender(&presetGhostKernel{}, nil, nil)
	if _, err := h.presetSurfaceRows(context.Background(), "tr-1", "pl-ghost"); err == nil {
		t.Fatal("an empty parameter surface must error (no typed plan is possible)")
	}
}

func TestLocateSurgePluginNilShadowSafe(t *testing.T) {
	h := NewWithSender(&presetFakeKernel{}, nil, nil)
	if got := h.locateSurgePluginForTrack("tr-1"); got != "" {
		t.Fatalf("nil shadow must locate nothing, got %q", got)
	}
	if got := h.locateSurgePluginForTrack(""); got != "" {
		t.Fatalf("empty track id must locate nothing, got %q", got)
	}
}

// ---- card 467: manifest-driven preset.load ---------------------------------

// TestPresetLoadManifestAliasBridgesTypedEndToEnd proves the manifest alias
// table rides into preset.load: the stream name cannot token-bridge (its
// display name is unrelated), so only the 459 alias (a_env1_attack → the
// captured param_id) reaches the row — and the manifest control type
// (ct_envtime [-8,5]) converts the log2-domain value, with typed read-back
// closing the loop.
func TestPresetLoadManifestAliasBridgesTypedEndToEnd(t *testing.T) {
	fake := &presetFakeKernel{liveSurface: []liveSurfaceRow{
		// Real 459 alias target param_id, display name token-distant from the
		// stream, typed domain of ct_envtime so read-back reproduces the fxp value.
		{ParamID: "2005836581", Name: "Attack Coarse", Min: -8, Max: 5},
	}}
	h := NewWithSender(fake, nil, nil)
	root := t.TempDir()
	setFactoryRoot(t, root)
	path := writeTestPresetFile(t, root, "Keys", "Alias Tone", presetParamXML("a_env1_attack", 2, -3.9607))
	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-1",
		"plugin_id":   "pl-surge",
		"preset_path": path,
	})
	if err != nil {
		t.Fatalf("presetLoad: %v", err)
	}
	if result["loaded"] != true || result["saved"] != true {
		t.Fatalf("manifest alias load must complete and save, got %v", result)
	}
	// version not reported → manifest still applies, honestly unchecked.
	adapter := result["adapter"].(map[string]any)
	if adapter["identifier"] != "surge-xt" || adapter["match"] != "exact" || adapter["version_checked"] != false {
		t.Fatalf("adapter summary = %v", adapter)
	}
	// Per-target withholding: only the alias whose param_id exists on this
	// surface applies; the other 289 targets are withheld and disclosed.
	if adapter["aliases_applied"].(int) != 1 || adapter["aliases_withheld"].(int) != 289 {
		t.Fatalf("alias application = %v, want 1 applied / 289 withheld on the 1-row fake surface", adapter)
	}
	if got := fake.fakeTypedValue("2005836581"); diff(got, -3.9607) {
		t.Fatalf("aliased write typed read-back = %v want -3.9607", got)
	}
	bridge := result["bridge"].(map[string]any)
	if bridge["bridged"] != 1 {
		t.Fatalf("exactly the alias-bridged row must write, got %v", bridge)
	}
}

// TestPresetLoadVersionMismatchWithholdsAliasesAndDisclosesReconcile: the
// live plugin reports a different version than the manifest → alias table
// withheld wholesale, token matching only, reconcile stub disclosed, zero
// alias writes.
func TestPresetLoadVersionMismatchWithholdsAliasesAndDisclosesReconcile(t *testing.T) {
	fake := &presetFakeKernel{liveSurface: []liveSurfaceRow{
		{ParamID: "2005836581", Name: "Attack Coarse", Min: -8, Max: 5},
	}}
	h := NewWithSender(fake, nil, nil)
	root := t.TempDir()
	setFactoryRoot(t, root)
	// The stream name token-cannot bridge ("Attack Coarse" ≠ env-1-attack
	// canonical), so with aliases withheld the plan has zero bridgeable rows.
	path := writeTestPresetFile(t, root, "Keys", "Drift Tone", presetParamXML("a_env1_attack", 2, -3.9607))
	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":       "tr-1",
		"plugin_id":      "pl-surge",
		"preset_path":    path,
		"plugin_version": "9.9.9",
	})
	if err != nil {
		t.Fatalf("presetLoad: %v", err)
	}
	if result["loaded"] != false || result["degrade"] != "no_bridgeable_parameters" {
		t.Fatalf("version mismatch must withhold aliases (zero bridge), got %v", result)
	}
	if len(fake.writes) != 0 || fake.saveCalls != 0 {
		t.Fatalf("withheld plan must write and save nothing, got writes=%d saves=%d", len(fake.writes), fake.saveCalls)
	}
	adapter := result["adapter"].(map[string]any)
	if adapter["match"] != "version_mismatch" || adapter["aliases_withheld"].(int) != 290 {
		t.Fatalf("mismatch adapter summary = %v", adapter)
	}
	reconcile := adapter["reconcile"].(map[string]any)
	if reconcile["required"] != true || reconcile["mode"] != "surface_diff_review" {
		t.Fatalf("reconcile stub must be disclosed, got %v", reconcile)
	}
}

// TestPresetLoadUnknownAdapterHonestRefuse: a plugin without a manifest is an
// honest refuse (preset-level tasks route to the manifest flow), zero writes.
func TestPresetLoadUnknownAdapterHonestRefuse(t *testing.T) {
	fake := &presetFakeKernel{liveSurface: testSurfaceRows()}
	h := NewWithSender(fake, nil, nil)
	root := t.TempDir()
	setFactoryRoot(t, root)
	path := writeTestPresetFile(t, root, "Keys", "Ghost Tone", presetParamXML("a_env1_attack", 2, -3.9607))
	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-1",
		"plugin_id":   "pl-other",
		"plugin_name": "Mystery Synth",
		"preset_path": path,
	})
	if err != nil {
		t.Fatalf("presetLoad: %v", err)
	}
	if result["degrade"] != "adapter_manifest_missing" || result["loaded"] != false {
		t.Fatalf("unknown adapter must refuse honestly, got %v", result)
	}
	if len(fake.writes) != 0 || fake.saveCalls != 0 {
		t.Fatalf("unknown adapter must write and save nothing, got writes=%d saves=%d", len(fake.writes), fake.saveCalls)
	}
	if !strings.Contains(fmt.Sprint(result["degrade_note"]), "建卡") {
		t.Fatalf("refuse note must route to the manifest flow, got %v", result["degrade_note"])
	}
}

// ---- FIX-PRESET-FACE-JUICY-SF-1: actual-instrument branch ------------------

// presetSF2FakeKernel models the Juicy SF kernel surface used by the SF2
// branch: the two bank/preset parameters (normalized values with GM display
// integers in value_text), the IUnitInfo program list, and parameter writes.
// Writes mutate the same state get_plugin_parameters reads back, so the
// read-back verification is exercised end to end offline.
type presetSF2FakeKernel struct {
	mu sync.Mutex

	bank   int
	preset int

	// bankPrograms maps one bank number onto the IUnitInfo program list the
	// kernel reports for that bank. The real plugin_list_programs list is scoped
	// to the bank currently selected on the plugin (1059: while bank 128 is
	// selected, index 40 is the Brush drum kit, not the GM Violin), so the fake
	// must be bank-aware for the trap to be reproducible offline.
	bankPrograms     map[int][]string
	soundFontLoaded  bool
	listProgramsFail bool
	saveCalls        int
	writes           []map[string]any

	// readbackDrift displaces the reported bank (fault injection).
	readbackDrift int
	// failWriteParamID rejects that parameter's write.
	failWriteParamID string
}

// presetSF2FakeProgramList builds a sparse fake program list: every index is
// named prefix+"<index>" except the explicit entries (so an index the kernel
// does not special-case still has a stable, non-empty name).
func presetSF2FakeProgramList(size int, prefix string, entries map[int]string) []string {
	names := make([]string, size)
	for index := range names {
		names[index] = fmt.Sprintf("%s %d", prefix, index)
	}
	for index, name := range entries {
		if index >= 0 && index < size {
			names[index] = name
		}
	}
	return names
}

func newPresetSF2FakeKernel() *presetSF2FakeKernel {
	return &presetSF2FakeKernel{
		bank:            128,
		preset:          16,
		soundFontLoaded: true,
		bankPrograms: map[int][]string{
			// The melodic bank deliberately differs from the GM Level 1 table
			// (index 0 is "Grand Piano", not "Acoustic Grand Piano"): the face
			// must not silently borrow kernel wording for bank 0 if that would
			// make the same address read differently before/after a bank switch.
			0: presetSF2FakeProgramList(128, "GM Program", map[int]string{
				0: "Grand Piano", 1: "Bright Grand Piano", 2: "Electric Grand Piano",
				12: "Marimba", 40: "Violin", 42: "Cello", 115: "Wood Block",
			}),
			// The drum-kit bank reproduces the 1059 trap: index 40 = Brush.
			128: presetSF2FakeProgramList(128, "Kit", map[int]string{
				0: "Standard 1", 8: "Room", 16: "Power", 24: "Electronic",
				25: "808/909", 26: "Dance", 32: "Jazz", 40: "Brush",
			}),
		},
	}
}

func (f *presetSF2FakeKernel) SendCommand(ctx context.Context, cmd map[string]any) (map[string]any, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch firstString(cmd, "cmd") {
	case "get_plugin_parameters":
		rows := []map[string]any{
			{
				"param_id": juiceSFBankParamID, "name": "which bank is selected in the soundfont",
				"value": float64(f.bank+0) / 128.0, "normalized_value": float64(f.bank) / 128.0,
				"min": 0.0, "max": 1.0, "value_text": fmt.Sprint(f.bank + f.readbackDrift),
			},
			{
				"param_id": juiceSFProgramParamID, "name": "which patch (aka patch, program, instrument) is selected in the soundfont",
				"value": float64(f.preset) / 127.0, "normalized_value": float64(f.preset) / 127.0,
				"min": 0.0, "max": 1.0, "value_text": fmt.Sprint(f.preset),
			},
		}
		return map[string]any{"status": "ok", "parameters": rows}, "", nil
	case "plugin_list_programs":
		if f.listProgramsFail {
			return map[string]any{"status": "error", "message": "injected program-list failure"}, "", nil
		}
		names := f.bankPrograms[f.bank]
		programs := make([]map[string]any, 0, len(names))
		for index, name := range names {
			if !f.soundFontLoaded {
				name = fmt.Sprintf("Preset %d", index)
			}
			programs = append(programs, map[string]any{"index": index, "name": name, "program_list_id": 1886548852})
		}
		return map[string]any{"status": "ok", "unit_info_status": "iunitinfo", "source": "iunitinfo", "programs": programs}, "", nil
	case "set_plugin_param":
		paramID := firstString(cmd, "param_id")
		if f.failWriteParamID != "" && paramID == f.failWriteParamID {
			return map[string]any{"status": "error", "message": "injected write failure"}, "", nil
		}
		value, ok := presetIntFromText(firstString(cmd, "value_text"))
		if !ok {
			return map[string]any{"status": "error", "message": "injected: expected value_text"}, "", nil
		}
		f.writes = append(f.writes, presetCloneCmd(cmd))
		switch paramID {
		case juiceSFBankParamID:
			f.bank = value
		case juiceSFProgramParamID:
			f.preset = value
		default:
			return map[string]any{"status": "error", "message": "injected: unknown param"}, "", nil
		}
		return map[string]any{"status": "ok"}, "", nil
	case "save_project":
		f.saveCalls++
		return map[string]any{"status": "ok"}, "", nil
	default:
		return map[string]any{"status": "ok"}, "", nil
	}
}

func presetShadowWithTracks(t *testing.T, tracks ...map[string]any) *shadow.Project {
	t.Helper()
	rows := make([]any, 0, len(tracks))
	for _, track := range tracks {
		rows = append(rows, track)
	}
	project := shadow.New(nil)
	project.Initialize(map[string]any{"status": "ok", "tracks": rows})
	return project
}

func presetJuicyTrack(id, name string) map[string]any {
	return map[string]any{
		"track_id":   id,
		"track_name": name,
		"track_type": "hybrid",
		"vit_type":   "midi",
		"plugins": []any{map[string]any{
			"plugin_item_id": "pl-" + id,
			"plugin_name":    "juicysfplugin",
			"name":           "juicysfplugin",
			"type":           "vst",
			"is_instrument":  true,
			"identifier":     "VST3-juicysfplugin-8ae6639a-a9d34973",
			"plugin_path":    "D:/resources/vst3/juicysfplugin.vst3",
		}},
	}
}

// presetRackJuicyTrack mirrors the real course shape: the instrument was
// mounted with rack_add_node, so it lives under track.rack.nodes instead of the
// track-level plugin chain. This is the shape that broke the hand test.
func presetRackJuicyTrack(id, name, pluginID string) map[string]any {
	return map[string]any{
		"track_id":   id,
		"track_name": name,
		"track_type": "hybrid",
		"vit_type":   "midi",
		"plugins":    []any{},
		"rack": map[string]any{
			"rack_item_id": "rack-" + id,
			"nodes": []any{map[string]any{
				"plugin_item_id": pluginID,
				"plugin_name":    "juicysfplugin",
				"name":           "juicysfplugin",
				"type":           "vst",
				"is_instrument":  true,
				"identifier":     "VST3-juicysfplugin-8ae6639a-a9d34973",
			}},
		},
	}
}

func presetSurgeTrack(id, name string) map[string]any {
	return map[string]any{
		"track_id":   id,
		"track_name": name,
		"track_type": "hybrid",
		"vit_type":   "midi",
		"plugins": []any{
			map[string]any{
				"plugin_item_id": "pl-" + id,
				"plugin_name":    "Surge XT",
				"name":           "Surge XT",
				"type":           "vst",
				"is_instrument":  true,
				"identifier":     "VST3-Surge XT",
			},
			map[string]any{
				"plugin_item_id": "pl-" + id + "-fx",
				"plugin_name":    "Surge XT Effects",
				"name":           "Surge XT Effects",
				"type":           "vst",
			},
		},
	}
}

func presetEmptyTrack(id, name string) map[string]any {
	return map[string]any{
		"track_id":   id,
		"track_name": name,
		"track_type": "hybrid",
		"vit_type":   "midi",
		"mute":       true,
		"plugins": []any{map[string]any{
			"plugin_item_id": "pl-" + id + "-vol",
			"plugin_name":    "Volume & Pan",
			"name":           "Volume & Pan",
			"type":           "volume",
		}},
	}
}

func TestPresetListJuicySFTrackListsSF2Programs(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-juicy", "材料试听·rhythm-even")), nil)

	result, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-juicy"})
	if err != nil {
		t.Fatalf("presetList(juicy): %v", err)
	}
	if result["available"] != true || result["instrument"] != "juicysf_sf2" {
		t.Fatalf("Juicy SF track must branch to the SF2 face, got %v", result)
	}
	current := result["current"].(map[string]any)
	if current["bank"] != 128 || current["preset"] != 16 || current["name"] != "Power" {
		t.Fatalf("current program = %v want bank 128 preset 16 Power (read back from the kernel)", current)
	}
	rows := result["rows"].([]map[string]any)
	seen := map[string]map[string]any{}
	for _, row := range rows {
		key := fmt.Sprintf("%v/%v", row["bank"], row["preset"])
		seen[key] = row
	}
	for _, want := range []string{"128/16", "128/25"} {
		row, ok := seen[want]
		if !ok {
			t.Fatalf("SF2 rows missing %s (rows=%v)", want, rows)
		}
		if row["family"] != "drum_kit" {
			t.Fatalf("bank-128 row %s family = %v want drum_kit", want, row["family"])
		}
	}
	if seen["128/25"]["name"] != "808/909" || seen["128/16"]["name"] != "Power" {
		t.Fatalf("registered kit names wrong: %v / %v", seen["128/25"], seen["128/16"])
	}
	// Bank 0 is the GM Level 1 melodic table (0/2 = Electric Grand Piano,
	// 0/40 = Violin); bank 128 is the kit bank. The current-bank kernel list is
	// not a universal table, so a bank filter must return only that bank.
	melodic, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-juicy", "bank": 0, "limit": 200})
	if err != nil {
		t.Fatalf("presetList(bank=0): %v", err)
	}
	melodicRows := melodic["rows"].([]map[string]any)
	if len(melodicRows) != 128 {
		t.Fatalf("bank-0 table = %d rows, want the full GM 128", len(melodicRows))
	}
	if row := presetSF2RowAt(melodicRows, 0, 2); row == nil || row["name"] != "Electric Grand Piano" {
		t.Fatalf("bank-0 program 2 = %v want Electric Grand Piano", row)
	}
	if row := presetSF2RowAt(melodicRows, 0, 40); row == nil || row["name"] != "Violin" {
		t.Fatalf("bank-0 program 40 = %v want Violin (the current bank-128 kit at 40 is Brush)", row)
	}
	if result["total"] != 256 || result["count"] != 40 {
		t.Fatalf("total/count = %v/%v want 256/40 (2 registered kits + 128 GM programs + 126 bank-128 kernel kits)", result["total"], result["count"])
	}
}

func TestPresetListJuicySFTrackQueryFinds808(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-juicy", "材料试听·rhythm-even")), nil)

	for _, query := range []string{"808", "909", "TR-808"} {
		result, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-juicy", "query": query})
		if err != nil {
			t.Fatalf("presetList(query=%q): %v", query, err)
		}
		rows := result["rows"].([]map[string]any)
		if len(rows) != 1 || rows[0]["bank"] != 128 || rows[0]["preset"] != 25 {
			t.Fatalf("query %q must find exactly 808/909 (128/25), got %v", query, rows)
		}
	}
	// Drum vocabulary lists the whole bank-128 kit family; 808/909 must be in it.
	result, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-juicy", "query": "鼓"})
	if err != nil {
		t.Fatalf("presetList(query=鼓): %v", err)
	}
	found := false
	for _, row := range result["rows"].([]map[string]any) {
		if row["bank"] == 128 && row["preset"] == 25 {
			found = true
		}
	}
	if !found {
		t.Fatalf("query 鼓 must include 808/909 (128/25), got %v", result["rows"])
	}
}

func TestPresetLoadJuicySFWritesBankPresetAndReadsBack(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-juicy", "材料试听·rhythm-even")), nil)

	// preset.load is RiskConfirm at the chat/pending layer; this unit test calls
	// the harness entry directly with the resolved bank/preset selector. The
	// address must come from preset.list row evidence (B2-B-PRESET-SF2-NAME-1),
	// so list the 808 row first.
	listed, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-juicy", "query": "808"})
	if err != nil {
		t.Fatalf("presetList(query=808): %v", err)
	}
	if row := presetSF2RowAt(listed["rows"].([]map[string]any), 128, 25); row == nil {
		t.Fatalf("preset.list must disclose the 128/25 row before loading it, got %v", listed["rows"])
	}
	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id": "tr-juicy",
		"bank":     128,
		"preset":   25,
	})
	if err != nil {
		t.Fatalf("presetLoad(juicy): %v", err)
	}
	if result["loaded"] != true || result["saved"] != true {
		t.Fatalf("SF2 load must complete and save, got %v", result)
	}
	if result["verified_steps"] != 2 || result["planned_steps"] != 2 {
		t.Fatalf("verified/planned steps = %v/%v want 2/2", result["verified_steps"], result["planned_steps"])
	}
	if fake.bank != 128 || fake.preset != 25 {
		t.Fatalf("fake kernel surface = %d/%d want 128/25", fake.bank, fake.preset)
	}
	if fake.saveCalls != 1 {
		t.Fatalf("exactly one save_project expected, got %d", fake.saveCalls)
	}
	if len(fake.writes) != 2 {
		t.Fatalf("2 SF2 parameter writes expected, got %+v", fake.writes)
	}
	for _, write := range fake.writes {
		if firstString(write, "cmd") != "set_plugin_param" || write["confirmed"] != true {
			t.Fatalf("SF2 writes must be confirmed set_plugin_param commands: %+v", write)
		}
		if firstString(write, "value_text") == "" {
			t.Fatalf("Juicy SF bank/preset must be written through value_text (normalized face): %+v", write)
		}
	}
	if fake.writes[0]["param_id"] != juiceSFBankParamID || fake.writes[0]["value_text"] != "128" {
		t.Fatalf("first write = %+v want bank %s=128", fake.writes[0], juiceSFBankParamID)
	}
	if fake.writes[1]["param_id"] != juiceSFProgramParamID || fake.writes[1]["value_text"] != "25" {
		t.Fatalf("second write = %+v want program %s=25", fake.writes[1], juiceSFProgramParamID)
	}
	program := result["program"].(map[string]any)
	if program["bank"] != 128 || program["preset"] != 25 || program["name"] != "808/909" {
		t.Fatalf("loaded program identity = %v", program)
	}
	if program["name_source"] != presetSF2NameSourceRegistry || result["name_verified"] != true {
		t.Fatalf("name must be verified from the registered kit table, got %v", program)
	}
}

func TestPresetLoadJuicySFResolvesPresetName(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-juicy", "材料试听·rhythm-even")), nil)

	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-juicy",
		"preset_name": "808",
	})
	if err != nil {
		t.Fatalf("presetLoad(juicy by name): %v", err)
	}
	if result["loaded"] != true || fake.bank != 128 || fake.preset != 25 {
		t.Fatalf("preset_name 808 must resolve to bank 128 preset 25, got result=%v surface=%d/%d", result, fake.bank, fake.preset)
	}

	before := len(fake.writes)
	result, err = h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-juicy",
		"preset_name": "Warm Analog Pad 99",
	})
	if err != nil {
		t.Fatalf("presetLoad(unknown name): %v", err)
	}
	if result["loaded"] != false || result["degrade"] != "sf2_program_name_ambiguous" {
		t.Fatalf("an unknown program name must refuse honestly, got %v", result)
	}
	if len(fake.writes) != before {
		t.Fatalf("an unresolved name must write nothing, got %+v", fake.writes[before:])
	}
}

func TestPresetCurrentJuicySFReadsLiveBankPreset(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-juicy", "材料试听·rhythm-even")), nil)

	// Seed the session record with a stale Surge-style name; the Juicy SF face
	// must read the live kernel address instead of the session record.
	h.recordPresetLoad(presetLoadRecord{TrackID: "tr-juicy", PluginID: "pl-tr-juicy", PresetName: "stale"})
	result, err := h.presetCurrent(context.Background(), map[string]any{"track_id": "tr-juicy"})
	if err != nil {
		t.Fatalf("presetCurrent(juicy): %v", err)
	}
	if result["available"] != true || result["source"] != "kernel_readback" {
		t.Fatalf("Juicy SF current must read the kernel, got %v", result)
	}
	current := result["current"].(map[string]any)
	if current["bank"] != 128 || current["preset"] != 16 || current["name"] != "Power" {
		t.Fatalf("current = %v want 128/16 Power", current)
	}
	if current["source"] != "kernel_readback" {
		t.Fatalf("current source = %v want kernel_readback", current["source"])
	}
}

func TestPresetListEmptyTrackReturnsNoInstrumentAndCandidates(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	h := NewWithSender(fake, presetShadowWithTracks(t,
		presetEmptyTrack("1024", "鼓"),
		presetJuicyTrack("tr-juicy", "材料试听·rhythm-even"),
	), nil)

	result, err := h.presetList(context.Background(), map[string]any{"track_id": "1024"})
	if err != nil {
		t.Fatalf("presetList(empty): %v", err)
	}
	if result["available"] != false || result["degrade"] != "no_instrument" {
		t.Fatalf("empty track must return no_instrument, got %v", result)
	}
	candidates := result["tracks_with_instruments"].([]map[string]any)
	if len(candidates) != 1 || candidates[0]["track_id"] != "tr-juicy" {
		t.Fatalf("candidates = %v want the Juicy SF track", candidates)
	}
	program := candidates[0]["current_program"].(map[string]any)
	if program["bank"] != 128 || program["preset"] != 16 || program["name"] != "Power" {
		t.Fatalf("candidate current program = %v want 128/16 Power", program)
	}
}

func TestPresetLoadEmptyTrackReturnsNoInstrumentNotError(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	h := NewWithSender(fake, presetShadowWithTracks(t,
		presetEmptyTrack("1024", "鼓"),
		presetJuicyTrack("tr-juicy", "材料试听·rhythm-even"),
	), nil)

	result, err := h.presetLoad(context.Background(), map[string]any{"track_id": "1024", "bank": 128, "preset": 25})
	if err != nil {
		t.Fatalf("presetLoad on an empty track must not error: %v", err)
	}
	if result["loaded"] != false || result["degrade"] != "no_instrument" {
		t.Fatalf("empty track must return no_instrument, got %v", result)
	}
	if len(mapRowsFromAny(result["tracks_with_instruments"])) != 1 {
		t.Fatalf("empty-track load must disclose the instrument-bearing tracks: %v", result)
	}
}

func TestPresetLoadJuicySFRejectsFXPSelector(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-juicy", "材料试听·rhythm-even")), nil)

	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-juicy",
		"preset_path": "C:/factory/Keys/Not For SF2.fxp",
	})
	if err != nil {
		t.Fatalf("presetLoad(.fxp on Juicy SF): %v", err)
	}
	if result["loaded"] != false || result["degrade"] != "sf2_requires_bank_preset" {
		t.Fatalf("a Juicy SF track must refuse .fxp selection honestly, got %v", result)
	}
	if len(fake.writes) != 0 || fake.saveCalls != 0 {
		t.Fatalf("the refused load must write and save nothing, got writes=%d saves=%d", len(fake.writes), fake.saveCalls)
	}
}

func TestPresetLoadJuicySFReadBackMismatchStopsWithoutSave(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	fake.readbackDrift = 1
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-juicy", "材料试听·rhythm-even")), nil)

	// Establish the list-row evidence first (the load below is a bank+preset
	// selector); the read-back fault then trips after the two writes.
	if _, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-juicy"}); err != nil {
		t.Fatalf("presetList(read-back fault fixture): %v", err)
	}
	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id": "tr-juicy",
		"bank":     128,
		"preset":   25,
	})
	if err != nil {
		t.Fatalf("presetLoad(read-back fault): %v", err)
	}
	if result["loaded"] != false || result["saved"] != false {
		t.Fatalf("read-back mismatch must not report a completed load, got %v", result)
	}
	if fake.saveCalls != 0 {
		t.Fatalf("a failed read-back must never save the project, got %d", fake.saveCalls)
	}
	if !strings.Contains(fmt.Sprint(result["failure_detail"]), "read-back mismatch") {
		t.Fatalf("failure detail must name the read-back mismatch: %v", result["failure_detail"])
	}
}

func TestPresetListJuicySFUnloadedSoundfontDegradesHonestly(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	fake.soundFontLoaded = false
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-juicy", "材料试听·rhythm-even")), nil)

	result, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-juicy"})
	if err != nil {
		t.Fatalf("presetList(unloaded sf2): %v", err)
	}
	if result["degrade"] != "soundfont_not_loaded" {
		t.Fatalf("a Preset-N program list must degrade as soundfont_not_loaded, got %v", result)
	}
	rows := result["rows"].([]map[string]any)
	if len(rows) == 0 {
		t.Fatalf("registered 128 kits must stay listable without a soundfont, got %v", result["rows"])
	}
	if rows[0]["bank"] != 128 || rows[1]["bank"] != 128 {
		t.Fatalf("registered 128 kits must lead the rows, got %v", rows)
	}
	for _, row := range rows {
		if row["bank"] == 0 && !strings.HasPrefix(fmt.Sprint(row["name"]), "Preset ") {
			t.Fatalf("an unloaded soundfont must not expose fabricated bank-0 names, got %v", row)
		}
	}
}

func TestPresetListJuicySFRackNodeTrackBranchesToSF2(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	h := NewWithSender(fake, presetShadowWithTracks(t,
		presetRackJuicyTrack("tr-rack", "材料试听·rhythm-even", "pl-rack-juicy"),
	), nil)

	result, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-rack"})
	if err != nil {
		t.Fatalf("presetList(rack juicy): %v", err)
	}
	if result["available"] != true || result["instrument"] != "juicysf_sf2" {
		t.Fatalf("a Juicy SF instrument mounted through rack_add_node must branch to SF2, got %v", result)
	}
	if result["plugin_id"] != "pl-rack-juicy" {
		t.Fatalf("plugin_id = %v want the rack node id", result["plugin_id"])
	}
	found := false
	for _, row := range result["rows"].([]map[string]any) {
		if row["bank"] == 128 && row["preset"] == 25 {
			found = true
		}
	}
	if !found {
		t.Fatalf("rack-node SF2 rows missing 808/909: %v", result["rows"])
	}
}

// presetSF2RowAt finds one rendered row by its bank/preset address.
func presetSF2RowAt(rows []map[string]any, bank, preset int) map[string]any {
	for _, row := range rows {
		if int(rowNumber(row, "bank")) == bank && int(rowNumber(row, "preset")) == preset {
			return row
		}
	}
	return nil
}

// ---- B2-B-PRESET-SF2-NAME-1: bank-explicit names + no GM-number guessing ----

// TestPresetListSF2BankZeroNamesAreGMNotCurrentBankKits pins the 1059 trap: while
// bank 128 (808) is selected, plugin_list_programs returns the drum kit table
// (index 40 = Brush). That table is NOT a generic program table; bank 0 is the
// GM melodic table where index 40 is Violin. Every row must carry its bank and
// disclose where its name came from.
func TestPresetListSF2BankZeroNamesAreGMNotCurrentBankKits(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	fake.preset = 25 // 808/909 selected: exactly the 1059 state
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-808", "鼓")), nil)
	ctx := context.Background()

	result, err := h.presetList(ctx, map[string]any{"track_id": "tr-808", "query": "Violin"})
	if err != nil {
		t.Fatalf("presetList(query=Violin): %v", err)
	}
	rows := result["rows"].([]map[string]any)
	if len(rows) != 1 {
		t.Fatalf("query Violin must return exactly the bank-0 Violin row, got %v", rows)
	}
	violin := rows[0]
	if violin["bank"] != 0 || violin["preset"] != 40 || violin["name"] != "Violin" {
		t.Fatalf("query Violin = %v, want bank 0 preset 40 Violin (never the current bank-128 kit at index 40)", violin)
	}
	if violin["name_source"] != "gm_standard_table" {
		t.Fatalf("bank-0 name_source = %v, want gm_standard_table", violin["name_source"])
	}
	current := result["current"].(map[string]any)
	if current["bank"] != 128 || current["preset"] != 25 || current["name"] != "808/909" {
		t.Fatalf("current = %v, want 128/25 808/909 read back from the kernel", current)
	}

	// The whole bank-0 block is labelled from the GM Level 1 table, including
	// the piano the course uses (0/2). The fake kernel deliberately returns
	// different bank-0 wording, so a kernel-name leak would be visible here.
	melodic, err := h.presetList(ctx, map[string]any{"track_id": "tr-808", "bank": 0, "limit": 200})
	if err != nil {
		t.Fatalf("presetList(bank=0): %v", err)
	}
	melodicRows := melodic["rows"].([]map[string]any)
	if len(melodicRows) != 128 {
		t.Fatalf("bank-0 table = %d rows, want the full GM 128", len(melodicRows))
	}
	for _, row := range melodicRows {
		if row["bank"] != 0 {
			t.Fatalf("bank-0 filter leaked a row from another bank: %v", row)
		}
	}
	if row := presetSF2RowAt(melodicRows, 0, 2); row == nil || row["name"] != "Electric Grand Piano" {
		t.Fatalf("0/2 = %v, want Electric Grand Piano", row)
	}
	if row := presetSF2RowAt(melodicRows, 0, 0); row == nil || row["name"] != "Acoustic Grand Piano" {
		t.Fatalf("0/0 = %v, want the GM Level 1 name (never the current bank kernel wording)", row)
	}

	// Bank 128 is the drum-kit bank: registered kits plus the kernel bank-scoped
	// kit list (Brush is a real 128/40 kit, not a bank-0 program).
	kits, err := h.presetList(ctx, map[string]any{"track_id": "tr-808", "bank": 128, "limit": 200})
	if err != nil {
		t.Fatalf("presetList(bank=128): %v", err)
	}
	kitRows := kits["rows"].([]map[string]any)
	for _, row := range kitRows {
		if row["bank"] != 128 {
			t.Fatalf("bank-128 filter leaked a row from another bank: %v", row)
		}
	}
	if row := presetSF2RowAt(kitRows, 128, 16); row == nil || row["name"] != "Power" || row["family"] != "drum_kit" {
		t.Fatalf("128/16 = %v, want Power (course registry)", row)
	}
	if row := presetSF2RowAt(kitRows, 128, 25); row == nil || row["name"] != "808/909" {
		t.Fatalf("128/25 = %v, want 808/909", row)
	}
	if row := presetSF2RowAt(kitRows, 128, 40); row == nil || row["name"] != "Brush" || row["name_source"] != "kernel_program_list" {
		t.Fatalf("128/40 = %v, want Brush from the kernel kit list", row)
	}

	// Course-language queries resolve through the reviewed aliases, not by
	// inventing an address: 小提琴 → the bank-0 Violin row (40), 钢琴 → the GM
	// piano family that contains the course piano 0/2.
	violinAlias, err := h.presetList(ctx, map[string]any{"track_id": "tr-808", "query": "小提琴"})
	if err != nil {
		t.Fatalf("presetList(query=小提琴): %v", err)
	}
	if row := presetSF2RowAt(violinAlias["rows"].([]map[string]any), 0, 40); row == nil || row["name"] != "Violin" {
		t.Fatalf("query 小提琴 = %v, want the 0/40 Violin row", violinAlias["rows"])
	}
	pianoAlias, err := h.presetList(ctx, map[string]any{"track_id": "tr-808", "query": "钢琴"})
	if err != nil {
		t.Fatalf("presetList(query=钢琴): %v", err)
	}
	if row := presetSF2RowAt(pianoAlias["rows"].([]map[string]any), 0, 2); row == nil || row["name"] != "Electric Grand Piano" {
		t.Fatalf("query 钢琴 = %v, want the 0/2 Electric Grand Piano row", pianoAlias["rows"])
	}
}

// TestPresetLoadSF2ByNameReceiptAndCurrentStaySameName is the user-visible
// acceptance: on a bank-128 track, preset.load {preset_name:"Violin"} writes
// 0/40, the receipt names it Violin (not Brush) and preset.current reports the
// same name for the same address.
func TestPresetLoadSF2ByNameReceiptAndCurrentStaySameName(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	fake.preset = 25
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-808", "鼓")), nil)
	ctx := context.Background()

	if _, err := h.presetList(ctx, map[string]any{"track_id": "tr-808", "query": "Violin"}); err != nil {
		t.Fatalf("presetList(query=Violin): %v", err)
	}
	result, err := h.presetLoad(ctx, map[string]any{"track_id": "tr-808", "preset_name": "Violin"})
	if err != nil {
		t.Fatalf("presetLoad(preset_name=Violin): %v", err)
	}
	if result["loaded"] != true || result["saved"] != true {
		t.Fatalf("Violin load must complete and save, got %v", result)
	}
	program := result["program"].(map[string]any)
	if program["bank"] != 0 || program["preset"] != 40 || program["name"] != "Violin" {
		t.Fatalf("receipt program = %v, want 0/40 Violin (not 0/40 Brush)", program)
	}
	if program["name_source"] != "gm_standard_table" || result["name_source"] != "gm_standard_table" {
		t.Fatalf("receipt name_source = %v/%v, want gm_standard_table", program["name_source"], result["name_source"])
	}
	if result["name_verified"] != true {
		t.Fatalf("receipt must disclose a verified name, got %v", result["name_verified"])
	}
	if fake.bank != 0 || fake.preset != 40 {
		t.Fatalf("kernel surface = %d/%d, want 0/40", fake.bank, fake.preset)
	}

	current, err := h.presetCurrent(ctx, map[string]any{"track_id": "tr-808"})
	if err != nil {
		t.Fatalf("presetCurrent: %v", err)
	}
	currentProgram := current["current"].(map[string]any)
	if currentProgram["bank"] != program["bank"] || currentProgram["preset"] != program["preset"] {
		t.Fatalf("current address = %v, load receipt address = %v", currentProgram, program)
	}
	if currentProgram["name"] != program["name"] || currentProgram["name_source"] != program["name_source"] {
		t.Fatalf("current = %v and load receipt = %v must report the same name/source for the same address", currentProgram, program)
	}
	if current["name_source"] != "gm_standard_table" {
		t.Fatalf("current top-level name_source = %v, want gm_standard_table", current["name_source"])
	}
}

// TestPresetLoadSF2BankPresetRequiresListEvidence: an address passed as raw
// bank/preset is only accepted when a prior preset.list actually disclosed that
// row. Guessing bank 0 / program 40 from GM knowledge is refused with zero
// writes; after listing the row the same call is allowed and names it Violin.
func TestPresetLoadSF2BankPresetRequiresListEvidence(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	fake.preset = 25
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-808", "鼓")), nil)
	ctx := context.Background()

	refused, err := h.presetLoad(ctx, map[string]any{"track_id": "tr-808", "bank": 0, "preset": 40})
	if err != nil {
		t.Fatalf("presetLoad(guessed address) must not error: %v", err)
	}
	if refused["loaded"] != false || refused["degrade"] != "sf2_address_not_listed" {
		t.Fatalf("a bank/preset address without preset.list row evidence must be refused, got %v", refused)
	}
	if len(fake.writes) != 0 || fake.saveCalls != 0 {
		t.Fatalf("the refused guess must write/save nothing, got writes=%d saves=%d", len(fake.writes), fake.saveCalls)
	}

	if _, err := h.presetList(ctx, map[string]any{"track_id": "tr-808", "query": "Violin"}); err != nil {
		t.Fatalf("presetList(query=Violin): %v", err)
	}
	allowed, err := h.presetLoad(ctx, map[string]any{"track_id": "tr-808", "bank": 0, "preset": 40})
	if err != nil {
		t.Fatalf("presetLoad(listed address): %v", err)
	}
	if allowed["loaded"] != true {
		t.Fatalf("a listed bank/preset row must be loadable, got %v", allowed)
	}
	if program := allowed["program"].(map[string]any); program["name"] != "Violin" {
		t.Fatalf("listed 0/40 = %v, want Violin", program)
	}
	current, err := h.presetCurrent(ctx, map[string]any{"track_id": "tr-808"})
	if err != nil {
		t.Fatalf("presetCurrent: %v", err)
	}
	if name := current["current"].(map[string]any)["name"]; name != "Violin" {
		t.Fatalf("current name = %v, want Violin", name)
	}
}

// TestPresetLoadSF2KernelKitStaysOnBank128: the kernel bank-128 kit row (Brush
// at 128/40) is a real bank-128 address and must never be reported as bank-0
// Violin. list/load/current agree on bank 128 and on the kernel-sourced name.
func TestPresetLoadSF2KernelKitStaysOnBank128(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	fake.preset = 25
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-808", "鼓")), nil)
	ctx := context.Background()

	listed, err := h.presetList(ctx, map[string]any{"track_id": "tr-808", "query": "Brush"})
	if err != nil {
		t.Fatalf("presetList(query=Brush): %v", err)
	}
	rows := listed["rows"].([]map[string]any)
	if len(rows) != 1 || rows[0]["bank"] != 128 || rows[0]["preset"] != 40 || rows[0]["name"] != "Brush" {
		t.Fatalf("query Brush = %v, want only bank 128 preset 40 Brush", rows)
	}

	loaded, err := h.presetLoad(ctx, map[string]any{"track_id": "tr-808", "preset_name": "Brush"})
	if err != nil {
		t.Fatalf("presetLoad(preset_name=Brush): %v", err)
	}
	if loaded["loaded"] != true {
		t.Fatalf("Brush kit load = %v", loaded)
	}
	program := loaded["program"].(map[string]any)
	if program["bank"] != 128 || program["preset"] != 40 || program["name"] != "Brush" || program["name_source"] != "kernel_program_list" {
		t.Fatalf("Brush receipt = %v, want 128/40 Brush from the kernel kit list (never 0/40 Violin)", program)
	}
	current, err := h.presetCurrent(ctx, map[string]any{"track_id": "tr-808"})
	if err != nil {
		t.Fatalf("presetCurrent: %v", err)
	}
	currentProgram := current["current"].(map[string]any)
	if currentProgram["bank"] != 128 || currentProgram["name"] != "Brush" || currentProgram["name_source"] != "kernel_program_list" {
		t.Fatalf("current = %v, want 128/40 Brush to match the load receipt", currentProgram)
	}
}

// TestPresetLoadSF2BankPresetWithoutBankIsRefused stops the implicit "preset
// number inside whatever bank is currently selected" shortcut, which lets a GM
// program number masquerade as a real address.
func TestPresetLoadSF2BankPresetWithoutBankIsRefused(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	fake.preset = 25
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-808", "鼓")), nil)

	result, err := h.presetLoad(context.Background(), map[string]any{"track_id": "tr-808", "preset": 40})
	if err != nil {
		t.Fatalf("presetLoad(preset only) must not error: %v", err)
	}
	if result["loaded"] != false || result["degrade"] != "sf2_requires_bank" {
		t.Fatalf("bank/preset mode must require an explicit bank, got %v", result)
	}
	if len(fake.writes) != 0 || fake.saveCalls != 0 {
		t.Fatalf("the refused load must write/save nothing, got writes=%d saves=%d", len(fake.writes), fake.saveCalls)
	}
}

// TestPresetSF2KnownProgramsListLoadCurrentConsistent covers the course
// regression addresses end to end: 808/909 (128/25), Power (128/16) and the
// default piano 0/2 keep listing, loading and reading back with one name.
func TestPresetSF2KnownProgramsListLoadCurrentConsistent(t *testing.T) {
	cases := []struct {
		label   string
		bank    int
		preset  int
		name    string
		queries []string
	}{
		{"808/909", 128, 25, "808/909", []string{"808", "909", "鼓"}},
		{"Power", 128, 16, "Power", []string{"Power", "power"}},
		{"piano", 0, 2, "Electric Grand Piano", []string{"Electric Grand Piano", "piano", "钢琴"}},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			setFactoryRoot(t, t.TempDir())
			fake := newPresetSF2FakeKernel()
			fake.preset = 25 // start on the electronic kit bank for every case
			h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-juicy", "材料试听")), nil)
			ctx := context.Background()

			for _, query := range tc.queries {
				listed, err := h.presetList(ctx, map[string]any{"track_id": "tr-juicy", "query": query})
				if err != nil {
					t.Fatalf("presetList(query=%q): %v", query, err)
				}
				row := presetSF2RowAt(listed["rows"].([]map[string]any), tc.bank, tc.preset)
				if row == nil || row["name"] != tc.name {
					t.Fatalf("preset.list query %q = %v, want %d/%d %s", query, row, tc.bank, tc.preset, tc.name)
				}
			}

			loaded, err := h.presetLoad(ctx, map[string]any{"track_id": "tr-juicy", "preset_name": tc.name})
			if err != nil {
				t.Fatalf("presetLoad(preset_name=%q): %v", tc.name, err)
			}
			if loaded["loaded"] != true {
				t.Fatalf("preset.load %s = %v", tc.name, loaded)
			}
			program := loaded["program"].(map[string]any)
			if program["bank"] != tc.bank || program["preset"] != tc.preset || program["name"] != tc.name {
				t.Fatalf("receipt program = %v, want %d/%d %s", program, tc.bank, tc.preset, tc.name)
			}
			if fake.bank != tc.bank || fake.preset != tc.preset {
				t.Fatalf("kernel surface = %d/%d, want %d/%d", fake.bank, fake.preset, tc.bank, tc.preset)
			}

			current, err := h.presetCurrent(ctx, map[string]any{"track_id": "tr-juicy"})
			if err != nil {
				t.Fatalf("presetCurrent: %v", err)
			}
			currentProgram := current["current"].(map[string]any)
			if currentProgram["name"] != program["name"] || currentProgram["name_source"] != program["name_source"] {
				t.Fatalf("current = %v must match receipt = %v for the same address", currentProgram, program)
			}
		})
	}
}

// TestPresetListSF2ProgramListUnavailableDoesNotFabricateNames: when the kernel
// program list is unreadable the face must degrade honestly — only the
// registered bank-128 kits stay listable, never invented bank-0 names.
func TestPresetListSF2ProgramListUnavailableDoesNotFabricateNames(t *testing.T) {
	setFactoryRoot(t, t.TempDir())
	fake := newPresetSF2FakeKernel()
	fake.listProgramsFail = true
	h := NewWithSender(fake, presetShadowWithTracks(t, presetJuicyTrack("tr-808", "鼓")), nil)

	result, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-808"})
	if err != nil {
		t.Fatalf("presetList(list failure): %v", err)
	}
	if result["degrade"] != "sf2_program_list_unavailable" {
		t.Fatalf("unreadable kernel program list must degrade honestly, got %v", result)
	}
	rows := result["rows"].([]map[string]any)
	if len(rows) != 2 {
		t.Fatalf("only the 2 registered 128 kits are listable, got %v", rows)
	}
	for _, row := range rows {
		if row["bank"] != 128 {
			t.Fatalf("an unreadable program list must not expose bank-%v names: %v", row["bank"], row)
		}
	}
	if row := presetSF2RowAt(rows, 128, 25); row == nil || row["name"] != "808/909" {
		t.Fatalf("registered 128/25 = %v, want 808/909", row)
	}
}

func TestPresetListSurgeTrackKeepsFactoryEnumeration(t *testing.T) {
	root := t.TempDir()
	setFactoryRoot(t, root)
	writeTestPresetFile(t, root, "Keys", "Warm Keys", presetParamXML("a_volume", 2, 0.5))
	h := NewWithSender(&presetFakeKernel{}, presetShadowWithTracks(t, presetSurgeTrack("tr-surge", "Lead")), nil)

	result, err := h.presetList(context.Background(), map[string]any{"track_id": "tr-surge"})
	if err != nil {
		t.Fatalf("presetList(surge): %v", err)
	}
	if result["instrument"] != "surge_xt" || result["plugin_id"] != "pl-tr-surge" {
		t.Fatalf("Surge track must keep the factory face, got %v", result)
	}
	if result["count"] != 1 {
		t.Fatalf("factory enumeration = %v want 1 row", result)
	}
}

func TestPresetLoadSurgeTrackKeepsFXPChannel(t *testing.T) {
	root := t.TempDir()
	setFactoryRoot(t, root)
	path := writeTestPresetFile(t, root, "Keys", "Test Tone", testPresetParamsXML())
	fake := &presetFakeKernel{liveSurface: testSurfaceRows()}
	h := NewWithSender(fake, presetShadowWithTracks(t, presetSurgeTrack("tr-surge", "Lead")), nil)

	result, err := h.presetLoad(context.Background(), map[string]any{
		"track_id":    "tr-surge",
		"preset_path": path,
	})
	if err != nil {
		t.Fatalf("presetLoad(surge): %v", err)
	}
	if result["loaded"] != true || result["saved"] != true {
		t.Fatalf("Surge .fxp channel must not regress, got %v", result)
	}
	if result["plugin_id"] != "pl-tr-surge" {
		t.Fatalf("Surge load must target the track's Surge XT instance, got plugin_id=%v", result["plugin_id"])
	}
	if len(fake.writes) != 3 || fake.saveCalls != 1 {
		t.Fatalf("Surge typed channel writes/saves = %d/%d want 3/1", len(fake.writes), fake.saveCalls)
	}
}

func TestPresetCurrentSurgeTrackKeepsSessionRecord(t *testing.T) {
	root := t.TempDir()
	setFactoryRoot(t, root)
	h := NewWithSender(&presetFakeKernel{}, presetShadowWithTracks(t, presetSurgeTrack("tr-surge", "Lead")), nil)
	h.recordPresetLoad(presetLoadRecord{
		TrackID:      "tr-surge",
		PluginID:     "pl-tr-surge",
		PresetName:   "Test Tone",
		Category:     "Keys",
		WrittenSteps: 3,
	})

	result, err := h.presetCurrent(context.Background(), map[string]any{"track_id": "tr-surge"})
	if err != nil {
		t.Fatalf("presetCurrent(surge): %v", err)
	}
	if result["available"] != true || result["source"] != "session_record" {
		t.Fatalf("Surge current must keep the session-record source, got %v", result)
	}
	if result["preset"].(map[string]any)["name"] != "Test Tone" {
		t.Fatalf("Surge preset identity = %v", result["preset"])
	}
}

func TestPresetListWithoutTrackKeepsSurgeSummaryAndInstrumentHint(t *testing.T) {
	root := t.TempDir()
	setFactoryRoot(t, root)
	writeTestPresetFile(t, root, "Keys", "Warm Keys", presetParamXML("a_volume", 2, 0.5))
	h := NewWithSender(&presetFakeKernel{}, presetShadowWithTracks(t,
		presetJuicyTrack("tr-juicy", "材料试听·rhythm-even"),
		presetSurgeTrack("tr-surge", "Lead"),
	), nil)

	result, err := h.presetList(context.Background(), map[string]any{})
	if err != nil {
		t.Fatalf("presetList(summary): %v", err)
	}
	if result["summary"] != true || result["patch_count"] != 1 {
		t.Fatalf("no-track_id must keep the Surge factory summary, got %v", result)
	}
	families, ok := result["instrument_families"].([]string)
	if !ok || len(families) != 2 {
		t.Fatalf("instrument_families = %v want [surge_xt_factory_fxp juicysf_sf2]", result["instrument_families"])
	}
	candidates := result["tracks_with_instruments"].([]map[string]any)
	if len(candidates) != 2 {
		t.Fatalf("tracks_with_instruments = %v want both instrument tracks", candidates)
	}
	if hint, _ := result["instrument_hint"].(string); !strings.Contains(hint, "track_id") {
		t.Fatalf("summary hint must tell the model to pass track_id: %v", result["instrument_hint"])
	}
}
