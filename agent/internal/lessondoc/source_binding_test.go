package lessondoc

// 609-F LESSON-ENTRY-DESIGN-BINDING-1 单测：入口来源识别 / 设计源绑定与 gate /
// 旧绑定（缺 source_kind）兼容读与 legacy 重绑 / 旧文档 legacy 标记 / 显式重绑回执。
// 零栈：只读/写 t.TempDir，零 LLM、零进程。

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// designFixtureYAML 是入口识别/绑定用的最小合法 v3 设计源（单节点）。
const designFixtureYAML = `schema_version: vit.legame_design.v0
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

// writeDesignFixture 落一份最小 v3 设计源到 t.TempDir，返回路径。
func writeDesignFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "design.v2.yaml")
	if err := os.WriteFile(path, []byte(designFixtureYAML), 0o644); err != nil {
		t.Fatalf("写设计源夹具: %v", err)
	}
	return path
}

// readBindingJSON 读绑定文件为通用 map（断言持久化字段面）。
func readBindingJSON(t *testing.T, agentRoot string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(BindingPath(agentRoot))
	if err != nil {
		t.Fatalf("读绑定文件: %v", err)
	}
	var row map[string]any
	if err := json.Unmarshal(data, &row); err != nil {
		t.Fatalf("绑定 JSON 解析: %v", err)
	}
	return row
}

func TestIdentifySourceKinds(t *testing.T) {
	designPath := writeDesignFixture(t)
	designData, err := os.ReadFile(designPath)
	if err != nil {
		t.Fatalf("读设计源: %v", err)
	}
	identified, err := IdentifySource(designData)
	if err != nil {
		t.Fatalf("设计源识别失败: %v", err)
	}
	if identified.Kind != SourceKindDesign || identified.LessonID != "fixture-design" || identified.SchemaVersion != SchemaVersionLegameDesign {
		t.Fatalf("设计源识别结果错误: %+v", identified)
	}

	docPath, _ := writeFixture(t, nil)
	docData, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("读旧文档: %v", err)
	}
	identified, err = IdentifySource(docData)
	if err != nil {
		t.Fatalf("旧文档识别失败: %v", err)
	}
	if identified.Kind != SourceKindDocument || identified.SchemaVersion != SchemaVersionV0 {
		t.Fatalf("旧文档识别结果错误: %+v", identified)
	}

	// 设计源 schema 但无 flow.nodes = invalid_document（fail-closed）。
	noFlow := strings.Replace(designFixtureYAML, "flow:\n  progression: ordered\n  nodes:\n    - id: n1\n      title: 开场\n      task: 听\n      lead: human\n", "", 1)
	if _, err := IdentifySource([]byte(noFlow)); err == nil {
		t.Fatal("设计源缺 flow.nodes 应报 invalid_document")
	} else {
		assertLessonErrorCode(t, err, ErrCodeInvalidDocument)
	}

	// 未知 schema = schema_unsupported。
	if _, err := IdentifySource([]byte("schema_version: vit.other.v9\nid: x\n")); err == nil {
		t.Fatal("未知 schema_version 应报 schema_unsupported")
	} else {
		assertLessonErrorCode(t, err, ErrCodeSchemaUnsupported)
	}
}

// TestLoadDesignBindingGateOpen 新绑定绑设计源字节 sha → gate 开；改设计源字节 → gate 关。
func TestLoadDesignBindingGateOpen(t *testing.T) {
	service := newFixtureService()
	projectPath, projectUUID := fixtureProject(t)
	designPath := writeDesignFixture(t)
	designData, err := os.ReadFile(designPath)
	if err != nil {
		t.Fatalf("读设计源: %v", err)
	}
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("ResolveAgentRoot: %v", err)
	}

	receipt, err := service.Load(projectPath, projectUUID, designPath)
	if err != nil {
		t.Fatalf("Load（设计源）: %v", err)
	}
	if receipt.SourceKind != SourceKindDesign || receipt.Legacy || receipt.ReboundFromLegacy {
		t.Fatalf("设计源绑定回执错误: %+v", receipt)
	}
	if receipt.DesignSHA256 != DocumentSHA256(designData) || receipt.DocumentSHA256 != "" {
		t.Fatalf("设计源绑定 sha 错误: %+v", receipt)
	}
	if receipt.Steps != 1 || receipt.TeachBlocks != 1 {
		t.Fatalf("设计源摘要计数错误: steps=%d teach_blocks=%d", receipt.Steps, receipt.TeachBlocks)
	}

	// binding.json 持久化面：source_kind=design + design_sha256；document_sha256 缺省。
	row := readBindingJSON(t, agentRoot)
	if row["source_kind"] != SourceKindDesign {
		t.Fatalf("binding.source_kind = %v, want design", row["source_kind"])
	}
	if row["design_sha256"] != receipt.DesignSHA256 {
		t.Fatalf("binding.design_sha256 = %v, want %s", row["design_sha256"], receipt.DesignSHA256)
	}
	// document_sha256 允许缺省或空串（design 绑定只认 design_sha256；历史值不参与 gate）。
	if value, ok := row["document_sha256"]; ok && value != "" {
		t.Fatalf("design 绑定不应携带非空 document_sha256: %v", value)
	}

	status, err := service.Status(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("Status（设计源）: %v", err)
	}
	if !status.Bound || !status.HashMatch || status.LegacyBindingNeedsRebind || status.LegacyBindingAdvisory != "" || status.Problem != "" {
		t.Fatalf("设计源 gate 应开（bound+hash_match+无 advisory/problem）：%+v", status)
	}
	if status.SourceKind != SourceKindDesign || status.DesignSHA256 != receipt.DesignSHA256 {
		t.Fatalf("status 来源字段错误: %+v", status)
	}

	// 改设计源字节 → gate 关（design_hash_mismatch；非 legacy 绑定）。
	if err := os.WriteFile(designPath, append(designData, []byte("# changed\n")...), 0o644); err != nil {
		t.Fatalf("改设计源: %v", err)
	}
	status, err = service.Status(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("Status（改字节）: %v", err)
	}
	if status.HashMatch || status.Problem != "design_hash_mismatch" || status.LegacyBindingNeedsRebind {
		t.Fatalf("设计源改动后 gate 应关 + design_hash_mismatch: %+v", status)
	}
}

// TestLegacyDocumentBindingAdvisoryAndRebind（609-F 修订口径）：旧文档绑定
// （document/缺 source_kind）document_sha256 匹配 → bound+hash_match+gate 开；
// legacy_binding_needs_rebind 降为 advisory（文案披露、不挡面板）；显式重绑设计源后
// advisory=false 且 source_kind=design（回执披露写前旧值）。
func TestLegacyDocumentBindingAdvisoryAndRebind(t *testing.T) {
	service := newFixtureService()
	projectPath, projectUUID := fixtureProject(t)
	docPath, _ := writeFixture(t, nil)
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("ResolveAgentRoot: %v", err)
	}

	// ① 显式加载旧文档：可加载（legacy 标记）；binding=document 但 gate 开（advisory 提示）。
	receipt, err := service.Load(projectPath, projectUUID, docPath)
	if err != nil {
		t.Fatalf("Load（旧文档）: %v", err)
	}
	if receipt.SourceKind != SourceKindDocument || !receipt.Legacy {
		t.Fatalf("旧文档加载须标 legacy/document: %+v", receipt)
	}
	status, err := service.Status(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("Status（旧文档绑定）: %v", err)
	}
	if !status.Bound || !status.HashMatch {
		t.Fatalf("旧文档绑定 document_sha256 匹配须 bound+hash_match（gate 开）: %+v", status)
	}
	if status.Problem != "" {
		t.Fatalf("旧格式绑定 advisory 不得挡 gate（problem 须空）: %+v", status)
	}
	if !status.LegacyBindingNeedsRebind || status.LegacyBindingAdvisory == "" {
		t.Fatalf("旧格式绑定须给 advisory（flag+文案）: %+v", status)
	}

	// ② 把绑定改写成迁移前旧 JSON（无 source_kind/design_sha256）→ 兼容读，仍 legacy。
	oldRow := readBindingJSON(t, agentRoot)
	delete(oldRow, "source_kind")
	delete(oldRow, "design_sha256")
	oldJSON, err := json.MarshalIndent(oldRow, "", "  ")
	if err != nil {
		t.Fatalf("旧绑定序列化: %v", err)
	}
	if err := os.WriteFile(BindingPath(agentRoot), append(oldJSON, '\n'), 0o600); err != nil {
		t.Fatalf("写迁移前旧绑定: %v", err)
	}
	if _, bound, err := LoadBinding(agentRoot); err != nil || !bound {
		t.Fatalf("迁移前旧 binding 必须能兼容读（bound=%v err=%v）", bound, err)
	}
	status, err = service.Status(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("Status（迁移前旧绑定）: %v", err)
	}
	if !status.Bound || !status.HashMatch || status.Problem != "" {
		t.Fatalf("迁移前旧绑定 document_sha256 匹配须 gate 开: %+v", status)
	}
	if !status.LegacyBindingNeedsRebind || status.SourceKind != BindingSchemaKindLegacy || status.LegacyBindingAdvisory == "" {
		t.Fatalf("迁移前旧绑定须 advisory 披露（不挡 gate）: %+v", status)
	}

	// ③ 显式重绑：Load 设计源（写新绑定，回执披露旧值；不静默改写）。
	designPath := writeDesignFixture(t)
	rebound, err := service.Load(projectPath, projectUUID, designPath)
	if err != nil {
		t.Fatalf("重绑设计源: %v", err)
	}
	if !rebound.ReboundFromLegacy || rebound.PreviousSourceKind != BindingSchemaKindLegacy {
		t.Fatalf("重绑回执须披露写前旧值: %+v", rebound)
	}
	if rebound.PreviousDocumentSHA256 == "" {
		t.Fatalf("重绑回执须带旧 document_sha256: %+v", rebound)
	}
	status, err = service.Status(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("Status（重绑后）: %v", err)
	}
	if !status.Bound || !status.HashMatch || status.LegacyBindingNeedsRebind || status.LegacyBindingAdvisory != "" || status.Problem != "" || status.SourceKind != SourceKindDesign {
		t.Fatalf("重绑后 gate 应开且 advisory 清空（design + hash match）: %+v", status)
	}
}

// TestBindingDesignValidation：design 绑定缺 design_sha256/非法 source_kind = fail-closed。
func TestBindingDesignValidation(t *testing.T) {
	projectPath, projectUUID := fixtureProject(t)
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("ResolveAgentRoot: %v", err)
	}
	base := Binding{
		LessonID:     "fixture-design",
		SourceKind:   BindingSourceKindDesign,
		Source:       BindingSourceLoaded,
		BoundAt:      "2026-12-04T00:00:00Z",
		DocumentPath: "design.v2.yaml",
	}
	if err := SaveBinding(agentRoot, base); err == nil {
		t.Fatal("design 绑定缺 design_sha256 应拒绝写入")
	} else {
		assertLessonErrorCode(t, err, ErrCodeInvalidInput)
	}
	badKind := base
	badKind.SourceKind = "design_v4"
	badKind.DesignSHA256 = strings.Repeat("a", 64)
	if err := SaveBinding(agentRoot, badKind); err == nil {
		t.Fatal("source_kind 闭集外应拒绝写入")
	} else {
		assertLessonErrorCode(t, err, ErrCodeInvalidInput)
	}
}

// TestCreateDesignSource：新建乐局选设计源 → 绑定 source_kind=design + 回执 21/单步摘要。
func TestCreateDesignSource(t *testing.T) {
	designPath := writeDesignFixture(t)
	projectsDir := t.TempDir()
	t.Setenv(projectsDirEnv, projectsDir)
	creator := &fakeCreator{}
	service := NewService(Options{Creator: creator})
	receipt, err := service.Create(context.Background(), CreateRequest{DocumentPath: designPath})
	if err != nil {
		t.Fatalf("Create（设计源）: %v", err)
	}
	if receipt.SourceKind != SourceKindDesign || receipt.Legacy {
		t.Fatalf("设计源 create 回执错误: %+v", receipt)
	}
	if len(creator.calls) != 1 {
		t.Fatalf("create 应调建工程缝 1 次，got %d", len(creator.calls))
	}
	agentRoot, err := ResolveAgentRoot(receipt.ProjectPath, receipt.ProjectUUID)
	if err != nil {
		t.Fatalf("ResolveAgentRoot（新工程）: %v", err)
	}
	binding, bound, err := LoadBinding(agentRoot)
	if err != nil || !bound {
		t.Fatalf("新工程绑定缺失: bound=%v err=%v", bound, err)
	}
	if binding.SourceKind != BindingSourceKindDesign || !isSHA256Hex(binding.DesignSHA256) {
		t.Fatalf("新工程绑定须 design + design_sha256: %+v", binding)
	}
	if binding.LegacyNeedsRebind() {
		t.Fatalf("设计源绑定不应要求重绑: %+v", binding)
	}
}
