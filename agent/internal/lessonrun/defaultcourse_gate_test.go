package lessonrun

// 621 LESSON-DEFAULTCourse-RETIRE-1 门禁（S6）：
//  1. Options.Course == nil 时 Start 显式失败 course_unavailable（不得静默回落）；
//  2. 生产 .go（非 _test.go）中 DefaultCourse 零调用/零定义（终态检查；本测试为
//     仓库级断言，防止退场对象被无声引回生产路径）。

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestStartWithNilCourseFailsCourseUnavailable：课程配置未注入 = 构造错误；
// Start 不建会话、不下预置命令，返回稳定错误码 course_unavailable 与可读原因。
func TestStartWithNilCourseFailsCourseUnavailable(t *testing.T) {
	engine := NewEngine(Options{})
	receipt, err := engine.Start(filepath.Join(t.TempDir(), "proj.vit"), "uuid-nil-course", "")
	if receipt != nil || err == nil {
		t.Fatalf("nil Course 时 Start 必须失败且无回执，got receipt=%+v err=%v", receipt, err)
	}
	var lessonErr *Error
	if !errors.As(err, &lessonErr) {
		t.Fatalf("期望 lessonrun.Error，got %T: %v", err, err)
	}
	if lessonErr.Code != ErrCodeCourseUnavailable {
		t.Fatalf("错误码 = %q, want %q", lessonErr.Code, ErrCodeCourseUnavailable)
	}
	if !strings.Contains(lessonErr.Message, "课程配置未注入") || !strings.Contains(lessonErr.Message, "DefaultCourse") {
		t.Fatalf("错误消息须说明课程配置未注入（旧缺省课程已退场），got %q", lessonErr.Message)
	}
}

// TestProductionGoHasNoDefaultCourseCalls：生产 .go（非 _test.go）中
// `DefaultCourse(` 调用 / `lessonrun.DefaultCourse` 选择器 / `func DefaultCourse`
// 定义均零命中（说明性字符串/注释不在门禁范围；退场对象不得被真正引用）。
func TestProductionGoHasNoDefaultCourseCalls(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	agentRoot := filepath.Join(filepath.Dir(file), "..", "..")
	pattern := regexp.MustCompile(`DefaultCourse\s*\(|lessonrun\.DefaultCourse|func DefaultCourse`)
	var offenders []string
	err := filepath.WalkDir(agentRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			name := entry.Name()
			if name == "node_modules" || name == ".git" || strings.HasPrefix(name, ".") && name != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if pattern.Match(data) {
			rel, relErr := filepath.Rel(agentRoot, path)
			if relErr != nil {
				rel = path
			}
			offenders = append(offenders, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("扫描生产 .go 失败: %v", err)
	}
	if len(offenders) > 0 {
		t.Fatalf("生产 .go 仍引用已退场的 DefaultCourse（%d 个文件）: %v", len(offenders), offenders)
	}
}
