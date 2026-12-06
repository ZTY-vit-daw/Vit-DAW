package lessondoc

// 文档模型与解析（vit.lesson_document.v0）。
//
// 权威约定（coord/decisions/2026-11-26-lesson-as-level-document.md §2）：乐局
// 文档是乐局工程的唯一权威；本文件只描述加载/校验/绑定需要的字段，内容类
// 子块（brief / teach 附加字段 / assessment / teaching_loop / completion）按
// 原文保留（yaml inline / map），加载器不对教学文案做二次解释。

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"vit-daw-agent/internal/lessonrun"
)

// 文档格式常量。
const (
	// SchemaVersionV0 是本包唯一支持的乐局文档 schema（fail-closed 版本门）。
	SchemaVersionV0 = "vit.lesson_document.v0"
	// ExpectedStepCount 是 v0 文档的课程骨架步数（unit2 21 步；文档与
	// 装配桥 document 课程骨架当前实现一一对应）。
	ExpectedStepCount = 21
	// DocumentFileName 是内容目录里的惯例文件名（create/load 的缺省提示，不强制）。
	DocumentFileName = "lesson-document.v0.yaml"
)

// 绑定来源闭集（binding.source）。
const (
	BindingSourceCreated = "created"
	BindingSourceLoaded  = "loaded"
)

// Document 是 vit.lesson_document.v0 的加载模型。
type Document struct {
	SchemaVersion string         `yaml:"schema_version"`
	ID            string         `yaml:"id"`
	Revision      int            `yaml:"revision"`
	Title         string         `yaml:"title"`
	LessonID      string         `yaml:"lesson_id"`
	CreatedFrom   string         `yaml:"created_from,omitempty"`
	Brief         map[string]any `yaml:"brief,omitempty"`
	Binding       *BindingSpec   `yaml:"binding,omitempty"`
	Materials     Materials      `yaml:"materials"`
	Bank          BankRef        `yaml:"bank"`
	Course        Course         `yaml:"course"`
	// 以下三块属内容/执行口径（本卡不解释，仅保留原文不参与校验）。
	Assessment   map[string]any `yaml:"assessment,omitempty"`
	TeachingLoop map[string]any `yaml:"teaching_loop,omitempty"`
	Completion   map[string]any `yaml:"completion,omitempty"`
}

// BindingSpec 是文档里对工程绑定的自述（marker 等；实际绑定由加载器写入）。
type BindingSpec struct {
	Marker         string `yaml:"marker,omitempty"`
	DocumentSHA256 string `yaml:"document_sha256,omitempty"`
	SchemaVersion  string `yaml:"schema_version,omitempty"`
}

// Materials 是材料引用块（路径一律相对文档目录解析）。
type Materials struct {
	Catalog        string   `yaml:"catalog,omitempty"`
	WavManifest    string   `yaml:"wav_manifest,omitempty"`
	Readings       []string `yaml:"readings,omitempty"`
	TextbookImages string   `yaml:"textbook_images,omitempty"`
}

// BankRef 是题库块（bank 文件路径相对文档目录）。
type BankRef struct {
	File string `yaml:"file"`
}

// Course 是课程骨架。
type Course struct {
	Steps []Step `yaml:"steps"`
}

// QuestionRef 是步骤的题目绑定（主用题 + 等价题；由 lessonbank 解析）。
type QuestionRef struct {
	Main       string `yaml:"main"`
	Equivalent string `yaml:"equivalent,omitempty"`
}

// Teach 是讲解块。已知字段建模；未知内容字段经 Extra 原样保留（内容演进不
// 阻断加载，结构与引用仍由 step 级校验把守）。
type Teach struct {
	Points         []string        `yaml:"points,omitempty"`
	Text           string          `yaml:"text,omitempty"`
	Score          *TeachScore     `yaml:"score,omitempty"`
	Audition       []TeachAudition `yaml:"audition,omitempty"`
	Images         []TeachImage    `yaml:"images,omitempty"`
	ListeningFocus string          `yaml:"listening_focus,omitempty"`
	CommonMistakes []string        `yaml:"common_mistakes,omitempty"`
	CheckQuestion  string          `yaml:"check_question,omitempty"`
	Extra          map[string]any  `yaml:",inline"`
}

