package legamedesign

// 514 LESSON-PRESET-1 / M-6：新课程（lesson 线，模拟课 music-creation-unit2）
// 闭包登记表钉死测试。登记按课程各给一张表（v0 结构沿用）；first-course
// 表不动（its 编译路径由 compile_test.go 既有 pin 覆盖）。

import (
	"reflect"
	"testing"
)

// 新课程 tempo-and-meter 域：first-course 三命令（+拍号表工具）。
// set_time_signature（375 KERNEL-TIMESIG-1 单值）与 set_time_signature_table
// （490 AGENT-TIMESIG-TABLE-1 整表）是 A2 进题切拍号的命令面；缺登记时
// required 能力编译即 E-CAP——本测试把「拍号表工具在域内」钉死，防登记回退。
func TestLessonCourseBridgeMeterDomain(t *testing.T) {
	bridge := LessonCourseCapabilityBridge()
	got, ok := bridge.Closures["tempo-and-meter"]
	if !ok {
		t.Fatalf("lesson 课程闭包表缺 tempo-and-meter 域")
	}
	want := []string{"set_tempo", "set_time_signature", "set_time_signature_table"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lesson tempo-and-meter=%v, want %v", got, want)
	}
}

// 其余域沿用 first-course 登记（同一课程设计源；增补只进 tempo-and-meter）：
// 逐域与 FirstCourseCapabilityBridge 对齐，防两表漂移。
func TestLessonCourseBridgeMirrorsFirstCourseOutsideMeterDomain(t *testing.T) {
	first := FirstCourseCapabilityBridge()
	lesson := LessonCourseCapabilityBridge()
	if len(first.Closures) != len(lesson.Closures) {
		t.Fatalf("域数漂移: first=%d lesson=%d", len(first.Closures), len(lesson.Closures))
	}
	for domain, closures := range first.Closures {
		if domain == "tempo-and-meter" {
			continue
		}
		if !reflect.DeepEqual(lesson.Closures[domain], closures) {
			t.Fatalf("域 %q 与 first-course 漂移: lesson=%v first=%v", domain, lesson.Closures[domain], closures)
		}
	}
}

// 新课程表经 T-17 writeBoundary 产生合法 allow（排序去重），且拍号命令面
// 进 allow；不产生 E 诊断。
func TestLessonCourseBridgeWriteBoundary(t *testing.T) {
	required := true
	d := &Design{CapabilityRequests: []CapabilityRequest{
		{ID: "tempo-and-meter", Required: &required},
	}}
	rep := newReport()
	allow := LessonCourseCapabilityBridge().writeBoundary(d, rep)
	if rep.HasErrors() {
		t.Fatalf("writeBoundary E 诊断: %+v", rep.Diagnostics())
	}
	wantAllow := []string{"set_tempo", "set_time_signature", "set_time_signature_table"}
	if !reflect.DeepEqual(allow, wantAllow) {
		t.Fatalf("allow=%v, want %v", allow, wantAllow)
	}
}
