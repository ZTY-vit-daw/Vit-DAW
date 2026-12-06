package tools

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"vit-daw-agent/internal/queryengine"
)

type RiskLevel string

const (
	RiskDirect   RiskLevel = "direct"
	RiskUndoable RiskLevel = "undoable"
	RiskConfirm  RiskLevel = "confirm"
)

type BindingSpec struct {
	Key        string   `json:"key,omitempty"`
	Kind       string   `json:"kind,omitempty"`
	Arg        string   `json:"arg,omitempty"`
	ResultKeys []string `json:"result_keys,omitempty"`
}

type CommandSpec struct {
	CommandName          string         `json:"command_name"`
	ToolName             string         `json:"tool_name"`
	Namespace            string         `json:"namespace"`
	Domain               string         `json:"domain"`
	Category             string         `json:"category"`
	Description          string         `json:"description"`
	InputSchema          map[string]any `json:"input_schema,omitempty"`
	OutputSchema         map[string]any `json:"output_schema,omitempty"`
	RiskLevel            RiskLevel      `json:"risk_level"`
	MutatesProject       bool           `json:"mutates_project"`
	SupportsUndo         bool           `json:"supports_undo"`
	RequiresConfirmation bool           `json:"requires_confirmation"`
	RequiredTargetIDs    []string       `json:"required_target_ids,omitempty"`
	ProducedBindings     []BindingSpec  `json:"produced_bindings,omitempty"`
	ConsumedBindings     []BindingSpec  `json:"consumed_bindings,omitempty"`
	RefreshAfter         bool           `json:"refresh_after"`
	Implemented          bool           `json:"implemented"`
}

type Tool struct {
	Name                 string         `json:"name"`
	Namespace            string         `json:"namespace"`
	Domain               string         `json:"domain"`
	Category             string         `json:"category"`
	Description          string         `json:"description"`
	InputSchema          map[string]any `json:"input_schema,omitempty"`
	OutputSchema         map[string]any `json:"output_schema,omitempty"`
	RiskLevel            RiskLevel      `json:"risk_level"`
	MutatesProject       bool           `json:"mutates_project"`
	SupportsUndo         bool           `json:"supports_undo"`
	RequiresConfirmation bool           `json:"requires_confirmation"`
	RequiredTargetIDs    []string       `json:"required_target_ids,omitempty"`
	ProducedBindings     []BindingSpec  `json:"produced_bindings,omitempty"`
	ConsumedBindings     []BindingSpec  `json:"consumed_bindings,omitempty"`
	KernelCommand        string         `json:"kernel_command"`
	RefreshAfter         bool           `json:"refresh_after"`
	Implemented          bool           `json:"implemented"`
}

type Catalog struct {
	commands map[string]CommandSpec
	tools    map[string]CommandSpec
}

func DefaultCatalog() *Catalog {
	c := NewCatalog()
	for _, spec := range defaultSpecs() {
		c.Add(spec)
	}
	c.AddAlias("plugin_get_parameters", "get_plugin_parameters")
	c.AddAlias("plugin_set_parameter", "set_plugin_param")
	c.AddAlias("automation_get_curve", "automation.get_curve")
	c.AddAlias("automation_set_points", "automation.set_points")
	c.AddAlias("automation_clear_region", "automation.clear_region")
	c.AddAlias("plugin_explain_controls", "plugin_grabber_explain_controls")
	c.AddAlias("plugin.explain_controls", "plugin_grabber_explain_controls")
	c.AddAlias("plugin_grabber_explain_controls", "plugin_grabber_explain_controls")
	c.AddAlias("plugin_grabber_inspect_compressor", "plugin_grabber_inspect_compressor")
	c.AddAlias("plugin_grabber_apply_compressor_controls", "plugin_grabber_apply_compressor_controls")
	c.AddAlias("plugin_grabber_inspect_limiter", "plugin_grabber_inspect_limiter")
	c.AddAlias("plugin_grabber_inspect_de_esser", "plugin_grabber_inspect_de_esser")
	c.AddAlias("plugin_grabber_apply_de_esser_controls", "plugin_grabber_apply_de_esser_controls")
	c.AddAlias("plugin_grabber_inspect_spectral_dynamics", "plugin_grabber_inspect_spectral_dynamics")
	c.AddAlias("plugin_grabber_apply_limiter_controls", "plugin_grabber_apply_limiter_controls")
	c.AddAlias("plugin_grabber_inspect_gate_expander", "plugin_grabber_inspect_gate_expander")
	c.AddAlias("plugin_grabber_apply_gate_expander_controls", "plugin_grabber_apply_gate_expander_controls")
	c.AddAlias("plugin_grabber_inspect_transient_shaper", "plugin_grabber_inspect_transient_shaper")
	c.AddAlias("plugin_grabber_apply_transient_shaper_controls", "plugin_grabber_apply_transient_shaper_controls")
	c.AddAlias("plugin_grabber_inspect_multiband", "plugin_grabber_inspect_multiband")
	c.AddAlias("plugin_grabber_apply_multiband_controls", "plugin_grabber_apply_multiband_controls")
	c.AddAlias("plugin_grabber_inspect_reverb", "plugin_grabber_inspect_reverb")
	c.AddAlias("plugin_grabber_apply_reverb_controls", "plugin_grabber_apply_reverb_controls")
	c.AddAlias("plugin_grabber_inspect_delay", "plugin_grabber_inspect_delay")
	c.AddAlias("plugin_grabber_apply_delay_controls", "plugin_grabber_apply_delay_controls")
	c.AddAlias("plugin.list", "plugin_list_available")
	c.AddAlias("plugin.find", "plugin_search")
	c.AddAlias("plugin.load_to_rack", "rack_add_node")
	c.AddAlias("plugin.semantic.build_index", "plugin_semantic_build_index")
	c.AddAlias("plugin.semantic.search", "plugin_semantic_search")
	c.AddAlias("plugin.semantic.get", "plugin_semantic_get")
	c.AddAlias("mix.observe", "mix_observe")
	c.AddAlias("mix.read", "mix_read")
	c.AddAlias("mix.derive", "mix_derive")
	c.AddAlias("mix.report", "mix_report")
	c.AddAlias("ccb_observation_catalog", "ccb_observation_catalog")
	c.AddAlias("ccb_observation_request", "ccb_observation_request")
	c.AddAlias("control.add_macro", "control_add_macro")
	c.AddAlias("rack.add_macro", "control_add_macro")
	c.AddAlias("macro.create", "control_add_macro")
	c.AddAlias("control.rename_macro", "control_rename_macro")
	c.AddAlias("macro.rename", "control_rename_macro")
	c.AddAlias("artifact.list", "artifact_list")
	c.AddAlias("artifact.read", "artifact_read")
	c.AddAlias("artifact.extract", "artifact_extract")
	c.AddAlias("media.register_assets", "media_register_assets")
	c.AddAlias("media.index_authorized_folder", "media_index_authorized_folder")
	c.AddAlias("artifact.register_files", "media_register_assets")
	c.AddAlias("artifact.index_media", "media_index_authorized_folder")
	c.AddAlias("track.folder.create", "folder_track.create")
	c.AddAlias("track.create_folder", "folder_track.create")
	c.AddAlias("track.folder.set_routing_bus", "folder_track.set_routing_bus_enabled")
	c.AddAlias("track.folder.set_routing_bus_enabled", "folder_track.set_routing_bus_enabled")
	c.AddAlias("track_group.list", "track.group.list")
	c.AddAlias("track_group.create", "track.group.create")
	c.AddAlias("track_group.update", "track.group.update")
	c.AddAlias("track_group.set_members", "track.group.set_members")
	c.AddAlias("track_group.delete", "track.group.delete")
	c.AddAlias("track_group.apply_control", "track.group.apply_control")
	c.AddAlias("track_send_connect", "track.send.connect")
	c.AddAlias("track_send_set_amount", "track.send.set_amount")
	c.AddAlias("track_send_disconnect", "track.send.disconnect")
	c.AddAlias("track_send_list", "track.send.list")
	c.AddAlias("track_send_set_fx_role", "track.send.set_fx_role")
	c.AddAlias("project.track_organization.apply", "project.apply_track_organization")
	c.AddAlias("browser.fetch", "browser_fetch")
	c.AddAlias("browser.search", "browser_search")
	c.AddAlias("midi.read_clip_notes", "get_midi_clip_notes")
	c.AddAlias("midi.import_file", "import_midi_to_track")
	c.AddAlias("midi.write_clip_notes", "apply_midi_note_patch")
	c.AddAlias("midi.apply_note_patch", "apply_midi_note_patch")
	c.AddAlias("midi.insert_notes", "apply_midi_note_patch")
	c.AddAlias("midi.delete_notes", "apply_midi_note_patch")
	c.AddAlias("midi.move_notes", "apply_midi_note_patch")
	c.AddAlias("midi.resize_notes", "apply_midi_note_patch")
	c.AddAlias("midi.quantize", "apply_midi_note_patch")
	c.AddAlias("midi.transpose", "apply_midi_note_patch")
	c.AddAlias("midi.set_velocity", "apply_midi_note_patch")
	c.AddAlias("midi.replace_region", "apply_midi_note_patch")
	c.AddAlias("midi.add_notes", "add_midi_notes")
	c.AddAlias("midi.add_notes_bulk", "add_midi_notes_bulk")
	c.AddAlias("midi.mutate_notes", "mutate_midi_notes")
	c.AddAlias("midi.delete_notes_legacy", "delete_midi_notes")
	return c
}

func NewCatalog() *Catalog {
	return &Catalog{
		commands: map[string]CommandSpec{},
		tools:    map[string]CommandSpec{},
	}
}

func (c *Catalog) Add(spec CommandSpec) {
	if c == nil {
		return
	}
	spec.CommandName = strings.TrimSpace(spec.CommandName)
	spec.ToolName = strings.TrimSpace(spec.ToolName)
	spec.Namespace = strings.TrimSpace(spec.Namespace)
	if spec.CommandName == "" {
		return
	}
	if spec.ToolName == "" {
		spec.ToolName = "daw." + spec.CommandName
	}
	if spec.Namespace == "" {
		spec.Namespace = namespaceOf(spec.ToolName)
	}
	if spec.Domain == "" {
		spec.Domain = domainOf(spec.ToolName, spec.Category)
	}
	if spec.InputSchema == nil {
		spec.InputSchema = commandInputSchema(spec.CommandName)
	}
	if spec.OutputSchema == nil {
		spec.OutputSchema = basicOutputSchema()
	}
	spec.Implemented = true
	c.commands[spec.CommandName] = spec
	c.tools[spec.ToolName] = spec
}

func (c *Catalog) AddAlias(toolName, commandName string) {
	if c == nil {
		return
	}
	spec, ok := c.LookupCommand(commandName)
	if !ok {
		return
	}
	spec.ToolName = strings.TrimSpace(toolName)
	spec.Namespace = namespaceOf(spec.ToolName)
	c.tools[spec.ToolName] = spec
}

func (c *Catalog) LookupCommand(name string) (CommandSpec, bool) {
	if c == nil {
		return CommandSpec{}, false
	}
	spec, ok := c.commands[strings.TrimSpace(name)]
	return spec, ok
}

func (c *Catalog) LookupTool(name string) (CommandSpec, bool) {
	if c == nil {
		return CommandSpec{}, false
	}
	spec, ok := c.tools[strings.TrimSpace(name)]
	return spec, ok
}

func (c *Catalog) Commands() []CommandSpec {
	if c == nil {
		return nil
	}
	out := make([]CommandSpec, 0, len(c.commands))
	for _, spec := range c.commands {
		out = append(out, spec)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CommandName < out[j].CommandName
	})
	return out
}

