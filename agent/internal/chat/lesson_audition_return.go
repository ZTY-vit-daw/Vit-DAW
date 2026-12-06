package chat

// 606 LEGAME-AUDITION-RETURN-RUNTIME-1（S3a）：实践后返听答题轨 MIDI 的课程线播放桥。
//
// 形态（与 518 材料试听桥同族：课程面板直连 HTTP 端点，非 /agent/invoke 工具面、非 chat
// 白名单；不进 goalrunner 白名单）：
//
//	POST /agent/legame/audition/answer    → Engine.AnswerClip(step_id) 定位答题轨/片段/窗口
//	                                        → 拍→秒（工程实际 tempo）→ 答题轨 rack 挂课程
//	                                        默认乐器（613-D：Juicy SF + GeneralUser GS 0/2
//	                                        钢琴；状态补丁/载入校验/bank 音色号见
//	                                        course_instruments.go）→ loop/seek/play
//	POST /agent/legame/audition/stop      → stop + transport_clear_loop（幂等）
//	POST /agent/legame/audition/status    → 最近一次返听状态（不猜；未开始=active:false）
//	POST /agent/legame/audition/switch_fx → 停播→换尾部 FX→再播（rack 删节点未证时降级保留旧
//	                                        FX + 挂新 FX，回执 degraded 如实披露）
//
// 613-D：课程链路不再使用 Surge XT；本文件保留旧 Surge 常量仅供通用材料线
// （legame_audition_material.go）的既有中性键盘口径，常量清理随夹具另卡。
//
// 边界（604 §2.2/§2.3 R1）：试听/返听=工程轨+乐器+FX+transport，**全程零 start_render、
// 零 audition.play_material**；wav 只作可选测量/导出，不在本桥产品路径。失败码中文可读；
// 无 clip=如实「还没有内容」不假播。返听源解析走课程线 Engine.AnswerClip（不依赖 S2 侧车；
// 侧车属通用线，S5 才适配）。
//
// FIX-AUDITION-ANSWER-1（2026-12-05）：answer 返听纳入与课程 ref / legacy 材料同一个
// 「最后激活者赢」全局互斥（共用同一条工程 transport）：起播前停掉课程/材料试听并静音
// 其材料试听轨；课程/材料起播前也停掉 answer 返听；三类 stop 后全局翻 stopped。answer
// 目标是学生作答轨——本文件不改作答轨 mute/solo（停止以 transport+状态为准），作答轨
// 的临时静音只发生在课程/材料试听期间（口径见 lesson_audition_course.go）。
// stop/status/switch_fx 的回执形状与幂等语义保持不变。

import (
	"encoding/json"
	"net/http"
	"strings"

	"vit-daw-agent/internal/auditionnode"
	"vit-daw-agent/internal/lessonpreset"
	"vit-daw-agent/internal/lessonrun"
)

const (
	// auditionReturnSurgeIdentifier 是中性键盘（Surge XT）稳定标识（与 513/527 真栈逐字）。
	auditionReturnSurgeIdentifier = "VST3-Surge XT-1e1bcfb-190e4fbd"
	// auditionReturnSurgeNeedle 是清单匹配兜底 needle（换机/清单名兜底时用）。
	auditionReturnSurgeNeedle = "surge xt"
)

// auditionReturnSoftKeysParams 是中性键盘 10 参（513/527 softKeysParams 逐字：384 legD capture）。
var auditionReturnSoftKeysParams = []auditionnode.Param{
	{ParamID: "371918428", Name: "A Osc 2 Volume", Value: 0.0},
	{ParamID: "371918429", Name: "A Osc 3 Volume", Value: 0.0},
	{ParamID: "1788975242", Name: "A Ring Modulation 1x2 Volume", Value: 0.0},
	{ParamID: "1788975274", Name: "A Ring Modulation 2x3 Volume", Value: 0.0},
	{ParamID: "954746817", Name: "A Noise Volume", Value: 0.0},
	{ParamID: "1945359057", Name: "A Filter 1 Cutoff", Value: 0.38},
	{ParamID: "8095466", Name: "A Filter 1 Resonance", Value: 0.12},
	{ParamID: "874858726", Name: "A Amp EG Sustain", Value: 0.55},
	{ParamID: "1669861066", Name: "A Amp EG Release", Value: 0.35},
	{ParamID: "1298982072", Name: "A Volume", Value: 0.75},
}

