package chat

// LESSON-TEACH-IMAGE-1 端点形状断言：GET /agent/lesson/document/image。
// 覆盖：合法登记图 200+Content-Type+字节、未绑定 4xx、`../` 越界拒绝、未登记
// 文件拒绝、非图片扩展拒绝、登记后文件缺失、方法守卫；错误体不得出现宿主绝对
// 路径（fail-honest 但不泄漏目录）。
//
// 测试卫生：夹具全部落在 t.TempDir()（文档/页图/工程/绑定），不写源码树、
// 不启动内核、不启动浏览器。

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonimg"
)

// lessonImageDocYAML 是只含 teach.images 的最小合法文档（ParseDocument 只做
// 结构 fail-closed，不做 21 步校验）。
const lessonImageDocYAML = `schema_version: vit.lesson_document.v0
id: image-endpoint-fixture
lesson_id: unit2
course:
  steps:
    - id: s1
      kind: knowledge
      teach:
        images:
          - file: source/pages/page-001.png
            caption: 教材第 1 页
          - file: source/pages/notes.txt
            caption: 非图片负例
`

// lessonImageFixture 造隔离工程：文档目录内登记 1 张 png + 1 个 txt，另放
// 一张未登记 png 与文档目录外的 png 作负例；工程侧写真实绑定记录。
func lessonImageFixture(t *testing.T) (projectPath, projectUUID, documentDir string, pngBytes []byte) {
	t.Helper()
	root := t.TempDir()
	documentDir = filepath.Join(root, "unit2")
	pagesDir := filepath.Join(documentDir, "source", "pages")
	if err := os.MkdirAll(pagesDir, 0o755); err != nil {
		t.Fatalf("建文档目录: %v", err)
	}
	pngBytes = []byte("\x89PNG\r\n\x1a\nlesson-image-fixture")
	if err := os.WriteFile(filepath.Join(pagesDir, "page-001.png"), pngBytes, 0o644); err != nil {
		t.Fatalf("写登记图: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "notes.txt"), []byte("not-an-image"), 0o644); err != nil {
		t.Fatalf("写非图片夹具: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "unregistered.png"), []byte("unregistered"), 0o644); err != nil {
		t.Fatalf("写未登记图: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.png"), []byte("outside-document-dir"), 0o644); err != nil {
		t.Fatalf("写越界图: %v", err)
	}
	documentPath := filepath.Join(documentDir, lessondoc.DocumentFileName)
	if err := os.WriteFile(documentPath, []byte(lessonImageDocYAML), 0o644); err != nil {
		t.Fatalf("写文档夹具: %v", err)
	}

	projectPath = filepath.Join(root, "lesson-project.vit")
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	projectUUID = "vitproj_lesson_image_0001"
	agentRoot, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("解析 agent 根: %v", err)
	}
	binding := lessondoc.Binding{
		LessonID:       "unit2",
		DocumentSHA256: lessondoc.DocumentSHA256([]byte(lessonImageDocYAML)),
		SchemaVersion:  lessondoc.SchemaVersionV0,
		Source:         lessondoc.BindingSourceLoaded,
		BoundAt:        time.Now().UTC().Format(time.RFC3339),
		DocumentPath:   documentPath,
		DocumentID:     "image-endpoint-fixture",
	}
	if err := lessondoc.SaveBinding(agentRoot, binding); err != nil {
		t.Fatalf("写绑定: %v", err)
	}
	return projectPath, projectUUID, documentDir, pngBytes
}

// lessonImageServer 起一个只挂图片端点的 httptest server。
func lessonImageServer(t *testing.T, server *Server) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/agent/lesson/document/image" {
			server.handleLessonDocumentImage(w, r)
			return
		}
		http.NotFound(w, r)
	}))
}