func (c *Catalog) Tools() []Tool {
	if c == nil {
		return nil
	}
	out := make([]Tool, 0, len(c.tools))
	for _, spec := range c.tools {
		// PLUGIN-CONTROL-EVAL-SEAM2-1 S5: seam open trims the plugin_grabber
		// typed-adapter family from the model tool list (AllowedTools derives
		// from this face); closed returns every tool byte-for-byte.
		if pluginControlEvalSeamTrimsCatalogSpec(spec) {
			continue
		}
		out = append(out, Tool{
			Name:                 spec.ToolName,
			Namespace:            spec.Namespace,
			Domain:               spec.Domain,
			Category:             spec.Category,
			Description:          spec.Description,
			InputSchema:          spec.InputSchema,
			OutputSchema:         spec.OutputSchema,
			RiskLevel:            spec.RiskLevel,
			MutatesProject:       spec.MutatesProject,
			SupportsUndo:         spec.SupportsUndo,
			RequiresConfirmation: spec.RequiresConfirmation,
			RequiredTargetIDs:    append([]string(nil), spec.RequiredTargetIDs...),
			ProducedBindings:     append([]BindingSpec(nil), spec.ProducedBindings...),
			ConsumedBindings:     append([]BindingSpec(nil), spec.ConsumedBindings...),
			KernelCommand:        spec.CommandName,
			RefreshAfter:         spec.RefreshAfter,
			Implemented:          spec.Implemented,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

func (c *Catalog) DirectCommandNames() []string {
	if c == nil {
		return nil
	}
	var names []string
	for _, spec := range c.commands {
		if !spec.RequiresConfirmation {
			names = append(names, spec.CommandName)
		}
	}
	sort.Strings(names)
	return names
}

func (c *Catalog) ModelSummary() string {
	if c == nil {
		return ""
	}
	var parts []string
	for _, spec := range c.Commands() {
		// PLUGIN-CONTROL-EVAL-SEAM2-1 S5: seam open trims plugin_grabber
		// summary lines from the model catalog text.
		if pluginControlEvalSeamTrimsCatalogSpec(spec) {
			continue
		}
		parts = append(parts, modelSummaryLine(spec))
	}
	return strings.Join(parts, "\n")
}

func (c *Catalog) ModelSummaryForTools(toolNames []string) string {
	if c == nil {
		return ""
	}
	seen := map[string]bool{}
	var specs []CommandSpec
	for _, name := range toolNames {
		name = strings.TrimSpace(name)
		if name == "" || name == "daw.invoke" {
			continue
		}
		spec, ok := c.LookupTool(name)
		if !ok {
			if byCommand, commandOK := c.LookupCommand(name); commandOK {
				spec = byCommand
				ok = true
			}
		}
		if !ok {
			continue
		}
		key := spec.CommandName + "\x00" + spec.ToolName
		if seen[key] {
			continue
		}
		seen[key] = true
		// PLUGIN-CONTROL-EVAL-SEAM2-1 S5: seam open trims plugin_grabber
		// summary lines from the capability-pack catalog text even when a
		// static pack list still names the tool.
		if pluginControlEvalSeamTrimsCatalogSpec(spec) {
			continue
		}
		specs = append(specs, spec)
	}
	sort.Slice(specs, func(i, j int) bool {
		if specs[i].CommandName == specs[j].CommandName {
			return specs[i].ToolName < specs[j].ToolName
		}
		return specs[i].CommandName < specs[j].CommandName
	})
	parts := make([]string, 0, len(specs))
	for _, spec := range specs {
		parts = append(parts, modelSummaryLine(spec))
	}
	return strings.Join(parts, "\n")
}

func modelSummaryLine(spec CommandSpec) string {
	required := "-"
	if len(spec.RequiredTargetIDs) > 0 {
		required = strings.Join(spec.RequiredTargetIDs, ",")
	}
	return fmt.Sprintf("%s tool=%s risk=%s required=%s args=%s", spec.CommandName, spec.ToolName, modelRisk(spec), required, argHint(spec.CommandName))
}

func modelRisk(spec CommandSpec) string {
	if spec.RequiresConfirmation || spec.RiskLevel == RiskConfirm {
		return "confirm"
	}
	if spec.RiskLevel == RiskUndoable {
		return "undoable"
	}
	return "direct"
}

func argHint(commandName string) string {
	switch commandName {
	case "rename_track":
		return "name:string"
	case "control_rename_macro":
		return "macro_id:string name:string"
	case "set_mute":
		return "mute:boolean"
	case "set_solo":
		return "solo:boolean"
	case "arm_track":
		return "is_armed:boolean"
	case "add_track", "add_audio_track":
		return "optional name:string"
	case "delete_track":
		return "track_id:string"
	case "set_tempo":
		return "bpm:number"
	case "set_time_signature":
		return "numerator:int(1..64) denominator:int(1..64)"
	case "set_time_signature_table":
		return "entries:[{start_bar:int(>=1 strictly increasing first=1) numerator:int(1..64) denominator:int(1..64)}] non-empty"
	case "set_project_key":
		return "root:note_name(string A-G with optional #)|midi_pitch(int 0..127) scale:one_of[major,minor,ionian,dorian,phrygian,lydian,mixolydian,aeolian,locrian,melodicMinor,harmonicMinor] XOR clear:boolean"
	case "set_project_style_note":
		return "text:string(max 500 chars) XOR clear:boolean"
	case "seek":
		return "time:number_seconds"
	case "transport_set_loop":
		return "start_seconds:number end_seconds:number"
	case "transport_clear_loop":
		return "no args"
	case "set_click":
		return "enabled:boolean"
	case "route_wave_input_to_track":
		return "track_id:string device_id:string"
	case "mix_request_observation", "mix_observe":
		return "mix_session_id:string target_ref:{kind,id,label} optional round:number goal_text:string duration_seconds:number"
	case "mix_read":
		return "observation_id:string OR mix_session_id:string keys:string[] optional range_sec:[start,end] detail:string max_items:number"
	case "mix_derive":
		return "observation_id:string OR mix_session_id:string type:string optional focus/a/b:object dimensions:string[] max_items:number"
	case "mix_report":
		return "optional project_uuid:string mix_intent:object final_measurements:object"
	case "ref_query":
		return "kinds:string[] OR scope_kind:string OR scope_values:string[] OR scope_value_prefix:string OR time_window:object OR payload_conditions:{field:string op:string value?:number str?:string set?:string[]}[] (至少一段谓词) optional sort:{field:string dir?:asc|desc}[] limit:number(1..500) cursor:string expand:none|handle|summary expand_max_bytes:number"
	case "ref_diff":
		return "base_revision:string XOR base_observation_id:string optional head:latest depth:identity|content kinds:string[] scope_kind:string scope_values:string[] scope_value_prefix:string time_window:object"
	case "mix_propose_tick":
		return "operation:track_gain_adjust track_id:string optional delta_db:number observation_id:string evidence:object"
	case "mix_apply_tick":
		return "tick_id:string confirmation:boolean"
	case "mix_apply_static_balance_batch":
		return "actions:[{track_id:string target_db:number before_db:number delta_db:number}] observation_id:string candidate_plan_id:string"
	case "mix_apply_pan_layout_batch":
		return "actions:[{track_id:string target_pan:number before_pan:number delta_pan:number}] observation_id:string candidate_plan_id:string style_hash:string"
	case "mix_rollback_tick":
		return "optional tick_id:string"
	case "artifact_list":
		return "optional conversation_id:string limit:number"
	case "artifact_read", "artifact_extract":
		return "artifact_id:string OR file_path:string optional max_text_runes:number"
	case "media_register_assets":
		return "file_paths:string[] OR file_path:string optional media_kind:string title:string limit:number"
	case "media_index_authorized_folder":
		return "asset_location:string optional media_kinds:string[] recursive:boolean limit:number"
	case "project.get_audio_settings":
		return "no args"
	case "project.set_audio_settings":
		return "audio_settings:{sample_rate_hz?:number record_bit_depth?:number record_file_type?:string pcm_format?:string import_sample_rate_policy?:string import_bit_depth_policy?:string media_copy_policy?:string channel_import_policy?:string render_default_*?:... dither_policy?:string}"
	case "project.validate_audio_settings_change":
		return "audio_settings:{sample_rate_hz?:number record_bit_depth?:number ...}"
	case "project.import_preflight":
		return "folder_path:string OR file_paths:string[] optional recursive:boolean intended_mode:stems_folder start_time_seconds:number target_policy:create_tracks audio_settings_snapshot:object"
	case "project.import_folder_as_stems", "project.import_audio_files":
		return "folder_path:string OR file_paths:string[] optional recursive:boolean start_time_seconds:number target_policy:create_tracks confirmed:boolean skip_unreadable:boolean defer_audio_analysis:boolean start_audio_analysis:boolean command_timeout_ms:number"
	case "project.audio_analysis_start":
		return "optional analysis_job_id:string interval_ms:number max_submit_clips:number max_submit_feature_jobs:number retry_missing:boolean rebuild_from_project:boolean"
	case "project.audio_analysis_status", "project.audio_analysis_cancel":
		return "optional analysis_job_id:string ensure_ready:boolean timeout_ms:number poll_interval_ms:number"
	case "project.markers.list":
		return "no args"
	case "project.markers.upsert":
		return "name:string start_seconds:number optional end_seconds:number color:string"
	case "project.markers.apply_section_markers":
		return "sections:[{name|label:string start_seconds:number end_seconds:number confidence?:string}] optional replace_existing:boolean source:string"
	case "project.markers.rename":
		return "marker_id:string name:string"
	case "project.markers.delete":
		return "marker_id:string"
	case "folder_track.create":
		return "folder_name:string optional parent_track_id:string preceding_track_id:string routing_bus_enabled:boolean"
	case "track.move_to_folder":
		return "track_id:string folder_track_id:string optional preceding_track_id:string"
	case "folder_track.set_routing_bus_enabled":
		return "folder_track_id:string routing_bus_enabled:boolean optional force_clear_plugins:boolean"
	case "project.apply_track_organization":
		return "groups:[{folder_name/proposed_folder:string track_ids:string[] OR assignments:[{track_id:string}] optional routing_bus_enabled:boolean}]"
	case "track.group.list":
		return "no args"
	case "track.group.create":
		return "name:string track_ids:string[] optional color:string origin:string linked_controls:{volume?:boolean pan?:boolean mute?:boolean solo?:boolean}"
	case "track.group.update":
		return "group_id:string optional name:string color:string enabled:boolean suspended:boolean linked_controls:object track_ids:string[]"
	case "track.group.set_members":
		return "group_id:string track_ids:string[]"
	case "track.group.delete":
		return "group_id:string"
	case "track.group.apply_control":
		return "group_id:string OR track_ids:string[] create_group_if_missing:bool control:volume mode:absolute|relative db:number OR delta_db:number"
	case "media.inspect_files":
		return "file_paths:string[] OR folder_path:string optional recursive:boolean media_kinds:string[] audio_settings_snapshot:object"
	case "browser_fetch":
		return "url:string optional max_bytes:number timeout_ms:number"
	case "browser_search":
		return "query:string optional max_results:number"
	case "genapi_generate":
		// abc = ABC dialect score (dual voices + in-bar quoted chords + %
		// section comments) — the yue_local dialect's primary input face.
		return "provider_id:string optional prompt:string lyrics:string style_tags:string abc:string duration_seconds:number tempo_bpm:number musical_key:string title:string instrumental:boolean count:number track_id:string take_stack_id:string start_time:number scene:string"
	case "genapi_providers":
		return "no args"
	case "import_audio", "import_media_to_track":
		return "track_id:string file_path:string optional start_time:number asset_query:string"
	case "move_clip":
		return "clip_id:string source_track_id:string target_track_id:string new_start:number_seconds"
	case "resize_clip":
		return "clip_id:string optional track_id:string new_length:number_seconds"
	case "split_clip":
		return "clip_id:string optional track_id:string split_time:number_seconds"
	case "clone_clip":
		return "source_clip_id:string target_track_id:string time_unit:string new_start:number"
	case "remove_clips":
		return "clip_ids:string[]"
	case "clip.fade.set":
		return "clip_id:string optional fade_in_seconds:number fade_out_seconds:number fade_in_curve:string fade_out_curve:string auto_crossfade:boolean"
	case "clip.fade.read":
		return "clip_id:string"
	case "clip.gain.set":
		return "clip_id:string gain_db:number"
	case "clip.gain.set_batch":
		return "pending_actions:[{args:{clip_id:string gain_db:number track_id?:string}}]"
	case "clip.gain.read":
		return "clip_id:string"
	case "clip.strip_silence.analyze":
		return "clip_id:string optional track_id:string ranges:[{clip_id:string track_id:string start_seconds:number end_seconds:number}] threshold_dbfs:number min_silence_ms:number clip_start_pad_ms:number clip_end_pad_ms:number scope:string"
	case "clip.strip_silence.suggest":
		return "optional clip_id:string track_id:string scope:selected_clip|selected_ranges|all_project ranges:[{clip_id:string track_id:string start_seconds:number end_seconds:number}] candidate_thresholds_dbfs:number[] min_silence_ms:number clip_start_pad_ms:number clip_end_pad_ms:number"
	case "clip.strip_silence.apply":
		return "clip_id:string optional track_id:string analysis_id:string strip_regions:[{clip_id:string track_id:string start_seconds:number end_seconds:number}] allow_remove_entire_clip:boolean"
	case "clip.strip_silence.apply_batch":
		return "pending_actions:[{args:{clip_id:string track_id:string analysis_id:string strip_regions:[{start_seconds:number end_seconds:number}]}}] allow_remove_entire_clip:boolean"
	case "select_clip":
		return "clip_id:string optional track_id:string clip_name:string clip_index:number"
	case "get_plugin_parameters":
		return "track_id:string plugin_id:string optional include_parameters:boolean offset:number limit:number"
	case "open_plugin_ui", "show_plugin_editor":
		return "track_id:string plugin_id:string"
	case "plugin_list_available":
		return "optional format:string limit:number"
	case "plugin_search":
		return "query:string optional format:string limit:number"
	case "plugin_semantic_build_index":
		return "optional limit:number force:boolean"
	case "plugin_semantic_search":
		return "query:string optional type:string manufacturer:string format:string limit:number"
	case "plugin_semantic_get":
		return "id:string OR query:string"
	case "scan_plugins":
		return "optional paths:string[] path:string use_default_paths:boolean"
	case "rack_add_node":
		return "track_id:string plugin_path?:string plugin_identifier?:string (plugin_path or plugin_identifier required) optional x:number y:number zone_id:string"
	case "set_plugin_param":
		return "track_id:string plugin_id:string param_id:string value:number"
	case "plugin_grabber_explain_controls":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_inspect_compressor":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_apply_compressor_controls":
		return "track_id:string plugin_id:string atomic?:true exactly_one_of(controls:{control_ref:string exactly_one_of(value_db:number|ratio:number|value_ms:number|percent:number|display_value:number|enum_label:string)}[]|restore_ref:string)"
	case "plugin_grabber_inspect_limiter":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_inspect_de_esser":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_apply_de_esser_controls":
		return "track_id:string plugin_id:string atomic?:true exactly_one_of(controls:{control_ref:string exactly_one_of(value_db:number|value_ms:number|frequency_hz:number|percent:number|display_value:number|enum_label:string)}[]|restore_ref:string)"
	case "plugin_grabber_inspect_spectral_dynamics":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_apply_limiter_controls":
		return "track_id:string plugin_id:string atomic?:true exactly_one_of(controls:{control_ref:string exactly_one_of(value_db:number|value_ms:number|percent:number|display_value:number|enum_label:string)}[]|restore_ref:string)"
	case "plugin_grabber_inspect_gate_expander":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_apply_gate_expander_controls":
		return "track_id:string plugin_id:string atomic?:true exactly_one_of(controls:{control_ref:string exactly_one_of(value_db:number|ratio:number|value_ms:number|frequency_hz:number|percent:number|display_value:number|enum_label:string)}[]|restore_ref:string)"
	case "plugin_grabber_inspect_transient_shaper":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_apply_transient_shaper_controls":
		return "track_id:string plugin_id:string atomic?:true exactly_one_of(controls:{control_ref:string exactly_one_of(value_db:number|value_ms:number|frequency_hz:number|percent:number|display_value:number|enum_label:string)}[]|restore_ref:string)"
	case "plugin_grabber_inspect_multiband":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_apply_multiband_controls":
		return "track_id:string plugin_id:string atomic?:true exactly_one_of(controls:{control_ref:string exactly_one_of(value_hz:number|value_db:number|ratio:number|value_ms:number|percent:number|display_value:number|enum_label:string)}[]|restore_ref:string)"
	case "plugin_grabber_inspect_reverb":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_apply_reverb_controls":
		return "track_id:string plugin_id:string atomic?:true exactly_one_of(controls:{control_ref:string exactly_one_of(value_s:number|value_ms:number|percent:number|display_value:number|enum_label:string)}[]|restore_ref:string)"
	case "plugin_grabber_inspect_delay":
		return "track_id:string plugin_id:string optional intent:string"
	case "plugin_grabber_apply_delay_controls":
		return "track_id:string plugin_id:string atomic?:true exactly_one_of(controls:{control_ref:string exactly_one_of(value_ms:number|value_s:number|percent:number|display_value:number|enum_label:string)}[]|restore_ref:string)"
	case "plugin_grabber_apply_eq_edits":
		return "track_id:string plugin_id:string atomic?:true edits:{action:upsert|modify|disable|remove|undo shape?:bell|low_shelf|high_shelf|low_cut|high_cut frequency_hz?:number gain_db?:number q?:number slope_db_per_oct?:number control_ref?:string operation_ref?:string}[]"
	case "plugin_grabber_set_eq_point":
		return "track_id:string plugin_id:string freq_hz:number gain_db?:number q?:number shape?:bell|low_shelf|high_shelf|low_cut|high_cut slope_db_per_oct?:number"
	case "import_midi_to_track":
		return "track_id:string file_path:string optional start_time_beats:number mode:merge_tracks"
	case "get_midi_clip_notes", "get_midi_clip_data":
		return "clip_id:string optional track_id:string"
	case "analyze_midi_transformations":
		return "clip_id:string optional track_id:string range_beats:[start,end] transformations:repeat|sequence|inversion|retrograde[] min_match_notes:number(>=2, 0=default 3) key:{tonic:0-11 pitch class, mode:\"major\"|omitted}"
	case "add_midi_notes", "add_midi_notes_bulk":
		return "clip_id:string optional track_id:string time_unit:beats notes:{pitch:number start:number length|duration:number velocity?:number id?:string}[]"
	case "mutate_midi_notes":
		// Kernel fail-closed (MidiService.cpp): each note requires a non-empty id
		// (key "id" or "note_id"); a start/length region form is rejected.
		return "clip_id:string optional track_id:string time_unit:beats notes:{id:string required non-empty (by-id lookup; note_id accepted as alias key; region form not accepted) optional pitch/start/length|duration/velocity}[]"
	case "delete_midi_notes":
		return "clip_id:string optional track_id:string note_ids:string[]"
	case "apply_midi_note_patch":
		return "clip_id:string optional track_id:string time_unit:beats operations:object[]"
	case "list_score_drafts":
		return "-"
	case "save_score_draft":
		return "display_name:string time_signature:{numerator:number denominator:4}|string(\"n/d\") tempo_bpm:number(>0) container_length_beats:number(>=0 explicit) notes?:{pitch:0-127 start_beats:number(>=0) length_beats:number(>0) velocity?:1-127}[] asset_id?:string(create when absent, edit-in-place when present) source_note?:string"
	case "load_score_draft":
		return "asset_id:string"
	case "delete_score_draft":
		return "asset_id:string"
	case "promote_score_draft":
		return "asset_id:string target_track_id:string|target_track_name:string (explicit; no autofill) optional start_beats:number(>=0, default 0)"
	case "save_composition_plan":
		return "brief_seed:string goal:{decision:string rationale?:string} palette:{decision:string rationale?:string material_refs?:{draft_asset_id?:string note?:string}[]} form_hypothesis:{decision:string rationale?:string} rules:{rule_id:string text:string rationale?:string check:none|hook|manual_ear hook_ids?:string[]}[] open_questions?:{question_id:string text:string}[] assumptions?:{text:string}[] first_move?:{text:string sketch_ref?:string} hooks?:{hook_id:string kind:interval_compare|transformation_present|property_window|structure_shape claim:string target:{scope:draft|clip|track draft_asset_id?|clip_id?|track_ref? range_beats?:[start,end)|range_bars?:[first,last]} reference?:target judge?:note_sequence_match|pitch_set_match|rhythm_match property?:string params?:object binds_rule?:string}[] sketch_refs?:{draft_asset_id:string note?:string promoted?:{track_ref:string clip_id?:string start_beats:number recorded_at_revision:number}[]}[] revision_note?:string (required when revising with substantive hook changes) append_decisions?:{kind:plan_edit|music_edit|question_resolved|rejected_attempt|audition_feedback summary:string why?:string trigger?:string evidence_refs?:string[]}[] (append-only decision log; no revision/at — store-authored; append-only saves keep the revision number)"
	case "load_composition_plan":
		return "optional revision:number (historical snapshot read; absent = current document + tri-state reopen pass)"
	case "check_composition_plan":
		return "optional hook_ids:string[] overrides?:{hook_id:string target?:target reference?:target}[] (temporary addressing overrides, never persisted)"
	case "export_midi":
		return "file_path:string track_ids?:string[] (default: all MIDI tracks) ppq?:number(1-32767, default 480)"
	case "preset_list":
		return "optional query:string class:string category:string keyword:string limit:number"
	case "preset_load":
		return "track_id:string preset_path:string optional plugin_id:string"
	case "preset_current":
		return "track_id:string optional plugin_id:string"
	default:
		return "-"
	}
}

func CommandName(cmd map[string]any) string {
	for _, key := range []string{"cmd", "action", "command"} {
		if v, ok := cmd[key]; ok {
			name := strings.TrimSpace(fmt.Sprint(v))
			if name != "" {
				return name
			}
		}
	}
	return ""
}

func BuildCommand(commandName string, args map[string]any) map[string]any {
	out := cloneMap(args)
	out["cmd"] = strings.TrimSpace(commandName)
	return out
}

func CloneCommand(in map[string]any) map[string]any {
	return cloneMap(in)
}

func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in)+1)
	for k, v := range in {
		out[k] = v
	}
	return out
}

func namespaceOf(toolName string) string {
	if idx := strings.Index(toolName, "."); idx > 0 {
		return toolName[:idx]
	}
	return "daw"
}

func domainOf(toolName, category string) string {
	ns := namespaceOf(toolName)
	switch ns {
	case "workspace":
		return "workspace"
	case "logs":
		return "workspace"
	case "web":
		return "web"
	case "shell":
		return "shell"
	case "version":
		return "version"
	case "goal", "runtime":
		return "runtime"
	case "agent":
		if strings.Contains(toolName, "rollback") {
			return "runtime"
		}
	}
	if category == "project_history" {
		return "version"
	}
	if category == "artifact" {
		return "artifact"
	}
	return "daw"
}

func commandInputSchema(commandName string) map[string]any {
	return map[string]any{
		"type":        "object",
		"description": "Kernel IPC command payload. Extra fields are passed through to VitApp.",
		"required":    []string{"cmd"},
		"properties": map[string]any{
			"cmd": map[string]any{"type": "string", "const": commandName},
		},
	}
}

func basicOutputSchema() map[string]any {
	return map[string]any{
		"type":        "object",
		"description": "Kernel JSON reply wrapped with agent action metadata by VitAgent.",
	}
}

func ccbObservationCatalogSpec() CommandSpec {
	return CommandSpec{
		CommandName: "ccb_observation_catalog",
		ToolName:    "ccb.observation_catalog",
		Category:    "mix",
		Description: "List the compact semantic observation views available to ordinary-Agent free-state reasoning. The catalog describes questions, target scope, cost, quality ceiling, dependencies, sortable fields, and limitations without exposing DAD fields or mutation authority. Optional dimension filter narrows the listing (directory filter, not a recommendation).",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"cmd":         map[string]any{"type": "string", "const": "ccb_observation_catalog"},
				"target_kind": map[string]any{"type": "string", "enum": []string{"project", "track", "clip", "selection", "track_group", "processor"}},
				"target_id":   map[string]any{"type": "string"},
				"dimension": map[string]any{
					"type":        "string",
					"enum":        []string{"dynamics", "frequency_occupancy", "level_headroom", "space_structure", "stereo_space", "transient_event"},
					"description": "Filter catalog views by declared diagnostic dimension; unknown dimensions are rejected with the known vocabulary.",
				},
			},
			"additionalProperties": false,
		},
		OutputSchema: map[string]any{"type": "object", "description": "A read-only ccb_observation_catalog.v1 semantic-view catalog."},
		RiskLevel:    RiskDirect,
	}
}

