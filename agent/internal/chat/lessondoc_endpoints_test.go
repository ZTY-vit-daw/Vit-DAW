package chat

// LESSON-DOC-LOAD-1 端点形状断言：/agent/lesson/document/{status,load,create}
// 三端点的成功态与 fail-honest 错误码（422/409/503/405）。
//
// 测试卫生：夹具从 internal/lessondoc/testdata 复制到 t.TempDir()（不写源码
// 树、不启动内核）；create 的内核命令面用 lessonKernelSendOverride 假实现接管。

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessondoc"
)

// lessonDocFixtureDir 复制 lessondoc 包的 testdata 到临时目录，返回目录。
func lessonDocFixtureDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	src := filepath.Join(filepath.Dir(file), "..", "lessondoc", "testdata")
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
		t.Fatalf("复制 lessondoc testdata: %v", err)
	}
	return dst
}

// lessonDocServer 起一个只挂 document 三端点的 httptest server。
func lessonDocServer(t *testing.T, server *Server) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/lesson/document/status":
			server.handleLessonDocumentStatus(w, r)
		case "/agent/lesson/document/load":
			server.handleLessonDocumentLoad(w, r)
		case "/agent/lesson/document/create":
			server.handleLessonDocumentCreate(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
}

// lessonDocFixtureProject 造一个工程文件与 uuid（绑定只看路径与 uuid）。
func lessonDocFixtureProject(t *testing.T) (string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lesson-project.vit")
	if err := os.WriteFile(path, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	return path, "vitproj_lessondoc_endpoint_0001"
}

func lessonDocRequest(t *testing.T, stub *httptest.Server, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var reader *strings.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = strings.NewReader(string(payload))
	} else {
		reader = strings.NewReader("")
	}
	req, err := http.NewRequest(method, stub.URL+path, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request %s: %v", path, err)
	}
	defer response.Body.Close()
	var receipt map[string]any
	if err := json.NewDecoder(response.Body).Decode(&receipt); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return response.StatusCode, receipt
}

func TestLessonDocumentStatusUnbound(t *testing.T) {
	server := &Server{}
	stub := lessonDocServer(t, server)
	defer stub.Close()
	projectPath, projectUUID := lessonDocFixtureProject(t)
	code, receipt := lessonDocRequest(t, stub, http.MethodGet,
		"/agent/lesson/document/status?project_path="+urlQueryEscape(projectPath)+"&project_uuid="+projectUUID, nil)
	if code != http.StatusOK {
		t.Fatalf("status code = %d, want 200 (%v)", code, receipt)
	}
	if receipt["ok"] != true || receipt["bound"] != false || receipt["hash_match"] != false {
		t.Fatalf("未绑定回执形状错误: %v", receipt)
	}
	if _, hasError := receipt["error"]; hasError {
		t.Fatalf("未绑定不得报错: %v", receipt)
	}
}

func TestLessonDocumentLoadThenStatusBound(t *testing.T) {
	server := &Server{}
	stub := lessonDocServer(t, server)
	defer stub.Close()
	projectPath, projectUUID := lessonDocFixtureProject(t)
	docPath := filepath.Join(lessonDocFixtureDir(t), lessondoc.DocumentFileName)

	code, receipt := lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/load", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "document_path": docPath,
	})
	if code != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("load code=%d receipt=%v", code, receipt)
	}
	if steps, _ := receipt["steps"].(float64); int(steps) != lessondoc.ExpectedStepCount {
		t.Errorf("steps = %v, want %d", receipt["steps"], lessondoc.ExpectedStepCount)
	}
	if teach, _ := receipt["teach_blocks"].(float64); int(teach) != lessondoc.ExpectedStepCount {
		t.Errorf("teach_blocks = %v, want %d", receipt["teach_blocks"], lessondoc.ExpectedStepCount)
	}
	if receipt["lesson_id"] != "unit2" || receipt["schema_version"] != lessondoc.SchemaVersionV0 {
		t.Errorf("load 身份字段错误: %v", receipt)
	}
	documentHash, _ := receipt["document_sha256"].(string)
	if len(documentHash) != 64 {
		t.Errorf("document_sha256 = %q", documentHash)
	}

	code, status := lessonDocRequest(t, stub, http.MethodGet,
		"/agent/lesson/document/status?project_path="+urlQueryEscape(projectPath)+"&project_uuid="+projectUUID, nil)
	if code != http.StatusOK || status["bound"] != true || status["hash_match"] != true {
		t.Fatalf("已绑定 status code=%d receipt=%v", code, status)
	}
	if status["document_sha256"] != documentHash {
		t.Errorf("status hash %v != load hash %s", status["document_sha256"], documentHash)
	}
}

