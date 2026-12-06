package lessonrun

// softreview.go —— A-4（517 LESSON-SOFTREVIEW-1）：软条件评议的 LLM 缝实现
// （511 契约 §4.4）。Engine 本体保持零 LLM（511 红线不变）：reviewer 由外部
// 注入（SetSoftReviewer），Engine 不主动调用。本文件落四块——
//  1. LLMSoftReviewer：程序事实+学生说明 → 既有 llm 客户端缝（chat 侧先例
//     CompleteRequest）→ SoftReviewVerdict；A14 分账走遥测 Source 独立标签。
//  2. parseSoftReviewText：fail-honest 解析（畸形回执 → Pass=nil+原因，不崩、
//     不伪造判定）。
//  3. RecordSoftReviewVerdict：纯状态回填（pending→reviewed），零 IO。
//  4. Engine 面：评议原文按 review_id 另存 lesson/soft_reviews/<review_id>.json
//     （可取），记录行只留摘要（Verdict=评语/Pass/Reasons，不含原文文字）。
//
// 四红线（清单 A7）：
//   - 评议只记录：回填只动 soft_reviews/记录行/事件，不触 Steps/相位/迁移（T13）；
//   - 「继续」永远可用：本文件不改 Continue/E7 路径（E7 对 reviewed 评议仍收 choice）；
//   - LLM 输入无音频：请求体只含文本事实（形状=契约 §4.4 SoftReviewRequest，
//     无 notes/clip/波形字段）；
//   - 摘要不含原文：原文只在 soft_reviews/<review_id>.json，会话 JSON 不含它。
//
// 测试卫生：运行时状态全走 t.TempDir()（见 softreview_test.go）；遥测路径经
// VIT_AGENT_LLM_TELEMETRY_PATH 显式指到临时目录。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/llm"
)

const (
	// SoftReviewDirName 是评议原文另存目录（<agentRoot>/lesson/soft_reviews/）。
	SoftReviewDirName = "soft_reviews"
	// SoftReviewRawSchemaVersion 是原文文档 schema；旧文档缺字段按零值读。
	SoftReviewRawSchemaVersion = "vit.lesson_soft_review_raw.v0"
	// SoftReviewSource 是 A14 分账的遥测 Source 独立标签：本腿 LLM 用量按此
	// 计量（遥测已有 per-conversation 记录，Usage 行带本 Source）。
	SoftReviewSource = "lesson_soft_review"
)

// SoftReviewRoot 返回评议原文库目录（agentRoot = .vit_agent/<projectUUID>）。
func SoftReviewRoot(agentRoot string) string {
	return filepath.Join(agentRoot, LessonDirName, SoftReviewDirName)
}

func softReviewRawPath(agentRoot, reviewID string) string {
	return filepath.Join(SoftReviewRoot(agentRoot), reviewID+".json")
}

