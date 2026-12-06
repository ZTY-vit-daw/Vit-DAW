package contextruntime

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/llm"
	"vit-daw-agent/internal/planner"
)

func fixedOptions() Options {
	return Options{
		RecentTurns:            4,
		RecentTraceEvents:      4,
		MaxTextRunes:           80,
		MaxListItems:           5,
		SkipPluginSemanticLoad: true,
		Now: func() time.Time {
			return time.Date(2026, 5, 30, 10, 0, 0, 0, time.UTC)
		},
	}
}

func TestBuildCompactsLongConversationAndKeepsRecentTurns(t *testing.T) {
	var history []llm.Message
	for i := 0; i < 12; i++ {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		history = append(history, llm.Message{Role: role, Content: strings.Repeat("turn", 30) + string(rune('A'+i))})
	}
	snap := Build(Input{ConversationID: "chat_1", Conversation: history}, fixedOptions())
	if snap.SchemaVersion != SchemaVersion {
		t.Fatalf("schema = %q", snap.SchemaVersion)
	}
	if len(snap.RecentTurns) != 4 {
		t.Fatalf("recent turns = %d", len(snap.RecentTurns))
	}
	if snap.ConversationSummary["message_count"] != 12 || snap.ConversationSummary["omitted_message_count"] != 8 {
		t.Fatalf("summary = %+v", snap.ConversationSummary)
	}
	if !strings.Contains(snap.RecentTurns[0].Content, "<truncated>") {
		t.Fatalf("recent content should be compacted: %q", snap.RecentTurns[0].Content)
	}
}

func TestBuildSummarizesToolResultsWithoutDroppingIDs(t *testing.T) {
	trace := []planner.TraceEvent{
		{
			Kind: "tool_result",
			ToolResult: &planner.ToolResult{
				ToolCallID: "tool_1",
				Tool:       "workspace.read_file",
				Status:     "error",
				Error:      "permission denied",
				Result: map[string]any{
					"track_id":  "track_7",
					"plugin_id": "plugin_a",
					"file_path": "D:/Vit_DAW/huge.txt",
					"content":   strings.Repeat("x", 400),
				},
			},
		},
	}
	snap := Build(Input{GoalTrace: trace}, fixedOptions())
	if len(snap.ToolResultSummary) != 1 {
		t.Fatalf("tool summaries = %+v", snap.ToolResultSummary)
	}
	row := snap.ToolResultSummary[0]
	for key, want := range map[string]any{"tool_call_id": "tool_1", "tool": "workspace.read_file", "status": "error", "error": "permission denied"} {
		if row[key] != want {
			t.Fatalf("%s = %v want %v in %+v", key, row[key], want, row)
		}
	}
	important, ok := row["important_fields"].(map[string]any)
	if !ok || important["track_id"] != "track_7" || important["plugin_id"] != "plugin_a" {
		t.Fatalf("important fields = %+v", row["important_fields"])
	}
	if snap.GoalTraceSummary["error_count"] != 1 {
		t.Fatalf("trace summary = %+v", snap.GoalTraceSummary)
	}
	if snap.DAWSemanticSummary["recent_execution_result"] == nil {
		t.Fatalf("daw semantic summary missing recent execution result: %+v", snap.DAWSemanticSummary)
	}
}

func TestTraceSummaryIncludesPlanItemsAndVerification(t *testing.T) {
	trace := []planner.TraceEvent{
		{
			Kind: "tool_call",
			ToolCall: &planner.ToolCall{
				ID:         "call_1",
				Tool:       "plugin.load_to_rack",
				PlanItemID: "load_eq",
				Args:       map[string]any{"track_id": "track_1", "plugin_path": `C:\TDR Nova.vst3`},
			},
		},
		{
			Kind: "verification",
			Verification: &planner.VerificationResult{
				ToolCallID:    "call_1",
				PlanItemID:    "load_eq",
				Tool:          "plugin.load_to_rack",
				CommandName:   "rack_add_node",
				Status:        "verified",
				Postcondition: "rack_node_present",
				Message:       "observed rack node",
				Evidence:      map[string]any{"observed_node_id": "node_1"},
			},
		},
		{
			Kind:      "plan_update",
			PlanItems: []planner.PlanItem{{ID: "load_eq", Description: "Load EQ", Status: "completed", Evidence: "observed rack node"}},
		},
	}
	snap := Build(Input{GoalTrace: trace}, fixedOptions())
	events, ok := snap.GoalTraceSummary["recent_events"].([]map[string]any)
	if !ok || len(events) != 3 {
		t.Fatalf("recent events = %+v", snap.GoalTraceSummary["recent_events"])
	}
	call := events[0]["tool_call"].(map[string]any)
	if call["plan_item_id"] != "load_eq" {
		t.Fatalf("tool call missing plan item id: %+v", call)
	}
	verification := events[1]["verification"].(map[string]any)
	if verification["status"] != "verified" || verification["plan_item_id"] != "load_eq" {
		t.Fatalf("verification missing fields: %+v", verification)
	}
	items := events[2]["plan_items"].([]map[string]any)
	if len(items) != 1 || items[0]["status"] != "completed" {
		t.Fatalf("plan items missing fields: %+v", items)
	}
	if snap.RecentGoalContext["recent_verification"] == nil || snap.RecentGoalContext["plan_steps"] == nil {
		t.Fatalf("recent goal context missing plan/verification: %+v", snap.RecentGoalContext)
	}
}