// TeachScore 是讲稿谱例引用（ref + 小节闭区间）。
type TeachScore struct {
	Ref   string         `yaml:"ref"`
	Bars  [2]int         `yaml:"bars"`
	Extra map[string]any `yaml:",inline"`
}

// TeachAudition 是讲稿试听条目（材料 ref + 区间 + 听什么）。
type TeachAudition struct {
	Ref       string         `yaml:"ref"`
	Bars      [2]int         `yaml:"bars"`
	ListenFor string         `yaml:"listen_for,omitempty"`
	Extra     map[string]any `yaml:",inline"`
}

// TeachImage 是讲稿教材页图（相对文档目录的 file + caption）。
type TeachImage struct {
	File    string         `yaml:"file"`
	Caption string         `yaml:"caption,omitempty"`
	Extra   map[string]any `yaml:",inline"`
}

// TeachBodies 把文档的 teach 块转成 lessonrun 的讲稿载荷（step_id → body）。
// 试听音频路径由引擎按材料音频映射解析（本包不解析）。
func (d *Document) TeachBodies() map[string]lessonrun.TeachBody {
	if d == nil || len(d.Course.Steps) == 0 {
		return nil
	}
	out := make(map[string]lessonrun.TeachBody, len(d.Course.Steps))
	for _, step := range d.Course.Steps {
		if step.Teach == nil {
			continue
		}
		body := lessonrun.TeachBody{
			Points:         append([]string(nil), step.Teach.Points...),
			Text:           step.Teach.Text,
			ListeningFocus: step.Teach.ListeningFocus,
			CommonMistakes: append([]string(nil), step.Teach.CommonMistakes...),
			CheckQuestion:  step.Teach.CheckQuestion,
		}
		if step.Teach.Score != nil {
			body.Score = &lessonrun.TeachScoreRef{Ref: step.Teach.Score.Ref, Bars: step.Teach.Score.Bars}
		}
		for _, entry := range step.Teach.Audition {
			body.Audition = append(body.Audition, lessonrun.TeachAudition{
				Ref: entry.Ref, Bars: entry.Bars, ListenFor: entry.ListenFor,
			})
		}
		for _, image := range step.Teach.Images {
			body.Images = append(body.Images, lessonrun.TeachImage{File: image.File, Caption: image.Caption})
		}
		out[step.ID] = body
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ExerciseBodies 把文档的 exercise 题面块转成引擎步配置载荷（step_id → spec，
// 556 LESSON-EXERCISE-STATEMENT-1）。无 exercise 块的步骤不入表（旧文档/讲解
// 步=缺席，引擎行为不变）；没有任一步带 exercise 时返回 nil。
func (d *Document) ExerciseBodies() map[string]lessonrun.ExerciseSpec {
	if d == nil || len(d.Course.Steps) == 0 {
		return nil
	}
	var out map[string]lessonrun.ExerciseSpec
	for _, step := range d.Course.Steps {
		if step.Exercise == nil {
			continue
		}
		if out == nil {
			out = make(map[string]lessonrun.ExerciseSpec, len(d.Course.Steps))
		}
		out[step.ID] = lessonrun.ExerciseSpec{
			Task:      step.Exercise.Task,
			Scope:     step.Exercise.Scope,
			Reference: step.Exercise.Reference,
			Criteria:  append([]string(nil), step.Exercise.Criteria...),
		}
	}
	return out
}

// AnswerBodies 把文档的 answer 作答约束块转成引擎步配置载荷（step_id → spec，
// 566 EDITOR-GENERIC-PALETTE-1 A）。无 answer 块的步骤不入表（旧文档=缺省
// 十六分网格+全时值面板）；没有任一步带 answer 时返回 nil（既有行为零变化）。
func (d *Document) AnswerBodies() map[string]lessonrun.AnswerSpec {
	if d == nil || len(d.Course.Steps) == 0 {
		return nil
	}
	var out map[string]lessonrun.AnswerSpec
	for _, step := range d.Course.Steps {
		if step.Answer == nil {
			continue
		}
		if out == nil {
			out = make(map[string]lessonrun.AnswerSpec, len(d.Course.Steps))
		}
		out[step.ID] = lessonrun.AnswerSpec{
			Grid:      step.Answer.Grid,
			Durations: append([]string(nil), step.Answer.Durations...),
		}
	}
	return out
}

// VersionSpec 是成曲两版的一版（preset + 显示名；未知字段保留）。
type VersionSpec struct {
	Preset string         `yaml:"preset,omitempty"`
	Label  string         `yaml:"label,omitempty"`
	Extra  map[string]any `yaml:",inline"`
}

// Versions 是 S19 成曲两版块。
type Versions struct {
	VersionA *VersionSpec `yaml:"version_a,omitempty"`
	VersionB *VersionSpec `yaml:"version_b,omitempty"`
}

// Exercise 是实践步的题面块（556 LESSON-EXERCISE-STATEMENT-1）。字段建模不设
// Extra inline：exercise 内未知字段 fail-closed 拒绝（与 Step 同一口径）；
// task/criteria 必填、其余可选，内容校验在 ValidateDocument。
type Exercise struct {
	Task      string   `yaml:"task"`
	Scope     string   `yaml:"scope,omitempty"`
	Reference string   `yaml:"reference,omitempty"`
	Criteria  []string `yaml:"criteria"`
}

// Answer 是实践步的作答约束块（566 EDITOR-GENERIC-PALETTE-1 A）：网格与可选
// 允许时值由课程数据声明，编辑器与判分只认配置（不按 step kind 硬编码）。
// 未知字段 fail-closed 拒绝（与 Step/Exercise 同口径）；值域校验在
// ValidateDocument。两块都声明为可选（旧文档无 answer 块=缺省十六分网格+
// 全时值面板，行为不变）。
type Answer struct {
	// Grid 是节奏步起点网格（"eighth" / "sixteenth"；可省略=缺省十六分）。
	Grid string `yaml:"grid,omitempty"`
	// Durations 是允许的时值清单（符号名闭集，见 answerDurationClosedSet；
	// 省略/空=该网格下的全部可用时值）。
	Durations []string `yaml:"durations,omitempty"`
}

// AnswerSeed 是实践步答题轨自动预置声明（FIX-PRACTICE2-SEED-1；课程文档与设计源
// flow.nodes[].answer_seed 同义）：
//   - Material：参照材料 id（音符来源=seed manifest 同一份参照表；kind 须 midi）；
//   - ClipAlias：预置片段别名（作业身份，非空）；
//   - Bars：预置区小节数（≥1）。
//
// 文档块只作同源声明与结构校验；运行时预置走设计源装配桥 → lessonrun.StepConfig
// .AnswerSeed（legacy 文档路径的步骤骨架仍由装配桥持有）。
type AnswerSeed struct {
	Material  string `yaml:"material"`
	ClipAlias string `yaml:"clip_alias"`
	Bars      int    `yaml:"bars"`
}

// Step 是一个课程步骤（教学骨架；字段面见 lessonrun.CourseConfig 同源实现）。
type Step struct {
	ID             string       `yaml:"id"`
	Kind           string       `yaml:"kind"`
	KnowledgePoint string       `yaml:"knowledge_point,omitempty"`
	Title          string       `yaml:"title,omitempty"`
	Question       *QuestionRef `yaml:"question,omitempty"`
	ClickEnabled   bool         `yaml:"click_enabled,omitempty"`
	Teach          *Teach       `yaml:"teach,omitempty"`
	Exercise       *Exercise    `yaml:"exercise,omitempty"`
	Answer         *Answer      `yaml:"answer,omitempty"`
	AnswerSeed     *AnswerSeed  `yaml:"answer_seed,omitempty"`
	Form           string       `yaml:"form,omitempty"`
	AnswerTrack    string       `yaml:"answer_track,omitempty"`
	Meter          string       `yaml:"meter,omitempty"`
	Window         [2]float64   `yaml:"window,omitempty"`
	ReferenceKey   string       `yaml:"reference_key,omitempty"`
	Techniques     []string     `yaml:"techniques,omitempty"`
	Versions       *Versions    `yaml:"versions,omitempty"`
}

// ParseDocument 解析文档字节（结构 fail-closed：未知字段拒绝；schema_version
// 在 Validate 里校验——解析与版本校验分开，便于逐项披露）。
func ParseDocument(data []byte) (*Document, error) {
	var doc Document
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil {
		return nil, &Error{
			Code:    ErrCodeInvalidDocument,
			Message: fmt.Sprintf("乐局文档解析失败（fail-closed，未知字段不受理）: %v", err),
		}
	}
	return &doc, nil
}

// ReadDocument 读取并解析文档文件（不存在=document_missing，不静默空态）。
// 返回原始字节（绑定 sha256 用同一份字节，避免读两次漂移）。
func ReadDocument(path string) (*Document, []byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, &Error{Code: ErrCodeDocumentMissing, Message: fmt.Sprintf("乐局文档不存在: %s", path)}
		}
		return nil, nil, &Error{Code: ErrCodeDocumentMissing, Message: fmt.Sprintf("乐局文档不可读: %s: %v", path, err)}
	}
	doc, err := ParseDocument(data)
	if err != nil {
		return nil, data, err
	}
	return doc, data, nil
}