// validReviewID 校验 review_id 可安全作文件名（本包生成的
// review_<stepID>_<attempt>_<n>；字符闭集防路径逃逸）。
func validReviewID(id string) bool {
	if id == "" || len(id) > 200 {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}

// ---- 1. LLM 缝 ----

// RawSoftReviewer 是带原文回传的评议缝（LLMSoftReviewer 实现；接线层用它拿
// 原文落 soft_reviews/<review_id>.json）。SoftReviewer（无原文）仍为 Engine
// 声明的注入面，本包不调用。
type RawSoftReviewer interface {
	ReviewWithRaw(req SoftReviewRequest) (SoftReviewVerdict, string, error)
}

// SoftReviewOptions 是 LLMSoftReviewer 构造入参。
type SoftReviewOptions struct {
	Completer      llm.RequestCompleter // 既有 llm 客户端缝（chat 侧先例 CompleteRequest）
	Config         config.EngineConfig  // BaseURL/APIKey/DefaultModel
	ConversationID string               // A14：遥测 conversation 维度（可空）
	Source         string               // A14：独立计量标签；缺省 SoftReviewSource
}

// LLMSoftReviewer 是 SoftReviewer 的 LLM 实现（A-4 腿）。
type LLMSoftReviewer struct {
	completer      llm.RequestCompleter
	cfg            config.EngineConfig
	conversationID string
	source         string
}

// NewLLMSoftReviewer 构造（零 IO；LLM 调用只发生在 Review/ReviewWithRaw）。
func NewLLMSoftReviewer(o SoftReviewOptions) *LLMSoftReviewer {
	source := strings.TrimSpace(o.Source)
	if source == "" {
		source = SoftReviewSource
	}
	return &LLMSoftReviewer{
		completer:      o.Completer,
		cfg:            o.Config,
		conversationID: o.ConversationID,
		source:         source,
	}
}

// softReviewSystemPrompt 只约束输出形状与「只记录」边界；不含任何音频数据。
const softReviewSystemPrompt = `你是音乐课堂的软条件评议员。输入是程序判定事实（已由程序算出，不可更改）与学生的自选说明。你的评议只作记录参考，永不驱动课程流程。只输出一个 JSON 对象，形状：
{"pass": true|false|null, "comment": "一句话中文评语", "reasons": ["要点"]}
pass=null 仅当事实不足以判断。不要输出 JSON 以外的文字。`

// Review 实现 SoftReviewer（Engine 声明的注入面；原文经 ReviewWithRaw 才回传）。
func (r *LLMSoftReviewer) Review(req SoftReviewRequest) (SoftReviewVerdict, error) {
	v, _, err := r.ReviewWithRaw(req)
	return v, err
}

// ReviewWithRaw 组装输入（无音频）→ LLM → fail-honest 解析，并回传评议原文
// （LLM 回执原样文本，供按 review_id 另存）。
func (r *LLMSoftReviewer) ReviewWithRaw(req SoftReviewRequest) (SoftReviewVerdict, string, error) {
	if r.completer == nil {
		return SoftReviewVerdict{}, "", &Error{Code: ErrCodeSeamNotConfigured, Message: "llm completer not configured (软条件评议 LLM 缝未注入)"}
	}
	// A7 红线：请求体只含文本事实——形状=契约 §4.4 SoftReviewRequest（字段
	// 闭集 step_id/facts/condition_text/student_explanation），无任何音频字段。
	payload, err := json.Marshal(req)
	if err != nil {
		return SoftReviewVerdict{}, "", fmt.Errorf("lessonrun: soft review input marshal: %w", err)
	}
	resp, err := r.completer.CompleteRequest(context.Background(), r.cfg, llm.Request{
		Messages: []llm.Message{
			{Role: "system", Content: softReviewSystemPrompt},
			{Role: "user", Content: string(payload)},
		},
		Metadata:   llm.RequestMetadata{Source: r.source, ConversationID: r.conversationID},
		PreferJSON: true,
	})
	if err != nil {
		return SoftReviewVerdict{}, "", fmt.Errorf("lessonrun: soft review llm call: %w", err)
	}
	return parseSoftReviewText(resp.Text), resp.Text, nil
}

// softReviewLLMOutput 是 LLM 回执期望形状（pass 可空=无法判定，契约 §4.4）。
type softReviewLLMOutput struct {
	Pass    *bool    `json:"pass"`
	Comment string   `json:"comment"`
	Reasons []string `json:"reasons"`
}

// parseSoftReviewText fail-honest 解析：畸形/不可解析 → Pass=nil+原因，不
// panic、不伪造判定。容忍一层 ``` 围栏（真实模型常见形态），其余严格。
func parseSoftReviewText(text string) SoftReviewVerdict {
	trimmed := stripCodeFence(strings.TrimSpace(text))
	var out softReviewLLMOutput
	if err := json.Unmarshal([]byte(trimmed), &out); err != nil {
		return SoftReviewVerdict{Reasons: []string{fmt.Sprintf("无法判定：评议回执不是合法 JSON（%v）", err)}}
	}
	v := SoftReviewVerdict{Pass: out.Pass, Comment: strings.TrimSpace(out.Comment), Reasons: out.Reasons}
	if v.Pass == nil {
		v.Reasons = append([]string{"无法判定：模型未给出 pass 布尔值"}, v.Reasons...)
	}
	return v
}

// stripCodeFence 剥一层 ``` 围栏（有则剥，无则原样）。
func stripCodeFence(s string) string {
	if !strings.HasPrefix(s, "```") {
		return s
	}
	body := s[3:]
	if i := strings.IndexByte(body, '\n'); i >= 0 {
		body = body[i+1:]
	} else {
		body = strings.TrimPrefix(body, "```")
	}
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(body), "```"))
}

