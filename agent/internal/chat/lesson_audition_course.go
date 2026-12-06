package chat

// 608 LEGAME-AUDITION-COURSE-WIRING-1（S4）：课程材料试听切 DAW runtime。
//
// 课程面板（讲解/题面/参照/实践三原旋律）不再调 510 wav 材料面
// audition.play_material；改走本文件的新端点族：
//
//	POST /agent/lesson/audition/play_ref   （legame 别名 /agent/legame/audition/course）
//	POST /agent/lesson/audition/stop_ref
//	POST /agent/lesson/audition/status_ref
//
// 服务端按 ref 经 lessonrun.Engine.ResolveCourseAuditionSource 解析真实源：
//   - MIDI 优先：材料目录 assets/midi/<name>.mid / 既有 ref→MIDI 映射（v1 沿
//     superseded_by 取现役条目）→ import_midi_to_track + 课程默认乐器（613-D：
//     Juicy SF + GeneralUser GS；节奏例→Power 原声鼓组 128/16，其余→默认钢琴 0/2；渲染链见
//     course_instruments.go，失败 fail-honest 不回落 Surge、不静音）；
//   - 无 MIDI 用音频：材料 wav manifest 映射 → import_media_to_track（audio_clip，
//     无乐器）；
//   - 都无 → 404 course_audition_source_missing（fail-honest，不猜、不造源）。
// 装配/播放复用 607 S3b auditionnode（add_track→rename_track→import→instrument/
// FX→transport），窗口取前端 payload 的 start_seconds/duration_seconds（bars→秒
// 已由 lessonbank 592 折算；缺省整条）；**不写临时侧车、不渲染 wav、零
// start_render / 零 audition.play_material**。
// 旧 /agent/lesson/audition/{play,stop,status}_material 端点保留为 legacy
// （成曲两版 s19 对照用；S4b 再切同轨 A/B），课程材料试听不再调它。
// 状态按 ref 隔离；同一时刻只允许一条课程材料试听在响（交叉起播如实披露
// interrupted_session_id）；play 回执沿用 518 线形状（status/command/session），
// 前端三态/区间披露/失败直显语义不变。
//
// FIX-AUDITION-EXCLUSIVE-1（用户 2026-12-05 01:39 手测：第二个试听与第一个 clip
// 叠加）：课程 ref 与 legacy /agent/legame/audition/material（按 target.Key 隔离，
// 两条不同材料也会各自起播）共用**同一条工程 transport**；只停 transport 不会让
// 旧 clip 轨消失——下一个试听从 0 秒 seek+play 时旧轨仍与新材料同刻出声。
// 修复=全局单一活动试听（最后激活者赢）：
//   - 新起播先停掉所有其它活动会话（课程 ref / legacy 材料，任意 key），只下发一次
//     stop（stop→transport_clear_loop）并把被接管会话翻 stopped；
//   - 轨级互斥：起播前把其它试听轨静音、当前轨取消静音（set_mute；见
//     silenceOtherAuditionTracks），停止时恢复可闻；
//   - stop_ref / legacy stop 之后全局静音（所有课程+材料会话翻 stopped）。
// 节拍器口径（FIX-AUDITION-CLICK-PER-AUDITION-1，用户 2026-12-06 裁定）：click 是
// 节点/试听属性，不是全局一开全关。effective click 由装配层算好（design
// auditions[].click 有值用值，缺省继承节点 click_enabled）随 teach/payload 到前端；
// 前端原样放进 play_ref 的 click 字段（运行期只读、面板不出切换按钮）。服务端优先
// 用请求值，缺省回退本次步已知 click（老请求兼容），两者都未知=零命令（不猜）。
// 停止/被接管/切步恢复该步值；answer/practice 返听口径不变（仍临时静音）。
//
// FIX-AUDITION-ANSWER-1（用户 2026-12-05 14:36：实践一「试听自己写的」与课程试听
// 会叠加）：answer 返听（/agent/legame/audition/answer）此前不在全局互斥里——它不
// 停课程/材料，课程/材料起播也不停它。现在三类试听（课程 ref / legacy 材料 /
// answer 返听）共用**同一个「最后激活者赢」协调**，双向：
//   - answer 起播前停课程/材料（transport+状态），并静音其材料试听轨；
//   - 课程/材料起播前停 answer 返听（transport+状态），不碰学生编辑内容；
//   - 三类 stop 之后全局翻 stopped（含 answer 状态），恢复本卡改过的轨静音。
// 答题轨 mute/solo 口径单独定（不照搬「材料试听·」轨策略）：课程/材料试听期间只
// 临时静音**当前可闻**的学生作答轨（闭集「答题一/二/三/鼓」）并记进会话状态，停止
// 时按记录恢复；answer 返听不改作答轨静音态（它是学生作答轨，停止以 transport +
// 状态为准）。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"vit-daw-agent/internal/auditionnode"
	"vit-daw-agent/internal/lessonbank"
	"vit-daw-agent/internal/lessonpreset"
	"vit-daw-agent/internal/lessonrun"
)

// courseAuditionResolver 是课程材料试听 ref→真实源的解析缝（生产=*lessonrun.Engine；
// 零栈测试注入 fake）。
type courseAuditionResolver interface {
	ResolveCourseAuditionSource(ref string) (lessonbank.CourseAuditionSource, error)
}

// courseAuditionState 是单条课程材料试听状态（按 ref 键隔离）。
type courseAuditionState struct {
	Ref               string
	SessionID         string
	Context           string
	SourceKind        string
	FilePath          string
	TrackID           string
	ClipID            string
	InstrumentID      string
	ParamsVerified    int
	StartSeconds      float64
	EndSeconds        float64
	RequestedStart    float64
	RequestedDuration float64
	ClipLengthSeconds float64
	IsPlaying         bool
	PositionSec       float64
	StartedAt         time.Time
	Commands          []string
	// 613-D 课程默认音色（Juicy SF + GeneralUser GS）诊断面：装载结果/首个音色名/
	// 解析后的音色库绝对路径/补丁缓存命中；bank/preset 为实际下发的音色号。
	InstrumentBank    int
	InstrumentPreset  int
	SoundFontLoaded   bool
	SoundFontPath     string
	ProgramNameSample string
	SoundFontCacheHit bool
	// MutedAnswerTracks 是本次课程试听期间临时静音的学生作答轨 id（FIX-AUDITION-
	// ANSWER-1：答题轨单独口径——只静音当前可闻的作答轨，stop/被接管时按此恢复）。
	MutedAnswerTracks []string
	// ClickEnabled 是本次试听的 effective 节拍器真值（FIX-AUDITION-CLICK-PER-
	// AUDITION-1；known=false 时 nil=来源未定，回执不披露）。
	ClickEnabled *bool
}

