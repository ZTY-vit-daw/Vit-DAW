package legameassembly

// 旧路径装配（609-D v3 重启：黄金门旧路径一侧 + chat 默认来源）：
// 课程文档 vit.lesson_document.v0 + 装配桥课程骨架 documentCourse() → Assembly。
//
// 行为与 609-D 抽取前 chat/server.go 装配段逐项一致：文档读/解析/校验失败=不注入
// 三组内容（讲稿面缺席，不阻断开课）；课程配置=documentCourse()；题目绑定留空
// （引擎按题库惰性派生，见 lessonrun.Engine.ensureBank）；资源锚原样透传。

import (
	"fmt"
	"os"
	"path/filepath"

	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonrun"
)

// AssembleFromDocument 按课程文档装配（旧路径）。文档缺失/不可读/解析失败/
// 校验失败返回 error（调用侧按既有「不注入、不阻断开课」语义处理）。
func AssembleFromDocument(in Inputs) (*Assembly, error) {
	if in.DocumentPath == "" {
		return nil, fmt.Errorf("legameassembly: document 来源缺课程文档路径")
	}
	data, err := os.ReadFile(in.DocumentPath)
	if err != nil {
		return nil, fmt.Errorf("legameassembly: 课程文档读取失败 path=%s: %w", in.DocumentPath, err)
	}
	doc, err := lessondoc.ParseDocument(data)
	if err != nil {
		return nil, fmt.Errorf("legameassembly: 课程文档解析失败 path=%s: %w", in.DocumentPath, err)
	}
	if _, err := lessondoc.ValidateDocument(doc, filepath.Dir(in.DocumentPath)); err != nil {
		return nil, fmt.Errorf("legameassembly: 课程文档校验失败 path=%s: %w", in.DocumentPath, err)
	}

	course := documentCourse() // 621 S6：课程骨架由装配桥持有（lessonrun 生产包已退场旧缺省课程）
	teachBodies := doc.TeachBodies()
	// FIX-AUDITION-CLICK-PER-AUDITION-1：课程文档 teach.audition 无逐条 click 词汇 →
	// effective 值=该步 click_enabled（与设计源桥同口径：旧文档缺省继承节点）。
	applyDocumentAuditionClick(teachBodies, course)
	return &Assembly{
		Source:         SourceDocument,
		LessonID:       course.LessonID,
		Course:         course,
		TeachBodies:    teachBodies,
		ExerciseBodies: doc.ExerciseBodies(),
		AnswerBodies:   doc.AnswerBodies(),
		Anchors: Anchors{
			Source:         SourceDocument,
			SourcePath:     slashPath(in.DocumentPath),
			Bank:           slashPath(in.BankPath),
			Corpus:         slashPaths(in.CorpusPaths),
			SeedManifest:   slashPath(in.SeedManifestPath),
			VersionBPreset: in.VersionBPreset,
		},
	}, nil
}

// applyDocumentAuditionClick 给旧文档讲稿试听条目补 effective click（=所属步
// click_enabled）与 click_locked=false（旧文档无 locks 词汇，一律可切换；显式
// false 让面板区分「未锁定」与「旧载荷不知道」）。未在课程骨架里的步/已显式声明
// 的条目不动（不猜、不覆盖）。
func applyDocumentAuditionClick(bodies map[string]lessonrun.TeachBody, course *lessonrun.CourseConfig) {
	if len(bodies) == 0 || course == nil {
		return
	}
	clickByStep := make(map[string]bool, len(course.Steps))
	for i := range course.Steps {
		clickByStep[course.Steps[i].StepID] = course.Steps[i].ClickEnabled
	}
	for stepID, body := range bodies {
		click, ok := clickByStep[stepID]
		if !ok || len(body.Audition) == 0 {
			continue
		}
		for k := range body.Audition {
			entry := &body.Audition[k]
			if entry.Click == nil {
				value := click
				entry.Click = &value
			}
			if entry.ClickLocked == nil {
				locked := false
				entry.ClickLocked = &locked
			}
		}
		bodies[stepID] = body
	}
}

// slashPaths 批量可读化（保持顺序；空表 nil）。
func slashPaths(paths []string) []string {
	if len(paths) == 0 {
		return nil
	}
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		out = append(out, slashPath(p))
	}
	return out
}
