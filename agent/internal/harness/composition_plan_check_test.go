package harness

// composition_plan_check_test.go — COMPOSITION-PLAN-BRIDGE-1 (495, C2) check
// face tests. Zero-stack: draft-scope hooks run against the real draft store
// in t.TempDir(); clip-scope hooks run against a scripted fake kernel sender
// (edu/command_test.go fakeKernel pattern, harness KernelSender seam — the
// real live-clip verification leg belongs to C4's real-stack card).
//
//   - R10: held / broken / unverifiable each at least once on one check run;
//     broken carries note-level localization (out_of_range); a bar-window
//     hook under a multi-tempo project is unverifiable with the gate reason
//     (no guessing) and flips the disclosed single_tempo_gate.
//   - R8: a plan carrying an unknown hook kind (simulated future version) is
//     preserved + disclosed (unknown_fields) — the unknown hook refuses
//     execution while the known hooks still run; nothing is auto-edited.
//   - kernel-absent clip hooks come back unverifiable while draft scope keeps
//     running (contract §5.4 disclosure semantics).

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// planCheckFakeKernel scripts the three read-only kernel commands the check
// face may issue (get_project_state / get_midi_clip_data / get_midi_clip_notes).
type planCheckFakeKernel struct {
	state    map[string]any
	clipData map[string]map[string]any
	notes    map[string]map[string]any
}

func (f *planCheckFakeKernel) SendCommand(_ context.Context, cmd map[string]any) (map[string]any, string, error) {
	clipID := fmt.Sprint(cmd["clip_id"])
	switch cmd["cmd"] {
	case "get_project_state":
		return f.state, "fake", nil
	case "get_midi_clip_data":
		if reply, ok := f.clipData[clipID]; ok {
			return reply, "fake", nil
		}
		return map[string]any{"status": "error", "message": "clip not found: " + clipID}, "fake", nil
	case "get_midi_clip_notes":
		if reply, ok := f.notes[clipID]; ok {
			return reply, "fake", nil
		}
		return map[string]any{"status": "error", "message": "clip not found: " + clipID}, "fake", nil
	default:
		return nil, "fake", fmt.Errorf("unexpected kernel command %v", cmd["cmd"])
	}
}

// planCheckMultiTempoState is the §5.3 gate-failure fixture: tempo disclosed
// but tempo_setting_count=3 (bar conversion refuses, mirrors the edu gate).
func planCheckMultiTempoState() map[string]any {
	return map[string]any{"status": "ok", "music_context": map[string]any{
		"tempo_bpm": 96.0, "tempo_setting_count": 3.0,
		"time_signature": "4/4", "time_signature_numerator": 4.0, "time_signature_denominator": 4.0,
	}}
}

func planCheckHookResult(t *testing.T, check map[string]any, hookID string) map[string]any {
	t.Helper()
	// 进程内结果是 []map[string]any；JSON 往返后是 []any —— 两种形态都收。
	switch hooks := check["hooks"].(type) {
	case []map[string]any:
		for _, hook := range hooks {
			if hook["hook_id"] == hookID {
				return hook
			}
		}
	case []any:
		for _, raw := range hooks {
			hook, _ := raw.(map[string]any)
			if hook["hook_id"] == hookID {
				return hook
			}
		}
	default:
		t.Fatalf("check hooks has unexpected type %T: %v", check["hooks"], check["hooks"])
	}
	t.Fatalf("hook %q missing from check result: %v", hookID, check["hooks"])
	return nil
}

func planCheckHookCount(t *testing.T, check map[string]any) int {
	t.Helper()
	switch hooks := check["hooks"].(type) {
	case []map[string]any:
		return len(hooks)
	case []any:
		return len(hooks)
	default:
		t.Fatalf("check hooks has unexpected type %T: %v", check["hooks"], check["hooks"])
		return 0
	}
}

func planCheckSummary(t *testing.T, check map[string]any) map[string]any {
	t.Helper()
	summary, _ := check["summary"].(map[string]any)
	if summary == nil {
		t.Fatalf("check carries no summary: %v", check)
	}
	return summary
}

// planCheckNum normalizes the in-process numeric shapes (handler ints vs
// JSON-roundtripped float64s) before comparing.
func planCheckNum(t *testing.T, v any) float64 {
	t.Helper()
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	}
	t.Fatalf("expected number, got %T (%v)", v, v)
	return 0
}