// lessonImageRequest 发一次图片端点请求（query 由调用方给全）。返回状态码、
// Content-Type 与原始字节（二进制 200 不能按 JSON 解）。
func lessonImageRequest(t *testing.T, stub *httptest.Server, method string, query url.Values) (int, string, []byte) {
	t.Helper()
	target := stub.URL + "/agent/lesson/document/image"
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequest(method, target, nil)
	if err != nil {
		t.Fatalf("构造请求: %v", err)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("请求 %s: %v", target, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("读响应体: %v", err)
	}
	return response.StatusCode, response.Header.Get("Content-Type"), body
}

// lessonImageErrorCode 解 JSON 错误封套里的 error.code（非 JSON 返回空）。
func lessonImageErrorCode(t *testing.T, body []byte) string {
	t.Helper()
	var receipt map[string]any
	if err := json.Unmarshal(body, &receipt); err != nil {
		t.Fatalf("错误体不是 JSON: %v (%s)", err, body)
	}
	if receipt["ok"] != false {
		t.Fatalf("错误体 ok 应为 false: %v", receipt)
	}
	errorBody, _ := receipt["error"].(map[string]any)
	code, _ := errorBody["code"].(string)
	return code
}

func TestLessonDocumentImageServesRegisteredImage(t *testing.T) {
	projectPath, projectUUID, _, pngBytes := lessonImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	code, contentType, body := lessonImageRequest(t, stub, http.MethodGet, url.Values{
		"project_path": {projectPath},
		"project_uuid": {projectUUID},
		"file":         {"source/pages/page-001.png"},
	})
	if code != http.StatusOK {
		t.Fatalf("code = %d, want 200 (%s)", code, body)
	}
	if contentType != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", contentType)
	}
	if string(body) != string(pngBytes) {
		t.Fatalf("响应字节与登记图不一致: %q", body)
	}
}

func TestLessonDocumentImageExplicitDocumentBinding(t *testing.T) {
	projectPath, projectUUID, _, pngBytes := lessonImageFixture(t)
	agentRoot, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("解析 agent 根: %v", err)
	}
	binding, bound, err := lessondoc.LoadBinding(agentRoot)
	if err != nil || !bound {
		t.Fatalf("读旧绑定: bound=%v err=%v", bound, err)
	}
	// 显式 source_kind=document（609-F 新写入形态）：仍走 teach.images 登记面。
	binding.SourceKind = lessondoc.BindingSourceKindDocument
	binding.DesignSHA256 = ""
	if err := lessondoc.SaveBinding(agentRoot, binding); err != nil {
		t.Fatalf("写显式 document 绑定: %v", err)
	}
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	code, contentType, body := lessonImageRequest(t, stub, http.MethodGet, url.Values{
		"project_path": {projectPath},
		"project_uuid": {projectUUID},
		"file":         {"source/pages/page-001.png"},
	})
	if code != http.StatusOK {
		t.Fatalf("显式 document 绑定 code = %d, want 200 (%s)", code, body)
	}
	if contentType != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", contentType)
	}
	if string(body) != string(pngBytes) {
		t.Fatalf("显式 document 绑定响应字节不一致: %q", body)
	}
}

func TestLessonDocumentImageRejectsUnboundProject(t *testing.T) {
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	projectPath := filepath.Join(t.TempDir(), "unbound.vit")
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写未绑定工程: %v", err)
	}
	code, _, body := lessonImageRequest(t, stub, http.MethodGet, url.Values{
		"project_path": {projectPath},
		"project_uuid": {"vitproj_lesson_image_unbound"},
		"file":         {"source/pages/page-001.png"},
	})
	if code < 400 || code >= 500 {
		t.Fatalf("未绑定 code = %d, want 4xx (%s)", code, body)
	}
	if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeNotBound {
		t.Fatalf("error.code = %q, want %q", got, lessonimg.ErrCodeNotBound)
	}
	if strings.Contains(string(body), filepath.Dir(projectPath)) {
		t.Fatalf("错误体泄漏宿主绝对路径: %s", body)
	}
}

func TestLessonDocumentImageRejectsTraversal(t *testing.T) {
	projectPath, projectUUID, documentDir, _ := lessonImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	for _, file := range []string{
		"../secret.png",
		"source/pages/../../secret.png",
		"/secret.png",
	} {
		code, _, body := lessonImageRequest(t, stub, http.MethodGet, url.Values{
			"project_path": {projectPath},
			"project_uuid": {projectUUID},
			"file":         {file},
		})
		if code < 400 || code >= 500 {
			t.Fatalf("越界 %q code = %d, want 4xx (%s)", file, code, body)
		}
		if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodePathOutsideDocument {
			t.Fatalf("越界 %q error.code = %q, want %q", file, got, lessonimg.ErrCodePathOutsideDocument)
		}
		if strings.Contains(string(body), documentDir) {
			t.Fatalf("越界错误体泄漏文档目录: %s", body)
		}
	}
}

func TestLessonDocumentImageRejectsUnregisteredFile(t *testing.T) {
	projectPath, projectUUID, _, _ := lessonImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	code, _, body := lessonImageRequest(t, stub, http.MethodGet, url.Values{
		"project_path": {projectPath},
		"project_uuid": {projectUUID},
		"file":         {"source/pages/unregistered.png"},
	})
	if code != http.StatusNotFound {
		t.Fatalf("未登记 code = %d, want 404 (%s)", code, body)
	}
	if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeNotRegistered {
		t.Fatalf("error.code = %q, want %q", got, lessonimg.ErrCodeNotRegistered)
	}
}