func ccbObservationRequestSpec() CommandSpec {
	return CommandSpec{
		CommandName: "ccb_observation_request",
		ToolName:    "ccb.observation_request",
		Category:    "mix",
		Description: "Request one or more cataloged semantic observation views from CCB. The bounded bundle is target- and project-revision-bound, may be requested repeatedly, reports omissions explicitly, and never exposes raw audio/DAD packages or mutation authority. Supports minimal parameterization: time_window (dual-scale), targets batching for track.* views, top_k selection over view-declared sortable fields, and freshness_class enumeration.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"view_ids"},
			"properties": map[string]any{
				"cmd":            map[string]any{"type": "string", "const": "ccb_observation_request"},
				"request_id":     map[string]any{"type": "string"},
				"view_ids":       map[string]any{"type": "array", "minItems": 1, "maxItems": 12, "items": map[string]any{"type": "string"}},
				"observation_id": map[string]any{"type": "string"},
				"mix_session_id": map[string]any{"type": "string"},
				"scope":          map[string]any{"type": "string"},
				"target_kind":    map[string]any{"type": "string"},
				"target_id":      map[string]any{"type": "string"},
				"target_label":   map[string]any{"type": "string"},
				"time_window": map[string]any{
					"oneOf": []any{
						map[string]any{"const": "all"},
						map[string]any{"type": "object", "required": []string{"start_seconds", "end_seconds"}, "properties": map[string]any{
							"start_seconds": map[string]any{"type": "number"},
							"end_seconds":   map[string]any{"type": "number"},
							"units":         map[string]any{"enum": []string{"seconds", "samples"}, "default": "seconds"},
						}},
					},
					"description": "Optional observation window (dual scale: seconds human layer, samples authoritative layer). Default \"all\". v1 application: masking probe range (seconds); other projections remain whole-window until kernel windowing lands (recorded as a bundle limitation).",
				},
				"targets": map[string]any{
					"type": "array", "minItems": 1, "maxItems": 8,
					"items": map[string]any{"type": "object", "required": []string{"kind", "id"}, "properties": map[string]any{
						"kind":  map[string]any{"type": "string", "enum": []string{"track", "clip", "selection"}},
						"id":    map[string]any{"type": "string"},
						"label": map[string]any{"type": "string"},
					}},
					"description": "Batch targets for track.* views only (fan-out, one observation per target, view keys suffixed @<target_id>). Project-domain views (mix.*, project.*) stay project-scoped and reject narrowing; not supported on observation replay.",
				},
				"top_k": map[string]any{
					"type": "object", "required": []string{"field", "k"},
					"properties": map[string]any{
						"field": map[string]any{"type": "string"},
						"dir":   map[string]any{"enum": []string{"asc", "desc"}, "default": "desc"},
						"k":     map[string]any{"type": "integer", "minimum": 1, "maximum": 24},
					},
					"description": "Top-k selection over the requested views' declared sortable fields (catalog sortable_fields). mix.masking_relationship: median_margin_db|p90_margin_db|max_margin_db|risk_coverage_ratio (candidates); mix.multitrack_relationship: unit_energy|energy_db (per-candidate tracks). Fields outside the declared set are rejected, never silently reordered.",
				},
				"freshness_class":      map[string]any{"type": "string", "enum": []string{"current_observation", "post_action", "material_reuse"}},
				"max_disclosure_bytes": map[string]any{"type": "integer", "minimum": 256, "maximum": 65536},
				"max_items":            map[string]any{"type": "integer", "minimum": 1, "maximum": 24},
			},
			"additionalProperties": true,
		},
		OutputSchema: map[string]any{"type": "object", "description": "A bounded read-only ccb_observation_bundle.v1 with freshness, revision binding, evidence refs, limitations, omission states, and (materialization on-state) actual_cost_class/recomputed response fields."},
		RiskLevel:    RiskDirect,
	}
}

// refQuerySpec 注册 ref.query（QUERY_ENGINE §2.3 工具面）。description 与
// Engine.Catalog 同源生成（IMPL-B T9 口径：BuildRefQuerySchemaDescription 的
// 纯函数产物，不手写第二份目录文案——路由表/注册索引变化自动带进工具面）。
// 校验语义（T10）在 harness 分发面 fail-closed 执行：未知字段拒绝、limit
// 1..500、至少一段谓词必填（防全库拉取）。
func refQuerySpec() CommandSpec {
	return CommandSpec{
		CommandName: "ref_query",
		ToolName:    "ref.query",
		Category:    "mix",
		Description: queryengine.BuildRefQuerySchemaDescription(queryengine.NewEngine(nil, nil).Catalog()),
		InputSchema: map[string]any{
			"type":        "object",
			"description": "Ad-hoc predicate query over materialized refs (audio-grep). At least one predicate segment (kinds/scope/time_window/payload_conditions) is required; full-store pulls are rejected. Response always carries cost_class/degraded/snapshot/next_cursor/total_matches.",
			"properties": map[string]any{
				"cmd":                map[string]any{"type": "string", "const": "ref_query"},
				"query_id":           map[string]any{"type": "string"},
				"kinds":              map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"scope_kind":         map[string]any{"type": "string"},
				"scope_values":       map[string]any{"type": "array", "maxItems": 64, "items": map[string]any{"type": "string"}},
				"scope_value_prefix": map[string]any{"type": "string"},
				"time_window": map[string]any{
					"oneOf": []any{
						map[string]any{"const": "all"},
						map[string]any{"type": "object", "required": []string{"start_seconds", "end_seconds"}, "properties": map[string]any{
							"start_seconds": map[string]any{"type": "number"},
							"end_seconds":   map[string]any{"type": "number"},
							"units":         map[string]any{"enum": []string{"seconds", "samples"}, "default": "seconds"},
						}},
					},
					"description": "Observation window (dual scale: seconds human layer, samples authoritative layer). \"all\" = full window and does not narrow the predicate set.",
				},
				"snapshot": map[string]any{"enum": []string{"latest"}, "default": "latest"},
				"payload_conditions": map[string]any{
					"type": "array", "maxItems": 8,
					"items": map[string]any{
						"type": "object", "required": []string{"field", "op"},
						"properties": map[string]any{
							"field": map[string]any{"type": "string"},
							"op":    map[string]any{"enum": []string{"eq", "ne", "gt", "ge", "lt", "le", "in"}},
							"value": map[string]any{"type": "number"},
							"str":   map[string]any{"type": "string"},
							"set":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
						},
					},
				},
				"sort": map[string]any{
					"type": "array", "maxItems": 2,
					"items": map[string]any{
						"type": "object", "required": []string{"field"},
						"properties": map[string]any{
							"field": map[string]any{"type": "string"},
							"dir":   map[string]any{"enum": []string{"asc", "desc"}},
						},
					},
				},
				"limit":            map[string]any{"type": "integer", "minimum": 1, "maximum": 500, "default": 50},
				"cursor":           map[string]any{"type": "string"},
				"expand":           map[string]any{"enum": []string{"none", "handle", "summary"}, "default": "none"},
				"expand_max_bytes": map[string]any{"type": "integer", "minimum": 256, "maximum": 32768, "default": 4096},
			},
			"additionalProperties": false,
			"anyOf": []any{
				map[string]any{"required": []string{"kinds"}},
				map[string]any{"required": []string{"scope_kind"}},
				map[string]any{"required": []string{"scope_values"}},
				map[string]any{"required": []string{"scope_value_prefix"}},
				map[string]any{"required": []string{"time_window"}},
				map[string]any{"required": []string{"payload_conditions"}},
			},
		},
		OutputSchema: map[string]any{"type": "object", "description": "Read-only ref.query.v1 result: rows (ref/freshness/payload, optional expanded) plus cost_class, degraded, snapshot, next_cursor, total_matches metadata."},
		RiskLevel:    RiskDirect,
	}
}

