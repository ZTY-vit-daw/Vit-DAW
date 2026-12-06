package tools

import (
	"strings"
	"testing"
)

func TestDefaultCatalogExposesCoreCommands(t *testing.T) {
	catalog := DefaultCatalog()

	state, ok := catalog.LookupCommand("get_project_state")
	if !ok {
		t.Fatal("get_project_state missing")
	}
	if state.ToolName != "project.state" || state.RequiresConfirmation {
		t.Fatalf("project state metadata = %+v", state)
	}

	del, ok := catalog.LookupCommand("delete_track")
	if !ok {
		t.Fatal("delete_track missing")
	}
	if !del.RequiresConfirmation || del.RiskLevel != RiskConfirm {
		t.Fatalf("delete_track should require confirmation: %+v", del)
	}

	add, ok := catalog.LookupTool("track.add")
	if !ok {
		t.Fatal("track.add missing")
	}
	if add.CommandName != "add_track" || add.RequiresConfirmation || add.RiskLevel != RiskUndoable {
		t.Fatalf("track.add metadata = %+v", add)
	}

	rename, ok := catalog.LookupTool("track.rename")
	if !ok {
		t.Fatal("track.rename missing")
	}
	if rename.CommandName != "rename_track" || rename.RequiresConfirmation {
		t.Fatalf("track.rename metadata = %+v", rename)
	}

	solo, ok := catalog.LookupTool("track.solo")
	if !ok {
		t.Fatal("track.solo missing")
	}
	if solo.CommandName != "set_solo" || solo.RequiresConfirmation {
		t.Fatalf("track.solo metadata = %+v", solo)
	}

	folder, ok := catalog.LookupTool("track.folder.create")
	if !ok {
		t.Fatal("track.folder.create missing")
	}
	if folder.CommandName != "folder_track.create" || folder.RequiresConfirmation || folder.RiskLevel != RiskUndoable {
		t.Fatalf("track.folder.create metadata = %+v", folder)
	}

	applyOrg, ok := catalog.LookupTool("project.apply_track_organization")
	if !ok {
		t.Fatal("project.apply_track_organization missing")
	}
	if applyOrg.CommandName != "project.apply_track_organization" || !applyOrg.RequiresConfirmation || applyOrg.RiskLevel != RiskConfirm {
		t.Fatalf("project.apply_track_organization metadata = %+v", applyOrg)
	}
}

func TestProjectAudioToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	for _, tt := range []struct {
		tool    string
		command string
		risk    RiskLevel
		mutates bool
		undo    bool
		confirm bool
		argHint string
	}{
		{"project.get_audio_settings", "project.get_audio_settings", RiskDirect, false, false, false, "no args"},
		{"project.set_audio_settings", "project.set_audio_settings", RiskUndoable, true, true, false, "audio_settings"},
		{"project.validate_audio_settings_change", "project.validate_audio_settings_change", RiskDirect, false, false, false, "record_bit_depth"},
		{"project.import_preflight", "project.import_preflight", RiskDirect, false, false, false, "stems_folder"},
		{"project.import_folder_as_stems", "project.import_folder_as_stems", RiskConfirm, true, true, true, "target_policy:create_tracks"},
		{"project.import_audio_files", "project.import_audio_files", RiskConfirm, true, true, true, "file_paths:string[]"},
		{"media.inspect_files", "media.inspect_files", RiskDirect, false, false, false, "file_paths"},
	} {
		spec, ok := catalog.LookupTool(tt.tool)
		if !ok {
			t.Fatalf("%s missing", tt.tool)
		}
		if spec.CommandName != tt.command || spec.RiskLevel != tt.risk || spec.MutatesProject != tt.mutates || spec.SupportsUndo != tt.undo || spec.RequiresConfirmation != tt.confirm {
			t.Fatalf("%s metadata = %+v", tt.tool, spec)
		}
		line := modelSummaryLine(spec)
		if !strings.Contains(line, tt.argHint) {
			t.Fatalf("%s arg hint missing %q in %q", tt.tool, tt.argHint, line)
		}
	}
}

func TestProjectMarkerToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	for _, tt := range []struct {
		tool    string
		command string
		risk    RiskLevel
		mutates bool
		confirm bool
		argHint string
	}{
		{"project.markers.list", "project.markers.list", RiskDirect, false, false, "no args"},
		{"project.markers.upsert", "project.markers.upsert", RiskUndoable, true, false, "start_seconds"},
		{"project.markers.apply_section_markers", "project.markers.apply_section_markers", RiskConfirm, true, true, "sections"},
		{"project.markers.rename", "project.markers.rename", RiskUndoable, true, false, "marker_id"},
		{"project.markers.delete", "project.markers.delete", RiskConfirm, true, true, "marker_id"},
	} {
		spec, ok := catalog.LookupTool(tt.tool)
		if !ok {
			t.Fatalf("%s missing", tt.tool)
		}
		if spec.CommandName != tt.command || spec.RiskLevel != tt.risk || spec.MutatesProject != tt.mutates || spec.RequiresConfirmation != tt.confirm {
			t.Fatalf("%s metadata = %+v", tt.tool, spec)
		}
		line := modelSummaryLine(spec)
		if !strings.Contains(line, tt.argHint) {
			t.Fatalf("%s arg hint missing %q in %q", tt.tool, tt.argHint, line)
		}
	}
}