func TestLessonDocumentImageRejectsNonImageExtension(t *testing.T) {
	projectPath, projectUUID, _, _ := lessonImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	code, _, body := lessonImageRequest(t, stub, http.MethodGet, url.Values{
		"project_path": {projectPath},
		"project_uuid": {projectUUID},
		"file":         {"source/pages/notes.txt"},
	})
	if code != http.StatusUnsupportedMediaType {
		t.Fatalf("非图片 code = %d, want 415 (%s)", code, body)
	}
	if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeUnsupportedType {
		t.Fatalf("error.code = %q, want %q", got, lessonimg.ErrCodeUnsupportedType)
	}
}

func TestLessonDocumentImageMissingRegisteredFile(t *testing.T) {
	projectPath, projectUUID, documentDir, _ := lessonImageFixture(t)
	if err := os.Remove(filepath.Join(documentDir, "source", "pages", "page-001.png")); err != nil {
		t.Fatalf("删登记图: %v", err)
	}
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	code, _, body := lessonImageRequest(t, stub, http.MethodGet, url.Values{
		"project_path": {projectPath},
		"project_uuid": {projectUUID},
		"file":         {"source/pages/page-001.png"},
	})
	if code != http.StatusNotFound {
		t.Fatalf("缺文件 code = %d, want 404 (%s)", code, body)
	}
	if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeMissing {
		t.Fatalf("error.code = %q, want %q", got, lessonimg.ErrCodeMissing)
	}
}

// ----------------------------------------------------------------------------
// 609-F / 617：source_kind=design 绑定（设计源 figures[]）图片解析。
// 白名单 = flow.nodes[].figures[].material 所引 kind=image 材料的 file；包根 =
// 设计源 YAML 所在目录；document 旧例见上方（行为不变）。
// ----------------------------------------------------------------------------

// lessonDesignImageYAML 是只含 figures/materials 的最小合法设计源（与
// legamedesign/testdata/format-v3/teaching-flow.yaml 同型：无 objectives/checks
// 等段只产生 I 提示，不阻断 Parse）。
const lessonDesignImageYAML = `schema_version: vit.legame_design.v0
id: design-image-fixture
title: 设计源页图夹具

materials:
  - id: page-001
    kind: image
    file: source/pages/page-001.png
    purpose: 教材第 1 页
    source: 教材取证图
  - id: page-notes
    kind: image
    file: source/pages/notes.txt
    purpose: 非图片扩展负例
    source: 教材取证图
  - id: page-unreferenced
    kind: image
    file: source/pages/unregistered.png
    purpose: 未被 figures 引用
    source: 教材取证图
  - id: midi-example
    kind: midi
    file: assets/midi/example.mid
    purpose: 非图片材料负例
    source: 教材 P1

flow:
  progression: ordered
  nodes:
    - id: s1
      title: 页图
      task: 看教材页
      lead: human
      kind: knowledge
      figures:
        - {material: page-001, caption: "教材第 1 页"}
        - {material: page-notes, caption: "非图片负例"}
`