func TestLessonDocumentStatusHashMismatch(t *testing.T) {
	server := &Server{}
	stub := lessonDocServer(t, server)
	defer stub.Close()
	projectPath, projectUUID := lessonDocFixtureProject(t)
	docPath := filepath.Join(lessonDocFixtureDir(t), lessondoc.DocumentFileName)
	if code, receipt := lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/load", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "document_path": docPath,
	}); code != http.StatusOK {
		t.Fatalf("load code=%d receipt=%v", code, receipt)
	}
	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("读文档: %v", err)
	}
	if err := os.WriteFile(docPath, []byte(strings.Replace(string(data), "单测用乐局文档", "单测用乐局文档（改）", 1)), 0o644); err != nil {
		t.Fatalf("改文档: %v", err)
	}
	code, status := lessonDocRequest(t, stub, http.MethodGet,
		"/agent/lesson/document/status?project_path="+urlQueryEscape(projectPath)+"&project_uuid="+projectUUID, nil)
	if code != http.StatusOK {
		t.Fatalf("status code = %d, want 200", code)
	}
	if status["bound"] != true || status["hash_match"] != false {
		t.Fatalf("hash 不匹配应 bound=true hash_match=false: %v", status)
	}
	if status["problem"] != "document_hash_mismatch" || status["problem_message"] == "" {
		t.Fatalf("hash 不匹配应披露 problem: %v", status)
	}
}

func TestLessonDocumentLoadInvalidDocument(t *testing.T) {
	server := &Server{}
	stub := lessonDocServer(t, server)
	defer stub.Close()
	projectPath, projectUUID := lessonDocFixtureProject(t)
	dir := lessonDocFixtureDir(t)
	docPath := filepath.Join(dir, lessondoc.DocumentFileName)
	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("读文档: %v", err)
	}
	if err := os.WriteFile(docPath, []byte(strings.Replace(string(data),
		"      kind: knowledge", "      kind: lecture", 1)), 0o644); err != nil {
		t.Fatalf("写负例文档: %v", err)
	}
	code, receipt := lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/load", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "document_path": docPath,
	})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("code = %d, want 422 (%v)", code, receipt)
	}
	errorBody, _ := receipt["error"].(map[string]any)
	if errorBody["code"] != lessondoc.ErrCodeInvalidDocument {
		t.Fatalf("error.code = %v, want %s", errorBody["code"], lessondoc.ErrCodeInvalidDocument)
	}
	if problems, _ := errorBody["problems"].([]any); len(problems) == 0 {
		t.Fatalf("422 应逐项披露 problems: %v", receipt)
	}
}

