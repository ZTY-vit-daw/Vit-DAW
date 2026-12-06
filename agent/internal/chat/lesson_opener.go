package chat

// LESSON-LLM-OPENER-1（C 层）：进入讲解步时由真实 LLM 依据「已核对备课材料」
// 现场生成 1–3 句开场白，随 enter_step 成功回执 additive 下发（`opener`）。
//
// 边界（卡 §一红线）：
//   - 不改 agent/internal/lessonrun：回执注入在 HTTP 层用 marshal→map 完成；
//   - 只对 mode=work 且 kind ∈ {opening, knowledge} 生成；review/redo 不生成；
//   - 模型只拿已核对材料（不给题库答案/选项/题号，也不给内部 ref ID）；
//   - 输出过形状/禁用词校验；任何失败静默返回 ""（不影响 enter_step 成功）；
//   - 开关 VIT_LESSON_LLM_OPENER 默认关。
//
// 缓存：按 `project_uuid|step_id|document_sha256` 记忆已验证的开场白（上限 64
// 条，超限整表清空——演示规模无需 LRU），命中不再调用 LLM。缓存只存「已过校验」
// 的文本，失败结果不缓存（下次进入可重试）。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/llm"
)

const (
	// lessonOpenerEnvVar 是唯一开关；1/true/on/yes（大小写不敏感）为真。
	lessonOpenerEnvVar = "VIT_LESSON_LLM_OPENER"
	// lessonOpenerModelEnvVar 可选：只给开场白用的模型（未设=沿用默认模型）。
	lessonOpenerModelEnvVar = "VIT_LESSON_LLM_OPENER_MODEL"
	// lessonOpenerDebugEnvVar 可选：把生成/拒绝的原文打进 agent 日志（质量排查用）。
	lessonOpenerDebugEnvVar = "VIT_LESSON_LLM_OPENER_DEBUG"
	// lessonOpenerMaxTokens 是输出上限（1–3 句短话）。
	lessonOpenerMaxTokens = 220
	// lessonOpenerCacheLimit 是进程内缓存上限（条）。
	lessonOpenerCacheLimit = 64
	// 输出形状（卡 §四）：去首尾空白后 8–140 字、换行 ≤2、句末标点 ≤3。
	lessonOpenerMinRunes      = 8
	lessonOpenerMaxRunes      = 140
	lessonOpenerMaxNewlines   = 2
	lessonOpenerMaxSentences  = 3
	// lessonOpenerTeachtTextMax 是喂给模型的讲稿参考上限（只作参考，不让模型
	// 把整段讲稿拖进请求）。
	lessonOpenerTeachTextMax = 800
	// lessonOpenerPointsMax 是喂给模型的已核对要点上限。
	lessonOpenerPointsMax = 8
)

// lessonOpenerTimeout 是「生成开场白」的单次总预算（卡 §二.1：2.5s）。
// 变量形态便于测试注入短超时；默认值即卡面值。
var lessonOpenerTimeout = 2500 * time.Millisecond

// lessonOpenerSystemPrompt 是教师人设提示词（v2，2026-11-27 晚：用户反馈首版
// 表达太次 → 收紧到 1–2 句、加语气示例、禁止总结整节课/预告后面）。
const lessonOpenerSystemPrompt = `你是 Vit，一位带高二学生上音乐模拟课的老师。现在要开始讲这一小节。

只输出你对学生说的开场话本身：1–2 句，最多 70 个汉字。口语短句，像当面说话。
第一句给一个学生马上能做的动作（听哪一小节、看哪段谱、比较哪两个音）；第二句只给这一小节的结论或术语。
不要总结整节课、不要预告后面、不要说「最后你要……」，也不要列学习路线。
只让学生使用「本步可用材料」里标为「有」的东西：没有谱例就不要说看谱/看这段谱；没有试听就不要说听/再听一遍；什么都没有就让学生想一个音、哼一个音。
只用下面「备课材料」里的已核对事实；不要补充材料外的说法；不要说「教材里说」除非材料明确写了。
不要提「讲稿/稿子/材料/资产 ID/题号」；不要提前说题目答案；不要替学生答题。
如果这一小节是实践或收尾，直接用一句话说清这一步要做什么。
不要输出标题、列表、Markdown、引号包裹的整段话。

例子（只学语气，不要照抄内容）：
- 听开头第 1 小节，四个八分音符是不是都在同一个高度上？这就是同音反复。
- 看谱上第 1 到第 4 小节，找一找哪些音是一个挨一个走的。`

