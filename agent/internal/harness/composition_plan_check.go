package harness

// composition_plan_check.go — COMPOSITION-PLAN-BRIDGE-1 (495, C2): the §5
// verification face (check_composition_plan / score.plan_check, RiskDirect).
//
// Verification NOT analysis (contract §5.1): it only re-derives claims the
// plan itself registered as hooks. Results are disclosure-only (user ruling
// T8 = a): a broken hook blocks nothing and mutates neither the plan nor the
// music — this file never calls Save and never sends a kernel write command.
//
// Verdicts are exactly one of held / broken / unverifiable per hook;
// unverifiable always carries a reason (contract §5.4). Source-resolution
// failures (missing draft, kernel absent, kernel command failure, stale clip
// reference) are unverifiable — a claim is only broken when an evaluation
// actually completed and the data contradicted it.
//
// Reuse (同核复用、语义零漂移, contract §5.2):
//   - interval_compare runs the edu judge registry verbatim
//     (LookupJudge: note_sequence_match / pitch_set_match / rhythm_match);
//     both sides' notes are cut to half-open windows here (JudgeInput
//     contract: judges receive pre-windowed notes), and transposition
//     acceptance rides params.accept_transposed (judge.go semantics:
//     default false).
//   - transformation_present runs edu.DetectTransformations — the same core
//     edu/command.go feeds — and requires the claimed kind's findings to be
//     non-empty with bar anchors inside the claimed bars.
//   - The bar gate mirrors edu/command.go gating (single tempo +
//     tempo_setting_count == 1, time signature available +
//     time_sig_setting_count <= 1, clip origin known; same reason strings) —
//     only hooks addressed via range_bars (and per-bar distribution metrics)
//     need it; range_beats is the kernel-native domain and never gated
//     (contract §5.3).
//   - evidence_refs follow the analyze_midi_transformations shape
//     (`clip:<id>/notes:<a>-<b>+<c>-<d>`); draft-scope sources use
//     `draft:<asset_id>/notes:...` analogously; structure_shape cites the
//     state surface (`state:tracks/...`).
//
// Draft scope decodes the draft library payload (decodeScoreDraftSMF, the
// score_draft_bridge.go family) and is kernel-free; clip scope reads the same
// read-only kernel commands analyze uses (get_project_state /
// get_midi_clip_data / get_midi_clip_notes). Without a kernel connection the
// draft scope still runs; clip hooks come back unverifiable per hook.

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"vit-daw-agent/internal/compositionplans"
	"vit-daw-agent/internal/edu"
	"vit-daw-agent/internal/projectstore"
	"vit-daw-agent/internal/scoredrafts"
)

// Verdict constants — the closed three-value set (contract §5.4).
const (
	compositionPlanHeld         = "held"
	compositionPlanBroken       = "broken"
	compositionPlanUnverifiable = "unverifiable"
)

// compositionPlanWindowEpsilon mirrors edu beatEpsilon (1e-6): a note exactly
// on the window end belongs to the next window (half-open [start, end)).
const compositionPlanWindowEpsilon = 1e-6

// compositionPlanPropertiesWindow / compositionPlanPropertiesStructure are the
// closed v0 metric-name sets for property_window / structure_shape (contract
// §5.2 rows 3–4; unknown names stay in the plan and are refused execution —
// the same fail-honest policy as unknown hook kinds).
var (
	compositionPlanPropertiesWindow = map[string]bool{
		"pitch_min": true, "pitch_max": true, "pitch_range": true,
		"note_count_max": true, "notes_per_bar_max": true, "density_diff_max": true,
	}
	compositionPlanPropertiesStructure = map[string]bool{
		"track_count": true, "track_has_clip": true, "clip_length_beats": true,
	}
)

// compositionPlanCheckSide is one resolved data side (hook target or
// reference). A side can carry usable notes while its bar-conversion basis is
// degraded — two different failure layers: an unresolvable source makes the
// hook unverifiable outright, a degraded basis only bars the bar-addressed
// claims (contract §5.3 fail-honest, no guessing).
type compositionPlanCheckSide struct {
	sourcePrefix string // "draft:<asset_id>" | "clip:<clip_id>"
	notes        []edu.Note

	basisUsable  bool
	basisReason  string
	timesigKnown bool
	numerator    int
	originKnown  bool
	originBeats  float64
}

// compositionPlanCheckEnv carries the per-check caches (one kernel state
// fetch, one decode per draft, one notes fetch per clip) so N hooks over the
// same sources stay O(1) per source. ctx comes from the dispatching call.
type compositionPlanCheckEnv struct {
	ctx    context.Context
	send   edu.KernelSendFunc // nil = no kernel connection
	drafts *scoredrafts.Store

	state        map[string]any
	stateFetched bool
	stateReason  string

	draftSides map[string]*compositionPlanCheckSide
	clipSides  map[string]*compositionPlanCheckSide

	barsRequired     bool
	gateFailRecorded bool
	gateFailReason   string
}

func newCompositionPlanCheckEnv(ctx context.Context, send edu.KernelSendFunc, drafts *scoredrafts.Store) *compositionPlanCheckEnv {
	return &compositionPlanCheckEnv{
		ctx:        ctx,
		send:       send,
		drafts:     drafts,
		draftSides: map[string]*compositionPlanCheckSide{},
		clipSides:  map[string]*compositionPlanCheckSide{},
	}
}

// ---- Harness handler --------------------------------------------------------