type courseAuditionRequest struct {
	SessionID       string   `json:"session_id"`
	Ref             string   `json:"ref"`
	MaterialID      string   `json:"material_id,omitempty"`
	Context         string   `json:"context,omitempty"` // teach|practice|reference|versions（回执披露）
	StartSeconds    *float64 `json:"start_seconds,omitempty"`
	DurationSeconds *float64 `json:"duration_seconds,omitempty"`
	// Click 是本次试听的 effective 节拍器真值（FIX-AUDITION-CLICK-PER-AUDITION-1）：
	// 装配层算好（auditions[].click 缺省继承节点 click_enabled），前端只读原样携带；
	// 缺席=老请求 → 回退本次步已知 click。
	Click *bool `json:"click,omitempty"`
	// AudioFilePath 是 legacy 请求旧字段：容忍但**不消费**（课程试听不再走 wav
	// 捷径；源一律按 ref 解析）。
	AudioFilePath string `json:"audio_file_path,omitempty"`
}

func (s *Server) setCourseAuditionState(state courseAuditionState) {
	s.courseAuditionMu.Lock()
	defer s.courseAuditionMu.Unlock()
	if s.courseAuditions == nil {
		s.courseAuditions = map[string]courseAuditionState{}
	}
	s.courseAuditions[courseAuditionKey(state.Ref)] = state
}

func (s *Server) courseAuditionStateOf(ref string) (courseAuditionState, bool) {
	s.courseAuditionMu.Lock()
	defer s.courseAuditionMu.Unlock()
	state, ok := s.courseAuditions[courseAuditionKey(ref)]
	return state, ok
}

func (s *Server) courseAuditionStatesBySession(sessionID string) (courseAuditionState, bool) {
	s.courseAuditionMu.Lock()
	defer s.courseAuditionMu.Unlock()
	for _, state := range s.courseAuditions {
		if state.SessionID == sessionID {
			return state, true
		}
	}
	return courseAuditionState{}, false
}

func (s *Server) courseAuditionStateByRefOrSession(ref, sessionID string) (courseAuditionState, bool) {
	if strings.TrimSpace(ref) != "" {
		if state, ok := s.courseAuditionStateOf(ref); ok && (strings.TrimSpace(sessionID) == "" || state.SessionID == sessionID) {
			return state, true
		}
	}
	if strings.TrimSpace(sessionID) != "" {
		return s.courseAuditionStatesBySession(sessionID)
	}
	return courseAuditionState{}, false
}

func courseAuditionKey(ref string) string { return strings.ToLower(strings.TrimSpace(ref)) }

// latestCourseAuditionState is the B2-A FIX-FREE-STATE-HANDOFF-TARGET-1
// read-only active-session accessor: a currently playing course audition is
// preferred, otherwise the last started session. It only reads the durable
// status records — play/stop/click semantics are untouched.
func (s *Server) latestCourseAuditionState() (courseAuditionState, bool) {
	if s == nil {
		return courseAuditionState{}, false
	}
	s.courseAuditionMu.Lock()
	defer s.courseAuditionMu.Unlock()
	var playing, last courseAuditionState
	playingOK, lastOK := false, false
	for _, state := range s.courseAuditions {
		if strings.TrimSpace(state.TrackID) == "" {
			continue
		}
		if !lastOK || state.StartedAt.After(last.StartedAt) {
			last, lastOK = state, true
		}
		if state.IsPlaying && (!playingOK || state.StartedAt.After(playing.StartedAt)) {
			playing, playingOK = state, true
		}
	}
	if playingOK {
		return playing, true
	}
	return last, lastOK
}

// courseAuditionTrackPrefix 是课程/材料试听轨的显示名前缀（608 同源；轨级互斥判据）。
const courseAuditionTrackPrefix = "材料试听·"

// ---- FIX-PRACTICE-AUDITION-ADVANCE-1 / FIX-AUDITION-CLICK-PER-AUDITION-1：click 口径 ----

// rememberLessonStepClick 记录最近一次 A2 应用后的当前步 click 真值（enter_step 与
// resumed start 的 handler 调用；fresh start 未跑 A2 → forget）。
func (s *Server) rememberLessonStepClick(enabled bool) {
	s.lessonClickMu.Lock()
	s.lessonClickKnown, s.lessonClickEnabled = true, enabled
	s.lessonClickMu.Unlock()
}

// forgetLessonStepClick 清除 click 真值（fresh start 未应用 A2：未知=不猜）。
func (s *Server) forgetLessonStepClick() {
	s.lessonClickMu.Lock()
	s.lessonClickKnown, s.lessonClickEnabled = false, false
	s.lessonClickMu.Unlock()
}

// sendClickEnabled 下发 set_click 绝对设定（幂等；失败中文可读）。
func sendClickEnabled(ctx context.Context, send lessonpreset.SendFunc, enabled bool) error {
	reply, err := send(ctx, map[string]any{"cmd": "set_click", "enabled": enabled})
	if err != nil {
		return fmt.Errorf("set_click 发送失败: %w", err)
	}
	status := strings.ToLower(strings.TrimSpace(fmt.Sprint(reply["status"])))
	if status != "ok" && status != "success" {
		return fmt.Errorf("set_click 被内核拒绝: %v", reply["message"])
	}
	return nil
}

// auditionClickEffective 解析本次试听的 effective click（FIX-AUDITION-CLICK-PER-
// AUDITION-1）：请求显式值优先（前端由装配层算好的 per-audition 值原样携带，运行期
// 只读、UI 不改值）；否则用本次步 A2 已应用的 click 真值（老客户端/老请求兼容）；
// 两者都未知=known=false（不猜：不下发命令、保持节点进入态）。
func (s *Server) auditionClickEffective(requestClick *bool) (enabled, known bool) {
	if requestClick != nil {
		return *requestClick, true
	}
	s.lessonClickMu.Lock()
	defer s.lessonClickMu.Unlock()
	if s.lessonClickKnown {
		return s.lessonClickEnabled, true
	}
	return false, false
}