// lessonOpenerInternalTokens 是禁止出现在输出里的内部串（卡 §四；小写比较）。
var lessonOpenerInternalTokens = []string{
	"-v2", "pitch-", "score", "asset", "step_", "题号", "答案是", "选项", "a.", "b.", "c.",
}

// lessonOpenerMetaWords 是禁止出现在输出里的元话语词（卡 §四）。
var lessonOpenerMetaWords = []string{"讲稿", "稿子", "材料", "资产"}

// lessonOpenerResolveEngine 解析 LLM 引擎（与 A-4 软条件评议同型的
// automationClarifyHandoffEngine 存在性解析）。包级变量=测试注入缝：单测用桩
// 引擎配置，不读本机 ~/.vit/config.json。
var lessonOpenerResolveEngine = func(s *Server) (config.EngineConfig, bool) {
	return s.automationClarifyHandoffEngine()
}

// lessonOpenerCache 是进程内开场白缓存（键=project_uuid|step_id|document_sha256）。
var lessonOpenerCache = struct {
	mu      sync.Mutex
	entries map[string]string
}{entries: make(map[string]string)}

func lessonOpenerCached(key string) (string, bool) {
	lessonOpenerCache.mu.Lock()
	defer lessonOpenerCache.mu.Unlock()
	text, ok := lessonOpenerCache.entries[key]
	return text, ok && text != ""
}

func lessonOpenerStore(key, text string) {
	lessonOpenerCache.mu.Lock()
	defer lessonOpenerCache.mu.Unlock()
	if lessonOpenerCache.entries == nil {
		lessonOpenerCache.entries = make(map[string]string)
	}
	if len(lessonOpenerCache.entries) >= lessonOpenerCacheLimit {
		// 超限整表清空：演示规模下无需 LRU；下次进入重新生成。
		lessonOpenerCache.entries = make(map[string]string)
	}
	lessonOpenerCache.entries[key] = text
}

// resetLessonOpenerCache 清空缓存（测试卫生；生产代码不调用）。
func resetLessonOpenerCache() {
	lessonOpenerCache.mu.Lock()
	defer lessonOpenerCache.mu.Unlock()
	lessonOpenerCache.entries = make(map[string]string)
}

// lessonOpenerEnabled 报告开关是否打开（默认关）。
func lessonOpenerEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(lessonOpenerEnvVar))) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

// lessonOpenerDebugEnabled 报告是否把开场白原文打进日志（默认关）。
func lessonOpenerDebugEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(lessonOpenerDebugEnvVar))) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

// lessonEnterStepReceipt 组装 enter_step 的 HTTP 响应体：默认原样回执（与旧行为
// 逐字节一致）；满足「开关开 + mode=work + kind ∈ {opening, knowledge}」且生成
// 成功时，把回执 marshal 成 map 并 additive 写入 "opener"，不改 lessonrun 类型。
// 任何失败（绑定缺失/文档不可读/LLM 超时/校验不合格）都原样返回回执。
func (s *Server) lessonEnterStepReceipt(ctx context.Context, req lessonEnterStepRequest, receipt *lessonrun.EnterReceipt) any {
	if s == nil || receipt == nil || !lessonOpenerEnabled() {
		return receipt
	}
	if receipt.Mode != "work" {
		return receipt
	}
	switch receipt.Step.Kind {
	case lessonrun.KindOpening, lessonrun.KindKnowledge:
	default:
		return receipt
	}
	opener := s.lessonOpenerFor(ctx, req.ProjectPath, req.ProjectUUID, receipt.Step.StepID)
	if opener == "" {
		return receipt
	}
	payload, err := json.Marshal(receipt)
	if err != nil {
		return receipt
	}
	var out map[string]any
	if err := json.Unmarshal(payload, &out); err != nil {
		return receipt
	}
	out["opener"] = opener
	return out
}

