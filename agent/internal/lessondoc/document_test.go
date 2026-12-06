package lessondoc

// LESSON-DOC-LOAD-1 单测：文档校验正例 + 三负例（缺 step / kind 非法 / 题号
// 不可解析）+ schema 版本门 + 材料引用存在性。
//
// 夹具=包内 testdata（全为测试 fixture，不引用仓库内容 YAML——另一条线在改
// coord/lesson-designs/**）。每个用例先把 testdata 复制到 t.TempDir()，负例在
// 副本上做定点替换（不写源码树）。

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// testdataDir 返回包内 testdata 绝对路径。
func testdataDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Join(filepath.Dir(file), "testdata")
}

// copyFixtureDir 把 testdata 整目录复制到 t.TempDir()，返回副本目录。
func copyFixtureDir(t *testing.T) string {
	t.Helper()
	src := testdataDir(t)
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(src, path)
		if relErr != nil {
			return relErr
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if mkErr := os.MkdirAll(filepath.Dir(target), 0o755); mkErr != nil {
			return mkErr
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("复制 testdata 夹具: %v", err)
	}
	return dst
}

// mustWriteFile 写测试夹具（自动建目录）。
func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// writeFixture 复制夹具并可按 mutate 改写文档文本，返回 (文档绝对路径, 目录)。
func writeFixture(t *testing.T, mutate func(string) string) (string, string) {
	t.Helper()
	dir := copyFixtureDir(t)
	docPath := filepath.Join(dir, DocumentFileName)
	if mutate != nil {
		data, err := os.ReadFile(docPath)
		if err != nil {
			t.Fatalf("读夹具文档: %v", err)
		}
		mutated := mutate(string(data))
		if mutated == string(data) {
			t.Fatal("负例替换未生效（夹具文本与替换串不匹配）")
		}
		if err := os.WriteFile(docPath, []byte(mutated), 0o644); err != nil {
			t.Fatalf("写负例文档: %v", err)
		}
	}
	return docPath, dir
}

// fixtureDocument 读夹具文档并解析。
func fixtureDocument(t *testing.T, mutate func(string) string) (*Document, string, []byte) {
	t.Helper()
	docPath, _ := writeFixture(t, mutate)
	doc, data, err := ReadDocument(docPath)
	if err != nil {
		t.Fatalf("读夹具文档: %v", err)
	}
	return doc, docPath, data
}

func TestValidateDocumentPositive(t *testing.T) {
	doc, docPath, data := fixtureDocument(t, nil)
	validated, err := ValidateDocument(doc, filepath.Dir(docPath))
	if err != nil {
		t.Fatalf("正例应校验通过，却失败: %v", err)
	}
	report := validated.Report
	if report.SchemaVersion != SchemaVersionV0 {
		t.Errorf("schema_version = %q", report.SchemaVersion)
	}
	if report.DocumentID != "fixture-lesson" || report.LessonID != "unit2" {
		t.Errorf("身份字段错误: %+v", report)
	}
	if report.Steps != ExpectedStepCount {
		t.Errorf("steps = %d, want %d", report.Steps, ExpectedStepCount)
	}
	if report.TeachBlocks != ExpectedStepCount {
		t.Errorf("teach_blocks = %d, want %d", report.TeachBlocks, ExpectedStepCount)
	}
	if report.TeachPoints != ExpectedStepCount {
		t.Errorf("teach_points = %d, want %d", report.TeachPoints, ExpectedStepCount)
	}
	if report.QuestionRefs != 22 {
		t.Errorf("question_refs = %d, want 22（11 knowledge × 主用+等价）", report.QuestionRefs)
	}
	if report.BankQuestions != 2 {
		t.Errorf("bank_questions = %d, want 2", report.BankQuestions)
	}
	if report.MaterialFiles != 4 {
		t.Errorf("material_files = %d, want 4（catalog+wav+textbook_images+readings）", report.MaterialFiles)
	}
	if validated.Bank == nil || validated.Bank.Bank == nil || validated.Bank.Bank.BankID != "lessondoc-test-bank" {
		t.Errorf("已验题库未按文档 bank.file 装载: %+v", validated.Bank)
	}
	if DocumentSHA256(data) == "" || len(DocumentSHA256(data)) != 64 {
		t.Errorf("文档 sha256 形状错误: %q", DocumentSHA256(data))
	}
}

func TestValidateDocumentNegativeMissingStep(t *testing.T) {
	// 从 s20_closing 起截断：21 → 20 步（缺 step 负例）。
	doc, docPath, _ := fixtureDocument(t, func(s string) string {
		idx := strings.Index(s, "    - id: s20_closing")
		if idx < 0 {
			return s
		}
		return s[:idx]
	})
	_, err := ValidateDocument(doc, filepath.Dir(docPath))
	assertLessonErrorCode(t, err, ErrCodeInvalidDocument)
	if !strings.Contains(err.Error(), "数量 20") && !strings.Contains(err.Error(), "!= 21") {
		t.Errorf("缺 step 负例应披露步数问题，got %v", err)
	}
}

func TestValidateDocumentNegativeIllegalKind(t *testing.T) {
	doc, docPath, _ := fixtureDocument(t, func(s string) string {
		return strings.Replace(s, "      kind: knowledge", "      kind: lecture", 1)
	})
	_, err := ValidateDocument(doc, filepath.Dir(docPath))
	assertLessonErrorCode(t, err, ErrCodeInvalidDocument)
	if !strings.Contains(err.Error(), "kind") || !strings.Contains(err.Error(), "闭集") {
		t.Errorf("kind 非法负例应披露闭集问题，got %v", err)
	}
}

func TestValidateDocumentNegativeUnresolvableQuestion(t *testing.T) {
	doc, docPath, _ := fixtureDocument(t, func(s string) string {
		return strings.ReplaceAll(s, "main: q-main", "main: q-does-not-exist")
	})
	_, err := ValidateDocument(doc, filepath.Dir(docPath))
	assertLessonErrorCode(t, err, ErrCodeBankIntegrity)
	if !strings.Contains(err.Error(), "q-does-not-exist") {
		t.Errorf("题号不可解析负例应点名题号，got %v", err)
	}
	// 逐项披露：11 个 knowledge 步骤各自一条。
	lessonErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("错误类型 = %T, want *Error", err)
	}
	if len(lessonErr.Problems) != 11 {
		t.Errorf("problems = %d, want 11（每步一条）", len(lessonErr.Problems))
	}
}