// compositionPlanCheck runs the §5 face: load the plan (honest error when the
// project has none), apply the optional hook_ids filter and the temporary
// addressing overrides (never persisted — this command never calls Save),
// evaluate every selected hook, and disclose the three-way summary. Results
// are disclosure-only (T8 = a).
func (h *Harness) compositionPlanCheck(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	roots, err := compositionPlanRootsFromActiveProject()
	if err != nil {
		return nil, err
	}
	store := compositionplans.New(compositionplans.RootForAgentStore(roots.Agent), roots.ProjectUUID)
	plan, err := store.Load()
	if err != nil {
		return nil, err
	}
	if !plan.Present() {
		return nil, fmt.Errorf("check_composition_plan requires a saved composition plan (none in this project; save one first with save_composition_plan)")
	}
	selected, err := compositionPlanSelectHooks(plan.Hooks, cmd)
	if err != nil {
		return nil, err
	}
	if err := compositionPlanApplyOverrides(cmd, selected); err != nil {
		return nil, err
	}

	send := edu.KernelSendFunc(nil)
	if h.kernel != nil {
		send = func(ctx context.Context, kernelCmd map[string]any) (map[string]any, error) {
			reply, _, err := h.kernel.SendCommand(ctx, kernelCmd)
			return reply, err
		}
	}
	drafts := scoredrafts.New(scoredrafts.RootForAgentStore(roots.Agent), roots.ProjectUUID)
	env := newCompositionPlanCheckEnv(ctx, send, drafts)

	hooks := make([]map[string]any, 0, len(selected))
	summary := map[string]int{compositionPlanHeld: 0, compositionPlanBroken: 0, compositionPlanUnverifiable: 0}
	for _, hook := range selected {
		result := env.checkHook(hook)
		summary[result["verdict"].(string)]++
		hooks = append(hooks, result)
	}
	gate := map[string]any{"pass": true, "reason": ""}
	if env.gateFailRecorded {
		gate = map[string]any{"pass": false, "reason": env.gateFailReason}
	}
	return map[string]any{
		"status":            "ok",
		"checked_at":        time.Now().UTC().Format(time.RFC3339),
		"plan_id":           plan.PlanID,
		"plan_revision":     plan.Revision,
		"single_tempo_gate": gate,
		"kernel_connected":  send != nil,
		"unknown_fields":    plan.UnknownFields,
		"hooks":             hooks,
		"summary": map[string]any{
			compositionPlanHeld:         summary[compositionPlanHeld],
			compositionPlanBroken:       summary[compositionPlanBroken],
			compositionPlanUnverifiable: summary[compositionPlanUnverifiable],
		},
	}, nil
}

// compositionPlanRootsFromActiveProject mirrors scoreDraftStoreFromActiveProject
// (contract §2.2 project scoping): no active project = honest failure. Plans
// and the draft library they reference never escape the fork/rebind lifecycle.
func compositionPlanRootsFromActiveProject() (projectstore.Roots, error) {
	roots, ok := projectstore.Current()
	if !ok || strings.TrimSpace(roots.Agent) == "" || strings.TrimSpace(roots.ProjectUUID) == "" {
		return projectstore.Roots{}, fmt.Errorf("composition plan commands require an active project (V2 agent store not bound)")
	}
	return roots, nil
}

