package lessondoc

// 文档校验（LESSON-DOC-LOAD-1 目标 1）：schema_version / id / 21 步且 step_id
// 唯一 / kind 闭集 / 题目引用经 lessonbank 三验可解析 / materials+bank 引用文件
// 存在。全部问题逐项聚合披露（fail-closed：任一项不过即拒绝加载/绑定，不做
// 静默修补）。

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"vit-daw-agent/internal/lessonbank"
)

// exercise 题面限长（556 LESSON-EXERCISE-STATEMENT-1）：rune 计，超限=校验
// 失败逐项披露（fail-closed，不静默截断）。
const (
	// maxExerciseFieldRunes 限制 task/scope/reference 及每条 criterion 的长度。
	maxExerciseFieldRunes = 500
	// maxExerciseCriteriaItems 限制 criteria 数组条数。
	maxExerciseCriteriaItems = 16
)

// validateExercise 把一步的 exercise 题面校验问题追加进 problems（556）。
// 有 exercise 块时：task 与 criteria 非空；字符串字段逐项限长；criteria 为
// 数组且每条非空。无 exercise 块=零约束（旧文档行为不变）。
func validateExercise(where string, ex *Exercise, problems *[]string) {
	if ex == nil {
		return
	}
	if strings.TrimSpace(ex.Task) == "" {
		*problems = append(*problems, where+": exercise.task 为空（题面缺任务说明）")
	}
	if runeLen(ex.Task) > maxExerciseFieldRunes {
		*problems = append(*problems, fmt.Sprintf("%s: exercise.task 超长（%d > %d rune）", where, runeLen(ex.Task), maxExerciseFieldRunes))
	}
	for _, field := range []struct{ name, value string }{
		{"scope", ex.Scope},
		{"reference", ex.Reference},
	} {
		if runeLen(field.value) > maxExerciseFieldRunes {
			*problems = append(*problems, fmt.Sprintf("%s: exercise.%s 超长（%d > %d rune）", where, field.name, runeLen(field.value), maxExerciseFieldRunes))
		}
	}
	if len(ex.Criteria) == 0 {
		*problems = append(*problems, where+": exercise.criteria 为空（题面缺通过标准）")
	}
	if len(ex.Criteria) > maxExerciseCriteriaItems {
		*problems = append(*problems, fmt.Sprintf("%s: exercise.criteria 条数超限（%d > %d）", where, len(ex.Criteria), maxExerciseCriteriaItems))
	}
	for i, criterion := range ex.Criteria {
		if strings.TrimSpace(criterion) == "" {
			*problems = append(*problems, fmt.Sprintf("%s: exercise.criteria[%d] 为空", where, i))
		}
		if runeLen(criterion) > maxExerciseFieldRunes {
			*problems = append(*problems, fmt.Sprintf("%s: exercise.criteria[%d] 超长（%d > %d rune）", where, i, runeLen(criterion), maxExerciseFieldRunes))
		}
	}
}

// runeLen 按 rune 计字符串长度（中文文案限长口径）。
func runeLen(s string) int { return len([]rune(s)) }

// answer 作答约束值域（566 EDITOR-GENERIC-PALETTE-1 A；fail-closed 不静默
// 修剪文档声明）。
var (
	// answerGridClosedSet 是 answer.grid 的闭集（空/省略=缺省十六分）。
	answerGridClosedSet = map[string]bool{"eighth": true, "sixteenth": true}
	// answerDurationClosedSet 是 answer.durations 的时值符号名闭集（与 webui
	// ScoreDuration 名对齐；含 B 段全时值面板的长时值——A 段先接受闭集，
	// 前端未知符号忽略，B 段落地按钮）。
	answerDurationClosedSet = map[string]bool{
		"whole": true, "half": true, "dotted_half": true,
		"quarter": true, "dotted_quarter": true,
		"eighth": true, "dotted_eighth": true, "sixteenth": true,
	}
	// maxAnswerDurationsItems 限制 durations 条数（=闭集大小；重复再单独拒）。
	maxAnswerDurationsItems = len(answerDurationClosedSet)
)

// practiceAnswerKinds 是允许声明 answer 块的步 kind 闭集（实践步）。
var practiceAnswerKinds = map[string]bool{
	"practice1_form":      true,
	"practice2_technique": true,
	"practice3_reference": true,
}