// TestCompositionPlanCheckThreeVerdictsR10：一次核对覆盖 held / broken /
// unverifiable 三路；broken 附错音定位；bar 门失败带原因并翻披露门。
func TestCompositionPlanCheckThreeVerdictsR10(t *testing.T) {
	h, _ := compositionPlanTestProject(t, "cp_check_r10")
	referenceID := saveCompositionPlanDraft(t, h, "A 段草稿", []int{60, 64, 67, 72})
	targetID := saveCompositionPlanDraft(t, h, "B 段草稿", []int{62, 66, 69, 74}) // 整体 +2 移调

	args := compositionPlanSaveArgs(targetID)
	// hook_rhythm 的参照侧指向 A 段草稿（节奏一致 → held）。
	hooks, _ := args["hooks"].([]any)
	hookRhythm, _ := hooks[0].(map[string]any)
	hookRhythm["reference"] = map[string]any{"scope": "draft", "draft_asset_id": referenceID, "range_beats": []any{0.0, 4.0}}
	// 追加 clip 寻址的 bar 窗 hook：假内核多段 tempo → 守门不过 → unverifiable。
	args["hooks"] = append(hooks, map[string]any{
		"hook_id": "hook_clip_bars", "kind": "transformation_present",
		"claim":  "第 1-2 小节含原样重复",
		"target": map[string]any{"scope": "clip", "clip_id": "clipX", "range_bars": []any{1.0, 2.0}},
		"params": map[string]any{"transformations": []any{"repeat"}},
	})
	if result := runCompositionPlanCommand(t, h, "save_composition_plan", args); result["status"] != "ok" {
		t.Fatalf("plan save failed: %v", result)
	}

	// 挂上假内核（多段 tempo 工程态 + clipX 音符），走生产分派路径。
	h.kernel = &planCheckFakeKernel{
		state: planCheckMultiTempoState(),
		notes: map[string]map[string]any{
			"clipX": {"status": "ok", "notes": []any{
				map[string]any{"id": "x1", "pitch": 60.0, "start": 0.0, "length": 1.0},
				map[string]any{"id": "x2", "pitch": 64.0, "start": 1.0, "length": 1.0},
			}},
		},
		clipData: map[string]map[string]any{
			"clipX": {"status": "ok", "start_seconds": 0.0},
		},
	}
	check := runCompositionPlanCommand(t, h, "check_composition_plan", nil)
	if check["status"] != "ok" {
		t.Fatalf("check failed: %v", check["error"])
	}
	if check["kernel_connected"] != true || check["unknown_fields"] != false {
		t.Fatalf("check header = %v / %v", check["kernel_connected"], check["unknown_fields"])
	}
	summary := planCheckSummary(t, check)
	// hook_rhythm held；hook_range（74>72）与基础 fixture 的 hook_bars
	// （4 音序列无可重复段）broken；hook_clip_bars 守门 unverifiable。
	if planCheckNum(t, summary["held"]) != 1 || planCheckNum(t, summary["broken"]) != 2 || planCheckNum(t, summary["unverifiable"]) != 1 {
		t.Fatalf("summary = %v, want held=1 broken=2 unverifiable=1", summary)
	}

	held := planCheckHookResult(t, check, "hook_rhythm")
	if held["verdict"] != "held" {
		t.Fatalf("hook_rhythm verdict = %v (%v)", held["verdict"], held["detail"])
	}
	evidence := joinStringSlice(t, held["evidence_refs"])
	if !strings.Contains(evidence, "draft:"+referenceID+"/notes:") || !strings.Contains(evidence, "draft:"+targetID+"/notes:") {
		t.Fatalf("held evidence_refs must cite both draft sides: %v", evidence)
	}

	broken := planCheckHookResult(t, check, "hook_range")
	if broken["verdict"] != "broken" {
		t.Fatalf("hook_range verdict = %v (%v)", broken["verdict"], broken["detail"])
	}
	detail, _ := broken["detail"].(map[string]any)
	outOfRange, _ := detail["out_of_range"].([]any)
	if len(outOfRange) != 1 {
		t.Fatalf("broken must localize the offending note: %v", detail)
	}
	offender, _ := outOfRange[0].(map[string]any)
	if offender["note_id"] != "n4" || planCheckNum(t, offender["pitch"]) != 74 {
		t.Fatalf("out_of_range row = %v, want n4/74", offender)
	}
	if !strings.Contains(joinStringSlice(t, broken["evidence_refs"]), "draft:"+targetID+"/notes:n4") {
		t.Fatalf("broken evidence must cite the offending note: %v", broken["evidence_refs"])
	}

	unverifiable := planCheckHookResult(t, check, "hook_clip_bars")
	if unverifiable["verdict"] != "unverifiable" {
		t.Fatalf("hook_clip_bars verdict = %v", unverifiable["verdict"])
	}
	if !strings.Contains(unverifiable["reason"].(string), "tempo_setting_count=3") {
		t.Fatalf("gate failure must carry the reason: %v", unverifiable["reason"])
	}
	gate, _ := check["single_tempo_gate"].(map[string]any)
	if gate["pass"] != false || !strings.Contains(gate["reason"].(string), "tempo_setting_count=3") {
		t.Fatalf("single_tempo_gate disclosure = %v", gate)
	}
}

