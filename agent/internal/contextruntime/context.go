package contextruntime

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"vit-daw-agent/internal/llm"
	"vit-daw-agent/internal/planner"
	"vit-daw-agent/internal/pluginsemantics"
)

const SchemaVersion = "vit_context_snapshot.v1"

// W02-A1b lesson overlay contract. The lesson context is additive context,
// never a design-source channel: the snapshot boundary re-applies these bounds
// and the field stays omitempty so old snapshots keep their exact JSON.
const (
	// LessonContextKey is the request-context key carrying the bounded lesson
	// projection written by the chat leg.
	LessonContextKey = "edu_jam_lesson_context"
	// LessonContextSchemaVersion is the lesson payload schema this projection
	// recognizes; the snapshot always stamps the contract version it enforces.
	LessonContextSchemaVersion = "vit.edu_jam.lesson_context.v1"
	// LessonContextTitleMaxRunes bounds card.id/title and node.title.
	LessonContextTitleMaxRunes = 200
	// LessonContextGoalMaxRunes bounds node.goal.
	LessonContextGoalMaxRunes = 500
	// LessonContextMaxItems bounds assets and write-boundary allow entries.
	LessonContextMaxItems = 8
	// LESSON-CONTEXT-PROJECTION-1 (542)：teach / latest_result 有界投影上限
	// （与 chat 侧 builder 的 lessonTeaching* 上限同值；投影边界重申一遍并
	// 记 truncated）。schema 仍为 vit.edu_jam.lesson_context.v1 的 additive
	// 可选键：旧消费者忽略未知键，缺新键的旧载荷往返不增键。
	LessonContextTeachTextMaxRunes  = 1200
	LessonContextTeachListMaxItems  = 8
	LessonContextTeachLineMaxRunes  = 200
	LessonContextLatestReasonsMax   = 3
	LessonContextLatestTextMaxRunes = 200
)

// COMPOSITION-PLAN-INJECT-1 composition plan overlay contract (contract
// COMPOSITION-PLAN-CONTRACT-1 §4.1, rulings T3/T6). The plan context is
// additive context, independent of the lesson overlay (§4.2: the two omitempty
// fields never merge or derive from each other); the snapshot boundary
// re-applies these bounds and the field stays omitempty so plan-less
// snapshots keep their exact JSON bytes. Rationale columns never enter the
// projection — the full plan text stays reachable through the load tool face
// (card 495), not through the context budget.
const (
	// CompositionPlanContextKey is the request-context key carrying the
	// bounded composition plan projection written by the chat leg.
	CompositionPlanContextKey = "composition_plan_context"
	// CompositionPlanContextSchemaVersion is the plan payload schema this
	// projection recognizes; the snapshot always stamps the contract version
	// it enforces.
	CompositionPlanContextSchemaVersion = "vit.composition_plan.context.v0"
	// Section bounds (contract §4.1 proposal values, ruling T6).
	CompositionPlanDecisionMaxRunes        = 600 // goal / palette / form decisions
	CompositionPlanRulesMaxItems           = 5
	CompositionPlanRuleTextMaxRunes        = 240
	CompositionPlanOpenQuestionsMaxItems   = 3 // latest 3 (supervisor supplement)
	CompositionPlanQuestionMaxRunes        = 200
	CompositionPlanAssumptionsMaxItems     = 4
	CompositionPlanAssumptionMaxRunes      = 160
	CompositionPlanFirstMoveMaxRunes       = 300
	CompositionPlanHooksMaxItems           = 5
	CompositionPlanHookClaimMaxRunes       = 160
	CompositionPlanDecisionsMaxItems       = 5
	CompositionPlanDecisionSummaryMaxRunes = 200
	// CompositionPlanTotalMaxRunes bounds the whole injection block. Over
	// budget drops whole sections lowest-priority-first (identity rows never)
	// and sets truncated=true — never a silent cut.
	CompositionPlanTotalMaxRunes = 4000
)

// 537 LEGAME-PERSONA-1（返工 R2，539 §8.1）：lesson persona overlay contract。
// 与 lesson_context / composition_plan_context 同型的 additive 位——旧快照无该
// 字段时 omitempty 保持 JSON 逐字节不变（旧状态缺省语义=无画像）；快照边界重申
// 有界截断（防手改 persona.json 越界），内容截断记 truncated。
const (
	// LessonPersonaContextKey is the request-context key carrying the bounded
	// lesson persona projection written by the chat leg.
	LessonPersonaContextKey = "lesson_persona"
	// LessonPersonaSchemaVersion is the persona payload schema this projection
	// recognizes; the snapshot always stamps the contract version it enforces.
	LessonPersonaSchemaVersion = "vit.lesson_persona.v1"
	// LessonPersonaAddressMaxRunes bounds both display addresses.
	LessonPersonaAddressMaxRunes = 16
	// LessonPersonaTextMaxRunes bounds the persona description.
	LessonPersonaTextMaxRunes = 160
)

type Options struct {
	RecentTurns             int
	RecentTraceEvents       int
	MaxTextRunes            int
	MaxListItems            int
	MaxPreviewBytes         int
	Now                     func() time.Time
	SkipPluginSemanticLoad  bool
	PluginSemanticIndexPath string
}

type Input struct {
	ConversationID        string
	GoalID                string
	RunID                 string
	UserText              string
	GoalSummary           string
	Conversation          []llm.Message
	GoalTrace             []planner.TraceEvent
	Context               map[string]any
	State                 map[string]any
	ToolResults           []planner.ToolResult
	PluginContextPack     map[string]any
	PluginSemanticSummary map[string]any
	ProjectHistorySummary map[string]any
	PlanItems             []planner.PlanItem
	PendingToolCall       *planner.ToolCall
	PendingToolQueue      []planner.ToolCall
	ExecutionMemory       map[string]any
	RecentObservation     map[string]any
	ProjectChange         map[string]any
	PreviousSnapshot      map[string]any
}

type Snapshot struct {
	SchemaVersion         string           `json:"schema_version"`
	CreatedAt             string           `json:"created_at,omitempty"`
	ConversationID        string           `json:"conversation_id,omitempty"`
	GoalID                string           `json:"goal_id,omitempty"`
	RunID                 string           `json:"run_id,omitempty"`
	UserText              string           `json:"user_text,omitempty"`
	GoalSummary           string           `json:"goal_summary,omitempty"`
	ConversationSummary   map[string]any   `json:"conversation_summary"`
	GoalTraceSummary      map[string]any   `json:"goal_trace_summary,omitempty"`
	RecentTurns           []llm.Message    `json:"recent_turns,omitempty"`
	CurrentSelection      map[string]any   `json:"current_selection"`
	DAWStateSummary       map[string]any   `json:"daw_state_summary"`
	DAWSemanticSummary    map[string]any   `json:"daw_semantic_summary,omitempty"`
	RecentGoalContext     map[string]any   `json:"recent_goal_context,omitempty"`
	ProjectChange         map[string]any   `json:"project_change,omitempty"`
	ProjectHistorySummary map[string]any   `json:"project_history_summary,omitempty"`
	PluginContextSummary  map[string]any   `json:"plugin_context_summary,omitempty"`
	LessonContext          map[string]any   `json:"lesson_context,omitempty"`
	LessonPersonaContext   map[string]any   `json:"lesson_persona,omitempty"`
	CompositionPlanContext map[string]any   `json:"composition_plan_context,omitempty"`
	ToolResultSummary     []map[string]any `json:"tool_result_summary,omitempty"`
	Warnings              []string         `json:"warnings,omitempty"`
}

func Build(in Input, opts Options) Snapshot {
	opts = normalizeOptions(opts)
	now := opts.Now()
	recentTurns, conversationSummary := summarizeConversation(in.Conversation, opts)
	goalTraceSummary, toolResultSummary := summarizeTrace(in.GoalTrace, opts)
	for _, result := range in.ToolResults {
		toolResultSummary = append(toolResultSummary, summarizeToolResult(result, opts))
	}
	if len(toolResultSummary) > opts.MaxListItems {
		toolResultSummary = toolResultSummary[len(toolResultSummary)-opts.MaxListItems:]
	}

	selection := summarizeSelection(in.Context, opts)
	dawStateSummary := summarizeDAWState(in.State, opts)
	projectHistorySummary := summarizeProjectHistory(in.ProjectHistorySummary, in.State, opts)
	pluginContextSummary := map[string]any{}
	warnings := []string{}

	pack := findPluginContextPack(in.PluginContextPack, in.Context, in.State)
	if pack == nil {
		for _, event := range in.GoalTrace {
			if event.ToolResult != nil && event.ToolResult.Result != nil {
				pack = findPluginContextPack(event.ToolResult.Result)
				if pack != nil {
					break
				}
			}
		}
	}
	if pack != nil {
		var packWarnings []string
		pluginContextSummary, packWarnings = summarizePluginContextPack(pack, opts)
		warnings = append(warnings, packWarnings...)
	}

	semantic := cloneMap(in.PluginSemanticSummary)
	if len(semantic) == 0 && !opts.SkipPluginSemanticLoad {
		semantic = LoadPluginSemanticSummary(opts.PluginSemanticIndexPath, opts.MaxListItems)
	}
	if len(semantic) > 0 {
		if pluginContextSummary == nil {
			pluginContextSummary = map[string]any{}
		}
		pluginContextSummary["semantic_library"] = semantic
	}
	if len(pluginContextSummary) == 0 {
		pluginContextSummary = nil
	}
	if len(in.PreviousSnapshot) > 0 {
		goalTraceSummary["inherited_snapshot"] = summarizeInheritedSnapshot(in.PreviousSnapshot)
	}
	dawSemanticSummary := summarizeDAWSemantic(selection, dawStateSummary, projectHistorySummary, in.ProjectHistorySummary, pluginContextSummary, toolResultSummary, in.Context, opts)
	recentGoalContext := summarizeRecentGoalContext(in.GoalTrace, in.PlanItems, in.PendingToolCall, in.PendingToolQueue, in.ExecutionMemory, in.RecentObservation, in.PreviousSnapshot, opts)
	projectChange := compactProjectChange(in.ProjectChange, opts)
	lessonContext := projectLessonContext(in.Context)
	lessonPersonaContext := projectLessonPersonaContext(in.Context)
	compositionPlanContext, compositionPlanWarning := projectCompositionPlanContext(in.Context)
	if compositionPlanWarning != "" {
		warnings = append(warnings, compositionPlanWarning)
	}

	return Snapshot{
		SchemaVersion:         SchemaVersion,
		CreatedAt:             now.UTC().Format(time.RFC3339Nano),
		ConversationID:        strings.TrimSpace(in.ConversationID),
		GoalID:                strings.TrimSpace(in.GoalID),
		RunID:                 strings.TrimSpace(in.RunID),
		UserText:              compactText(in.UserText, opts.MaxTextRunes),
		GoalSummary:           compactText(in.GoalSummary, opts.MaxTextRunes),
		ConversationSummary:   conversationSummary,
		GoalTraceSummary:      goalTraceSummary,
		RecentTurns:           recentTurns,
		CurrentSelection:      selection,
		DAWStateSummary:       dawStateSummary,
		DAWSemanticSummary:    dawSemanticSummary,
		RecentGoalContext:     recentGoalContext,
		ProjectChange:         projectChange,
		ProjectHistorySummary: projectHistorySummary,
		PluginContextSummary:  pluginContextSummary,
		LessonContext:         lessonContext,
		LessonPersonaContext:   lessonPersonaContext,
		CompositionPlanContext: compositionPlanContext,
		ToolResultSummary:     toolResultSummary,
		Warnings:              warnings,
	}
}