// validateAnswer 把一步的 answer 作答约束校验问题追加进 problems（566）。
// 无 answer 块=零约束（旧文档行为不变）；有块时：仅实践步可声明；grid 在
// 闭集（可省略）；durations 逐项在符号名闭集且不重复、条数有限。
func validateAnswer(where, kind string, ans *Answer, problems *[]string) {
	if ans == nil {
		return
	}
	if !practiceAnswerKinds[kind] {
		*problems = append(*problems, fmt.Sprintf("%s: answer 块只允许实践步（practice1/2/3），当前 kind=%s", where, kind))
		return
	}
	if grid := strings.TrimSpace(ans.Grid); grid != "" && !answerGridClosedSet[grid] {
		*problems = append(*problems, fmt.Sprintf("%s: answer.grid %q 不在闭集（eighth/sixteenth）", where, ans.Grid))
	}
	if len(ans.Durations) > maxAnswerDurationsItems {
		*problems = append(*problems, fmt.Sprintf("%s: answer.durations 条数超限（%d > %d）", where, len(ans.Durations), maxAnswerDurationsItems))
	}
	seen := map[string]bool{}
	for i, raw := range ans.Durations {
		name := strings.TrimSpace(raw)
		if name == "" {
			*problems = append(*problems, fmt.Sprintf("%s: answer.durations[%d] 为空", where, i))
			continue
		}
		if !answerDurationClosedSet[name] {
			*problems = append(*problems, fmt.Sprintf("%s: answer.durations[%d] %q 不在闭集（whole/half/dotted_half/quarter/dotted_quarter/eighth/dotted_eighth/sixteenth）", where, i, raw))
			continue
		}
		if seen[name] {
			*problems = append(*problems, fmt.Sprintf("%s: answer.durations[%d] %q 重复", where, i, name))
		}
		seen[name] = true
	}
}

// validateAnswerSeed 校验实践步答题轨自动预置块（FIX-PRACTICE2-SEED-1；与设计源
// flow.nodes[].answer_seed 同义）：仅 practice2/3；material/clip_alias 非空；bars≥1。
func validateAnswerSeed(where, kind string, seed *AnswerSeed, problems *[]string) {
	if seed == nil {
		return
	}
	if kind != "practice2_technique" && kind != "practice3_reference" {
		*problems = append(*problems, fmt.Sprintf("%s: answer_seed 只允许 practice2_technique/practice3_reference，当前 kind=%s", where, kind))
		return
	}
	if strings.TrimSpace(seed.Material) == "" {
		*problems = append(*problems, where+": answer_seed.material 为空")
	}
	if strings.TrimSpace(seed.ClipAlias) == "" {
		*problems = append(*problems, where+": answer_seed.clip_alias 为空")
	}
	if seed.Bars < 1 {
		*problems = append(*problems, fmt.Sprintf("%s: answer_seed.bars 须 ≥1（got %d）", where, seed.Bars))
	}
}

// ValidationReport 是校验通过的摘要（load/create 回执的 steps/teach 数来源）。
type ValidationReport struct {
	SchemaVersion string `json:"schema_version"`
	DocumentID    string `json:"document_id"`
	LessonID      string `json:"lesson_id"`
	Title         string `json:"title,omitempty"`
	Steps         int    `json:"steps"`
	TeachBlocks   int    `json:"teach_blocks"`
	TeachPoints   int    `json:"teach_points"`
	QuestionRefs  int    `json:"question_refs"`
	BankQuestions int    `json:"bank_questions"`
	MaterialFiles int    `json:"material_files"`
}

// ValidatedDocument 是校验产物（原文档 + 摘要 + 供引擎复用的已验题库）。
type ValidatedDocument struct {
	Document *Document
	Report   ValidationReport
	Bank     *lessonbank.LoadedBank
	BankPath string
}