func TestRecentGoalContextInheritanceStaysSingleLevelAndBounded(t *testing.T) {
	opts := fixedOptions()
	pending := planner.ToolCall{
		ID:         "call_load",
		Tool:       "plugin.load_to_rack",
		PlanItemID: "load_compressor",
		Args:       map[string]any{"track_id": "track_1", "plugin_path": `C:\Pro-C 2.vst3`},
	}
	first := Build(Input{
		PlanItems:       []planner.PlanItem{{ID: "load_compressor", Description: "Load compressor", Status: "pending"}},
		PendingToolCall: &pending,
		ExecutionMemory: map[string]any{"active_work_target_track_id": "track_1"},
		RecentObservation: map[string]any{
			"observation_id": "obs_1",
			"target_ref":     map[string]any{"kind": "track", "id": "track_1"},
		},
	}, opts)

	previous := first.Map()
	var baselineSize int
	for generation := 0; generation < 6; generation++ {
		next := Build(Input{PreviousSnapshot: previous}, opts)
		data, err := json.Marshal(next)
		if err != nil {
			t.Fatalf("marshal generation %d: %v", generation, err)
		}
		if count := strings.Count(string(data), `"inherited_recent_goal_context"`); count != 1 {
			t.Fatalf("generation %d nested inherited context count = %d: %s", generation, count, data)
		}
		if generation == 0 {
			baselineSize = len(data)
		} else if len(data) > baselineSize+128 {
			t.Fatalf("generation %d snapshot grew from %d to %d bytes", generation, baselineSize, len(data))
		}

		inherited, ok := next.RecentGoalContext["inherited_recent_goal_context"].(map[string]any)
		if !ok {
			t.Fatalf("generation %d inherited context = %#v", generation, next.RecentGoalContext)
		}
		for _, key := range []string{"plan_steps", "pending_confirmation", "execution_memory", "recent_observation"} {
			if inherited[key] == nil {
				t.Fatalf("generation %d lost %s: %#v", generation, key, inherited)
			}
		}
		if inherited["inherited_recent_goal_context"] != nil {
			t.Fatalf("generation %d retained recursive context: %#v", generation, inherited)
		}
		previous = next.Map()
	}
}

func TestRecentGoalContextInheritanceDropsUnknownFields(t *testing.T) {
	snap := Build(Input{PreviousSnapshot: map[string]any{
		"recent_goal_context": map[string]any{
			"execution_memory":           map[string]any{"active_work_target_track_id": "track_1"},
			"unbounded_internal_payload": strings.Repeat("x", 10000),
			"inherited_recent_goal_context": map[string]any{
				"recent_observation": map[string]any{"observation_id": "obs_1"},
				"unknown_nested":     strings.Repeat("y", 10000),
			},
		},
	}}, fixedOptions())

	inherited := snap.RecentGoalContext["inherited_recent_goal_context"].(map[string]any)
	if inherited["execution_memory"] == nil || inherited["recent_observation"] == nil {
		t.Fatalf("allowed inherited fields missing: %#v", inherited)
	}
	if inherited["unbounded_internal_payload"] != nil || inherited["unknown_nested"] != nil {
		t.Fatalf("unknown inherited fields leaked: %#v", inherited)
	}
}

func TestToolImportantFieldsAreDeterministic(t *testing.T) {
	opts := fixedOptions()
	opts.MaxListItems = 2
	result := planner.ToolResult{
		ToolCallID: "tool_1",
		Tool:       "workspace.read_file",
		Status:     "ok",
		Result: map[string]any{
			"z_track_id":  "track_z",
			"a_clip_id":   "clip_a",
			"m_plugin_id": "plugin_m",
			"content":     strings.Repeat("x", 400),
		},
	}
	var first string
	for i := 0; i < 25; i++ {
		snap := Build(Input{ToolResults: []planner.ToolResult{result}}, opts)
		important := snap.ToolResultSummary[0]["important_fields"]
		b, err := json.Marshal(important)
		if err != nil {
			t.Fatalf("marshal important fields: %v", err)
		}
		if first == "" {
			first = string(b)
			continue
		}
		if string(b) != first {
			t.Fatalf("important fields changed: first=%s next=%s", first, string(b))
		}
	}
	if first != `{"a_clip_id":"clip_a","m_plugin_id":"plugin_m"}` {
		t.Fatalf("important fields = %s", first)
	}
}