// lessonOpenerFor 生成/取缓存当前步的开场白。任何失败返回 ""（静默回退到
// teach.text，不把 LLM 错误暴露成课程错误）。
//
// 材料读取与 A 层同源：lessondoc.LoadBinding → ReadDocument；只取该步 teach
// 的 points/text/score/audition 与 brief.audience，不读题库。
func (s *Server) lessonOpenerFor(ctx context.Context, projectPath, projectUUID, stepID string) string {
	if s == nil || s.llm == nil {
		return ""
	}
	stepID = strings.TrimSpace(stepID)
	if stepID == "" || strings.TrimSpace(projectPath) == "" || strings.TrimSpace(projectUUID) == "" {
		return ""
	}
	root, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		return ""
	}
	binding, bound, err := lessondoc.LoadBinding(root)
	if err != nil || !bound {
		return ""
	}
	doc, data, err := lessondoc.ReadDocument(binding.DocumentPath)
	if err != nil || doc == nil {
		return ""
	}
	step := lessonOpenerStepOf(doc, stepID)
	if step == nil {
		return ""
	}
	switch step.Kind {
	case lessonrun.KindOpening, lessonrun.KindKnowledge:
	default:
		return ""
	}
	// 537 LEGAME-PERSONA-1：工程级画像并入开场白（system prompt 后缀 + 缓存键
	// 追加画像指纹——画像变化后按对应画像重新生成，不命中旧缓存）。
	persona := loadLessonPersona(projectPath, projectUUID)
	personaCollected := persona.Status == lessonPersonaStatusCollected
	cacheKey := lessonOpenerCacheKey(projectUUID, stepID, lessondoc.DocumentSHA256(data))
	if personaCollected {
		cacheKey += "|p:" + lessonPersonaDigest(persona)
	}
	if cached, ok := lessonOpenerCached(cacheKey); ok {
		return cached
	}
	cfg, ok := lessonOpenerResolveEngine(s)
	if !ok {
		return ""
	}
	// v2：开场白可单独指定更强的模型（env 覆盖；未设=沿用默认模型）。
	if model := strings.TrimSpace(os.Getenv(lessonOpenerModelEnvVar)); model != "" {
		cfg.DefaultModel = model
	}
	callCtx, cancel := context.WithTimeout(ctx, lessonOpenerTimeout)
	defer cancel()
	systemPrompt := lessonOpenerSystemPrompt
	if personaCollected {
		systemPrompt = lessonPersonaOpenerSystemPrompt(systemPrompt, persona)
	}
	resp, err := s.llm.CompleteRequest(callCtx, cfg, llm.Request{
		Messages: []llm.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: lessonOpenerMaterialPrompt(doc, step)},
		},
		Metadata: llm.RequestMetadata{Source: "lesson_opener"},
		// 卡 §二.1：max_tokens=220、2.5s 总预算（TimeoutIsTotalBudget 让重试也
		// 落在同一 deadline 内，enter_step 不会因重试退化成 Timeout×3）。
		MaxOutputTokens:      lessonOpenerMaxTokens,
		Timeout:              lessonOpenerTimeout,
		TimeoutIsTotalBudget: true,
	})
	if err != nil {
		if lessonOpenerDebugEnabled() && s.logger != nil {
			s.logger.Info("[lesson_opener] step=%s error=%q", stepID, err.Error())
		}
		return ""
	}
	text, ok := validateLessonOpener(resp.Text)
	if !ok {
		if lessonOpenerDebugEnabled() && s.logger != nil {
			s.logger.Info("[lesson_opener] step=%s rejected raw=%q", stepID, resp.Text)
		}
		return ""
	}
	if lessonOpenerDebugEnabled() && s.logger != nil {
		s.logger.Info("[lesson_opener] step=%s accepted text=%q", stepID, text)
	}
	lessonOpenerStore(cacheKey, text)
	return text
}

// lessonOpenerCacheKey 拼缓存键（卡 §二.1：project_uuid|step_id|document_sha256）。
func lessonOpenerCacheKey(projectUUID, stepID, documentSHA256 string) string {
	return strings.Join([]string{projectUUID, stepID, documentSHA256}, "|")
}

// lessonOpenerStepOf 在文档课程骨架里找该步（找不到=nil，不猜）。
func lessonOpenerStepOf(doc *lessondoc.Document, stepID string) *lessondoc.Step {
	if doc == nil {
		return nil
	}
	for i := range doc.Course.Steps {
		if doc.Course.Steps[i].ID == stepID {
			return &doc.Course.Steps[i]
		}
	}
	return nil
}