// applyAuditionClick 按 effective click 下发 set_click（绝对设定）：首次把 click 改成
// 非该步值时记下该步真值，供 stop/被接管/切步恢复（接管不先开后关）；known=false
// 不发命令（保持节点进入态，不猜）。
func (s *Server) applyAuditionClick(ctx context.Context, send lessonpreset.SendFunc, enabled, known bool) error {
	if !known {
		return nil
	}
	s.lessonClickMu.Lock()
	if !s.auditionClickActive {
		s.auditionClickPrev = s.lessonClickEnabled
		s.auditionClickPrevKnown = s.lessonClickKnown
		s.auditionClickActive = true
	}
	s.lessonClickMu.Unlock()
	return sendClickEnabled(ctx, send, enabled)
}

// muteClickForAnswerAudition 是 answer/practice 返听的 click 口径（本卡不改：返听仍
// 临时静音）：绝对设定 false；首次改时记下该步 click 真值供 stop/被接管/切步恢复。
func (s *Server) muteClickForAnswerAudition(ctx context.Context, send lessonpreset.SendFunc) error {
	return s.applyAuditionClick(ctx, send, false, true)
}

// restoreClickAfterAudition 解除试听临时改过的 click：恢复该步 click_enabled；真值未知=
// 不猜（不擅自打开 click）；未改过=零命令。
func (s *Server) restoreClickAfterAudition(ctx context.Context, send lessonpreset.SendFunc) error {
	s.lessonClickMu.Lock()
	if !s.auditionClickActive {
		s.lessonClickMu.Unlock()
		return nil
	}
	prev, known := s.auditionClickPrev, s.auditionClickPrevKnown
	s.auditionClickActive = false
	s.lessonClickMu.Unlock()
	if !known {
		return nil
	}
	return sendClickEnabled(ctx, send, prev)
}

// hasActiveAuditions 报告三类试听是否仍在响（或 click 仍被试听临时改过）。
// 无=切步停止路径零内核命令（正常提交不被额外 get_project_state 打扰）。
func (s *Server) hasActiveAuditions() bool {
	s.courseAuditionMu.Lock()
	coursePlaying := false
	for _, state := range s.courseAuditions {
		if state.IsPlaying {
			coursePlaying = true
			break
		}
	}
	s.courseAuditionMu.Unlock()
	if coursePlaying {
		return true
	}
	s.auditionMaterialMu.Lock()
	materialPlaying := false
	for _, state := range s.auditionMaterials {
		if state.IsPlaying {
			materialPlaying = true
			break
		}
	}
	s.auditionMaterialMu.Unlock()
	if materialPlaying {
		return true
	}
	s.auditionReturnMu.Lock()
	answerPlaying := false
	for _, state := range s.auditionReturns {
		if state.IsPlaying {
			answerPlaying = true
			break
		}
	}
	s.auditionReturnMu.Unlock()
	if answerPlaying {
		return true
	}
	s.lessonClickMu.Lock()
	clickChanged := s.auditionClickActive
	s.lessonClickMu.Unlock()
	return clickChanged
}

// StopAuditionsForAdvance 实现 lessonrun.AuditionStopper（FIX-PRACTICE-AUDITION-ADVANCE-1）：
// 切步/提交推进前全局停试听（幂等）——answer 返听/课程 ref/legacy 材料共用同一条
// transport：stop + transport_clear_loop、三类状态翻 stopped、试听轨可闻恢复、click
// 恢复该步 click_enabled。无试听在响=零命令。
func (s *Server) StopAuditionsForAdvance(lessonrun.PresetTarget) error {
	if !s.hasActiveAuditions() {
		return nil
	}
	send := s.lessonKernelSendFunc()
	if send == nil {
		return nil // 未接内核=不可能有试听在响（测试/未装配）
	}
	ctx := context.Background()
	player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
	if _, err := player.Stop(ctx); err != nil {
		return err
	}
	if err := s.restoreAuditionTrackAudibility(ctx, player); err != nil {
		return err
	}
	if muted := s.takeMutedAnswerTracks(); len(muted) > 0 {
		if err := s.restoreMutedAnswerTracks(ctx, player, muted); err != nil {
			return err
		}
	}
	s.markAllAuditionSessionsStopped()
	return s.restoreClickAfterAudition(ctx, send)
}

// answerTrackNameSet 是学生作答轨名字闭集（与 lessonpreset.AnswerTrackNames 同源）。
// 课程/legacy 试听的作答轨静音按闭集名识别，不照搬「材料试听·」前缀口径。
func answerTrackNameSet() map[string]bool {
	names := make(map[string]bool, len(lessonpreset.AnswerTrackNames))
	for _, name := range lessonpreset.AnswerTrackNames {
		names[name] = true
	}
	return names
}

// muteStudentAnswerTracks 在课程/legacy 材料试听起播前临时静音学生作答轨（答题轨
// 单独口径）：只碰名字闭集内、当前已知可闻的轨（已静音轨/进题预置静音态不动），
// keepTrackID=本次试听自己的轨（已有轨来源可能就是作答轨）不改。返回实际下发的轨
// id，记进会话状态由 restoreMutedAnswerTracks 恢复；不改学生编辑内容。
func (s *Server) muteStudentAnswerTracks(ctx context.Context, player *auditionnode.Player, keepTrackID string) ([]string, error) {
	tracks, err := player.Tracks(ctx)
	if err != nil {
		return nil, err
	}
	names := answerTrackNameSet()
	var muted []string
	for _, track := range tracks {
		if track.TrackID == keepTrackID || !names[strings.TrimSpace(track.Name)] {
			continue
		}
		if track.MuteKnown && track.Muted {
			continue // 已静音（进题预置/学生自己设的）：不重复下发，也不记入恢复表
		}
		if muteErr := player.SetTrackMute(ctx, track.TrackID, true); muteErr != nil {
			return muted, muteErr
		}
		muted = append(muted, track.TrackID)
	}
	return muted, nil
}

// mergeMutedAnswerTracks 合并作答轨静音记录（去重、保序）。重播/switch_fx 时上一次
// 记录里已静音的轨会被 muteStudentAnswerTracks 跳过（幂等），必须并回旧记录，否则
// 停止时按新记录恢复会漏掉它们、留下永久静音。
func mergeMutedAnswerTracks(records ...[]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, record := range records {
		for _, trackID := range record {
			if trackID == "" || seen[trackID] {
				continue
			}
			seen[trackID] = true
			out = append(out, trackID)
		}
	}
	return out
}