func (s Snapshot) Map() map[string]any {
	b, err := json.Marshal(s)
	if err != nil {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return map[string]any{}
	}
	return out
}

func (s Snapshot) JSON() string {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(b)
}

func AppendJSONL(path string, snapshot Snapshot) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	return enc.Encode(snapshot)
}

func AppendDefault(snapshot Snapshot) error {
	if override := strings.TrimSpace(os.Getenv("VIT_CONTEXT_SNAPSHOT_PATH")); override != "" {
		if strings.EqualFold(override, "off") || strings.EqualFold(override, "disabled") {
			return nil
		}
		return AppendJSONL(override, snapshot)
	}
	return AppendJSONL(DefaultSnapshotPath(), snapshot)
}

func ReadJSONL(path string, limit int) ([]Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Snapshot
	scanner := bufio.NewScanner(f)
	buf := make([]byte, 0, 1024*1024)
	scanner.Buffer(buf, 16*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var snap Snapshot
		if err := json.Unmarshal([]byte(line), &snap); err != nil {
			return out, err
		}
		out = append(out, snap)
		if limit > 0 && len(out) > limit {
			out = out[len(out)-limit:]
		}
	}
	if err := scanner.Err(); err != nil {
		return out, err
	}
	return out, nil
}

func DefaultSnapshotPath() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	if root := detectWorkspaceRoot(wd); root != "" {
		return filepath.Join(root, "VitApp", "Workspace", "Logs", "agent_context_snapshots.jsonl")
	}
	return filepath.Join(wd, "VitApp", "Workspace", "Logs", "agent_context_snapshots.jsonl")
}

