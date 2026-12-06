package lessondoc

// LESSON-DOC-LOAD-1 单测：绑定读写往返 + status 三态（未绑定/已绑定/
// hash 不匹配）+ load 写绑定与零写入 + create（fake 建工程缝）。

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixtureProject 造一个工程文件（内容无关：绑定只看工程路径与 uuid）。
func fixtureProject(t *testing.T) (string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lesson-project.vit")
	if err := os.WriteFile(path, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	return path, "vitproj_fixture_0001"
}

func newFixtureService() *Service {
	fixed := time.Date(2026, 11, 26, 21, 30, 0, 0, time.UTC)
	return NewService(Options{Now: func() time.Time { return fixed }})
}

func TestBindingRoundTrip(t *testing.T) {
	projectPath, projectUUID := fixtureProject(t)
	docPath, _ := writeFixture(t, nil)
	_, data, err := ReadDocument(docPath)
	if err != nil {
		t.Fatalf("读夹具文档: %v", err)
	}
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("ResolveAgentRoot: %v", err)
	}
	binding := Binding{
		LessonID:       "unit2",
		DocumentSHA256: DocumentSHA256(data),
		SchemaVersion:  SchemaVersionV0,
		Source:         BindingSourceLoaded,
		BoundAt:        "2026-11-26T21:30:00Z",
		DocumentPath:   docPath,
		DocumentID:     "fixture-lesson",
	}
	if err := SaveBinding(agentRoot, binding); err != nil {
		t.Fatalf("SaveBinding: %v", err)
	}
	if _, statErr := os.Stat(BindingPath(agentRoot)); statErr != nil {
		t.Fatalf("绑定文件未落盘: %v", statErr)
	}
	loaded, bound, err := LoadBinding(agentRoot)
	if err != nil || !bound {
		t.Fatalf("LoadBinding bound=%v err=%v", bound, err)
	}
	if loaded != binding {
		t.Errorf("绑定往返不等:\n got %+v\nwant %+v", loaded, binding)
	}
}

func TestLoadBindingAbsentIsUnbound(t *testing.T) {
	projectPath, projectUUID := fixtureProject(t)
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("ResolveAgentRoot: %v", err)
	}
	binding, bound, err := LoadBinding(agentRoot)
	if err != nil {
		t.Fatalf("未绑定不是错误: %v", err)
	}
	if bound || binding.LessonID != "" {
		t.Errorf("未绑定应返回 zero/false，got %+v bound=%v", binding, bound)
	}
}

func TestLoadBindingCorruptIsHonest(t *testing.T) {
	projectPath, projectUUID := fixtureProject(t)
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("ResolveAgentRoot: %v", err)
	}
	mustWriteFile(t, BindingPath(agentRoot), "{not json")
	_, bound, err := LoadBinding(agentRoot)
	if bound {
		t.Fatal("坏绑定不得报告已绑定")
	}
	assertLessonErrorCode(t, err, ErrCodeBindingFailed)
}

func TestStatusThreeStates(t *testing.T) {
	service := newFixtureService()
	projectPath, projectUUID := fixtureProject(t)
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("ResolveAgentRoot: %v", err)
	}
	docPath, _ := writeFixture(t, nil)

	// ① 未绑定：bound=false，不报错。
	status, err := service.Status(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("未绑定 status 不应报错: %v", err)
	}
	if !status.OK || status.Bound || status.HashMatch {
		t.Errorf("未绑定三态错误: %+v", status)
	}

	// ② 已绑定且 hash 匹配。
	receipt, err := service.Load(projectPath, projectUUID, docPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	status, err = service.Status(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("已绑定 status: %v", err)
	}
	if !status.Bound || !status.HashMatch {
		t.Errorf("已绑定应 bound=true hash_match=true: %+v", status)
	}
	if status.DocumentSHA256 != receipt.DocumentSHA256 || status.DocumentSHA256 == "" {
		t.Errorf("status hash 与 load 回执不一致: %+v vs %+v", status, receipt)
	}
	if status.LessonID != "unit2" || status.SchemaVersion != SchemaVersionV0 {
		t.Errorf("status 身份字段错误: %+v", status)
	}
	if status.Source != BindingSourceLoaded {
		t.Errorf("source = %q, want %q", status.Source, BindingSourceLoaded)
	}

	// ③ 绑定后文档内容变化：bound=true 但 hash_match=false（fail-honest 披露）。
	if err := os.WriteFile(docPath, []byte(strings.Replace(
		string(mustReadFile(t, docPath)), "单测用乐局文档", "单测用乐局文档（改）", 1)), 0o644); err != nil {
		t.Fatalf("改文档: %v", err)
	}
	status, err = service.Status(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("hash 不匹配 status: %v", err)
	}
	if !status.Bound || status.HashMatch {
		t.Errorf("hash 不匹配应 bound=true hash_match=false: %+v", status)
	}
	if status.Problem != "document_hash_mismatch" || status.ProblemMessage == "" {
		t.Errorf("hash 不匹配应披露 problem: %+v", status)
	}
	if _, statErr := os.Stat(BindingPath(agentRoot)); statErr != nil {
		t.Errorf("status 不应删绑定: %v", statErr)
	}

	// ④ 绑定后文档被删：bound=true，hash_match=false + document_unreadable。
	if err := os.Remove(docPath); err != nil {
		t.Fatalf("删文档: %v", err)
	}
	status, err = service.Status(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("文档缺失 status: %v", err)
	}
	if !status.Bound || status.HashMatch || status.Problem != "document_unreadable" {
		t.Errorf("文档缺失应披露 document_unreadable: %+v", status)
	}
}