// restoreMutedAnswerTracks 按会话记录解除课程/legacy 试听期间下发的作答轨静音
//（只恢复记录内仍在工程里的轨；已可闻轨幂等跳过，已删除轨不猜不报错）。
func (s *Server) restoreMutedAnswerTracks(ctx context.Context, player *auditionnode.Player, trackIDs []string) error {
	if len(trackIDs) == 0 {
		return nil
	}
	tracks, err := player.Tracks(ctx)
	if err != nil {
		return err
	}
	present := make(map[string]auditionnode.TrackInfo, len(tracks))
	for _, track := range tracks {
		present[track.TrackID] = track
	}
	for _, trackID := range trackIDs {
		if strings.TrimSpace(trackID) == "" {
			continue
		}
		info, found := present[trackID]
		if !found {
			continue // 试听期间轨被删除/换工程：不猜、不额外下发
		}
		if info.MuteKnown && !info.Muted {
			continue // 已可闻（幂等，不重复下发）
		}
		if err := player.SetTrackMute(ctx, trackID, false); err != nil {
			return err
		}
	}
	return nil
}

// takeMutedAnswerTracks 汇总所有课程/材料会话记下的作答轨静音记录并清空（stop 后
// 全局恢复；会话状态照旧落 stopped）。返回去重后的轨 id（稳定序：按记录顺序）。
func (s *Server) takeMutedAnswerTracks() []string {
	seen := map[string]bool{}
	var out []string
	collect := func(ids []string) {
		for _, id := range ids {
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, id)
		}
	}
	s.courseAuditionMu.Lock()
	for key, state := range s.courseAuditions {
		if len(state.MutedAnswerTracks) == 0 {
			continue
		}
		collect(state.MutedAnswerTracks)
		state.MutedAnswerTracks = nil
		s.courseAuditions[key] = state
	}
	s.courseAuditionMu.Unlock()
	s.auditionMaterialMu.Lock()
	for key, state := range s.auditionMaterials {
		if len(state.MutedAnswerTracks) == 0 {
			continue
		}
		collect(state.MutedAnswerTracks)
		state.MutedAnswerTracks = nil
		s.auditionMaterials[key] = state
	}
	s.auditionMaterialMu.Unlock()
	return out
}

// hasMaterialAuditionSessions 报告本 server 是否装配过课程/材料试听轨（answer stop
// 恢复材料试听轨可闻的判据：从未装配过就不额外下发轨面只读命令，保持 answer stop
// 既有命令尾 transport_clear_loop）。
func (s *Server) hasMaterialAuditionSessions() bool {
	s.courseAuditionMu.Lock()
	courseSessions := len(s.courseAuditions)
	s.courseAuditionMu.Unlock()
	if courseSessions > 0 {
		return true
	}
	s.auditionMaterialMu.Lock()
	materialSessions := len(s.auditionMaterials)
	s.auditionMaterialMu.Unlock()
	return materialSessions > 0
}

// stopActiveAuditionSessions 实现「全局单一活动试听（最后激活者赢）」：新起播前停掉
// 所有其它活动试听——课程 ref、legacy 材料（任意 key）与 answer 返听共用同一条工程
// transport，只下发一次 stop（stop→transport_clear_loop），并把被接管会话翻 stopped
// （不拿旧状态冒充在响）。keepCourseRef/keepMaterialKey/keepAnswerKey 是本次要（重）
// 播的自身身份，不把自己当「其它」；被接管会话记下的作答轨静音一并恢复（新起播
// 会按自己的口径重新静音）。返回被接管的课程 session id（legacy/answer 无 session
// id，不披露）。
func (s *Server) stopActiveAuditionSessions(ctx context.Context, player *auditionnode.Player, keepCourseRef, keepMaterialKey, keepAnswerKey string) (string, error) {
	var courseOthers []courseAuditionState
	s.courseAuditionMu.Lock()
	for key, state := range s.courseAuditions {
		if !state.IsPlaying {
			continue
		}
		if keepCourseRef != "" && key == courseAuditionKey(keepCourseRef) {
			continue
		}
		courseOthers = append(courseOthers, state)
	}
	s.courseAuditionMu.Unlock()
	var materialOthers []legameAuditionMaterialState
	s.auditionMaterialMu.Lock()
	for key, state := range s.auditionMaterials {
		if !state.IsPlaying {
			continue
		}
		if keepMaterialKey != "" && key == keepMaterialKey {
			continue
		}
		materialOthers = append(materialOthers, state)
	}
	s.auditionMaterialMu.Unlock()
	type answerOther struct {
		key   string
		state legameAuditionReturnState
	}
	var answerOthers []answerOther
	s.auditionReturnMu.Lock()
	for key, state := range s.auditionReturns {
		if !state.IsPlaying {
			continue
		}
		if keepAnswerKey != "" && key == keepAnswerKey {
			continue
		}
		answerOthers = append(answerOthers, answerOther{key: key, state: state})
	}
	s.auditionReturnMu.Unlock()
	if len(courseOthers) == 0 && len(materialOthers) == 0 && len(answerOthers) == 0 {
		return "", nil
	}
	if _, err := player.Stop(ctx); err != nil {
		return "", err
	}
	interrupted := ""
	var mutedAnswerTracks []string
	for _, other := range courseOthers {
		other.IsPlaying = false
		other.PositionSec = 0
		mutedAnswerTracks = append(mutedAnswerTracks, other.MutedAnswerTracks...)
		other.MutedAnswerTracks = nil
		s.setCourseAuditionState(other)
		if other.SessionID != "" {
			interrupted = other.SessionID
		}
	}
	for _, other := range materialOthers {
		other.IsPlaying = false
		other.PositionSec = 0
		mutedAnswerTracks = append(mutedAnswerTracks, other.MutedAnswerTracks...)
		other.MutedAnswerTracks = nil
		s.setLegameAuditionMaterialState(other.Key, other)
	}
	for _, other := range answerOthers {
		other.state.IsPlaying = false
		other.state.PositionSec = 0
		s.setLegameAuditionReturnState(other.key, other.state)
	}
	// 被接管会话临时静音的作答轨先恢复：新起播按自己的口径重新静音（避免「旧记录
	// 已清、新会话又跳过已静音轨」导致停后永久静音）。
	if len(mutedAnswerTracks) > 0 {
		if restoreErr := s.restoreMutedAnswerTracks(ctx, player, mutedAnswerTracks); restoreErr != nil {
			return "", restoreErr
		}
	}
	return interrupted, nil
}