func TestSelectionArtifactsArePromptSafe(t *testing.T) {
	opts := fixedOptions()
	opts.MaxListItems = 2
	snap := Build(Input{Context: map[string]any{
		"artifacts": []map[string]any{
			{
				"id":       "art_1",
				"kind":     "audio",
				"title":    "lead.wav",
				"path":     `E:\BaiduNetdiskDownload\sattelites\lead.wav`,
				"metadata": map[string]any{"sample_rate": 48000, "channels": 2},
				"summary":  "Audio file, duration 120.00s",
			},
			{
				"id":       "art_2",
				"kind":     "audio",
				"title":    "bass.wav",
				"path":     `E:\BaiduNetdiskDownload\sattelites\bass.wav`,
				"metadata": map[string]any{"sample_rate": 48000, "channels": 2},
				"summary":  "Audio file, duration 120.00s",
			},
			{
				"id":       "art_3",
				"kind":     "audio",
				"title":    "drums.wav",
				"path":     `E:\BaiduNetdiskDownload\sattelites\drums.wav`,
				"metadata": map[string]any{"sample_rate": 48000, "channels": 2},
				"summary":  "Audio file, duration 120.00s",
			},
		},
	}}, opts)
	data, err := json.Marshal(snap.CurrentSelection)
	if err != nil {
		t.Fatalf("marshal selection: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, `"artifact_count":3`) || !strings.Contains(text, `"artifacts_omitted_count":1`) {
		t.Fatalf("selection missing artifact catalog summary: %s", text)
	}
	if strings.Contains(text, "BaiduNetdiskDownload") || strings.Contains(text, "metadata") || strings.Contains(text, "drums.wav") {
		t.Fatalf("selection leaked prompt-heavy artifact details: %s", text)
	}
}

func TestSelectionKeepsSelectedClipRanges(t *testing.T) {
	snap := Build(Input{Context: map[string]any{
		"selected_clip_ranges": []any{
			map[string]any{
				"range_id":                 "range_1",
				"clip_id":                  "clip_a",
				"track_id":                 "track_1",
				"start_seconds":            2.0,
				"end_seconds":              3.5,
				"duration_seconds":         1.5,
				"clip_local_start_seconds": 0.5,
				"clip_local_end_seconds":   2.0,
				"source":                   "range_tool_drag",
			},
		},
		"selected_clip_range_count": 1,
	}}, fixedOptions())
	if snap.CurrentSelection["selected_clip_range_count"] != 1 {
		t.Fatalf("selection lost range count: %+v", snap.CurrentSelection)
	}
	ranges, ok := snap.CurrentSelection["selected_clip_ranges"].([]map[string]any)
	if !ok || len(ranges) != 1 {
		t.Fatalf("selection lost ranges: %+v", snap.CurrentSelection["selected_clip_ranges"])
	}
	if ranges[0]["clip_id"] != "clip_a" || ranges[0]["duration_seconds"] != 1.5 {
		t.Fatalf("range summary = %+v", ranges[0])
	}
}

func TestToolResultPreviewBudgetSummarizesLargeNestedPayload(t *testing.T) {
	opts := fixedOptions()
	opts.MaxPreviewBytes = 1200
	rows := make([]any, 0, 8)
	for i := 0; i < 8; i++ {
		row := map[string]any{"id": fmt.Sprintf("param_%d", i)}
		for j := 0; j < 40; j++ {
			row[fmt.Sprintf("field_%02d", j)] = "verbose parameter field " + strings.Repeat("x", 80)
		}
		rows = append(rows, row)
	}
	snap := Build(Input{ToolResults: []planner.ToolResult{{
		ToolCallID: "tool_1",
		Tool:       "plugin.get_parameters",
		Status:     "ok",
		Result: map[string]any{
			"track_id":         "track_7",
			"plugin_id":        "plugin_a",
			"plugin_name":      "TDR Nova",
			"parameter_count":  len(rows),
			"parameter_values": rows,
		},
	}}}, opts)
	row := snap.ToolResultSummary[0]
	preview, ok := row["result_preview"].(map[string]any)
	if !ok {
		t.Fatalf("result preview = %+v", row["result_preview"])
	}
	if preview["preview_omitted"] == nil || preview["track_id"] != "track_7" || preview["plugin_id"] != "plugin_a" {
		t.Fatalf("large preview summary lost key fields: %+v", preview)
	}
	raw, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > 2500 || strings.Contains(string(raw), "verbose parameter field") {
		t.Fatalf("large tool result leaked into summary len=%d text=%s", len(raw), string(raw))
	}
}

func TestPluginContextPackKeepsCountsAndDropsFullParameterList(t *testing.T) {
	pack := map[string]any{
		"schema_version":      "plugin_grabber_context_pack.v1",
		"context_strategy":    "summary_first_full_parameters_available",
		"track_id":            "track_7",
		"plugin_id":           "plugin_a",
		"plugin_name":         "TDR Nova",
		"parameters_retained": true,
		"parameter_count":     42,
		"quick_controls": []any{
			map[string]any{"param_id": "threshold", "label": "Threshold", "display_group": "Dynamics", "normalized_role": "comp_threshold"},
		},
		"groups": []any{
			map[string]any{"name": "Dynamics", "parameter_count": 12, "sample_param_ids": []any{"threshold"}},
		},
		"role_summary": []any{
			map[string]any{"normalized_role": "comp_threshold", "parameter_count": 3},
		},
		"parameters": []any{
			map[string]any{"id": "threshold"},
			map[string]any{"id": "ratio"},
		},
	}
	snap := Build(Input{PluginContextPack: pack}, fixedOptions())
	if snap.PluginContextSummary["parameter_count"] != 42 || snap.PluginContextSummary["parameters_retained"] != true {
		t.Fatalf("plugin context summary = %+v", snap.PluginContextSummary)
	}
	if _, ok := snap.PluginContextSummary["parameters"]; ok {
		t.Fatalf("full parameters leaked into snapshot: %+v", snap.PluginContextSummary)
	}
	if len(snap.Warnings) == 0 || !strings.Contains(snap.Warnings[0], "full parameters") {
		t.Fatalf("expected full parameter warning, got %+v", snap.Warnings)
	}
}

func TestSelectionDAWAndSemanticSummaryAreStable(t *testing.T) {
	semantic := map[string]any{
		"index_exists": true,
		"index_path":   "D:/index.json",
		"type_counts":  map[string]any{"eq": 2},
	}
	snap := Build(Input{
		Context: map[string]any{
			"selected_track_id":  "track_7",
			"selected_clip_ids":  []any{"clip_a", "clip_b"},
			"selected_plugin_id": "plugin_a",
			"playhead_seconds":   12.5,
		},
		State: map[string]any{
			"initialized":  true,
			"project_path": "D:/song.vit",
			"tracks": []any{
				map[string]any{
					"track_id":   "track_7",
					"track_name": "Lead",
					"clips":      []any{map[string]any{"id": "clip_a", "name": "MIDI"}},
					"plugins":    []any{map[string]any{"plugin_id": "plugin_a", "plugin_name": "TDR Nova"}},
				},
			},
		},
		PluginSemanticSummary: semantic,
	}, fixedOptions())
	if snap.CurrentSelection["selected_track_id"] != "track_7" || len(snap.CurrentSelection["selected_clip_ids"].([]string)) != 2 {
		t.Fatalf("selection = %+v", snap.CurrentSelection)
	}
	if snap.DAWStateSummary["project_path"] != "D:/song.vit" {
		t.Fatalf("daw summary = %+v", snap.DAWStateSummary)
	}
	if snap.DAWSemanticSummary["current_selection"] == nil || snap.DAWSemanticSummary["visible_tracks"] == nil || snap.DAWSemanticSummary["clip_time_ranges"] == nil {
		t.Fatalf("daw semantic summary = %+v", snap.DAWSemanticSummary)
	}
	loaded, ok := snap.DAWStateSummary["loaded_plugins"].([]map[string]any)
	if !ok || len(loaded) != 1 || loaded[0]["plugin_id"] != "plugin_a" {
		t.Fatalf("loaded plugins = %+v", snap.DAWStateSummary["loaded_plugins"])
	}
	lib, ok := snap.PluginContextSummary["semantic_library"].(map[string]any)
	if !ok || lib["index_exists"] != true {
		t.Fatalf("semantic library = %+v", snap.PluginContextSummary)
	}
}

func TestDAWSummaryIncludesRackNodesAsLoadedPlugins(t *testing.T) {
	snap := Build(Input{
		State: map[string]any{
			"initialized": true,
			"tracks": []any{
				map[string]any{
					"track_id":   "track_7",
					"track_name": "Lead",
					"plugins":    []any{map[string]any{"plugin_item_id": "rack_1", "name": "New Rack"}},
					"rack": map[string]any{
						"rack_item_id": "rack_1",
						"nodes": []any{
							map[string]any{"node_id": "nova_1", "name": "TDR Nova", "template_role": "eq", "zone_id": "Z3"},
							map[string]any{"node_id": "verb_1", "name": "ValhallaSupermassive", "template_role": "reverb", "zone_id": "Z3"},
						},
					},
				},
			},
		},
	}, fixedOptions())
	tracks := snap.DAWStateSummary["tracks"].([]map[string]any)
	if tracks[0]["rack_node_count"] != 2 {
		t.Fatalf("track summary did not include rack nodes: %+v", tracks[0])
	}
	loaded := snap.DAWStateSummary["loaded_plugins"].([]map[string]any)
	var sawNova, sawVerb bool
	for _, row := range loaded {
		if row["plugin_name"] == "TDR Nova" && row["source"] == "rack_node" {
			sawNova = true
		}
		if row["plugin_name"] == "ValhallaSupermassive" && row["source"] == "rack_node" {
			sawVerb = true
		}
	}
	if !sawNova || !sawVerb {
		t.Fatalf("loaded plugins should include rack nodes: %+v", loaded)
	}
}

func TestSnapshotJSONLPersistenceRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent_context_snapshots.jsonl")
	snap := Build(Input{ConversationID: "chat_1", UserText: "hello"}, fixedOptions())
	if _, err := json.Marshal(snap.Map()); err != nil {
		t.Fatalf("snapshot map must be JSON serializable: %v", err)
	}
	if err := AppendJSONL(path, snap); err != nil {
		t.Fatalf("append snapshot: %v", err)
	}
	next := Build(Input{ConversationID: "chat_2", UserText: "world"}, fixedOptions())
	if err := AppendJSONL(path, next); err != nil {
		t.Fatalf("append second snapshot: %v", err)
	}
	all, err := ReadJSONL(path, 0)
	if err != nil {
		t.Fatalf("read snapshots: %v", err)
	}
	if len(all) != 2 || all[0].ConversationID != "chat_1" || all[1].ConversationID != "chat_2" {
		t.Fatalf("snapshots = %+v", all)
	}
	limited, err := ReadJSONL(path, 1)
	if err != nil {
		t.Fatalf("read limited snapshots: %v", err)
	}
	if len(limited) != 1 || limited[0].ConversationID != "chat_2" {
		t.Fatalf("limited snapshots = %+v", limited)
	}
}

