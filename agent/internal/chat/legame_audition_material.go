package chat

// 607 LEGAME-AUDITION-MATERIAL-RUNTIME-1（S3b）：材料试听运行时（A1）。
//
// 消费 S2 侧车 vit.legame_audition_plan.v0（不改格式），把三种来源接到 auditionnode：
//
//	material_audio：add_track→rename_track→import_media_to_track(assets[].audio_clip.file，
//	                包内相对路径+sha 已由 projectpackage.LoadLegameAuditionPlan 对账)
//	                →（无乐器）→ fx_chain→transport loop/seek/play
//	material_midi ：add_track→rename_track→import_midi_to_track→instrument(Surge+soft-keys
//	                10 参读回)→fx_chain→transport
//	track         ：已有工程轨（按侧车轨名在 get_project_state 定位，不重建）→补挂
//	                instrument/fx_chain→transport（只播指定窗口，End=0 不猜）
//
// 全程零 start_render、零 audition.play_material；wav 只允许作为 audio_clip 的输入文件。
// 端点：POST /agent/legame/audition/material（起播/重播）+
//       POST /agent/legame/audition/material/{stop,status,switch_fx}（语义同 606 R1）。
// 失败码中文可读；侧车缺失/形态非法/资产 sha 不符 → fail-honest（404/422）；状态隔离
// 键=project_uuid|card_id|node|source|material|track；同键重复起播=复用已装配轨重播。
//
// 613-C INSTRUMENT-WIRING-1：乐器声明带 soundfont 时，装配/补挂乐器之后先做音色库
// 运行时接线（路径解析→状态补丁→set_plugin_state→载入校验→参数；实现见
// legame_instrument_soundfont.go），失败=该乐器装载失败并上报（不播放、不静默回退）；
// 回执带 soundfont_loaded / program_name_sample / soundfont_path / soundfont_cache_hit。
//
// FIX-AUDITION-EXCLUSIVE-1：legacy 材料状态按 target.Key 隔离（不同材料 key 各自起播），
// 过去与课程 play_ref 互不停 → 第二条试听与第一条 clip 叠加。现与课程 ref 共用
// 「全局单一活动试听」：起播先停其它活动者（任意 key，stop+clear loop），并按轨级
// 互斥静音其它材料试听轨/恢复当前轨（材料装配轨参与；「已有工程轨」来源不碰其静音态）；
// stop 后全局静音（课程+材料状态一起翻 stopped）。端点与回执形状不变。
//
// FIX-AUDITION-CLICK-PER-AUDITION-1：材料试听按 effective click（请求 → 侧车
// audition.click 声明 → 本次步已知 click）出/不出拍点；停止/被接管恢复该步值
//（都未知=零命令，不猜）。answer/practice 返听口径不变（仍临时静音）。

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"vit-daw-agent/internal/auditionnode"
	"vit-daw-agent/internal/legamedesign"
	"vit-daw-agent/internal/projectpackage"
)

// 材料来源闭集（S3b 只做三种；answer_track 属课程线 R1 端点）。
const (
	materialSourceAudio = "material_audio"
	materialSourceMIDI  = "material_midi"
	materialSourceTrack = "track"
)

type legameAuditionMaterialRequest struct {
	ProjectPath string `json:"project_path,omitempty"`
	ProjectUUID string `json:"project_uuid,omitempty"`
	CardID      string `json:"card_id,omitempty"`
	PlanPath    string `json:"plan_path,omitempty"` // 显式侧车路径（可选；否则工程包自动定位）
	NodeID      string `json:"node_id,omitempty"`
	SourceKind  string `json:"source_kind,omitempty"` // material_midi|material_audio|track
	Material    string `json:"material,omitempty"`
	Track       string `json:"track,omitempty"`
	// switch_fx 用：目标 FX 插件标识/needle（二者至少一个）。
	FXPluginIdentifier string `json:"fx_plugin_identifier,omitempty"`
	FXNeedle           string `json:"fx_needle,omitempty"`
	// Click 是本次试听的 effective 节拍器真值（FIX-AUDITION-CLICK-PER-AUDITION-1）：
	// 装配层算好，前端只读原样携带；缺席=侧车 click 声明 → 本次步已知 click。
	Click *bool `json:"click,omitempty"`
}

// legameAuditionMaterialState 是材料试听最近一次状态（status/stop/switch_fx 数据源）。
type legameAuditionMaterialState struct {
	Key                string
	PlanPath           string
	PlanSHA256         string
	CardID             string
	SourceKind         string
	MaterialID         string
	PlanTrackID        string
	TrackName          string
	TrackID            string
	ClipID             string
	InstrumentID       string
	FXPluginID         string
	FXPluginIDs        []string
	StartSeconds       float64
	EndSeconds         float64
	Loop               bool
	IsPlaying          bool
	PositionSec        float64
	ParamsVerified     int
	Degraded           bool
	DegradedReason     string
	AudioSelfContained bool
	FXParamsNotApplied bool
	// 613-C 音色库接线诊断面（卡 §7）：乐器声明带 soundfont 时才有意义。
	SoundFontLoaded   bool
	SoundFontPath     string
	ProgramNameSample string
	SoundFontCacheHit bool
	// MutedAnswerTracks 是本次材料试听期间临时静音的学生作答轨 id（FIX-AUDITION-
	// ANSWER-1：答题轨单独口径，stop/被接管时按此恢复；不碰学生编辑内容）。
	MutedAnswerTracks []string
	// ClickEnabled 是本次试听的 effective 节拍器真值（FIX-AUDITION-CLICK-PER-
	// AUDITION-1；未知=nil，回执不披露）。
	ClickEnabled *bool
	// UpdatedAt 是 B2-A FIX-FREE-STATE-HANDOFF-TARGET-1 的活动会话排序面：由
	// setLegameAuditionMaterialState 在每次（重）起播/换 FX 重播时刷新，只用于
	// "最近 active，或最后 started" 的只读选择；不改起播语义。
	UpdatedAt time.Time
}