// markAllAuditionSessionsStopped 把所有课程/材料/answer 返听会话翻 stopped（stop 停
// 的是同一条 transport；只翻被点的会话会留下「状态说在响、实际无声」的假象）。
func (s *Server) markAllAuditionSessionsStopped() {
	s.courseAuditionMu.Lock()
	for key, state := range s.courseAuditions {
		if !state.IsPlaying {
			continue
		}
		state.IsPlaying = false
		state.PositionSec = 0
		s.courseAuditions[key] = state
	}
	s.courseAuditionMu.Unlock()
	s.auditionMaterialMu.Lock()
	for key, state := range s.auditionMaterials {
		if !state.IsPlaying {
			continue
		}
		state.IsPlaying = false
		state.PositionSec = 0
		s.auditionMaterials[key] = state
	}
	s.auditionMaterialMu.Unlock()
	s.auditionReturnMu.Lock()
	for key, state := range s.auditionReturns {
		if !state.IsPlaying {
			continue
		}
		state.IsPlaying = false
		state.PositionSec = 0
		s.auditionReturns[key] = state
	}
	s.auditionReturnMu.Unlock()
}

// auditionTrackIDs 返回已装配的材料试听轨（课程 ref 轨 + legacy 材料装配轨）。
// legacy 的「已有工程轨」来源（materialSourceTrack）是工程/课程自己的轨（如答题轨），
// 不进 mute 集合：它的静音态属课程/用户，不由试听改。
func (s *Server) auditionTrackIDs() map[string]bool {
	tracks := map[string]bool{}
	s.courseAuditionMu.Lock()
	for _, state := range s.courseAuditions {
		if state.TrackID != "" {
			tracks[state.TrackID] = true
		}
	}
	s.courseAuditionMu.Unlock()
	s.auditionMaterialMu.Lock()
	for _, state := range s.auditionMaterials {
		if state.TrackID != "" && state.SourceKind != materialSourceTrack {
			tracks[state.TrackID] = true
		}
	}
	s.auditionMaterialMu.Unlock()
	return tracks
}

// silenceOtherAuditionTracks 让当前试听轨独占可闻（轨级互斥）：其它材料试听轨静音，
// 当前轨按需取消静音。只触碰试听轨（课程「材料试听·*」+ legacy 材料装配轨），不改
// 课程工程轨/lesson 轨的静音态。keepTrackID 为空=只静音其它轨。
func (s *Server) silenceOtherAuditionTracks(ctx context.Context, player *auditionnode.Player, keepTrackID string) error {
	auditionTracks := s.auditionTrackIDs()
	tracks, err := player.Tracks(ctx)
	if err != nil {
		return err
	}
	keepFound := false
	keepIsAuditionTrack := false
	currentMuted := false
	currentMuteKnown := false
	for _, track := range tracks {
		if track.TrackID == keepTrackID {
			keepFound = true
			keepIsAuditionTrack = auditionTracks[track.TrackID] ||
				strings.HasPrefix(track.Name, courseAuditionTrackPrefix)
			currentMuted = track.Muted
			currentMuteKnown = track.MuteKnown
			continue
		}
		if !auditionTracks[track.TrackID] && !strings.HasPrefix(track.Name, courseAuditionTrackPrefix) {
			continue
		}
		if track.MuteKnown && track.Muted {
			continue // 已经静音（幂等，不重复下发）
		}
		if muteErr := player.SetTrackMute(ctx, track.TrackID, true); muteErr != nil {
			return muteErr
		}
	}
	if strings.TrimSpace(keepTrackID) == "" || !keepFound {
		// 当前轨不在工程内（旧状态指向已删除轨/已换工程）：不猜、不额外下发。
		return nil
	}
	if !keepIsAuditionTrack {
		// 当前轨是工程/课程自己的轨（legacy「已有工程轨」来源）：不改它的静音态。
		return nil
	}
	if currentMuteKnown && !currentMuted {
		return nil // 新建/已可闻轨：不重复下发 set_mute
	}
	return player.SetTrackMute(ctx, keepTrackID, false)
}

// restoreAuditionTrackAudibility 停止后恢复材料试听轨可闻（解除轨级互斥静音）。
func (s *Server) restoreAuditionTrackAudibility(ctx context.Context, player *auditionnode.Player) error {
	auditionTracks := s.auditionTrackIDs()
	tracks, err := player.Tracks(ctx)
	if err != nil {
		return err
	}
	for _, track := range tracks {
		if !auditionTracks[track.TrackID] && !strings.HasPrefix(track.Name, courseAuditionTrackPrefix) {
			continue
		}
		if track.MuteKnown && !track.Muted {
			continue
		}
		if muteErr := player.SetTrackMute(ctx, track.TrackID, false); muteErr != nil {
			return muteErr
		}
	}
	return nil
}

func writeCourseAuditionError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"status": "error", "code": code, "message": message})
}

// resolveCourseAuditionRef 解析 ref→真实源；解析器未接/源缺失都写中文失败体。
func (s *Server) resolveCourseAuditionRef(w http.ResponseWriter, ref string) (lessonbank.CourseAuditionSource, bool) {
	resolver := s.courseAuditionResolver
	if resolver == nil {
		// 生产：lessonrun.Engine 实现解析缝；未装配时 lessonEngine 写 503 并返回 nil。
		resolver = s.lessonEngine(w)
		if resolver == nil {
			return lessonbank.CourseAuditionSource{}, false
		}
	}
	source, err := resolver.ResolveCourseAuditionSource(ref)
	if err != nil {
		var lessonErr *lessonrun.Error
		if errors.As(err, &lessonErr) {
			switch lessonErr.Code {
			case lessonrun.ErrCodeCourseAuditionSourceMissing:
				writeCourseAuditionError(w, http.StatusNotFound, lessonErr.Code, "材料试听不可用："+lessonErr.Message)
			case lessonrun.ErrCodeBankNotReady, lessonrun.ErrCodeSeamNotConfigured:
				writeCourseAuditionError(w, http.StatusServiceUnavailable, "lessonbank_unavailable", "题库/材料目录未就绪，材料试听不可用："+lessonErr.Message)
			case lessonrun.ErrCodeInvalidInput:
				writeCourseAuditionError(w, http.StatusBadRequest, "validation_error", lessonErr.Message)
			default:
				writeCourseAuditionError(w, http.StatusConflict, "course_audition_source_failed", lessonErr.Message)
			}
			return lessonbank.CourseAuditionSource{}, false
		}
		writeCourseAuditionError(w, http.StatusConflict, "course_audition_source_failed", "材料源解析失败："+err.Error())
		return lessonbank.CourseAuditionSource{}, false
	}
	return source, true
}