func TestLessonDocumentCreateViaKernelSeam(t *testing.T) {
	dir := lessonDocFixtureDir(t)
	docPath := filepath.Join(dir, lessondoc.DocumentFileName)
	target := filepath.Join(dir, "created-lesson.vit")
	var commands []map[string]any
	server := &Server{lessonKernelSendOverride: func(ctx context.Context, cmd map[string]any) (map[string]any, error) {
		commands = append(commands, cmd)
		switch cmd["cmd"] {
		case "new_project":
			return map[string]any{"status": "ok", "project_uuid": "vitproj_created_endpoint"}, nil
		case "save_as_project":
			filePath, _ := cmd["file_path"].(string)
			if err := os.WriteFile(filePath, []byte("created"), 0o644); err != nil {
				return nil, err
			}
			return map[string]any{
				"status": "ok", "project_path": filePath, "project_uuid": "vitproj_created_endpoint",
			}, nil
		}
		return map[string]any{"status": "error", "message": "unexpected command"}, nil
	}}
	stub := lessonDocServer(t, server)
	defer stub.Close()

	code, receipt := lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/create", map[string]any{
		"document_path": docPath, "project_path": target, "project_name": "新建乐局",
	})
	if code != http.StatusOK || receipt["ok"] != true || receipt["created"] != true {
		t.Fatalf("create code=%d receipt=%v", code, receipt)
	}
	if receipt["project_path"] != target || receipt["project_uuid"] != "vitproj_created_endpoint" {
		t.Fatalf("create 工程身份错误: %v", receipt)
	}
	if len(commands) != 2 || commands[0]["cmd"] != "new_project" || commands[1]["cmd"] != "save_as_project" {
		t.Fatalf("内核命令序应为 new_project → save_as_project，got %v", commands)
	}
	if commands[1]["file_path"] != target {
		t.Fatalf("save_as_project file_path = %v, want %s", commands[1]["file_path"], target)
	}
	code, status := lessonDocRequest(t, stub, http.MethodGet,
		"/agent/lesson/document/status?project_path="+urlQueryEscape(target)+"&project_uuid=vitproj_created_endpoint", nil)
	if code != http.StatusOK || status["bound"] != true || status["hash_match"] != true {
		t.Fatalf("create 后 status code=%d receipt=%v", code, status)
	}
	if status["source"] != lessondoc.BindingSourceCreated {
		t.Fatalf("create 后 source = %v, want created", status["source"])
	}
}

func TestLessonDocumentCreateWithoutKernelSeam(t *testing.T) {
	dir := lessonDocFixtureDir(t)
	docPath := filepath.Join(dir, lessondoc.DocumentFileName)
	server := &Server{}
	stub := lessonDocServer(t, server)
	defer stub.Close()
	code, receipt := lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/create", map[string]any{
		"document_path": docPath, "project_path": filepath.Join(dir, "seamless.vit"),
	})
	if code != http.StatusServiceUnavailable {
		t.Fatalf("code = %d, want 503 (%v)", code, receipt)
	}
	errorBody, _ := receipt["error"].(map[string]any)
	if errorBody["code"] != lessondoc.ErrCodeSeamNotConfigured {
		t.Fatalf("error.code = %v, want seam_not_configured", errorBody["code"])
	}
}

func TestLessonDocumentCreateRejectsExistingTarget(t *testing.T) {
	dir := lessonDocFixtureDir(t)
	docPath := filepath.Join(dir, lessondoc.DocumentFileName)
	target := filepath.Join(dir, "exists.vit")
	if err := os.WriteFile(target, []byte("exists"), 0o644); err != nil {
		t.Fatalf("写已存在工程: %v", err)
	}
	server := &Server{}
	stub := lessonDocServer(t, server)
	defer stub.Close()
	code, receipt := lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/create", map[string]any{
		"document_path": docPath, "project_path": target,
	})
	if code != http.StatusConflict {
		t.Fatalf("code = %d, want 409 (%v)", code, receipt)
	}
}

func TestLessonDocumentMethodGuards(t *testing.T) {
	server := &Server{}
	stub := lessonDocServer(t, server)
	defer stub.Close()
	code, _ := lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/status", map[string]any{})
	if code != http.StatusMethodNotAllowed {
		t.Fatalf("status POST code = %d, want 405", code)
	}
	code, _ = lessonDocRequest(t, stub, http.MethodGet, "/agent/lesson/document/load", nil)
	if code != http.StatusMethodNotAllowed {
		t.Fatalf("load GET code = %d, want 405", code)
	}
	code, receipt := lessonDocRequest(t, stub, http.MethodGet, "/agent/lesson/document/status", nil)
	if code != http.StatusBadRequest {
		t.Fatalf("缺 project_path code = %d, want 400 (%v)", code, receipt)
	}
}