// materialAuditionKey 是材料试听状态键（工程+卡+节点/来源；A/B 工程不串）。
func materialAuditionKey(projectUUID, cardID, nodeID, sourceKind, material, track string) string {
	parts := []string{
		strings.ToLower(strings.TrimSpace(projectUUID)),
		strings.TrimSpace(cardID),
		strings.TrimSpace(nodeID),
		strings.TrimSpace(sourceKind),
		strings.TrimSpace(material),
		strings.TrimSpace(track),
	}
	return "material|" + strings.Join(parts, "|")
}

func (s *Server) setLegameAuditionMaterialState(key string, state legameAuditionMaterialState) {
	s.auditionMaterialMu.Lock()
	defer s.auditionMaterialMu.Unlock()
	if s.auditionMaterials == nil {
		s.auditionMaterials = map[string]legameAuditionMaterialState{}
	}
	// B2-A: every setter write is a (re)start/replay boundary; the timestamp is
	// the only ordering clue the in-memory store has (stop marks IsPlaying
	// without rewriting through this setter).
	state.UpdatedAt = time.Now().UTC()
	s.auditionMaterials[key] = state
}

func (s *Server) legameAuditionMaterialState(key string) (legameAuditionMaterialState, bool) {
	s.auditionMaterialMu.Lock()
	defer s.auditionMaterialMu.Unlock()
	state, ok := s.auditionMaterials[key]
	return state, ok
}

// latestMaterialAuditionState is the B2-A FIX-FREE-STATE-HANDOFF-TARGET-1
// read-only active-session accessor: a currently playing material audition is
// preferred, otherwise the last started (UpdatedAt) session. It only reads the
// status records — play/stop/switch_fx semantics are untouched.
func (s *Server) latestMaterialAuditionState() (legameAuditionMaterialState, bool) {
	if s == nil {
		return legameAuditionMaterialState{}, false
	}
	s.auditionMaterialMu.Lock()
	defer s.auditionMaterialMu.Unlock()
	var playing, last legameAuditionMaterialState
	playingOK, lastOK := false, false
	for _, state := range s.auditionMaterials {
		if strings.TrimSpace(state.TrackID) == "" {
			continue
		}
		if !lastOK || state.UpdatedAt.After(last.UpdatedAt) {
			last, lastOK = state, true
		}
		if state.IsPlaying && (!playingOK || state.UpdatedAt.After(playing.UpdatedAt)) {
			playing, playingOK = state, true
		}
	}
	if playingOK {
		return playing, true
	}
	return last, lastOK
}

// decodeLegameAuditionMaterialRequest 解码 POST 体并校验身份/侧车定位（400 中文）。
func decodeLegameAuditionMaterialRequest(w http.ResponseWriter, r *http.Request) (*legameAuditionMaterialRequest, bool) {
	if r.Method != http.MethodPost {
		writeLegameAuditionError(w, http.StatusMethodNotAllowed, "method_not_allowed", "请用 POST")
		return nil, false
	}
	var request legameAuditionMaterialRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeLegameAuditionError(w, http.StatusBadRequest, "invalid_json", "请求体不是合法 JSON: "+err.Error())
		return nil, false
	}
	hasIdentity := strings.TrimSpace(request.ProjectPath) != "" && strings.TrimSpace(request.ProjectUUID) != ""
	hasExplicitPlan := strings.TrimSpace(request.PlanPath) != ""
	if !hasIdentity && !hasExplicitPlan {
		writeLegameAuditionError(w, http.StatusBadRequest, "missing_plan_identity", "需要工程身份（project_path/project_uuid）或显式 plan_path 指定侧车")
		return nil, false
	}
	return &request, true
}

// materialTarget 是解析后的试听目标（侧车+节点/来源+资产+链/乐器）。
type materialTarget struct {
	Key                string
	Loaded             *projectpackage.LegameAuditionPlanResult
	Audition           *legamedesign.PlanAudition
	SourceKind         string
	MaterialID         string
	PlanTrackID        string
	PlanTrack          *legamedesign.PlanTrack
	Asset              *projectpackage.LegameAuditionAsset
	Chain              *legamedesign.PlanFXChain
	Instrument         *auditionnode.Instrument
	TrackName          string
	Loop               bool
	FXParamsNotApplied bool
	// 613-C：乐器音色库声明（设计源相对路径 → 解析后绝对路径）与数值参数。
	PluginRef       string
	SoundFontRel    string
	SoundFontAbs    string
	SoundFontParams map[string]float64
}

// mapAuditionPlanLoadError 把侧车加载错误映射为中文失败码（fail-honest）。
func mapAuditionPlanLoadError(w http.ResponseWriter, err error) {
	switch {
	case strings.Contains(err.Error(), projectpackage.ErrAuditionPlanMissing.Error()):
		writeLegameAuditionError(w, http.StatusNotFound, "audition_plan_missing", "找不到可用的试听/装配侧车："+err.Error()+"（旧缓存需重编译，或工程未启用乐局）")
	case strings.Contains(err.Error(), projectpackage.ErrAuditionPlanAssetMismatch.Error()):
		writeLegameAuditionError(w, http.StatusUnprocessableEntity, "audition_plan_asset_mismatch", "侧车资产文件缺失或 sha256 不符（fail-closed，不猜）："+err.Error())
	default:
		writeLegameAuditionError(w, http.StatusUnprocessableEntity, "audition_plan_invalid", "试听/装配侧车非法："+err.Error())
	}
}