func TestValidateDocumentSchemaUnsupported(t *testing.T) {
	doc, docPath, _ := fixtureDocument(t, func(s string) string {
		return strings.Replace(s, "schema_version: "+SchemaVersionV0, "schema_version: vit.lesson_document.v9", 1)
	})
	_, err := ValidateDocument(doc, filepath.Dir(docPath))
	assertLessonErrorCode(t, err, ErrCodeSchemaUnsupported)
}

func TestValidateDocumentMissingMaterialFile(t *testing.T) {
	docPath, dir := writeFixture(t, nil)
	if err := os.Remove(filepath.Join(dir, "materials", "catalog.yaml")); err != nil {
		t.Fatalf("remove catalog: %v", err)
	}
	doc, _, err := ReadDocument(docPath)
	if err != nil {
		t.Fatalf("读夹具文档: %v", err)
	}
	_, err = ValidateDocument(doc, dir)
	assertLessonErrorCode(t, err, ErrCodeInvalidDocument)
	if !strings.Contains(err.Error(), "materials.catalog") {
		t.Errorf("材料缺失应点名字段，got %v", err)
	}
}

func TestValidateDocumentBankIntegrity(t *testing.T) {
	docPath, dir := writeFixture(t, nil)
	// 把登记答案改错：三验 [2] 必须拦截（复用 lessonbank 复算）。
	bankPath := filepath.Join(dir, "bank.yaml")
	data, err := os.ReadFile(bankPath)
	if err != nil {
		t.Fatalf("读夹具题库: %v", err)
	}
	// 注：按单行子串替换，不依赖行尾（Windows CRLF 检出下列尾为 \r\n；532 主管复跑
	// 在 CRLF 检出上曾因换行敏感替换未命中而误判通过）。
	if err := os.WriteFile(bankPath, []byte(strings.Replace(string(data),
		"registered_answer: B", "registered_answer: A", 1)), 0o644); err != nil {
		t.Fatalf("写坏题库: %v", err)
	}
	doc, _, readErr := ReadDocument(docPath)
	if readErr != nil {
		t.Fatalf("读夹具文档: %v", readErr)
	}
	_, err = ValidateDocument(doc, dir)
	assertLessonErrorCode(t, err, ErrCodeBankIntegrity)
}

func TestParseDocumentRejectsUnknownFields(t *testing.T) {
	_, err := ParseDocument([]byte("schema_version: " + SchemaVersionV0 + "\nid: x\nunknown_field: 1\n"))
	if err == nil {
		t.Fatal("未知字段应 fail-closed 拒绝解析")
	}
}

func TestReadDocumentMissing(t *testing.T) {
	_, _, err := ReadDocument(filepath.Join(t.TempDir(), "nope.yaml"))
	assertLessonErrorCode(t, err, ErrCodeDocumentMissing)
}