func TestStatusRequiresIdentity(t *testing.T) {
	service := newFixtureService()
	_, err := service.Status("", "uuid")
	assertLessonErrorCode(t, err, ErrCodeInvalidInput)
	_, err = service.Status("D:/x.vit", "")
	assertLessonErrorCode(t, err, ErrCodeInvalidInput)
}

func TestLoadFailClosedWritesNothing(t *testing.T) {
	service := newFixtureService()
	projectPath, projectUUID := fixtureProject(t)
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("ResolveAgentRoot: %v", err)
	}
	docPath, _ := writeFixture(t, func(s string) string {
		return strings.Replace(s, "      kind: knowledge", "      kind: lecture", 1)
	})
	_, err = service.Load(projectPath, projectUUID, docPath)
	assertLessonErrorCode(t, err, ErrCodeInvalidDocument)
	if _, statErr := os.Stat(BindingPath(agentRoot)); !os.IsNotExist(statErr) {
		t.Fatalf("校验失败不得写绑定（stat err=%v）", statErr)
	}
}

func TestLoadMissingDocument(t *testing.T) {
	service := newFixtureService()
	projectPath, projectUUID := fixtureProject(t)
	_, err := service.Load(projectPath, projectUUID, filepath.Join(t.TempDir(), "absent.yaml"))
	assertLessonErrorCode(t, err, ErrCodeDocumentMissing)
}

// fakeCreator 记录调用并按 target 落一个工程文件（零内核）。
type fakeCreator struct {
	calls  []ProjectCreateRequest
	result ProjectCreateResult
	err    error
}

func (f *fakeCreator) CreateProject(_ context.Context, req ProjectCreateRequest) (ProjectCreateResult, error) {
	f.calls = append(f.calls, req)
	if f.err != nil {
		return ProjectCreateResult{}, f.err
	}
	if err := os.MkdirAll(filepath.Dir(req.TargetPath), 0o755); err != nil {
		return ProjectCreateResult{}, err
	}
	if err := os.WriteFile(req.TargetPath, []byte("created"), 0o644); err != nil {
		return ProjectCreateResult{}, err
	}
	result := f.result
	if result.ProjectPath == "" {
		result.ProjectPath = req.TargetPath
	}
	if result.ProjectUUID == "" {
		result.ProjectUUID = "vitproj_fake_0003"
	}
	return result, nil
}