// ---- 2. 纯状态回填（零 IO） ----

// RecordSoftReviewVerdict 把 A-4 评议回执回填会话（T13 记录面）：pending→
// reviewed；Pass/Verdict（=评语）/Reasons 回填；记录行引用同步；事件留痕。
// 只动 soft_reviews 与记录行，不触 Steps/相位/迁移（评议只记录红线）。
// 已 reviewed 拒收回填（fail-closed，不覆盖既有评议）。
func RecordSoftReviewVerdict(st *SessionState, reviewID string, v SoftReviewVerdict, at string) error {
	if reviewID == "" {
		return errf(ErrCodeInvalidInput, "review_id required for soft review verdict")
	}
	found := -1
	for i := range st.SoftReviews {
		if st.SoftReviews[i].ReviewID == reviewID {
			found = i
			break
		}
	}
	if found < 0 {
		return errf(ErrCodeStepNotFound, "soft review %q not found", reviewID)
	}
	row := &st.SoftReviews[found]
	if row.Status != SoftReviewPending {
		return errf(ErrCodeInvalidInput, "soft review %q already %s (不覆盖既有评议)", reviewID, row.Status)
	}
	row.Status = SoftReviewReviewed
	row.Pass = v.Pass
	row.Verdict = v.Comment
	if len(v.Reasons) > 0 {
		row.Reasons = append([]string(nil), v.Reasons...)
	}
	row.At = at
	for i := range st.Records {
		rec := &st.Records[i]
		if rec.StepID != row.StepID {
			continue
		}
		for j := range rec.SoftReviews {
			if rec.SoftReviews[j].ReviewID == reviewID {
				rec.SoftReviews[j].Status = SoftReviewReviewed
				rec.SoftReviews[j].At = at
			}
		}
	}
	detail := map[string]any{"review_id": reviewID, "status": SoftReviewReviewed}
	if v.Pass != nil {
		detail["pass"] = *v.Pass
	} else {
		detail["pass"] = "indeterminable"
	}
	st.appendEvent(EventSoftReviewRecorded, row.StepID, at, detail)
	return nil
}

// ---- 3. Engine 面：原文另存 + 回填 + 读回（写穿持久化） ----

// SoftReviewRawDoc 是评议原文文档（按 review_id 另存；会话摘要不含其中文字）。
type SoftReviewRawDoc struct {
	SchemaVersion string `json:"schema_version"`
	ReviewID      string `json:"review_id"`
	StepID        string `json:"step_id,omitempty"`
	RawText       string `json:"raw_text"`
	At            string `json:"at,omitempty"`
}

// SoftReviewRequestFor 从评议行组装 LLM 请求（程序事实+软条件+学生说明；
// 无音频字段——A7）。只读，不改状态。review_id 不存在 → step_not_found。
func (e *Engine) SoftReviewRequestFor(projectPath, projectUUID, reviewID string) (SoftReviewRequest, error) {
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return SoftReviewRequest{}, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return SoftReviewRequest{}, err
	}
	for i := range st.SoftReviews {
		if st.SoftReviews[i].ReviewID == reviewID {
			row := &st.SoftReviews[i]
			return SoftReviewRequest{
				StepID:             row.StepID,
				Facts:              append([]string(nil), row.Facts...),
				ConditionText:      row.ConditionText,
				StudentExplanation: row.StudentExplanation,
			}, nil
		}
	}
	return SoftReviewRequest{}, errf(ErrCodeStepNotFound, "soft review %q not found", reviewID)
}