// TestValidateRepoLessonDocument 用仓库权威文档做一次端到端校验（默认 skip：
// coord/lesson-designs/** 内容 YAML 由另一条线在改，默认不把内容变更变成单测
// 红；需要验证 schema 模型跟得上内容时用 VIT_LESSON_DOC_REPO_CHECK=<路径> 跑）。
func TestValidateRepoLessonDocument(t *testing.T) {
	path := strings.TrimSpace(os.Getenv("VIT_LESSON_DOC_REPO_CHECK"))
	if path == "" {
		t.Skip("设置 VIT_LESSON_DOC_REPO_CHECK=<lesson-document.v0.yaml 路径> 才跑仓库文档校验")
	}
	doc, data, err := ReadDocument(path)
	if err != nil {
		t.Fatalf("读仓库文档 %s: %v", path, err)
	}
	validated, err := ValidateDocument(doc, filepath.Dir(path))
	if err != nil {
		t.Fatalf("仓库文档应校验通过，却失败: %v", err)
	}
	if validated.Report.Steps != ExpectedStepCount {
		t.Errorf("steps = %d, want %d", validated.Report.Steps, ExpectedStepCount)
	}
	if validated.Report.DocumentID == "" || validated.Report.LessonID == "" {
		t.Errorf("仓库文档身份缺失: %+v", validated.Report)
	}
	if len(DocumentSHA256(data)) != 64 {
		t.Errorf("仓库文档 sha256 形状错误")
	}
	// 556 LESSON-EXERCISE-STATEMENT-1：六个实践步各带 exercise 题面（task 与
	// criteria 非空已由 ValidateDocument 把守；这里对齐步面，防止漏写）。
	practiceStepIDs := []string{
		"s13_form_free_curve", "s14_form_flat_line", "s15_form_gentle_motion",
		"s16_form_undulating", "s17_technique", "s18_reference",
	}
	bodies := validated.Document.ExerciseBodies()
	for _, id := range practiceStepIDs {
		step := func() *Step {
			for i := range validated.Document.Course.Steps {
				if validated.Document.Course.Steps[i].ID == id {
					return &validated.Document.Course.Steps[i]
				}
			}
			return nil
		}()
		if step == nil {
			t.Errorf("仓库文档缺实践步 %s", id)
			continue
		}
		if step.Exercise == nil {
			t.Errorf("仓库文档实践步 %s 缺 exercise 题面", id)
			continue
		}
		spec, ok := bodies[id]
		if !ok {
			t.Errorf("仓库文档实践步 %s 未进入 ExerciseBodies 载荷", id)
			continue
		}
		if spec.Task != step.Exercise.Task || len(spec.Criteria) != len(step.Exercise.Criteria) {
			t.Errorf("仓库文档实践步 %s 题面与引擎载荷不一致", id)
		}
	}
	// 非 practice 步不应带 exercise（当前文档的内容纪律；越界在此显形）。
	for i := range validated.Document.Course.Steps {
		step := &validated.Document.Course.Steps[i]
		isPractice := false
		for _, id := range practiceStepIDs {
			if step.ID == id {
				isPractice = true
				break
			}
		}
		if !isPractice && step.Exercise != nil {
			t.Errorf("仓库文档非实践步 %s 不应带 exercise 块", step.ID)
		}
	}
	t.Logf("仓库文档校验通过: id=%s lesson_id=%s steps=%d teach_blocks=%d teach_points=%d question_refs=%d bank_questions=%d",
		validated.Report.DocumentID, validated.Report.LessonID, validated.Report.Steps,
		validated.Report.TeachBlocks, validated.Report.TeachPoints, validated.Report.QuestionRefs,
		validated.Report.BankQuestions)
}

// assertLessonErrorCode 断言错误是 *Error 且 code 匹配。
func assertLessonErrorCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("期望错误码 %s，却成功", code)
	}
	var lessonErr *Error
	if !errors.As(err, &lessonErr) {
		t.Fatalf("错误类型 = %T, want *Error: %v", err, err)
	}
	if lessonErr.Code != code {
		t.Fatalf("错误码 = %s, want %s（%v）", lessonErr.Code, code, lessonErr)
	}
}

// TestTeachBodiesMapsImages（LESSON-TEACH-IMAGE-1 端到端断点补全）：文档 teach.images
// 必须进入引擎讲稿载荷（面板经 /agent/lesson/document/image 取图）。
func TestTeachBodiesMapsImages(t *testing.T) {
	doc := &Document{
		SchemaVersion: SchemaVersionV0,
		ID:            "unit2",
		Title:         "旋律写作",
		Course: Course{Steps: []Step{
			{
				ID:   "s1",
				Kind: "knowledge",
				Teach: &Teach{
					Points: []string{"要点"},
					Text:   "正文",
					Images: []TeachImage{{File: "source/pages/pdf-023_book-018.png", Caption: "教材第 18 页"}},
				},
			},
		}},
	}
	bodies := doc.TeachBodies()
	body, ok := bodies["s1"]
	if !ok {
		t.Fatal("s1 teach body missing")
	}
	if len(body.Images) != 1 || body.Images[0].File != "source/pages/pdf-023_book-018.png" || body.Images[0].Caption != "教材第 18 页" {
		t.Fatalf("images not mapped: %+v", body.Images)
	}
}