// ---- W02-A1b：bounded lesson context (additive field) ----

func TestBuildProjectsBoundedLessonContext(t *testing.T) {
	// fixedOptions keeps MaxTextRunes=80 / MaxListItems=5: the lesson contract
	// has its own bounds and must not be squeezed by generic compaction.
	opts := fixedOptions()
	allowed := make([]string, 0, 10)
	for i := 0; i < 10; i++ {
		allowed = append(allowed, fmt.Sprintf("write_cmd_%d", i))
	}
	assets := make([]map[string]any, 0, 10)
	for i := 0; i < 10; i++ {
		assets = append(assets, map[string]any{
			"id": fmt.Sprintf("asset_%d", i), "kind": "midi_reference",
			"file": "assets/theme_twinkle_v0.mid", "sha256": strings.Repeat("a", 64),
		})
	}
	cardTitle := strings.Repeat("课", LessonContextTitleMaxRunes+60)
	nodeTitle := strings.Repeat("读", LessonContextTitleMaxRunes+60)
	nodeGoal := strings.Repeat("目", LessonContextGoalMaxRunes+100)
	payload := map[string]any{
		"schema_version": "bogus.schema.never.trusted",
		"card": map[string]any{
			"id":    "first-run-twinkle",
			"title": cardTitle,
			"story": strings.Repeat("s", 20000),
		},
		"node": map[string]any{
			"id": "n1_read_and_fix", "title": nodeTitle, "goal": nodeGoal,
			"hint_ladder": []any{"hidden hint rung"},
		},
		"assets":        assets,
		"selected_clip": map[string]any{"clip_id": "c_take_second", "track_id": "track_1"},
		"allowed":       allowed,
		"truncated":     false,
		// Design-source and notes channels must never survive the projection.
		"design_v1_yaml": "schema_version: vit.level_card.v0\nnodes: []\n",
		"notes":          []any{map[string]any{"pitch": 60, "start": 0.0, "length": 1.0}},
	}
	input := map[string]any{LessonContextKey: payload}

	snap := Build(Input{Context: input}, opts)
	if snap.LessonContext == nil {
		t.Fatalf("lesson context not projected")
	}
	card, _ := snap.LessonContext["card"].(map[string]any)
	if card["id"] != "first-run-twinkle" {
		t.Fatalf("card id = %v", card["id"])
	}
	if got := len([]rune(fmt.Sprint(card["title"]))); got != LessonContextTitleMaxRunes {
		t.Fatalf("card title runes = %d want %d", got, LessonContextTitleMaxRunes)
	}
	node, _ := snap.LessonContext["node"].(map[string]any)
	if node["id"] != "n1_read_and_fix" {
		t.Fatalf("node id = %v", node["id"])
	}
	if got := len([]rune(fmt.Sprint(node["title"]))); got != LessonContextTitleMaxRunes {
		t.Fatalf("node title runes = %d want %d", got, LessonContextTitleMaxRunes)
	}
	if got := len([]rune(fmt.Sprint(node["goal"]))); got != LessonContextGoalMaxRunes {
		t.Fatalf("node goal runes = %d want %d", got, LessonContextGoalMaxRunes)
	}
	assetRows, ok := snap.LessonContext["assets"].([]map[string]any)
	if !ok || len(assetRows) != LessonContextMaxItems {
		t.Fatalf("assets = %+v", snap.LessonContext["assets"])
	}
	for _, row := range assetRows {
		if row["file"] != nil || row["sha256"] != nil {
			t.Fatalf("asset row leaked file/sha: %+v", row)
		}
	}
	allowedRows, ok := snap.LessonContext["allowed"].([]string)
	if !ok || len(allowedRows) != LessonContextMaxItems || allowedRows[0] != "write_cmd_0" {
		t.Fatalf("allowed = %+v", snap.LessonContext["allowed"])
	}
	clip, _ := snap.LessonContext["selected_clip"].(map[string]any)
	if clip["clip_id"] != "c_take_second" || clip["track_id"] != "track_1" {
		t.Fatalf("selected_clip = %+v", clip)
	}
	if snap.LessonContext["schema_version"] != LessonContextSchemaVersion {
		t.Fatalf("schema_version = %v", snap.LessonContext["schema_version"])
	}
	if snap.LessonContext["truncated"] != true {
		t.Fatalf("truncated = %v (expected true after bounds)", snap.LessonContext["truncated"])
	}

	// Map()/JSON are the model- and audit-visible projections.
	mapped, ok := snap.Map()["lesson_context"].(map[string]any)
	if !ok || mapped["schema_version"] != LessonContextSchemaVersion {
		t.Fatalf("Map() lost lesson_context: %v", snap.Map()["lesson_context"])
	}
	js := snap.JSON()
	if !strings.Contains(js, "\"lesson_context\"") {
		t.Fatalf("snapshot JSON missing lesson_context: %s", js)
	}
	for _, forbidden := range []string{"design_v1_yaml", "hint_ladder", "theme_twinkle_v0.mid", "sha256", "bogus.schema"} {
		if strings.Contains(js, forbidden) {
			t.Fatalf("snapshot JSON leaked %q: %s", forbidden, js)
		}
	}
	if strings.Contains(js, strings.Repeat("s", 200)) {
		t.Fatalf("snapshot JSON leaked the unbounded story field")
	}
	if strings.Contains(js, "\"notes\"") {
		t.Fatalf("snapshot JSON leaked the notes table")
	}

	// Clone, not alias: later request mutation must not rewrite the snapshot,
	// and snapshot mutation must not rewrite the caller's payload.
	payload["card"].(map[string]any)["title"] = "mutated-after-build"
	if got := snap.LessonContext["card"].(map[string]any)["title"]; got == "mutated-after-build" {
		t.Fatalf("snapshot aliases the request payload")
	}
	snap.LessonContext["node"].(map[string]any)["goal"] = "snapshot-mutation"
	if nodeGoal != strings.Repeat("目", LessonContextGoalMaxRunes+100) {
		t.Fatalf("snapshot aliases caller maps")
	}
}