// compositionPlanSelectHooks applies the optional hook_ids filter (plan order
// preserved). Requesting an id the plan does not carry is a caller error and
// fails closed — the check never silently shrinks the claim set.
func compositionPlanSelectHooks(hooks []compositionplans.Hook, cmd map[string]any) ([]compositionplans.Hook, error) {
	requested := compositionPlanStringSliceFromAny(cmd["hook_ids"])
	if len(requested) == 0 {
		return append([]compositionplans.Hook{}, hooks...), nil
	}
	byID := map[string]bool{}
	for _, hook := range hooks {
		byID[hook.HookID] = true
	}
	var missing []string
	for _, id := range requested {
		if !byID[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("hook_ids reference hooks the plan does not carry: %s", strings.Join(missing, ", "))
	}
	wanted := map[string]bool{}
	for _, id := range requested {
		wanted[id] = true
	}
	selected := make([]compositionplans.Hook, 0, len(requested))
	for _, hook := range hooks {
		if wanted[hook.HookID] {
			selected = append(selected, hook)
		}
	}
	return selected, nil
}

// compositionPlanApplyOverrides applies the temporary addressing overrides
// (contract §7.1: 临时寻址覆盖，不落盘). Overrides replace hook.Target /
// hook.Reference for this check run only — the plan document is never
// rewritten (this command holds no Save path). Unknown hook ids fail closed.
func compositionPlanApplyOverrides(cmd map[string]any, hooks []compositionplans.Hook) error {
	rows := mapRowsFromAny(cmd["overrides"])
	if len(rows) == 0 {
		return nil
	}
	byID := map[string]*compositionplans.Hook{}
	for i := range hooks {
		byID[hooks[i].HookID] = &hooks[i]
	}
	for i, row := range rows {
		hookID := strings.TrimSpace(firstString(row, "hook_id", "id"))
		if hookID == "" {
			return fmt.Errorf("overrides[%d] requires hook_id", i)
		}
		hook, ok := byID[hookID]
		if !ok {
			return fmt.Errorf("overrides[%d] names unknown hook %q", i, hookID)
		}
		if raw, present := row["target"]; present && raw != nil {
			target, err := compositionPlanHookTargetFromArgs(raw)
			if err != nil {
				return fmt.Errorf("overrides[%d].target: %v", i, err)
			}
			hook.Target = target
		}
		if raw, present := row["reference"]; present && raw != nil {
			reference, err := compositionPlanHookTargetFromArgs(raw)
			if err != nil {
				return fmt.Errorf("overrides[%d].reference: %v", i, err)
			}
			hook.Reference = &reference
		}
	}
	return nil
}

// ---- hook dispatch ----------------------------------------------------------

func (e *compositionPlanCheckEnv) checkHook(hook compositionplans.Hook) map[string]any {
	result := map[string]any{
		"hook_id": hook.HookID,
		"kind":    hook.Kind,
		"claim":   hook.Claim,
	}
	if compositionplans.HookCheckBlocked(hook) {
		result["verdict"] = compositionPlanUnverifiable
		if !compositionplans.KnownHookKinds[hook.Kind] {
			result["reason"] = fmt.Sprintf("hook kind %q 来自更新版本：条目保留在计划中，本版拒执行（R8：保留并披露，其余 hook 照跑）", hook.Kind)
		} else {
			result["reason"] = fmt.Sprintf("hook target scope %q 来自更新版本：条目保留在计划中，本版拒执行（R8）", hook.Target.Scope)
		}
		return result
	}
	switch hook.Kind {
	case compositionplans.HookKindIntervalCompare:
		e.checkIntervalCompare(hook, result)
	case compositionplans.HookKindTransformationPresent:
		e.checkTransformationPresent(hook, result)
	case compositionplans.HookKindPropertyWindow:
		e.checkPropertyWindow(hook, result)
	case compositionplans.HookKindStructureShape:
		e.checkStructureShape(hook, result)
	default:
		result["verdict"] = compositionPlanUnverifiable
		result["reason"] = fmt.Sprintf("hook kind %q 本版无核对路径", hook.Kind)
	}
	return result
}

func (e *compositionPlanCheckEnv) markUnverifiable(result map[string]any, reason string) {
	result["verdict"] = compositionPlanUnverifiable
	result["reason"] = reason
}

func (e *compositionPlanCheckEnv) recordGateFailure(reason string) {
	e.barsRequired = true
	if !e.gateFailRecorded {
		e.gateFailRecorded = true
		e.gateFailReason = reason
	}
}

// ---- side resolution --------------------------------------------------------

// resolveSide resolves one hook target to its data side. A nil side means the
// source itself is unusable (the returned reason is the unverifiable cause).
func (e *compositionPlanCheckEnv) resolveSide(target compositionplans.HookTarget) (*compositionPlanCheckSide, string) {
	switch target.Scope {
	case compositionplans.ScopeDraft:
		return e.draftSide(target.DraftAssetID)
	case compositionplans.ScopeClip:
		return e.clipSide(target.ClipID)
	case compositionplans.ScopeTrack:
		return nil, "本版 track 寻址仅支持 structure_shape 核对；音符级 hook 请改用 draft/clip 寻址（诚实边界，不猜测）"
	default:
		return nil, fmt.Sprintf("hook target scope %q 本版无解析路径", target.Scope)
	}
}

// draftSide decodes the draft library payload (kernel-free, contract §5.2
// row 1: draft 载荷解码). Bar basis comes from the decoded SMF meta; drafts
// start at beat 0 so the origin is known by construction.
func (e *compositionPlanCheckEnv) draftSide(assetID string) (*compositionPlanCheckSide, string) {
	if side, ok := e.draftSides[assetID]; ok {
		return side, ""
	}
	if e.drafts == nil {
		return nil, "草稿库不可用（活动工程未绑定）"
	}
	payload, _, err := e.drafts.LoadPayload(assetID)
	if err != nil {
		return nil, fmt.Sprintf("草稿 %s 重新解析失败（核对时重读，不拿旧引用硬断言——T5）：%v", assetID, err)
	}
	content, err := decodeScoreDraftSMF(payload)
	if err != nil {
		return nil, fmt.Sprintf("草稿 %s 的载荷不可解码为 SMF：%v", assetID, err)
	}
	side := &compositionPlanCheckSide{sourcePrefix: "draft:" + assetID}
	for i, note := range content.Notes {
		side.notes = append(side.notes, edu.Note{
			ID:     fmt.Sprintf("n%d", i+1),
			Pitch:  note.Pitch,
			Start:  note.StartBeats,
			Length: note.LengthBeats,
		})
	}
	switch {
	case content.TempoCount == 0 || content.TempoBPM <= 0:
		side.basisReason = fmt.Sprintf("草稿 %s 缺少可用 tempo 元事件", assetID)
	case content.TempoCount > 1:
		side.basisReason = fmt.Sprintf("草稿 %s 的 tempo 元事件数=%d（多段 tempo 下 bar 换算不可靠）", assetID, content.TempoCount)
	case content.Numerator <= 0:
		side.basisReason = fmt.Sprintf("草稿 %s 的拍号（time signature 元事件）不可用", assetID)
	case content.SignatureCount > 1:
		side.basisReason = fmt.Sprintf("草稿 %s 的 time_sig_setting_count=%d（多段拍号下 bar 换算不可靠）", assetID, content.SignatureCount)
	default:
		side.basisUsable = true
		side.timesigKnown = true
		side.numerator = content.Numerator
		side.originKnown = true
		side.originBeats = 0
	}
	e.draftSides[assetID] = side
	return side, ""
}

// clipSide reads the same read-only kernel commands analyze uses. Kernel
// transport failures are this side's unverifiable cause; a failed state/clip
// fetch degrades only the bar basis (contract §5.3, command.go gating).
func (e *compositionPlanCheckEnv) clipSide(clipID string) (*compositionPlanCheckSide, string) {
	if side, ok := e.clipSides[clipID]; ok {
		return side, ""
	}
	if e.send == nil {
		return nil, "内核未连接：clip/track 核对需要内核连接（draft 寻址不受影响，照跑）"
	}
	notesReply, err := e.send(e.ctx, map[string]any{"cmd": "get_midi_clip_notes", "clip_id": clipID})
	if err != nil {
		return nil, fmt.Sprintf("get_midi_clip_notes(%s) 失败：%v", clipID, err)
	}
	if !compositionPlanReplyOK(notesReply) {
		return nil, fmt.Sprintf("get_midi_clip_notes(%s) 失败：%s", clipID, compositionPlanReplyError(notesReply))
	}
	notes, err := edu.ParseClipNotes(notesReply)
	if err != nil {
		return nil, fmt.Sprintf("get_midi_clip_notes(%s) 回复不可解析：%v", clipID, err)
	}
	side := &compositionPlanCheckSide{sourcePrefix: "clip:" + clipID, notes: notes}

	mc := e.musicContext()
	originKnown := false
	var originBeats float64
	if dataReply, dataErr := e.send(e.ctx, map[string]any{"cmd": "get_midi_clip_data", "clip_id": clipID}); dataErr == nil && compositionPlanReplyOK(dataReply) {
		if startSec, ok := compositionPlanNumberFromAny(dataReply["start_seconds"]); ok && startSec >= 0 &&
			mc.hasTempo && mc.tempoSettingCount == 1 && mc.tempoBPM > 0 {
			originBeats = startSec * mc.tempoBPM / 60.0
			originKnown = true
		}
	}
	side.basisReason = mc.barGateReason(originKnown)
	if side.basisReason == "" {
		side.basisUsable = true
		side.timesigKnown = true
		side.numerator = mc.numerator
		side.originKnown = true
		side.originBeats = originBeats
	}
	e.clipSides[clipID] = side
	return side, ""
}

// compositionPlanMusicContext mirrors edu's music_context extraction
// (command.go parseMusicContext field names and zero-drift gate strings).
type compositionPlanMusicContext struct {
	hasMusicContext   bool
	hasTempo          bool
	tempoBPM          float64
	tempoSettingCount int
	numerator         int
	denominator       int
	timeSigSetCount   int
}

func (m compositionPlanMusicContext) barGateReason(originKnown bool) string {
	// Mirror of the edu/command.go gate (same conditions, same reasons —
	// the gate semantics stay zero-drift).
	switch {
	case !m.hasMusicContext:
		return "get_project_state 未返回 music_context"
	case !m.hasTempo || m.tempoBPM <= 0:
		return "music_context 缺少可用 tempo_bpm"
	case m.tempoSettingCount <= 0:
		return "music_context 未披露 tempo_setting_count（无法确认恒定 tempo）"
	case m.tempoSettingCount > 1:
		return fmt.Sprintf("工程 tempo_setting_count=%d（多段 tempo 下 beat 换算非线性，首版仅支持恒定 tempo）", m.tempoSettingCount)
	case m.numerator <= 0 || m.denominator <= 0:
		return "music_context 拍号（time_signature_numerator/denominator）不可用"
	case m.timeSigSetCount > 1:
		return fmt.Sprintf("工程 time_sig_setting_count=%d（多段拍号下 bar 换算不可靠）", m.timeSigSetCount)
	case !originKnown:
		return "clip 全局起点不可得（get_midi_clip_data 失败或缺 start_seconds/tempo）"
	default:
		return ""
	}
}

func (e *compositionPlanCheckEnv) projectState() map[string]any {
	if e.stateFetched {
		return e.state
	}
	e.stateFetched = true
	if e.send == nil {
		e.stateReason = "内核未连接：structure_shape 核对需要内核连接"
		return nil
	}
	reply, err := e.send(e.ctx, map[string]any{"cmd": "get_project_state"})
	if err != nil {
		e.stateReason = fmt.Sprintf("get_project_state 失败：%v", err)
		return nil
	}
	if !compositionPlanReplyOK(reply) {
		e.stateReason = fmt.Sprintf("get_project_state 失败：%s", compositionPlanReplyError(reply))
		return nil
	}
	e.state = reply
	return e.state
}

func (e *compositionPlanCheckEnv) musicContext() compositionPlanMusicContext {
	var mc compositionPlanMusicContext
	state := e.projectState()
	if state == nil {
		return mc
	}
	raw, ok := state["music_context"].(map[string]any)
	if !ok {
		return mc
	}
	mc.hasMusicContext = true
	if v, ok := compositionPlanNumberFromAny(raw["tempo_bpm"]); ok {
		mc.tempoBPM = v
		mc.hasTempo = true
	}
	if v, ok := compositionPlanNumberFromAny(raw["tempo_setting_count"]); ok {
		mc.tempoSettingCount = int(v)
	}
	if v, ok := compositionPlanNumberFromAny(raw["time_signature_numerator"]); ok {
		mc.numerator = int(v)
	}
	if v, ok := compositionPlanNumberFromAny(raw["time_signature_denominator"]); ok {
		mc.denominator = int(v)
	}
	if v, ok := compositionPlanNumberFromAny(raw["time_sig_setting_count"]); ok {
		mc.timeSigSetCount = int(v)
	}
	return mc
}

// ---- windows ----------------------------------------------------------------

// compositionPlanWindowNotes mirrors edu windowNotes (half-open [start, end)
// with the 1e-6 beat epsilon; order preserved — the detection/judging cores
// sort internally).
func compositionPlanWindowNotes(notes []edu.Note, start, end float64) []edu.Note {
	out := make([]edu.Note, 0, len(notes))
	for _, note := range notes {
		if note.Start >= start-compositionPlanWindowEpsilon && note.Start < end-compositionPlanWindowEpsilon {
			out = append(out, note)
		}
	}
	return out
}

// windowFor slices one side's notes to the target's addressing. Bar windows
// require the side's bar basis (contract §5.3): a degraded basis returns the
// gate reason instead of guessing a conversion.
func (e *compositionPlanCheckEnv) windowFor(side *compositionPlanCheckSide, target compositionplans.HookTarget) ([]edu.Note, string) {
	if target.RangeBeats != nil {
		return compositionPlanWindowNotes(side.notes, target.RangeBeats[0], target.RangeBeats[1]), ""
	}
	if target.RangeBars != nil {
		first, last := target.RangeBars[0], target.RangeBars[1]
		if !side.basisUsable {
			reason := fmt.Sprintf("%s（hook 以 range_bars [%d, %d] 寻址，bar 换算依据不可用，不猜测）", side.basisReason, first, last)
			e.recordGateFailure(reason)
			return nil, reason
		}
		e.barsRequired = true
		start := float64(first-1)*float64(side.numerator) - side.originBeats
		end := float64(last)*float64(side.numerator) - side.originBeats
		return compositionPlanWindowNotes(side.notes, start, end), ""
	}
	return side.notes, ""
}

// compositionPlanBarOf mirrors edu barOf (1-based bar index, floor division).
func compositionPlanBarOf(globalBeat float64, numerator int) int {
	return int(math.Floor(globalBeat/float64(numerator))) + 1
}

// compositionPlanSortedNotes mirrors edu sortedNotes ((Start, Pitch, ID)
// stable order) so evidence refs cite the same canonical ordering the judges
// see.
func compositionPlanSortedNotes(notes []edu.Note) []edu.Note {
	out := append([]edu.Note(nil), notes...)
	sort.SliceStable(out, func(a, b int) bool {
		if math.Abs(out[a].Start-out[b].Start) >= compositionPlanWindowEpsilon {
			return out[a].Start < out[b].Start
		}
		if out[a].Pitch != out[b].Pitch {
			return out[a].Pitch < out[b].Pitch
		}
		return out[a].ID < out[b].ID
	})
	return out
}

// compositionPlanNotesRangeRef renders the analyze_midi_transformations
// evidence shape for one note span (`<source>/notes:<first>-<last>`).
func compositionPlanNotesRangeRef(side *compositionPlanCheckSide, notes []edu.Note) string {
	if len(notes) == 0 {
		return ""
	}
	sorted := compositionPlanSortedNotes(notes)
	return fmt.Sprintf("%s/notes:%s-%s", side.sourcePrefix, sorted[0].ID, sorted[len(sorted)-1].ID)
}

func compositionPlanNoteRef(side *compositionPlanCheckSide, noteID string) string {
	return fmt.Sprintf("%s/notes:%s", side.sourcePrefix, noteID)
}

// ---- interval_compare -------------------------------------------------------

func (e *compositionPlanCheckEnv) checkIntervalCompare(hook compositionplans.Hook, result map[string]any) {
	if hook.Reference == nil {
		e.markUnverifiable(result, "kind=interval_compare 需要 reference 窗（存储层约束；核对不猜测缺侧语义）")
		return
	}
	targetSide, reason := e.resolveSide(hook.Target)
	if targetSide == nil {
		e.markUnverifiable(result, reason)
		return
	}
	referenceSide, reason := e.resolveSide(*hook.Reference)
	if referenceSide == nil {
		e.markUnverifiable(result, reason)
		return
	}
	targetWindow, reason := e.windowFor(targetSide, hook.Target)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	referenceWindow, reason := e.windowFor(referenceSide, *hook.Reference)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	judgeName := strings.TrimSpace(hook.Judge)
	judge, ok := edu.LookupJudge(judgeName)
	if !ok {
		e.markUnverifiable(result, fmt.Sprintf("judge %q 不在 edu 判定器注册表（可用：%s），不猜测", judgeName, strings.Join(edu.RegisteredJudges(), ", ")))
		return
	}
	verdict := judge(edu.JudgeInput{
		JudgeName:        judgeName,
		TargetNotes:      targetWindow,
		ReferenceNotes:   referenceWindow,
		AcceptTransposed: compositionPlanParamsBool(hook.Params, "accept_transposed"),
	})
	detail := map[string]any{
		"judge":   judgeName,
		"passed":  verdict.Passed,
		"summary": verdict.Summary,
	}
	for key, value := range compositionPlanJSONRoundtripMap(verdict.Detail) {
		detail[key] = value
	}
	evidence := []string{}
	if ref := compositionPlanNotesRangeRef(targetSide, targetWindow); ref != "" {
		evidence = append(evidence, ref)
	}
	if ref := compositionPlanNotesRangeRef(referenceSide, referenceWindow); ref != "" {
		evidence = append(evidence, ref)
	}
	if !verdict.Passed {
		// broken 附错音级定位（edu PitchMismatch 先例，contract §5.4）。
		if judgment, ok := detail["judgment"].(map[string]any); ok {
			for _, row := range mapRowsFromAny(judgment["mismatches"]) {
				if noteID := strings.TrimSpace(firstString(row, "note_id")); noteID != "" {
					evidence = append(evidence, compositionPlanNoteRef(targetSide, noteID))
				}
			}
		}
		result["verdict"] = compositionPlanBroken
	} else {
		result["verdict"] = compositionPlanHeld
	}
	result["evidence_refs"] = evidence
	result["detail"] = detail
}

// ---- transformation_present -------------------------------------------------

func (e *compositionPlanCheckEnv) checkTransformationPresent(hook compositionplans.Hook, result map[string]any) {
	side, reason := e.resolveSide(hook.Target)
	if side == nil {
		e.markUnverifiable(result, reason)
		return
	}
	claimed, reason := compositionPlanTransformationKinds(hook.Params)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	minNotes, reason := compositionPlanMinMatchNotes(hook.Params)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	key, reason := compositionPlanKeyFromParams(hook.Params)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	window, reason := e.windowFor(side, hook.Target)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	findings, err := edu.DetectTransformations(window, edu.DetectOptions{
		Transformations: claimed,
		MinMatchNotes:   minNotes,
		Key:             key,
	})
	if err != nil {
		e.markUnverifiable(result, fmt.Sprintf("变换检测核拒绝输入：%v", err))
		return
	}
	matched := make([]edu.Finding, 0, len(findings))
	for _, finding := range findings {
		for _, kind := range claimed {
			if finding.Kind == kind {
				matched = append(matched, finding)
				break
			}
		}
	}
	kept := matched
	if hook.Target.RangeBars != nil {
		first, last := hook.Target.RangeBars[0], hook.Target.RangeBars[1]
		kept = nil
		for _, finding := range matched {
			if compositionPlanFindingBarsWithin(finding, side, first, last) {
				kept = append(kept, finding)
			}
		}
	}
	claimedNames := make([]string, 0, len(claimed))
	for _, kind := range claimed {
		claimedNames = append(claimedNames, string(kind))
	}
	detectedNames := map[string]bool{}
	for _, finding := range matched {
		detectedNames[string(finding.Kind)] = true
	}
	result["detail"] = map[string]any{
		"claimed_kinds":       claimedNames,
		"kinds_found":         compositionPlanSortedKeys(detectedNames),
		"bar_window":          compositionPlanBarWindowEcho(hook.Target),
		"findings_considered": len(matched),
	}
	if len(kept) > 0 {
		result["verdict"] = compositionPlanHeld
		evidence := make([]string, 0, len(kept))
		for _, finding := range kept {
			// analyze_midi_transformations evidence 形态（P5 先例）。
			evidence = append(evidence, fmt.Sprintf("%s/notes:%s-%s+%s-%s",
				side.sourcePrefix,
				finding.Prototype.NoteIDs[0], finding.Prototype.NoteIDs[len(finding.Prototype.NoteIDs)-1],
				finding.Match.NoteIDs[0], finding.Match.NoteIDs[len(finding.Match.NoteIDs)-1]))
		}
		result["evidence_refs"] = evidence
	} else {
		result["verdict"] = compositionPlanBroken
		if ref := compositionPlanNotesRangeRef(side, window); ref != "" {
			result["evidence_refs"] = []string{ref}
		} else {
			result["evidence_refs"] = []string{}
		}
	}
}

// compositionPlanFindingBarsWithin checks a finding's segment bar anchors
// against the claimed bar window (contract §5.2 row 2). Uses the same
// boundary semantics as edu/command.go: a segment end exactly on a barline
// stays in the earlier bar.
func compositionPlanFindingBarsWithin(finding edu.Finding, side *compositionPlanCheckSide, first, last int) bool {
	for _, segment := range []edu.Segment{finding.Prototype, finding.Match} {
		globalStart := side.originBeats + segment.StartBeats
		globalEnd := side.originBeats + segment.EndBeats
		if segment.EndBeats > segment.StartBeats {
			globalEnd -= 1e-9
		}
		barStart := compositionPlanBarOf(globalStart, side.numerator)
		barEnd := compositionPlanBarOf(globalEnd, side.numerator)
		if barEnd < barStart {
			barEnd = barStart
		}
		if barStart < first || barEnd > last {
			return false
		}
	}
	return true
}

func compositionPlanTransformationKinds(params map[string]any) ([]edu.Kind, string) {
	raw, present := params["transformations"]
	if !present || raw == nil {
		return []edu.Kind{edu.KindRepeat, edu.KindSequence, edu.KindInversion, edu.KindRetrograde}, ""
	}
	rows, ok := raw.([]any)
	if !ok {
		return nil, "params.transformations 必须是 [repeat|sequence|inversion|retrograde] 数组"
	}
	seen := map[edu.Kind]bool{}
	kinds := make([]edu.Kind, 0, len(rows))
	for _, item := range rows {
		name := strings.TrimSpace(fmt.Sprint(item))
		kind := edu.Kind(name)
		switch kind {
		case edu.KindRepeat, edu.KindSequence, edu.KindInversion, edu.KindRetrograde:
		default:
			return nil, fmt.Sprintf("params.transformations 含未知变换 %q（valid: repeat, sequence, inversion, retrograde），不猜测", name)
		}
		if !seen[kind] {
			seen[kind] = true
			kinds = append(kinds, kind)
		}
	}
	if len(kinds) == 0 {
		return []edu.Kind{edu.KindRepeat, edu.KindSequence, edu.KindInversion, edu.KindRetrograde}, ""
	}
	return kinds, ""
}

func compositionPlanMinMatchNotes(params map[string]any) (int, string) {
	raw, present := params["min_match_notes"]
	if !present || raw == nil {
		return 3, ""
	}
	value, ok := compositionPlanNumberFromAny(raw)
	if !ok || value != math.Trunc(value) {
		return 0, "params.min_match_notes 必须是整数"
	}
	n := int(value)
	if n == 0 {
		return 3, ""
	}
	if n < 2 {
		return 0, "params.min_match_notes 必须 >= 2（与 edu 检测核一致），不猜测"
	}
	return n, ""
}

func compositionPlanKeyFromParams(params map[string]any) (*edu.Key, string) {
	raw, present := params["key"]
	if !present || raw == nil {
		return nil, ""
	}
	row, ok := raw.(map[string]any)
	if !ok {
		return nil, "params.key 必须是对象 {tonic: 0-11, mode?: \"major\"}"
	}
	tonicValue, ok := compositionPlanNumberFromAny(row["tonic"])
	if !ok || tonicValue != math.Trunc(tonicValue) || tonicValue < 0 || tonicValue > 11 {
		return nil, "params.key.tonic 必须是 0-11 的整数音高类"
	}
	mode := strings.TrimSpace(firstString(row, "mode"))
	if mode != "" && mode != "major" {
		return nil, "params.key.mode 仅支持 \"major\"（留空或 major）"
	}
	return &edu.Key{Tonic: int(tonicValue), Mode: mode}, ""
}

// ---- property_window --------------------------------------------------------

func (e *compositionPlanCheckEnv) checkPropertyWindow(hook compositionplans.Hook, result map[string]any) {
	property := strings.TrimSpace(hook.Property)
	if !compositionPlanPropertiesWindow[property] {
		e.markUnverifiable(result, fmt.Sprintf("property %q 不在本版可计算集合（pitch_min/pitch_max/pitch_range/note_count_max/notes_per_bar_max/density_diff_max），条目保留，不猜测", property))
		return
	}
	side, reason := e.resolveSide(hook.Target)
	if side == nil {
		e.markUnverifiable(result, reason)
		return
	}
	if property == "notes_per_bar_max" && !side.timesigKnown {
		// 逐小节分布需要拍号依据（§5.2 row 3），与 bar 门同一依据面。
		e.recordGateFailure(side.basisReason)
		e.markUnverifiable(result, side.basisReason+"（property=notes_per_bar_max 需要拍号依据）")
		return
	}
	window, reason := e.windowFor(side, hook.Target)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	switch property {
	case "pitch_min":
		e.propertyPitchBound(hook, result, side, window, property, "min_pitch", false)
	case "pitch_max":
		e.propertyPitchBound(hook, result, side, window, property, "max_pitch", true)
	case "pitch_range":
		e.propertyPitchRange(hook, result, side, window)
	case "note_count_max":
		e.propertyNoteCountMax(hook, result, side, window)
	case "notes_per_bar_max":
		e.propertyNotesPerBarMax(hook, result, side, window)
	case "density_diff_max":
		e.propertyDensityDiffMax(hook, result, side, window)
	}
}

func (e *compositionPlanCheckEnv) propertyPitchBound(hook compositionplans.Hook, result map[string]any, side *compositionPlanCheckSide, window []edu.Note, property, param string, isMax bool) {
	threshold, ok := compositionPlanParamsNumber(hook.Params, param)
	if !ok {
		e.markUnverifiable(result, fmt.Sprintf("property=%s 需要 params.%s 阈值（缺参不猜测）", property, param))
		return
	}
	if len(window) == 0 {
		e.markUnverifiable(result, "窗口内无音符（音高属性无证据，不判 held）")
		return
	}
	var offenders []map[string]any
	for _, note := range compositionPlanSortedNotes(window) {
		if (isMax && note.Pitch > int(threshold)) || (!isMax && note.Pitch < int(threshold)) {
			offenders = append(offenders, map[string]any{"note_id": note.ID, "pitch": note.Pitch})
		}
	}
	evidence := []string{}
	if ref := compositionPlanNotesRangeRef(side, window); ref != "" {
		evidence = append(evidence, ref)
	}
	if len(offenders) > 0 {
		result["verdict"] = compositionPlanBroken
		// broken 附错音定位（contract §5.4 out_of_range 形态）。
		result["detail"] = map[string]any{"out_of_range": offenders, param: int(threshold)}
		for _, offender := range offenders {
			evidence = append(evidence, compositionPlanNoteRef(side, offender["note_id"].(string)))
		}
	} else {
		result["verdict"] = compositionPlanHeld
		result["detail"] = map[string]any{param: int(threshold), "note_count": len(window)}
	}
	result["evidence_refs"] = evidence
}

func (e *compositionPlanCheckEnv) propertyPitchRange(hook compositionplans.Hook, result map[string]any, side *compositionPlanCheckSide, window []edu.Note) {
	maxRange, ok := compositionPlanParamsNumber(hook.Params, "max_range_semitones")
	if !ok {
		e.markUnverifiable(result, "property=pitch_range 需要 params.max_range_semitones 阈值（缺参不猜测）")
		return
	}
	if len(window) == 0 {
		e.markUnverifiable(result, "窗口内无音符（音域属性无证据，不判 held）")
		return
	}
	lowest, highest := window[0].Pitch, window[0].Pitch
	for _, note := range window {
		if note.Pitch < lowest {
			lowest = note.Pitch
		}
		if note.Pitch > highest {
			highest = note.Pitch
		}
	}
	observed := highest - lowest
	if float64(observed) > maxRange {
		result["verdict"] = compositionPlanBroken
		result["detail"] = map[string]any{
			"observed_range_semitones": observed,
			"max_range_semitones":      int(maxRange),
			"lowest_pitch":             lowest,
			"highest_pitch":            highest,
		}
	} else {
		result["verdict"] = compositionPlanHeld
		result["detail"] = map[string]any{
			"observed_range_semitones": observed,
			"max_range_semitones":      int(maxRange),
		}
	}
	if ref := compositionPlanNotesRangeRef(side, window); ref != "" {
		result["evidence_refs"] = []string{ref}
	} else {
		result["evidence_refs"] = []string{}
	}
}

func (e *compositionPlanCheckEnv) propertyNoteCountMax(hook compositionplans.Hook, result map[string]any, side *compositionPlanCheckSide, window []edu.Note) {
	maxNotes, ok := compositionPlanParamsNumber(hook.Params, "max_notes")
	if !ok {
		e.markUnverifiable(result, "property=note_count_max 需要 params.max_notes 阈值（缺参不猜测）")
		return
	}
	detail := map[string]any{"note_count": len(window), "max_notes": int(maxNotes)}
	if float64(len(window)) > maxNotes {
		result["verdict"] = compositionPlanBroken
	} else {
		result["verdict"] = compositionPlanHeld
	}
	result["detail"] = detail
	if ref := compositionPlanNotesRangeRef(side, window); ref != "" {
		result["evidence_refs"] = []string{ref}
	} else {
		result["evidence_refs"] = []string{}
	}
}

func (e *compositionPlanCheckEnv) propertyNotesPerBarMax(hook compositionplans.Hook, result map[string]any, side *compositionPlanCheckSide, window []edu.Note) {
	maxPerBar, ok := compositionPlanParamsNumber(hook.Params, "max_notes_per_bar")
	if !ok {
		e.markUnverifiable(result, "property=notes_per_bar_max 需要 params.max_notes_per_bar 阈值（缺参不猜测）")
		return
	}
	if len(window) == 0 {
		e.markUnverifiable(result, "窗口内无音符（逐小节分布无证据，不判 held）")
		return
	}
	counts := map[int]int{}
	for _, note := range window {
		counts[compositionPlanBarOf(side.originBeats+note.Start, side.numerator)]++
	}
	bars := compositionPlanSortedKeysInt(counts)
	var barsOver []map[string]any
	maxSeen := 0
	for _, bar := range bars {
		count := counts[bar]
		if count > maxSeen {
			maxSeen = count
		}
		if float64(count) > maxPerBar {
			barsOver = append(barsOver, map[string]any{"bar": bar, "note_count": count})
		}
	}
	if len(barsOver) > 0 {
		result["verdict"] = compositionPlanBroken
		result["detail"] = map[string]any{"bars_over": barsOver, "max_notes_per_bar": int(maxPerBar)}
	} else {
		result["verdict"] = compositionPlanHeld
		result["detail"] = map[string]any{"max_notes_per_bar": int(maxPerBar), "busiest_bar_count": maxSeen}
	}
	if ref := compositionPlanNotesRangeRef(side, window); ref != "" {
		result["evidence_refs"] = []string{ref}
	} else {
		result["evidence_refs"] = []string{}
	}
}

func (e *compositionPlanCheckEnv) propertyDensityDiffMax(hook compositionplans.Hook, result map[string]any, side *compositionPlanCheckSide, window []edu.Note) {
	maxDiff, ok := compositionPlanParamsNumber(hook.Params, "max_density_diff")
	if !ok {
		e.markUnverifiable(result, "property=density_diff_max 需要 params.max_density_diff 阈值（缺参不猜测）")
		return
	}
	if hook.Reference == nil {
		e.markUnverifiable(result, "property=density_diff_max 需要 reference 窗（密度差是双侧属性）")
		return
	}
	targetDensity, length, reason := compositionPlanDensity(window, hook.Target, side)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	referenceSide, reason := e.resolveSide(*hook.Reference)
	if referenceSide == nil {
		e.markUnverifiable(result, reason)
		return
	}
	referenceWindow, reason := e.windowFor(referenceSide, *hook.Reference)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	referenceDensity, _, reason := compositionPlanDensity(referenceWindow, *hook.Reference, referenceSide)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	diff := math.Abs(targetDensity - referenceDensity)
	if diff > maxDiff {
		result["verdict"] = compositionPlanBroken
	} else {
		result["verdict"] = compositionPlanHeld
	}
	result["detail"] = map[string]any{
		"target_density":      targetDensity,
		"reference_density":   referenceDensity,
		"density_diff":        diff,
		"max_density_diff":    maxDiff,
		"window_length_beats": length,
	}
	evidence := []string{}
	if ref := compositionPlanNotesRangeRef(side, window); ref != "" {
		evidence = append(evidence, ref)
	}
	if ref := compositionPlanNotesRangeRef(referenceSide, referenceWindow); ref != "" {
		evidence = append(evidence, ref)
	}
	result["evidence_refs"] = evidence
}

// compositionPlanDensity computes notes per beat over an explicit window
// (contract §5.2 row 3 "密度差 ≤M"). Density needs a defined window length —
// an unaddressed (whole-source) window has none, so it refuses honestly.
func compositionPlanDensity(window []edu.Note, target compositionplans.HookTarget, side *compositionPlanCheckSide) (float64, float64, string) {
	var length float64
	switch {
	case target.RangeBeats != nil:
		length = target.RangeBeats[1] - target.RangeBeats[0]
	case target.RangeBars != nil && side.numerator > 0:
		length = float64(target.RangeBars[1]-target.RangeBars[0]+1) * float64(side.numerator)
	default:
		return 0, 0, "密度差需要显式窗口（range_beats/range_bars）；整库窗口没有确定的窗长，不猜测"
	}
	if length <= 0 {
		return 0, 0, "密度差窗口长度非正，不猜测"
	}
	return float64(len(window)) / length, length, ""
}

// ---- structure_shape --------------------------------------------------------

func (e *compositionPlanCheckEnv) checkStructureShape(hook compositionplans.Hook, result map[string]any) {
	property := strings.TrimSpace(hook.Property)
	if !compositionPlanPropertiesStructure[property] {
		e.markUnverifiable(result, fmt.Sprintf("property %q 不在本版可计算集合（track_count/track_has_clip/clip_length_beats），条目保留，不猜测", property))
		return
	}
	state := e.projectState()
	if state == nil {
		e.markUnverifiable(result, e.stateReason)
		return
	}
	tracks := mapRowsFromAny(state["tracks"])
	switch property {
	case "track_count":
		e.structureTrackCount(hook, result, tracks)
	case "track_has_clip":
		e.structureTrackHasClip(hook, result, tracks)
	case "clip_length_beats":
		e.structureClipLengthBeats(hook, result)
	}
}

func (e *compositionPlanCheckEnv) structureTrackCount(hook compositionplans.Hook, result map[string]any, tracks []map[string]any) {
	count := len(tracks)
	detail := map[string]any{"track_count": count}
	minTracks, hasMin := compositionPlanParamsNumber(hook.Params, "min_tracks")
	exactTracks, hasExact := compositionPlanParamsNumber(hook.Params, "exact_tracks")
	if !hasMin && !hasExact {
		e.markUnverifiable(result, "property=track_count 需要 params.min_tracks 或 params.exact_tracks（缺参不猜测）")
		return
	}
	passed := true
	if hasExact {
		detail["exact_tracks"] = int(exactTracks)
		if float64(count) != exactTracks {
			passed = false
		}
	}
	if hasMin {
		detail["min_tracks"] = int(minTracks)
		if float64(count) < minTracks {
			passed = false
		}
	}
	if passed {
		result["verdict"] = compositionPlanHeld
	} else {
		result["verdict"] = compositionPlanBroken
	}
	result["detail"] = detail
	result["evidence_refs"] = []string{"state:tracks"}
}

// compositionPlanResolveTrackRef re-resolves a track reference against the
// current state (ruling T5: never hard-assert the recorded id). Ambiguity or
// absence is unverifiable, not broken.
func compositionPlanResolveTrackRef(tracks []map[string]any, ref string) ([]map[string]any, string) {
	var matched []map[string]any
	for _, track := range tracks {
		if firstString(track, "track_id", "id") == ref || firstString(track, "track_name", "name") == ref {
			matched = append(matched, track)
		}
	}
	switch len(matched) {
	case 0:
		return nil, fmt.Sprintf("track_ref %q 解析不到任何轨道（核对时重新解析，不拿旧引用硬断言——T5）", ref)
	case 1:
		return matched, ""
	default:
		return nil, fmt.Sprintf("track_ref %q 匹配到 %d 条轨道（歧义，不猜测）", ref, len(matched))
	}
}

func (e *compositionPlanCheckEnv) structureTrackHasClip(hook compositionplans.Hook, result map[string]any, tracks []map[string]any) {
	ref := strings.TrimSpace(hook.Target.TrackRef)
	if ref == "" {
		ref = compositionPlanParamsString(hook.Params, "track_ref")
	}
	if ref == "" {
		e.markUnverifiable(result, "property=track_has_clip 需要 track_ref（target.track_ref 或 params.track_ref）")
		return
	}
	matched, reason := compositionPlanResolveTrackRef(tracks, ref)
	if reason != "" {
		e.markUnverifiable(result, reason)
		return
	}
	track := matched[0]
	clips := mapRowsFromAny(track["clips"])
	trackID := firstString(track, "track_id", "id")
	detail := map[string]any{"track_ref": ref, "track_id": trackID, "clip_count": len(clips)}
	if len(clips) > 0 {
		result["verdict"] = compositionPlanHeld
	} else {
		result["verdict"] = compositionPlanBroken
	}
	result["detail"] = detail
	result["evidence_refs"] = []string{"state:tracks/" + trackID + "/clips"}
}

func (e *compositionPlanCheckEnv) structureClipLengthBeats(hook compositionplans.Hook, result map[string]any) {
	clipID := strings.TrimSpace(hook.Target.ClipID)
	if clipID == "" {
		clipID = compositionPlanParamsString(hook.Params, "clip_id")
	}
	if clipID == "" {
		e.markUnverifiable(result, "property=clip_length_beats 需要 clip_id（target.clip_id 或 params.clip_id）")
		return
	}
	expected, hasExpected := compositionPlanParamsNumber(hook.Params, "expected_beats")
	if !hasExpected {
		e.markUnverifiable(result, "property=clip_length_beats 需要 params.expected_beats（缺参不猜测）")
		return
	}
	if e.send == nil {
		e.markUnverifiable(result, "内核未连接：clip/track 核对需要内核连接（draft 寻址不受影响，照跑）")
		return
	}
	tolerance := 0.05
	if raw, ok := compositionPlanParamsNumber(hook.Params, "tolerance_beats"); ok && raw >= 0 {
		tolerance = raw
	}
	mc := e.musicContext()
	if mc.tempoBPM <= 0 || !mc.hasTempo || mc.tempoSettingCount != 1 {
		// 长度秒→拍换算走单速度门（§5.2 row 4）；失败原因沿用 bar 门文案。
		reason := mc.barGateReason(true)
		if reason == "" {
			reason = "music_context 未披露 tempo_setting_count（无法确认恒定 tempo）"
		}
		e.recordGateFailure(reason)
		e.markUnverifiable(result, reason+"（clip 长度换算需要恒定 tempo）")
		return
	}
	dataReply, err := e.send(e.ctx, map[string]any{"cmd": "get_midi_clip_data", "clip_id": clipID})
	if err != nil {
		e.markUnverifiable(result, fmt.Sprintf("get_midi_clip_data(%s) 失败：%v", clipID, err))
		return
	}
	if !compositionPlanReplyOK(dataReply) {
		e.markUnverifiable(result, fmt.Sprintf("get_midi_clip_data(%s) 失败：%s（核对时重新解析，不拿旧引用硬断言——T5）", clipID, compositionPlanReplyError(dataReply)))
		return
	}
	lengthSeconds, ok := compositionPlanNumberFromAny(dataReply["length_seconds"])
	if !ok || lengthSeconds < 0 {
		e.markUnverifiable(result, fmt.Sprintf("get_midi_clip_data(%s) 未披露 length_seconds，clip 长度换算不可得", clipID))
		return
	}
	actual := lengthSeconds * mc.tempoBPM / 60.0
	detail := map[string]any{
		"clip_id":           clipID,
		"length_seconds":    lengthSeconds,
		"clip_length_beats": actual,
		"expected_beats":    expected,
		"tolerance_beats":   tolerance,
	}
	if math.Abs(actual-expected) <= tolerance {
		result["verdict"] = compositionPlanHeld
	} else {
		result["verdict"] = compositionPlanBroken
	}
	result["detail"] = detail
	result["evidence_refs"] = []string{"clip:" + clipID + "/length_seconds"}
}

// ---- small helpers ----------------------------------------------------------

func compositionPlanReplyOK(reply map[string]any) bool {
	if reply == nil {
		return false
	}
	status := strings.ToLower(strings.TrimSpace(compositionPlanReplyStatus(reply)))
	return status == "ok" || status == "success"
}

func compositionPlanReplyStatus(reply map[string]any) string {
	if s, ok := reply["status"].(string); ok {
		return s
	}
	return ""
}

func compositionPlanReplyError(reply map[string]any) string {
	if msg := strings.TrimSpace(firstString(reply, "message")); msg != "" {
		return msg
	}
	if msg := strings.TrimSpace(firstString(reply, "error")); msg != "" {
		return msg
	}
	return "status=" + compositionPlanReplyStatus(reply)
}

func compositionPlanParamsBool(params map[string]any, key string) bool {
	if params == nil {
		return false
	}
	value, ok := params[key]
	if !ok {
		return false
	}
	if b, ok := value.(bool); ok {
		return b
	}
	return false
}

func compositionPlanParamsNumber(params map[string]any, key string) (float64, bool) {
	if params == nil {
		return 0, false
	}
	value, ok := params[key]
	if !ok || value == nil {
		return 0, false
	}
	return compositionPlanNumberFromAny(value)
}

func compositionPlanParamsString(params map[string]any, key string) string {
	if params == nil {
		return ""
	}
	if s, ok := params[key].(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

// compositionPlanJSONRoundtripMap normalizes a typed detail (e.g. the edu
// Judgment struct) into plain JSON-shaped maps for the tool reply.
func compositionPlanJSONRoundtripMap(detail map[string]any) map[string]any {
	if detail == nil {
		return map[string]any{}
	}
	data, err := json.Marshal(detail)
	if err != nil {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		return map[string]any{}
	}
	return out
}

func compositionPlanSortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func compositionPlanSortedKeysInt(set map[int]int) []int {
	keys := make([]int, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Ints(keys)
	return keys
}

func compositionPlanBarWindowEcho(target compositionplans.HookTarget) any {
	if target.RangeBars != nil {
		return []int{target.RangeBars[0], target.RangeBars[1]}
	}
	if target.RangeBeats != nil {
		return []float64{target.RangeBeats[0], target.RangeBeats[1]}
	}
	return nil
}
