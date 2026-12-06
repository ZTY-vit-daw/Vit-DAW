package lessondoc

// 556 LESSON-EXERCISE-STATEMENT-1 单测：实践步题面（exercise 块）的三类契约——
//   1. 无字段的文档可解析且字段缺席（旧文档行为不变）；
//   2. 有字段往返一致（解析 → 校验 → ExerciseBodies 引擎载荷）；
//   3. 非法形状被拒（exercise 内未知字段 / criteria 标量 / 空字段 / 超长）。
// 夹具复用包内 testdata（不含 exercise 块），有字段用例经 mutate 注入；写入
// 一律落 t.TempDir()（见 document_test.go 的 copyFixtureDir）。

import (
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonrun"
)

// normalizeLF 把夹具统一成 LF 再做注入（Windows CRLF 检出下替换不漂移，
// 与 document_test.go BankIntegrity 用例的换行纪律同源）。
func normalizeLF(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// injectExerciseAfterAnswerTrack 把一份 exercise 块插到第一个 answer_track 行
// 之后（夹具 s13 的 answer_track 是第一个答题一行；与仓库文档的插入位置同型：
// answer_track 之后、meter 之前）。
func injectExerciseAfterAnswerTrack(s, block string) string {
	s = normalizeLF(s)
	return strings.Replace(s, "      answer_track: 答题一\n", "      answer_track: 答题一\n"+block, 1)
}

// validExerciseBlock 是一份形状合法的 exercise 块（措辞对齐仓库文档 s13）。
const validExerciseBlock = `      exercise:
        task: 在下面两小节里写一条「自由曲线」的旋律：先把所有音放在同一个音高上写节奏，再拖动改音高，让旋律有升有降。
        scope: 4/4 拍，第 1–2 小节（共 8 拍）
        reference: 教材第 29 页编创实践一第一行；本步试听
        criteria:
          - 填满 8 拍
          - 每个音的起点落在八分音符的格子上
          - 至少 4 个音
          - 既有上行也有下行
`

// fixtureStepByID 按 step_id 取步（不依赖下标）。
func fixtureStepByID(t *testing.T, doc *Document, id string) *Step {
	t.Helper()
	for i := range doc.Course.Steps {
		if doc.Course.Steps[i].ID == id {
			return &doc.Course.Steps[i]
		}
	}
	t.Fatalf("夹具缺步骤 %s", id)
	return nil
}

// ---- 1. 无字段：可解析、字段缺席、ExerciseBodies 为 nil ----

func TestParseDocumentWithoutExerciseLeavesFieldAbsent(t *testing.T) {
	doc, _, _ := fixtureDocument(t, nil)
	step := fixtureStepByID(t, doc, "s13_form_free_curve")
	if step.Exercise != nil {
		t.Fatalf("无 exercise 块的文档应保持字段缺席，got %+v", step.Exercise)
	}
	if bodies := doc.ExerciseBodies(); bodies != nil {
		t.Fatalf("无 exercise 块时 ExerciseBodies 应为 nil，got %v", bodies)
	}
}

// ---- 2. 有字段：往返一致（解析 → 校验 → ExerciseBodies） ----

func TestExerciseRoundTripToEngineBodies(t *testing.T) {
	doc, docPath, _ := fixtureDocument(t, func(s string) string {
		return injectExerciseAfterAnswerTrack(s, validExerciseBlock)
	})
	step := fixtureStepByID(t, doc, "s13_form_free_curve")
	if step.Exercise == nil {
		t.Fatal("注入 exercise 块后应解析出 Exercise")
	}
	got := step.Exercise
	if got.Task != "在下面两小节里写一条「自由曲线」的旋律：先把所有音放在同一个音高上写节奏，再拖动改音高，让旋律有升有降。" {
		t.Errorf("task 往返不一致: %q", got.Task)
	}
	if got.Scope != "4/4 拍，第 1–2 小节（共 8 拍）" {
		t.Errorf("scope 往返不一致: %q", got.Scope)
	}
	if got.Reference != "教材第 29 页编创实践一第一行；本步试听" {
		t.Errorf("reference 往返不一致: %q", got.Reference)
	}
	wantCriteria := []string{"填满 8 拍", "每个音的起点落在八分音符的格子上", "至少 4 个音", "既有上行也有下行"}
	if len(got.Criteria) != len(wantCriteria) {
		t.Fatalf("criteria 条数 = %d, want %d", len(got.Criteria), len(wantCriteria))
	}
	for i := range wantCriteria {
		if got.Criteria[i] != wantCriteria[i] {
			t.Errorf("criteria[%d] 往返不一致: %q != %q", i, got.Criteria[i], wantCriteria[i])
		}
	}

	// 校验面：带合法 exercise 的文档应通过 ValidateDocument。
	validated, err := ValidateDocument(doc, filepath.Dir(docPath))
	if err != nil {
		t.Fatalf("带 exercise 的文档应校验通过，却失败: %v", err)
	}

	// 引擎载荷面：ExerciseBodies 与文档逐字一致（criteria 深拷贝）。
	bodies := validated.Document.ExerciseBodies()
	spec, ok := bodies["s13_form_free_curve"]
	if !ok {
		t.Fatalf("ExerciseBodies 缺 s13_form_free_curve: %v", bodies)
	}
	want := lessonrun.ExerciseSpec{Task: got.Task, Scope: got.Scope, Reference: got.Reference, Criteria: wantCriteria}
	if spec.Task != want.Task || spec.Scope != want.Scope || spec.Reference != want.Reference {
		t.Errorf("ExerciseSpec 往返不一致: %+v != %+v", spec, want)
	}
	if len(spec.Criteria) != len(want.Criteria) {
		t.Fatalf("ExerciseSpec criteria 条数 = %d, want %d", len(spec.Criteria), len(want.Criteria))
	}
	for i := range want.Criteria {
		if spec.Criteria[i] != want.Criteria[i] {
			t.Errorf("ExerciseSpec criteria[%d] = %q, want %q", i, spec.Criteria[i], want.Criteria[i])
		}
	}
	// 注入用 map 的 criteria 与载荷切片互不共享（深拷贝语义）。
	if len(bodies) != 1 {
		t.Errorf("只有一步带 exercise，载荷应只有一条: %v", bodies)
	}
}

// ---- 3. 非法形状被拒 ----

// TestExerciseRejectsUnknownInnerField exercise 块内的未知字段 fail-closed 拒绝
//（Exercise 不设 Extra inline，与 Step 同口径）。
func TestExerciseRejectsUnknownInnerField(t *testing.T) {
	_, err := ParseDocument([]byte(`schema_version: ` + SchemaVersionV0 + `
id: x
title: t
lesson_id: unit2
materials: {}
bank: {file: b.yaml}
course:
  steps:
    - id: s1
      kind: practice1_form
      form: free_curve
      answer_track: 答题一
      exercise:
        task: 任务
        criteria:
          - 条件
        tasks: 多打一个字母的未知字段
`))
	if err == nil {
		t.Fatal("exercise 内未知字段应 fail-closed 拒绝解析")
	}
}

// TestExerciseRejectsScalarCriteria criteria 写成标量字符串=形状非法，解析拒绝。
func TestExerciseRejectsScalarCriteria(t *testing.T) {
	_, err := ParseDocument([]byte(`schema_version: ` + SchemaVersionV0 + `
id: x
title: t
lesson_id: unit2
materials: {}
bank: {file: b.yaml}
course:
  steps:
    - id: s1
      kind: practice1_form
      form: free_curve
      answer_track: 答题一
      exercise:
        task: 任务
        criteria: 填满 8 拍
`))
	if err == nil {
		t.Fatal("criteria 标量应 fail-closed 拒绝解析（数组形状）")
	}
}

// TestExerciseValidateRejectsEmptyTaskAndCriteria 有 exercise 块但 task/criteria
// 为空：解析可过（字段存在），校验面逐项拒绝。
func TestExerciseValidateRejectsEmptyTaskAndCriteria(t *testing.T) {
	cases := []struct {
		name    string
		block   string
		wantMsg string
	}{
		{
			name: "task 为空",
			block: `      exercise:
        task: ""
        criteria:
          - 条件
`,
			wantMsg: "exercise.task 为空",
		},
		{
			name: "task 全空白",
			block: `      exercise:
        task: "   "
        criteria:
          - 条件
`,
			wantMsg: "exercise.task 为空",
		},
		{
			name: "criteria 空数组",
			block: `      exercise:
        task: 任务
        criteria: []
`,
			wantMsg: "exercise.criteria 为空",
		},
		{
			name: "criteria 含空白条目",
			block: `      exercise:
        task: 任务
        criteria:
          - 条件
          - " "
`,
			wantMsg: "exercise.criteria[1] 为空",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, docPath, _ := fixtureDocument(t, func(s string) string {
				return injectExerciseAfterAnswerTrack(s, tc.block)
			})
			_, err := ValidateDocument(doc, filepath.Dir(docPath))
			assertLessonErrorCode(t, err, ErrCodeInvalidDocument)
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("错误应披露 %q，got %v", tc.wantMsg, err)
			}
		})
	}
}

// TestExerciseValidateRejectsOverlongField 单字段限长（rune 计）超限=校验拒绝，
// 不静默截断。
func TestExerciseValidateRejectsOverlongField(t *testing.T) {
	long := strings.Repeat("音", maxExerciseFieldRunes+1)
	block := `      exercise:
        task: ` + long + `
        criteria:
          - 条件
`
	doc, docPath, _ := fixtureDocument(t, func(s string) string {
		return injectExerciseAfterAnswerTrack(s, block)
	})
	_, err := ValidateDocument(doc, filepath.Dir(docPath))
	assertLessonErrorCode(t, err, ErrCodeInvalidDocument)
	if !strings.Contains(err.Error(), "exercise.task 超长") {
		t.Errorf("错误应披露 exercise.task 超长，got %v", err)
	}
}
