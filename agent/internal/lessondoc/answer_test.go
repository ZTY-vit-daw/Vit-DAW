package lessondoc

// 566 EDITOR-GENERIC-PALETTE-1 A 单测：实践步作答约束块（answer）的三类契约——
//   1. 无 answer 块的文档可解析且字段缺席（旧文档行为不变）；
//   2. 有 answer 块往返一致（解析 → 校验 → AnswerBodies → 引擎步配置）；
//   3. 非法形状被拒（未知 grid / 未知时值 / 重复时值 / 非实践步 / 未知内字段）。
// 另加「本课 21 步对照」：仓库权威文档 4 个 practice1 步声明 grid: eighth，
// 其余 17 步无 answer 块；注入 测试课程夹具 后 21 步的判定/编辑网格口径与
// 566 前的隐式步种口径一一对应（p1=eighth、p3=缺省 sixteenth）。
//
// 夹具复用包内 testdata（不含 answer 块），有字段用例经 mutate 注入；写入一律
// 落 t.TempDir()（见 document_test.go 的 copyFixtureDir）。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonjudge"
	"vit-daw-agent/internal/lessonrun"
)

// injectAnswerAfterFirstWindow 把一份 answer 块插到夹具 s13 的 window 行之后
//（answer 放在 exercise 之外的独立块；与仓库文档放法同型）。
func injectAnswerAfterFirstWindow(s, block string) string {
	s = normalizeLF(s)
	return strings.Replace(s, "      window: [0, 8]\n", "      window: [0, 8]\n"+block, 1)
}

// validAnswerBlock 是一份形状合法的 answer 块。
const validAnswerBlock = `      answer:
        grid: eighth
        durations: [quarter, eighth]
`

// ---- 1. 无字段：可解析、字段缺席、AnswerBodies 为 nil ----

func TestParseDocumentWithoutAnswerLeavesFieldAbsent(t *testing.T) {
	doc, _, _ := fixtureDocument(t, nil)
	step := fixtureStepByID(t, doc, "s13_form_free_curve")
	if step.Answer != nil {
		t.Fatalf("无 answer 块的文档应保持字段缺席，got %+v", step.Answer)
	}
	if bodies := doc.AnswerBodies(); bodies != nil {
		t.Fatalf("无 answer 块时 AnswerBodies 应为 nil，got %v", bodies)
	}
}

// ---- 2. 有字段：往返一致（解析 → 校验 → AnswerBodies → 引擎配置） ----

func TestAnswerRoundTripToEngineBodies(t *testing.T) {
	doc, docPath, _ := fixtureDocument(t, func(s string) string {
		return injectAnswerAfterFirstWindow(s, validAnswerBlock)
	})
	step := fixtureStepByID(t, doc, "s13_form_free_curve")
	if step.Answer == nil {
		t.Fatal("注入 answer 块后应解析出 Answer")
	}
	if step.Answer.Grid != "eighth" {
		t.Errorf("grid 往返不一致: %q", step.Answer.Grid)
	}
	if len(step.Answer.Durations) != 2 || step.Answer.Durations[0] != "quarter" || step.Answer.Durations[1] != "eighth" {
		t.Errorf("durations 往返不一致: %v", step.Answer.Durations)
	}

	validated, err := ValidateDocument(doc, filepath.Dir(docPath))
	if err != nil {
		t.Fatalf("带合法 answer 的文档应校验通过，却失败: %v", err)
	}
	bodies := validated.Document.AnswerBodies()
	spec, ok := bodies["s13_form_free_curve"]
	if !ok {
		t.Fatalf("AnswerBodies 缺 s13_form_free_curve: %v", bodies)
	}
	if spec.Grid != "eighth" || len(spec.Durations) != 2 || spec.Durations[0] != "quarter" {
		t.Fatalf("AnswerSpec 往返不一致: %+v", spec)
	}
	if len(bodies) != 1 {
		t.Errorf("只有一步带 answer，载荷应只有一条: %v", bodies)
	}

	// 引擎步配置面：WithAnswerBodies 注入后 StepConfig 逐字携带声明值。
	cfg := defaultCourseForTest().WithAnswerBodies(bodies)
	stepCfg, ok := cfg.Step("s13_form_free_curve")
	if !ok {
		t.Fatal("测试课程夹具 缺 s13_form_free_curve")
	}
	if stepCfg.AnswerGrid != "eighth" || len(stepCfg.AnswerDurations) != 2 {
		t.Fatalf("引擎步配置未透传作答约束: %+v", stepCfg)
	}
	// 未命中步保持缺省（空=缺省十六分）。
	other, _ := cfg.Step("s18_reference")
	if other.AnswerGrid != "" || len(other.AnswerDurations) != 0 {
		t.Fatalf("未声明作答约束的步应为空，got %+v", other)
	}
}