// refDiffSpec 注册 ref.diff（QUERY_ENGINE §2.3 工具面）。v1：head 恒 latest，
// base = base_revision XOR base_observation_id；depth=identity（index 级集合差）；
// depth=content 委托既有差分承载者（IMPL-D：harness/ref_diff.go 句柄映射，
// compile 级）。
func refDiffSpec() CommandSpec {
	return CommandSpec{
		CommandName: "ref_diff",
		ToolName:    "ref.diff",
		Category:    "mix",
		Description: "Identity-level diff of materialized refs between an explicit base snapshot (exactly one of base_revision / base_observation_id) and the current latest view. depth=identity is an index-cost set difference (added/removed/changed/unchanged; fxm/com hashes are instance identity so Changed there does not imply content change). depth=content additionally maps changed/added/removed refs onto the existing diff bearers (COM change_delta / COM paired artifacts / FXM A/B / observation before_after) and returns evidence handles at compile cost.",
		InputSchema: map[string]any{
			"type":        "object",
			"description": "Ref set diff (QUERY_ENGINE §2.3). Scope keys are the same ref.query predicate subset (kinds/scope_kind/scope_values/scope_value_prefix/time_window) applied to both sides before diffing.",
			"properties": map[string]any{
				"cmd":                 map[string]any{"type": "string", "const": "ref_diff"},
				"base_revision":       map[string]any{"type": "string"},
				"base_observation_id": map[string]any{"type": "string"},
				"head":                map[string]any{"const": "latest"},
				"depth":               map[string]any{"enum": []string{"identity", "content"}, "default": "identity"},
				"kinds":               map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"scope_kind":          map[string]any{"type": "string"},
				"scope_values":        map[string]any{"type": "array", "maxItems": 64, "items": map[string]any{"type": "string"}},
				"scope_value_prefix":  map[string]any{"type": "string"},
				"time_window":         map[string]any{"type": "object", "required": []string{"start_seconds", "end_seconds"}},
			},
			"additionalProperties": false,
			"oneOf": []any{
				map[string]any{"required": []string{"base_revision"}},
				map[string]any{"required": []string{"base_observation_id"}},
			},
		},
		OutputSchema: map[string]any{"type": "object", "description": "Read-only ref.diff.v1 report: added/removed/changed (base+head pairs with kind/hash_semantics)/unchanged_count plus cost_class; depth=content adds delegated carrier→evidence-handle mapping, unrouted_kinds and degraded (compile-cost design path)."},
		RiskLevel:    RiskDirect,
	}
}

// automationGetCurveSpec / automationSetPointsSpec / automationClearRegionSpec
// 注册 M3-KERNEL-1 的 automation 曲线三工具（内核命令 automation.get_curve /
// set_points / clear_region）。读面 RiskDirect；写面 RiskUndoable+确认（与
// set_plugin_param 同族姿态，另在 harness Invoke 面 pre-journal 参数校验）。
// 坐标主形态=秒；get_curve 回执按引擎 TimeBase 原样披露。
func automationGetCurveSpec() CommandSpec {
	return CommandSpec{
		CommandName: "automation.get_curve",
		ToolName:    "automation.get_curve",
		Category:    "automation",
		Description: "Read one plugin parameter's automation curve: points [{t seconds, v, c}], bypass flag, point_count, and the engine time_base disclosed as-is. An empty point list means the parameter has no automation yet. Addresses the curve by plugin_id + param_id (volume/pan resolve like set_plugin_param).",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"plugin_id", "param_id"},
			"properties": map[string]any{
				"cmd":       map[string]any{"type": "string", "const": "automation.get_curve"},
				"plugin_id": map[string]any{"type": "string"},
				"param_id":  map[string]any{"type": "string"},
				"track_id":  map[string]any{"type": "string", "description": "Optional; the curve identity is plugin_id + param_id."},
			},
		},
		OutputSchema:      map[string]any{"type": "object", "description": "automation.get_curve.v1: status, plugin_id, param_id, time_base (time|beats as stored by the engine), bypass, point_count, points [{t, v, c}]."},
		RiskLevel:         RiskDirect,
		RequiredTargetIDs: []string{"plugin_id", "param_id"},
	}
}

func automationSetPointsSpec() CommandSpec {
	return CommandSpec{
		CommandName: "automation.set_points",
		ToolName:    "automation.set_points",
		Category:    "automation",
		Description: "Replace a plugin parameter's automation points (time in seconds). Whole-curve replacement by default; with a region, existing points inside [start, end] are removed and the new points replace them (every new point must lie inside the region). Fail-closed: t >= 0, curve c in [-1, 1] (default 0), v must be inside the parameter's valueRange (read it via get_plugin_parameters first), region start >= 0 and end > start — one out-of-domain point rejects the whole command without writing.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"plugin_id", "param_id", "points"},
			"properties": map[string]any{
				"cmd":       map[string]any{"type": "string", "const": "automation.set_points"},
				"plugin_id": map[string]any{"type": "string"},
				"param_id":  map[string]any{"type": "string"},
				"track_id":  map[string]any{"type": "string", "description": "Optional; the curve identity is plugin_id + param_id."},
				"points": map[string]any{
					"type": "array", "minItems": 1,
					"items": map[string]any{
						"type":     "object",
						"required": []string{"t", "v"},
						"properties": map[string]any{
							"t": map[string]any{"type": "number", "minimum": 0, "description": "Point time in seconds (>= 0)."},
							"v": map[string]any{"type": "number", "description": "Point value in the parameter's raw value range (valueRange from get_plugin_parameters)."},
							"c": map[string]any{"type": "number", "minimum": -1, "maximum": 1, "description": "Bezier curve amount in [-1, 1]; defaults to 0."},
						},
					},
				},
				"region": map[string]any{
					"type":     "object",
					"required": []string{"start", "end"},
					"properties": map[string]any{
						"start": map[string]any{"type": "number", "minimum": 0, "description": "Region start in seconds (>= 0)."},
						"end":   map[string]any{"type": "number", "description": "Region end in seconds; must be greater than start."},
					},
					"description": "Optional replacement region in seconds. Without a region the whole curve is replaced (use automation.clear_region to remove points).",
				},
			},
		},
		OutputSchema:         map[string]any{"type": "object", "description": "automation.set_points.v1: status, mode (full|region), written, point_count after write, time_base."},
		RiskLevel:            RiskUndoable,
		MutatesProject:       true,
		SupportsUndo:         true,
		RequiresConfirmation: true,
		RequiredTargetIDs:    []string{"plugin_id", "param_id"},
		RefreshAfter:         true,
	}
}

func automationClearRegionSpec() CommandSpec {
	return CommandSpec{
		CommandName: "automation.clear_region",
		ToolName:    "automation.clear_region",
		Category:    "automation",
		Description: "Remove all automation points of a plugin parameter inside a time region (seconds) and close the gap. Fail-closed: region start >= 0 and end > start are required; there is no whole-curve form (use a wide region).",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"plugin_id", "param_id", "region"},
			"properties": map[string]any{
				"cmd":       map[string]any{"type": "string", "const": "automation.clear_region"},
				"plugin_id": map[string]any{"type": "string"},
				"param_id":  map[string]any{"type": "string"},
				"track_id":  map[string]any{"type": "string", "description": "Optional; the curve identity is plugin_id + param_id."},
				"region": map[string]any{
					"type":     "object",
					"required": []string{"start", "end"},
					"properties": map[string]any{
						"start": map[string]any{"type": "number", "minimum": 0, "description": "Region start in seconds (>= 0)."},
						"end":   map[string]any{"type": "number", "description": "Region end in seconds; must be greater than start."},
					},
				},
			},
		},
		OutputSchema:         map[string]any{"type": "object", "description": "automation.clear_region.v1: status, region echo, removed_points, point_count after clear."},
		RiskLevel:            RiskUndoable,
		MutatesProject:       true,
		SupportsUndo:         true,
		RequiresConfirmation: true,
		RequiredTargetIDs:    []string{"plugin_id", "param_id"},
		RefreshAfter:         true,
	}
}

func spec(command, tool, category, description string, risk RiskLevel, mutates, undo, confirm, refresh bool, ids ...string) CommandSpec {
	return CommandSpec{
		CommandName:          command,
		ToolName:             tool,
		Category:             category,
		Description:          description,
		RiskLevel:            risk,
		MutatesProject:       mutates,
		SupportsUndo:         undo,
		RequiresConfirmation: confirm,
		RequiredTargetIDs:    ids,
		RefreshAfter:         refresh,
	}
}

// presetListSpec / presetLoadSpec / presetCurrentSpec register the 461
// instrument-preset tool face (see the defaultSpecs annotation for the
// contract anchors). FIX-PRESET-FACE-JUICY-SF-1: the face branches on the
// target track's actual instrument — Juicy SF SF2 bank/preset programs or
// Surge XT factory .fxp presets — so the schemas expose track_id and the SF2
// bank/preset selector.
func presetListSpec() CommandSpec {
	return CommandSpec{
		CommandName: "preset_list",
		ToolName:    "preset.list",
		Category:    "preset",
		Description: "List timbre candidates for a track (read-only). With track_id the face branches on the track's ACTUAL instrument: a Juicy SF track returns GeneralUser GS SF2 program rows [{bank,preset,name,family,source,current}] (808/909 = bank 128 preset 25, Power = bank 128 preset 16, bank-0 melodic programs from the kernel program list), while a Surge XT track returns Surge factory preset rows. A track without an instrument returns no_instrument plus tracks_with_instruments (track_id/name/plugin/current program) so the request can retarget instead of claiming there is no sound source. Without track_id the legacy Surge XT factory summary is returned with instrument_families/tracks_with_instruments hints.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"cmd":      map[string]any{"type": "string", "const": "preset_list"},
				"track_id": map[string]any{"type": "string", "description": "Target track whose actual instrument decides the face (Juicy SF SF2 vs Surge XT .fxp). Pass it for every 换音色/换音源 request."},
				"query":    map[string]any{"type": "string", "description": "Free-text instrument request (Chinese or English, or gm:<1-128>; e.g. 808, 鼓, piano)."},
				"class":    map[string]any{"type": "string", "description": "Explicit instrument class (piano/epiano/organ/bass/drums/strings/brass/wind/pad/lead/pluck/polysynth/sequence/...)."},
				"category": map[string]any{"type": "string", "description": "Exact factory category name (Surge XT face: Keys/Basses/Pads/Winds/...)."},
				"keyword":  map[string]any{"type": "string", "description": "Case-insensitive substring filter on program/preset names."},
				"bank":     map[string]any{"type": "integer", "minimum": 0, "maximum": 128, "description": "SF2 bank filter on a Juicy SF track (128 = drum kits)."},
				"preset":   map[string]any{"type": "integer", "minimum": 0, "maximum": 127, "description": "SF2 preset filter on a Juicy SF track."},
				"limit":    map[string]any{"type": "integer", "minimum": 1, "maximum": 200, "description": "Row cap (default 40)."},
			},
			"additionalProperties": false,
		},
		OutputSchema: map[string]any{"type": "object", "description": "preset.list.v2: status, available, instrument (juicysf_sf2|surge_xt|...), rows [{bank,preset,name,family,source,current}] + current {bank,preset,name} on a Juicy SF track; Surge factory rows [{category,name,path,header_ok,class}] on a Surge XT track; no_instrument + tracks_with_instruments on an empty track; optional degrade/degrade_note/hint."},
		RiskLevel:    RiskDirect,
	}
}

func presetLoadSpec() CommandSpec {
	return CommandSpec{
		CommandName: "preset_load",
		ToolName:    "preset.load",
		Category:    "preset",
		Description: "Load a timbre onto a track, branching on the track's ACTUAL instrument. Juicy SF (SF2): pass bank+preset (808/909 = 128/25, Power = 128/16) or preset_name; the two SF2 bank/preset parameters are written through set_plugin_param {value_text} and verified by a fresh read-back before the project save. Surge XT: pass preset_path from preset.list rows and the .fxp rides the typed transcription channel (write plan + per-step read-back, no bare writes). An empty track returns no_instrument + tracks_with_instruments (no error). A failed write/read-back stops the load, saves nothing, and reports verified/planned steps honestly.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"track_id"},
			"properties": map[string]any{
				"cmd":         map[string]any{"type": "string", "const": "preset_load"},
				"track_id":    map[string]any{"type": "string", "description": "Track whose actual instrument receives the timbre."},
				"bank":        map[string]any{"type": "integer", "minimum": 0, "maximum": 128, "description": "Juicy SF SF2 bank (128 = drum kits); omit to keep the current bank."},
				"preset":      map[string]any{"type": "integer", "minimum": 0, "maximum": 127, "description": "Juicy SF SF2 preset number (e.g. 25 = 808/909, 16 = Power)."},
				"preset_name": map[string]any{"type": "string", "description": "Juicy SF SF2 program name resolved from preset.list rows (e.g. 808, Power, Electric Grand Piano); never invented."},
				"preset_path": map[string]any{"type": "string", "description": "Surge XT only: absolute .fxp path from preset.list rows; never invented."},
				"plugin_id":   map[string]any{"type": "string", "description": "Optional; the track's instrument instance is located automatically when omitted."},
			},
			"additionalProperties": false,
		},
		OutputSchema:         map[string]any{"type": "object", "description": "preset.load.v2: status, loaded, saved, instrument, verified_steps/planned_steps, program {bank,preset,name,source} or preset {name,category,path}, readback/bridge, failed_step+failure_detail on failure, no_instrument+tracks_with_instruments on an empty track, optional degrade_note."},
		RiskLevel:            RiskConfirm,
		MutatesProject:       true,
		SupportsUndo:         false,
		RequiresConfirmation: true,
		RequiredTargetIDs:    []string{"track_id"},
		RefreshAfter:         true,
	}
}

func presetCurrentSpec() CommandSpec {
	return CommandSpec{
		CommandName: "preset_current",
		ToolName:    "preset.current",
		Category:    "preset",
		Description: "Read the current timbre of a track, branching on its ACTUAL instrument. Juicy SF: read the live bank/preset back from the kernel parameter surface and resolve the program name from the reviewed SF2 table (808/909 = 128/25, Power = 128/16); an unknown address reports its bank/preset without inventing a name. Surge XT: return the session-recorded preset name (available=false + not_loaded_in_session when nothing was loaded this session). An empty track returns no_instrument + tracks_with_instruments.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"track_id"},
			"properties": map[string]any{
				"cmd":       map[string]any{"type": "string", "const": "preset_current"},
				"track_id":  map[string]any{"type": "string"},
				"plugin_id": map[string]any{"type": "string", "description": "Optional; the track's instrument instance is located automatically when omitted."},
			},
			"additionalProperties": false,
		},
		OutputSchema:      map[string]any{"type": "object", "description": "preset.current.v2: status, available, instrument, current {bank,preset,name,source=kernel_readback} on a Juicy SF track; preset {name,category,path}, loaded_at, verified_steps, source=session_record on a Surge XT track; no_instrument+tracks_with_instruments on an empty track; degrade/degrade_note when unavailable."},
		RiskLevel:         RiskDirect,
		RequiredTargetIDs: []string{"track_id"},
	}
}

// pluginControlEvalSeamEnv is the PLUGIN-CONTROL-EVAL-SEAM-1 test-only master
// switch (B4/C4 ablation-hook precedent). Exactly "1" opens the four seams;
// unset keeps production behavior byte-for-byte and production startup paths
// never set it.
const pluginControlEvalSeamEnv = "VIT_PLUGIN_CONTROL_EVAL_SEAM"

func pluginControlEvalSeamOpen() bool {
	return strings.TrimSpace(os.Getenv(pluginControlEvalSeamEnv)) == "1"
}

// Seam S3 (tool-description sanitization) of PLUGIN-CONTROL-EVAL-SEAM-1: the
// set_plugin_param catalog description carries product semantic guidance
// (the display_domain_candidate conversion recipe and the value_text warning).
// With the seam open the model sees only the bare parameter description; the
// closed seam returns the production text verbatim.
const setPluginParamFullDescription = "Set one explicit plugin parameter by normalized value (0.0-1.0). Use display_domain_candidate from explain_controls all_parameters to convert human-unit targets to normalized before calling. Do NOT pass value_text — that path is unreliable and will silently write the wrong value."