// TestCompositionPlanCheckUnknownHookKindR8：未知 kind = 保留并披露、拒执行、
// 其余照跑；核对不自动改计划（revision 与 decisions 不动）。
func TestCompositionPlanCheckUnknownHookKindR8(t *testing.T) {
	h, _ := compositionPlanTestProject(t, "cp_check_r8")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})
	hotID := saveCompositionPlanDraft(t, h, "超高草稿", []int{62, 66, 69, 74})

	args := compositionPlanSaveArgs(themeID)
	hooks, _ := args["hooks"].([]any)
	// hook_range 指向超高草稿（74 > 72 → broken 基线）。
	hookRange, _ := hooks[1].(map[string]any)
	hookRange["target"] = map[string]any{"scope": "draft", "draft_asset_id": hotID, "range_beats": []any{0.0, 8.0}}
	// 模拟未来版本：kind 不在本版闭集内（存储层接受并置 unknown_fields）。
	args["hooks"] = append(hooks, map[string]any{
		"hook_id": "hook_future", "kind": "melody_similarity",
		"claim":  "动机相似度 >= 0.8",
		"target": map[string]any{"scope": "draft", "draft_asset_id": themeID, "range_beats": []any{0.0, 4.0}},
	})
	save := runCompositionPlanCommand(t, h, "save_composition_plan", args)
	if save["status"] != "ok" || save["unknown_fields"] != true {
		t.Fatalf("unknown-kind plan must save with unknown_fields disclosed: %v", save)
	}

	check := runCompositionPlanCommand(t, h, "check_composition_plan", nil)
	if check["status"] != "ok" || check["unknown_fields"] != true {
		t.Fatalf("check must disclose unknown_fields: %v", check)
	}
	summary := planCheckSummary(t, check)
	// hook_rhythm held；hook_range（hotID）与 hook_bars（theme 基础 fixture）
	// broken；hook_future 拒执行 unverifiable → 已知 hook 照跑。
	if planCheckNum(t, summary["unverifiable"]) != 1 || planCheckNum(t, summary["held"]) != 1 || planCheckNum(t, summary["broken"]) != 2 {
		t.Fatalf("known hooks must still run (held=1 broken=2 unverifiable=1), got %v", summary)
	}
	future := planCheckHookResult(t, check, "hook_future")
	if future["verdict"] != "unverifiable" {
		t.Fatalf("unknown kind verdict = %v, want unverifiable", future["verdict"])
	}
	if !strings.Contains(future["reason"].(string), "melody_similarity") ||
		!strings.Contains(future["reason"].(string), "拒执行") {
		t.Fatalf("refusal must name the kind and the policy: %v", future["reason"])
	}

	// 条目保留：load 回读三个 hook 都在；未发生任何自动修改。
	load := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	plan, _ := load["plan"].(map[string]any)
	if planCheckNum(t, plan["revision"]) != 1 {
		t.Fatalf("check must not bump the revision: %v", plan["revision"])
	}
	planHooks, _ := plan["hooks"].([]any)
	if len(planHooks) != 4 {
		t.Fatalf("unknown-kind hook must stay in the plan: %d hooks", len(planHooks))
	}
	decisions, _ := plan["decisions"].([]any)
	if len(decisions) != 0 {
		t.Fatalf("check must not append decisions: %v", plan["decisions"])
	}
}