// ValidateDocument 对已解析文档做完整校验；docDir 是文档所在目录（材料/题库
// 相对路径的解析基准）。错误码：schema_unsupported / invalid_document /
// bank_integrity，Message 内逐项列出问题。
func ValidateDocument(doc *Document, docDir string) (*ValidatedDocument, error) {
	if doc == nil {
		return nil, errf(ErrCodeInvalidInput, "乐局文档为空")
	}
	if strings.TrimSpace(doc.SchemaVersion) != SchemaVersionV0 {
		return nil, errf(ErrCodeSchemaUnsupported,
			"乐局文档 schema_version %q != %q（拒绝执行未知版本文档）", doc.SchemaVersion, SchemaVersionV0)
	}

	var structural []string
	if strings.TrimSpace(doc.ID) == "" {
		structural = append(structural, "id 为空（文档唯一标识缺失）")
	}
	if strings.TrimSpace(doc.LessonID) == "" {
		structural = append(structural, "lesson_id 为空（课程绑定键缺失）")
	}
	if strings.TrimSpace(doc.Title) == "" {
		structural = append(structural, "title 为空")
	}
	if len(doc.Course.Steps) != ExpectedStepCount {
		structural = append(structural, fmt.Sprintf(
			"course.steps 数量 %d != %d（v0 课程骨架步数固定）", len(doc.Course.Steps), ExpectedStepCount))
	}

	seen := map[string]bool{}
	questionRefs := 0
	teachBlocks, teachPoints := 0, 0
	for i := range doc.Course.Steps {
		step := &doc.Course.Steps[i]
		where := fmt.Sprintf("course.steps[%d]", i)
		if strings.TrimSpace(step.ID) == "" {
			structural = append(structural, where+".id 为空")
		} else {
			where = "step " + step.ID
			if seen[step.ID] {
				structural = append(structural, where+": step_id 重复（必须唯一）")
			}
			seen[step.ID] = true
		}
		if !KindSupported(step.Kind) {
			structural = append(structural, fmt.Sprintf("%s: kind %q 不在闭集（opening/listen_only/knowledge/"+
				"practice1_form/practice2_technique/practice3_reference/final_versions/closing）", where, step.Kind))
			continue
		}
		switch step.Kind {
		case "knowledge":
			if step.Question == nil || strings.TrimSpace(step.Question.Main) == "" {
				structural = append(structural, where+": knowledge 步骤缺 question.main 绑定")
			} else {
				questionRefs++
			}
			if step.Question != nil && strings.TrimSpace(step.Question.Equivalent) != "" {
				questionRefs++
			}
		case "practice1_form":
			if strings.TrimSpace(step.Form) == "" {
				structural = append(structural, where+": practice1_form 步骤缺 form")
			}
			if strings.TrimSpace(step.AnswerTrack) == "" {
				structural = append(structural, where+": practice1_form 步骤缺 answer_track")
			}
		case "practice2_technique":
			if len(step.Techniques) == 0 {
				structural = append(structural, where+": practice2_technique 步骤缺 techniques")
			}
			if strings.TrimSpace(step.AnswerTrack) == "" {
				structural = append(structural, where+": practice2_technique 步骤缺 answer_track")
			}
		case "practice3_reference":
			if strings.TrimSpace(step.ReferenceKey) == "" {
				structural = append(structural, where+": practice3_reference 步骤缺 reference_key")
			}
			if strings.TrimSpace(step.AnswerTrack) == "" {
				structural = append(structural, where+": practice3_reference 步骤缺 answer_track")
			}
		case "final_versions":
			// FIX-S19-YUE2-SINGLE-1：S19 改为 YuE2 单版生成（学员八小节→一条音频），
			// 不再要求课程文档声明 A/B 两版块 version_a/version_b；旧文档若仍声明
			// versions 块，按可选历史字段保留（运行时组曲走 versions/prepare 生成）。
		}
		if step.Teach != nil {
			teachBlocks++
			teachPoints += len(step.Teach.Points)
		}
		validateExercise(where, step.Exercise, &structural)
		validateAnswer(where, step.Kind, step.Answer, &structural)
		validateAnswerSeed(where, step.Kind, step.AnswerSeed, &structural)
	}

	// materials / bank 引用文件存在性（相对文档目录解析；缺失逐项披露）。
	materialFiles := 0
	for _, ref := range []struct{ field, path string }{
		{"materials.catalog", doc.Materials.Catalog},
		{"materials.wav_manifest", doc.Materials.WavManifest},
		{"materials.textbook_images", doc.Materials.TextbookImages},
	} {
		if strings.TrimSpace(ref.path) == "" {
			continue
		}
		materialFiles++
		if resolved, err := resolveDocPath(docDir, ref.path); err != nil || !pathExists(resolved) {
			structural = append(structural, fmt.Sprintf("%s 引用不存在: %s", ref.field, ref.path))
		}
	}
	for _, reading := range doc.Materials.Readings {
		if strings.TrimSpace(reading) == "" {
			continue
		}
		materialFiles++
		if resolved, err := resolveDocPath(docDir, reading); err != nil || !pathExists(resolved) {
			structural = append(structural, fmt.Sprintf("materials.readings 引用不存在: %s", reading))
		}
	}
	if strings.TrimSpace(doc.Bank.File) == "" {
		structural = append(structural, "bank.file 为空（题库引用缺失，题目无法三验）")
	}

	if len(structural) > 0 {
		return nil, errorWithProblems(ErrCodeInvalidDocument, "乐局文档校验失败", structural)
	}

	// 题库：文件存在门后按 lessonbank 三验加载（答案程序复算，LLM 不参与）。
	bankPath, err := resolveDocPath(docDir, doc.Bank.File)
	if err != nil {
		return nil, errorWithProblems(ErrCodeInvalidDocument, "乐局文档校验失败", []string{"bank.file 路径不可解析: " + err.Error()})
	}
	if !pathExists(bankPath) {
		return nil, errorWithProblems(ErrCodeInvalidDocument, "乐局文档校验失败", []string{"bank.file 引用不存在: " + doc.Bank.File})
	}
	corpusPaths := make([]string, 0, len(doc.Materials.Readings))
	var corpusProblems []string
	for _, reading := range doc.Materials.Readings {
		if strings.TrimSpace(reading) == "" {
			continue
		}
		resolved, rerr := resolveDocPath(docDir, reading)
		if rerr != nil {
			corpusProblems = append(corpusProblems, fmt.Sprintf("readings %q 路径不可解析: %v", reading, rerr))
			continue
		}
		corpusPaths = append(corpusPaths, resolved)
	}
	if len(corpusProblems) > 0 {
		return nil, errorWithProblems(ErrCodeBankIntegrity, "题库语料引用校验失败", corpusProblems)
	}
	corpus, corpusErr := lessonbank.LoadCorpus(corpusPaths...)
	if corpusErr != nil {
		return nil, errf(ErrCodeBankIntegrity, "语料加载失败（题目材料门无法三验）: %v", corpusErr)
	}
	loaded, bankErr := lessonbank.LoadBankFile(bankPath, corpus)
	if bankErr != nil {
		return nil, errf(ErrCodeBankIntegrity, "题库加载/三验失败（拒绝按未验证题卷加载乐局）: %v", bankErr)
	}

	// 题目引用可解析（主用题 + 等价题；三验已由 LoadBankFile 完成）。
	bankIDs := map[string]bool{}
	if loaded.Bank != nil {
		for i := range loaded.Bank.Questions {
			bankIDs[loaded.Bank.Questions[i].ID] = true
		}
	}
	var refProblems []string
	for i := range doc.Course.Steps {
		step := &doc.Course.Steps[i]
		if step.Kind != "knowledge" || step.Question == nil {
			continue
		}
		for _, ref := range []struct{ field, id string }{
			{"question.main", step.Question.Main},
			{"question.equivalent", step.Question.Equivalent},
		} {
			if strings.TrimSpace(ref.id) == "" {
				continue
			}
			if !bankIDs[ref.id] {
				refProblems = append(refProblems, fmt.Sprintf("step %s: %s 引用 %q 不在题库卷（不可解析）", step.ID, ref.field, ref.id))
			}
		}
	}
	if len(refProblems) > 0 {
		return nil, errorWithProblems(ErrCodeBankIntegrity, "题目引用不可解析", refProblems)
	}

	return &ValidatedDocument{
		Document: doc,
		Report: ValidationReport{
			SchemaVersion: doc.SchemaVersion,
			DocumentID:    doc.ID,
			LessonID:      doc.LessonID,
			Title:         doc.Title,
			Steps:         len(doc.Course.Steps),
			TeachBlocks:   teachBlocks,
			TeachPoints:   teachPoints,
			QuestionRefs:  questionRefs,
			BankQuestions: len(bankIDs),
			MaterialFiles: materialFiles,
		},
		Bank:     loaded,
		BankPath: bankPath,
	}, nil
}

// resolveDocPath 把文档内相对引用解析为绝对路径（绝对路径原样保留）。
func resolveDocPath(docDir, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", fmt.Errorf("空路径")
	}
	if filepath.IsAbs(ref) {
		return filepath.Clean(ref), nil
	}
	if strings.TrimSpace(docDir) == "" {
		return "", fmt.Errorf("文档目录未知，无法解析相对引用 %q", ref)
	}
	return filepath.Clean(filepath.Join(docDir, ref)), nil
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