type legameAuditionReturnRequest struct {
	ProjectPath    string `json:"project_path"`
	ProjectUUID    string `json:"project_uuid"`
	StepID         string `json:"step_id"`
	ConversationID string `json:"conversation_id,omitempty"`
	// switch_fx 用：目标 FX 插件标识/needle（二者至少一个）。
	FXPluginIdentifier string `json:"fx_plugin_identifier,omitempty"`
	FXNeedle           string `json:"fx_needle,omitempty"`
}

// legameAuditionReturnState 是最近一次返听状态（status/stop/switch_fx 数据源；
// 按 project_uuid+step_id 键隔离，A/B 工程不串）。
type legameAuditionReturnState struct {
	StepID         string
	AnswerTrack    string
	TrackID        string
	ClipID         string
	InstrumentID   string
	FXPluginID     string
	StartSeconds   float64
	EndSeconds     float64
	IsPlaying      bool
	PositionSec    float64
	ParamsVerified int
	Degraded       bool
	DegradedReason string
	// 613-D 答题轨返听默认音色（Juicy SF + GeneralUser GS）诊断面。
	InstrumentBank    int
	InstrumentPreset  int
	SoundFontLoaded   bool
	SoundFontPath     string
	ProgramNameSample string
	SoundFontCacheHit bool
}

// auditionReturnKey 是返听状态键（工程身份+步；不按 conversation 单键串工程）。
func auditionReturnKey(projectUUID, stepID string) string {
	return strings.ToLower(strings.TrimSpace(projectUUID)) + "|" + strings.TrimSpace(stepID)
}

func (s *Server) setLegameAuditionReturnState(key string, state legameAuditionReturnState) {
	s.auditionReturnMu.Lock()
	defer s.auditionReturnMu.Unlock()
	if s.auditionReturns == nil {
		s.auditionReturns = map[string]legameAuditionReturnState{}
	}
	s.auditionReturns[key] = state
}

func (s *Server) legameAuditionReturnState(key string) (legameAuditionReturnState, bool) {
	s.auditionReturnMu.Lock()
	defer s.auditionReturnMu.Unlock()
	state, ok := s.auditionReturns[key]
	return state, ok
}

// writeLegameAuditionError 输出统一失败封套（{ok:false,error:{code,message}}；消息中文可读）。
func writeLegameAuditionError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"ok":    false,
		"error": map[string]any{"code": code, "message": message},
	})
}

// writeLegameAuditionKernelError 把运行时/内核侧失败映射为 HTTP 状态与中文消息。
func writeLegameAuditionKernelError(w http.ResponseWriter, err error) {
	if auditionErr, ok := err.(*auditionnode.Error); ok {
		switch auditionErr.Code {
		case auditionnode.CodeKernelUnavailable:
			writeLegameAuditionError(w, http.StatusServiceUnavailable, auditionErr.Code, auditionErr.Message)
		case auditionnode.CodePluginNotReady, auditionnode.CodeReadbackMismatch:
			writeLegameAuditionError(w, http.StatusServiceUnavailable, auditionErr.Code, auditionErr.Message)
		case auditionnode.CodeNoTrack, auditionnode.CodeNoClip, auditionnode.CodeInvalidWindow:
			writeLegameAuditionError(w, http.StatusConflict, auditionErr.Code, auditionErr.Message)
		default:
			writeLegameAuditionError(w, http.StatusInternalServerError, auditionErr.Code, auditionErr.Message)
		}
		return
	}
	writeLegameAuditionError(w, http.StatusInternalServerError, "audition_runtime_failed", err.Error())
}