// GEN-CTX-KEYFIELD-1: both project music-context field commands are
// confirmation-gated project mutations (spec: RiskConfirm) with fail-closed
// arg hints that spell out the validation domain (11 canonical scale names,
// MIDI pitch 0..127, 500-char style note limit).
func TestMusicKeyfieldToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	for _, tt := range []struct {
		tool    string
		command string
		risk    RiskLevel
		mutates bool
		confirm bool
		refresh bool
		argHint string
	}{
		{"project.set_key", "set_project_key", RiskConfirm, true, true, true, "melodicMinor"},
		{"project.set_style_note", "set_project_style_note", RiskConfirm, true, true, true, "500 chars"},
	} {
		spec, ok := catalog.LookupTool(tt.tool)
		if !ok {
			t.Fatalf("%s missing", tt.tool)
		}
		if spec.CommandName != tt.command || spec.RiskLevel != tt.risk || spec.MutatesProject != tt.mutates || spec.RequiresConfirmation != tt.confirm || spec.RefreshAfter != tt.refresh {
			t.Fatalf("%s metadata = %+v", tt.tool, spec)
		}
		if modelRisk(spec) != "confirm" {
			t.Fatalf("%s model risk = %q, want confirm", tt.tool, modelRisk(spec))
		}
		line := modelSummaryLine(spec)
		if !strings.Contains(line, tt.argHint) {
			t.Fatalf("%s arg hint missing %q in %q", tt.tool, tt.argHint, line)
		}
	}
	// Both commands are confirmation-gated, so neither may appear in the
	// direct (confirmation-free) command surface.
	for _, command := range []string{"set_project_key", "set_project_style_note"} {
		for _, name := range catalog.DirectCommandNames() {
			if name == command {
				t.Fatalf("%s must not be a direct command (RiskConfirm)", command)
			}
		}
	}
}

func TestTrackGroupToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	for _, tt := range []struct {
		tool    string
		command string
		risk    RiskLevel
		mutates bool
		undo    bool
		confirm bool
		argHint string
	}{
		{"track.group.list", "track.group.list", RiskDirect, false, false, false, "no args"},
		{"track.group.create", "track.group.create", RiskUndoable, true, true, false, "track_ids:string[]"},
		{"track.group.update", "track.group.update", RiskUndoable, true, true, false, "group_id:string"},
		{"track.group.set_members", "track.group.set_members", RiskUndoable, true, true, false, "track_ids:string[]"},
		{"track.group.delete", "track.group.delete", RiskConfirm, true, true, true, "group_id:string"},
		{"track.group.apply_control", "track.group.apply_control", RiskConfirm, true, true, true, "mode:absolute|relative"},
	} {
		spec, ok := catalog.LookupTool(tt.tool)
		if !ok {
			t.Fatalf("%s missing", tt.tool)
		}
		if spec.CommandName != tt.command || spec.RiskLevel != tt.risk || spec.MutatesProject != tt.mutates || spec.SupportsUndo != tt.undo || spec.RequiresConfirmation != tt.confirm || !spec.RefreshAfter && tt.mutates {
			t.Fatalf("%s metadata = %+v", tt.tool, spec)
		}
		line := modelSummaryLine(spec)
		if !strings.Contains(line, tt.argHint) {
			t.Fatalf("%s arg hint missing %q in %q", tt.tool, tt.argHint, line)
		}
	}

	alias, ok := catalog.LookupTool("track_group.apply_control")
	if !ok || alias.CommandName != "track.group.apply_control" || !alias.RequiresConfirmation {
		t.Fatalf("track_group.apply_control alias metadata = %+v ok=%v", alias, ok)
	}
	if len(alias.RequiredTargetIDs) != 0 {
		t.Fatalf("track.group.apply_control should allow group_id OR track_ids, required IDs = %+v", alias.RequiredTargetIDs)
	}
}

func TestClipFadeGainToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	for _, tt := range []struct {
		tool    string
		command string
		risk    RiskLevel
		mutates bool
		undo    bool
		confirm bool
		argHint string
	}{
		{"clip.fade.set", "clip.fade.set", RiskConfirm, true, true, true, "fade_in_seconds"},
		{"clip.fade.read", "clip.fade.read", RiskDirect, false, false, false, "clip_id:string"},
		{"clip.gain.set", "clip.gain.set", RiskConfirm, true, true, true, "gain_db"},
		{"clip.gain.set_batch", "clip.gain.set_batch", RiskConfirm, true, true, true, "pending_actions"},
		{"clip.gain.read", "clip.gain.read", RiskDirect, false, false, false, "clip_id:string"},
	} {
		spec, ok := catalog.LookupTool(tt.tool)
		if !ok {
			t.Fatalf("%s missing", tt.tool)
		}
		if spec.CommandName != tt.command || spec.RiskLevel != tt.risk || spec.MutatesProject != tt.mutates || spec.SupportsUndo != tt.undo || spec.RequiresConfirmation != tt.confirm || !spec.RefreshAfter && tt.mutates {
			t.Fatalf("%s metadata = %+v", tt.tool, spec)
		}
		line := modelSummaryLine(spec)
		if !strings.Contains(line, tt.argHint) {
			t.Fatalf("%s arg hint missing %q in %q", tt.tool, tt.argHint, line)
		}
	}
}

func TestClipStripSilenceToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	for _, tt := range []struct {
		tool    string
		command string
		risk    RiskLevel
		mutates bool
		undo    bool
		confirm bool
		argHint string
	}{
		{"clip.strip_silence.analyze", "clip.strip_silence.analyze", RiskDirect, false, false, false, "threshold_dbfs"},
		{"clip.strip_silence.suggest", "clip.strip_silence.suggest", RiskDirect, false, false, false, "candidate_thresholds_dbfs"},
		{"clip.strip_silence.apply", "clip.strip_silence.apply", RiskConfirm, true, true, true, "strip_regions"},
		{"clip.strip_silence.apply_batch", "clip.strip_silence.apply_batch", RiskConfirm, true, true, true, "pending_actions"},
	} {
		spec, ok := catalog.LookupTool(tt.tool)
		if !ok {
			t.Fatalf("%s missing", tt.tool)
		}
		if spec.CommandName != tt.command || spec.RiskLevel != tt.risk || spec.MutatesProject != tt.mutates || spec.SupportsUndo != tt.undo || spec.RequiresConfirmation != tt.confirm || !spec.RefreshAfter && tt.mutates {
			t.Fatalf("%s metadata = %+v", tt.tool, spec)
		}
		line := modelSummaryLine(spec)
		if !strings.Contains(line, tt.argHint) {
			t.Fatalf("%s arg hint missing %q in %q", tt.tool, tt.argHint, line)
		}
	}
}

func TestPluginGrabberAliasIsCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	spec, ok := catalog.LookupTool("plugin_create_control_graph_node")
	if !ok {
		t.Fatal("plugin_create_control_graph_node missing")
	}
	if spec.CommandName != "control_add_node" {
		t.Fatalf("command = %q, want control_add_node", spec.CommandName)
	}
	params, ok := catalog.LookupTool("plugin_get_parameters")
	if !ok {
		t.Fatal("plugin_get_parameters missing")
	}
	if params.CommandName != "get_plugin_parameters" {
		t.Fatalf("command = %q, want get_plugin_parameters", params.CommandName)
	}
	search, ok := catalog.LookupTool("plugin.search")
	if !ok {
		t.Fatal("plugin.search missing")
	}
	if search.CommandName != "plugin_search" || search.RequiresConfirmation || search.RiskLevel != RiskDirect {
		t.Fatalf("plugin search metadata = %+v", search)
	}
	semanticSearch, ok := catalog.LookupTool("plugin.semantic_search")
	if !ok {
		t.Fatal("plugin.semantic_search missing")
	}
	if semanticSearch.CommandName != "plugin_semantic_search" || semanticSearch.RequiresConfirmation || semanticSearch.RiskLevel != RiskDirect {
		t.Fatalf("plugin semantic search metadata = %+v", semanticSearch)
	}
	semanticBuild, ok := catalog.LookupTool("plugin.semantic_build_index")
	if !ok {
		t.Fatal("plugin.semantic_build_index missing")
	}
	if semanticBuild.CommandName != "plugin_semantic_build_index" || !semanticBuild.RequiresConfirmation || semanticBuild.RiskLevel != RiskConfirm {
		t.Fatalf("plugin semantic build metadata = %+v", semanticBuild)
	}
	load, ok := catalog.LookupTool("plugin.load_to_rack")
	if !ok {
		t.Fatal("plugin.load_to_rack missing")
	}
	if load.CommandName != "rack_add_node" || !load.RequiresConfirmation || load.RiskLevel != RiskConfirm {
		t.Fatalf("plugin load metadata = %+v", load)
	}
	macro, ok := catalog.LookupTool("rack.add_macro")
	if !ok {
		t.Fatal("rack.add_macro alias missing")
	}
	if macro.CommandName != "control_add_macro" || !macro.RequiresConfirmation || macro.RiskLevel != RiskConfirm {
		t.Fatalf("macro alias metadata = %+v", macro)
	}
	controlMacro, ok := catalog.LookupTool("control.add_macro")
	if !ok {
		t.Fatal("control.add_macro alias missing")
	}
	if controlMacro.CommandName != "control_add_macro" {
		t.Fatalf("control macro command = %q, want control_add_macro", controlMacro.CommandName)
	}
	renameMacro, ok := catalog.LookupTool("control.rename_macro")
	if !ok {
		t.Fatal("control.rename_macro alias missing")
	}
	if renameMacro.CommandName != "control_rename_macro" || renameMacro.RequiresConfirmation || renameMacro.RiskLevel != RiskUndoable {
		t.Fatalf("macro rename metadata = %+v", renameMacro)
	}
	explain, ok := catalog.LookupTool("plugin_grabber.explain_controls")
	if !ok {
		t.Fatal("plugin_grabber.explain_controls missing")
	}
	if explain.CommandName != "plugin_grabber_explain_controls" || explain.RequiresConfirmation || explain.RiskLevel != RiskDirect {
		t.Fatalf("explain controls metadata = %+v", explain)
	}
	for _, retired := range []string{
		"plugin_grabber.get_project_profiles",
		"plugin_grabber.learn_project_profile",
		"plugin_grabber.upsert_project_profile",
		"plugin_grabber.remove_project_profile",
		"plugin_grabber.apply_control",
		"spal.reference_eq_provider.register",
		"vps.verify",
		"vpsforge.generate",
	} {
		if _, ok := catalog.LookupTool(retired); ok {
			t.Fatalf("retired profile tool %q remains cataloged", retired)
		}
	}
	applyEQEdits, ok := catalog.LookupTool("plugin_grabber.apply_eq_edits")
	if !ok {
		t.Fatal("plugin_grabber.apply_eq_edits missing")
	}
	if applyEQEdits.CommandName != "plugin_grabber_apply_eq_edits" || applyEQEdits.RequiresConfirmation ||
		applyEQEdits.RiskLevel != RiskUndoable || !applyEQEdits.SupportsUndo || !applyEQEdits.MutatesProject {
		t.Fatalf("apply EQ edits metadata = %+v", applyEQEdits)
	}
	if hint := argHint("plugin_grabber_apply_eq_edits"); !strings.Contains(hint, "edits:") ||
		!strings.Contains(hint, "operation_ref") {
		t.Fatalf("apply EQ edits argument hint = %q", hint)
	}
}

func TestMidiPatchToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()

	read, ok := catalog.LookupTool("midi.read_clip_notes")
	if !ok {
		t.Fatal("midi.read_clip_notes missing")
	}
	if read.CommandName != "get_midi_clip_notes" || read.RequiresConfirmation || read.RiskLevel != RiskDirect {
		t.Fatalf("read metadata = %+v", read)
	}

	patch, ok := catalog.LookupTool("midi.apply_note_patch")
	if !ok {
		t.Fatal("midi.apply_note_patch missing")
	}
	if patch.CommandName != "apply_midi_note_patch" || !patch.RequiresConfirmation || patch.RiskLevel != RiskConfirm || !patch.SupportsUndo || !patch.RefreshAfter {
		t.Fatalf("patch metadata = %+v", patch)
	}

	for _, alias := range []string{"midi.write_clip_notes", "midi.insert_notes", "midi.delete_notes", "midi.move_notes", "midi.resize_notes", "midi.quantize", "midi.transpose", "midi.set_velocity", "midi.replace_region"} {
		spec, ok := catalog.LookupTool(alias)
		if !ok {
			t.Fatalf("%s missing", alias)
		}
		if spec.CommandName != "apply_midi_note_patch" {
			t.Fatalf("%s command = %q", alias, spec.CommandName)
		}
	}

	for alias, command := range map[string]string{
		"midi.legacy_add_notes":      "add_midi_notes",
		"midi.legacy_add_notes_bulk": "add_midi_notes_bulk",
		"midi.legacy_mutate_notes":   "mutate_midi_notes",
		"midi.legacy_delete_notes":   "delete_midi_notes",
		"midi.delete_notes_legacy":   "delete_midi_notes",
	} {
		spec, ok := catalog.LookupTool(alias)
		if !ok {
			t.Fatalf("%s missing", alias)
		}
		if spec.CommandName != command {
			t.Fatalf("%s command = %q", alias, spec.CommandName)
		}
	}
}

// The argspec must mirror the kernel's fail-closed by-id validation
// (MidiService.cpp: each note requires a non-empty id; region form rejected).
func TestMutateMidiNotesArgspecMatchesKernelByIDSemantics(t *testing.T) {
	catalog := DefaultCatalog()
	spec, ok := catalog.LookupCommand("mutate_midi_notes")
	if !ok {
		t.Fatal("mutate_midi_notes missing")
	}
	hint := argHint(spec.CommandName)
	for _, want := range []string{
		"id:string required non-empty",
		"by-id lookup",
		"note_id accepted as alias key",
		"region form not accepted",
	} {
		if !strings.Contains(hint, want) {
			t.Fatalf("mutate_midi_notes arg hint missing %q in %q", want, hint)
		}
	}
	if strings.Contains(hint, "id|note_id") {
		t.Fatalf("mutate_midi_notes arg hint still implies optional/alias-first id: %q", hint)
	}

	deleteSpec, ok := catalog.LookupCommand("delete_midi_notes")
	if !ok {
		t.Fatal("delete_midi_notes missing")
	}
	if got := argHint(deleteSpec.CommandName); !strings.Contains(got, "note_ids:string[]") {
		t.Fatalf("delete_midi_notes arg hint drifted from note_ids form: %q", got)
	}
}

func TestCoreMutationToolsExposeBindingMetadata(t *testing.T) {
	catalog := DefaultCatalog()
	for _, tt := range []struct {
		tool string
		key  string
		kind string
	}{
		{"track.add", "last_created_track", "track"},
		{"midi.create_clip", "last_created_clip", "clip"},
		{"midi.import_file", "last_created_clip", "clip"},
		{"clip.import_media_to_track", "last_created_clip", "clip"},
		{"project.import_folder_as_stems", "last_created_track", "track"},
		{"project.import_folder_as_stems", "last_created_clip", "clip"},
		{"plugin.load_to_rack", "last_loaded_plugin", "plugin"},
	} {
		spec, ok := catalog.LookupTool(tt.tool)
		if !ok {
			t.Fatalf("%s missing", tt.tool)
		}
		if !hasBinding(spec.ProducedBindings, tt.key, tt.kind) {
			t.Fatalf("%s missing produced binding %s/%s: %+v", tt.tool, tt.key, tt.kind, spec.ProducedBindings)
		}
	}
}