// ---- 3. 非法形状被拒 ----

func TestAnswerRejectsUnknownInnerField(t *testing.T) {
	// answer 块内未知字段 fail-closed 拒绝（Answer 不设 Extra inline）。
	if _, err := ParseDocument([]byte(`schema_version: ` + SchemaVersionV0 + `
id: x
title: t
lesson_id: unit2
materials: {}
bank: {file: b.yaml}
course:
  steps:
    - id: s13_form_free_curve
      kind: practice1_form
      form: free_curve
      answer_track: 答题一
      answer:
        grid: eighth
        grids: sixteenth
`)); err == nil {
		t.Fatal("answer 内未知字段应 fail-closed 拒绝解析")
	}
}

func TestAnswerValidateRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name    string
		block   string
		wantMsg string
	}{
		{
			name: "grid 不在闭集",
			block: `      answer:
        grid: quarter
`,
			wantMsg: "answer.grid",
		},
		{
			name: "durations 未知时值",
			block: `      answer:
        grid: eighth
        durations: [triplet]
`,
			wantMsg: "answer.durations[0]",
		},
		{
			name: "durations 重复",
			block: `      answer:
        durations: [quarter, quarter]
`,
			wantMsg: "answer.durations[1]",
		},
		{
			name: "durations 空条目",
			block: `      answer:
        durations:
          - ""
`,
			wantMsg: "answer.durations[0] 为空",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, docPath, _ := fixtureDocument(t, func(s string) string {
				return injectAnswerAfterFirstWindow(s, tc.block)
			})
			_, err := ValidateDocument(doc, filepath.Dir(docPath))
			assertLessonErrorCode(t, err, ErrCodeInvalidDocument)
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("错误应披露 %q，got %v", tc.wantMsg, err)
			}
		})
	}
}

// TestAnswerValidateRejectsNonPracticeStep：answer 块只允许实践步；知识步声明
// 作答约束=校验拒绝（fail-closed，不静默忽略）。
func TestAnswerValidateRejectsNonPracticeStep(t *testing.T) {
	doc, docPath, _ := fixtureDocument(t, func(s string) string {
		s = normalizeLF(s)
		return strings.Replace(s, "      knowledge_point: s1\n", "      knowledge_point: s1\n      answer:\n        grid: eighth\n", 1)
	})
	_, err := ValidateDocument(doc, filepath.Dir(docPath))
	assertLessonErrorCode(t, err, ErrCodeInvalidDocument)
	if !strings.Contains(err.Error(), "answer 块只允许实践步") {
		t.Errorf("错误应披露「answer 块只允许实践步」，got %v", err)
	}
}

// ---- 本课 21 步对照（仓库权威文档；路径缺失时 skip，不伪造通过） ----