// TestCompositionPlanCheckClipScopeWithoutKernel：无内核连接 → clip hook
// unverifiable 带原因，draft hook 照跑（契约 §5.4）。
func TestCompositionPlanCheckClipScopeWithoutKernel(t *testing.T) {
	h, _ := compositionPlanTestProject(t, "cp_check_nokernel")
	referenceID := saveCompositionPlanDraft(t, h, "A 段草稿", []int{60, 64, 67, 72})

	args := compositionPlanSaveArgs(referenceID)
	hooks, _ := args["hooks"].([]any)
	hookRhythm, _ := hooks[0].(map[string]any)
	hookRhythm["reference"] = map[string]any{"scope": "draft", "draft_asset_id": referenceID, "range_beats": []any{0.0, 4.0}}
	args["hooks"] = append(hooks, map[string]any{
		"hook_id": "hook_clip", "kind": "interval_compare", "judge": "rhythm_match",
		"claim":     "clipX 与 A 段节奏一致",
		"target":    map[string]any{"scope": "clip", "clip_id": "clipX", "range_beats": []any{0.0, 4.0}},
		"reference": map[string]any{"scope": "draft", "draft_asset_id": referenceID, "range_beats": []any{0.0, 4.0}},
	})
	if result := runCompositionPlanCommand(t, h, "save_composition_plan", args); result["status"] != "ok" {
		t.Fatalf("plan save failed: %v", result)
	}

	check := runCompositionPlanCommand(t, h, "check_composition_plan", nil)
	if check["status"] != "ok" || check["kernel_connected"] != false {
		t.Fatalf("kernel-less check header = %v / %v", check["status"], check["kernel_connected"])
	}
	summary := planCheckSummary(t, check)
	// hook_rhythm 与 hook_range（theme 上限 72 = 阈值 72）held；基础 fixture
	// 的 hook_bars broken；hook_clip 无内核 unverifiable。
	if planCheckNum(t, summary["held"]) != 2 || planCheckNum(t, summary["unverifiable"]) != 1 {
		t.Fatalf("draft scope must keep running without a kernel: %v", summary)
	}
	clipHook := planCheckHookResult(t, check, "hook_clip")
	if clipHook["verdict"] != "unverifiable" || !strings.Contains(clipHook["reason"].(string), "内核未连接") {
		t.Fatalf("clip hook without kernel = %v / %v", clipHook["verdict"], clipHook["reason"])
	}
}

// TestCompositionPlanCheckHookIDsFilterAndOverride：hook_ids 过滤与临时寻址
// 覆盖（不落盘）的最小行为面。
func TestCompositionPlanCheckHookIDsFilterAndOverride(t *testing.T) {
	h, _ := compositionPlanTestProject(t, "cp_check_filter")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})
	hotID := saveCompositionPlanDraft(t, h, "超高草稿", []int{62, 66, 69, 74})

	args := compositionPlanSaveArgs(themeID)
	hooks, _ := args["hooks"].([]any)
	hookRange, _ := hooks[1].(map[string]any)
	hookRange["target"] = map[string]any{"scope": "draft", "draft_asset_id": hotID, "range_beats": []any{0.0, 8.0}}
	if result := runCompositionPlanCommand(t, h, "save_composition_plan", args); result["status"] != "ok" {
		t.Fatalf("plan save failed: %v", result)
	}

	// hook_ids 过滤：只跑指定的 hook（74 > 72 → broken 基线）。
	check := runCompositionPlanCommand(t, h, "check_composition_plan", map[string]any{
		"hook_ids": []any{"hook_range"},
	})
	summary := planCheckSummary(t, check)
	if planCheckNum(t, summary["broken"]) != 1 || planCheckNum(t, summary["held"]) != 0 || planCheckNum(t, summary["unverifiable"]) != 0 {
		t.Fatalf("filtered summary = %v", summary)
	}
	if planCheckHookCount(t, check) != 1 {
		t.Fatalf("filter must select exactly one hook: %v", check["hooks"])
	}

	// 未知 hook_id fail-closed。
	check = runCompositionPlanCommand(t, h, "check_composition_plan", map[string]any{
		"hook_ids": []any{"hook_missing"},
	})
	if check["status"] != "error" || !strings.Contains(check["error"].(string), "hook_missing") {
		t.Fatalf("unknown hook_ids must fail closed: %v", check)
	}

	// overrides：临时把窗口收窄到 [0,2)（只剩 62/66）→ held；计划本身不动。
	check = runCompositionPlanCommand(t, h, "check_composition_plan", map[string]any{
		"hook_ids":  []any{"hook_range"},
		"overrides": []any{map[string]any{"hook_id": "hook_range", "target": map[string]any{"scope": "draft", "draft_asset_id": hotID, "range_beats": []any{0.0, 2.0}}}},
	})
	if check["status"] != "ok" {
		t.Fatalf("override check failed: %v", check["error"])
	}
	ranged := planCheckHookResult(t, check, "hook_range")
	if ranged["verdict"] != "held" {
		t.Fatalf("override narrowed the window to notes 62/66 → must hold: %v", ranged)
	}
	load := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	plan, _ := load["plan"].(map[string]any)
	planHooks, _ := plan["hooks"].([]any)
	planHookRange, _ := planHooks[1].(map[string]any)
	target, _ := planHookRange["target"].(map[string]any)
	beats, _ := target["range_beats"].([]any)
	if beats[1] != 8.0 || target["draft_asset_id"] != hotID {
		t.Fatalf("overrides must never persist: %v", target)
	}
}

func joinStringSlice(t *testing.T, raw any) string {
	t.Helper()
	rows, ok := raw.([]any)
	if !ok {
		t.Fatalf("expected string list, got %T (%v)", raw, raw)
	}
	parts := make([]string, 0, len(rows))
	for _, row := range rows {
		parts = append(parts, fmt.Sprint(row))
	}
	return strings.Join(parts, ", ")
}