func TestBuildOmitsLessonContextWithoutKey(t *testing.T) {
	snap := Build(Input{ConversationID: "chat_legacy"}, fixedOptions())
	if snap.LessonContext != nil {
		t.Fatalf("lesson context present without key: %+v", snap.LessonContext)
	}
	if _, ok := snap.Map()["lesson_context"]; ok {
		t.Fatalf("Map() contains empty lesson_context")
	}
	if strings.Contains(snap.JSON(), "lesson_context") {
		t.Fatalf("JSON contains empty lesson_context: %s", snap.JSON())
	}
	// Empty / non-map / content-free payloads must not create the additive field.
	for name, value := range map[string]any{
		"empty":       map[string]any{},
		"wrong_type":  "not-a-map",
		"no_contract": map[string]any{"design_v1_yaml": "x"},
	} {
		next := Build(Input{Context: map[string]any{LessonContextKey: value}}, fixedOptions())
		if next.LessonContext != nil {
			t.Fatalf("%s payload produced lesson_context: %+v", name, next.LessonContext)
		}
	}
}

func TestLessonContextLegacySnapshotRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent_context_snapshots.jsonl")
	snap := Build(Input{Context: map[string]any{LessonContextKey: map[string]any{
		"card": map[string]any{"id": "first-run-twinkle", "title": "一个旋律的变奏"},
	}}}, fixedOptions())
	if err := AppendJSONL(path, snap); err != nil {
		t.Fatalf("append snapshot: %v", err)
	}
	legacy := "{\"schema_version\":\"vit_context_snapshot.v1\",\"conversation_id\":\"legacy_conversation\",\"created_at\":\"2026-01-01T00:00:00Z\"}"
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatalf("open snapshots: %v", err)
	}
	if _, err := f.WriteString(legacy + "\n"); err != nil {
		t.Fatalf("write legacy snapshot: %v", err)
	}
	_ = f.Close()

	all, err := ReadJSONL(path, 0)
	if err != nil {
		t.Fatalf("read snapshots: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("snapshots = %d", len(all))
	}
	if all[0].LessonContext == nil || all[0].LessonContext["card"] == nil {
		t.Fatalf("new snapshot lost lesson context on round trip: %+v", all[0].LessonContext)
	}
	if all[1].ConversationID != "legacy_conversation" || all[1].LessonContext != nil {
		t.Fatalf("legacy snapshot decode = %+v", all[1])
	}

	// A pre-field JSON document decodes without error and keeps the field out
	// of every subsequent serialization (omitempty compatibility).
	var decoded Snapshot
	if err := json.Unmarshal([]byte(legacy), &decoded); err != nil {
		t.Fatalf("legacy JSON must stay decodable: %v", err)
	}
	if decoded.LessonContext != nil {
		t.Fatalf("legacy JSON produced lesson_context: %+v", decoded.LessonContext)
	}
	again, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("marshal legacy snapshot: %v", err)
	}
	if strings.Contains(string(again), "lesson_context") {
		t.Fatalf("legacy reserialization grew lesson_context: %s", again)
	}
}