// TestRepoCourseAnswerGridPins21Steps 钉住本课 21 步的网格口径：
//   - 文档：恰好 4 个 practice1 步（s13–s16）声明 grid: eighth，其余 17 步无
//     answer 块（=缺省十六分）；
//   - 引擎：AnswerBodies 注入 测试课程夹具 后，21 步的 AnswerGrid 与 566 前
//     的隐式步种口径一一对应；判定网格解析（ParseGrid）对 4 个 p1 步给出
//     GridEighth、对 practice3 步给出缺省 GridSixteenth（判分结果不变）。
func TestRepoCourseAnswerGridPins21Steps(t *testing.T) {
	var docPath string
	for _, candidate := range []string{
		filepath.Join("..", "..", "..", "coord", "lesson-designs", "music-creation-unit2", DocumentFileName),
		filepath.Join("..", "..", "coord", "lesson-designs", "music-creation-unit2", DocumentFileName),
	} {
		if _, err := os.Stat(candidate); err == nil {
			docPath = candidate
			break
		}
	}
	if docPath == "" {
		t.Skip("仓库权威乐局文档不在预期相对路径（跳过 21 步对照，不伪造通过）")
	}
	doc, _, err := ReadDocument(docPath)
	if err != nil {
		t.Fatalf("读仓库文档 %s: %v", docPath, err)
	}
	if len(doc.Course.Steps) != ExpectedStepCount {
		t.Fatalf("仓库文档步数 %d != %d", len(doc.Course.Steps), ExpectedStepCount)
	}

	// 文档声明面：practice1 四步 eighth，其余无 answer 块。
	practice1IDs := []string{
		"s13_form_free_curve", "s14_form_flat_line", "s15_form_gentle_motion", "s16_form_undulating",
	}
	wantPractice1 := map[string]bool{}
	for _, id := range practice1IDs {
		wantPractice1[id] = true
	}
	declared := 0
	for i := range doc.Course.Steps {
		step := &doc.Course.Steps[i]
		if wantPractice1[step.ID] {
			if step.Kind != lessonrun.KindPractice1Form {
				t.Fatalf("步 %s kind=%s，期望 practice1_form", step.ID, step.Kind)
			}
			if step.Answer == nil || step.Answer.Grid != "eighth" {
				t.Fatalf("本课 practice1 步 %s 应声明 answer.grid: eighth，got %+v", step.ID, step.Answer)
			}
			declared++
			continue
		}
		if step.Answer != nil {
			t.Fatalf("步 %s 不应声明 answer 块（本课缺省十六分口径），got %+v", step.ID, step.Answer)
		}
	}
	if declared != len(practice1IDs) {
		t.Fatalf("声明 answer.grid 的 practice1 步 = %d, want %d", declared, len(practice1IDs))
	}
	if got := len(doc.AnswerBodies()); got != len(practice1IDs) {
		t.Fatalf("AnswerBodies 条数 = %d, want %d", got, len(practice1IDs))
	}

	// 引擎对照面：21 步全部命中 测试课程夹具，且 AnswerGrid 与隐式口径一致。
	cfg := defaultCourseForTest().WithAnswerBodies(doc.AnswerBodies())
	if len(cfg.Steps) != ExpectedStepCount {
		t.Fatalf("测试课程夹具 步数 %d != %d", len(cfg.Steps), ExpectedStepCount)
	}
	for i := range doc.Course.Steps {
		docStep := &doc.Course.Steps[i]
		cfgStep, ok := cfg.Step(docStep.ID)
		if !ok {
			t.Fatalf("测试课程夹具 缺文档步 %s（21 步对照断裂）", docStep.ID)
		}
		wantGrid := ""
		if wantPractice1[docStep.ID] {
			wantGrid = "eighth"
		}
		if cfgStep.AnswerGrid != wantGrid {
			t.Fatalf("步 %s AnswerGrid = %q, want %q", docStep.ID, cfgStep.AnswerGrid, wantGrid)
		}
		// 判定网格解析：p1 四步=八分；practice3=缺省十六分（566 前判分不变）。
		grid, err := lessonjudge.ParseGrid(cfgStep.AnswerGrid)
		if err != nil {
			t.Fatalf("步 %s answer grid 解析失败: %v", docStep.ID, err)
		}
		if wantPractice1[docStep.ID] && grid != lessonjudge.GridEighth {
			t.Fatalf("步 %s 判定网格 = %q, want eighth（判分结果必须不变）", docStep.ID, grid)
		}
		if docStep.Kind == lessonrun.KindPractice3Reference && grid != lessonjudge.GridSixteenth {
			t.Fatalf("步 %s 判定网格 = %q, want 缺省 sixteenth", docStep.ID, grid)
		}
	}
}