func detectWorkspaceRoot(start string) string {
	for dir := start; dir != ""; dir = filepath.Dir(dir) {
		if fileExists(filepath.Join(dir, "agent", "go.mod")) && dirExists(filepath.Join(dir, "VitApp")) {
			return dir
		}
		if filepath.Base(dir) == "agent" && fileExists(filepath.Join(dir, "go.mod")) {
			root := filepath.Dir(dir)
			if dirExists(filepath.Join(root, "VitApp")) {
				return root
			}
		}
		if filepath.Base(dir) == "VitApp" && dirExists(filepath.Join(dir, "Workspace")) {
			return filepath.Dir(dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}
	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func LoadPluginSemanticSummary(path string, maxCandidates int) map[string]any {
	if maxCandidates <= 0 {
		maxCandidates = 8
	}
	defaultPath, _ := pluginsemantics.DefaultPath()
	actualPath := firstNonEmpty(path, defaultPath)
	idx, err := pluginsemantics.Load(path)
	if err != nil {
		out := map[string]any{
			"index_exists": false,
			"index_path":   actualPath,
		}
		if !pluginsemantics.IsNotExist(err) {
			out["error"] = err.Error()
		}
		return out
	}
	entries := append([]pluginsemantics.Entry(nil), idx.Entries...)
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Confidence != entries[j].Confidence {
			return entries[i].Confidence > entries[j].Confidence
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	if len(entries) > maxCandidates {
		entries = entries[:maxCandidates]
	}
	candidates := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		candidates = append(candidates, map[string]any{
			"id":            entry.ID,
			"name":          firstNonEmpty(entry.Name, entry.DescriptiveName, filepath.Base(entry.PluginPath)),
			"manufacturer":  entry.Manufacturer,
			"format":        entry.Format,
			"primary_type":  entry.PrimaryType,
			"confidence":    entry.Confidence,
			"is_instrument": entry.IsInstrument,
		})
	}
	out := map[string]any{
		"index_exists":            true,
		"index_path":              actualPath,
		"entry_count":             len(idx.Entries),
		"type_counts":             idx.Summary,
		"top_semantic_candidates": candidates,
	}
	if !idx.BuiltAt.IsZero() {
		out["built_at"] = idx.BuiltAt.Format(time.RFC3339)
	}
	return out
}

func normalizeOptions(opts Options) Options {
	if opts.RecentTurns <= 0 {
		opts.RecentTurns = 8
	}
	if opts.RecentTraceEvents <= 0 {
		opts.RecentTraceEvents = 12
	}
	if opts.MaxTextRunes <= 0 {
		opts.MaxTextRunes = 900
	}
	if opts.MaxListItems <= 0 {
		opts.MaxListItems = 20
	}
	if opts.MaxPreviewBytes <= 0 {
		opts.MaxPreviewBytes = 12 * 1024
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return opts
}

func summarizeConversation(messages []llm.Message, opts Options) ([]llm.Message, map[string]any) {
	userCount := 0
	assistantCount := 0
	for _, msg := range messages {
		switch strings.ToLower(strings.TrimSpace(msg.Role)) {
		case "user":
			userCount++
		case "assistant":
			assistantCount++
		}
	}
	recentStart := 0
	if len(messages) > opts.RecentTurns {
		recentStart = len(messages) - opts.RecentTurns
	}
	recent := make([]llm.Message, 0, len(messages)-recentStart)
	for _, msg := range messages[recentStart:] {
		recent = append(recent, llm.Message{
			Role:    strings.TrimSpace(msg.Role),
			Content: compactText(msg.Content, opts.MaxTextRunes),
		})
	}
	older := messages[:recentStart]
	summary := map[string]any{
		"message_count":           len(messages),
		"omitted_message_count":   len(older),
		"recent_message_count":    len(recent),
		"user_message_count":      userCount,
		"assistant_message_count": assistantCount,
	}
	if first := firstMessageByRole(older, "user"); first != "" {
		summary["first_user_message"] = compactText(first, opts.MaxTextRunes/2)
	}
	if last := lastMessageByRole(older, "user"); last != "" {
		summary["last_omitted_user_message"] = compactText(last, opts.MaxTextRunes/2)
	}
	if last := lastMessageByRole(older, "assistant"); last != "" {
		summary["last_omitted_assistant_message"] = compactText(last, opts.MaxTextRunes/2)
	}
	return recent, summary
}

func summarizeTrace(trace []planner.TraceEvent, opts Options) (map[string]any, []map[string]any) {
	summary := map[string]any{
		"event_count":         len(trace),
		"omitted_event_count": 0,
	}
	if len(trace) > opts.RecentTraceEvents {
		summary["omitted_event_count"] = len(trace) - opts.RecentTraceEvents
	}
	toolCounts := map[string]int{}
	errorCount := 0
	var lastAssistant, lastError string
	toolResults := []map[string]any{}
	for _, ev := range trace {
		if strings.TrimSpace(ev.Reply) != "" {
			lastAssistant = compactText(ev.Reply, opts.MaxTextRunes/2)
		}
		if ev.ToolCall != nil {
			tool := strings.TrimSpace(ev.ToolCall.Tool)
			if tool != "" {
				toolCounts[tool]++
			}
		}
		if ev.ToolResult != nil {
			if strings.TrimSpace(ev.ToolResult.Tool) != "" {
				toolCounts[ev.ToolResult.Tool]++
			}
			if strings.TrimSpace(ev.ToolResult.Error) != "" || strings.EqualFold(ev.ToolResult.Status, "error") || strings.EqualFold(ev.ToolResult.Status, "kernel_error") {
				errorCount++
				lastError = compactText(firstNonEmpty(ev.ToolResult.Error, ev.ToolResult.Status), opts.MaxTextRunes/2)
			}
			toolResults = append(toolResults, summarizeToolResult(*ev.ToolResult, opts))
		}
		if strings.EqualFold(ev.Kind, "planner_error") && strings.TrimSpace(ev.Message) != "" {
			errorCount++
			lastError = compactText(ev.Message, opts.MaxTextRunes/2)
		}
	}
	if len(toolCounts) > 0 {
		summary["tool_counts"] = toolCounts
	}
	if errorCount > 0 {
		summary["error_count"] = errorCount
		summary["last_error"] = lastError
	}
	if lastAssistant != "" {
		summary["last_assistant_reply"] = lastAssistant
	}
	if len(trace) > 0 {
		start := 0
		if len(trace) > opts.RecentTraceEvents {
			start = len(trace) - opts.RecentTraceEvents
		}
		recent := make([]map[string]any, 0, len(trace)-start)
		for _, ev := range trace[start:] {
			recent = append(recent, compactTraceEvent(ev, opts))
		}
		summary["recent_events"] = recent
	}
	return summary, toolResults
}

func compactTraceEvent(ev planner.TraceEvent, opts Options) map[string]any {
	out := map[string]any{"kind": ev.Kind}
	if ev.Message != "" {
		out["message"] = compactText(ev.Message, opts.MaxTextRunes)
	}
	if ev.Reply != "" {
		out["reply"] = compactText(ev.Reply, opts.MaxTextRunes)
	}
	if ev.ToolCall != nil {
		out["tool_call"] = map[string]any{
			"id":           ev.ToolCall.ID,
			"tool":         ev.ToolCall.Tool,
			"reason":       compactText(ev.ToolCall.Reason, opts.MaxTextRunes/2),
			"plan_item_id": ev.ToolCall.PlanItemID,
			"args":         compactValue(ev.ToolCall.Args, opts, 0),
			"command":      compactValue(ev.ToolCall.Command, opts, 0),
		}
	}
	if ev.ToolResult != nil {
		out["tool_result"] = summarizeToolResult(*ev.ToolResult, opts)
	}
	if ev.Verification != nil {
		out["verification"] = map[string]any{
			"tool_call_id":  ev.Verification.ToolCallID,
			"plan_item_id":  ev.Verification.PlanItemID,
			"tool":          ev.Verification.Tool,
			"command_name":  ev.Verification.CommandName,
			"status":        ev.Verification.Status,
			"postcondition": ev.Verification.Postcondition,
			"message":       compactText(ev.Verification.Message, opts.MaxTextRunes),
			"evidence":      compactValue(ev.Verification.Evidence, opts, 0),
		}
	}
	if len(ev.PlanItems) > 0 {
		items := make([]map[string]any, 0, len(ev.PlanItems))
		limit := len(ev.PlanItems)
		if limit > opts.MaxListItems {
			limit = opts.MaxListItems
		}
		for i := 0; i < limit; i++ {
			item := ev.PlanItems[i]
			row := map[string]any{
				"id":          item.ID,
				"description": compactText(item.Description, opts.MaxTextRunes/2),
				"status":      item.Status,
				"evidence":    compactText(item.Evidence, opts.MaxTextRunes/2),
			}
			removeEmpty(row)
			items = append(items, row)
		}
		out["plan_items"] = items
	}
	return out
}

func SummarizeToolResult(result planner.ToolResult, opts Options) map[string]any {
	return summarizeToolResult(result, normalizeOptions(opts))
}

func CompactValue(value any, opts Options) any {
	return compactValue(value, normalizeOptions(opts), 0)
}

// pluginControlEvalSeamEnv is the PLUGIN-CONTROL-EVAL-SEAM-1/-2 test-only
// master switch (B4/C4 ablation-hook precedent). Exactly "1" opens the
// seams; unset keeps production behavior byte-for-byte and production
// startup paths never set it.
const pluginControlEvalSeamEnv = "VIT_PLUGIN_CONTROL_EVAL_SEAM"

func pluginControlEvalSeamOpen() bool {
	return strings.TrimSpace(os.Getenv(pluginControlEvalSeamEnv)) == "1"
}

// pluginControlEvalSeamBindingTargetStripFields are the kernel-baked semantic
// overlay keys on binding_targets rows that seam S2b (render-face strip) of
// PLUGIN-CONTROL-EVAL-SEAM2-1 removes before result rendering. Plugin-native
// row keys (param_id/param_name/plugin_id/plugin_name/plugin_type/target_kind)
// stay.
var pluginControlEvalSeamBindingTargetStripFields = map[string]bool{
	"alias":           true,
	"normalized_role": true,
	"template_role":   true,
}

// stripBindingTargetsSemanticOverlay returns a render-purified copy of value
// in which every "binding_targets" list has its rows rebuilt without the
// semantic overlay keys. It never mutates the input (the planner tool result
// stays untouched); unvisited subtrees are shared by reference and the copy
// is only walked when the seam is open, so the closed path stays
// byte-for-byte. Depth-bounded like the rest of the render helpers.
func stripBindingTargetsSemanticOverlay(value any, depth int) any {
	if depth > 6 {
		return value
	}
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, child := range v {
			if key == "binding_targets" {
				out[key] = stripBindingTargetRows(child)
				continue
			}
			out[key] = stripBindingTargetsSemanticOverlay(child, depth+1)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, child := range v {
			out[i] = stripBindingTargetsSemanticOverlay(child, depth+1)
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(v))
		for i, child := range v {
			stripped := stripBindingTargetsSemanticOverlay(child, depth+1)
			if m, ok := stripped.(map[string]any); ok {
				out[i] = m
			} else {
				out[i] = child
			}
		}
		return out
	default:
		return v
	}
}

func stripBindingTargetRows(rows any) any {
	switch v := rows.(type) {
	case []any:
		out := make([]any, len(v))
		for i, row := range v {
			if m, ok := row.(map[string]any); ok {
				out[i] = stripBindingTargetRow(m)
			} else {
				out[i] = row
			}
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(v))
		for i, row := range v {
			out[i] = stripBindingTargetRow(row)
		}
		return out
	default:
		return rows
	}
}

func stripBindingTargetRow(row map[string]any) map[string]any {
	out := make(map[string]any, len(row))
	for key, value := range row {
		if pluginControlEvalSeamBindingTargetStripFields[key] {
			continue
		}
		out[key] = value
	}
	return out
}

func summarizeToolResult(result planner.ToolResult, opts Options) map[string]any {
	out := map[string]any{
		"tool_call_id": result.ToolCallID,
		"tool":         result.Tool,
		"status":       result.Status,
	}
	if strings.TrimSpace(result.Error) != "" {
		out["error"] = compactText(result.Error, opts.MaxTextRunes)
	}
	if len(result.Result) > 0 {
		// PLUGIN-CONTROL-EVAL-SEAM2-1 S2b (render-face strip): the kernel
		// plugin_grabber_explain_controls reply carries binding_targets rows
		// whose alias/normalized_role/template_role semantic overlay the 305
		// S2 ingestion strip does not cover (it strips parameters /
		// quick_controls / recommended_groups rows and the top-level
		// template_role only); the 307 A-arm observed the overlay re-entering
		// model context through this result_preview render face. Seam open
		// renders from a purified copy (input untouched); closed/unset passes
		// the original map through unchanged.
		render := result.Result
		if pluginControlEvalSeamOpen() {
			if purified, ok := stripBindingTargetsSemanticOverlay(render, 0).(map[string]any); ok {
				render = purified
			}
		}
		out["result_keys"] = sortedKeys(result.Result)
		important := map[string]any{}
		collectImportantFields(important, "", render, 0, opts.MaxListItems)
		if len(important) > 0 {
			out["important_fields"] = important
		}
		out["result_preview"] = compactResultPreview(render, compactValue(render, opts, 0), opts)
	}
	return out
}

func summarizeSelection(ctx map[string]any, opts Options) map[string]any {
	out := map[string]any{}
	keys := []string{
		"selected_track_id", "selected_track_name", "selected_scene_track_id",
		"selected_clip_id", "selected_clip_track_id", "selected_clip_name", "selected_clip_range_count",
		"piano_roll_focus_clip_id", "piano_roll_focus_track_id",
		"selected_plugin_id", "selected_plugin_name", "selected_plugin_track_id", "selected_plugin_source",
		"playhead_seconds", "current_playhead_seconds", "transport_position_seconds",
		"selected_library_file_path", "selected_library_item_name", "selected_library_kind", "library_search_query",
	}
	for _, key := range keys {
		if value, ok := ctx[key]; ok && !isEmptyValue(value) {
			out[key] = compactValue(value, opts, 0)
		}
	}
	if ids := stringSlice(ctx["selected_clip_ids"]); len(ids) > 0 {
		out["selected_clip_ids"] = ids
	}
	if ranges := mapRows(ctx["selected_clip_ranges"]); len(ranges) > 0 {
		out["selected_clip_ranges"] = compactRows(ranges, []string{
			"range_id", "clip_id", "clip_name", "track_id",
			"start_seconds", "end_seconds", "duration_seconds",
			"clip_start_seconds", "clip_end_seconds",
			"clip_local_start_seconds", "clip_local_end_seconds",
			"source", "revision",
		}, opts)
	}
	if singleRange := firstNonEmptyMap(ctx, "selected_clip_range"); singleRange != nil {
		out["selected_clip_range"] = compactValue(singleRange, opts, 0)
	}
	if places := stringSlice(ctx["library_places"]); len(places) > 0 {
		out["library_places"] = firstStrings(places, opts.MaxListItems)
	}
	if attachments := mapRows(ctx["attachments"]); len(attachments) > 0 {
		out["attachments"] = compactValue(attachments, opts, 0)
	}
	if artifacts := mapRows(ctx["artifacts"]); len(artifacts) > 0 {
		out["artifact_count"] = len(artifacts)
		out["artifacts"] = compactRows(artifacts, []string{"id", "kind", "title", "status", "summary", "mime", "size_bytes"}, opts)
		if len(artifacts) > opts.MaxListItems {
			out["artifacts_omitted_count"] = len(artifacts) - opts.MaxListItems
		}
	}
	if ids := stringSlice(ctx["artifact_ids"]); len(ids) > 0 {
		out["artifact_ids"] = firstStrings(ids, opts.MaxListItems)
	}
	if id := strings.TrimSpace(fmt.Sprint(ctx["selected_artifact_id"])); id != "" && id != "<nil>" {
		out["selected_artifact_id"] = id
	}
	if len(out) == 0 {
		return map[string]any{}
	}
	return out
}

func compactProjectChange(change map[string]any, opts Options) map[string]any {
	if len(change) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"schema_version", "change_id", "source", "observed_at", "authoritative", "freshness", "from_state_epoch", "to_state_epoch"} {
		if value, ok := change[key]; ok && !isEmptyValue(value) {
			out[key] = compactValue(value, opts, 0)
		}
	}
	for _, key := range []string{"from_project", "to_project"} {
		project := map[string]any{}
		if source, ok := change[key].(map[string]any); ok {
			for _, field := range []string{"project_uuid", "project_epoch", "project_revision", "snapshot_hash", "graph_revision"} {
				if value, exists := source[field]; exists && !isEmptyValue(value) {
					project[field] = compactValue(value, opts, 0)
				}
			}
		}
		if len(project) > 0 {
			out[key] = project
		}
	}
	if scopes := stringSlice(change["affected_scopes"]); len(scopes) > 0 {
		out["affected_scopes"] = firstStrings(scopes, 16)
	}
	if scopes := stringSlice(change["unresolved_refresh_scopes"]); len(scopes) > 0 {
		out["unresolved_refresh_scopes"] = firstStrings(scopes, 16)
	}
	entities := mapRows(change["changed_entities"])
	if len(entities) > 0 {
		if len(entities) > 8 {
			entities = entities[len(entities)-8:]
		}
		rows := make([]map[string]any, 0, len(entities))
		for _, entity := range entities {
			row := map[string]any{"kind": entity["kind"], "id": entity["id"]}
			fields := mapRows(entity["fields"])
			if len(fields) > 8 {
				fields = fields[:8]
			}
			compactFields := make([]map[string]any, 0, len(fields))
			for _, field := range fields {
				compact := map[string]any{"path": field["path"]}
				if value, ok := field["before"]; ok && !isEmptyValue(value) {
					compact["before"] = compactProjectChangeFieldValue(value, opts)
				}
				if value, ok := field["after"]; ok && !isEmptyValue(value) {
					compact["after"] = compactProjectChangeFieldValue(value, opts)
				}
				compactFields = append(compactFields, compact)
			}
			if len(compactFields) > 0 {
				row["fields"] = compactFields
			}
			rows = append(rows, row)
		}
		out["changed_entities"] = rows
	}
	return out
}

// compactProjectChangeFieldValue keeps a change receipt useful as a hot
// decision surface without replaying the raw entity value that produced it.
// In particular, clip and plugin collection fingerprints may contain complete
// source manifests. The fact that the field changed is enough for the model;
// the authoritative Shadow receipt remains the audit source for its content.
func compactProjectChangeFieldValue(value any, opts Options) any {
	switch v := value.(type) {
	case nil, bool, float64, float32, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return v
	case string:
		limit := opts.MaxTextRunes
		if limit <= 0 || limit > 96 {
			limit = 96
		}
		if len([]rune(v)) <= limit {
			return v
		}
		return map[string]any{
			"kind":      "text",
			"length":    len([]rune(v)),
			"truncated": true,
		}
	case map[string]any:
		if _, hasFingerprint := v["fingerprint"]; hasFingerprint {
			out := map[string]any{
				"kind":                "collection_digest",
				"fingerprint_changed": true,
			}
			if count, ok := v["count"]; ok && !isEmptyValue(count) {
				out["count"] = compactProjectChangeFieldValue(count, opts)
			}
			return out
		}
		return map[string]any{
			"kind":      "object",
			"key_count": len(v),
			"changed":   true,
		}
	case []any:
		return map[string]any{"kind": "list", "count": len(v), "changed": true}
	case []map[string]any:
		return map[string]any{"kind": "list", "count": len(v), "changed": true}
	case []string:
		return map[string]any{"kind": "list", "count": len(v), "changed": true}
	default:
		return map[string]any{"kind": fmt.Sprintf("%T", value), "changed": true}
	}
}

func summarizeDAWState(state map[string]any, opts Options) map[string]any {
	out := map[string]any{}
	for _, key := range []string{"initialized", "project_path", "track_count", "user_track_count", "engine_track_count", "internal_track_count", "graph_revision"} {
		if value, ok := state[key]; ok && !isEmptyValue(value) {
			out[key] = compactValue(value, opts, 0)
		}
	}
	tracks := mapRows(state["tracks"])
	if len(tracks) > 0 {
		out["tracks"] = summarizeTracks(tracks, opts)
		out["track_count"] = len(tracks)
		plugins := summarizeLoadedPlugins(tracks, opts)
		if len(plugins) > 0 {
			out["loaded_plugins"] = plugins
		}
	}
	if transport := firstNonEmptyMap(state, "transport", "transport_state"); transport != nil {
		out["transport"] = compactValue(transport, opts, 0)
	}
	if obs := firstNonEmptyMap(state, "observability"); obs != nil {
		out["observability"] = compactValue(obs, opts, 0)
	}
	for _, key := range []string{"macros", "rack_control_macros", "control_macros", "project_health", "pending_job_data"} {
		if value, ok := state[key]; ok && !isEmptyValue(value) {
			out[key] = compactValue(value, opts, 0)
		}
	}
	if len(out) == 0 {
		return map[string]any{"initialized": false}
	}
	return out
}

func summarizeProjectHistory(projectHistory map[string]any, state map[string]any, opts Options) map[string]any {
	src := cloneMap(projectHistory)
	if len(src) == 0 {
		if nested := firstNonEmptyMap(state, "project_history", "project_history_summary"); nested != nil {
			src = cloneMap(nested)
		}
	}
	if len(src) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{
		"available", "active_branch", "detached", "head", "baseline_commit", "baseline_created",
		"commit_count", "worktree_count", "warnings",
	} {
		if value, ok := src[key]; ok && !isEmptyValue(value) {
			out[key] = compactValue(value, opts, 0)
		}
	}
	if branches, ok := src["branches"]; ok && !isEmptyValue(branches) {
		out["branches"] = compactValue(branches, opts, 0)
	}
	if recent, ok := src["recent_checkpoints"]; ok && !isEmptyValue(recent) {
		out["recent_checkpoints"] = compactValue(recent, opts, 0)
	}
	if worktrees, ok := src["worktrees"]; ok && !isEmptyValue(worktrees) {
		out["worktrees"] = compactValue(worktrees, opts, 0)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func summarizeDAWSemantic(selection, dawStateSummary, projectHistorySummary, rawProjectHistory, pluginContextSummary map[string]any, toolResultSummary []map[string]any, ctx map[string]any, opts Options) map[string]any {
	out := map[string]any{}
	if len(selection) > 0 {
		out["current_selection"] = compactValue(selection, opts, 0)
	}
	tracks := mapRows(dawStateSummary["tracks"])
	if len(tracks) > 0 {
		out["visible_tracks"] = summarizeVisibleTracks(tracks, opts)
		if clips := collectClipTimeRanges(tracks, opts); len(clips) > 0 {
			out["clip_time_ranges"] = clips
		}
		if midi := collectMIDIClipOverview(tracks, opts); len(midi) > 0 {
			out["midi_clip_overview"] = midi
		}
	}
	if loaded := mapRows(dawStateSummary["loaded_plugins"]); len(loaded) > 0 {
		out["loaded_plugins"] = compactValue(loaded, opts, 0)
	}
	if len(pluginContextSummary) > 0 {
		out["plugin_context"] = compactValue(pluginContextSummary, opts, 0)
	}
	if branch := firstNonEmpty(contextText(ctx, "active_branch"), mapText(projectHistorySummary, "active_branch")); branch != "" {
		out["active_branch"] = branch
	}
	if worktree := firstNonEmpty(contextText(ctx, "active_worktree"), contextText(ctx, "project_path"), contextText(ctx, "root_project_path"), mapText(projectHistorySummary, "active_worktree")); worktree != "" {
		out["active_worktree"] = worktree
	}
	if nodeID := firstNonEmpty(contextText(ctx, "active_node_id"), mapText(projectHistorySummary, "active_node_id")); nodeID != "" {
		out["active_node_id"] = nodeID
	}
	if nodes := recentAskVitNodes(rawProjectHistory, opts); len(nodes) > 0 {
		out["recent_ask_vit_nodes"] = nodes
	}
	if len(toolResultSummary) > 0 {
		out["recent_execution_result"] = toolResultSummary[len(toolResultSummary)-1]
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func summarizeVisibleTracks(tracks []map[string]any, opts Options) []map[string]any {
	limit := len(tracks)
	if limit > opts.MaxListItems {
		limit = opts.MaxListItems
	}
	out := make([]map[string]any, 0, limit)
	for i := 0; i < limit; i++ {
		row := tracks[i]
		item := map[string]any{
			"track_id":         firstPresent(row, "track_id", "id"),
			"track_name":       firstPresent(row, "track_name", "name"),
			"track_type":       firstPresent(row, "track_type", "type"),
			"user_track_index": firstPresent(row, "user_track_index"),
			"clip_count":       firstPresent(row, "clip_count"),
			"plugin_count":     firstPresent(row, "plugin_count"),
			"rack_node_count":  firstPresent(row, "rack_node_count"),
		}
		removeEmpty(item)
		out = append(out, item)
	}
	return out
}

func collectClipTimeRanges(tracks []map[string]any, opts Options) []map[string]any {
	out := []map[string]any{}
	for _, track := range tracks {
		trackID := firstPresent(track, "track_id", "id")
		trackName := firstPresent(track, "track_name", "name")
		for _, clip := range mapRows(track["clips"]) {
			row := map[string]any{
				"track_id":       trackID,
				"track_name":     trackName,
				"clip_id":        firstPresent(clip, "clip_id", "id"),
				"clip_name":      firstPresent(clip, "clip_name", "name"),
				"type":           firstPresent(clip, "type", "clip_type"),
				"start_seconds":  firstPresent(clip, "start_seconds", "start"),
				"length_seconds": firstPresent(clip, "length_seconds", "length"),
			}
			removeEmpty(row)
			if len(row) > 0 {
				out = append(out, row)
			}
			if len(out) >= opts.MaxListItems {
				return out
			}
		}
	}
	return out
}

func collectMIDIClipOverview(tracks []map[string]any, opts Options) []map[string]any {
	out := []map[string]any{}
	for _, track := range tracks {
		trackID := firstPresent(track, "track_id", "id")
		trackName := firstPresent(track, "track_name", "name")
		for _, clip := range mapRows(track["clips"]) {
			kind := strings.ToLower(firstNonEmpty(fmt.Sprint(firstPresent(clip, "type", "clip_type")), fmt.Sprint(firstPresent(clip, "clip_name", "name"))))
			if !strings.Contains(kind, "midi") {
				continue
			}
			row := map[string]any{
				"track_id":       trackID,
				"track_name":     trackName,
				"clip_id":        firstPresent(clip, "clip_id", "id"),
				"clip_name":      firstPresent(clip, "clip_name", "name"),
				"start_seconds":  firstPresent(clip, "start_seconds", "start"),
				"length_seconds": firstPresent(clip, "length_seconds", "length"),
				"note_count":     firstPresent(clip, "note_count", "notes_count"),
			}
			removeEmpty(row)
			out = append(out, row)
			if len(out) >= opts.MaxListItems {
				return out
			}
		}
	}
	return out
}

func recentAskVitNodes(projectHistory map[string]any, opts Options) []map[string]any {
	rows := mapRows(projectHistory["conversation_messages"])
	if len(rows) == 0 {
		return nil
	}
	start := 0
	if len(rows) > opts.MaxListItems {
		start = len(rows) - opts.MaxListItems
	}
	out := make([]map[string]any, 0, len(rows)-start)
	for _, row := range rows[start:] {
		item := map[string]any{
			"role":       firstPresent(row, "role"),
			"content":    compactText(fmt.Sprint(firstPresent(row, "content")), opts.MaxTextRunes/2),
			"node_id":    firstPresent(row, "node_id"),
			"commit_id":  firstPresent(row, "commit_id"),
			"branch":     firstPresent(row, "branch"),
			"created_at": firstPresent(row, "created_at"),
		}
		removeEmpty(item)
		if len(item) > 0 {
			out = append(out, item)
		}
	}
	return out
}

func summarizeRecentGoalContext(trace []planner.TraceEvent, planItems []planner.PlanItem, pendingToolCall *planner.ToolCall, pendingToolQueue []planner.ToolCall, executionMemory map[string]any, recentObservation map[string]any, previous map[string]any, opts Options) map[string]any {
	out := map[string]any{}
	steps := planItems
	if len(steps) == 0 {
		steps = latestPlanItemsFromTrace(trace)
	}
	if len(steps) > 0 {
		out["plan_steps"] = summarizePlanSteps(steps, opts)
	}
	if ver := latestVerificationFromTrace(trace, opts); len(ver) > 0 {
		out["recent_verification"] = ver
	}
	if pendingToolCall != nil {
		out["pending_confirmation"] = summarizeToolCall(*pendingToolCall, opts)
	}
	if len(pendingToolQueue) > 0 {
		out["pending_tool_queue"] = summarizeToolCalls(pendingToolQueue, opts)
	}
	if len(executionMemory) > 0 {
		out["execution_memory"] = compactValue(executionMemory, opts, 0)
	}
	if len(recentObservation) > 0 {
		out["recent_observation"] = compactValue(recentObservation, opts, 0)
	}
	if result := latestToolResultFromTrace(trace, opts); len(result) > 0 {
		out["recent_tool_result"] = result
	}
	if inherited := summarizeInheritedRecentGoalContext(previous, opts); len(inherited) > 0 {
		out["inherited_recent_goal_context"] = inherited
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func summarizeInheritedRecentGoalContext(previous map[string]any, opts Options) map[string]any {
	previousContext, ok := previous["recent_goal_context"].(map[string]any)
	if !ok || len(previousContext) == 0 {
		return nil
	}

	// A prior snapshot can itself be inherited after a pause/resume. Unwrap that
	// projection before rebuilding it so snapshots never recursively contain
	// inherited_recent_goal_context.
	sources := []map[string]any{}
	if inherited, ok := previousContext["inherited_recent_goal_context"].(map[string]any); ok {
		sources = append(sources, inherited)
	}
	sources = append(sources, previousContext)

	out := map[string]any{}
	for _, source := range sources {
		for _, key := range []string{
			"plan_steps",
			"recent_verification",
			"pending_confirmation",
			"pending_tool_queue",
			"execution_memory",
			"recent_observation",
			"recent_tool_result",
		} {
			if value, ok := source[key]; ok && !isEmptyValue(value) {
				out[key] = compactInheritedRecentGoalValue(key, value, opts)
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// compactInheritedRecentGoalValue keeps the continuation state that the model
// can legitimately use while refusing unknown fields from an older snapshot to
// re-enter a later hot/warm request. Current execution memory is typed at the
// agent-loop boundary; this allow-list is the corresponding context boundary.
func compactInheritedRecentGoalValue(key string, value any, opts Options) any {
	if key != "execution_memory" {
		return compactValue(value, opts, 0)
	}
	memory, ok := value.(map[string]any)
	if !ok {
		return compactValue(value, opts, 0)
	}
	allowed := map[string]bool{
		"last_created_track_id": true, "last_created_track_name": true,
		"last_created_folder_track_id": true, "last_created_folder_track_name": true,
		"last_created_clip_id": true, "last_created_clip_name": true,
		"last_loaded_plugin_id": true, "last_loaded_plugin_name": true,
		"last_mix_tick_id":            true,
		"active_work_target_track_id": true, "active_work_target_folder_track_id": true,
		"active_work_target_clip_id": true, "active_work_target_plugin_id": true,
		"pending_mix_tick_candidate": true, "pending_static_balance_plan": true,
		"pending_pan_layout_plan": true, "pending_mix_treatment": true,
		"pending_track_organization": true, "pending_section_markers": true,
		"mix_diagnosis_context_id": true, "mix_diagnosis_context": true,
		"bindings": true,
	}
	filtered := map[string]any{}
	for field, child := range memory {
		if allowed[field] && !isEmptyValue(child) {
			filtered[field] = compactValue(child, opts, 0)
		}
	}
	return filtered
}

func summarizePlanSteps(items []planner.PlanItem, opts Options) []map[string]any {
	limit := len(items)
	if limit > opts.MaxListItems {
		limit = opts.MaxListItems
	}
	out := make([]map[string]any, 0, limit)
	for i := 0; i < limit; i++ {
		item := items[i]
		row := map[string]any{
			"id":          item.ID,
			"description": compactText(item.Description, opts.MaxTextRunes/2),
			"status":      item.Status,
			"evidence":    compactText(item.Evidence, opts.MaxTextRunes/2),
		}
		if len(item.Metadata) > 0 {
			row["metadata"] = compactValue(item.Metadata, opts, 0)
		}
		removeEmpty(row)
		out = append(out, row)
	}
	return out
}

func latestPlanItemsFromTrace(trace []planner.TraceEvent) []planner.PlanItem {
	for i := len(trace) - 1; i >= 0; i-- {
		if len(trace[i].PlanItems) > 0 {
			return append([]planner.PlanItem(nil), trace[i].PlanItems...)
		}
	}
	return nil
}

func latestVerificationFromTrace(trace []planner.TraceEvent, opts Options) map[string]any {
	for i := len(trace) - 1; i >= 0; i-- {
		ver := trace[i].Verification
		if ver == nil {
			continue
		}
		row := map[string]any{
			"tool_call_id":  ver.ToolCallID,
			"plan_item_id":  ver.PlanItemID,
			"tool":          ver.Tool,
			"command_name":  ver.CommandName,
			"status":        ver.Status,
			"postcondition": ver.Postcondition,
			"message":       compactText(ver.Message, opts.MaxTextRunes),
			"evidence":      compactValue(ver.Evidence, opts, 0),
		}
		removeEmpty(row)
		return row
	}
	return nil
}

func latestToolResultFromTrace(trace []planner.TraceEvent, opts Options) map[string]any {
	for i := len(trace) - 1; i >= 0; i-- {
		if trace[i].ToolResult != nil {
			return summarizeToolResult(*trace[i].ToolResult, opts)
		}
	}
	return nil
}

func summarizeToolCalls(calls []planner.ToolCall, opts Options) []map[string]any {
	limit := len(calls)
	if limit > opts.MaxListItems {
		limit = opts.MaxListItems
	}
	out := make([]map[string]any, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, summarizeToolCall(calls[i], opts))
	}
	return out
}

func summarizeToolCall(call planner.ToolCall, opts Options) map[string]any {
	row := map[string]any{
		"id":           call.ID,
		"tool":         call.Tool,
		"plan_item_id": call.PlanItemID,
		"reason":       compactText(call.Reason, opts.MaxTextRunes/2),
		"args":         compactValue(call.Args, opts, 0),
		"command":      compactValue(call.Command, opts, 0),
	}
	removeEmpty(row)
	return row
}

func summarizeTracks(tracks []map[string]any, opts Options) []map[string]any {
	limit := len(tracks)
	if limit > opts.MaxListItems {
		limit = opts.MaxListItems
	}
	out := make([]map[string]any, 0, limit)
	for i := 0; i < limit; i++ {
		row := tracks[i]
		plugins := mapRows(row["plugins"])
		rackNodes := rackNodeRows(row)
		clips := mapRows(row["clips"])
		item := map[string]any{
			"user_track_index": firstPresent(row, "user_track_index"),
			"track_id":         firstPresent(row, "track_id", "id"),
			"track_name":       firstPresent(row, "track_name", "name"),
			"track_type":       firstPresent(row, "track_type", "type"),
			"mute":             firstPresent(row, "mute", "muted"),
			"solo":             firstPresent(row, "solo", "is_solo"),
			"is_armed":         firstPresent(row, "is_armed", "armed"),
			"clip_count":       len(clips),
			"plugin_count":     len(plugins),
			"rack_node_count":  len(rackNodes),
		}
		removeEmpty(item)
		if len(plugins) > 0 {
			item["plugins"] = summarizePluginRows(plugins, opts)
		}
		if len(rackNodes) > 0 {
			item["rack_nodes"] = summarizePluginRows(rackNodes, opts)
		}
		if len(clips) > 0 {
			item["clips"] = summarizeClipRows(clips, opts)
		}
		out = append(out, item)
	}
	return out
}

func summarizeLoadedPlugins(tracks []map[string]any, opts Options) []map[string]any {
	var out []map[string]any
	for _, track := range tracks {
		trackID := fmt.Sprint(firstPresent(track, "track_id", "id"))
		trackName := fmt.Sprint(firstPresent(track, "track_name", "name"))
		for _, plugin := range mapRows(track["plugins"]) {
			row := summarizePluginIdentity(plugin)
			row["source"] = "track_plugin_chain"
			if trackID != "" && trackID != "<nil>" {
				row["track_id"] = trackID
			}
			if trackName != "" && trackName != "<nil>" {
				row["track_name"] = trackName
			}
			removeEmpty(row)
			out = append(out, row)
			if len(out) >= opts.MaxListItems {
				return out
			}
		}
		for _, plugin := range rackNodeRows(track) {
			row := summarizePluginIdentity(plugin)
			row["source"] = "rack_node"
			if rack := firstNonEmptyMap(track, "rack"); rack != nil {
				if rackID := firstPresent(rack, "rack_item_id", "id"); rackID != nil {
					row["rack_item_id"] = rackID
				}
			}
			if trackID != "" && trackID != "<nil>" {
				row["track_id"] = trackID
			}
			if trackName != "" && trackName != "<nil>" {
				row["track_name"] = trackName
			}
			removeEmpty(row)
			out = append(out, row)
			if len(out) >= opts.MaxListItems {
				return out
			}
		}
	}
	return out
}

func rackNodeRows(track map[string]any) []map[string]any {
	rack := firstNonEmptyMap(track, "rack")
	if rack == nil {
		return nil
	}
	return mapRows(rack["nodes"])
}

func summarizePluginRows(plugins []map[string]any, opts Options) []map[string]any {
	limit := len(plugins)
	if limit > opts.MaxListItems {
		limit = opts.MaxListItems
	}
	out := make([]map[string]any, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, summarizePluginIdentity(plugins[i]))
	}
	return out
}

func summarizePluginIdentity(row map[string]any) map[string]any {
	out := map[string]any{
		"plugin_id":       firstPresent(row, "plugin_id", "plugin_item_id", "node_id", "item_id", "id", "uid"),
		"plugin_name":     firstPresent(row, "plugin_name", "name", "descriptive_name"),
		"manufacturer":    firstPresent(row, "manufacturer", "vendor"),
		"format":          firstPresent(row, "format"),
		"category":        firstPresent(row, "category"),
		"bypass":          firstPresent(row, "bypass", "is_bypassed"),
		"enabled":         firstPresent(row, "enabled"),
		"parameter_count": firstPresent(row, "parameter_count"),
	}
	removeEmpty(out)
	return out
}

func summarizeClipRows(clips []map[string]any, opts Options) []map[string]any {
	limit := len(clips)
	if limit > opts.MaxListItems {
		limit = opts.MaxListItems
	}
	out := make([]map[string]any, 0, limit)
	for i := 0; i < limit; i++ {
		row := clips[i]
		item := map[string]any{
			"clip_id":        firstPresent(row, "clip_id", "id"),
			"clip_name":      firstPresent(row, "clip_name", "name"),
			"start_seconds":  firstPresent(row, "start_seconds", "start"),
			"length_seconds": firstPresent(row, "length_seconds", "length"),
			"type":           firstPresent(row, "type", "clip_type"),
		}
		removeEmpty(item)
		out = append(out, item)
	}
	return out
}

func summarizePluginContextPack(pack map[string]any, opts Options) (map[string]any, []string) {
	warnings := []string{}
	out := map[string]any{}
	for _, key := range []string{
		"schema_version", "context_strategy", "track_id", "plugin_id", "plugin_name",
		"plugin_identity", "template_role",
		"parameters_retained", "parameter_count", "quick_control_count",
		"recommended_group_count",
		"display_probe_summary", "all_parameter_count", "all_parameters_note",
		"current_param_signature_hash", "profile_param_signature_hash",
	} {
		if value, ok := pack[key]; ok && !isEmptyValue(value) {
			out[key] = compactValue(value, opts, 0)
		}
	}
	// all_parameters is the complete controllable surface and is the only thing
	// the model can pick a param_id from. It must survive context compaction --
	// dropping it leaves the model guessing from the 8-entry quick_controls
	// heuristic subset.
	if rows := mapRows(pack["all_parameters"]); len(rows) > 0 {
		keys := []string{"param_id", "name", "normalized_value", "value_text", "display_group", "normalized_role", "is_boolean", "is_discrete", "host_controllable", "display_domain_candidate", "display_probe"}
		compacted := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			item := map[string]any{}
			for _, key := range keys {
				if value, ok := row[key]; ok && !isEmptyValue(value) {
					item[key] = compactValue(value, opts, 0)
				}
			}
			compacted = append(compacted, item)
		}
		out["all_parameters"] = compacted
	}
	// eq_band_summary provides the resolved EQ operation model (fixed_slot or
	// free_floating) and a structured band list with current freq/gain values.
	// It must survive context compaction unchanged — the model needs exact
	// param_ids to write, and a truncated band list would silently drop the
	// entry it should pick.
	if eqSummary, ok := pack["eq_band_summary"]; ok && !isEmptyValue(eqSummary) {
		out["eq_band_summary"] = compactValue(eqSummary, opts, 0)
	}
	if rows := mapRows(pack["quick_controls"]); len(rows) > 0 {
		out["quick_controls"] = compactRows(rows, []string{"param_id", "label", "widget", "display_group", "normalized_role", "value", "normalized_value", "value_text", "host_controllable", "control_relevance", "display_domain_candidate", "display_probe", "explanation_hint", "full_parameter_ref"}, opts)
	}
	if rows := mapRows(pack["groups"]); len(rows) > 0 {
		out["groups"] = compactRows(rows, []string{"name", "parameter_count", "quick_control_ids", "sample_param_ids"}, opts)
	}
	if rows := mapRows(pack["role_summary"]); len(rows) > 0 {
		out["role_summary"] = compactRows(rows, []string{"normalized_role", "parameter_count"}, opts)
	}
	if rows := mapRows(pack["macro_candidates"]); len(rows) > 0 {
		out["macro_candidates"] = compactRows(rows, []string{"param_id", "label", "display_group", "normalized_role", "confidence", "candidate_reason", "requires_user_review"}, opts)
	}
	if access, ok := pack["full_parameter_access"].(map[string]any); ok {
		out["full_parameter_access"] = compactValue(access, opts, 0)
	}
	if n := listLen(pack["parameters"]); n > 0 {
		if _, ok := out["parameter_count"]; !ok {
			out["parameter_count"] = n
		}
		warnings = append(warnings, fmt.Sprintf("plugin context pack contained %d full parameters; snapshot kept only summary metadata", n))
	}
	return out, warnings
}

func compactRows(rows []map[string]any, keys []string, opts Options) []map[string]any {
	limit := opts.MaxListItems
	if limit <= 0 || limit > len(rows) {
		limit = len(rows)
	}
	out := make([]map[string]any, 0, limit)
	for i := 0; i < limit; i++ {
		row := rows[i]
		item := map[string]any{}
		for _, key := range keys {
			if value, ok := row[key]; ok && !isEmptyValue(value) {
				item[key] = compactValue(value, opts, 0)
			}
		}
		out = append(out, item)
	}
	return out
}

func compactResultPreview(original map[string]any, preview any, opts Options) any {
	if opts.MaxPreviewBytes <= 0 || jsonByteLen(preview) <= opts.MaxPreviewBytes {
		return preview
	}
	out := map[string]any{
		"preview_omitted": fmt.Sprintf("compacted result preview exceeded %d bytes", opts.MaxPreviewBytes),
		"top_level_keys":  compactKeyList(sortedKeys(original), opts.MaxListItems),
	}
	for _, key := range []string{
		"status", "track_id", "track_name", "clip_id", "clip_name",
		"plugin_id", "plugin_item_id", "plugin_name", "plugin_class",
		"parameter_count", "quick_control_count", "recommended_group_count",
		"schema_version", "context_strategy",
		"command_name", "agent_action_id", "goal_id", "run_id",
	} {
		if value, ok := original[key]; ok && !isEmptyValue(value) {
			out[key] = compactValue(value, opts, 0)
		}
	}
	collections := []map[string]any{}
	collectCollectionSummaries(&collections, "", original, 0, opts.MaxListItems)
	if len(collections) > 0 {
		out["collection_summaries"] = collections
	}
	removeEmpty(out)
	return out
}

func compactKeyList(keys []string, limit int) []string {
	if limit <= 0 || len(keys) <= limit {
		return append([]string(nil), keys...)
	}
	out := append([]string(nil), keys[:limit]...)
	out = append(out, fmt.Sprintf("<omitted %d keys>", len(keys)-limit))
	return out
}

func collectCollectionSummaries(out *[]map[string]any, path string, value any, depth int, limit int) {
	if out == nil || len(*out) >= limit || depth > 4 {
		return
	}
	switch v := value.(type) {
	case map[string]any:
		for _, key := range sortedKeys(v) {
			childPath := key
			if path != "" {
				childPath = path + "." + key
			}
			child := v[key]
			if n := listLen(child); n > 0 {
				*out = append(*out, map[string]any{"path": childPath, "item_count": n})
				if len(*out) >= limit {
					return
				}
			}
			collectCollectionSummaries(out, childPath, child, depth+1, limit)
			if len(*out) >= limit {
				return
			}
		}
	case []any:
		for i, child := range v {
			if i >= 3 || len(*out) >= limit {
				return
			}
			collectCollectionSummaries(out, fmt.Sprintf("%s[%d]", path, i), child, depth+1, limit)
		}
	case []map[string]any:
		for i, child := range v {
			if i >= 3 || len(*out) >= limit {
				return
			}
			collectCollectionSummaries(out, fmt.Sprintf("%s[%d]", path, i), child, depth+1, limit)
		}
	}
}

func jsonByteLen(value any) int {
	data, err := json.Marshal(value)
	if err != nil {
		return len(fmt.Sprint(value))
	}
	return len(data)
}

func compactValue(value any, opts Options, depth int) any {
	if depth > 5 {
		return fmt.Sprintf("<%T>", value)
	}
	switch v := value.(type) {
	case nil:
		return nil
	case map[string]any:
		out := map[string]any{}
		for key, child := range v {
			if strings.EqualFold(key, "snapshot_xml") {
				out[key] = fmt.Sprintf("<omitted %d chars>", len(fmt.Sprint(child)))
				continue
			}
			if strings.EqualFold(key, "parameters") {
				if n := listLen(child); n > 0 {
					out["parameter_count"] = n
					out[key] = fmt.Sprintf("<omitted %d parameters>", n)
					continue
				}
			}
			out[key] = compactValue(child, opts, depth+1)
		}
		return out
	case []map[string]any:
		limit := len(v)
		if limit > opts.MaxListItems {
			limit = opts.MaxListItems
		}
		out := make([]any, 0, limit+1)
		for i := 0; i < limit; i++ {
			out = append(out, compactValue(v[i], opts, depth+1))
		}
		if len(v) > limit {
			out = append(out, fmt.Sprintf("<omitted %d items>", len(v)-limit))
		}
		return out
	case []any:
		limit := len(v)
		if limit > opts.MaxListItems {
			limit = opts.MaxListItems
		}
		out := make([]any, 0, limit+1)
		for i := 0; i < limit; i++ {
			out = append(out, compactValue(v[i], opts, depth+1))
		}
		if len(v) > limit {
			out = append(out, fmt.Sprintf("<omitted %d items>", len(v)-limit))
		}
		return out
	case []string:
		if len(v) > opts.MaxListItems {
			return append(firstStrings(v, opts.MaxListItems), fmt.Sprintf("<omitted %d items>", len(v)-opts.MaxListItems))
		}
		return append([]string(nil), v...)
	case string:
		return compactText(v, opts.MaxTextRunes)
	default:
		return v
	}
}

func findPluginContextPack(values ...any) map[string]any {
	for _, value := range values {
		if pack := findPluginContextPackDepth(value, 0); pack != nil {
			return pack
		}
	}
	return nil
}

func findPluginContextPackDepth(value any, depth int) map[string]any {
	if depth > 5 || value == nil {
		return nil
	}
	switch v := value.(type) {
	case map[string]any:
		if isPluginContextPack(v) {
			return v
		}
		for _, key := range sortedKeys(v) {
			child := v[key]
			if pack := findPluginContextPackDepth(child, depth+1); pack != nil {
				return pack
			}
		}
	case []any:
		for _, child := range v {
			if pack := findPluginContextPackDepth(child, depth+1); pack != nil {
				return pack
			}
		}
	case []map[string]any:
		for _, child := range v {
			if pack := findPluginContextPackDepth(child, depth+1); pack != nil {
				return pack
			}
		}
	}
	return nil
}

func isPluginContextPack(m map[string]any) bool {
	schema := strings.TrimSpace(fmt.Sprint(m["schema_version"]))
	if schema == "plugin_grabber_context_pack.v1" {
		return true
	}
	strategy := strings.TrimSpace(fmt.Sprint(m["context_strategy"]))
	return strategy == "summary_first_full_parameters_available" && !isEmptyValue(m["parameter_count"])
}

func summarizeInheritedSnapshot(snapshot map[string]any) map[string]any {
	out := map[string]any{}
	for _, key := range []string{"schema_version", "created_at", "conversation_id", "goal_id", "run_id", "goal_summary"} {
		if value, ok := snapshot[key]; ok && !isEmptyValue(value) {
			out[key] = value
		}
	}
	return out
}

func collectImportantFields(out map[string]any, prefix string, value any, depth, limit int) {
	if depth > 4 || len(out) >= limit {
		return
	}
	switch v := value.(type) {
	case map[string]any:
		for _, key := range sortedKeys(v) {
			child := v[key]
			if len(out) >= limit {
				return
			}
			path := key
			if prefix != "" {
				path = prefix + "." + key
			}
			if isImportantKey(key) && !isEmptyValue(child) {
				out[path] = compactText(fmt.Sprint(child), 400)
				continue
			}
			collectImportantFields(out, path, child, depth+1, limit)
		}
	case []any:
		for i, child := range v {
			if i >= 5 || len(out) >= limit {
				return
			}
			collectImportantFields(out, fmt.Sprintf("%s[%d]", prefix, i), child, depth+1, limit)
		}
	case []map[string]any:
		for i, child := range v {
			if i >= 5 || len(out) >= limit {
				return
			}
			collectImportantFields(out, fmt.Sprintf("%s[%d]", prefix, i), child, depth+1, limit)
		}
	}
}

func isImportantKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	if k == "id" || strings.HasSuffix(k, "_id") || strings.Contains(k, "path") {
		return true
	}
	switch k {
	case "status", "tool", "command_name", "track_name", "clip_name", "plugin_name", "index_path", "built_at", "agent_action_id", "tool_call_id", "goal_id", "run_id":
		return true
	default:
		return false
	}
}

func mapRows(value any) []map[string]any {
	switch rows := value.(type) {
	case []map[string]any:
		return rows
	case []any:
		out := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			if m, ok := row.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func firstNonEmptyMap(row map[string]any, keys ...string) map[string]any {
	for _, key := range keys {
		if m, ok := row[key].(map[string]any); ok && len(m) > 0 {
			return m
		}
	}
	return nil
}

func firstPresent(row map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := row[key]; ok && !isEmptyValue(value) {
			return value
		}
	}
	return nil
}

func mapText(row map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := row[key]; ok && !isEmptyValue(value) {
			return strings.TrimSpace(fmt.Sprint(value))
		}
	}
	return ""
}

func contextText(ctx map[string]any, key string) string {
	if ctx == nil {
		return ""
	}
	if value, ok := ctx[key]; ok && !isEmptyValue(value) {
		return strings.TrimSpace(fmt.Sprint(value))
	}
	return ""
}

func removeEmpty(row map[string]any) {
	for key, value := range row {
		if isEmptyValue(value) {
			delete(row, key)
		}
	}
}

func isEmptyValue(value any) bool {
	if value == nil {
		return true
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	return text == "" || text == "<nil>"
}

func stringSlice(value any) []string {
	switch v := value.(type) {
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			text := strings.TrimSpace(fmt.Sprint(item))
			if text != "" && text != "<nil>" {
				out = append(out, text)
			}
		}
		return out
	default:
		return nil
	}
}

func firstStrings(values []string, limit int) []string {
	if limit <= 0 || limit > len(values) {
		limit = len(values)
	}
	out := make([]string, limit)
	copy(out, values[:limit])
	return out
}

func listLen(value any) int {
	switch v := value.(type) {
	case []any:
		return len(v)
	case []map[string]any:
		return len(v)
	case []string:
		return len(v)
	default:
		return 0
	}
}

func sortedKeys(row map[string]any) []string {
	keys := make([]string, 0, len(row))
	for key := range row {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func firstMessageByRole(messages []llm.Message, role string) string {
	role = strings.ToLower(strings.TrimSpace(role))
	for _, msg := range messages {
		if strings.ToLower(strings.TrimSpace(msg.Role)) == role {
			return msg.Content
		}
	}
	return ""
}

func lastMessageByRole(messages []llm.Message, role string) string {
	role = strings.ToLower(strings.TrimSpace(role))
	for i := len(messages) - 1; i >= 0; i-- {
		if strings.ToLower(strings.TrimSpace(messages[i].Role)) == role {
			return messages[i].Content
		}
	}
	return ""
}

func compactText(text string, max int) string {
	text = strings.TrimSpace(text)
	if max <= 0 {
		return text
	}
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max]) + "...<truncated>"
}

func cloneMap(in map[string]any) map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" && strings.TrimSpace(value) != "<nil>" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// projectLessonContext clones the bounded edu-jam lesson context out of the
// request context. Only the contract fields survive (schema_version, card,
// node{id,title,goal,kind,phase}, assets, selected_clip, allowed, teach,
// latest_result, truncated — LESSON-CONTEXT-PROJECTION-1 (542) added the
// bounded teach/latest_result/kind/phase faces as additive optional keys on
// the same vit.edu_jam.lesson_context.v1 schema; session_tools stays out of
// the snapshot, it is the read-only gate's allowlist source, not model-visible
// content); design-source YAML, the notes table, file paths and every other
// request key are dropped. Rows are rebuilt one by one, so the snapshot never
// aliases the caller's maps: a later request mutation cannot rewrite an
// already-built snapshot. Absent, empty or non-map payloads project to nil so
// the omitempty field keeps old snapshots and their JSON byte-identical.
func projectLessonContext(ctx map[string]any) map[string]any {
	if len(ctx) == 0 {
		return nil
	}
	raw, ok := ctx[LessonContextKey].(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	truncated := lessonContextBool(raw["truncated"])
	out := map[string]any{"schema_version": LessonContextSchemaVersion}
	if card := lessonContextMap(raw["card"]); len(card) > 0 {
		row := map[string]any{}
		if id := lessonContextText(card["id"]); id != "" {
			row["id"] = id
		}
		if title, cut := lessonContextCappedText(card["title"], LessonContextTitleMaxRunes); title != "" {
			row["title"] = title
			truncated = truncated || cut
		}
		if len(row) > 0 {
			out["card"] = row
		}
	}
	if node := lessonContextMap(raw["node"]); len(node) > 0 {
		row := map[string]any{}
		if id := lessonContextText(node["id"]); id != "" {
			row["id"] = id
		}
		if title, cut := lessonContextCappedText(node["title"], LessonContextTitleMaxRunes); title != "" {
			row["title"] = title
			truncated = truncated || cut
		}
		if goal, cut := lessonContextCappedText(node["goal"], LessonContextGoalMaxRunes); goal != "" {
			row["goal"] = goal
			truncated = truncated || cut
		}
		// LESSON-CONTEXT-PROJECTION-1 (542)：步 kind 与相位随投影下发（纪律段
		// 按讲解/答题相位引导；535-REALSTACK-3 证据：模型面 node 只有 id）。
		if kind, cut := lessonContextCappedText(node["kind"], LessonContextTitleMaxRunes); kind != "" {
			row["kind"] = kind
			truncated = truncated || cut
		}
		if phase, cut := lessonContextCappedText(node["phase"], LessonContextTitleMaxRunes); phase != "" {
			row["phase"] = phase
			truncated = truncated || cut
		}
		if len(row) > 0 {
			out["node"] = row
		}
	}
	if rows := mapRows(raw["assets"]); len(rows) > 0 {
		assets := make([]map[string]any, 0, len(rows))
		for _, asset := range rows {
			id := lessonContextText(asset["id"])
			if id == "" {
				continue
			}
			row := map[string]any{"id": id}
			if kind := lessonContextText(asset["kind"]); kind != "" {
				row["kind"] = kind
			}
			assets = append(assets, row)
		}
		if len(assets) > LessonContextMaxItems {
			assets = assets[:LessonContextMaxItems]
			truncated = true
		}
		if len(assets) > 0 {
			out["assets"] = assets
		}
	}
	if clip := lessonContextMap(raw["selected_clip"]); len(clip) > 0 {
		row := map[string]any{}
		if id := lessonContextText(clip["clip_id"]); id != "" {
			row["clip_id"] = id
		}
		if id := lessonContextText(clip["track_id"]); id != "" {
			row["track_id"] = id
		}
		if len(row) > 0 {
			out["selected_clip"] = row
		}
	}
	// LESSON-CONTEXT-PROJECTION-1 (542)：teach 讲稿块有界投影（additive 可选
	// 键；字段闭集 {points,text,listening_focus,common_mistakes,check_question}，
	// 其余键——含答案面/题库原文——不借道进快照）。上限与 chat 侧 builder
	// 同值，投影边界重申一遍并记 truncated。无 teach 键 ⇒ 整键缺席（旧载荷
	// 往返不增键）。
	if teach := lessonContextMap(raw["teach"]); len(teach) > 0 {
		row := map[string]any{}
		if points, cut := lessonContextCappedLines(teach["points"], LessonContextTeachListMaxItems, LessonContextTeachLineMaxRunes); len(points) > 0 {
			row["points"] = points
			truncated = truncated || cut
		}
		if text, cut := lessonContextCappedText(teach["text"], LessonContextTeachTextMaxRunes); text != "" {
			row["text"] = text
			truncated = truncated || cut
		}
		if focus, cut := lessonContextCappedText(teach["listening_focus"], LessonContextTeachLineMaxRunes); focus != "" {
			row["listening_focus"] = focus
			truncated = truncated || cut
		}
		if mistakes, cut := lessonContextCappedLines(teach["common_mistakes"], LessonContextTeachListMaxItems, LessonContextTeachLineMaxRunes); len(mistakes) > 0 {
			row["common_mistakes"] = mistakes
			truncated = truncated || cut
		}
		if question, cut := lessonContextCappedText(teach["check_question"], LessonContextTeachLineMaxRunes); question != "" {
			row["check_question"] = question
			truncated = truncated || cut
		}
		if len(row) > 0 {
			out["teach"] = row
		}
	}
	// LESSON-CONTEXT-PROJECTION-1 (542)：latest_result 作答回执有界投影。
	// 字段闭集=builder（lessonLatestResultForStep）的有界形态：只带回执事实
	// （outcome/hint/verdict/pass/reasons/student_choice/attempt/at/
	// last_attempt_wrong/wrong_at/wrong_attempt），正确答案与题库原文不进
	// 快照；reasons ≤3 条各 ≤200 字；旧载荷无此键 ⇒ 整键缺席。
	if latest := lessonContextMap(raw["latest_result"]); len(latest) > 0 {
		row := map[string]any{}
		latestText := func(key string) {
			if text, cut := lessonContextCappedText(latest[key], LessonContextLatestTextMaxRunes); text != "" {
				row[key] = text
				truncated = truncated || cut
			}
		}
		latestText("outcome")
		latestText("verdict")
		latestText("student_choice")
		latestText("at")
		latestText("wrong_at")
		if value, ok := latest["pass"].(bool); ok {
			row["pass"] = value
		}
		if value, ok := latest["hint"].(bool); ok {
			row["hint"] = value
		}
		if value, ok := latest["last_attempt_wrong"].(bool); ok {
			row["last_attempt_wrong"] = value
		}
		if value := lessonContextInt(latest["attempt"]); value > 0 {
			row["attempt"] = value
		}
		if value := lessonContextInt(latest["wrong_attempt"]); value > 0 {
			row["wrong_attempt"] = value
		}
		if reasons, cut := lessonContextCappedLines(latest["reasons"], LessonContextLatestReasonsMax, LessonContextLatestTextMaxRunes); len(reasons) > 0 {
			row["reasons"] = reasons
			truncated = truncated || cut
		}
		if len(row) > 0 {
			out["latest_result"] = row
		}
	}
	if names := stringSlice(raw["allowed"]); len(names) > 0 {
		allowed := make([]string, 0, len(names))
		for _, name := range names {
			if name = strings.TrimSpace(name); name != "" {
				allowed = append(allowed, name)
			}
		}
		if len(allowed) > LessonContextMaxItems {
			allowed = allowed[:LessonContextMaxItems]
			truncated = true
		}
		if len(allowed) > 0 {
			out["allowed"] = allowed
		}
	}
	if len(out) == 1 {
		return nil // schema_version only: no contract content to inject
	}
	out["truncated"] = truncated
	return out
}

// projectLessonPersonaContext 把请求上下文里的有界画像投影成快照字段（537 返工
// R2）。缺键/空/形状不符 = nil（旧状态缺省语义：无画像，快照 JSON 无该字段，
// 旧记录往返逐字节不变）。字段有界在快照边界重申（防手改 persona.json 越界）；
// 内容截断记 truncated；render_note 是 chat 侧注入的措辞说明，不进快照。
func projectLessonPersonaContext(ctx map[string]any) map[string]any {
	if len(ctx) == 0 {
		return nil
	}
	raw, ok := ctx[LessonPersonaContextKey].(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	truncated := false
	out := map[string]any{"schema_version": LessonPersonaSchemaVersion}
	if user, cut := lessonContextCappedText(raw["user_address"], LessonPersonaAddressMaxRunes); user != "" {
		out["user_address"] = user
		truncated = truncated || cut
	}
	if vit, cut := lessonContextCappedText(raw["vit_address"], LessonPersonaAddressMaxRunes); vit != "" {
		out["vit_address"] = vit
		truncated = truncated || cut
	}
	if text, cut := lessonContextCappedText(raw["persona_text"], LessonPersonaTextMaxRunes); text != "" {
		out["persona_text"] = text
		truncated = truncated || cut
	}
	if len(out) == 1 {
		return nil // schema_version only: no persona content to inject
	}
	out["truncated"] = truncated
	return out
}

func lessonContextMap(value any) map[string]any {
	row, _ := value.(map[string]any)
	return row
}

func lessonContextText(value any) string {
	if value == nil {
		return ""
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "" || text == "<nil>" {
		return ""
	}
	return text
}

func lessonContextCappedText(value any, max int) (string, bool) {
	text := lessonContextText(value)
	if text == "" {
		return "", false
	}
	if max <= 0 {
		return text, false
	}
	runes := []rune(text)
	if len(runes) <= max {
		return text, false
	}
	return string(runes[:max]), true
}

// lessonContextCappedLines 投影字符串行清单（542）：每行截到 maxRunes、总条数
// 截到 maxItems；cut=发生任一截断（行内或条数），调用方并入 truncated。空行
// 跳过；非字符串元素由 stringSlice 忽略（不猜测）。
func lessonContextCappedLines(value any, maxItems, maxRunes int) ([]string, bool) {
	rows := stringSlice(value)
	if len(rows) == 0 {
		return nil, false
	}
	cut := false
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		text, lineCut := lessonContextCappedText(row, maxRunes)
		if text != "" {
			out = append(out, text)
		}
		cut = cut || lineCut
	}
	if len(out) > maxItems {
		out = out[:maxItems]
		cut = true
	}
	if len(out) == 0 {
		return nil, cut
	}
	return out, cut
}

// lessonContextInt 投影计数面（attempt/wrong_attempt）：接受内存 int 与 JSON
// 往返后的 float64；负值/非数值=0（调用方按 >0 落键）。
func lessonContextInt(value any) int {
	switch v := value.(type) {
	case int:
		if v > 0 {
			return v
		}
	case int64:
		if v > 0 {
			return int(v)
		}
	case float64:
		if v > 0 {
			return int(v)
		}
	}
	return 0
}

func lessonContextBool(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(strings.TrimSpace(v), "true")
	default:
		return false
	}
}

// compositionPlanDropOrder is the deterministic over-budget drop sequence
// (contract §4.1: total ≤4000 runes, over-budget cuts disclosed via
// truncated=true). Lowest-information sections drop first; the identity rows
// (schema_version, plan_id, revision) are never dropped.
var compositionPlanDropOrder = []string{
	"bar_addressing",
	"decisions",
	"hooks",
	"assumptions",
	"first_move",
	"open_questions",
	"rules",
	"form_hypothesis",
	"palette",
	"goal",
}

// projectCompositionPlanContext clones the bounded composition plan payload
// out of the request context (contract COMPOSITION-PLAN-CONTRACT-1 §4.1). Only
// the contract fields survive: plan identity, the three axis decisions,
// rules (text + check tier), the latest open questions, assumptions,
// first_move, hook metadata (id/kind/claim/binds_rule — no addressing
// detail), the latest decisions, and the bar-addressing limitation. Every
// rationale column the plan schema defines is dropped here. Rows are rebuilt
// one by one so the snapshot never aliases the caller's maps, and each
// section re-applies its bound regardless of what the chat leg sent. Absent,
// empty or non-map payloads project to nil so the omitempty field keeps old
// snapshots byte-identical. A warning-only payload (corrupt plan file) never
// produces the additive field; the warning returns to Build for
// Snapshot.Warnings — corruption is disclosed, never guessed.
func projectCompositionPlanContext(ctx map[string]any) (map[string]any, string) {
	if len(ctx) == 0 {
		return nil, ""
	}
	raw, ok := ctx[CompositionPlanContextKey].(map[string]any)
	if !ok || len(raw) == 0 {
		return nil, ""
	}
	if warning := compositionPlanText(raw["warning"]); warning != "" {
		return nil, "composition plan context unavailable: " + warning
	}
	truncated := false
	out := map[string]any{"schema_version": CompositionPlanContextSchemaVersion}
	if planID := compositionPlanText(raw["plan_id"]); planID != "" {
		out["plan_id"] = planID
	}
	if revision := compositionPlanInt(raw["revision"]); revision > 0 {
		out["revision"] = revision
	}
	if goal, cut := compositionPlanCapped(raw["goal"], CompositionPlanDecisionMaxRunes); goal != "" {
		out["goal"] = goal
		truncated = truncated || cut
	}
	if palette, cut := compositionPlanCapped(raw["palette"], CompositionPlanDecisionMaxRunes); palette != "" {
		out["palette"] = palette
		truncated = truncated || cut
	}
	if form, cut := compositionPlanCapped(raw["form_hypothesis"], CompositionPlanDecisionMaxRunes); form != "" {
		out["form_hypothesis"] = form
		truncated = truncated || cut
	}
	allRules := mapRows(raw["rules"])
	if len(allRules) > CompositionPlanRulesMaxItems {
		truncated = true
	}
	for _, rule := range compositionPlanFirstRows(allRules, CompositionPlanRulesMaxItems) {
		row := map[string]any{}
		if id := compositionPlanText(rule["rule_id"]); id != "" {
			row["rule_id"] = id
		}
		if text, cut := compositionPlanCapped(rule["text"], CompositionPlanRuleTextMaxRunes); text != "" {
			row["text"] = text
			truncated = truncated || cut
		}
		if check := compositionPlanText(rule["check"]); check != "" {
			row["check"] = check
		}
		if len(row) > 0 {
			existing, _ := out["rules"].([]map[string]any)
			out["rules"] = append(existing, row)
		}
	}
	allQuestions := mapRows(raw["open_questions"])
	if len(allQuestions) > CompositionPlanOpenQuestionsMaxItems {
		truncated = true
	}
	for _, question := range compositionPlanLatestRows(allQuestions, CompositionPlanOpenQuestionsMaxItems) {
		row := map[string]any{}
		if id := compositionPlanText(question["question_id"]); id != "" {
			row["question_id"] = id
		}
		if text, cut := compositionPlanCapped(question["text"], CompositionPlanQuestionMaxRunes); text != "" {
			row["text"] = text
			truncated = truncated || cut
		}
		if len(row) > 0 {
			existing, _ := out["open_questions"].([]map[string]any)
			out["open_questions"] = append(existing, row)
		}
	}
	for _, assumption := range compositionPlanLatestRows(mapRows(raw["assumptions"]), CompositionPlanAssumptionsMaxItems) {
		if text, cut := compositionPlanCapped(assumption["text"], CompositionPlanAssumptionMaxRunes); text != "" {
			existing, _ := out["assumptions"].([]string)
			out["assumptions"] = append(existing, text)
			truncated = truncated || cut
		}
	}
	if firstMove, cut := compositionPlanCapped(raw["first_move"], CompositionPlanFirstMoveMaxRunes); firstMove != "" {
		out["first_move"] = firstMove
		truncated = truncated || cut
	}
	for _, hook := range compositionPlanLatestRows(mapRows(raw["hooks"]), CompositionPlanHooksMaxItems) {
		row := map[string]any{}
		if id := compositionPlanText(hook["hook_id"]); id != "" {
			row["hook_id"] = id
		}
		if kind := compositionPlanText(hook["kind"]); kind != "" {
			row["kind"] = kind
		}
		if claim, cut := compositionPlanCapped(hook["claim"], CompositionPlanHookClaimMaxRunes); claim != "" {
			row["claim"] = claim
			truncated = truncated || cut
		}
		if binds := compositionPlanText(hook["binds_rule"]); binds != "" {
			row["binds_rule"] = binds
		}
		if len(row) > 0 {
			existing, _ := out["hooks"].([]map[string]any)
			out["hooks"] = append(existing, row)
		}
	}
	for _, decision := range compositionPlanLatestRows(mapRows(raw["decisions"]), CompositionPlanDecisionsMaxItems) {
		row := map[string]any{}
		if revision := compositionPlanInt(decision["revision"]); revision > 0 {
			row["revision"] = revision
		}
		if kind := compositionPlanText(decision["kind"]); kind != "" {
			row["kind"] = kind
		}
		if summary, cut := compositionPlanCapped(decision["summary"], CompositionPlanDecisionSummaryMaxRunes); summary != "" {
			row["summary"] = summary
			truncated = truncated || cut
		}
		if len(row) > 0 {
			existing, _ := out["decisions"].([]map[string]any)
			out["decisions"] = append(existing, row)
		}
	}
	if limitation := compositionPlanText(raw["bar_addressing"]); limitation != "" {
		out["bar_addressing"] = limitation
	}
	if len(out) == 1 {
		return nil, "" // schema_version only: no contract content to inject
	}
	// Total budget (ruling T6): drop whole sections lowest-priority-first
	// until the block fits; the cut is disclosed, never silent.
	if compositionPlanTotalRunes(out) > CompositionPlanTotalMaxRunes {
		truncated = true
		for _, key := range compositionPlanDropOrder {
			if compositionPlanTotalRunes(out) <= CompositionPlanTotalMaxRunes {
				break
			}
			delete(out, key)
		}
	}
	out["truncated"] = truncated
	return out, ""
}

// compositionPlanLatestRows keeps the trailing max rows of a payload list
// (contract §4.1: the LATEST open questions / decisions), or everything when
// the list already fits.
func compositionPlanLatestRows(rows []map[string]any, max int) []map[string]any {
	if len(rows) > max {
		rows = rows[len(rows)-max:]
	}
	return rows
}

// compositionPlanFirstRows keeps the leading max rows (contract §4.1: rules
// carry their storage order — no recency semantics), or everything when the
// list already fits.
func compositionPlanFirstRows(rows []map[string]any, max int) []map[string]any {
	if len(rows) > max {
		rows = rows[:max]
	}
	return rows
}

// compositionPlanTotalRunes measures the injection block against the total
// budget: every key name plus every string value, lists included. It is a
// deterministic rune count, not a JSON byte count — the contract bounds
// runes, and the projection owns the exact accounting (executor decision,
// documented in the run progress notes).
func compositionPlanTotalRunes(block map[string]any) int {
	total := 0
	for key, value := range block {
		total += utf8.RuneCountInString(key)
		total += compositionPlanValueRunes(value)
	}
	return total
}

func compositionPlanValueRunes(value any) int {
	switch v := value.(type) {
	case string:
		return utf8.RuneCountInString(v)
	case []map[string]any:
		total := 0
		for _, row := range v {
			total += compositionPlanValueRunes(row)
		}
		return total
	case []string:
		total := 0
		for _, item := range v {
			total += utf8.RuneCountInString(item)
		}
		return total
	case map[string]any:
		total := 0
		for key, child := range v {
			total += utf8.RuneCountInString(key) + compositionPlanValueRunes(child)
		}
		return total
	default:
		if v != nil {
			return utf8.RuneCountInString(fmt.Sprint(v))
		}
		return 0
	}
}

func compositionPlanText(value any) string {
	if value == nil {
		return ""
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "" || text == "<nil>" {
		return ""
	}
	return text
}

func compositionPlanCapped(value any, max int) (string, bool) {
	text := compositionPlanText(value)
	if text == "" {
		return "", false
	}
	if max <= 0 {
		return text, false
	}
	runes := []rune(text)
	if len(runes) <= max {
		return text, false
	}
	return string(runes[:max]), true
}

// compositionPlanInt reads a revision-style integer from int / float64 /
// json.Number payload values (a JSON round trip turns numbers into float64).
// Non-integer or negative values project to 0 so the field is dropped.
func compositionPlanInt(value any) int {
	switch v := value.(type) {
	case int:
		if v > 0 {
			return v
		}
	case int64:
		if v > 0 {
			return int(v)
		}
	case float64:
		if v > 0 && v == float64(int(v)) {
			return int(v)
		}
	case json.Number:
		if n, err := v.Int64(); err == nil && n > 0 {
			return int(n)
		}
	}
	return 0
}