// findPlanInstrument 按 id 在侧车乐器表找定义（缺失=fail-honest）。
func findPlanInstrument(plan *legamedesign.AuditionPlan, id string) *legamedesign.PlanInstrument {
	for i := range plan.Instruments {
		if plan.Instruments[i].ID == id {
			return &plan.Instruments[i]
		}
	}
	return nil
}

// findPlanFXChain 按 id 在侧车效果器链表找定义（缺失=fail-honest）。
func findPlanFXChain(plan *legamedesign.AuditionPlan, id string) *legamedesign.PlanFXChain {
	for i := range plan.FXChains {
		if plan.FXChains[i].ID == id {
			return &plan.FXChains[i]
		}
	}
	return nil
}

// findPlanTrack 按 id 在侧车轨道表找定义（缺失=fail-honest）。
func findPlanTrack(plan *legamedesign.AuditionPlan, id string) *legamedesign.PlanTrack {
	for i := range plan.Tracks {
		if plan.Tracks[i].ID == id {
			return &plan.Tracks[i]
		}
	}
	return nil
}

// planInstrumentToRuntime 把侧车乐器定义转为 runtime 乐器：
// 侧车 instruments 无 params 字段（S2 格式不动）——Surge/中性键盘按 513 soft-keys 10 参
// 读回；其他插件只挂载不猜参（回执 note 披露）。
func planInstrumentToRuntime(pi *legamedesign.PlanInstrument) *auditionnode.Instrument {
	if pi == nil {
		return nil
	}
	runtimeInstrument := &auditionnode.Instrument{PluginID: pi.Plugin, Needle: pi.DisplayName}
	pluginLower := strings.ToLower(pi.Plugin + " " + pi.DisplayName)
	if pluginLower == "" || strings.Contains(pluginLower, "surge") || pi.Plugin == "" {
		// 缺省/中性键盘：Surge + soft-keys 10 参（与 513/527 逐字同源，读回 |Δ|≤1e-3）。
		runtimeInstrument.PluginID = auditionReturnSurgeIdentifier
		runtimeInstrument.Needle = auditionReturnSurgeNeedle
		runtimeInstrument.Params = auditionReturnSoftKeysParams
	}
	return runtimeInstrument
}

// planFXChainToRuntime 把侧车链转为 runtime 链（槽位按信号序；params 本卡不应用，回执披露）。
func planFXChainToRuntime(chain *legamedesign.PlanFXChain) (auditionnode.FXChain, bool) {
	if chain == nil {
		return auditionnode.FXChain{}, false
	}
	runtimeChain := auditionnode.FXChain{Slots: make([]auditionnode.FXSlot, 0, len(chain.Slots))}
	paramsPresent := false
	for _, slot := range chain.Slots {
		runtimeChain.Slots = append(runtimeChain.Slots, auditionnode.FXSlot{PluginID: slot.Plugin, Needle: ""})
		if len(slot.Params) > 0 {
			paramsPresent = true
		}
	}
	return runtimeChain, paramsPresent
}