// ApplySoftReviewVerdict 落一轮评议回执：原文按 review_id 另存（先落原文，
// 失败=不回填，写穿一致性）→ 状态回填 → 会话原子落盘。评议只记录（不改迁移）。
func (e *Engine) ApplySoftReviewVerdict(projectPath, projectUUID, reviewID string, v SoftReviewVerdict, rawText string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return err
	}
	if !validReviewID(reviewID) {
		return errf(ErrCodeInvalidInput, "invalid review_id %q", reviewID)
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return err
	}
	// 回填守卫前置：review_id 必须存在且 pending（已 reviewed 拒收——不覆盖
	// 既有评议，也不覆写原文）。
	stepID := ""
	pending := false
	for i := range st.SoftReviews {
		if st.SoftReviews[i].ReviewID == reviewID {
			if st.SoftReviews[i].Status != SoftReviewPending {
				return errf(ErrCodeInvalidInput, "soft review %q already %s (不覆盖既有评议)", reviewID, st.SoftReviews[i].Status)
			}
			pending = true
			stepID = st.SoftReviews[i].StepID
			break
		}
	}
	if !pending {
		return errf(ErrCodeStepNotFound, "soft review %q not found", reviewID)
	}
	at := e.at()
	if strings.TrimSpace(rawText) != "" {
		doc := SoftReviewRawDoc{SchemaVersion: SoftReviewRawSchemaVersion, ReviewID: reviewID, StepID: stepID, RawText: rawText, At: at}
		data, err := json.Marshal(doc)
		if err != nil {
			return errf(ErrCodeSaveFailed, "soft review raw marshal: %v", err)
		}
		if err := writeFileAtomic(softReviewRawPath(root, reviewID), data, 0o600); err != nil {
			return errf(ErrCodeSaveFailed, "soft review raw save: %v", err)
		}
	}
	if err := RecordSoftReviewVerdict(st, reviewID, v, at); err != nil {
		return err
	}
	if err := SaveSession(root, st); err != nil {
		return errf(ErrCodeSaveFailed, "session persist: %v", err)
	}
	return nil
}

// SoftReviewRaw 读回评议原文（按 review_id 另存可取）。
func (e *Engine) SoftReviewRaw(projectPath, projectUUID, reviewID string) (*SoftReviewRawDoc, error) {
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	if !validReviewID(reviewID) {
		return nil, errf(ErrCodeInvalidInput, "invalid review_id %q", reviewID)
	}
	data, err := os.ReadFile(softReviewRawPath(root, reviewID))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errf(ErrCodeSnapshotMissing, "soft review raw %q not found", reviewID)
		}
		return nil, errf(ErrCodeSaveFailed, "soft review raw read: %v", err)
	}
	var doc SoftReviewRawDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, errf(ErrCodeSchemaUnsupported, "soft review raw decode: %v", err)
	}
	return &doc, nil
}

// ReviewAndRecord 对一条 pending 评议执行完整评议轮（接线层用；Engine 本体
// 不调用——511 零 LLM 红线）：组装请求（无音频）→ ReviewWithRaw → 原文另存
// + 回填。LLM 调用失败如实上抛（不落半份记录）。
func ReviewAndRecord(e *Engine, r RawSoftReviewer, projectPath, projectUUID, reviewID string) (SoftReviewVerdict, error) {
	req, err := e.SoftReviewRequestFor(projectPath, projectUUID, reviewID)
	if err != nil {
		return SoftReviewVerdict{}, err
	}
	verdict, raw, err := r.ReviewWithRaw(req)
	if err != nil {
		return SoftReviewVerdict{}, err
	}
	if err := e.ApplySoftReviewVerdict(projectPath, projectUUID, reviewID, verdict, raw); err != nil {
		return SoftReviewVerdict{}, err
	}
	return verdict, nil
}