// decodeLegameAuditionRequest 解码 POST 体并校验工程身份/步号（400 中文）。
func decodeLegameAuditionRequest(w http.ResponseWriter, r *http.Request) (*legameAuditionReturnRequest, bool) {
	if r.Method != http.MethodPost {
		writeLegameAuditionError(w, http.StatusMethodNotAllowed, "method_not_allowed", "请用 POST")
		return nil, false
	}
	var request legameAuditionReturnRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeLegameAuditionError(w, http.StatusBadRequest, "invalid_json", "请求体不是合法 JSON: "+err.Error())
		return nil, false
	}
	if strings.TrimSpace(request.ProjectPath) == "" || strings.TrimSpace(request.ProjectUUID) == "" {
		writeLegameAuditionError(w, http.StatusBadRequest, "missing_project_identity", "缺少工程身份（project_path/project_uuid）——返听只在已打开的工程里进行")
		return nil, false
	}
	if strings.TrimSpace(request.StepID) == "" {
		writeLegameAuditionError(w, http.StatusBadRequest, "missing_step_id", "缺少 step_id——返听要指定当前实践步")
		return nil, false
	}
	return &request, true
}

// handleLegameAuditionAnswer 实现 POST /agent/legame/audition/answer（R1 播放闭环起点）。
func (s *Server) handleLegameAuditionAnswer(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeLegameAuditionRequest(w, r)
	if !ok {
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	clip, err := engine.AnswerClip(request.ProjectPath, request.ProjectUUID, request.StepID)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	if clip == nil || !clip.Found {
		reason := ""
		if clip != nil {
			reason = clip.Reason
		}
		message := "这一步还没有写入内容——先在谱面上写一个片段，再回来听自己写的。"
		if reason != "" {
			message += "（" + reason + "）"
		}
		writeLegameAuditionError(w, http.StatusConflict, "answer_clip_not_found", message)
		return
	}
	tempoReader := s.lessonTempoReader()
	if tempoReader == nil {
		writeLegameAuditionError(w, http.StatusServiceUnavailable, "tempo_seam_not_configured", "速度读缝未接，无法把答题窗口换算成秒（未接内核时不可用）")
		return
	}
	bpm, tempoOK := tempoReader.ProjectTempoBPM(lessonrun.PresetTarget{ProjectUUID: request.ProjectUUID})
	if !tempoOK || bpm <= 0 {
		writeLegameAuditionError(w, http.StatusServiceUnavailable, "tempo_unavailable", "读不到工程速度，无法把答题窗口换算成秒（请确认工程已打开且已设速度）")
		return
	}
	startBeats, endBeats := clip.Window[0], clip.Window[1]
	if endBeats <= startBeats {
		// End=0 开窗：用 AnswerClip 回执的片段长度定尾（不猜；长度不可读=如实失败）。
		endBeats = clip.StartBeats + clip.LengthBeats
		if endBeats <= startBeats {
			writeLegameAuditionError(w, http.StatusConflict, "answer_window_unknown", "答题窗口未定尾且片段长度不可读，无法确定返听区间（请先在谱面上写出片段）")
			return
		}
	}
	if startBeats < 0 {
		writeLegameAuditionError(w, http.StatusConflict, "invalid_window", "答题窗口起点为负（拍），无法换算返听区间")
		return
	}
	region, err := lessonpreset.LoopSeconds(startBeats, endBeats, bpm)
	if err != nil {
		writeLegameAuditionError(w, http.StatusConflict, "invalid_window", "答题窗口换算秒失败: "+err.Error())
		return
	}
	send := s.lessonKernelSendFunc()
	if send == nil {
		writeLegameAuditionError(w, http.StatusServiceUnavailable, "kernel_unavailable", "内核发送缝未接，返听不可用")
		return
	}
	ctx := r.Context()
	// 613-D：答题轨返听同课程默认钢琴（Juicy SF + GeneralUser GS）；资源解析在任何
	// 内核写之前（缺音源=零内核命令失败，不回落 Surge、不静音播放）。
	courseInstrument, resolveErr := s.resolveCourseInstrument("", "")
	if resolveErr != nil {
		writeLegameAuditionSoundFontError(w, resolveErr)
		return
	}
	player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
	source := auditionnode.Source{
		TrackID:      clip.TrackID,
		ClipID:       clip.ClipID,
		StartSeconds: region.StartSeconds,
		EndSeconds:   region.EndSeconds,
		Loop:         true,
	}
	// 答题轨已存在：在其 rack 上按随包绝对路径挂默认乐器（plugin_path 形态）。
	pluginID, mountErr := s.mountCourseInstrument(ctx, send, clip.TrackID, courseInstrument.PluginAbs)
	if mountErr != nil {
		writeLegameAuditionSoundFontError(w, mountErr)
		return
	}
	// 与材料试听同一条 613-C 链：状态补丁 → bytes/readback 校验 → 程序列表首项非
	// Preset N → bank/音色号；任一步失败=返听失败（不播放、不回退）。
	soundFontReceipt, soundFontErr := s.applySoundFont(
		ctx, send, courseInstrument.Roots, clip.TrackID, pluginID,
		courseInstrument.Definition.PluginRel, courseInstrument.SoundFontAbs, courseInstrument.Params)
	if soundFontErr != nil {
		writeLegameAuditionSoundFontError(w, soundFontErr)
		return
	}
	// FIX-AUDITION-ANSWER-1：answer 返听进同一个「最后激活者赢」协调——起播前停掉
	// 课程 ref / legacy 材料（transport+状态），并静音其材料试听轨（同一 transport，
	// 只停不静音会让旧材料轨与答题轨同刻出声）。answer 目标是学生作答轨，本端点不
	// 改它的 mute/solo 口径（停止以 transport+状态为准）。
	key := auditionReturnKey(request.ProjectUUID, request.StepID)
	if _, stopOthersErr := s.stopActiveAuditionSessions(ctx, player, "", "", key); stopOthersErr != nil {
		writeLegameAuditionKernelError(w, stopOthersErr)
		return
	}
	if muteErr := s.silenceOtherAuditionTracks(ctx, player, ""); muteErr != nil {
		writeLegameAuditionKernelError(w, muteErr)
		return
	}
	// answer/practice 返听口径（FIX-AUDITION-CLICK-PER-AUDITION-1 不改）：返听开始 →
	// 关 click（stop/被接管/切步恢复该步值）；课程/材料试听走 per-audition effective 值。
	if clickErr := s.muteClickForAnswerAudition(ctx, send); clickErr != nil {
		writeLegameAuditionKernelError(w, clickErr)
		return
	}
	playReceipt, err := player.Play(ctx, source)
	if err != nil {
		_ = s.restoreClickAfterAudition(ctx, send) // 起播失败：把刚才关掉的 click 恢复
		writeLegameAuditionKernelError(w, err)
		return
	}
	commands := []string{"rack_add_node(instrument)"}
	commands = append(commands, soundFontReceipt.Commands...)
	commands = append(commands, playReceipt.Commands...)
	state := legameAuditionReturnState{
		StepID:            request.StepID,
		AnswerTrack:       clip.AnswerTrack,
		TrackID:           clip.TrackID,
		ClipID:            clip.ClipID,
		InstrumentID:      pluginID,
		StartSeconds:      region.StartSeconds,
		EndSeconds:        region.EndSeconds,
		IsPlaying:         playReceipt.IsPlaying,
		PositionSec:       playReceipt.PositionSeconds,
		ParamsVerified:    len(courseInstrument.Params),
		InstrumentBank:    courseInstrument.Definition.Bank,
		InstrumentPreset:  courseInstrument.Definition.Preset,
		SoundFontLoaded:   soundFontReceipt.Loaded,
		SoundFontPath:     soundFontReceipt.AbsPath,
		ProgramNameSample: soundFontReceipt.ProgramNameSample,
		SoundFontCacheHit: soundFontReceipt.CacheHit,
	}
	s.setLegameAuditionReturnState(key, state)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                   true,
		"step_id":              request.StepID,
		"answer_track":         clip.AnswerTrack,
		"track_id":             clip.TrackID,
		"clip_id":              clip.ClipID,
		"plugin_id":            pluginID,
		"instrument_mode":      "plugin_path",
		"instrument_bank":      courseInstrument.Definition.Bank,
		"instrument_preset":    courseInstrument.Definition.Preset,
		"window_beats":         []float64{startBeats, endBeats},
		"window_seconds":       []float64{region.StartSeconds, region.EndSeconds},
		"tempo_bpm":            bpm,
		"params_verified":      len(courseInstrument.Params),
		"is_playing":           playReceipt.IsPlaying,
		"position_seconds":     playReceipt.PositionSeconds,
		"commands":             commands,
		"soundfont_loaded":     soundFontReceipt.Loaded,
		"soundfont_path":       soundFontReceipt.AbsPath,
		"program_name_sample":  soundFontReceipt.ProgramNameSample,
		"soundfont_cache_hit":  soundFontReceipt.CacheHit,
		"produces_audio_asset": false, // 返听不产 wav（604/S2 同口径）
	})
}