// lessonOpenerMaterialPrompt 按步拼装备课材料片段：课程名、教学对象、本步
// 标题/类型、已核对要点、讲稿参考（标注不要逐字念）、材料引用的小节范围
// （不给内部 ref ID）。
func lessonOpenerMaterialPrompt(doc *lessondoc.Document, step *lessondoc.Step) string {
	var b strings.Builder
	b.WriteString("备课材料：\n")
	if doc != nil {
		if title := strings.TrimSpace(doc.Title); title != "" {
			fmt.Fprintf(&b, "课程：%s\n", title)
		}
		if audience := lessonOpenerBriefAudience(doc.Brief); audience != "" {
			fmt.Fprintf(&b, "教学对象：%s\n", audience)
		}
	}
	if step == nil {
		return b.String()
	}
	title := strings.TrimSpace(step.Title)
	if title == "" {
		title = lessonOpenerKindLabel(step.Kind)
	}
	fmt.Fprintf(&b, "本步：%s（%s）\n", title, lessonOpenerKindLabel(step.Kind))
	if step.Teach == nil {
		return b.String()
	}
	points := step.Teach.Points
	if len(points) > lessonOpenerPointsMax {
		points = points[:lessonOpenerPointsMax]
	}
	written := 0
	for _, point := range points {
		point = strings.TrimSpace(point)
		if point == "" {
			continue
		}
		if written == 0 {
			b.WriteString("已核对要点：\n")
		}
		fmt.Fprintf(&b, "- %s\n", point)
		written++
	}
	if text := strings.TrimSpace(step.Teach.Text); text != "" {
		fmt.Fprintf(&b, "讲稿参考（参考，不要逐字念）：%s\n", truncateLessonRunes(text, lessonOpenerTeachTextMax))
	}
	materials := make([]string, 0, 2)
	hasScore := step.Teach.Score != nil && (step.Teach.Score.Bars[0] != 0 || step.Teach.Score.Bars[1] != 0)
	hasAudition := false
	if hasScore {
		materials = append(materials, fmt.Sprintf("谱例：第 %d–%d 小节", step.Teach.Score.Bars[0], step.Teach.Score.Bars[1]))
	}
	for _, audition := range step.Teach.Audition {
		if audition.Bars[0] == 0 && audition.Bars[1] == 0 {
			continue
		}
		hasAudition = true
		line := fmt.Sprintf("试听：第 %d–%d 小节", audition.Bars[0], audition.Bars[1])
		if listenFor := strings.TrimSpace(audition.ListenFor); listenFor != "" {
			line += "（听：" + listenFor + "）"
		}
		materials = append(materials, line)
	}
	hasImages := len(step.Teach.Images) > 0
	b.WriteString("本步可用材料：\n")
	fmt.Fprintf(&b, "- 谱例：%s\n", boolLabel(hasScore))
	fmt.Fprintf(&b, "- 试听：%s\n", boolLabel(hasAudition))
	fmt.Fprintf(&b, "- 教材页图：%s\n", boolLabel(hasImages))
	if len(materials) > 0 {
		b.WriteString("材料引用（只给小节范围，不给内部编号）：\n")
		for _, line := range materials {
			fmt.Fprintf(&b, "- %s\n", line)
		}
	}
	b.WriteString("请直接说出你对学生说的开场话。\n")
	return b.String()
}

// boolLabel 把材料有无翻成「有/无」（备课材料用）。
func boolLabel(value bool) string {
	if value {
		return "有"
	}
	return "无"
}

// lessonOpenerBriefAudience 取文档 brief.audience（缺失/非字符串=空）。
func lessonOpenerBriefAudience(brief map[string]any) string {
	if len(brief) == 0 {
		return ""
	}
	if value, ok := brief["audience"].(string); ok {
		return strings.TrimSpace(value)
	}
	return ""
}

// lessonOpenerKindLabel 把步类型翻成教师话术里的人话（仅用于备课材料）。
func lessonOpenerKindLabel(kind string) string {
	switch kind {
	case lessonrun.KindOpening:
		return "开场"
	case lessonrun.KindKnowledge:
		return "知识点讲解"
	case lessonrun.KindListenOnly:
		return "赏析"
	case lessonrun.KindPractice1Form, lessonrun.KindPractice2Technique, lessonrun.KindPractice3Reference:
		return "实践"
	case lessonrun.KindFinalVersions:
		return "成曲比较"
	case lessonrun.KindClosing:
		return "收尾"
	}
	return kind
}

// validateLessonOpener 校验 LLM 输出形状（卡 §四）：任一不合格丢弃。
// 返回去首尾空白后的文本。
func validateLessonOpener(raw string) (string, bool) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", false
	}
	runes := []rune(text)
	if len(runes) < lessonOpenerMinRunes || len(runes) > lessonOpenerMaxRunes {
		return "", false
	}
	if strings.Count(text, "\n") > lessonOpenerMaxNewlines {
		return "", false
	}
	// v2：句子数上限（。！？ 计数），避免模型堆成一段清单。
	if strings.Count(text, "。")+strings.Count(text, "！")+strings.Count(text, "？") > lessonOpenerMaxSentences {
		return "", false
	}
	for _, marker := range []string{"#", "- ", "*", "|"} {
		if strings.Contains(text, marker) {
			return "", false
		}
	}
	lowered := strings.ToLower(text)
	for _, token := range lessonOpenerInternalTokens {
		if strings.Contains(lowered, token) {
			return "", false
		}
	}
	for _, word := range lessonOpenerMetaWords {
		if strings.Contains(text, word) {
			return "", false
		}
	}
	return text, true
}