// DocumentSHA256 返回文档字节的 sha256（小写十六进制；绑定与 status 共用）。
func DocumentSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// kindClosedSet 是 step kind 闭集（常量来自 lessonrun，本包不复制枚举）。
var kindClosedSet = map[string]bool{
	lessonrun.KindOpening:            true,
	lessonrun.KindListenOnly:         true,
	lessonrun.KindKnowledge:          true,
	lessonrun.KindPractice1Form:      true,
	lessonrun.KindPractice2Technique: true,
	lessonrun.KindPractice3Reference: true,
	lessonrun.KindFinalVersions:      true,
	lessonrun.KindClosing:            true,
}

// KindSupported 报告 kind 是否在闭集内（导出给调用方/测试复用）。
func KindSupported(kind string) bool { return kindClosedSet[kind] }

// 课程来源种类（609-F 入口识别）。
const (
	// SourceKindDesign 是设计源（vit.legame_design.v0，v3 词汇；入口主产物）。
	SourceKindDesign = "design"
	// SourceKindDocument 是旧格式课程文档（vit.lesson_document.v0，legacy 读取/转译路径）。
	SourceKindDocument = "document"
	// SchemaVersionLegameDesign 是设计源 schema_version（入口按 schema+flow.nodes 识别）。
	SchemaVersionLegameDesign = "vit.legame_design.v0"
)

