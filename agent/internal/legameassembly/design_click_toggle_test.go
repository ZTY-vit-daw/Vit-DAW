package legameassembly

// FEAT-AUDITION-CLICK-TOGGLE-1：设计节点 locks 含 metronome → 课程步/讲稿试听
// click_locked（只读锁定披露）；旧 document 路径=false。
//
// 口径：`locks: [metronome]` 是作者锁定本步节拍器——试听卡开关禁用、显示
// 「本步固定」、运行期不得发 set_click 切换；装配桥只搬运锁定事实，不改变
// click 真值计算（effective click 仍按 auditions[].click / 节点 click_enabled）。

import (
	"testing"

	"vit-daw-agent/internal/legamedesign"
	"vit-daw-agent/internal/lessonrun"
)

// TestBuildCourseClickLocked 节点 locks 含 metronome → StepConfig.ClickLocked 与
// TeachAudition.ClickLocked 同时为 true；无锁=false。
func TestBuildCourseClickLocked(t *testing.T) {
	cases := []struct {
		name  string
		locks []string
		want  bool
	}{
		{"no-locks", nil, false},
		{"other-locks", []string{"instrument", "fx"}, false},
		{"metronome", []string{"metronome"}, true},
		{"metronome-with-others", []string{"fx", "metronome", "tempo"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := clickDesign(designClickBool(true), []legamedesign.Audition{auditionEntry(nil)})
			d.Flow.Nodes[0].Locks = tc.locks
			course, err := buildCourse(d, buildMaterialIndex(d))
			if err != nil {
				t.Fatalf("buildCourse: %v", err)
			}
			if len(course.Steps) != 1 || course.Steps[0].ClickLocked != tc.want {
				t.Fatalf("StepConfig.ClickLocked=%v，want %v", course.Steps[0].ClickLocked, tc.want)
			}
			body, err := buildTeachBody(d, &d.Flow.Nodes[0], buildMaterialIndex(d))
			if err != nil {
				t.Fatalf("buildTeachBody: %v", err)
			}
			if body == nil || len(body.Audition) != 1 {
				t.Fatalf("试听条目须 1 条，got %+v", body)
			}
			entry := body.Audition[0]
			if entry.ClickLocked == nil || *entry.ClickLocked != tc.want {
				t.Fatalf("TeachAudition.ClickLocked=%v，want %v（锁定事实必须逐条下发）", entry.ClickLocked, tc.want)
			}
			// 锁定不改变 effective click（锁定的是「不可切换」，不是值）。
			if entry.Click == nil || !*entry.Click {
				t.Fatalf("锁定节点的 effective click 仍应为节点值 true，got %+v", entry.Click)
			}
		})
	}
}

// TestDocumentPathClickLockedFalse 旧课程文档路径没有 locks 词汇 → 一律 false
//（click_locked 仍显式下发，避免前端把「不知道」当锁定）。
func TestDocumentPathClickLockedFalse(t *testing.T) {
	bodies := map[string]lessonrun.TeachBody{
		"s1": {Audition: []lessonrun.TeachAudition{{Ref: "pitch-repeat-v2"}}},
	}
	course := &lessonrun.CourseConfig{Steps: []lessonrun.StepConfig{
		{StepID: "s1", ClickEnabled: true},
	}}
	applyDocumentAuditionClick(bodies, course)
	entry := bodies["s1"].Audition[0]
	if entry.Click == nil || !*entry.Click {
		t.Fatalf("document 路径 click 须=步 click true，got %+v", entry.Click)
	}
	if entry.ClickLocked == nil || *entry.ClickLocked {
		t.Fatalf("document 路径 click_locked 须显式 false，got %+v", entry.ClickLocked)
	}
}