func TestDefaultSnapshotPathFindsVitAppFromNestedWorkdir(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "agent"), 0o755); err != nil {
		t.Fatalf("mkdir agent: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "agent", "go.mod"), []byte("module test\n"), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	nested := filepath.Join(root, "VitApp", "Workspace")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir workspace: %v", err)
	}
	old, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(old)
	})
	if err := os.Chdir(nested); err != nil {
		t.Fatalf("chdir nested: %v", err)
	}
	// darwin temp roots sit behind a symlink (/var -> /private/var) that the
	// chdir already resolved, so build the expectation from the resolved
	// directory; on EvalSymlinks failure the raw path compares unchanged.
	resolved := nested
	if evaluated, err := filepath.EvalSymlinks(nested); err == nil {
		resolved = evaluated
	}
	want := filepath.Join(resolved, "Logs", "agent_context_snapshots.jsonl")
	if got := DefaultSnapshotPath(); got != want {
		t.Fatalf("DefaultSnapshotPath() = %q want %q", got, want)
	}
}

// ---- COMPOSITION-PLAN-INJECT-1: bounded composition plan context (additive field, contract §4.1) ----

func compositionPlanOverlongPayload() map[string]any {
	// Overlong but below the total budget: every section re-applies its own
	// bound, sections keep contract order, and rationale / addressing columns
	// must never survive the projection.
	rules := make([]map[string]any, 0, 3)
	for i := 0; i < 3; i++ {
		rules = append(rules, map[string]any{
			"rule_id":   fmt.Sprintf("rule_%d", i+1),
			"text":      strings.Repeat("规", 250),
			"rationale": strings.Repeat("理", 250),
			"check":     "hook",
		})
	}
	hooks := make([]map[string]any, 0, 2)
	for i := 0; i < 2; i++ {
		hooks = append(hooks, map[string]any{
			"hook_id":    fmt.Sprintf("hook_%d", i+1),
			"kind":       "property_window",
			"claim":      strings.Repeat("断", 200),
			"binds_rule": fmt.Sprintf("rule_%d", i+1),
			"target": map[string]any{
				"scope": "draft", "draft_asset_id": "draft_a1b2c3d4e5f60718",
				"range_beats": []any{0.0, 32.0},
			},
			"params": map[string]any{"min_pitch": 60.0},
		})
	}
	decisions := make([]map[string]any, 0, 2)
	for i := 0; i < 2; i++ {
		decisions = append(decisions, map[string]any{
			"revision": i + 1,
			"kind":     "plan_edit",
			"summary":  strings.Repeat("决", 250),
			"why":      strings.Repeat("因", 250),
			"trigger":  "before first_move",
		})
	}
	return map[string]any{
		"schema_version":  "bogus.schema.never.trusted",
		"plan_id":         "plan_3f9a21c04b7d5e82",
		"revision":        2,
		"goal":            strings.Repeat("目", 700),
		"goal_rationale":  strings.Repeat("的", 700),
		"palette":         strings.Repeat("彩", 100),
		"palette_rationale": strings.Repeat("源", 100),
		"form_hypothesis": strings.Repeat("构", 100),
		"rules":           rules,
		"open_questions": []map[string]any{
			{"question_id": "q_1", "text": strings.Repeat("问", 100)},
			{"question_id": "q_2", "text": strings.Repeat("题", 100)},
		},
		"assumptions": []map[string]any{{"text": strings.Repeat("设", 100)}},
		"first_move":  strings.Repeat("始", 100),
		"hooks":       hooks,
		"decisions":   decisions,
		"bar_addressing": "range_bars 锚定要求恒定 tempo 与单一拍号；任一不满足，bar 类 hook 一律 unverifiable。",
	}
}