// urlQueryEscape 是 urls.Values 的最小转义（Windows 路径反斜杠/冒号需转义）。
func urlQueryEscape(value string) string {
	replacer := strings.NewReplacer("\\", "%5C", ":", "%3A", "/", "%2F", " ", "%20")
	return replacer.Replace(value)
}

// ============================================================================
// 609-F LESSON-ENTRY-DESIGN-BINDING-1：入口来源（设计源主产物 + 旧文档 legacy 标记）
// ============================================================================

// lessonDesignFixtureYAML 是入口来源测试用的最小合法 v3 设计源。
const lessonDesignFixtureYAML = `schema_version: vit.legame_design.v0
id: fixture-design
title: 单测设计源
materials:
  - {id: m-midi, kind: midi, file: assets/midi/x.mid, purpose: 试听, source: 单测}
flow:
  progression: ordered
  nodes:
    - id: n1
      title: 开场
      task: 听
      lead: human
      guidance:
        introduction: 开场讲解
        teaching_points:
          - 听音高走向
`

// writeLessonDesignFixture 落一份最小设计源到 t.TempDir，返回路径。
func writeLessonDesignFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "design.v2.yaml")
	if err := os.WriteFile(path, []byte(lessonDesignFixtureYAML), 0o644); err != nil {
		t.Fatalf("写设计源夹具: %v", err)
	}
	return path
}

func lessonDocStatus(t *testing.T, stub *httptest.Server, projectPath, projectUUID string) map[string]any {
	t.Helper()
	code, receipt := lessonDocRequest(t, stub, http.MethodGet,
		"/agent/lesson/document/status?project_path="+urlQueryEscape(projectPath)+"&project_uuid="+projectUUID, nil)
	if code != http.StatusOK {
		t.Fatalf("status code = %d, want 200 (%v)", code, receipt)
	}
	return receipt
}

// TestLessonDocumentEntryDesignSource：新建/加载设计源 → 绑定 source_kind=design →
// gate 开；设计源字节变化 → gate 关；重新加载（显式重绑动作）→ gate 再开。
func TestLessonDocumentEntryDesignSource(t *testing.T) {
	server := &Server{}
	stub := lessonDocServer(t, server)
	defer stub.Close()
	projectPath, projectUUID := lessonDocFixtureProject(t)
	designPath := writeLessonDesignFixture(t)

	code, receipt := lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/load", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "document_path": designPath,
	})
	if code != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("加载设计源失败: code=%d receipt=%v", code, receipt)
	}
	if receipt["source_kind"] != "design" {
		t.Fatalf("设计源绑定回执须 source_kind=design: %v", receipt)
	}
	if legacy, _ := receipt["legacy"].(bool); legacy {
		t.Fatalf("设计源不得标 legacy: %v", receipt)
	}
	if sha, _ := receipt["design_sha256"].(string); sha == "" {
		t.Fatalf("设计源绑定回执须带 design_sha256: %v", receipt)
	}

	status := lessonDocStatus(t, stub, projectPath, projectUUID)
	if status["bound"] != true || status["hash_match"] != true {
		t.Fatalf("设计源绑定后 gate 应开: %v", status)
	}
	if status["source_kind"] != "design" {
		t.Fatalf("status source_kind 须 design: %v", status)
	}
	if legacy, _ := status["legacy_binding_needs_rebind"].(bool); legacy {
		t.Fatalf("设计源绑定不得要求 legacy 重绑: %v", status)
	}

	// 改设计源字节 → gate 关（design_hash_mismatch，非 legacy）。
	original, err := os.ReadFile(designPath)
	if err != nil {
		t.Fatalf("读设计源: %v", err)
	}
	if err := os.WriteFile(designPath, append(original, []byte("# changed\n")...), 0o644); err != nil {
		t.Fatalf("改设计源: %v", err)
	}
	status = lessonDocStatus(t, stub, projectPath, projectUUID)
	if status["hash_match"] != false || status["problem"] != "design_hash_mismatch" {
		t.Fatalf("设计源改动后 gate 应关 + design_hash_mismatch: %v", status)
	}

	// 显式重新加载（重绑动作）→ gate 再开。
	code, receipt = lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/load", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "document_path": designPath,
	})
	if code != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("重载设计源失败: code=%d receipt=%v", code, receipt)
	}
	status = lessonDocStatus(t, stub, projectPath, projectUUID)
	if status["hash_match"] != true {
		t.Fatalf("重载后 gate 应再开: %v", status)
	}
}