// EDU-SYMBOL-CORE-1 段2：agent-local 只读符号分析命令注册核对
// （catalog spec 行 + argHint 披露 + midi capability pack Tools 三处）。
func TestAnalyzeMidiTransformationsIsCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	analyze, ok := catalog.LookupTool("midi.analyze_transformations")
	if !ok {
		t.Fatal("midi.analyze_transformations missing")
	}
	if analyze.CommandName != "analyze_midi_transformations" || analyze.MutatesProject || analyze.RequiresConfirmation || analyze.RiskLevel != RiskDirect {
		t.Fatalf("analyze metadata = %+v", analyze)
	}
	if analyze.Category != "midi" {
		t.Fatalf("analyze category = %q, want midi", analyze.Category)
	}
	hint := argHint("analyze_midi_transformations")
	for _, want := range []string{"clip_id:string", "range_beats", "transformations", "min_match_notes", "key:"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("analyze arg hint missing %q in %q", want, hint)
		}
	}
	packs := catalog.CapabilityPacks([]string{"midi"})
	if len(packs) != 1 || packs[0].Name != "midi" {
		t.Fatalf("midi capability pack missing: %+v", packs)
	}
	found := false
	for _, tool := range packs[0].Tools {
		if tool == "midi.analyze_transformations" {
			found = true
		}
	}
	if !found {
		t.Fatal("midi.analyze_transformations missing from midi pack Tools")
	}
}

// TestTransportLoopToolsAreCataloged：EDU-ASK-ANCHOR-1（282）循环区参照物
// 注册面——内核现成命令 transport_set_loop/transport_clear_loop 进 agent
// 目录：参数提示与 RiskDirect（传输态不改工程内容）钉住；能力 pack 面零
// 变化（无 transport pack，走全目录/transport 门控披露）。
func TestTransportLoopToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	setLoop, ok := catalog.LookupTool("transport.set_loop")
	if !ok {
		t.Fatal("transport.set_loop missing")
	}
	if setLoop.CommandName != "transport_set_loop" || setLoop.Category != "transport" ||
		setLoop.MutatesProject || setLoop.SupportsUndo || setLoop.RequiresConfirmation || setLoop.RiskLevel != RiskDirect {
		t.Fatalf("transport.set_loop metadata = %+v", setLoop)
	}
	clearLoop, ok := catalog.LookupTool("transport.clear_loop")
	if !ok {
		t.Fatal("transport.clear_loop missing")
	}
	if clearLoop.CommandName != "transport_clear_loop" || clearLoop.Category != "transport" ||
		clearLoop.MutatesProject || clearLoop.SupportsUndo || clearLoop.RequiresConfirmation || clearLoop.RiskLevel != RiskDirect {
		t.Fatalf("transport.clear_loop metadata = %+v", clearLoop)
	}
	if hint := argHint("transport_set_loop"); !strings.Contains(hint, "start_seconds:number") || !strings.Contains(hint, "end_seconds:number") {
		t.Fatalf("transport_set_loop arg hint = %q", hint)
	}
	if hint := argHint("transport_clear_loop"); hint != "no args" {
		t.Fatalf("transport_clear_loop arg hint = %q", hint)
	}
	summary := catalog.ModelSummary()
	for _, want := range []string{
		"transport_set_loop tool=transport.set_loop risk=direct required=- args=start_seconds:number end_seconds:number",
		"transport_clear_loop tool=transport.clear_loop risk=direct required=- args=no args",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("ModelSummary missing %q", want)
		}
	}
}

// KERNEL-TIMESIG-1: the project meter command face — aligned with the
// set_tempo tier (RiskUndoable transport mutation, no confirmation gate,
// refresh after) with a fail-closed integer arg hint (1..64 each; the
// kernel rejects anything else without touching state).
func TestTimeSignatureToolIsCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	spec, ok := catalog.LookupTool("transport.set_time_signature")
	if !ok {
		t.Fatal("transport.set_time_signature missing")
	}
	if spec.CommandName != "set_time_signature" || spec.Category != "transport" ||
		!spec.MutatesProject || !spec.SupportsUndo || spec.RequiresConfirmation ||
		spec.RiskLevel != RiskUndoable || !spec.RefreshAfter {
		t.Fatalf("transport.set_time_signature metadata = %+v", spec)
	}
	// Tier parity with set_tempo (the card's precedent face).
	tempo, ok := catalog.LookupTool("transport.set_tempo")
	if !ok {
		t.Fatal("transport.set_tempo missing")
	}
	if spec.RiskLevel != tempo.RiskLevel || spec.RequiresConfirmation != tempo.RequiresConfirmation || spec.RefreshAfter != tempo.RefreshAfter {
		t.Fatalf("set_time_signature tier diverged from set_tempo: %+v vs %+v", spec, tempo)
	}
	if hint := argHint("set_time_signature"); !strings.Contains(hint, "numerator:int(1..64)") || !strings.Contains(hint, "denominator:int(1..64)") {
		t.Fatalf("set_time_signature arg hint = %q", hint)
	}
	summary := catalog.ModelSummary()
	if !strings.Contains(summary, "set_time_signature tool=transport.set_time_signature risk=undoable") {
		t.Fatal("ModelSummary missing transport.set_time_signature entry")
	}
	if !strings.Contains(summary, "args=numerator:int(1..64) denominator:int(1..64)") {
		t.Fatal("ModelSummary missing set_time_signature arg hint")
	}
}