// handleLegameAuditionStop 实现 POST /agent/legame/audition/stop（幂等）。
func (s *Server) handleLegameAuditionStop(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeLegameAuditionRequest(w, r)
	if !ok {
		return
	}
	send := s.lessonKernelSendFunc()
	if send == nil {
		writeLegameAuditionError(w, http.StatusServiceUnavailable, "kernel_unavailable", "内核发送缝未接，返听不可用")
		return
	}
	player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
	stopReceipt, err := player.Stop(r.Context())
	if err != nil {
		writeLegameAuditionKernelError(w, err)
		return
	}
	// stop 停的是全局 transport（FIX-AUDITION-ANSWER-1）：本 server 装配过课程/材料试听轨
	// 时恢复其可闻 + 按记录恢复课程/材料试听期间临时静音的学生作答轨，并把所有课程/
	// 材料/返听会话翻 stopped（不只翻被点的这条，避免「状态说在响、实际无声」）。
	// answer 自己不改作答轨静音态；从未装配过材料轨=不下发额外轨面命令（命令尾不变）。
	if s.hasMaterialAuditionSessions() {
		if restoreErr := s.restoreAuditionTrackAudibility(r.Context(), player); restoreErr != nil {
			writeLegameAuditionKernelError(w, restoreErr)
			return
		}
	}
	if muted := s.takeMutedAnswerTracks(); len(muted) > 0 {
		if restoreErr := s.restoreMutedAnswerTracks(r.Context(), player, muted); restoreErr != nil {
			writeLegameAuditionKernelError(w, restoreErr)
			return
		}
	}
	// FIX-PRACTICE-AUDITION-ADVANCE-1：停止后恢复该步 click_enabled（试听开始时关的）。
	if clickErr := s.restoreClickAfterAudition(r.Context(), send); clickErr != nil {
		writeLegameAuditionKernelError(w, clickErr)
		return
	}
	s.markAllAuditionSessionsStopped()
	key := auditionReturnKey(request.ProjectUUID, request.StepID)
	if state, found := s.legameAuditionReturnState(key); found {
		state.IsPlaying = false
		state.PositionSec = 0
		s.setLegameAuditionReturnState(key, state)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"is_playing": stopReceipt.IsPlaying,
		"commands":   stopReceipt.Commands,
	})
}