func TestBuildProjectsBoundedCompositionPlanContext(t *testing.T) {
	payload := compositionPlanOverlongPayload()
	snap := Build(Input{Context: map[string]any{CompositionPlanContextKey: payload}}, fixedOptions())
	if snap.CompositionPlanContext == nil {
		t.Fatalf("composition plan context not projected")
	}
	plan := snap.CompositionPlanContext
	if plan["plan_id"] != "plan_3f9a21c04b7d5e82" {
		t.Fatalf("plan_id = %v", plan["plan_id"])
	}
	if plan["revision"] != 2 {
		t.Fatalf("revision = %v", plan["revision"])
	}
	if got := len([]rune(fmt.Sprint(plan["goal"]))); got != CompositionPlanDecisionMaxRunes {
		t.Fatalf("goal runes = %d want %d", got, CompositionPlanDecisionMaxRunes)
	}
	if got := fmt.Sprint(plan["palette"]); got != strings.Repeat("彩", 100) {
		t.Fatalf("palette = %q", got)
	}
	if got := fmt.Sprint(plan["form_hypothesis"]); got != strings.Repeat("构", 100) {
		t.Fatalf("form_hypothesis = %q", got)
	}
	ruleRows, ok := plan["rules"].([]map[string]any)
	if !ok || len(ruleRows) != 3 {
		t.Fatalf("rules = %+v", plan["rules"])
	}
	if got := len([]rune(fmt.Sprint(ruleRows[0]["text"]))); got != CompositionPlanRuleTextMaxRunes {
		t.Fatalf("rule text runes = %d want %d", got, CompositionPlanRuleTextMaxRunes)
	}
	if ruleRows[0]["rule_id"] != "rule_1" || ruleRows[0]["check"] != "hook" {
		t.Fatalf("rule row = %+v", ruleRows[0])
	}
	questionRows, ok := plan["open_questions"].([]map[string]any)
	if !ok || len(questionRows) != 2 || questionRows[0]["question_id"] != "q_1" {
		t.Fatalf("open_questions = %+v", plan["open_questions"])
	}
	assumptions, ok := plan["assumptions"].([]string)
	if !ok || len(assumptions) != 1 || assumptions[0] != strings.Repeat("设", 100) {
		t.Fatalf("assumptions = %+v", plan["assumptions"])
	}
	if got := fmt.Sprint(plan["first_move"]); got != strings.Repeat("始", 100) {
		t.Fatalf("first_move = %q", got)
	}
	hookRows, ok := plan["hooks"].([]map[string]any)
	if !ok || len(hookRows) != 2 {
		t.Fatalf("hooks = %+v", plan["hooks"])
	}
	if got := len([]rune(fmt.Sprint(hookRows[0]["claim"]))); got != CompositionPlanHookClaimMaxRunes {
		t.Fatalf("hook claim runes = %d want %d", got, CompositionPlanHookClaimMaxRunes)
	}
	if hookRows[0]["hook_id"] != "hook_1" || hookRows[0]["kind"] != "property_window" || hookRows[0]["binds_rule"] != "rule_1" {
		t.Fatalf("hook row = %+v", hookRows[0])
	}
	decisionRows, ok := plan["decisions"].([]map[string]any)
	if !ok || len(decisionRows) != 2 {
		t.Fatalf("decisions = %+v", plan["decisions"])
	}
	if got := len([]rune(fmt.Sprint(decisionRows[0]["summary"]))); got != CompositionPlanDecisionSummaryMaxRunes {
		t.Fatalf("decision summary runes = %d want %d", got, CompositionPlanDecisionSummaryMaxRunes)
	}
	if plan["truncated"] != true {
		t.Fatalf("truncated = %v (expected true after section bounds)", plan["truncated"])
	}

	// The model- and audit-visible projection keeps every rationale column,
	// every addressing detail and the unbounded payloads out.
	js := snap.JSON()
	for _, forbidden := range []string{
		"rationale",
		"draft_a1b2c3d4e5f60718", "draft_asset_id", "range_beats", "scope",
		"params", "min_pitch", "judge",
		"trigger",
		strings.Repeat("目", 700), strings.Repeat("规", 250), strings.Repeat("断", 200), strings.Repeat("决", 250),
	} {
		if strings.Contains(js, forbidden) {
			t.Fatalf("snapshot JSON leaked %q", forbidden)
		}
	}
	if _, ok := snap.Map()["composition_plan_context"]; !ok {
		t.Fatalf("Map() lost composition_plan_context")
	}

	// Clone, not alias: later request mutation must not rewrite the snapshot.
	payload["goal"] = "mutated-after-build"
	if got := fmt.Sprint(snap.CompositionPlanContext["goal"]); strings.HasPrefix(got, "mutated") {
		t.Fatalf("snapshot aliases the request payload")
	}
	payload["hooks"].([]map[string]any)[0]["hook_id"] = "mutated-hook"
	if got := snap.CompositionPlanContext["hooks"].([]map[string]any)[0]["hook_id"]; got == "mutated-hook" {
		t.Fatalf("snapshot aliases hook rows")
	}
}

func TestBuildCompositionPlanContextTotalBudgetDropsSections(t *testing.T) {
	// Saturate every section: the total (≈7k runes) exceeds the 4000 budget,
	// so whole sections must drop lowest-priority-first and the cut must be
	// disclosed. Identity and the three axis decisions stay.
	rules := make([]map[string]any, 0, 5)
	for i := 0; i < 5; i++ {
		rules = append(rules, map[string]any{
			"rule_id": fmt.Sprintf("rule_%d", i+1), "text": strings.Repeat("规", 240), "check": "manual_ear",
		})
	}
	questions := make([]map[string]any, 0, 3)
	for i := 0; i < 3; i++ {
		questions = append(questions, map[string]any{"question_id": fmt.Sprintf("q_%d", i+1), "text": strings.Repeat("问", 200)})
	}
	assumptions := make([]map[string]any, 0, 4)
	for i := 0; i < 4; i++ {
		assumptions = append(assumptions, map[string]any{"text": strings.Repeat("设", 160)})
	}
	hooks := make([]map[string]any, 0, 5)
	for i := 0; i < 5; i++ {
		hooks = append(hooks, map[string]any{
			"hook_id": fmt.Sprintf("hook_%d", i+1), "kind": "structure_shape",
			"claim": strings.Repeat("断", 160), "binds_rule": fmt.Sprintf("rule_%d", i+1),
		})
	}
	decisions := make([]map[string]any, 0, 5)
	for i := 0; i < 5; i++ {
		decisions = append(decisions, map[string]any{"revision": i + 1, "kind": "plan_edit", "summary": strings.Repeat("决", 200)})
	}
	payload := map[string]any{
		"schema_version": "x", "plan_id": "plan_3f9a21c04b7d5e82", "revision": 7,
		"goal": strings.Repeat("目", 600), "palette": strings.Repeat("彩", 600), "form_hypothesis": strings.Repeat("构", 600),
		"rules": rules, "open_questions": questions, "assumptions": assumptions,
		"first_move": strings.Repeat("始", 300), "hooks": hooks, "decisions": decisions,
		"bar_addressing": "range_bars 锚定要求恒定 tempo 与单一拍号。",
	}
	snap := Build(Input{Context: map[string]any{CompositionPlanContextKey: payload}}, fixedOptions())
	plan := snap.CompositionPlanContext
	if plan == nil {
		t.Fatalf("composition plan context not projected")
	}
	if plan["plan_id"] != "plan_3f9a21c04b7d5e82" || plan["revision"] != 7 {
		t.Fatalf("identity rows dropped: plan_id=%v revision=%v", plan["plan_id"], plan["revision"])
	}
	if plan["goal"] == nil || plan["palette"] == nil || plan["form_hypothesis"] == nil || plan["rules"] == nil {
		t.Fatalf("high-priority sections dropped: %+v", plan)
	}
	if compositionPlanTotalRunes(plan) > CompositionPlanTotalMaxRunes {
		t.Fatalf("total budget exceeded after drops: %d", compositionPlanTotalRunes(plan))
	}
	if plan["truncated"] != true {
		t.Fatalf("truncated = %v (expected true after budget drops)", plan["truncated"])
	}
	// The dropped set must be a prefix of the deterministic drop order: when a
	// section survived, every lower-priority section survived too.
	droppedUntil := len(compositionPlanDropOrder)
	for i, key := range compositionPlanDropOrder {
		if _, ok := plan[key]; ok {
			droppedUntil = i
			break
		}
	}
	for i, key := range compositionPlanDropOrder {
		_, present := plan[key]
		if i < droppedUntil && present {
			t.Fatalf("drop order violated: %q survived although %q was dropped", key, compositionPlanDropOrder[droppedUntil])
		}
		if i >= droppedUntil && !present {
			t.Fatalf("drop order violated: %q missing although %q survived", key, compositionPlanDropOrder[droppedUntil])
		}
	}
	if droppedUntil == len(compositionPlanDropOrder) {
		t.Fatalf("no section dropped although the block was over budget")
	}
}