func TestCreateBindsNewProject(t *testing.T) {
	docPath, dir := writeFixture(t, nil)
	target := filepath.Join(dir, "new-lesson.vit")
	creator := &fakeCreator{result: ProjectCreateResult{ProjectPath: target, ProjectUUID: "vitproj_created_0002"}}
	service := NewService(Options{
		Now:     func() time.Time { return time.Date(2026, 11, 26, 22, 0, 0, 0, time.UTC) },
		Creator: creator,
	})
	receipt, err := service.Create(context.Background(), CreateRequest{
		DocumentPath: docPath,
		ProjectPath:  target,
		ProjectName:  "新建乐局",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !receipt.Created || receipt.ProjectPath != target || receipt.ProjectUUID != "vitproj_created_0002" {
		t.Errorf("create 回执错误: %+v", receipt)
	}
	if receipt.Steps != ExpectedStepCount || receipt.TeachBlocks != ExpectedStepCount {
		t.Errorf("create 摘要错误: %+v", receipt)
	}
	if receipt.Source != BindingSourceCreated {
		t.Errorf("source = %q, want created", receipt.Source)
	}
	if len(creator.calls) != 1 || creator.calls[0].TargetPath != target || creator.calls[0].ProjectName != "新建乐局" {
		t.Errorf("建工程缝入参错误: %+v", creator.calls)
	}
	status, err := service.Status(target, "vitproj_created_0002")
	if err != nil || !status.Bound || !status.HashMatch {
		t.Fatalf("create 后应可读绑定态: %+v err=%v", status, err)
	}
}

func TestCreateFailClosedBeforeCreator(t *testing.T) {
	docPath, dir := writeFixture(t, func(s string) string {
		return strings.ReplaceAll(s, "main: q-main", "main: q-missing")
	})
	creator := &fakeCreator{result: ProjectCreateResult{ProjectPath: filepath.Join(dir, "x.vit"), ProjectUUID: "uuid"}}
	service := NewService(Options{Creator: creator})
	_, err := service.Create(context.Background(), CreateRequest{
		DocumentPath: docPath,
		ProjectPath:  filepath.Join(dir, "x.vit"),
	})
	assertLessonErrorCode(t, err, ErrCodeBankIntegrity)
	if len(creator.calls) != 0 {
		t.Fatalf("文档校验失败不得调用建工程缝（got %d 次）", len(creator.calls))
	}
}

func TestCreateRequiresSeam(t *testing.T) {
	docPath, dir := writeFixture(t, nil)
	service := NewService(Options{})
	_, err := service.Create(context.Background(), CreateRequest{
		DocumentPath: docPath,
		ProjectPath:  filepath.Join(dir, "seamless.vit"),
	})
	assertLessonErrorCode(t, err, ErrCodeSeamNotConfigured)
}

func TestCreateRejectsExistingTarget(t *testing.T) {
	docPath, dir := writeFixture(t, nil)
	target := filepath.Join(dir, "existing.vit")
	mustWriteFile(t, target, "existing")
	creator := &fakeCreator{result: ProjectCreateResult{ProjectPath: target, ProjectUUID: "uuid"}}
	service := NewService(Options{Creator: creator})
	_, err := service.Create(context.Background(), CreateRequest{DocumentPath: docPath, ProjectPath: target})
	assertLessonErrorCode(t, err, ErrCodeProjectExists)
	if len(creator.calls) != 0 {
		t.Fatalf("目标已存在不得覆盖（got %d 次建工程调用）", len(creator.calls))
	}
}

func TestCreateDerivesDefaultTarget(t *testing.T) {
	docPath, _ := writeFixture(t, nil)
	projectsDir := t.TempDir()
	t.Setenv("VIT_LESSON_PROJECTS_DIR", projectsDir)
	creator := &fakeCreator{}
	service := NewService(Options{Creator: creator})
	receipt, err := service.Create(context.Background(), CreateRequest{
		DocumentPath: docPath,
		ProjectName:  "旋律 写作 / unit2",
	})
	if err != nil {
		t.Fatalf("Create（缺省目录）: %v", err)
	}
	want := filepath.Join(projectsDir, "旋律_写作___unit2.vit")
	if creator.calls[0].TargetPath != want {
		t.Errorf("缺省目标路径 = %q, want %q", creator.calls[0].TargetPath, want)
	}
	if receipt.ProjectPath == "" || receipt.ProjectUUID == "" {
		t.Errorf("create 回执缺工程身份: %+v", receipt)
	}
}

// LESSON-NEWPROJ-COLLIDE-1：缺省工程名撞名避让（显式 project_path 不避让）。

func TestCreateDefaultTargetFreeUsesDocID(t *testing.T) {
	docPath, _ := writeFixture(t, nil)
	projectsDir := t.TempDir()
	t.Setenv(projectsDirEnv, projectsDir)
	creator := &fakeCreator{}
	service := NewService(Options{Creator: creator})
	receipt, err := service.Create(context.Background(), CreateRequest{DocumentPath: docPath})
	if err != nil {
		t.Fatalf("Create（缺省名可用）: %v", err)
	}
	want := filepath.Join(projectsDir, "fixture-lesson.vit")
	if len(creator.calls) != 1 || creator.calls[0].TargetPath != want {
		t.Fatalf("缺省目标 = %+v, want %q", creator.calls, want)
	}
	if receipt.ProjectPath != want {
		t.Errorf("回执工程路径 = %q, want %q", receipt.ProjectPath, want)
	}
}

func TestCreateDefaultTargetAvoidsExistingName(t *testing.T) {
	docPath, _ := writeFixture(t, nil)
	projectsDir := t.TempDir()
	t.Setenv(projectsDirEnv, projectsDir)
	occupied := filepath.Join(projectsDir, "fixture-lesson.vit")
	mustWriteFile(t, occupied, "existing-project")
	creator := &fakeCreator{}
	service := NewService(Options{Creator: creator})
	if _, err := service.Create(context.Background(), CreateRequest{DocumentPath: docPath}); err != nil {
		t.Fatalf("Create（默认名撞名应避让）: %v", err)
	}
	want := filepath.Join(projectsDir, "fixture-lesson_2.vit")
	if len(creator.calls) != 1 || creator.calls[0].TargetPath != want {
		t.Fatalf("避让目标 = %+v, want %q", creator.calls, want)
	}
	if got := string(mustReadFile(t, occupied)); got != "existing-project" {
		t.Errorf("既有工程被改写: %q", got)
	}
}

func TestCreateDefaultTargetAvoidsTwoCollisions(t *testing.T) {
	docPath, _ := writeFixture(t, nil)
	projectsDir := t.TempDir()
	t.Setenv(projectsDirEnv, projectsDir)
	mustWriteFile(t, filepath.Join(projectsDir, "fixture-lesson.vit"), "existing-1")
	mustWriteFile(t, filepath.Join(projectsDir, "fixture-lesson_2.vit"), "existing-2")
	creator := &fakeCreator{}
	service := NewService(Options{Creator: creator})
	if _, err := service.Create(context.Background(), CreateRequest{DocumentPath: docPath}); err != nil {
		t.Fatalf("Create（连续撞名应避让）: %v", err)
	}
	want := filepath.Join(projectsDir, "fixture-lesson_3.vit")
	if len(creator.calls) != 1 || creator.calls[0].TargetPath != want {
		t.Fatalf("避让目标 = %+v, want %q", creator.calls, want)
	}
}

func TestCreateExplicitExistingTargetStillRejects(t *testing.T) {
	docPath, _ := writeFixture(t, nil)
	target := filepath.Join(t.TempDir(), "explicit.vit")
	mustWriteFile(t, target, "explicit-existing")
	creator := &fakeCreator{}
	service := NewService(Options{Creator: creator})
	_, err := service.Create(context.Background(), CreateRequest{DocumentPath: docPath, ProjectPath: target})
	assertLessonErrorCode(t, err, ErrCodeProjectExists)
	if len(creator.calls) != 0 {
		t.Fatalf("显式目标已存在不得建工程（got %d 次）", len(creator.calls))
	}
	// 用户点名要的路径不许悄悄改名避让。
	if _, statErr := os.Stat(filepath.Join(filepath.Dir(target), "explicit_2.vit")); !os.IsNotExist(statErr) {
		t.Fatalf("显式 project_path 被改名避让（explicit_2.vit stat err=%v）", statErr)
	}
	if got := string(mustReadFile(t, target)); got != "explicit-existing" {
		t.Errorf("显式目标被改写: %q", got)
	}
}

func TestCreateDefaultTargetCleaningUnchanged(t *testing.T) {
	docPath, _ := writeFixture(t, nil)
	projectsDir := t.TempDir()
	t.Setenv(projectsDirEnv, projectsDir)
	creator := &fakeCreator{}
	service := NewService(Options{Creator: creator})
	req := CreateRequest{DocumentPath: docPath, ProjectName: "旋律 写作 / unit2"}
	// ① 无撞名：CJK/空格/斜杠清洗语义不变（与 TestCreateDerivesDefaultTarget 一致）。
	if _, err := service.Create(context.Background(), req); err != nil {
		t.Fatalf("Create（清洗名可用）: %v", err)
	}
	want := filepath.Join(projectsDir, "旋律_写作___unit2.vit")
	if creator.calls[0].TargetPath != want {
		t.Fatalf("清洗后目标 = %q, want %q", creator.calls[0].TargetPath, want)
	}
	// ② 同名再 create：在清洗后的基名上避让，不产出别的清洗结果。
	if _, err := service.Create(context.Background(), req); err != nil {
		t.Fatalf("Create（清洗名撞名应避让）: %v", err)
	}
	wantAvoid := filepath.Join(projectsDir, "旋律_写作___unit2_2.vit")
	if creator.calls[1].TargetPath != wantAvoid {
		t.Fatalf("清洗名避让目标 = %q, want %q", creator.calls[1].TargetPath, wantAvoid)
	}
}

func TestCreateDefaultTargetExhaustedFails(t *testing.T) {
	docPath, _ := writeFixture(t, nil)
	projectsDir := t.TempDir()
	t.Setenv(projectsDirEnv, projectsDir)
	for attempt := 1; attempt <= maxDefaultTargetNameAttempts; attempt++ {
		mustWriteFile(t, defaultTargetPath(projectsDir, "fixture-lesson", attempt), "occupied")
	}
	creator := &fakeCreator{}
	service := NewService(Options{Creator: creator})
	_, err := service.Create(context.Background(), CreateRequest{DocumentPath: docPath})
	assertLessonErrorCode(t, err, ErrCodeProjectCreateFailed)
	if len(creator.calls) != 0 {
		t.Fatalf("99 个候选全占用不得建工程（got %d 次）", len(creator.calls))
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}