// resolveMaterialTarget 解析一次材料试听目标（四种端点共用；不做内核命令）。
func (s *Server) resolveMaterialTarget(request *legameAuditionMaterialRequest) (*materialTarget, error, bool) {
	loaded, err := projectpackage.LoadLegameAuditionPlan(request.ProjectPath, request.ProjectUUID, request.CardID, request.PlanPath)
	if err != nil {
		return nil, err, false
	}
	plan := loaded.Plan
	var audition *legamedesign.PlanAudition
	nodeID := strings.TrimSpace(request.NodeID)
	if nodeID != "" {
		found := false
		for i := range plan.Nodes {
			if plan.Nodes[i].NodeID == nodeID && plan.Nodes[i].Audition != nil {
				audition = plan.Nodes[i].Audition
				found = true
				break
			}
		}
		if !found {
			return nil, errMaterialInvalid("侧车里找不到节点 %q 的 audition 声明（不要猜节点/窗口）", nodeID), true
		}
	}
	sourceKind := strings.TrimSpace(request.SourceKind)
	if audition == nil && sourceKind != "" {
		// 直接来源模式：优先复用声明同来源的节点（拿窗口）；无节点则材料来源用导入 clip 长度定尾。
		for i := range plan.Nodes {
			candidate := plan.Nodes[i].Audition
			if candidate == nil || candidate.SourceKind != sourceKind {
				continue
			}
			if sourceKind == materialSourceAudio || sourceKind == materialSourceMIDI {
				if strings.TrimSpace(request.Material) != "" && candidate.Material != request.Material {
					continue
				}
			}
			if sourceKind == materialSourceTrack && strings.TrimSpace(request.Track) != "" && candidate.Track != request.Track {
				continue
			}
			audition = candidate
			break
		}
		if audition == nil {
			audition = &legamedesign.PlanAudition{SourceKind: sourceKind}
		}
	}
	if audition == nil && sourceKind == "" {
		switch len(plan.Nodes) {
		case 0:
			return nil, errMaterialInvalid("侧车没有 audition 节点；请给 node_id 或 source_kind+material/track 直接指定来源"), true
		case 1:
			audition = plan.Nodes[0].Audition
		default:
			return nil, errMaterialInvalid("侧车有 %d 个 audition 节点；请给 node_id 或 source_kind 指定（不猜）", len(plan.Nodes)), true
		}
	}
	if audition == nil {
		return nil, errMaterialInvalid("无法解析试听声明"), true
	}
	resolvedKind := audition.SourceKind
	if strings.TrimSpace(request.SourceKind) != "" {
		resolvedKind = strings.TrimSpace(request.SourceKind)
	}
	switch resolvedKind {
	case materialSourceAudio, materialSourceMIDI, materialSourceTrack:
	case "answer_track":
		return nil, errMaterialInvalid("answer_track 来源请用课程线返听端点 /agent/legame/audition/answer（实践步 R1）"), true
	default:
		return nil, errMaterialInvalid("source_kind=%q 不在 S3b 闭集（material_midi|material_audio|track）", resolvedKind), true
	}
	target := &materialTarget{
		Loaded:     loaded,
		Audition:   audition,
		SourceKind: resolvedKind,
	}
	target.Loop = audition.Transport.Loop
	if audition.Material != "" {
		target.MaterialID = audition.Material
	}
	if resolvedKind == materialSourceAudio || resolvedKind == materialSourceMIDI {
		if strings.TrimSpace(request.Material) != "" {
			target.MaterialID = strings.TrimSpace(request.Material)
		}
		if target.MaterialID == "" {
			return nil, errMaterialInvalid("%s 来源缺 material id", resolvedKind), true
		}
		expectedKind := "audio_clip"
		if resolvedKind == materialSourceMIDI {
			expectedKind = "midi_reference"
		}
		for i := range loaded.Assets {
			if loaded.Assets[i].MaterialID == target.MaterialID {
				target.Asset = &loaded.Assets[i]
				break
			}
		}
		if target.Asset == nil {
			return nil, errMaterialInvalid("侧车资产表没有 material=%q（material_audio 用 audio_clip、material_midi 用 midi_reference；缺资产=不猜）", target.MaterialID), true
		}
		if target.Asset.Kind != expectedKind {
			return nil, errMaterialInvalid("材料 %q kind=%q 与 source_kind=%q 不匹配（须 %s）", target.MaterialID, target.Asset.Kind, resolvedKind, expectedKind), true
		}
	}
	if resolvedKind == materialSourceTrack {
		trackID := audition.Track
		if strings.TrimSpace(request.Track) != "" {
			trackID = strings.TrimSpace(request.Track)
		}
		if trackID == "" {
			return nil, errMaterialInvalid("track 来源缺 track id（侧车 tracks[]）"), true
		}
		target.PlanTrackID = trackID
		target.PlanTrack = findPlanTrack(plan, trackID)
		if target.PlanTrack == nil {
			return nil, errMaterialInvalid("侧车轨道表没有 track=%q（已有轨来源按侧车轨定义解析）", trackID), true
		}
		target.TrackName = target.PlanTrack.Name
	}
	// 乐器：material_audio 无乐器（声明了=装配错，fail-honest）；MIDI 材料缺省 Surge+soft-keys；
	// 已有轨按节点/轨声明补挂。
	if resolvedKind == materialSourceAudio {
		if audition.Instrument != "" {
			return nil, errMaterialInvalid("audio 材料不挂乐器（audition.instrument=%q 与 audio_clip 冲突）", audition.Instrument), true
		}
	} else {
		instrumentID := audition.Instrument
		if instrumentID == "" && target.PlanTrack != nil {
			instrumentID = target.PlanTrack.Instrument
		}
		switch {
		case instrumentID != "":
			pi := findPlanInstrument(plan, instrumentID)
			if pi == nil {
				return nil, errMaterialInvalid("侧车乐器表没有 instrument=%q", instrumentID), true
			}
			target.Instrument = planInstrumentToRuntime(pi)
			target.PluginRef = pi.Plugin
			target.SoundFontParams = pi.Params
			// 613-C：声明了音色库 → 先解析文件路径（零内核写，找不到=失败并给两处候选）。
			if strings.TrimSpace(pi.SoundFont) != "" {
				soundFontAbs, resolveErr := s.resolveSoundFontPath(loaded, pi.SoundFont)
				if resolveErr != nil {
					return nil, resolveErr, true
				}
				target.SoundFontRel = pi.SoundFont
				target.SoundFontAbs = soundFontAbs
			}
		case resolvedKind == materialSourceMIDI:
			target.Instrument = &auditionnode.Instrument{
				PluginID: auditionReturnSurgeIdentifier,
				Needle:   auditionReturnSurgeNeedle,
				Params:   auditionReturnSoftKeysParams,
			}
		}
	}
	// FX 链：节点声明优先，否则已有轨的 fx_chain。
	chainID := audition.Chain
	if chainID == "" && target.PlanTrack != nil {
		chainID = target.PlanTrack.FXChain
	}
	if chainID != "" {
		chain := findPlanFXChain(plan, chainID)
		if chain == nil {
			return nil, errMaterialInvalid("侧车效果器链表没有 chain=%q", chainID), true
		}
		runtimeChain, paramsPresent := planFXChainToRuntime(chain)
		target.Chain = chain
		target.FXParamsNotApplied = paramsPresent
		_ = runtimeChain
	}
	target.Key = materialAuditionKey(request.ProjectUUID, loaded.CardID, nodeID, resolvedKind, target.MaterialID, target.PlanTrackID)
	return target, nil, false
}

// materialError 是材料端点错误（带中文码，HTTP 状态由调用方按 errMaterialInvalid 处理）。
type materialError struct {
	code    string
	message string
}

func (e *materialError) Error() string { return e.code + ": " + e.message }

// errMaterialInvalid 构造材料端点输入/侧车声明错误（422）。
func errMaterialInvalid(format string, args ...any) error {
	return &materialError{code: "audition_material_invalid", message: fmt.Sprintf(format, args...)}
}

// mapMaterialResolveError 映射材料目标解析错误（侧车加载类 vs 声明类 vs 613-C 音色库）。
func mapMaterialResolveError(w http.ResponseWriter, err error) {
	var soundFontErr *soundFontRunError
	if errors.As(err, &soundFontErr) {
		writeLegameAuditionSoundFontError(w, err)
		return
	}
	if materialErr, ok := err.(*materialError); ok {
		writeLegameAuditionError(w, http.StatusUnprocessableEntity, materialErr.code, materialErr.message)
		return
	}
	mapAuditionPlanLoadError(w, err)
}