// 490 AGENT-TIMESIG-TABLE-1: the whole-table meter face — same tier as
// set_time_signature (RiskUndoable transport mutation, no confirmation gate,
// refresh after) with an entries-array arg hint; present in ModelSummary.
func TestTimeSignatureTableToolIsCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	spec, ok := catalog.LookupTool("transport.set_time_signature_table")
	if !ok {
		t.Fatal("transport.set_time_signature_table missing")
	}
	if spec.CommandName != "set_time_signature_table" || spec.Category != "transport" ||
		!spec.MutatesProject || !spec.SupportsUndo || spec.RequiresConfirmation ||
		spec.RiskLevel != RiskUndoable || !spec.RefreshAfter {
		t.Fatalf("transport.set_time_signature_table metadata = %+v", spec)
	}
	// Tier parity with set_time_signature (the card's precedent face).
	sig, ok := catalog.LookupTool("transport.set_time_signature")
	if !ok {
		t.Fatal("transport.set_time_signature missing")
	}
	if spec.RiskLevel != sig.RiskLevel || spec.RequiresConfirmation != sig.RequiresConfirmation ||
		spec.MutatesProject != sig.MutatesProject || spec.SupportsUndo != sig.SupportsUndo ||
		spec.RefreshAfter != sig.RefreshAfter {
		t.Fatalf("set_time_signature_table tier diverged from set_time_signature: %+v vs %+v", spec, sig)
	}
	hint := argHint("set_time_signature_table")
	if !strings.Contains(hint, "entries:") || !strings.Contains(hint, "start_bar") ||
		!strings.Contains(hint, "numerator:int(1..64)") || !strings.Contains(hint, "denominator:int(1..64)") {
		t.Fatalf("set_time_signature_table arg hint = %q", hint)
	}
	summary := catalog.ModelSummary()
	if !strings.Contains(summary, "set_time_signature_table tool=transport.set_time_signature_table risk=undoable") {
		t.Fatal("ModelSummary missing transport.set_time_signature_table entry")
	}
	if !strings.Contains(summary, "args=entries:") {
		t.Fatal("ModelSummary missing set_time_signature_table arg hint")
	}
}

func TestMixTickToolsAreAgentLayerCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	propose, ok := catalog.LookupTool("mix.propose_tick")
	if !ok {
		t.Fatal("mix.propose_tick missing")
	}
	if propose.CommandName != "mix_propose_tick" || propose.MutatesProject || propose.RequiresConfirmation || propose.RiskLevel != RiskDirect {
		t.Fatalf("propose metadata = %+v", propose)
	}

	apply, ok := catalog.LookupTool("mix.apply_tick")
	if !ok {
		t.Fatal("mix.apply_tick missing")
	}
	if apply.CommandName != "mix_apply_tick" || !apply.MutatesProject || !apply.SupportsUndo || apply.RiskLevel != RiskUndoable {
		t.Fatalf("apply metadata = %+v", apply)
	}

	rollback, ok := catalog.LookupTool("mix.rollback_tick")
	if !ok {
		t.Fatal("mix.rollback_tick missing")
	}
	if rollback.CommandName != "mix_rollback_tick" || !rollback.MutatesProject || !rollback.SupportsUndo || rollback.RiskLevel != RiskUndoable {
		t.Fatalf("rollback metadata = %+v", rollback)
	}
}

func TestFreeStateCCBObservationToolsAreReadOnlyAndTyped(t *testing.T) {
	catalog := DefaultCatalog()
	for _, name := range []string{"ccb.observation_catalog", "ccb.observation_request", "ccb_observation_catalog", "ccb_observation_request"} {
		spec, ok := catalog.LookupTool(name)
		if !ok {
			t.Fatalf("%s missing", name)
		}
		if spec.RiskLevel != RiskDirect || spec.MutatesProject || spec.RequiresConfirmation || spec.SupportsUndo || spec.RefreshAfter {
			t.Fatalf("%s metadata = %+v", name, spec)
		}
		if spec.InputSchema == nil || spec.OutputSchema == nil {
			t.Fatalf("%s lacks explicit schemas", name)
		}
	}
	request, _ := catalog.LookupTool("ccb.observation_request")
	properties, _ := request.InputSchema["properties"].(map[string]any)
	if properties["view_ids"] == nil || properties["max_disclosure_bytes"] == nil {
		t.Fatalf("request schema = %+v", request.InputSchema)
	}
}

func TestAgentFoundationToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()
	for _, tt := range []struct {
		tool    string
		command string
		domain  string
		confirm bool
	}{
		{"goal.status", "goal_status", "runtime", false},
		{"workspace.grep", "workspace_grep", "workspace", false},
		{"workspace.apply_edit", "workspace_apply_edit", "workspace", true},
		{"web.search", "web_search", "web", true},
		{"web.fetch", "web_fetch", "web", true},
		{"shell.run", "shell_run", "shell", true},
		{"version.checkpoint", "version_checkpoint", "version", true},
		{"version.node_checkout", "version_node_checkout", "version", true},
		{"version.worktree_checkout", "version_worktree_checkout", "version", true},
		{"agent.rollback_action", "agent_rollback_action", "runtime", true},
	} {
		spec, ok := catalog.LookupTool(tt.tool)
		if !ok {
			t.Fatalf("%s missing", tt.tool)
		}
		if spec.CommandName != tt.command || spec.Domain != tt.domain || spec.RequiresConfirmation != tt.confirm {
			t.Fatalf("%s metadata = %+v", tt.tool, spec)
		}
	}
}