// handleLegameAuditionStatus 实现 POST /agent/legame/audition/status（只读最近状态，不猜）。
func (s *Server) handleLegameAuditionStatus(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeLegameAuditionRequest(w, r)
	if !ok {
		return
	}
	state, found := s.legameAuditionReturnState(auditionReturnKey(request.ProjectUUID, request.StepID))
	if !found {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":         true,
			"active":     false,
			"is_playing": false,
			"step_id":    request.StepID,
			"message":    "还没有开始返听——点『听听我写的』开始。",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                  true,
		"active":              true,
		"step_id":             state.StepID,
		"answer_track":        state.AnswerTrack,
		"track_id":            state.TrackID,
		"clip_id":             state.ClipID,
		"plugin_id":           state.InstrumentID,
		"fx_plugin_id":        state.FXPluginID,
		"instrument_bank":     state.InstrumentBank,
		"instrument_preset":   state.InstrumentPreset,
		"window_seconds":      []float64{state.StartSeconds, state.EndSeconds},
		"params_verified":     state.ParamsVerified,
		"is_playing":          state.IsPlaying,
		"position_seconds":    state.PositionSec,
		"degraded":            state.Degraded,
		"degraded_reason":     state.DegradedReason,
		"soundfont_loaded":    state.SoundFontLoaded,
		"soundfont_path":      state.SoundFontPath,
		"program_name_sample": state.ProgramNameSample,
		"soundfont_cache_hit": state.SoundFontCacheHit,
	})
}