// findMaterialTrackName 在侧车轨道表里找该材料的装配轨名（没有=用材料 id；不改侧车）。
func findMaterialTrackName(plan *legamedesign.AuditionPlan, materialID string) string {
	for i := range plan.Tracks {
		if plan.Tracks[i].Material == materialID || plan.Tracks[i].InitialMaterial == materialID {
			if strings.TrimSpace(plan.Tracks[i].Name) != "" {
				return plan.Tracks[i].Name
			}
		}
	}
	return materialID
}

// materialWindow 计算材料试听秒窗：侧车 transport 优先；End=0 开窗用导入 clip 长度定尾
// （不猜；clip 长度也不可得=fail-honest）。
func materialWindow(transport legamedesign.PlanTransport, clipLengthSeconds float64) (start, end float64, err error) {
	start = transport.StartSeconds
	end = transport.EndSeconds
	if end > start {
		return start, end, nil
	}
	if clipLengthSeconds > 0 {
		end = start + clipLengthSeconds
		return start, end, nil
	}
	return 0, 0, errMaterialInvalid("侧车试听窗口未定尾且导入片段长度不可得（Start=%v End=%v），无法确定返听区间", start, end)
}

// materialAuditionClick 解析材料试听的 effective click（FIX-AUDITION-CLICK-PER-
// AUDITION-1）：请求显式值（前端由装配层算好的 per-audition 值）优先 → 侧车
// audition.click 声明 → 本次步已知 click；都未知=不下发命令（不猜）。
func (s *Server) materialAuditionClick(requestClick *bool, target *materialTarget) (enabled, known bool) {
	if requestClick != nil {
		return *requestClick, true
	}
	if target != nil && target.Audition != nil && target.Audition.Click != nil {
		return *target.Audition.Click, true
	}
	return s.auditionClickEffective(nil)
}

// materialResponse 构造材料试听回执（成功面；produces_audio_asset 恒 false）。
func materialResponse(target *materialTarget, state legameAuditionMaterialState, commands []string, replay bool) map[string]any {
	instrumentID := state.InstrumentID
	response := map[string]any{
		"ok":                    true,
		"source_kind":           state.SourceKind,
		"card_id":               state.CardID,
		"plan_path":             state.PlanPath,
		"plan_sha256":           state.PlanSHA256,
		"node_id":               "",
		"material_id":           state.MaterialID,
		"plan_track_id":         state.PlanTrackID,
		"track_id":              state.TrackID,
		"clip_id":               state.ClipID,
		"instrument_plugin_id":  instrumentID,
		"params_verified":       state.ParamsVerified,
		"fx_plugin_ids":         state.FXPluginIDs,
		"window_seconds":        []float64{state.StartSeconds, state.EndSeconds},
		"is_playing":            state.IsPlaying,
		"position_seconds":      state.PositionSec,
		"commands":              commands,
		"replay":                replay,
		"degraded":              state.Degraded,
		"degraded_reason":       state.DegradedReason,
		"produces_audio_asset":  false, // 材料试听不产 wav（wav 只作 audio_clip 输入文件）
		"audio_self_contained":  state.AudioSelfContained,
		"fx_params_not_applied": state.FXParamsNotApplied,
		// 613-C 诊断面：乐器音色库装载结果（缺省声明时 false/空）。
		"soundfont_loaded":    state.SoundFontLoaded,
		"soundfont_path":      state.SoundFontPath,
		"program_name_sample": state.ProgramNameSample,
		"soundfont_cache_hit": state.SoundFontCacheHit,
	}
	if target != nil && target.PlanTrackID != "" {
		response["track_name"] = target.TrackName
	}
	// FIX-AUDITION-CLICK-PER-AUDITION-1：披露本次试听的 effective 节拍器真值（未知=不写）。
	if state.ClickEnabled != nil {
		response["click_enabled"] = *state.ClickEnabled
	}
	return response
}