func hasBinding(bindings []BindingSpec, key, kind string) bool {
	for _, binding := range bindings {
		if binding.Key == key && binding.Kind == kind {
			return true
		}
	}
	return false
}

func TestModelSummaryIncludesToolAndArgumentHints(t *testing.T) {
	summary := DefaultCatalog().ModelSummary()
	for _, want := range []string{
		"set_mute tool=track.mute risk=undoable required=track_id args=mute:boolean",
		"rename_track tool=track.rename risk=undoable required=track_id args=name:string",
		"control_rename_macro tool=control.rename_macro risk=undoable required=- args=macro_id:string name:string",
		"delete_track tool=track.delete risk=confirm required=track_id args=track_id:string",
		"add_midi_notes_bulk tool=midi.legacy_add_notes_bulk risk=confirm required=track_id,clip_id args=clip_id:string optional track_id:string time_unit:beats notes:{pitch:number start:number length|duration:number velocity?:number id?:string}[]",
		"delete_midi_notes tool=midi.legacy_delete_notes risk=confirm required=track_id,clip_id args=clip_id:string optional track_id:string note_ids:string[]",
		"apply_midi_note_patch tool=midi.apply_note_patch risk=confirm required=clip_id args=clip_id:string optional track_id:string time_unit:beats operations:object[]",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("ModelSummary missing %q in:\n%s", want, summary)
		}
	}
}

func TestModelSummaryForToolsFiltersCatalog(t *testing.T) {
	summary := DefaultCatalog().ModelSummaryForTools([]string{"track.add", "midi.apply_note_patch"})
	for _, want := range []string{
		"add_track tool=track.add risk=undoable required=- args=optional name:string",
		"apply_midi_note_patch tool=midi.apply_note_patch risk=confirm required=clip_id args=clip_id:string optional track_id:string time_unit:beats operations:object[]",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("ModelSummaryForTools missing %q in:\n%s", want, summary)
		}
	}
	for _, unwanted := range []string{"plugin_search", "version_checkpoint", "delete_track"} {
		if strings.Contains(summary, unwanted) {
			t.Fatalf("ModelSummaryForTools leaked %q in:\n%s", unwanted, summary)
		}
	}
}

func TestModelSummaryForCapabilityPacksIncludesPackGuidance(t *testing.T) {
	summary := DefaultCatalog().ModelSummaryForCapabilityPacks([]string{"track"}, []string{"track.list", "track.add", "goal.status"})
	for _, want := range []string{
		"Capability pack: track",
		"State slices:",
		"Preconditions:",
		"Verification:",
		"add_track tool=track.add risk=undoable required=- args=optional name:string",
		"Shared support tools:",
		"goal_status tool=goal.status",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("Capability pack summary missing %q in:\n%s", want, summary)
		}
	}
	for _, unwanted := range []string{"plugin_search", "apply_midi_note_patch"} {
		if strings.Contains(summary, unwanted) {
			t.Fatalf("Capability pack summary leaked %q in:\n%s", unwanted, summary)
		}
	}
}

func TestStaticBalanceCapabilityPackExposesMOMInsteadOfDirectDAD(t *testing.T) {
	packs := DefaultCatalog().CapabilityPacks([]string{"static_mix_static_balance"})
	if len(packs) != 1 {
		t.Fatalf("static balance capability packs = %+v", packs)
	}
	pack := packs[0]
	for _, tool := range pack.Tools {
		if tool == "project.audio_analysis_status" {
			t.Fatalf("B2 capability pack exposes direct DAD tool: %+v", pack.Tools)
		}
	}
	joined := strings.ToLower(pack.Description + " " + strings.Join(pack.StateSlices, " "))
	if !strings.Contains(joined, "static_level_relationship") || !strings.Contains(joined, "raw dad rows remain behind mom") {
		t.Fatalf("B2 capability pack does not describe the MOM observation boundary: %s", joined)
	}
}

func TestModelSummaryForMediaCapabilityPack(t *testing.T) {
	summary := DefaultCatalog().ModelSummaryForCapabilityPacks([]string{"media"}, []string{
		"artifact.list",
		"media.register_assets",
		"media.index_authorized_folder",
		"project.import_preflight",
		"media.inspect_files",
	})
	for _, want := range []string{
		"Capability pack: media",
		"media_register_assets tool=media.register_assets",
		"media_index_authorized_folder tool=media.index_authorized_folder",
		"project.import_preflight tool=project.import_preflight",
		"media.inspect_files tool=media.inspect_files",
		"clickable preview cards",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("media capability summary missing %q in:\n%s", want, summary)
		}
	}
}

func TestModelSummaryForProjectAudioCapabilityPack(t *testing.T) {
	summary := DefaultCatalog().ModelSummaryForCapabilityPacks([]string{"project_audio"}, []string{
		"project.state",
		"project.get_audio_settings",
		"project.set_audio_settings",
		"project.validate_audio_settings_change",
		"project.import_preflight",
		"media.inspect_files",
	})
	for _, want := range []string{
		"Capability pack: project_audio",
		"not audio-device configuration",
		"project.get_audio_settings tool=project.get_audio_settings",
		"project.set_audio_settings tool=project.set_audio_settings risk=undoable",
		"project.import_preflight tool=project.import_preflight",
		"do not simulate folder import by repeated clip.import_audio",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("project audio capability summary missing %q in:\n%s", want, summary)
		}
	}
}