// handleLegameAuditionSwitchFX 实现 POST /agent/legame/audition/switch_fx：
// 停播→换尾部 FX→再播；rack 删节点未证时降级保留旧 FX + 挂新 FX 并如实披露。
func (s *Server) handleLegameAuditionSwitchFX(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeLegameAuditionRequest(w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(request.FXPluginIdentifier) == "" && strings.TrimSpace(request.FXNeedle) == "" {
		writeLegameAuditionError(w, http.StatusBadRequest, "missing_fx", "switch_fx 需要 fx_plugin_identifier 或 fx_needle（要换成哪个效果器）")
		return
	}
	key := auditionReturnKey(request.ProjectUUID, request.StepID)
	state, found := s.legameAuditionReturnState(key)
	if !found {
		writeLegameAuditionError(w, http.StatusConflict, "audition_not_started", "还没有开始返听——先点『听听我写的』再切换效果器")
		return
	}
	send := s.lessonKernelSendFunc()
	if send == nil {
		writeLegameAuditionError(w, http.StatusServiceUnavailable, "kernel_unavailable", "内核发送缝未接，返听不可用")
		return
	}
	player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
	source := auditionnode.Source{
		TrackID:      state.TrackID,
		ClipID:       state.ClipID,
		StartSeconds: state.StartSeconds,
		EndSeconds:   state.EndSeconds,
		Loop:         true,
	}
	// FIX-AUDITION-ANSWER-1：切换 FX 也是（重）起播——先停课程/材料试听（本 key 自身
	// 不在停表内），静音材料试听轨，保持「最后激活者赢」；stop/status/switch_fx 形状不变。
	if _, stopOthersErr := s.stopActiveAuditionSessions(r.Context(), player, "", "", key); stopOthersErr != nil {
		writeLegameAuditionKernelError(w, stopOthersErr)
		return
	}
	if muteErr := s.silenceOtherAuditionTracks(r.Context(), player, ""); muteErr != nil {
		writeLegameAuditionKernelError(w, muteErr)
		return
	}
	switchReceipt, err := player.SwitchFX(r.Context(), source, state.FXPluginID, auditionnode.FXSlot{
		PluginID: request.FXPluginIdentifier,
		Needle:   request.FXNeedle,
	})
	if err != nil {
		writeLegameAuditionKernelError(w, err)
		return
	}
	state.FXPluginID = switchReceipt.NewPluginID
	state.IsPlaying = switchReceipt.IsPlaying
	state.Degraded = switchReceipt.Degraded
	state.DegradedReason = switchReceipt.DegradedReason
	s.setLegameAuditionReturnState(key, state)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                   true,
		"step_id":              request.StepID,
		"removed_plugin_id":    switchReceipt.RemovedPluginID,
		"new_plugin_id":        switchReceipt.NewPluginID,
		"degraded":             switchReceipt.Degraded,
		"degraded_reason":      switchReceipt.DegradedReason,
		"is_playing":           switchReceipt.IsPlaying,
		"commands":             switchReceipt.Commands,
		"produces_audio_asset": false,
	})
}