// handleLegameAuditionMaterial 实现 POST /agent/legame/audition/material（材料/已有轨起播/重播）。
func (s *Server) handleLegameAuditionMaterial(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeLegameAuditionMaterialRequest(w, r)
	if !ok {
		return
	}
	target, err, _ := s.resolveMaterialTarget(request)
	if err != nil {
		mapMaterialResolveError(w, err)
		return
	}
	send := s.lessonKernelSendFunc()
	if send == nil {
		writeLegameAuditionError(w, http.StatusServiceUnavailable, "kernel_unavailable", "内核发送缝未接，材料试听不可用")
		return
	}
	player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
	ctx := r.Context()
	// FIX-AUDITION-CLICK-PER-AUDITION-1：effective click（请求 → 侧车声明 → 本次步已知；
	// 都未知=零命令）。与课程 play_ref 同口径，运行期只读。
	clickEnabled, clickKnown := s.materialAuditionClick(request.Click, target)
	// 全局单一活动试听（FIX-AUDITION-EXCLUSIVE-1 / FIX-AUDITION-ANSWER-1）：legacy
	// 材料任意 key、课程 ref 与 answer 返听共用同一条 transport；新起播先停其它活动者
	// （最后激活者赢）。
	if _, stopOthersErr := s.stopActiveAuditionSessions(ctx, player, "", target.Key, ""); stopOthersErr != nil {
		writeLegameAuditionKernelError(w, stopOthersErr)
		return
	}
	// 同键已装配：复用轨/clip/window 重播（不重复建轨/挂插件）。
	if existing, found := s.legameAuditionMaterialState(target.Key); found && existing.TrackID != "" {
		if muteErr := s.silenceOtherAuditionTracks(ctx, player, existing.TrackID); muteErr != nil {
			writeLegameAuditionKernelError(w, muteErr)
			return
		}
		mutedAnswerTracks, muteErr := s.muteStudentAnswerTracks(ctx, player, existing.TrackID)
		if muteErr != nil {
			writeLegameAuditionKernelError(w, muteErr)
			return
		}
		// 重播：上一次记录里已静音的作答轨会被幂等跳过，并回旧记录（否则 stop 漏恢复）。
		existing.MutedAnswerTracks = mergeMutedAnswerTracks(existing.MutedAnswerTracks, mutedAnswerTracks)
		if clickKnown {
			value := clickEnabled
			existing.ClickEnabled = &value
		}
		// FIX-AUDITION-CLICK-PER-AUDITION-1：材料试听按 effective click 出/不出拍点。
		if clickErr := s.applyAuditionClick(ctx, send, clickEnabled, clickKnown); clickErr != nil {
			writeLegameAuditionKernelError(w, clickErr)
			return
		}
		playReceipt, replayErr := player.PlayTransport(ctx, existing.StartSeconds, existing.EndSeconds, existing.Loop)
		if replayErr != nil {
			if restoreErr := s.restoreMutedAnswerTracks(ctx, player, existing.MutedAnswerTracks); restoreErr == nil {
				existing.MutedAnswerTracks = nil
			}
			_ = s.restoreClickAfterAudition(ctx, send) // 起播失败：恢复刚关掉的 click
			writeLegameAuditionKernelError(w, replayErr)
			return
		}
		existing.IsPlaying = playReceipt.IsPlaying
		existing.PositionSec = playReceipt.PositionSeconds
		s.setLegameAuditionMaterialState(target.Key, existing)
		writeJSON(w, http.StatusOK, materialResponse(target, existing, playReceipt.Commands, true))
		return
	}
	transport := target.Audition.Transport
	runtimeChain, fxParamsPresent := planFXChainToRuntime(target.Chain)
	state := legameAuditionMaterialState{
		Key:                target.Key,
		PlanPath:           target.Loaded.PlanPath,
		PlanSHA256:         target.Loaded.PlanSHA256,
		CardID:             target.Loaded.CardID,
		SourceKind:         target.SourceKind,
		MaterialID:         target.MaterialID,
		PlanTrackID:        target.PlanTrackID,
		Loop:               transport.Loop,
		FXParamsNotApplied: fxParamsPresent,
		AudioSelfContained: target.SourceKind != materialSourceAudio, // audio=reference_original（不复制媒体）
	}
	var commands []string
	var startSeconds, endSeconds float64
	if target.SourceKind == materialSourceTrack {
		trackID, trackErr := player.FindTrackByName(ctx, target.TrackName)
		if trackErr != nil {
			writeLegameAuditionKernelError(w, trackErr)
			return
		}
		chainReceipt, chainErr := player.EnsureTrackChain(ctx, trackID, target.Instrument, runtimeChain)
		if chainErr != nil {
			writeLegameAuditionKernelError(w, chainErr)
			return
		}
		state.TrackID = trackID
		state.TrackName = target.TrackName
		state.InstrumentID = chainReceipt.InstrumentPluginID
		state.ParamsVerified = chainReceipt.ParamsVerified
		state.FXPluginIDs = chainReceipt.FXPluginIDs
		if len(chainReceipt.FXPluginIDs) > 0 {
			state.FXPluginID = chainReceipt.FXPluginIDs[len(chainReceipt.FXPluginIDs)-1]
		}
		commands = append(commands, chainReceipt.Commands...)
		// 已有轨来源没有导入 clip：End=0 不猜（须侧车给 window；缺= fail-honest）。
		if !(transport.EndSeconds > transport.StartSeconds) {
			writeLegameAuditionError(w, http.StatusUnprocessableEntity, "audition_window_unknown", "已有轨来源的侧车 transport 未定尾（End=0），无法确定试听区间（不猜；请在侧车补 window）")
			return
		}
		startSeconds, endSeconds = transport.StartSeconds, transport.EndSeconds
	} else {
		assembly, assemblyErr := player.AssembleMaterialTrack(ctx, auditionnode.MaterialTrackSpec{
			TrackName: findMaterialTrackName(target.Loaded.Plan, target.MaterialID),
			Material: auditionnode.MaterialAsset{
				MaterialID: target.Asset.MaterialID, Kind: target.Asset.Kind,
				FilePath: target.Asset.AbsPath, SHA256: target.Asset.SHA256,
			},
			Instrument: target.Instrument,
			FXChain:    runtimeChain,
		})
		if assemblyErr != nil {
			writeLegameAuditionKernelError(w, assemblyErr)
			return
		}
		state.TrackID = assembly.TrackID
		state.ClipID = assembly.ClipID
		state.TrackName = findMaterialTrackName(target.Loaded.Plan, target.MaterialID)
		state.InstrumentID = assembly.InstrumentPluginID
		state.ParamsVerified = assembly.ParamsVerified
		state.FXPluginIDs = assembly.FXPluginIDs
		if len(assembly.FXPluginIDs) > 0 {
			state.FXPluginID = assembly.FXPluginIDs[len(assembly.FXPluginIDs)-1]
		}
		commands = append(commands, assembly.Commands...)
		startSeconds, endSeconds, err = materialWindow(transport, assembly.ClipLengthSeconds)
		if err != nil {
			mapMaterialResolveError(w, err)
			return
		}
	}
	// 613-C：乐器声明带音色库 → 播放前完成状态补丁 + 载入校验 + bank/音色号参数；
	// 任一步失败 = 该乐器装载失败（端点错误返回，不播放、不静默回退）。
	if target.SoundFontAbs != "" {
		soundFontReceipt, soundFontErr := s.applyInstrumentSoundFont(
			ctx, send, target.Loaded, state.TrackID, state.InstrumentID,
			target.PluginRef, target.SoundFontAbs, target.SoundFontParams)
		if soundFontErr != nil {
			writeLegameAuditionSoundFontError(w, soundFontErr)
			return
		}
		state.SoundFontLoaded = soundFontReceipt.Loaded
		state.SoundFontPath = soundFontReceipt.AbsPath
		state.ProgramNameSample = soundFontReceipt.ProgramNameSample
		state.SoundFontCacheHit = soundFontReceipt.CacheHit
		commands = append(commands, soundFontReceipt.Commands...)
	}
	// 轨级互斥：起播前其它材料试听轨静音、本轨取消静音（只停 transport 不足以防叠加）。
	if muteErr := s.silenceOtherAuditionTracks(ctx, player, state.TrackID); muteErr != nil {
		writeLegameAuditionKernelError(w, muteErr)
		return
	}
	// 答题轨单独口径：试听期间临时静音当前可闻的学生作答轨（停止时按记录恢复）。
	mutedAnswerTracks, muteErr := s.muteStudentAnswerTracks(ctx, player, state.TrackID)
	if muteErr != nil {
		writeLegameAuditionKernelError(w, muteErr)
		return
	}
	state.MutedAnswerTracks = mutedAnswerTracks
	if clickKnown {
		value := clickEnabled
		state.ClickEnabled = &value
	}
	// FIX-AUDITION-CLICK-PER-AUDITION-1：材料试听按 effective click 出/不出拍点。
	if clickErr := s.applyAuditionClick(ctx, send, clickEnabled, clickKnown); clickErr != nil {
		writeLegameAuditionKernelError(w, clickErr)
		return
	}
	playReceipt, playErr := player.PlayTransport(ctx, startSeconds, endSeconds, state.Loop)
	if playErr != nil {
		if restoreErr := s.restoreMutedAnswerTracks(ctx, player, state.MutedAnswerTracks); restoreErr == nil {
			state.MutedAnswerTracks = nil
		}
		_ = s.restoreClickAfterAudition(ctx, send) // 起播失败：恢复刚关掉的 click
		writeLegameAuditionKernelError(w, playErr)
		return
	}
	state.StartSeconds = startSeconds
	state.EndSeconds = endSeconds
	state.IsPlaying = playReceipt.IsPlaying
	state.PositionSec = playReceipt.PositionSeconds
	s.setLegameAuditionMaterialState(target.Key, state)
	commands = append(commands, playReceipt.Commands...)
	writeJSON(w, http.StatusOK, materialResponse(target, state, commands, false))
}