func TestCommandNameFallbacks(t *testing.T) {
	if got := CommandName(map[string]any{"action": "play"}); got != "play" {
		t.Fatalf("got %q", got)
	}
	if got := CommandName(map[string]any{"command": "stop"}); got != "stop" {
		t.Fatalf("got %q", got)
	}
}

func TestRackSetNodeClipScopeStaysRiskConfirmProposalPath(t *testing.T) {
	// ROUTING_CONSTITUTION 2026-09-30 修订：单 Clip 绑定向 agent 开放为
	// RiskConfirm 确认流提案路径；本用例钉住命令面的确认语义不被静默改动。
	spec, ok := DefaultCatalog().LookupCommand("rack_set_node_clip_scope")
	if !ok {
		t.Fatal("rack_set_node_clip_scope missing")
	}
	if spec.ToolName != "rack.set_node_clip_scope" {
		t.Fatalf("tool = %q, want rack.set_node_clip_scope", spec.ToolName)
	}
	if spec.RiskLevel != RiskConfirm || !spec.RequiresConfirmation {
		t.Fatalf("clip scope binding must stay RiskConfirm-gated: %+v", spec)
	}
	if !spec.MutatesProject {
		t.Fatalf("clip scope binding must be flagged as project-mutating: %+v", spec)
	}
	if !spec.RefreshAfter {
		t.Fatalf("clip scope binding must refresh project state so the rebuilt vertical bar stays visible: %+v", spec)
	}
	summary := DefaultCatalog().ModelSummary()
	if !strings.Contains(summary, "rack_set_node_clip_scope tool=rack.set_node_clip_scope risk=confirm") {
		t.Fatalf("model summary must present clip scope binding as confirm-risk:\n%s", summary)
	}
}

// 495 COMPOSITION-PLAN-BRIDGE-1: the composition plan tool face —
// save mirrors the save_score_draft tier (RiskConfirm; writes a durable
// project asset without touching the kernel project), load/check are
// RiskDirect read-only (verification disclosure only, ruling T8=a). All three
// are agent-local (V2 agent store, zero kernel commands) and must be present
// in the model summary and the arg hints.
func TestCompositionPlanToolsAreCataloged(t *testing.T) {
	catalog := DefaultCatalog()

	save, ok := catalog.LookupTool("composition_plan.save")
	if !ok || save.CommandName != "save_composition_plan" {
		t.Fatalf("composition_plan.save missing or misnamed: %+v", save)
	}
	// Tier parity with save_score_draft (the card's precedent face).
	draftSave, ok := catalog.LookupTool("score_draft.save")
	if !ok {
		t.Fatal("score_draft.save missing (precedent face gone?)")
	}
	if save.RiskLevel != RiskConfirm || !save.RequiresConfirmation {
		t.Fatalf("save_composition_plan tier = %v / confirm=%v, want RiskConfirm mirror of save_score_draft", save.RiskLevel, save.RequiresConfirmation)
	}
	if save.RiskLevel != draftSave.RiskLevel || save.RequiresConfirmation != draftSave.RequiresConfirmation {
		t.Fatalf("save tier diverged from save_score_draft: %+v vs %+v", save, draftSave)
	}
	if save.MutatesProject || save.SupportsUndo || save.RefreshAfter {
		t.Fatalf("save must stay agent-local (mutates=%v undo=%v refresh=%v — draft-save precedent)", save.MutatesProject, save.SupportsUndo, save.RefreshAfter)
	}

	load, ok := catalog.LookupTool("composition_plan.load")
	if !ok || load.CommandName != "load_composition_plan" {
		t.Fatalf("composition_plan.load missing or misnamed: %+v", load)
	}
	check, ok := catalog.LookupTool("score.plan_check")
	if !ok || check.CommandName != "check_composition_plan" {
		t.Fatalf("score.plan_check missing or misnamed: %+v", check)
	}
	for name, spec := range map[string]CommandSpec{"load": load, "check": check} {
		if spec.RiskLevel != RiskDirect || spec.RequiresConfirmation || spec.MutatesProject {
			t.Fatalf("%s must be RiskDirect read-only: %+v", name, spec)
		}
	}

	// Arg hints and model summary carry the tool faces.
	if hint := argHint("save_composition_plan"); !strings.Contains(hint, "brief_seed:string") ||
		!strings.Contains(hint, "revision_note?:string") || !strings.Contains(hint, "interval_compare") {
		t.Fatalf("save_composition_plan arg hint = %q", hint)
	}
	if hint := argHint("load_composition_plan"); !strings.Contains(hint, "revision:number") {
		t.Fatalf("load_composition_plan arg hint = %q", hint)
	}
	if hint := argHint("check_composition_plan"); !strings.Contains(hint, "hook_ids:string[]") ||
		!strings.Contains(hint, "overrides") {
		t.Fatalf("check_composition_plan arg hint = %q", hint)
	}
	summary := catalog.ModelSummary()
	for _, want := range []string{
		"save_composition_plan tool=composition_plan.save risk=confirm",
		"load_composition_plan tool=composition_plan.load risk=direct",
		"check_composition_plan tool=score.plan_check risk=direct",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("ModelSummary missing %q", want)
		}
	}
}