const setPluginParamBareDescription = "Set one explicit plugin parameter by normalized value (0.0-1.0)."

func setPluginParamCatalogDescription() string {
	if pluginControlEvalSeamOpen() {
		return setPluginParamBareDescription
	}
	return setPluginParamFullDescription
}

// Seam S5 (tool-catalog trimming) of PLUGIN-CONTROL-EVAL-SEAM2-1: the
// plugin_grabber typed-adapter family (inspect_* / apply_*_controls /
// explain_controls / apply_eq_edits / set_eq_point — every command whose
// CommandName starts with "plugin_grabber") stayed on the model-facing menu
// after the 305 seams, and the 307 A-arm observed the model self-selecting
// it in 10/18 rounds (write_path=typed_adapter). With the seam open those
// specs are trimmed from the model tool catalog faces (Tools, ModelSummary,
// ModelSummaryForTools), so AllowedTools derivation and every catalog
// summary text stop disclosing them and the agentloop allowedTool admission
// gate rejects hallucinated calls. The bare parameter tools
// (plugin.get_parameters / get_plugin_parameters / plugin.set_parameter /
// set_plugin_param) stay on the menu. Execution-facing lookups
// (LookupCommand / LookupTool / Commands / DirectCommandNames) keep the
// specs so the policy and free-state guard faces are not weakened. The
// seam-closed path returns every spec (production behavior byte-for-byte).
func pluginControlEvalSeamTrimsCatalogSpec(spec CommandSpec) bool {
	return pluginControlEvalSeamOpen() && strings.HasPrefix(spec.CommandName, "plugin_grabber")
}