// handleLegameAuditionMaterialStop 实现 POST /agent/legame/audition/material/stop（幂等）。
func (s *Server) handleLegameAuditionMaterialStop(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeLegameAuditionMaterialRequest(w, r)
	if !ok {
		return
	}
	// 侧车/目标解析保留为 stop 的输入校验（失败码与旧行为一致）；stop 停的是全局
	// transport，故不再只翻本 key。
	if _, err, _ := s.resolveMaterialTarget(request); err != nil {
		mapMaterialResolveError(w, err)
		return
	}
	send := s.lessonKernelSendFunc()
	if send == nil {
		writeLegameAuditionError(w, http.StatusServiceUnavailable, "kernel_unavailable", "内核发送缝未接，材料试听不可用")
		return
	}
	player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
	stopReceipt, stopErr := player.Stop(r.Context())
	if stopErr != nil {
		writeLegameAuditionKernelError(w, stopErr)
		return
	}
	if muteErr := s.restoreAuditionTrackAudibility(r.Context(), player); muteErr != nil {
		writeLegameAuditionKernelError(w, muteErr)
		return
	}
	// 答题轨单独口径：恢复试听期间临时静音的学生作答轨（全部会话记录）。
	if muted := s.takeMutedAnswerTracks(); len(muted) > 0 {
		if muteErr := s.restoreMutedAnswerTracks(r.Context(), player, muted); muteErr != nil {
			writeLegameAuditionKernelError(w, muteErr)
			return
		}
	}
	// FIX-PRACTICE-AUDITION-ADVANCE-1：停止后恢复该步 click_enabled（试听开始时关的）。
	if clickErr := s.restoreClickAfterAudition(r.Context(), send); clickErr != nil {
		writeLegameAuditionKernelError(w, clickErr)
		return
	}
	// stop 停的是全局 transport：所有课程/材料/answer 返听会话一起翻 stopped（全局静音真值）。
	s.markAllAuditionSessionsStopped()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "is_playing": stopReceipt.IsPlaying, "commands": stopReceipt.Commands,
	})
}

// handleLegameAuditionMaterialStatus 实现 POST /agent/legame/audition/material/status（只读最近状态）。
func (s *Server) handleLegameAuditionMaterialStatus(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeLegameAuditionMaterialRequest(w, r)
	if !ok {
		return
	}
	target, err, _ := s.resolveMaterialTarget(request)
	if err != nil {
		mapMaterialResolveError(w, err)
		return
	}
	state, found := s.legameAuditionMaterialState(target.Key)
	if !found {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "active": false, "is_playing": false,
			"source_kind": target.SourceKind, "card_id": target.Loaded.CardID,
			"message": "还没有开始材料试听——先 POST /agent/legame/audition/material。",
		})
		return
	}
	response := materialResponse(target, state, nil, false)
	response["active"] = true
	writeJSON(w, http.StatusOK, response)
}