// LessonSource 是 YAML 入口识别结果（只读识别，不做内容校验）。
type LessonSource struct {
	Kind          string
	SchemaVersion string
	LessonID      string
}

// IdentifySource 按 YAML schema_version + flow.nodes 识别课程来源（609-F 口径）：
//   - vit.legame_design.v0 且 flow.nodes 非空 → design（设计源，入口主产物）；
//   - vit.lesson_document.v0 → document（旧格式，legacy 读取/转译路径）；
//   - 设计源 schema 但 flow.nodes 缺失/空 = invalid_document（无法开课）；
//   - 未知 schema = schema_unsupported（fail-closed，不猜）。
func IdentifySource(data []byte) (LessonSource, error) {
	var probe struct {
		SchemaVersion string `yaml:"schema_version"`
		ID            string `yaml:"id"`
		LessonID      string `yaml:"lesson_id"`
		Flow          *struct {
			Nodes []yaml.Node `yaml:"nodes"`
		} `yaml:"flow"`
	}
	if err := yaml.Unmarshal(data, &probe); err != nil {
		return LessonSource{}, &Error{Code: ErrCodeInvalidDocument, Message: "入口 YAML 解析失败: " + err.Error()}
	}
	switch probe.SchemaVersion {
	case SchemaVersionLegameDesign:
		if probe.Flow == nil || len(probe.Flow.Nodes) == 0 {
			return LessonSource{}, &Error{
				Code:    ErrCodeInvalidDocument,
				Message: "设计源缺 flow.nodes（v3 设计源入口要求至少一个课程节点）",
			}
		}
		return LessonSource{Kind: SourceKindDesign, SchemaVersion: probe.SchemaVersion, LessonID: probe.ID}, nil
	case SchemaVersionV0:
		return LessonSource{Kind: SourceKindDocument, SchemaVersion: probe.SchemaVersion, LessonID: probe.LessonID}, nil
	default:
		return LessonSource{}, &Error{
			Code:    ErrCodeSchemaUnsupported,
			Message: fmt.Sprintf("入口 YAML schema_version %q 未知（设计源 %q / 旧文档 %q；fail-closed）", probe.SchemaVersion, SchemaVersionLegameDesign, SchemaVersionV0),
		}
	}
}