func defaultSpecs() []CommandSpec {
	specs := []CommandSpec{
		spec("ping", "project.ping", "project", "Check whether the kernel command path is alive.", RiskDirect, false, false, false, false),
		spec("get_project_state", "project.state", "project", "Refresh agent shadow from the kernel and return the user-visible project state; internal engine tracks stay hidden.", RiskDirect, false, false, false, false),
		spec("list_tracks", "track.list", "track", "Read the user-visible editable track list.", RiskDirect, false, false, false, false),
		spec("project_health_check", "project.health", "project", "Run kernel project health diagnostics.", RiskDirect, false, false, false, false),
		spec("get_recent_projects", "project.recent", "project", "Read recent project entries.", RiskDirect, false, false, false, false),
		spec("undo", "project.undo", "project", "Undo the latest kernel edit transaction.", RiskUndoable, true, true, false, true),
		spec("redo", "project.redo", "project", "Redo the latest kernel edit transaction.", RiskUndoable, true, true, false, true),
		spec("save_project", "project.save", "project", "Save the active project file.", RiskConfirm, true, false, true, false),
		spec("save_as_project", "project.save_as", "project", "Save the project to a new path.", RiskConfirm, true, false, true, false),
		spec("save_as_folder", "project.save_as_folder", "project", "Create an independent project folder snapshot and explicitly choose whether referenced audio is copied.", RiskConfirm, true, false, true, false),
		spec("open_project", "project.open", "project", "Open an existing project.", RiskConfirm, true, false, true, true),
		spec("load_project", "project.load", "project", "Load an existing project.", RiskConfirm, true, false, true, true),
		spec("reload_project", "project.reload", "project", "Reload the current project.", RiskConfirm, true, false, true, true),
		spec("new_project", "project.new", "project", "Create a new project.", RiskConfirm, true, false, true, true),
		spec("clear_project", "project.clear", "project", "Clear the current project.", RiskConfirm, true, true, true, true),
		// GEN-CTX-KEYFIELD-1: project-level music context fields, stored as
		// vit_music_* edit-state properties and disclosed via get_project_state
		// music_context. Fail-closed validation (unknown scale / root outside
		// 0-127 / text over 500 chars is rejected, never clamped or truncated).
		spec("set_project_key", "project.set_key", "project", "Set or clear the project key signature (root note or MIDI pitch plus one of the 11 canonical scale names); persisted as the vit_music_key_signature edit-state field and disclosed in music_context.key_signature.", RiskConfirm, true, false, true, true),
		spec("set_project_style_note", "project.set_style_note", "project", "Set or clear the project style note (free text up to 500 characters); persisted as the vit_music_style_note edit-state field and disclosed in music_context.style_note.", RiskConfirm, true, false, true, true),
		spec("project_snapshot_export", "project.snapshot_export", "project", "Export the active in-memory project snapshot without saving the live .vit file.", RiskDirect, false, false, false, false),
		spec("project_undo_state", "project.undo_state", "project", "Read whether the active project can undo or redo.", RiskDirect, false, false, false, false),
		spec("project.get_audio_settings", "project.get_audio_settings", "project_audio", "Read the active project's audio specification metadata, including project sample rate, recording format defaults, import policies, and engine binding status.", RiskDirect, false, false, false, false),
		spec("project.set_audio_settings", "project.set_audio_settings", "project_audio", "Update and persist the active project's audio specification metadata without changing the audio device sample rate.", RiskUndoable, true, true, false, true),
		spec("project.validate_audio_settings_change", "project.validate_audio_settings_change", "project_audio", "Check whether an audio settings change needs user attention, especially when existing audio clips or device-rate mismatch warnings are present.", RiskDirect, false, false, false, false),
		spec("project.import_preflight", "project.import_preflight", "project_audio", "Inspect local audio files or a stems folder and return a kernel-built import plan without writing clips or tracks.", RiskDirect, false, false, false, false),
		spec("media.inspect_files", "media.inspect_files", "project_audio", "Read bounded local audio metadata for explicit files or a folder without importing media into the project.", RiskDirect, false, false, false, false),
		spec("project.markers.list", "project.markers.list", "project_marker", "Read project position/range markers from the timeline marker map.", RiskDirect, false, false, false, false),
		spec("project.markers.upsert", "project.markers.upsert", "project_marker", "Create or update one project marker. end_seconds omitted creates a position marker; end_seconds greater than start_seconds creates a range/section marker.", RiskUndoable, true, true, false, true),
		spec("project.markers.apply_section_markers", "project.markers.apply_section_markers", "project_marker", "Write a confirmed A5/EPM section map as range markers without moving clips or changing audio.", RiskConfirm, true, true, true, true),
		spec("project.markers.rename", "project.markers.rename", "project_marker", "Rename one project marker by marker_id.", RiskUndoable, true, true, false, true, "marker_id"),
		spec("project.markers.delete", "project.markers.delete", "project_marker", "Delete one project marker by marker_id.", RiskConfirm, true, true, true, true, "marker_id"),

		spec("goal_status", "goal.status", "runtime", "Read the current agent goal runtime status.", RiskDirect, false, false, false, false),
		spec("goal_cancel", "goal.cancel", "runtime", "Request cancellation of the active or named agent goal.", RiskDirect, false, false, false, false),
		spec("goal_tick", "goal.tick", "runtime", "Advance a goal runtime checkpoint; intended for internal orchestration.", RiskDirect, false, false, false, false),

		spec("workspace_glob", "workspace.glob", "workspace", "List files under an allowed workspace root using a bounded pattern search.", RiskDirect, false, false, false, false),
		spec("workspace_grep", "workspace.grep", "workspace", "Search text files under an allowed workspace root with bounded results.", RiskDirect, false, false, false, false),
		spec("workspace_read_file", "workspace.read_file", "workspace", "Read a text file from an allowed workspace root.", RiskDirect, false, false, false, false),
		spec("workspace_file_info", "workspace.file_info", "workspace", "Inspect metadata for a file under an allowed workspace root.", RiskDirect, false, false, false, false),
		spec("logs_read", "logs.read", "workspace", "Read recent Vit Agent/VitApp log lines from allowed log roots.", RiskDirect, false, false, false, false),
		spec("logs_search", "logs.search", "workspace", "Search Vit Agent/VitApp logs from allowed log roots.", RiskDirect, false, false, false, false),
		spec("workspace_edit_preview", "workspace.edit_preview", "workspace", "Preview a text replacement for an allowed workspace file.", RiskDirect, false, false, false, false),
		spec("workspace_apply_edit", "workspace.apply_edit", "workspace", "Apply a confirmed text replacement to an allowed workspace file.", RiskConfirm, false, false, true, false),
		spec("workspace_write_file", "workspace.write_file", "workspace", "Write a confirmed text file under an allowed workspace root.", RiskConfirm, false, false, true, false),
		spec("workspace_blob_info", "workspace.blob_info", "workspace", "Inspect hash and metadata for a binary/blob file under an allowed root.", RiskDirect, false, false, false, false),
		spec("workspace_blob_copy", "workspace.blob_copy", "workspace", "Copy a confirmed binary/blob file between allowed workspace roots.", RiskConfirm, false, false, true, false),

		spec("artifact_list", "artifact.list", "artifact", "List Vit artifacts in the local workspace artifact store.", RiskDirect, false, false, false, false),
		spec("artifact_read", "artifact.read", "artifact", "Read one Vit artifact by id, including cached extracted text when available.", RiskDirect, false, false, false, false),
		spec("artifact_extract", "artifact.extract", "artifact", "Extract or refresh a safe text/metadata digest for one Vit artifact.", RiskDirect, false, false, false, false),
		spec("media_register_assets", "media.register_assets", "artifact", "Register user-authorized local media or document files as Vit artifacts for media pool preview.", RiskDirect, false, false, false, false),
		spec("media_index_authorized_folder", "media.index_authorized_folder", "artifact", "Index previewable files in a user-authorized local asset folder and register them as Vit artifacts.", RiskDirect, false, false, false, false),
		spec("browser_fetch", "browser.fetch", "browser", "Fetch a public webpage and store it as a web_page artifact.", RiskDirect, false, false, false, false),
		spec("browser_search", "browser.search", "browser", "Search the public web and store search results as a browser artifact.", RiskDirect, false, false, false, false),
		spec("web_search", "web.search", "web", "Search the public web with confirmation and privacy limits.", RiskConfirm, false, false, true, false),
		spec("web_fetch", "web.fetch", "web", "Fetch a public http/https URL with confirmation and network safety limits; returns bounded text_digest/body_excerpt by default, with raw body only when include_body/raw_body is explicitly set.", RiskConfirm, false, false, true, false),
		spec("shell_run", "shell.run", "shell", "Run an allowlisted shell command with confirmation.", RiskConfirm, false, false, true, false),
		spec("agent_rollback_action", "agent.rollback_action", "runtime", "Rollback a journaled agent action through its owning undo domain.", RiskConfirm, false, false, true, true),

		spec("version_status", "version.status", "project_history", "Read Project History status for the active project.", RiskDirect, false, false, false, false),
		spec("version_checkpoint", "version.checkpoint", "project_history", "Create a local Project History checkpoint using content-addressed storage.", RiskConfirm, false, false, true, false),
		spec("version_list", "version.list", "project_history", "List Project History checkpoints and refs.", RiskDirect, false, false, false, false),
		spec("version_show", "version.show", "project_history", "Show one Project History checkpoint manifest.", RiskDirect, false, false, false, false),
		spec("version_diff", "version.diff", "project_history", "Compare Project History checkpoints or current working files.", RiskDirect, false, false, false, false),
		spec("version_restore_preview", "version.restore_preview", "project_history", "Preview restoring a Project History checkpoint.", RiskDirect, false, false, false, false),
		spec("version_restore", "version.restore", "project_history", "Restore a confirmed Project History checkpoint into the active project folder.", RiskConfirm, false, false, true, true),
		spec("version_branch_create", "version.branch_create", "project_history", "Create and checkout a local Project History branch ref.", RiskConfirm, false, false, true, true),
		spec("version_node_checkout", "version.node_checkout", "project_history", "Checkout a confirmed Project History conversation node into the active project folder.", RiskConfirm, false, false, true, true),
		spec("version_node_delete", "version.node_delete", "project_history", "Delete a confirmed Project History conversation node subtree.", RiskConfirm, false, false, true, true),
		spec("version_worktree_create", "version.worktree_create", "project_history", "Materialize a local Project History worktree.", RiskConfirm, false, false, true, false),
		spec("version_worktree_checkout", "version.worktree_checkout", "project_history", "Open a confirmed Project History worktree in this Vit window.", RiskConfirm, false, false, true, true),
		spec("version_conversation_open", "version.conversation_open", "project_history", "Open a Project History worktree copy at a conversation node and reload the kernel project exactly once: validates the target worktree/branch/node, autosaves the current project's unsaved state when switching worktrees, materializes the node checkpoint inside the target worktree, updates the active worktree/branch/node, then performs one project reload (open_project + get_project_state). Validation or materialization failures return without reloading the current project and disclose whether the target copy was materialized; reload failures return an explicit reason.", RiskConfirm, false, false, true, true),
		spec("version_worktree_list", "version.worktree_list", "project_history", "List local Project History worktrees.", RiskDirect, false, false, false, false),
		spec("version_project_new", "version.project_new", "project_history", "Start a fresh unsaved Project History draft for a new project.", RiskDirect, false, false, false, false),
		spec("version_project_opened", "version.project_opened", "project_history", "Activate the Project History working session for a project opened by the host.", RiskDirect, false, false, false, false),
		spec("version_project_save_prepare", "version.project_save_prepare", "project_history", "Freeze the active Agent working session before the host saves the project file.", RiskDirect, false, false, false, false),
		spec("version_project_saved", "version.project_saved", "project_history", "Adopt draft Project History after an unsaved project is saved to a real path.", RiskDirect, false, false, false, false),
		spec("version_checkout", "version.checkout", "project_history", "Checkout a confirmed Project History branch or checkpoint into the active project folder.", RiskConfirm, false, false, true, true),

		spec("play", "transport.play", "transport", "Start playback.", RiskDirect, false, false, false, false),
		spec("stop", "transport.stop", "transport", "Stop playback.", RiskDirect, false, false, false, false),
		spec("return_to_zero", "transport.return_to_zero", "transport", "Stop and return the playhead to the project start.", RiskDirect, false, false, false, false),
		spec("transport_option_stop_return_to_start", "transport.option_stop_return_to_start", "transport", "Toggle the stop-return-to-start transport option.", RiskDirect, false, false, false, false),
		spec("seek", "transport.seek", "transport", "Move the playhead.", RiskDirect, false, false, false, false),
		// EDU-ASK-ANCHOR-1（282，裁定 15）：循环区参照物注册——内核现成
		// 命令（CommandDispatcher.cpp transport_set_loop/clear_loop），agent
		// 侧此前零注册（256 缺口①）。传输态不改工程内容 → RiskDirect
		// （256 验收已裁）。
		spec("transport_set_loop", "transport.set_loop", "transport", "Set the transport loop region [start_seconds, end_seconds] and enable looping; the playhead moves to start_seconds. Transport state only — does not change project content.", RiskDirect, false, false, false, false),
		spec("transport_clear_loop", "transport.clear_loop", "transport", "Disable transport looping. Transport state only — does not change project content.", RiskDirect, false, false, false, false),
		spec("toggle_click", "transport.toggle_click", "transport", "Toggle the metronome click.", RiskDirect, false, false, false, false),
		spec("set_click", "transport.set_click", "transport", "Set metronome click state.", RiskDirect, false, false, false, false),
		spec("set_tempo", "transport.set_tempo", "transport", "Set project tempo.", RiskUndoable, true, true, false, true),
		// KERNEL-TIMESIG-1: project meter (time sig 0 of the engine tempo
		// sequence — the same store music_context.time_signature reads).
		// Aligned with the set_tempo tier: undoable project mutation, no
		// confirmation gate, refresh after. Persisted engine-native, old
		// projects default 4/4 (§11).
		spec("set_time_signature", "transport.set_time_signature", "transport", "Set the project time signature (project meter, persisted and disclosed via music_context.time_signature; integer numerator/denominator 1..64 each, fail-closed on anything else).", RiskUndoable, true, true, false, true),
		// 490 AGENT-TIMESIG-TABLE-1 (KERNEL-TIMESIG-TABLE-1): whole-table
		// meter face — same tier as set_time_signature/set_tempo (undoable
		// project mutation, no confirmation gate, refresh after). The harness
		// validates entries at the entrance and the kernel re-validates
		// fail-closed; a valid table passes through untouched.
		spec("set_time_signature_table", "transport.set_time_signature_table", "transport", "Replace the whole project time-signature table (entries: [{start_bar, numerator, denominator}]; non-empty; start_bar from 1, strictly increasing, first entry exactly 1; integer numerator/denominator 1..64 each; persisted and disclosed via music_context.time_signatures; fail-closed on anything else).", RiskUndoable, true, true, false, true),
		spec("start_recording", "transport.record.start", "transport", "Start recording.", RiskDirect, false, false, false, false),
		spec("stop_recording", "transport.record.stop", "transport", "Stop recording.", RiskDirect, false, false, false, true),

		spec("get_audio_device_types", "audio.get_device_types", "audio", "List available audio device backends.", RiskDirect, false, false, false, false),
		spec("get_audio_devices", "audio.get_devices", "audio", "List audio devices for a backend.", RiskDirect, false, false, false, false),
		spec("set_audio_device", "audio.set_device", "audio", "Switch audio device.", RiskConfirm, true, false, true, false),
		spec("get_wave_input_devices", "audio.get_wave_input_devices", "audio", "List wave input devices.", RiskDirect, false, false, false, false),
		spec("route_wave_input_to_track", "audio.route_wave_input_to_track", "audio", "Route a wave input to a track.", RiskUndoable, true, true, false, true, "track_id", "device_id"),
		spec("arm_track", "track.arm", "track", "Arm or disarm a track for recording.", RiskUndoable, true, true, false, true, "track_id"),
		spec("mix_request_observation", "mix.request_observation", "mix", "Read project/shadow facts and write a time-rulered MixBoard observation packet for a mix session.", RiskDirect, false, false, false, false),
		spec("mix_observe", "mix.observe", "mix", "Observe the requested mix scope and return a compact acoustic digest plus a readable observation catalog; explicit com_mode=source_only|paired_io|change_delta adds a read-only COM projection from current source evidence or external COM-2 artifacts; does not mutate the project.", RiskDirect, false, false, false, false),
		spec("mix_read", "mix.read", "mix", "Read selected catalog entries from a stored MixBoard observation, including bounded ranges for long acoustic rows.", RiskDirect, false, false, false, false),
		spec("mix_derive", "mix.derive", "mix", "Derive an on-demand relationship package from stored MixBoard observations, such as before/after or focus/project comparisons.", RiskDirect, false, false, false, false),
		spec("mix_report", "mix.report", "mix", "Build a read-only mix_report.v1 projection from the project Mixboard decision ledger and the current Project Cut; never mutates the project.", RiskDirect, false, false, false, false),
		ccbObservationCatalogSpec(),
		ccbObservationRequestSpec(),
		refQuerySpec(),
		refDiffSpec(),
		spec("mix_propose_tick", "mix.propose_tick", "mix", "Agent-local proposal for one safe mix tick after observation; supports small track_gain_adjust and track_pan_adjust/track_pan_set without mutating the project.", RiskDirect, false, false, false, false, "track_id"),
		spec("mix_apply_tick", "mix.apply_tick", "mix", "Agent-local confirmed execution of one proposed mix tick through primitive set_volume or set_pan kernel commands.", RiskUndoable, true, true, false, true),
		spec("mix_apply_static_balance_batch", "mix.apply_static_balance_batch", "mix", "Apply one validated B2 static-balance plan as an atomic batch of absolute track fader targets.", RiskConfirm, true, true, true, true),
		spec("mix_apply_pan_layout_batch", "mix.apply_pan_layout_batch", "mix", "Apply one validated B3 pan-layout plan as an atomic batch of absolute track pan targets.", RiskConfirm, true, true, true, true),
		spec("mix_rollback_tick", "mix.rollback_tick", "mix", "Agent-local rollback for an applied mix tick by restoring the previous primitive track volume or pan.", RiskUndoable, true, true, false, true),

		spec("add_track", "track.add", "track", "Add a new track.", RiskUndoable, true, true, false, true),
		spec("add_audio_track", "track.add_audio", "track", "Add a new audio track.", RiskUndoable, true, true, false, true),
		spec("folder_track.create", "track.folder.create", "track", "Create a track folder container. By default this only organizes hybrid tracks; routing_bus_enabled turns it into a folder bus.", RiskUndoable, true, true, false, true),
		spec("track.move_to_folder", "track.move_to_folder", "track", "Move a user-visible track under a folder container without changing clips or media.", RiskUndoable, true, true, false, true, "track_id", "folder_track_id"),
		spec("folder_track.set_routing_bus_enabled", "track.folder.set_routing_bus_enabled", "track", "Enable or disable bus routing on a folder container. Disabling refuses to clear user plugins unless force_clear_plugins is explicitly confirmed.", RiskConfirm, true, true, true, true, "folder_track_id"),
		spec("project.apply_track_organization", "project.apply_track_organization", "project", "Apply a confirmed TOM organization proposal by creating ordinary folder containers and moving tracks into them; bus routing stays off unless explicitly requested.", RiskConfirm, true, true, true, true),
		spec("track.group.list", "track.group.list", "track", "Read persistent track control groups from the active project.", RiskDirect, false, false, false, false),
		spec("track.group.create", "track.group.create", "track", "Create a persistent track control group with explicit member track IDs.", RiskUndoable, true, true, false, true),
		spec("track.group.update", "track.group.update", "track", "Update a persistent track control group's name, color, enabled/suspended state, linked controls, or members.", RiskUndoable, true, true, false, true, "group_id"),
		spec("track.group.set_members", "track.group.set_members", "track", "Replace a track control group's member track IDs.", RiskUndoable, true, true, false, true, "group_id"),
		spec("track.group.delete", "track.group.delete", "track", "Delete a persistent track control group by group_id.", RiskConfirm, true, true, true, true, "group_id"),
		spec("track.group.apply_control", "track.group.apply_control", "track", "Apply a confirmed volume control operation to every member of a track group and return per-member verification; can create/reuse a group from explicit track_ids for B1 fader reset.", RiskConfirm, true, true, true, true),
		spec("append_ghost_track", "track.append_ghost", "track", "Append a ghost track placeholder.", RiskUndoable, true, true, false, true),
		spec("select_track", "track.select", "track", "Select a user-visible track in the UI without changing the project.", RiskDirect, false, false, false, false, "track_id"),
		spec("delete_track", "track.delete", "track", "Delete a track by stable track_id.", RiskConfirm, true, true, true, true, "track_id"),
		spec("rename_track", "track.rename", "track", "Rename a track by stable track_id.", RiskUndoable, true, true, false, true, "track_id"),
		spec("set_mute", "track.mute", "track", "Set track mute state.", RiskUndoable, true, true, false, true, "track_id"),
		spec("set_solo", "track.solo", "track", "Set track solo state.", RiskUndoable, true, true, false, true, "track_id"),
		spec("set_volume", "track.volume", "track", "Set track volume in dB.", RiskUndoable, true, true, false, true, "track_id"),
		spec("set_pan", "track.pan", "track", "Set track pan from -1.0 left to +1.0 right.", RiskUndoable, true, true, false, true, "track_id"),
		spec("track.send.connect", "track.send.connect", "track", "Connect one source track to a send/return FX track (double-bus sandwich: AuxSend on the source, wet return into the source after the send). Takes fx_track_id or auto_create_fx_track (a name; an existing FX track with that name is reused idempotently); amount_db defaults to -6.0 on first connect. Reply embeds the track.send.list topology snapshot.", RiskConfirm, true, true, true, true, "source_track_id"),
		spec("track.send.set_amount", "track.send.set_amount", "track", "Adjust one source track's send amount in dB into an FX track (source-side main control surface; the FX side is read-only).", RiskUndoable, true, true, false, true, "source_track_id", "fx_track_id"),
		spec("track.send.disconnect", "track.send.disconnect", "track", "Remove one send edge from a source track to an FX track; the last disconnect releases the FX track (aux pair removed, role cleared, bus pair recycled).", RiskConfirm, true, true, true, true, "source_track_id", "fx_track_id"),
		spec("track.send.list", "track.send.list", "track", "Read the send/return topology: sends (source->fx with amount_db and bus pair), dangling edges, FX tracks, and control-sidechain rows. The single read source for the observation plane.", RiskDirect, false, false, false, false),
		spec("track.send.set_fx_role", "track.send.set_fx_role", "track", "Manually promote or demote a track's send/return FX role (role none or send_return_fx); the underlying primitive behind auto_create and the GUI new-FX-track action.", RiskConfirm, true, true, true, true, "track_id"),
		spec("freeze_track", "track.freeze", "track", "Freeze a track.", RiskConfirm, true, true, true, true, "track_id"),
		spec("unfreeze_track", "track.unfreeze", "track", "Unfreeze a track.", RiskConfirm, true, true, true, true, "track_id"),

		spec("add_audio_clip", "clip.add_audio", "clip", "Add an audio clip to a known track and start time.", RiskConfirm, true, true, true, true, "track_id"),
		spec("import_audio", "clip.import_audio", "clip", "Import audio to a target track.", RiskConfirm, true, true, true, true, "track_id"),
		spec("import_media_to_track", "clip.import_media_to_track", "clip", "Import media to a target track.", RiskConfirm, true, true, true, true, "track_id"),
		spec("project.import_folder_as_stems", "project.import_folder_as_stems", "project_audio", "Import a stems folder as one audio track and clip per readable file in a single kernel command.", RiskConfirm, true, true, true, true),
		spec("project.import_audio_files", "project.import_audio_files", "project_audio", "Import multiple audio files as one track and clip per file in a single kernel command.", RiskConfirm, true, true, true, true),
		spec("project.audio_analysis_start", "project.audio_analysis_start", "project_audio", "Start a deferred project audio-analysis queue at a throttled background submission rate.", RiskDirect, false, false, false, false),
		spec("project.audio_analysis_status", "project.audio_analysis_status", "project_audio", "Read lightweight status for a deferred project audio-analysis queue.", RiskDirect, false, false, false, false),
		spec("project.audio_analysis_cancel", "project.audio_analysis_cancel", "project_audio", "Cancel pending items in a deferred project audio-analysis queue; already submitted background bakes may continue.", RiskDirect, false, false, false, false),
		spec("move_clip", "clip.move", "clip", "Move a clip by stable track and clip IDs.", RiskConfirm, true, true, true, true, "source_track_id", "target_track_id", "clip_id"),
		spec("resize_clip", "clip.resize", "clip", "Resize a clip by stable clip ID.", RiskConfirm, true, true, true, true, "track_id", "clip_id"),
		spec("split_clip", "clip.split", "clip", "Split a clip at a timeline position.", RiskConfirm, true, true, true, true, "track_id", "clip_id"),
		spec("clone_clip", "clip.clone", "clip", "Clone an existing clip.", RiskConfirm, true, true, true, true, "source_clip_id", "target_track_id"),
		spec("remove_clips", "clip.remove", "clip", "Remove one or more clips.", RiskConfirm, true, true, true, true, "clip_ids"),
		spec("clip.fade.set", "clip.fade.set", "clip", "Set clip-bound fade-in/fade-out lengths and fade metadata on an audio clip.", RiskConfirm, true, true, true, true, "clip_id"),
		spec("clip.fade.read", "clip.fade.read", "clip", "Read clip-bound fade-in/fade-out state from an audio clip.", RiskDirect, false, false, false, false, "clip_id"),
		spec("clip.gain.set", "clip.gain.set", "clip", "Set static clip gain in dB on an audio clip before track processing.", RiskConfirm, true, true, true, true, "clip_id"),
		spec("clip.gain.set_batch", "clip.gain.set_batch", "clip", "Apply multiple confirmed static clip gain targets as one Agent tool call for B1 full-project source calibration.", RiskConfirm, true, true, true, true),
		spec("clip.gain.read", "clip.gain.read", "clip", "Read static clip gain, pan, and mute state from an audio clip.", RiskDirect, false, false, false, false, "clip_id"),
		spec("clip.strip_silence.analyze", "clip.strip_silence.analyze", "clip", "Analyze an audio clip or selected clip ranges for Strip Silence and return preview regions/actions without mutating the project.", RiskDirect, false, false, false, false, "clip_id"),
		spec("clip.strip_silence.suggest", "clip.strip_silence.suggest", "clip", "Agent-local Strip Silence recommendation: sweep real kernel analysis thresholds for selected clip/ranges or all project audio, then return conservative parameters and pending clip.strip_silence.apply actions without mutating the project.", RiskDirect, false, false, false, false),
		spec("clip.strip_silence.apply", "clip.strip_silence.apply", "clip", "Apply a confirmed Strip Silence preview by deleting the supplied silent regions from one audio clip.", RiskConfirm, true, true, true, true, "clip_id"),
		spec("clip.strip_silence.apply_batch", "clip.strip_silence.apply_batch", "clip", "Apply multiple confirmed Strip Silence previews as one Agent tool call and return only a compact summary.", RiskConfirm, true, true, true, true),
		spec("select_clip", "clip.select", "clip", "Select a user-visible clip in the UI without changing the project.", RiskDirect, false, false, false, false, "track_id", "clip_id"),
		spec("warm_waveform_bake", "clip.warm_waveform_bake", "clip", "Request waveform/tile preparation.", RiskDirect, false, false, false, false),

		spec("get_midi_clip_notes", "midi.read_notes", "midi", "Read MIDI notes from a clip.", RiskDirect, false, false, false, false, "clip_id"),
		spec("get_midi_clip_data", "midi.read_clip_data", "midi", "Read MIDI clip data.", RiskDirect, false, false, false, false, "clip_id"),
		spec("import_midi_to_track", "midi.import_file", "midi", "Import a Standard MIDI File into a target track.", RiskConfirm, true, true, true, true, "track_id"),
		spec("insert_midi_clip", "midi.insert_clip", "midi", "Insert a MIDI clip.", RiskConfirm, true, true, true, true, "track_id"),
		spec("create_midi_clip", "midi.create_clip", "midi", "Create a MIDI clip.", RiskConfirm, true, true, true, true, "track_id"),
		spec("add_midi_notes", "midi.legacy_add_notes", "midi", "Add MIDI notes to a clip using the legacy compatibility path.", RiskConfirm, true, true, true, true, "track_id", "clip_id"),
		spec("add_midi_notes_bulk", "midi.legacy_add_notes_bulk", "midi", "Add many MIDI notes to a clip using the legacy compatibility path.", RiskConfirm, true, true, true, true, "track_id", "clip_id"),
		spec("mutate_midi_notes", "midi.legacy_mutate_notes", "midi", "Modify existing MIDI notes using the legacy compatibility path.", RiskConfirm, true, true, true, true, "track_id", "clip_id"),
		spec("delete_midi_notes", "midi.legacy_delete_notes", "midi", "Delete MIDI notes using the legacy compatibility path.", RiskConfirm, true, true, true, true, "track_id", "clip_id"),
		spec("apply_midi_note_patch", "midi.apply_note_patch", "midi", "Apply a beat-based MIDI note patch to a clip.", RiskConfirm, true, true, true, true, "clip_id"),
		spec("analyze_midi_transformations", "midi.analyze_transformations", "midi", "Agent-local read-only analysis of transformation-family structure (repeat / sequence[chromatic|diatonic] / inversion / retrograde) in a MIDI clip's note sequence; returns bar-anchored findings with evidence refs and LLM context (bar fields require single-tempo music context).", RiskDirect, false, false, false, false, "clip_id"),
		// LESSONBANK-1 (505): read-only lesson question-bank loader. The triple
		// check (material gate / program-recomputed answer vs registered answer /
		// technique presence) runs fail-closed inside internal/lessonbank; this
		// card registers the catalog face only — harness dispatch wiring and the
		// /agent/lesson HTTP endpoints belong to the A-3 course-flow card.
		spec("lessonbank_load_bank", "lessonbank.load_bank", "lesson", "Read-only load and triple-check of a lesson question bank against its readings corpus: material gate (registered readings present), program-recomputed answer vs registered answer, and technique-presence check; returns per-question verdicts with rejection reasons. Never mutates project state and never accepts model-authored answers.", RiskDirect, false, false, false, false),

		spec("list_score_drafts", "score_draft.list", "midi", "List the project's unplaced score drafts (workbench drafts stored in the V2 agent store, never auto-placed on tracks). Each row carries display_name, note_count, container_length_beats, time_signature, tempo_bpm, and the reopen tri-state state=present/missing/integrity_mismatch plus divergence disclosures.", RiskDirect, false, false, false, false),
		spec("save_score_draft", "score_draft.save", "midi", "Save a score draft from the score workbench local buffer into the project's draft store. Args: display_name (required), time_signature (structured {numerator,denominator} or \"n/d\"), tempo_bpm (required > 0), container_length_beats (required, explicit, never derived from notes), notes (optional array of {pitch 0-127, start_beats >= 0, length_beats > 0, velocity 1-127 default 100}), optional asset_id (present = edit that draft in place keeping its identity), optional source_note. Zero notes with container_length_beats > 0 is a legal rest draft. Payload is encoded as a standard PPQ SMF; drafts never touch tracks.", RiskConfirm, false, false, true, false),
		spec("load_score_draft", "score_draft.load", "midi", "Load one score draft by asset_id (from list_score_drafts): returns the manifest record plus the decoded payload notes ({pitch, velocity, start_beats, length_beats}) and the SMF meta echo for the score workbench buffer. Read-only.", RiskDirect, false, false, false, false),
		spec("delete_score_draft", "score_draft.delete", "midi", "Delete one score draft by asset_id: removes its index row and payload file permanently. Deletion is explicit only — list_score_drafts never removes rows on its own.", RiskConfirm, false, false, true, false),
		spec("promote_score_draft", "score_draft.promote", "midi", "Explicitly promote one score draft onto a target track — the only draft-to-track path; drafts never auto-place (user ruling T9). Args: asset_id (required, from list_score_drafts), target_track_id or target_track_name (required, explicit; resolve names via track.list — ambiguous or missing names fail honestly, no focus autofill), optional start_beats (default 0 = track head, e.g. \"put it at the start of the melody track\"). Copy semantics (T3): the draft stays in the library and can be promoted again. Rest drafts (0 notes, container_length_beats > 0) promote through the insert_midi_clip empty-container path with the explicit container length (T4/R14); empty placeholders (container_length_beats = 0) refuse. Entries flagged unknown_fields or integrity mismatch refuse promotion (R12). Success requires the target clip read-back to match the manifest (note geometry pitch/start/length/velocity + clip length = container_length_beats); the receipt discloses the verified clip id (R13).", RiskConfirm, true, true, true, true),
		spec("export_midi", "midi.export", "midi", "Export the project's MIDI tracks/clips to file_path as a format-1 multi-track Standard MIDI File (.mid): one track chunk per MIDI track (track name, program, notes), tempo and time signature metas in the first chunk, clip offsets folded into absolute beat positions (start_seconds × tempo_bpm/60; requires a single constant tempo — otherwise refuses with tempo_basis_unavailable), PPQ default 480 (score-draft bridge convention), optional track_ids (default: all MIDI tracks; empty/note-less tracks are skipped and disclosed). Reads only existing kernel commands (get_project_state / get_midi_clip_notes); writes the file via temp-file-then-rename so failures never leave half-written output; classifications: invalid_args / fetch_failed / tempo_basis_unavailable / no_midi_track / path_unwritable. Never a project mutation.", RiskConfirm, false, false, true, false),

		// COMPOSITION-PLAN-BRIDGE-1 (495, C2): 作曲计划工具面（契约
		// COMPOSITION-PLAN-CONTRACT-1 §7.1）。save 与 save_score_draft 同档
		// （RiskConfirm，写持久资产但不触内核工程——MutatesProject=false，
		// 确认门来自 RequiresConfirmation）；修订协议不设硬门（裁定 T8=a），
		// 存储层的 ErrRevisionNoteRequired 是唯一约束。load/check 为
		// RiskDirect 只读；check 是 verification 不是 analysis（§5），结果
		// 只披露。桥接在 harness/composition_plan_bridge.go 与
		// harness/composition_plan_check.go（零内核改动）。
		spec("save_composition_plan", "composition_plan.save", "project", "Save the project's composition plan (one active prose-first plan per project; full replacement content each call). Args: brief_seed, goal {decision, rationale}, palette {decision, rationale, material_refs}, form_hypothesis {decision, rationale}, rules (3-5 explicit check tiers), open_questions (0-5), assumptions (0-4), first_move {text, sketch_ref}, hooks (0-5 structured checkable claims: interval_compare / transformation_present / property_window / structure_shape with unified draft/clip/track addressing), sketch_refs, optional revision_note, optional append_decisions. All-absent args are refused (rules bound — no empty plans). Revising an existing plan whose hooks changed substantively without revision_note is refused (the only revision gate, ruling T8=a); the note lands in the append-only decisions log. append_decisions appends entries to the decision log (contract §6 five kinds: plan_edit / music_edit / question_resolved / rejected_attempt / audition_feedback, each with a required summary and optional why / trigger / evidence_refs; at and revision are store-authored and refused) — append-only saves that change nothing else keep the revision number, and a revision_note's plan_edit entry lands after the appended entries. Every call still submits the full plan content. Plans live in the V2 agent store and never touch the kernel project.", RiskConfirm, false, false, true, false),
		spec("load_composition_plan", "composition_plan.load", "project", "Load the project's composition plan: full document (prose axes, rules, hooks, decisions log, revisions index) plus the reopen tri-state rows (present / missing / integrity_mismatch) and the plan.json soft-limit usage. Without a revision argument this is the current document; with revision=N the immutable snapshot of that revision (hash-verified, tampered snapshots refuse). A plan-less project is the honest empty state (present=false, nothing created). Read-only.", RiskDirect, false, false, false, false),
		spec("check_composition_plan", "score.plan_check", "project", "Verify the plan's registered hooks against the music (verification, not analysis: only re-derives claims the plan itself registered). Four hook kinds: interval_compare (edu judge registry: note_sequence_match / pitch_set_match / rhythm_match), transformation_present (edu transformation core), property_window (deterministic window metrics), structure_shape (project state metadata). Per-hook verdict held / broken / unverifiable; unverifiable always carries a reason; broken carries note-level localization; bar-window hooks pass the single-tempo/single-time-signature gate first (range_beats addressing never gated). Optional hook_ids filter and temporary addressing overrides (never persisted). Disclosure only: a broken hook blocks nothing and changes neither plan nor music (ruling T8=a). Draft-scope hooks run kernel-free; clip hooks need a kernel connection and come back unverifiable without one.", RiskDirect, false, false, false, false),

		spec("plugin_list_available", "plugin.list_available", "plugin", "List indexed plugins with loadable paths.", RiskDirect, false, false, false, false),
		spec("plugin_search", "plugin.search", "plugin", "Search indexed plugins and return loadable candidates.", RiskDirect, false, false, false, false),
		spec("plugin_semantic_build_index", "plugin.semantic_build_index", "plugin", "Build the local plugin semantic library from the indexed plugin list.", RiskConfirm, false, false, true, false),
		spec("plugin_semantic_search", "plugin.semantic_search", "plugin", "Search the local plugin semantic library by role, type, maker, or name.", RiskDirect, false, false, false, false),
		spec("plugin_semantic_get", "plugin.semantic_get", "plugin", "Read one local plugin semantic library entry.", RiskDirect, false, false, false, false),
		spec("scan_plugins", "plugin.scan", "plugin", "Scan plugin folders and refresh the indexed plugin list.", RiskConfirm, true, false, true, false),
		spec("instantiate_plugin", "plugin.instantiate", "plugin", "Instantiate a plugin on a track.", RiskConfirm, true, true, true, true, "track_id"),
		spec("select_plugin", "plugin.select", "plugin", "Select a plugin/rack node in the UI without changing the project.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("open_plugin_ui", "plugin.open", "plugin", "Open a plugin editor window.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("show_plugin_editor", "plugin.show_editor", "plugin", "Open a plugin editor window.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("get_plugin_parameters", "plugin.get_parameters", "plugin", "Read normalized plugin parameter values.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("set_plugin_param", "plugin.set_parameter", "plugin", setPluginParamCatalogDescription(), RiskUndoable, true, true, false, true, "track_id", "plugin_id", "param_id"),
		// SRC-PRESET-CHAT-WIRE-1 (461): the instrument-preset face.
		// preset.list enumerates the read-only Surge XT factory index
		// (instruments.FactoryIndex.FilterByClass) by instrument class /
		// keyword / category with the fail-honest degrade semantics of the
		// instruments package. preset.load drives the 459 runtime
		// transcription channel (get_plugin_parameters → typed write plan →
		// set_plugin_param with per-step read-back verification → project
		// save only after every step verified; a failed read-back stops the
		// load, saves nothing, and discloses the verified step count
		// honestly). RiskConfirm follows the 384/302 card precedent: the
		// confirmation gate covers the whole write+save sequence.
		// preset.current reads the session-recorded preset name (the kernel
		// parameter surface has no preset-name row; never loaded = honest
		// empty).
		presetListSpec(),
		presetLoadSpec(),
		presetCurrentSpec(),
		automationGetCurveSpec(),
		automationSetPointsSpec(),
		automationClearRegionSpec(),
		spec("plugin_grabber_explain_controls", "plugin_grabber.explain_controls", "plugin_grabber", "Build a compact AI-friendly context pack for one loaded plugin without filtering full parameters.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_inspect_compressor", "plugin_grabber.inspect_compressor", "plugin_grabber", "Read one loaded plugin and recover an identity-free broadband compressor stage/control-path topology. Returns generation-scoped control_ref values for every provable binding. Pure limiters and multiband compressors are rejected.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_apply_compressor_controls", "plugin_grabber.apply_compressor_controls", "plugin_grabber", "Atomically write explicit compressor controls addressed by generation-scoped control_ref, or restore a successful apply with its exact normalized restore_ref. Accepts physical dB, ratio, ms, percent, measured display values, or exact enum labels only. Every field is a hard requirement; stale refs, unavailable domains, unit mismatches, side effects, and readback failures reject and restore the full preimage. Returns exact, quantized, or rejected.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("plugin_grabber_inspect_limiter", "plugin_grabber.inspect_limiter", "plugin_grabber", "Read one loaded plugin and recover identity-free, independently provable limiter stages. Maximizers are accepted only through a proved limiter stage; clippers, broadband compressors, and multiband dynamics remain separate boundaries. Returns generation-scoped control_ref values.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_inspect_de_esser", "plugin_grabber.inspect_de_esser", "plugin_grabber", "Read one loaded plugin and recover an identity-free frequency-selective sibilance reduction stage from threshold/reduction and detector-frequency structure. Broadband compressors, gates/expanders, limiters, clippers, multiband, and spectral dynamics are rejected unless an independently separable De-esser stage is proven. Returns generation-scoped control_ref values; this v1 tool is read-only.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_apply_de_esser_controls", "plugin_grabber.apply_de_esser_controls", "plugin_grabber", "Atomically write explicit De-esser controls addressed by generation-scoped control_ref, or restore a successful apply with its exact normalized restore_ref. Accepts threshold/reduction dB, detector frequency Hz, timing ms, percent mix, measured display values, or exact reachable enum labels. Detection semantics, auxiliary stages, stale refs, unavailable domains, unit mismatches, side effects, and readback failures reject and restore the full preimage.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("plugin_grabber_inspect_spectral_dynamics", "plugin_grabber.inspect_spectral_dynamics", "plugin_grabber", "Read one loaded plugin and recover an identity-free spectral field plus shared global dynamics law. Dynamic EQ, multiband, de-esser, limiter, clipper, and broadband-compressor surfaces remain fail-closed; unresolved spectral surfaces return an inspect boundary. This v1 tool is read-only and does not expose controller refs.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_apply_limiter_controls", "plugin_grabber.apply_limiter_controls", "plugin_grabber", "Atomically write explicit limiter controls addressed by generation-scoped control_ref, or restore a successful apply with its exact normalized restore_ref. Accepts dB, ms, percent, measured display values, or exact enum labels. Stale refs, unavailable domains, unit mismatches, side effects, and readback failures reject and restore the full preimage.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("plugin_grabber_inspect_gate_expander", "plugin_grabber.inspect_gate_expander", "plugin_grabber", "Read one loaded plugin and recover an identity-free single shared hard-gate or provably downward-expanding stage. Requires threshold, attenuation range, state timing, and gate or direction evidence. MIDI trigger and multichannel detector capabilities remain fail-closed. Returns generation-scoped control_ref values only for supported bindings.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_apply_gate_expander_controls", "plugin_grabber.apply_gate_expander_controls", "plugin_grabber", "Atomically write explicit gate/expander controls addressed by generation-scoped control_ref, or restore a successful apply with its exact normalized restore_ref. Accepts dB, expansion ratio, ms, detector frequency, percent, measured display values, or exact reachable enum labels. Direction changes are restricted to proved Gate or downward Expander labels.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("plugin_grabber_inspect_transient_shaper", "plugin_grabber.inspect_transient_shaper", "plugin_grabber", "Read one loaded plugin and recover an identity-free signed transient-envelope stage. Requires paired signed attack/sustain amounts or a signed transient range with detector/timing structure; compressor, gate, limiter, multiband, spectral, and clipper boundaries remain fail-closed. Auxiliary limiter stages are never owned by this tool.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_apply_transient_shaper_controls", "plugin_grabber.apply_transient_shaper_controls", "plugin_grabber", "Atomically write explicit transient-shaper controls addressed by generation-scoped control_ref, or restore a successful apply with its exact normalized restore_ref. Accepts signed dB/percent amounts, ms timing, detector frequency, percent mix, measured display values, or exact reachable enum labels. Mode remaps are rejected until re-inspection; auxiliary limiter and clipper controls are never writable through this tool.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("plugin_grabber_inspect_multiband", "plugin_grabber.inspect_multiband", "plugin_grabber", "Read one loaded plugin and recover an identity-free filterbank with strictly ordered crossovers and repeated multiband dynamics cells. Requires at least two complete cells with operating-point, gain/transfer, and timing evidence; sidechain EQ, dynamic EQ, de-essers, spectral dynamics, and multiband maximizer stages remain fail-closed. Returns generation-scoped control_ref values.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_apply_multiband_controls", "plugin_grabber.apply_multiband_controls", "plugin_grabber", "Atomically write explicit multiband controls addressed by generation-scoped control_ref, or restore a successful apply with its exact normalized restore_ref. Accepts crossover Hz, dB, ratio, ms, percent, measured display values, or exact reachable enum labels. All crossover targets are validated as one strictly ordered set before any write; invalid ordering produces zero writes.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("plugin_grabber_inspect_reverb", "plugin_grabber.inspect_reverb", "plugin_grabber", "Read one loaded plugin and recover an identity-free reverb stage from parameter-proved decay-time evidence (decay/size/length wording). Pre-delay, character, and wet-balance bindings extend the stage; delay/compressor/limiter/gate/multiband/de-esser surfaces remain separate boundaries. Returns generation-scoped control_ref values.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_apply_reverb_controls", "plugin_grabber.apply_reverb_controls", "plugin_grabber", "Atomically write explicit reverb controls addressed by generation-scoped control_ref, or restore a successful apply with its exact normalized restore_ref. Accepts seconds, milliseconds, percent, measured display values, or exact enum labels. Stale refs, unavailable domains, unit mismatches, side effects, and readback failures reject and restore the full preimage.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("plugin_grabber_inspect_delay", "plugin_grabber.inspect_delay", "plugin_grabber", "Read one loaded plugin and recover an identity-free delay stage from parameter-proved echo-time evidence (time/delay time/sync wording). Feedback, character, and wet-balance bindings extend the stage; reverb/compressor/limiter/gate/multiband/de-esser surfaces remain separate boundaries. Returns generation-scoped control_ref values.", RiskDirect, false, false, false, false, "track_id", "plugin_id"),
		spec("plugin_grabber_apply_delay_controls", "plugin_grabber.apply_delay_controls", "plugin_grabber", "Atomically write explicit delay controls addressed by generation-scoped control_ref, or restore a successful apply with its exact normalized restore_ref. Accepts milliseconds, seconds, percent, measured display values, or exact enum labels. Stale refs, unavailable domains, unit mismatches, side effects, and readback failures reject and restore the full preimage.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("plugin_grabber_apply_eq_edits", "plugin_grabber.apply_eq_edits", "plugin_grabber", "Atomically apply one or more generic static EQ edits from acoustic fields. Supports Bell, Low/High Shelf, Low/High Cut and upsert/modify/disable/remove/undo. All edits are planned from one live topology snapshot, explicit fields are hard requirements, activation writes run last, every touched parameter is freshly read back, and any failure restores the full preimage. Returns exact/quantized/rejected plus control_ref and operation_ref.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("plugin_grabber_set_eq_point", "plugin_grabber.set_eq_point", "plugin_grabber", "Compatibility adapter for one atomic EQ upsert. Set one Bell/Shelf/Cut section by freq_hz and optional gain_db, q, shape, and slope_db_per_oct. Explicit fields are hard requirements; unsupported fields reject before writing. Prefer plugin_grabber.apply_eq_edits for new callers.", RiskUndoable, true, true, false, true, "track_id", "plugin_id"),
		spec("delete_plugin", "plugin.delete", "plugin", "Delete a plugin instance.", RiskConfirm, true, true, true, true, "track_id", "plugin_id"),
		spec("move_plugin", "plugin.move", "plugin", "Move a plugin instance.", RiskConfirm, true, true, true, true, "track_id", "plugin_id"),

		spec("rack_add_node", "rack.add_node", "rack", "Load a plugin as a graph rack node.", RiskConfirm, true, true, true, true, "track_id"),
		spec("rack_connect_pins", "rack.connect_pins", "rack", "Connect rack pins.", RiskConfirm, true, true, true, true),
		spec("rack_remove_connection", "rack.remove_connection", "rack", "Remove a rack connection.", RiskConfirm, true, true, true, true),
		spec("rack_set_node_clip_scope", "rack.set_node_clip_scope", "rack", "Set rack node clip scope.", RiskConfirm, true, true, true, true),
		spec("rack_add_edge", "rack.add_edge", "rack", "Connect rack edge alias.", RiskConfirm, true, true, true, true),
		spec("rack_remove_edge", "rack.remove_edge", "rack", "Remove rack edge alias.", RiskConfirm, true, true, true, true),
		spec("control_add_node", "plugin_create_control_graph_node", "plugin_grabber", "Create a control graph node.", RiskConfirm, true, true, true, true),
		spec("control_update_node", "control.update_node", "control", "Update a control graph node.", RiskConfirm, true, true, true, true),
		spec("control_remove_node", "control.remove_node", "control", "Remove a control graph node.", RiskConfirm, true, true, true, true),
		spec("control_add_macro", "plugin_map_macro_to_params", "plugin_grabber", "Create a new macro control only when the user asks to create a new macro.", RiskConfirm, true, true, true, true, "track_id"),
		spec("control_rename_macro", "control.rename_macro", "control", "Rename an existing macro control by macro_id or visible macro name.", RiskUndoable, true, true, false, true),
		spec("control_add_binding", "control.add_binding", "control", "Bind an existing macro/control to a plugin parameter; use an existing macro_id from macro_refs or available_macro_controls.", RiskConfirm, true, true, true, true),
		spec("control_update_binding", "control.update_binding", "control", "Update a control binding.", RiskConfirm, true, true, true, true),
		spec("control_remove_binding", "control.remove_binding", "control", "Remove a control binding.", RiskConfirm, true, true, true, true),
		spec("control_set_node_value", "control.set_node_value", "control", "Set a control node value.", RiskUndoable, true, true, false, true),
		spec("control_set_macro_values", "control.set_macro_values", "control", "Set macro values.", RiskUndoable, true, true, false, true),
		spec("aigc_register_job", "assets.register_job", "assets", "Register an AIGC job with the project.", RiskUndoable, true, true, false, true),
		spec("bridge_ingest_generated_asset", "assets.ingest_generated_asset", "assets", "Ingest a generated asset into the project.", RiskConfirm, true, true, true, true),
		spec("switch_asset_take", "assets.switch_take", "assets", "Switch the active generated asset take.", RiskConfirm, true, true, true, true),
		spec("set_async_ghost_state", "assets.set_async_ghost_state", "assets", "Set async ghost asset state.", RiskUndoable, true, true, false, true),
		spec("start_render", "render.start", "render", "Start an offline render job.", RiskConfirm, true, false, true, false),
		spec("cancel_render", "render.cancel", "render", "Cancel the current render job.", RiskDirect, false, false, false, false),
		spec("render_profile_bind", "render.profile.bind", "render", "Bind one completed render (kernel render job id) to exactly one delivery loudness profile (e.g. builtin:apple_music). One render one profile; rebinding to a different profile is rejected. Only renders whose telemetry reached terminal status ready can be bound.", RiskDirect, true, false, false, false),
		spec("render_profile_list", "render.profile.list", "render", "List render-to-delivery-profile bindings with assertion semantics (loudness target bands, not one-sided thresholds; unresolvable bindings stay visible) and the available built-in delivery profiles.", RiskDirect, false, false, false, false),
		spec("loudness_watch_configure", "loudness.watch.configure", "render", "Configure the project-level loudness watch (agent runtime state; no kernel write). All params optional: omitted keys keep current values, omitting enabled never flips the switch. profile_source is builtin:<id> (ebu_r128 / aes_td1004 / apple_music / spotify / gy_282_2014) or custom with an explicit threshold object (integrated_lufs band, true_peak_max_dbtp, optional short_term/momentary maxima); unknown ids and invalid thresholds fail closed with the offending field named. trigger_mode: after_processing (default) | periodic (periodic_interval_seconds >= 60, default 300) | realtime (stored as requested, but reports unavailable reason=no_realtime_producer because no realtime loudness producer exists yet).", RiskDirect, true, false, false, false),
		spec("loudness_watch_status", "loudness.watch.status", "render", "Read-only loudness watch disclosure: effective config, realtime availability (unavailable/no_realtime_producer when realtime mode is configured), restore-drop counter, and recorded verdicts (empty until the watch trigger wiring lands).", RiskDirect, false, false, false, false),
		spec("genapi_generate", "gen.generate", "gen", "Generate audio through a configured generation-API provider (unified adapter template: user fills provider dialect/base_url/api_key/model in the genapi provider config). Submit, poll and download are one call; artifacts land on disk and, when track_id is given, ride the existing assets.ingest_generated_asset path onto the timeline as candidate takes. The yue_local dialect (local YuE2 engine) takes an ABC dialect score via abc or clip_id (deterministic MIDI->dialect conversion from the student melody clip), maps the user prompt verbatim into the style channel when style_tags is empty, rests the Vocal voice for instrumental requests, protects the student abc/style/lyrics from provider extra_params overlays, and starts the engine per the provider engine config when configured and down — the reply carries the dispatched request summary (what actually reached the engine). Errors come back classified (auth/quota/rate_limit/provider/timeout/network/response_parse).", RiskConfirm, true, false, true, true),
		spec("genapi_jobs_start", "gen.jobs.start", "gen", "Start a background generation job (same conditioning + generation + optional ingest pipeline as gen.generate, non-blocking): returns a job_id immediately; submit/poll/download run on a background goroutine and progress, dispatched request summary and artifact paths publish through gen.jobs.status. Each job archives the version record — original student MIDI notes, source dialect score head, dispatched request, replay + audio paths — under the genapi jobs dir; two versions of the same score are two jobs (the local engine serves one candidate per request).", RiskConfirm, true, false, true, true),
		spec("genapi_jobs_status", "gen.jobs.status", "gen", "Read one generation job's live state (starting/preparing/running/done/failed), dispatched request summary, conditioning actions, status trail and artifact paths; failed jobs carry the classified error.", RiskDirect, false, false, false, false),
		spec("genapi_jobs_list", "gen.jobs.list", "gen", "List generation job versions (id, state, style, audio/replay artifact paths, source note counts, timestamps) from the persisted archive; survives agent restarts.", RiskDirect, false, false, false, false),
		spec("genapi_providers", "gen.providers", "gen", "List configured generation-API providers (id, dialect, base_url, model, auth style, key presence) with the config path; never echoes api keys.", RiskDirect, false, false, false, false),
	}
	return withDefaultBindingSpecs(specs)
}

func withDefaultBindingSpecs(specs []CommandSpec) []CommandSpec {
	for i := range specs {
		switch specs[i].CommandName {
		case "add_track", "add_audio_track":
			specs[i].ProducedBindings = []BindingSpec{
				{Key: "last_created_track", Kind: "track", ResultKeys: []string{"track_id", "id", "item_id"}},
				{Key: "active_work_target_track", Kind: "track", ResultKeys: []string{"track_id", "id", "item_id"}},
			}
		case "folder_track.create":
			specs[i].ProducedBindings = []BindingSpec{
				{Key: "last_created_folder_track", Kind: "track", ResultKeys: []string{"folder_track_id", "track_id", "id", "item_id"}},
			}
		case "track.move_to_folder":
			specs[i].ConsumedBindings = []BindingSpec{
				{Key: "target_track", Kind: "track", Arg: "track_id"},
				{Key: "target_folder_track", Kind: "track", Arg: "folder_track_id"},
			}
		case "folder_track.set_routing_bus_enabled":
			specs[i].ConsumedBindings = []BindingSpec{{Key: "target_folder_track", Kind: "track", Arg: "folder_track_id"}}
		case "project.apply_track_organization":
			specs[i].ProducedBindings = []BindingSpec{
				{Key: "last_created_folder_track", Kind: "track", ResultKeys: []string{"created_folder_ids", "folder_track_id", "track_id", "id"}},
			}
		case "track.group.create":
			specs[i].ProducedBindings = []BindingSpec{
				{Key: "last_created_track_group", Kind: "track_group", ResultKeys: []string{"group_id", "id"}},
				{Key: "active_work_target_track_group", Kind: "track_group", ResultKeys: []string{"group_id", "id"}},
			}
		case "track.group.update", "track.group.set_members", "track.group.delete", "track.group.apply_control":
			specs[i].ConsumedBindings = []BindingSpec{{Key: "target_track_group", Kind: "track_group", Arg: "group_id"}}
		case "create_midi_clip", "insert_midi_clip", "import_midi_to_track", "import_audio", "import_media_to_track", "add_audio_clip":
			specs[i].ConsumedBindings = []BindingSpec{{Key: "target_track", Kind: "track", Arg: "track_id"}}
			specs[i].ProducedBindings = []BindingSpec{
				{Key: "last_created_clip", Kind: "clip", ResultKeys: []string{"clip_id", "id", "item_id"}},
				{Key: "active_work_target_clip", Kind: "clip", ResultKeys: []string{"clip_id", "id", "item_id"}},
			}
		case "project.import_folder_as_stems", "project.import_audio_files":
			specs[i].ProducedBindings = []BindingSpec{
				{Key: "last_created_track", Kind: "track", ResultKeys: []string{"last_created_track_id", "track_id", "id", "item_id"}},
				{Key: "last_created_clip", Kind: "clip", ResultKeys: []string{"last_created_clip_id", "clip_id", "id", "item_id"}},
			}
		case "rack_add_node", "instantiate_plugin":
			specs[i].ConsumedBindings = []BindingSpec{{Key: "target_track", Kind: "track", Arg: "track_id"}}
			specs[i].ProducedBindings = []BindingSpec{
				{Key: "last_loaded_plugin", Kind: "plugin", ResultKeys: []string{"plugin_id", "plugin_item_id", "node_id", "item_id", "id"}},
				{Key: "active_work_target_plugin", Kind: "plugin", ResultKeys: []string{"plugin_id", "plugin_item_id", "node_id", "item_id", "id"}},
			}
		}
	}
	specs = append(specs,
		spec("lesson_status", "lesson.status", "lesson", "课程教学环：读当前乐局会话状态与摘要（只读，走课程引擎）。", RiskDirect, false, false, false, false),
		spec("lesson_enter_quiz", "lesson.enter_quiz", "lesson", "课程教学环：学生在对话中同意做小测验后，把当前知识点从讲解推进到测验（teach→main）。", RiskDirect, false, false, false, false),
		spec("lesson_summary", "lesson.summary", "lesson", "课程教学环：读课程摘要（只读）。", RiskDirect, false, false, false, false),
	)
	return specs
}