// TestLessonDocumentLegacyBindingNeedsRebind：旧文档绑定（legacy）→ gate 关 +
// legacy_binding_needs_rebind；显式加载设计源重绑 → 回执披露旧值 + gate 开。
func TestLessonDocumentLegacyBindingNeedsRebind(t *testing.T) {
	server := &Server{}
	stub := lessonDocServer(t, server)
	defer stub.Close()
	projectPath, projectUUID := lessonDocFixtureProject(t)
	docDir := lessonDocFixtureDir(t)
	legacyDocPath := filepath.Join(docDir, "lesson-document.v0.yaml")
	if _, err := os.Stat(legacyDocPath); err != nil {
		t.Skipf("旧文档夹具缺席（%v）", err)
	}

	code, receipt := lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/load", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "document_path": legacyDocPath,
	})
	if code != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("旧格式文档仍须可加载: code=%d receipt=%v", code, receipt)
	}
	if receipt["source_kind"] != "document" {
		t.Fatalf("旧文档绑定须 source_kind=document: %v", receipt)
	}
	if legacy, _ := receipt["legacy"].(bool); !legacy {
		t.Fatalf("旧文档加载须显式标 legacy（不假装设计源）: %v", receipt)
	}

	status := lessonDocStatus(t, stub, projectPath, projectUUID)
	// 609-F 修订口径：document_sha256 匹配即 gate 开；legacy 只是 advisory（不挡面板）。
	if status["bound"] != true || status["hash_match"] != true {
		t.Fatalf("旧格式绑定 document_sha256 匹配须 gate 开（532 A0b 兼容）: %v", status)
	}
	if _, hasProblem := status["problem"]; hasProblem {
		t.Fatalf("旧格式绑定 advisory 不得出 problem（不挡 gate）: %v", status)
	}
	if legacy, _ := status["legacy_binding_needs_rebind"].(bool); !legacy {
		t.Fatalf("旧格式绑定须给 advisory 标记: %v", status)
	}
	if advisory, _ := status["legacy_binding_advisory"].(string); advisory == "" {
		t.Fatalf("旧格式绑定须给 advisory 文案: %v", status)
	}

	// 显式重绑设计源（写新 binding；回执披露写前旧值，不静默改写）。
	designPath := writeLessonDesignFixture(t)
	code, receipt = lessonDocRequest(t, stub, http.MethodPost, "/agent/lesson/document/load", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "document_path": designPath,
	})
	if code != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("重绑设计源失败: code=%d receipt=%v", code, receipt)
	}
	if rebuilt, _ := receipt["rebound_from_legacy"].(bool); !rebuilt {
		t.Fatalf("重绑回执须披露 rebound_from_legacy: %v", receipt)
	}
	status = lessonDocStatus(t, stub, projectPath, projectUUID)
	if status["source_kind"] != "design" || status["hash_match"] != true {
		t.Fatalf("重绑后 gate 应开且来源=design: %v", status)
	}
	if legacy, _ := status["legacy_binding_needs_rebind"].(bool); legacy {
		t.Fatalf("重绑后 advisory 须清空: %v", status)
	}
}