// lessonDesignImageFixture 造隔离设计源课例包：包根内放已登记 png、非图片 txt、
// 未登记 png 与包外 png；工程侧写 source_kind=design 的真实绑定记录。
func lessonDesignImageFixture(t *testing.T) (projectPath, projectUUID, designDir string, pngBytes []byte) {
	t.Helper()
	root := t.TempDir()
	designDir = filepath.Join(root, "unit2")
	pagesDir := filepath.Join(designDir, "source", "pages")
	if err := os.MkdirAll(pagesDir, 0o755); err != nil {
		t.Fatalf("建设计源目录: %v", err)
	}
	pngBytes = []byte("\x89PNG\r\n\x1a\ndesign-figure-fixture")
	if err := os.WriteFile(filepath.Join(pagesDir, "page-001.png"), pngBytes, 0o644); err != nil {
		t.Fatalf("写登记图: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "notes.txt"), []byte("not-an-image"), 0o644); err != nil {
		t.Fatalf("写非图片夹具: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "unregistered.png"), []byte("unregistered"), 0o644); err != nil {
		t.Fatalf("写未引用图: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.png"), []byte("outside-package"), 0o644); err != nil {
		t.Fatalf("写包外图: %v", err)
	}
	designData := []byte(lessonDesignImageYAML)
	if err := os.WriteFile(designPathOf(designDir), designData, 0o644); err != nil {
		t.Fatalf("写设计源夹具: %v", err)
	}

	projectPath = filepath.Join(root, "lesson-project.vit")
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	projectUUID = "vitproj_lesson_design_image_0001"
	agentRoot, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("解析 agent 根: %v", err)
	}
	binding := lessondoc.Binding{
		LessonID:      "unit2",
		SchemaVersion: lessondoc.SchemaVersionLegameDesign,
		Source:        lessondoc.BindingSourceLoaded,
		BoundAt:       time.Now().UTC().Format(time.RFC3339),
		DocumentPath:  designPathOf(designDir),
		DocumentID:    "design-image-fixture",
		SourceKind:    lessondoc.BindingSourceKindDesign,
		DesignSHA256:  lessondoc.DocumentSHA256(designData),
	}
	if err := lessondoc.SaveBinding(agentRoot, binding); err != nil {
		t.Fatalf("写 design 绑定: %v", err)
	}
	return projectPath, projectUUID, designDir, pngBytes
}

// designPathOf 返回夹具设计源 YAML 路径（binding.DocumentPath = 包根/design.v2.yaml）。
func designPathOf(designDir string) string {
	return filepath.Join(designDir, "design.v2.yaml")
}

// lessonDesignImageRequest 发一次 design 绑定图片请求（固定 project_path/uuid）。
func lessonDesignImageRequest(t *testing.T, stub *httptest.Server, projectPath, projectUUID, file string) (int, string, []byte) {
	t.Helper()
	return lessonImageRequest(t, stub, http.MethodGet, url.Values{
		"project_path": {projectPath},
		"project_uuid": {projectUUID},
		"file":         {file},
	})
}

func TestLessonDesignImageServesRegisteredFigureImage(t *testing.T) {
	projectPath, projectUUID, _, pngBytes := lessonDesignImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	code, contentType, body := lessonDesignImageRequest(t, stub, projectPath, projectUUID, "source/pages/page-001.png")
	if code != http.StatusOK {
		t.Fatalf("design 已登记图 code = %d, want 200 (%s)", code, body)
	}
	if contentType != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", contentType)
	}
	if string(body) != string(pngBytes) {
		t.Fatalf("响应字节与设计源登记图不一致: %q", body)
	}
}

func TestLessonDesignImageRejectsUnregisteredFile(t *testing.T) {
	projectPath, projectUUID, designDir, _ := lessonDesignImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	// unregistered.png 有 image 材料但没有任何 figures[] 引用；example.mid 有材料
	// 但 kind≠image 且同样未进 figures——两者都必须 404（不允许任意读盘）。
	for _, file := range []string{"source/pages/unregistered.png", "assets/midi/example.mid"} {
		code, _, body := lessonDesignImageRequest(t, stub, projectPath, projectUUID, file)
		if code != http.StatusNotFound {
			t.Fatalf("design 未登记 %q code = %d, want 404 (%s)", file, code, body)
		}
		if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeNotRegistered {
			t.Fatalf("design 未登记 %q error.code = %q, want %q", file, got, lessonimg.ErrCodeNotRegistered)
		}
		if strings.Contains(string(body), designDir) {
			t.Fatalf("design 未登记错误体泄漏包根: %s", body)
		}
	}
}

func TestLessonDesignImageRejectsTraversal(t *testing.T) {
	projectPath, projectUUID, designDir, _ := lessonDesignImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	for _, file := range []string{
		"../secret.png",
		"source/pages/../../secret.png",
		`..\secret.png`,
		"/secret.png",
		"C:/secret.png",
	} {
		code, _, body := lessonDesignImageRequest(t, stub, projectPath, projectUUID, file)
		if code < 400 || code >= 500 {
			t.Fatalf("design 越界 %q code = %d, want 4xx (%s)", file, code, body)
		}
		if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodePathOutsideDocument {
			t.Fatalf("design 越界 %q error.code = %q, want %q", file, got, lessonimg.ErrCodePathOutsideDocument)
		}
		if strings.Contains(string(body), designDir) || strings.Contains(string(body), filepath.ToSlash(designDir)) {
			t.Fatalf("design 越界错误体泄漏包根: %s", body)
		}
	}
}

func TestLessonDesignImageRejectsNonImageExtension(t *testing.T) {
	projectPath, projectUUID, _, _ := lessonDesignImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	code, _, body := lessonDesignImageRequest(t, stub, projectPath, projectUUID, "source/pages/notes.txt")
	if code != http.StatusUnsupportedMediaType {
		t.Fatalf("design 非图片 code = %d, want 415 (%s)", code, body)
	}
	if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeUnsupportedType {
		t.Fatalf("design 非图片 error.code = %q, want %q", got, lessonimg.ErrCodeUnsupportedType)
	}
}