// courseAuditionSessionPayload 构造 518 线形状的 session（三态/区间披露兼容）。
func courseAuditionSessionPayload(state courseAuditionState, sessionStatus, interrupted string) map[string]any {
	playing := sessionStatus == "playing"
	requestedStart := state.RequestedStart
	requestedDuration := state.RequestedDuration
	if requestedDuration <= 0 {
		requestedStart = state.StartSeconds
		requestedDuration = state.EndSeconds - state.StartSeconds
	}
	session := map[string]any{
		"status":           sessionStatus,
		"ref":              state.Ref,
		"context":          state.Context,
		"source_kind":      state.SourceKind,
		"file_path":        state.FilePath,
		"audio_is_playing": playing,
		"track_id":         state.TrackID,
		"clip_id":          state.ClipID,
		"plugin_id":        state.InstrumentID,
		"params_verified":  state.ParamsVerified,
		// 613-D 课程默认乐器（Juicy SF + GeneralUser GS）诊断面（缺省=零值，旧音频面不变）。
		"instrument_bank":      state.InstrumentBank,
		"instrument_preset":    state.InstrumentPreset,
		"soundfont_loaded":     state.SoundFontLoaded,
		"soundfont_path":       state.SoundFontPath,
		"program_name_sample":  state.ProgramNameSample,
		"soundfont_cache_hit":  state.SoundFontCacheHit,
		"produces_audio_asset": false, // 课程试听不产 wav（wav 只作音频源输入）
		"commands":             state.Commands,
		"position_seconds":     state.PositionSec,
		// FIX-AUDITION-ANSWER-1 诊断面：试听期间被临时静音的学生作答轨（停止即恢复）。
		"muted_answer_tracks": append([]string(nil), state.MutedAnswerTracks...),
		"audition_preview_plane": map[string]any{
			"audio_is_playing":   playing,
			"source_kind":        state.SourceKind,
			"audition_node_mode": "daw_track", // 披露：DAW 轨+乐器/音频源，不是 510 preview 文件面
		},
		"playback_range": map[string]any{
			"requested_start_seconds":    requestedStart,
			"requested_duration_seconds": requestedDuration,
			"effective_start_seconds":    state.StartSeconds,
			"effective_duration_seconds": state.EndSeconds - state.StartSeconds,
			"clipped":                    false,
			"file_duration_seconds":      state.ClipLengthSeconds,
		},
	}
	if interrupted != "" {
		session["interrupted_session_id"] = interrupted
	}
	// FIX-AUDITION-CLICK-PER-AUDITION-1：披露本次试听的 effective 节拍器真值
	//（未知=不写键，不拿零值冒充）。
	if state.ClickEnabled != nil {
		session["click_enabled"] = *state.ClickEnabled
	}
	return session
}

func courseAuditionOK(session map[string]any) map[string]any {
	return map[string]any{"status": "ok", "command": "audition.play_ref", "message": "material audition updated", "session": session}
}

