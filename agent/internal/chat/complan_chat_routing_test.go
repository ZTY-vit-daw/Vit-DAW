package chat

// complan_chat_routing_test.go — CHAT-COMPLAN-VISIBILITY-1 (509) chat routing
// tests. Defect shape replayed offline from 501 leg B
// (coord/runs/PLAN-REALSTACK-TAX-1/realstack_20261125_2024_legB): the goal
// text names save_composition_plan / save_score_draft / promote_score_draft
// explicitly, yet the narrowed turn disclosed none of them — its incidental
// 提升/clip/note vocabulary armed mix/clip/midi, and no allowlist carried the
// composition-plan or score-draft rows ("缺行即遮蔽", same mechanism family
// as the 490/276/282 whitelist anchors). On the pre-fix tree these tests
// FAIL; on the fixed tree they PASS.

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/harness"
)

// legBCompPlanTaskMessage is the verbatim leg B round task message
// (scripts/composition_plan_smoke.py task_message) — the exact text whose
// narrowed turn shadowed both tool families.
const legBCompPlanTaskMessage = "请为当前工程完成一次作曲计划落地，全程用工具面完成：" +
	"1) 存一份谱面草稿（save_score_draft，16 拍、两段 8 拍严格重复）并显式提升到轨道上（promote_score_draft）；" +
	"2) 用 save_composition_plan 写一份完整计划，hooks 至少两条（一条 draft 寻址、一条 clip 寻址）；" +
	"3) 调用 check_composition_plan 核对你的 hooks；" +
	"4) 根据核对结果至少修订一次计划：再 save_composition_plan 一次并带上 revision_note。" +
	"完成后简要汇报 plan_id、最终修订号与核对结论。"

// 1) Whitelist-row-in-volume test (490 timesig_table_whitelist_test.go same
// shape): a missing line shadows the tool from every narrowed turn, so the
// allowlist function must carry the whole card-509 tool family. Rows are the
// MODEL tool-face names (catalog.go: save_composition_plan →
// composition_plan.save, check_composition_plan → score.plan_check,
// list/save/promote_score_draft → score_draft.*); the command names the leg
// B goal text spells out live only on the /agent/invoke face.
func TestAgentLoopCompositionToolsCarryCompPlanAndScoreDraftFamilies(t *testing.T) {
	allowed := map[string]bool{}
	for _, name := range agentLoopCompositionTools() {
		allowed[name] = true
	}
	for _, want := range []string{
		// 495 composition-plan family (tool face)
		"composition_plan.save", "composition_plan.load", "score.plan_check",
		// 450 score-draft family (tool face, card-named rows)
		"score_draft.save", "score_draft.promote", "score_draft.list",
	} {
		if !allowed[want] {
			t.Fatalf("agentLoopCompositionTools missing %s (缺行即遮蔽)", want)
		}
	}
}

// 2) Routing classification test: composition messages arm the composition
// pack; unrelated turns stay byte-for-byte (additive-only discipline).
func TestCompositionIntentArmsCompositionPack(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{legBCompPlanTaskMessage, true},                // 501 leg B verbatim shape
		{"用 save_composition_plan 写一份作曲计划", true}, // tool-name compound
		{"帮我写一份作曲计划", true},                        // plan wording
		{"先存一份谱面草稿再提升", true},                    // score-draft wording
		{"save a score draft for me", true},            // english compound
		{"为副歌写一个 composition plan", true},          // english plan phrase
		{"写一段旋律", false},                               // bare midi intent
		{"帮我看整体混音", false},                             // mix turn
		{"鼓声大一点", false},                                // drum/mix wording
		{"导入工程音频素材", false},                           // project audio turn
		{"做全工程 B2 静态平衡", false},                       // static mix turn
		{"把这条轨道静音", false},                             // track turn
		{"换成小提琴音色", false},                              // preset turn
	} {
		caps := agentLoopCapabilityNames(tc.text, nil)
		got := false
		for _, capability := range caps {
			if capability == "composition" {
				got = true
				break
			}
		}
		if got != tc.want {
			t.Fatalf("agentLoopCapabilityNames(%q) composition=%v want %v (caps=%+v)", tc.text, got, tc.want, caps)
		}
	}
}

// Additive-only pin: the leg B message's incidental pack hits (mix from
// 提升, clip from "一条 clip 寻址", midi from "revision_note" containing
// "note") must stay armed exactly as before — the composition pack joins
// them, it does not replace them.
func TestCompositionIntentKeepsExistingPacksArmed(t *testing.T) {
	caps := agentLoopCapabilityNames(legBCompPlanTaskMessage, nil)
	seen := map[string]bool{}
	for _, capability := range caps {
		seen[capability] = true
	}
	for _, want := range []string{"composition", "mix", "clip", "midi"} {
		if !seen[want] {
			t.Fatalf("leg B shape lost existing pack %q after the 509 fix (caps=%+v)", want, caps)
		}
	}
}

// 3) Disclosure assertion: the leg B narrowed turn must now expose the whole
// tool family in the Allowed tools list, and the capability-pack summary must
// disclose them (pre-fix this turn's Allowed tools carried only the
// incidentally-armed packs — the 501 leg B defect face).
func TestCompositionTurnDisclosesCompPlanAndScoreDraftTools(t *testing.T) {
	server := &Server{harness: harness.New(nil, nil, nil)}
	caps := agentLoopCapabilityNames(legBCompPlanTaskMessage, nil)
	tools := toolNamesForAgentLoopCapabilities(server.harness, agentModeDefault, caps)
	seen := map[string]bool{}
	for _, name := range tools {
		seen[name] = true
	}
	for _, want := range []string{
		"composition_plan.save", "composition_plan.load", "score.plan_check",
		"score_draft.save", "score_draft.promote", "score_draft.list",
	} {
		if !seen[want] {
			t.Fatalf("narrowed leg B turn missing %s in the Allowed tools list (tools=%d)", want, len(tools))
		}
	}
	// Disclosure only: composition_plan.save / score_draft.save /
	// score_draft.promote (commands save_composition_plan / save_score_draft
	// / promote_score_draft) are RiskConfirm — they become callable through
	// the pending-confirmation chain, nothing else changes. The summary still
	// must name the disclosed family (pack registry has no composition entry
	// by design; the tools surface through the shared-support disclosure).
	summary := server.harness.ModelCatalogSummaryForCapabilityPacks(caps, tools)
	if strings.TrimSpace(summary) == "" {
		t.Fatal("capability pack summary must be non-empty for the composition turn")
	}
	for _, fragment := range []string{"composition_plan.save", "score_draft.save", "score_draft.promote", "score.plan_check"} {
		if !strings.Contains(summary, fragment) {
			t.Fatalf("pack summary missing %q", fragment)
		}
	}
}
