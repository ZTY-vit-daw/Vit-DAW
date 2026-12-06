package chat

// 566 EDITOR-GENERIC-PALETTE-1 A 接线单测（lead 批准的 chat 域最小越域）：
// 证明乐局文档 answer 块经 chat 装配注入 → lessonrun 步配置 → StepView
// answer_grid/answer_durations 透传（EnterStep review 回执读取，不启真栈）。
// 覆盖：声明值透传（JSON 键在场）、未声明步两键缺席、无 answer 块文档=缺省。

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/legameassembly"
	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonrun"
)

// answerWireDocBlock 是注入到夹具 s13 的 answer 块（与仓库文档 answer 放法同型）。
const answerWireDocBlock = `      answer:
        grid: eighth
        durations: [quarter, eighth]
`

// copyDirTree 递归复制目录（chat 测试夹具：复用 lessondoc 包内 21 步夹具文档，
// 只在副本上注入 answer 块，不写源码树）。
func copyDirTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(src, path)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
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
		t.Fatalf("复制夹具目录 %s: %v", src, err)
	}
}

// lessonAnswerWireFixture 造隔离工程 + 合法 21 步文档（经 env 让 New() 装配时
// 读同一份文档；文档校验通过才注入），落一份可 review 的会话夹具。
func lessonAnswerWireFixture(t *testing.T, withAnswer bool) (*Server, string, string) {
	t.Helper()
	root := t.TempDir()
	docDir := filepath.Join(root, "unit2")
	copyDirTree(t, filepath.Join("..", "lessondoc", "testdata"), docDir)
	docPath := filepath.Join(docDir, lessondoc.DocumentFileName)
	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("读夹具文档: %v", err)
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if withAnswer {
		injected := strings.Replace(text, "      window: [0, 8]\n", "      window: [0, 8]\n"+answerWireDocBlock, 1)
		if injected == text {
			t.Fatal("夹具注入点未命中（window: [0, 8]）")
		}
		text = injected
	}
	if err := os.WriteFile(docPath, []byte(text), 0o644); err != nil {
		t.Fatalf("写文档夹具: %v", err)
	}
	t.Setenv("VIT_LESSON_DOCUMENT_PATH", docPath)
	// 609-F：装配缺省已切设计源；本文件断言的是「旧文档答案约束经 document 来源装配」
	// 路径，显式开启 document 来源（行为与 609-F 前逐项一致）。
	t.Setenv("VIT_LESSON_ASSEMBLY_SOURCE", "document")
	server := newChatServerForTest(t, nil, nil, nil)
	if server.lessonRun == nil {
		t.Fatal("lesson engine 未装配")
	}
	projectPath := filepath.Join(root, "answer-wire.vit")
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	projectUUID := "vitproj_lesson_answer_wire_0001"
	agentRoot, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("解析 agent 根: %v", err)
	}
	st, err := lessonrun.NewSession(lessonUnit2CourseFromBridge(t), projectUUID, "conv-answer-wire", time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		t.Fatalf("建会话夹具: %v", err)
	}
	if err := lessonrun.SaveSession(agentRoot, st); err != nil {
		t.Fatalf("落盘会话夹具: %v", err)
	}
	return server, projectPath, projectUUID
}

// TestLessonDocumentAnswerConstraintsReachStepView：文档 answer 块经 chat 装配
// 注入后，EnterStep review 回执 StepView 带 answer_grid/answer_durations；未
// 声明步两键缺席（omitempty）。
func TestLessonDocumentAnswerConstraintsReachStepView(t *testing.T) {
	server, projectPath, projectUUID := lessonAnswerWireFixture(t, true)

	receipt, err := server.lessonRun.EnterStep(projectPath, projectUUID, "s13_form_free_curve", "review")
	if err != nil {
		t.Fatalf("EnterStep(review): %v", err)
	}
	if receipt.Step.AnswerGrid != "eighth" {
		t.Fatalf("StepView.answer_grid = %q, want eighth（文档 answer.grid 未透传）", receipt.Step.AnswerGrid)
	}
	wantDurations := []string{"quarter", "eighth"}
	if !reflect.DeepEqual(receipt.Step.AnswerDurations, wantDurations) {
		t.Fatalf("StepView.answer_durations = %v, want %v", receipt.Step.AnswerDurations, wantDurations)
	}
	data, err := json.Marshal(receipt.Step)
	if err != nil {
		t.Fatalf("marshal StepView: %v", err)
	}
	if !strings.Contains(string(data), `"answer_grid":"eighth"`) || !strings.Contains(string(data), `"answer_durations":["quarter","eighth"]`) {
		t.Fatalf("StepView JSON 应带 answer_grid/answer_durations: %s", data)
	}

	// 未声明 answer 的步：两键缺席（缺省十六分口径，行为不变）。
	other, err := server.lessonRun.EnterStep(projectPath, projectUUID, "s14_form_flat_line", "review")
	if err != nil {
		t.Fatalf("EnterStep(review s14): %v", err)
	}
	otherData, err := json.Marshal(other.Step)
	if err != nil {
		t.Fatalf("marshal StepView s14: %v", err)
	}
	if strings.Contains(string(otherData), "answer_grid") || strings.Contains(string(otherData), "answer_durations") {
		t.Fatalf("未声明作答约束的步不应出现两键: %s", otherData)
	}
}

// TestLessonDocumentWithoutAnswerLeavesStepViewDefault：文档无 answer 块（旧
// 文档）→ 注入为空、StepView 不带两键（编辑器/判分走缺省十六分）。
func TestLessonDocumentWithoutAnswerLeavesStepViewDefault(t *testing.T) {
	server, projectPath, projectUUID := lessonAnswerWireFixture(t, false)
	receipt, err := server.lessonRun.EnterStep(projectPath, projectUUID, "s13_form_free_curve", "review")
	if err != nil {
		t.Fatalf("EnterStep(review): %v", err)
	}
	if receipt.Step.AnswerGrid != "" || len(receipt.Step.AnswerDurations) != 0 {
		t.Fatalf("无 answer 块时 StepView 应为缺省（空），got grid=%q durations=%v", receipt.Step.AnswerGrid, receipt.Step.AnswerDurations)
	}
}

// lessonUnit2CourseFromBridge 返回 unit2 课程骨架（621 S6：课来自装配桥 document 旧路径
// 产物，测试不再依赖 lessonrun 生产缺省课程）。
func lessonUnit2CourseFromBridge(t *testing.T) *lessonrun.CourseConfig {
	t.Helper()
	docPath := filepath.Join(lessonPkgDir(t), "..", "..", "..", "coord", "lesson-designs", "music-creation-unit2", "lesson-document.v0.yaml")
	abs, err := filepath.Abs(docPath)
	if err != nil {
		t.Fatalf("lesson document path abs: %v", err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Skipf("unit2 课程文档不在卷（%v），装配桥课程夹具跳过", err)
	}
	assembly, err := legameassembly.AssembleFromDocument(legameassembly.Inputs{DocumentPath: abs})
	if err != nil || assembly == nil || assembly.Course == nil || len(assembly.Course.Steps) == 0 {
		t.Fatalf("document 装配桥课程不可用: assembly=%+v err=%v", assembly, err)
	}
	return assembly.Course
}