// handleCourseAuditionPlay 实现 POST /agent/lesson/audition/play_ref（及 legame 别名）。
func (s *Server) handleCourseAuditionPlay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeCourseAuditionError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}
	var request courseAuditionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeCourseAuditionError(w, http.StatusBadRequest, "validation_error", "invalid JSON: "+err.Error())
		return
	}
	ref := strings.TrimSpace(request.Ref)
	if ref == "" {
		ref = strings.TrimSpace(request.MaterialID)
	}
	if ref == "" {
		writeCourseAuditionError(w, http.StatusBadRequest, "validation_error", "ref is required（课程材料 ref；不再接受 audio_file_path 捷径）")
		return
	}
	source, ok := s.resolveCourseAuditionRef(w, ref)
	if !ok {
		return
	}
	send := s.lessonKernelSendFunc()
	if send == nil {
		writeCourseAuditionError(w, http.StatusServiceUnavailable, "audition_kernel_unavailable", "内核发送缝未接，DAW 材料试听不可用")
		return
	}
	player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
	ctx := r.Context()
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID == "" {
		sessionID = "material-audition-" + time.Now().UTC().Format("20060102T150405.000000000")
	}
	// FIX-AUDITION-CLICK-PER-AUDITION-1：effective click（请求优先，缺省回退本次步已知
	// 真值；都未知=不下发命令）。同一值供新旧两条装配分支共用。
	clickEnabled, clickKnown := s.auditionClickEffective(request.Click)
	// 全局单一活动试听（FIX-AUDITION-EXCLUSIVE-1 / FIX-AUDITION-ANSWER-1，最后激活者
	// 赢）：停掉其它所有活动试听——课程其它 ref、legacy 材料（任意 key）与 answer
	// 返听共用同一条 transport。
	interrupted, stopOthersErr := s.stopActiveAuditionSessions(ctx, player, ref, "", "")
	if stopOthersErr != nil {
		writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "停旧材料试听失败："+stopOthersErr.Error())
		return
	}
	// 需求窗口：payload 592 已把 bars 折成秒；缺省整条（导入后按 clip 长度定尾）。
	var requestedStart, requestedDuration float64
	if request.StartSeconds != nil && request.DurationSeconds != nil {
		requestedStart, requestedDuration = *request.StartSeconds, *request.DurationSeconds
	}
	state := courseAuditionState{
		Ref:               ref,
		SessionID:         sessionID,
		Context:           strings.TrimSpace(request.Context),
		SourceKind:        source.Kind,
		FilePath:          source.FilePath,
		RequestedStart:    requestedStart,
		RequestedDuration: requestedDuration,
		StartedAt:         time.Now().UTC(),
	}
	var commands []string
	if existing, found := s.courseAuditionStateOf(ref); found && existing.TrackID != "" {
		// 复用已装配轨：只重播（不重复建轨/挂乐器/重载音色库）。
		state.TrackID = existing.TrackID
		state.ClipID = existing.ClipID
		state.InstrumentID = existing.InstrumentID
		state.ParamsVerified = existing.ParamsVerified
		state.ClipLengthSeconds = existing.ClipLengthSeconds
		state.StartSeconds = existing.StartSeconds
		state.EndSeconds = existing.EndSeconds
		state.InstrumentBank = existing.InstrumentBank
		state.InstrumentPreset = existing.InstrumentPreset
		state.SoundFontLoaded = existing.SoundFontLoaded
		state.SoundFontPath = existing.SoundFontPath
		state.ProgramNameSample = existing.ProgramNameSample
		state.SoundFontCacheHit = existing.SoundFontCacheHit
		state.ClickEnabled = existing.ClickEnabled
		if clickKnown {
			value := clickEnabled
			state.ClickEnabled = &value
		}
		// 轨级互斥：其它试听轨静音、本轨取消静音（旧状态说在响 ≠ 真的只有它在响）。
		if muteErr := s.silenceOtherAuditionTracks(ctx, player, state.TrackID); muteErr != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "材料试听轨独占静音失败："+muteErr.Error())
			return
		}
		// 答题轨单独口径：试听期间临时静音当前可闻的学生作答轨（停止时按记录恢复），
		// 否则作答轨内容会和材料试听同刻出声。重播时上一次记录里已静音的轨会被幂等
		// 跳过，必须并回旧记录（否则 stop 时恢复漏轨=永久静音）。
		mutedAnswerTracks, muteErr := s.muteStudentAnswerTracks(ctx, player, state.TrackID)
		if muteErr != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "材料试听期间静音作答轨失败："+muteErr.Error())
			return
		}
		state.MutedAnswerTracks = mergeMutedAnswerTracks(existing.MutedAnswerTracks, mutedAnswerTracks)
		// FIX-AUDITION-CLICK-PER-AUDITION-1：课程试听按 effective click 出/不出拍点
		//（stop/被接管恢复该步值；未知=零命令）。
		if clickErr := s.applyAuditionClick(ctx, send, clickEnabled, clickKnown); clickErr != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "试听节拍器设定失败："+clickErr.Error())
			return
		}
		playReceipt, err := player.PlayTransport(ctx, state.StartSeconds, state.EndSeconds, false)
		if err != nil {
			if restoreErr := s.restoreMutedAnswerTracks(ctx, player, state.MutedAnswerTracks); restoreErr == nil {
				state.MutedAnswerTracks = nil
			}
			_ = s.restoreClickAfterAudition(ctx, send) // 起播失败：恢复刚设定的 click
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "DAW 材料试听重播失败："+err.Error())
			return
		}
		commands = playReceipt.Commands
		state.IsPlaying = playReceipt.IsPlaying
		state.PositionSec = playReceipt.PositionSeconds
	} else {
		kind := auditionnode.MaterialKindAudioClip
		if source.Kind == lessonbank.CourseAuditionSourceMIDI {
			kind = auditionnode.MaterialKindMIDIReference
		}
		// 613-D/Q-RHYTHM-DRUM-TIMBRE-1：MIDI 材料走课程默认乐器（Juicy SF + GeneralUser GS；
		// 节奏例 → Power 原声鼓组 128/16，其余 → 0/2），
		// 资源在装配前解析（缺音源=零内核命令失败，不回落 Surge、不静音）。
		var courseInstrument *resolvedCourseInstrument
		if kind == auditionnode.MaterialKindMIDIReference {
			resolved, resolveErr := s.resolveCourseInstrument(source.FilePath, ref)
			if resolveErr != nil {
				writeCourseAuditionSoundFontError(w, resolveErr)
				return
			}
			courseInstrument = resolved
		}
		spec := auditionnode.MaterialTrackSpec{
			TrackName: courseAuditionTrackPrefix + ref,
			Material: auditionnode.MaterialAsset{
				MaterialID: ref, Kind: kind, FilePath: source.FilePath,
			},
		}
		assembly, err := player.AssembleMaterialTrack(ctx, spec)
		if err != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "DAW 材料轨装配失败："+err.Error())
			return
		}
		state.TrackID = assembly.TrackID
		state.ClipID = assembly.ClipID
		state.InstrumentID = assembly.InstrumentPluginID
		state.ParamsVerified = assembly.ParamsVerified
		state.ClipLengthSeconds = assembly.ClipLengthSeconds
		commands = assembly.Commands
		if courseInstrument != nil {
			// 装配后按 613-C 同一条链：挂随包插件（plugin_path 形态）→ 状态补丁 →
			// bytes/readback 校验 → 程序列表首项非 Preset N → bank/音色号；失败即失败。
			pluginID, mountErr := s.mountCourseInstrument(ctx, send, assembly.TrackID, courseInstrument.PluginAbs)
			if mountErr != nil {
				writeCourseAuditionSoundFontError(w, mountErr)
				return
			}
			soundFontReceipt, soundFontErr := s.applySoundFont(
				ctx, send, courseInstrument.Roots, assembly.TrackID, pluginID,
				courseInstrument.Definition.PluginRel, courseInstrument.SoundFontAbs, courseInstrument.Params)
			if soundFontErr != nil {
				writeCourseAuditionSoundFontError(w, soundFontErr)
				return
			}
			state.InstrumentID = pluginID
			state.ParamsVerified = len(courseInstrument.Params)
			state.InstrumentBank = courseInstrument.Definition.Bank
			state.InstrumentPreset = courseInstrument.Definition.Preset
			state.SoundFontLoaded = soundFontReceipt.Loaded
			state.SoundFontPath = soundFontReceipt.AbsPath
			state.ProgramNameSample = soundFontReceipt.ProgramNameSample
			state.SoundFontCacheHit = soundFontReceipt.CacheHit
			commands = append(commands, "rack_add_node(instrument)")
			commands = append(commands, soundFontReceipt.Commands...)
		}
		start, end := 0.0, 0.0
		if requestedDuration > 0 && requestedStart >= 0 {
			start, end = requestedStart, requestedStart+requestedDuration
		} else if assembly.ClipLengthSeconds > 0 {
			end = assembly.ClipLengthSeconds
		}
		if !(end > start) {
			writeCourseAuditionError(w, http.StatusConflict, "audition_window_unknown", "材料源已装配但试听窗口不可得（audition_node 未披露 clip 长度）；不猜时长")
			return
		}
		state.StartSeconds, state.EndSeconds = start, end
		if clickKnown {
			value := clickEnabled
			state.ClickEnabled = &value
		}
		// 轨级互斥：起播前其它试听轨静音、本轨取消静音（只停 transport 不足以防叠加）。
		if muteErr := s.silenceOtherAuditionTracks(ctx, player, state.TrackID); muteErr != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "材料试听轨独占静音失败："+muteErr.Error())
			return
		}
		// 答题轨单独口径：试听期间临时静音当前可闻的学生作答轨（停止时按记录恢复）。
		mutedAnswerTracks, muteErr := s.muteStudentAnswerTracks(ctx, player, state.TrackID)
		if muteErr != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "材料试听期间静音作答轨失败："+muteErr.Error())
			return
		}
		state.MutedAnswerTracks = mutedAnswerTracks
		// FIX-AUDITION-CLICK-PER-AUDITION-1：课程试听按 effective click 出/不出拍点
		//（stop/被接管恢复该步值；未知=零命令）。
		if clickErr := s.applyAuditionClick(ctx, send, clickEnabled, clickKnown); clickErr != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "试听节拍器设定失败："+clickErr.Error())
			return
		}
		playReceipt, err := player.PlayTransport(ctx, start, end, false)
		if err != nil {
			if restoreErr := s.restoreMutedAnswerTracks(ctx, player, state.MutedAnswerTracks); restoreErr == nil {
				state.MutedAnswerTracks = nil
			}
			_ = s.restoreClickAfterAudition(ctx, send) // 起播失败：恢复刚设定的 click
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "DAW 材料试听播放失败："+err.Error())
			return
		}
		commands = append(commands, playReceipt.Commands...)
		state.IsPlaying = playReceipt.IsPlaying
		state.PositionSec = playReceipt.PositionSeconds
	}
	state.Commands = commands
	s.setCourseAuditionState(state)
	writeJSON(w, http.StatusOK, courseAuditionOK(courseAuditionSessionPayload(state, map[bool]string{true: "playing", false: "stopped"}[state.IsPlaying], interrupted)))
}