func TestLessonDesignImageMissingRegisteredFile(t *testing.T) {
	projectPath, projectUUID, designDir, _ := lessonDesignImageFixture(t)
	if err := os.Remove(filepath.Join(designDir, "source", "pages", "page-001.png")); err != nil {
		t.Fatalf("删登记图: %v", err)
	}
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	code, _, body := lessonDesignImageRequest(t, stub, projectPath, projectUUID, "source/pages/page-001.png")
	if code != http.StatusNotFound {
		t.Fatalf("design 缺文件 code = %d, want 404 (%s)", code, body)
	}
	if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeMissing {
		t.Fatalf("design 缺文件 error.code = %q, want %q", got, lessonimg.ErrCodeMissing)
	}
}

func TestLessonDesignImageUnavailableDesign(t *testing.T) {
	projectPath, projectUUID, designDir, _ := lessonDesignImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	// 设计源被删：绑定仍在，端点必须 fail-honest 4xx（不是 200/500）。
	if err := os.Remove(designPathOf(designDir)); err != nil {
		t.Fatalf("删设计源: %v", err)
	}
	code, _, body := lessonDesignImageRequest(t, stub, projectPath, projectUUID, "source/pages/page-001.png")
	if code != http.StatusNotFound {
		t.Fatalf("设计源缺失 code = %d, want 404 (%s)", code, body)
	}
	if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeDocumentUnavailable {
		t.Fatalf("设计源缺失 error.code = %q, want %q", got, lessonimg.ErrCodeDocumentUnavailable)
	}

	// 设计源结构不合法：同样归 document_unavailable（不泄漏解析细节/路径）。
	if err := os.WriteFile(designPathOf(designDir), []byte("schema_version: [broken\n"), 0o644); err != nil {
		t.Fatalf("写坏设计源: %v", err)
	}
	code, _, body = lessonDesignImageRequest(t, stub, projectPath, projectUUID, "source/pages/page-001.png")
	if code != http.StatusNotFound {
		t.Fatalf("坏设计源 code = %d, want 404 (%s)", code, body)
	}
	if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeDocumentUnavailable {
		t.Fatalf("坏设计源 error.code = %q, want %q", got, lessonimg.ErrCodeDocumentUnavailable)
	}
	if strings.Contains(string(body), designDir) {
		t.Fatalf("坏设计源错误体泄漏包根: %s", body)
	}
}

// TestLessonDesignImageErrorsDoNotLeakAbsolutePaths 汇总 design 分支各错误码：
// 错误体不得出现包根/工程绝对路径（fail-honest 但不泄漏宿主目录）。
func TestLessonDesignImageErrorsDoNotLeakAbsolutePaths(t *testing.T) {
	projectPath, projectUUID, designDir, _ := lessonDesignImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	for _, file := range []string{
		"../secret.png",
		"source/pages/unregistered.png",
		"source/pages/notes.txt",
		"source/pages/missing.png",
	} {
		_, _, body := lessonDesignImageRequest(t, stub, projectPath, projectUUID, file)
		for _, needle := range []string{designDir, filepath.ToSlash(designDir), projectPath, filepath.Dir(projectPath)} {
			if needle != "" && strings.Contains(string(body), needle) {
				t.Fatalf("design %q 错误体泄漏宿主路径 %q: %s", file, needle, body)
			}
		}
	}
}

func TestLessonDocumentImageMethodAndParamGuards(t *testing.T) {
	projectPath, projectUUID, _, _ := lessonImageFixture(t)
	stub := lessonImageServer(t, &Server{})
	defer stub.Close()

	if code, _, _ := lessonImageRequest(t, stub, http.MethodPost, url.Values{
		"project_path": {projectPath}, "project_uuid": {projectUUID}, "file": {"source/pages/page-001.png"},
	}); code != http.StatusMethodNotAllowed {
		t.Fatalf("POST code = %d, want 405", code)
	}
	code, _, body := lessonImageRequest(t, stub, http.MethodGet, url.Values{
		"project_path": {projectPath}, "project_uuid": {projectUUID},
	})
	if code != http.StatusBadRequest {
		t.Fatalf("缺 file code = %d, want 400 (%s)", code, body)
	}
	if got := lessonImageErrorCode(t, body); got != lessonimg.ErrCodeInvalidInput {
		t.Fatalf("缺 file error.code = %q, want %q", got, lessonimg.ErrCodeInvalidInput)
	}
}