// handleLegameAuditionMaterialSwitchFX 实现 POST /agent/legame/audition/material/switch_fx：
// 停播→换尾部 FX→再播；rack 删节点不可用时降级保留旧 FX + 追加新 FX 并回执 degraded。
func (s *Server) handleLegameAuditionMaterialSwitchFX(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeLegameAuditionMaterialRequest(w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(request.FXPluginIdentifier) == "" && strings.TrimSpace(request.FXNeedle) == "" {
		writeLegameAuditionError(w, http.StatusBadRequest, "missing_fx", "switch_fx 需要 fx_plugin_identifier 或 fx_needle（要换成哪个效果器）")
		return
	}
	target, err, _ := s.resolveMaterialTarget(request)
	if err != nil {
		mapMaterialResolveError(w, err)
		return
	}
	state, found := s.legameAuditionMaterialState(target.Key)
	if !found || state.TrackID == "" {
		writeLegameAuditionError(w, http.StatusConflict, "audition_not_started", "还没有开始材料试听——先 POST /agent/legame/audition/material 再切换效果器")
		return
	}
	send := s.lessonKernelSendFunc()
	if send == nil {
		writeLegameAuditionError(w, http.StatusServiceUnavailable, "kernel_unavailable", "内核发送缝未接，材料试听不可用")
		return
	}
	player := auditionnode.NewPlayer(auditionnode.SendFunc(send))
	ctx := r.Context()
	// FIX-AUDITION-CLICK-PER-AUDITION-1：换 FX 重播也是（重）起播，click 同口径。
	clickEnabled, clickKnown := s.materialAuditionClick(request.Click, target)
	// 全局单一活动试听：切换 FX 也是（重）起播，先停其它活动者（本 key 自身交给下面的 stop）。
	if _, stopOthersErr := s.stopActiveAuditionSessions(ctx, player, "", target.Key, ""); stopOthersErr != nil {
		writeLegameAuditionKernelError(w, stopOthersErr)
		return
	}
	commands := make([]string, 0)
	stopReceipt, stopErr := player.Stop(ctx)
	if stopErr != nil {
		writeLegameAuditionKernelError(w, stopErr)
		return
	}
	commands = append(commands, stopReceipt.Commands...)
	degraded := false
	degradedReason := ""
	if state.FXPluginID != "" {
		if removeErr := player.RemoveFX(ctx, state.TrackID, state.FXPluginID); removeErr != nil {
			degraded = true
			degradedReason = "rack 内 FX 节点删除不可用：旧 FX 保留，追加新 FX（" + removeErr.Error() + "）"
		} else {
			commands = append(commands, "delete_plugin")
		}
	}
	mountReceipt, mountErr := player.MountFX(ctx, auditionnode.Source{TrackID: state.TrackID}, auditionnode.FXChain{
		Slots: []auditionnode.FXSlot{{PluginID: request.FXPluginIdentifier, Needle: request.FXNeedle}},
	})
	if mountErr != nil {
		writeLegameAuditionKernelError(w, mountErr)
		return
	}
	commands = append(commands, "rack_add_node(fx)")
	if len(mountReceipt.PluginIDs) > 0 {
		state.FXPluginID = mountReceipt.PluginIDs[len(mountReceipt.PluginIDs)-1]
		state.FXPluginIDs = mountReceipt.PluginIDs
	}
	// 轨级互斥：重播前其它材料试听轨静音、本轨取消静音。
	if muteErr := s.silenceOtherAuditionTracks(ctx, player, state.TrackID); muteErr != nil {
		writeLegameAuditionKernelError(w, muteErr)
		return
	}
	// 答题轨单独口径：重播期间临时静音当前可闻的学生作答轨（停止时按记录恢复）；
	// switch_fx 前可能已按本会话记录静音过，并回旧记录（否则 stop 漏恢复）。
	mutedAnswerTracks, muteErr := s.muteStudentAnswerTracks(ctx, player, state.TrackID)
	if muteErr != nil {
		writeLegameAuditionKernelError(w, muteErr)
		return
	}
	state.MutedAnswerTracks = mergeMutedAnswerTracks(state.MutedAnswerTracks, mutedAnswerTracks)
	// FIX-AUDITION-CLICK-PER-AUDITION-1：switch_fx 重播按 effective click 出/不出拍点。
	if clickErr := s.applyAuditionClick(ctx, send, clickEnabled, clickKnown); clickErr != nil {
		writeLegameAuditionKernelError(w, clickErr)
		return
	}
	playReceipt, playErr := player.PlayTransport(ctx, state.StartSeconds, state.EndSeconds, state.Loop)
	if playErr != nil {
		if restoreErr := s.restoreMutedAnswerTracks(ctx, player, state.MutedAnswerTracks); restoreErr == nil {
			state.MutedAnswerTracks = nil
		}
		_ = s.restoreClickAfterAudition(ctx, send) // 起播失败：恢复刚关掉的 click
		writeLegameAuditionKernelError(w, playErr)
		return
	}
	commands = append(commands, playReceipt.Commands...)
	if !(state.EndSeconds > state.StartSeconds) {
		writeLegameAuditionError(w, http.StatusConflict, "audition_window_unknown", "状态记录窗口未定尾，无法重播（先重新起播）")
		return
	}
	state.IsPlaying = playReceipt.IsPlaying
	state.PositionSec = playReceipt.PositionSeconds
	state.Degraded = degraded
	state.DegradedReason = degradedReason
	if clickKnown {
		value := clickEnabled
		state.ClickEnabled = &value
	}
	s.setLegameAuditionMaterialState(target.Key, state)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                   true,
		"card_id":              state.CardID,
		"source_kind":          state.SourceKind,
		"new_plugin_id":        state.FXPluginID,
		"fx_plugin_ids":        state.FXPluginIDs,
		"degraded":             degraded,
		"degraded_reason":      degradedReason,
		"is_playing":           state.IsPlaying,
		"commands":             commands,
		"produces_audio_asset": false,
	})
}