// handleCourseAuditionStop 实现 POST /agent/lesson/audition/stop_ref（幂等/legacy 形状）。
func (s *Server) handleCourseAuditionStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeCourseAuditionError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}
	var request courseAuditionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeCourseAuditionError(w, http.StatusBadRequest, "validation_error", "invalid JSON: "+err.Error())
		return
	}
	state, found := s.courseAuditionStateByRefOrSession(request.Ref, request.SessionID)
	if !found {
		writeCourseAuditionError(w, http.StatusConflict, "session_not_found", "没有这条材料试听会话（session_id/ref 不匹配）")
		return
	}
	send := s.lessonKernelSendFunc()
	if send != nil {
		player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
		if _, err := player.Stop(r.Context()); err != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "停止材料试听失败："+err.Error())
			return
		}
		if muteErr := s.restoreAuditionTrackAudibility(r.Context(), player); muteErr != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "恢复材料试听轨可闻失败："+muteErr.Error())
			return
		}
		// 答题轨单独口径：恢复本次试听期间临时静音的学生作答轨（全部会话的记录）。
		if muted := s.takeMutedAnswerTracks(); len(muted) > 0 {
			if muteErr := s.restoreMutedAnswerTracks(r.Context(), player, muted); muteErr != nil {
				writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "恢复作答轨可闻失败："+muteErr.Error())
				return
			}
		}
		// FIX-AUDITION-CLICK-PER-AUDITION-1：停止后恢复该步 click_enabled（试听开始时改的）。
		if clickErr := s.restoreClickAfterAudition(r.Context(), send); clickErr != nil {
			writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "恢复节拍器失败："+clickErr.Error())
			return
		}
	}
	// stop 停的是全局 transport：所有课程/材料/answer 返听会话一起翻 stopped（全局静音真值）。
	s.markAllAuditionSessionsStopped()
	state.IsPlaying = false
	state.PositionSec = 0
	// 记录已被 takeMutedAnswerTracks 清空并恢复：本地状态不得把旧记录写回 map。
	state.MutedAnswerTracks = nil
	s.setCourseAuditionState(state)
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok", "command": "audition.stop_ref",
		"session": courseAuditionSessionPayload(state, "stopped", ""),
	})
}

// handleCourseAuditionStatus 实现 POST /agent/lesson/audition/status_ref：返回播放态真值；
// 试听播尽（窗口时长+缓冲余量已过）时主动 stop+clear loop 并翻 stopped（不拿 play 回执冒充在响）。
func (s *Server) handleCourseAuditionStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeCourseAuditionError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}
	var request courseAuditionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeCourseAuditionError(w, http.StatusBadRequest, "validation_error", "invalid JSON: "+err.Error())
		return
	}
	state, found := s.courseAuditionStateByRefOrSession(request.Ref, request.SessionID)
	if !found {
		writeCourseAuditionError(w, http.StatusConflict, "session_not_found", "没有这条材料试听会话（session_id/ref 不匹配）")
		return
	}
	sessionStatus := "stopped"
	if state.IsPlaying {
		elapsed := time.Since(state.StartedAt).Seconds()
		duration := state.EndSeconds - state.StartSeconds
		state.PositionSec = elapsed
		if duration > 0 && elapsed >= duration+0.25 {
			if send := s.lessonKernelSendFunc(); send != nil {
				player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
				if _, err := player.Stop(r.Context()); err != nil {
					writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "材料试听播尽收尾失败："+err.Error())
					return
				}
				// 播尽=试听结束：临时静音的作答轨按记录恢复（否则学生的作答轨会一直
				// 静音，「试听自己写的」变无声）。材料试听轨沿用既有收尾口径。
				if muted := s.takeMutedAnswerTracks(); len(muted) > 0 {
					if muteErr := s.restoreMutedAnswerTracks(r.Context(), player, muted); muteErr != nil {
						writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "播尽恢复作答轨可闻失败："+muteErr.Error())
						return
					}
				}
				// FIX-PRACTICE-AUDITION-ADVANCE-1：播尽=试听结束，恢复该步 click_enabled。
				if clickErr := s.restoreClickAfterAudition(r.Context(), send); clickErr != nil {
					writeCourseAuditionError(w, http.StatusConflict, "kernel_command_failed", "播尽恢复节拍器失败："+clickErr.Error())
					return
				}
				state.MutedAnswerTracks = nil
			}
			state.IsPlaying = false
			state.PositionSec = duration
		} else {
			sessionStatus = "playing"
		}
	}
	s.setCourseAuditionState(state)
	writeJSON(w, http.StatusOK, courseAuditionOK(courseAuditionSessionPayload(state, sessionStatus, "")))
}
