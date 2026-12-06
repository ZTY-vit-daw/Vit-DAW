package chat

// COMPOSITION-PLAN-INJECT-1：作曲计划有界上下文注入（contract
// COMPOSITION-PLAN-CONTRACT-1 §4.1 注入面 / §4.2 分离边界，裁定 T3/T6）。
//
// 每个请求轮（runAgentLoopChat 组装 chatContext 处）把当前活动工程的作曲计划
// 投影成**纯内存**的有界 payload 写入
// chatContext[contextruntime.CompositionPlanContextKey]；contextruntime.Build
// 以 composition_plan_context（omitempty）字段接收并再次克隆/裁剪（快照边界
// 重施上界，镜像 lesson overlay 先例）。存储根取法与 harness 的
// scoreDraftStoreFromActiveProject 同型：projectstore.Current() →
// compositionplans.RootForAgentStore(roots.Agent) → compositionplans.New →
// Load；不经 harness，不碰内核（零栈）。
//
// 缺省语义（AGENTS §11）：无活动工程 / 无计划 → 不写键，快照字段缺席，
// 旧快照 JSON 字节不变；计划损坏（JSON 损坏 / schema 不符 / 身份不符）→
// payload 只带 warning（contextruntime 投影为 Snapshot.Warnings 披露、注入
// 字段缺席），不猜内容。未知枚举值不是损坏——存储层已接受并标
// unknown_fields，本面照实带出。
//
// 边界（契约 §4.2）：计划不进 legame.json、不进设计源解析路径；与乐局的
// lesson overlay 是互相独立的两个字段（本面写自己的键，不读写 lesson 键）；
// 它是上下文装配面，不是观察投影，不产生 evidence refs。各段的
// rationale 列不注入（上下文税）；hooks 只带编号/类型/claim/绑定的 rule，
// 寻址细节与全文留给 load/check 工具面（卡 495，本卡不实现）。

import (
	"fmt"
	"strings"

	"vit-daw-agent/internal/compositionplans"
	"vit-daw-agent/internal/contextruntime"
	"vit-daw-agent/internal/projectstore"
)

// injectCompositionPlanContext 把当前工程作曲计划的有界投影写入请求上下文。
// chatContext 为 nil 时不动（与拉回注入同型）；payload 为空（无工程/无计划）
// 时不写键。
func injectCompositionPlanContext(chatContext map[string]any) {
	if chatContext == nil {
		return
	}
	if payload := compositionPlanContextPayload(); len(payload) > 0 {
		chatContext[contextruntime.CompositionPlanContextKey] = payload
	}
}

// compositionPlanContextPayload 从活动工程的 agent store 读取计划并投影。
// 读取失败按目标 4 的缺省语义处理：返回 warning-only payload（字段缺席 +
// 警告披露），绝不把损坏文件当空计划或猜测内容。
func compositionPlanContextPayload() map[string]any {
	roots, ok := projectstore.Current()
	if !ok {
		return nil
	}
	agentRoot := strings.TrimSpace(roots.Agent)
	projectUUID := strings.TrimSpace(roots.ProjectUUID)
	if agentRoot == "" || projectUUID == "" {
		return nil
	}
	store := compositionplans.New(compositionplans.RootForAgentStore(agentRoot), projectUUID)
	plan, err := store.Load()
	if err != nil {
		return map[string]any{
			"warning": fmt.Sprintf("composition plan not injected: %v", err),
		}
	}
	if !plan.Present() {
		return nil
	}
	return compositionPlanContextPayloadFromPlan(plan)
}

// compositionPlanContextPayloadFromPlan 组装契约 §4.1 的有界注入内容：
// 计划编号与修订号、goal/palette/form_hypothesis 的决定、rules（正文+核对档）、
// open_questions 最近 3 条、assumptions、first_move、hooks（编号/类型/claim/
// 绑定的 rule，无寻址细节）、decisions 最近 5 条、小节寻址 limitation。
// 所有 rationale 列（goal/palette/form/rule 的 rationale、decision 的 why）
// 不注入。段上界由 contextruntime 投影边界兜底重施，本面只做忠实的有界
// 搬运（截断责任在快照边界统一披露 truncated=true）。
func compositionPlanContextPayloadFromPlan(plan compositionplans.Plan) map[string]any {
	payload := map[string]any{
		"schema_version":  contextruntime.CompositionPlanContextSchemaVersion,
		"plan_id":         strings.TrimSpace(plan.PlanID),
		"revision":        plan.Revision,
		"goal":            strings.TrimSpace(plan.Goal.Decision),
		"palette":         strings.TrimSpace(plan.Palette.Decision),
		"form_hypothesis": strings.TrimSpace(plan.FormHypothesis.Decision),
		"first_move":      strings.TrimSpace(plan.FirstMove.Text),
		"bar_addressing":  strings.TrimSpace(plan.Limitations.BarAddressing),
	}

	rules := make([]map[string]any, 0, len(plan.Rules))
	for _, rule := range plan.Rules {
		rules = append(rules, map[string]any{
			"rule_id": strings.TrimSpace(rule.RuleID),
			"text":    strings.TrimSpace(rule.Text),
			"check":   strings.TrimSpace(string(rule.Check)),
		})
	}
	payload["rules"] = rules

	questions := plan.OpenQuestions
	if len(questions) > contextruntime.CompositionPlanOpenQuestionsMaxItems {
		questions = questions[len(questions)-contextruntime.CompositionPlanOpenQuestionsMaxItems:]
	}
	questionRows := make([]map[string]any, 0, len(questions))
	for _, question := range questions {
		questionRows = append(questionRows, map[string]any{
			"question_id": strings.TrimSpace(question.QuestionID),
			"text":        strings.TrimSpace(question.Text),
		})
	}
	payload["open_questions"] = questionRows

	assumptionRows := make([]map[string]any, 0, len(plan.Assumptions))
	for _, assumption := range plan.Assumptions {
		assumptionRows = append(assumptionRows, map[string]any{
			"text": strings.TrimSpace(assumption.Text),
		})
	}
	payload["assumptions"] = assumptionRows

	hookRows := make([]map[string]any, 0, len(plan.Hooks))
	for _, hook := range plan.Hooks {
		hookRow := map[string]any{
			"hook_id": strings.TrimSpace(hook.HookID),
			"kind":    strings.TrimSpace(hook.Kind),
			"claim":   strings.TrimSpace(hook.Claim),
		}
		if binds := strings.TrimSpace(hook.BindsRule); binds != "" {
			hookRow["binds_rule"] = binds
		}
		hookRows = append(hookRows, hookRow)
	}
	payload["hooks"] = hookRows

	decisions := plan.Decisions
	if len(decisions) > contextruntime.CompositionPlanDecisionsMaxItems {
		decisions = decisions[len(decisions)-contextruntime.CompositionPlanDecisionsMaxItems:]
	}
	decisionRows := make([]map[string]any, 0, len(decisions))
	for _, decision := range decisions {
		decisionRows = append(decisionRows, map[string]any{
			"revision": decision.Revision,
			"kind":     strings.TrimSpace(string(decision.Kind)),
			"summary":  strings.TrimSpace(decision.Summary),
		})
	}
	payload["decisions"] = decisionRows

	return payload
}