func TestBuildOmitsCompositionPlanContextWithoutKey(t *testing.T) {
	snap := Build(Input{ConversationID: "chat_legacy"}, fixedOptions())
	if snap.CompositionPlanContext != nil {
		t.Fatalf("composition plan context present without key: %+v", snap.CompositionPlanContext)
	}
	if _, ok := snap.Map()["composition_plan_context"]; ok {
		t.Fatalf("Map() contains empty composition_plan_context")
	}
	if strings.Contains(snap.JSON(), "composition_plan_context") {
		t.Fatalf("JSON contains empty composition_plan_context: %s", snap.JSON())
	}
	// Empty / non-map / identity-only payloads must not create the additive field.
	for name, value := range map[string]any{
		"empty":         map[string]any{},
		"wrong_type":    "not-a-map",
		"no_contract":   map[string]any{"design_v1_yaml": "x"},
		"identity_only": map[string]any{"schema_version": "x"},
	} {
		next := Build(Input{Context: map[string]any{CompositionPlanContextKey: value}}, fixedOptions())
		if next.CompositionPlanContext != nil {
			t.Fatalf("%s payload produced composition_plan_context: %+v", name, next.CompositionPlanContext)
		}
	}
}

func TestBuildCompositionPlanContextWarningKeepsFieldAbsent(t *testing.T) {
	// Corrupt plan files arrive as warning-only payloads from the chat leg:
	// the additive field stays absent and the warning lands in Warnings.
	snap := Build(Input{Context: map[string]any{CompositionPlanContextKey: map[string]any{
		"warning": "compositionplans: plan.json is corrupt",
	}}}, fixedOptions())
	if snap.CompositionPlanContext != nil {
		t.Fatalf("warning payload produced composition_plan_context: %+v", snap.CompositionPlanContext)
	}
	if len(snap.Warnings) != 1 || !strings.Contains(snap.Warnings[0], "plan.json is corrupt") {
		t.Fatalf("warnings = %+v", snap.Warnings)
	}
	js := snap.JSON()
	if strings.Contains(js, "composition_plan_context") {
		t.Fatalf("warning payload leaked composition_plan_context: %s", js)
	}
	if !strings.Contains(js, "plan.json is corrupt") {
		t.Fatalf("warning not disclosed in snapshot JSON: %s", js)
	}
}

func TestCompositionPlanContextLegacySnapshotRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent_context_snapshots.jsonl")
	snap := Build(Input{Context: map[string]any{CompositionPlanContextKey: map[string]any{
		"plan_id": "plan_3f9a21c04b7d5e82", "revision": 2, "goal": "16 小节短曲",
	}}}, fixedOptions())
	if err := AppendJSONL(path, snap); err != nil {
		t.Fatalf("append snapshot: %v", err)
	}
	legacy := "{\"schema_version\":\"vit_context_snapshot.v1\",\"conversation_id\":\"legacy_conversation\",\"created_at\":\"2026-01-01T00:00:00Z\"}"
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatalf("open snapshots: %v", err)
	}
	if _, err := f.WriteString(legacy + "\n"); err != nil {
		t.Fatalf("write legacy snapshot: %v", err)
	}
	_ = f.Close()

	all, err := ReadJSONL(path, 0)
	if err != nil {
		t.Fatalf("read snapshots: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("snapshots = %d", len(all))
	}
	if all[0].CompositionPlanContext == nil || all[0].CompositionPlanContext["plan_id"] != "plan_3f9a21c04b7d5e82" {
		t.Fatalf("new snapshot lost composition plan context on round trip: %+v", all[0].CompositionPlanContext)
	}
	if all[1].ConversationID != "legacy_conversation" || all[1].CompositionPlanContext != nil {
		t.Fatalf("legacy snapshot decode = %+v", all[1])
	}

	// A pre-field JSON document decodes without error and keeps the field out
	// of every subsequent serialization (omitempty compatibility, AGENTS §11).
	var decoded Snapshot
	if err := json.Unmarshal([]byte(legacy), &decoded); err != nil {
		t.Fatalf("legacy JSON must stay decodable: %v", err)
	}
	if decoded.CompositionPlanContext != nil {
		t.Fatalf("legacy JSON produced composition_plan_context: %+v", decoded.CompositionPlanContext)
	}
	again, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("marshal legacy snapshot: %v", err)
	}
	if strings.Contains(string(again), "composition_plan_context") {
		t.Fatalf("legacy reserialization grew composition_plan_context: %s", again)
	}
}
