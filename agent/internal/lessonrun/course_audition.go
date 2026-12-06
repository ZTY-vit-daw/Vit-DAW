package lessonrun

// 608 LEGAME-AUDITION-COURSE-WIRING-1（S4）：课程材料试听 ref→真实源解析缝。
//
// 课程面板不再调 510 wav 材料面（audition.play_material）；chat 的
// /agent/lesson/audition/play_ref 端点经本方法拿「这个 ref 的真实文件」：
//
//	MIDI 优先（材料目录 assets/midi/*.mid；v1 沿 superseded_by 链取现役条目）
//	→ 无 MIDI 用音频 audio_clip（材料 wav manifest 映射）
//	→ 都无 = course_audition_source_missing（fail-honest 404；不猜、不造源）。
//
// 窗口（bars/秒）不在此缝换算：payload 已按材料目录 demo 速度把读数小节窗
// 折成 start_seconds/duration_seconds（592 同源），前端原样携带，端点再交
// auditionnode。本方法只做只读解析，零工程写、零渲染。

import (
	"strings"

	"vit-daw-agent/internal/lessonbank"
)

// ErrCodeCourseAuditionSourceMissing 是课程材料试听 ref 无可用真实源（608 S4）。
const ErrCodeCourseAuditionSourceMissing = "course_audition_source_missing"

// ResolveCourseAuditionSource 解析课程材料试听 ref → 真实源（MIDI 优先，音频兜底）。
// bank 未就绪/ref 无源均如实报错（不返回空源冒充可听）。
func (e *Engine) ResolveCourseAuditionSource(ref string) (lessonbank.CourseAuditionSource, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return lessonbank.CourseAuditionSource{}, errf(ErrCodeInvalidInput, "材料试听缺 ref（不猜材料）")
	}
	loaded, err := e.ensureBank()
	if err != nil {
		return lessonbank.CourseAuditionSource{}, err
	}
	source, ok := lessonbank.ResolveCourseAuditionSource(
		ref,
		loaded.MaterialMidi,
		loaded.WavAudio,
		lessonbank.MaterialMIDIDir(e.materialCatalogPath),
	)
	if !ok {
		return lessonbank.CourseAuditionSource{}, errf(
			ErrCodeCourseAuditionSourceMissing,
			"材料 ref %q 既无 MIDI 资产也无音频渲染件（材料目录/manifest 缺映射；fail-honest，不猜、不用 wav 捷径）",
			ref,
		)
	}
	return source, nil
}
