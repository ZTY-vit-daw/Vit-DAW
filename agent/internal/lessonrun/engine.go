package lessonrun

// Engine（契约 §4）：状态机的编排外壳与消费缝宿主。谁算答案/谁判硬条件：
//   - 客观题答案=lessonbank 加载三验时程序复算（引擎不算）；发题=BuildPayload
//     （P5 唯一构造口）；判定=Grade（点选集合全等=§5-2）。LLM 文本在任何一层
//     不进入判定。
//   - 实践硬条件=lessonjudge 五判定函数（notes 由 TrackNotesReader 缝从答题轨
//     权威读取，不收客户端 notes——零栈测试由假内核供给）。
//   - 软条件评议=SoftReviewer 缝（A-4 后续；本包只落数据面，「继续」永远放行）。
//   - 预置=A-5 PresetRunner 缝（未合入时 nil → preset_failed 如实披露，D6）。
//
// 零栈红线：Engine 自身零进程零 LLM；写穿持久化只落工程自己的存储。
import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"vit-daw-agent/internal/lessonbank"
	"vit-daw-agent/internal/lessonjudge"
	"vit-daw-agent/internal/projectstore"
)

// ---- 消费缝（契约 §4.3）----

// PresetTarget 定位一个工程（预置/读轨/保存缝共用）。
type PresetTarget struct {
	ProjectPath string `json:"project_path,omitempty"`
	ProjectUUID string `json:"project_uuid"`
}

// PresetReceipt 是预置执行的回执（A1/A2 断言载体；全部绝对设定值）。
type PresetReceipt struct {
	TracksAdded   []string `json:"tracks_added,omitempty"`
	TracksRenamed []string `json:"tracks_renamed,omitempty"`
	// TracksSkipped 是 A1 幂等重放时已存在、只补静音的轨（FIX-LESSON-RESUME-A1-1：
	// 恢复路径回执据此披露「没补建、只补了静音」）。
	TracksSkipped []string   `json:"tracks_skipped,omitempty"`
	AllMuted      bool       `json:"all_muted,omitempty"`
	UnmutedTrack  string     `json:"unmuted_track,omitempty"`
	MutedTracks   []string   `json:"muted_tracks,omitempty"`
	MeterApplied  bool       `json:"meter_applied"`
	Meter         string     `json:"meter,omitempty"`
	LoopApplied   bool       `json:"loop_applied,omitempty"`
	LoopRegion    [2]float64 `json:"loop_region,omitempty"`
	// LoopTempoBPM / TempoSource 是 522 LOOPTEMPO-1 的披露面：本次进题
	// loop 拍→秒换算所用的速度与来源（TempoSource* 闭集；非 loop 步两者恒零值）。
	LoopTempoBPM             float64 `json:"loop_tempo_bpm,omitempty"`
	TempoSource              string  `json:"tempo_source,omitempty"`
	ClickEnabled             bool    `json:"click_enabled"`
	ExistingContentUntouched bool    `json:"existing_content_untouched"`
	// AnswerSeed 是进题答题轨自动预置回执（FIX-PRACTICE2-SEED-1；该步无
	// AnswerSeed 声明=字段缺席）。
	AnswerSeed *AnswerSeedReceipt `json:"answer_seed,omitempty"`
}

// PresetRunner 是 A-5 预置脚本缝（add_track+rename_track×4+set_mute×4；
// 进题 mute 切换+拍号单值/表+transport_set_loop）。
type PresetRunner interface {
	PresetAnswerArea(t PresetTarget) (PresetReceipt, error)
	EnterStepPreset(t PresetTarget, cfg StepConfig) (PresetReceipt, error)
}

// AnswerSeedReceipt 是进题答题轨自动预置的回执（FIX-PRACTICE2-SEED-1）：seeded=本次
// 写了音符；skipped=轨内已有内容/片段已有音符（未覆盖、未重复）；reason 是跳过原因
// （中文可读）。回执随 PresetReceipt.AnswerSeed 披露，并落 T14 事件 detail。
type AnswerSeedReceipt struct {
	Seeded    bool       `json:"seeded"`
	Skipped   bool       `json:"skipped,omitempty"`
	Reason    string     `json:"reason,omitempty"`
	Track     string     `json:"track,omitempty"`
	ClipAlias string     `json:"clip_alias,omitempty"`
	ClipID    string     `json:"clip_id,omitempty"`
	NoteCount int        `json:"note_count,omitempty"`
	Window    [2]float64 `json:"window_beats,omitempty"`
	Commands  []string   `json:"commands,omitempty"`
}

// AnswerSeeder 是答题轨内容预置缝（A-5 预置脚本的 additive 扩展，FIX-PRACTICE2-SEED-1）：
// 把 notes 写进 answerTrack 的 [window] 预置区（生产实现=lessonpreset：insert_midi_clip /
// add_midi_notes，time_unit=beats）。notes 的 Start 是**工程时间轴绝对拍**（实现侧按
// 片段起点换算成内核 add_midi_notes 要求的片段内相对拍）。幂等由实现保证（同区已有
// 片段/音符=skip，不重复写）。引擎在 EnterStepPreset 之后调用；轨内已有音符时引擎
// 自身先跳过，不调用本缝。
type AnswerSeeder interface {
	SeedAnswerClip(t PresetTarget, answerTrack string, seed AnswerSeedSpec, window [2]float64, notes []SnapNote) (AnswerSeedReceipt, error)
}

// AuditionStopper 是切步/推进前停止试听的缝（FIX-PRACTICE-AUDITION-ADVANCE-1）：
// 生产实现=chat 的三类试听全局 stop（answer 返听 / 课程 ref / legacy 材料共用同一条
// transport：stop + transport_clear_loop、状态翻 stopped、试听轨可闻恢复、click 恢复
// 该步 click_enabled），幂等；无试听在响=零命令。nil=未接停止面（零栈测试/未接内核）
// → 引擎不因停止面缺席拒绝推进。
type AuditionStopper interface {
	StopAuditionsForAdvance(t PresetTarget) error
}

// TrackNotesReader 是答题轨权威读缝（内核命令面；零栈测试注入假内核）。
type TrackNotesReader interface {
	AnswerTrackNotes(t PresetTarget, track string, window [2]float64) ([]SnapNote, error)
}

// ReferenceNotesFunc 是参照音符表缝（practice2 原型 / practice3 参照；
// 来源=D-3 seed manifest，只读）。
type ReferenceNotesFunc func(key string) ([]lessonjudge.Note, bool)

// ProjectSaver 是保存命令缝（E9 close 的保存门）。
type ProjectSaver interface {
	SaveProject(t PresetTarget) error
}

// TempoReader 是工程运行时速度读缝（522 LOOPTEMPO-1 additive）。默认口径
// =读工程 music_context.tempo_bpm 的运行时值（get_project_state 回包已有该
// 字段，edu_jam_chat.go tempo_set 谓词同缝，无需内核新命令）。ok=false 或
// bpm<=0 =速度不可得（loop 步拒配+披露，不猜默认值——拍→秒换算依据必须
// 真实，拍当秒下发是 516 挂账明令禁止的错位）。
type TempoReader interface {
	ProjectTempoBPM(t PresetTarget) (bpm float64, ok bool)
}

// SoftReviewRequest / SoftReviewVerdict / SoftReviewer 是 LLM 缝声明
// （契约 §4.4：A-4 后续实现；输入无音频——A7 红线）。
type SoftReviewRequest struct {
	StepID             string   `json:"step_id"`
	Facts              []string `json:"facts,omitempty"`
	ConditionText      string   `json:"condition_text,omitempty"`
	StudentExplanation string   `json:"student_explanation,omitempty"`
}

type SoftReviewVerdict struct {
	Pass    *bool    `json:"pass,omitempty"`
	Comment string   `json:"comment,omitempty"`
	Reasons []string `json:"reasons,omitempty"`
}

type SoftReviewer interface {
	Review(req SoftReviewRequest) (SoftReviewVerdict, error)
}

// ---- Engine ----

// Options 是 Engine 构造入参。
type Options struct {
	Course        *CourseConfig      // 必填（装配桥产物）；nil = 构造错误，Start 返回 course_unavailable
	BankPath      string             // D-4 题库（未注入=bank_not_ready，课不可启动）
	CorpusPaths   []string           // 读数语料
	Presets       PresetRunner       // A-5 缝（测试注入 fake）
	Notes         TrackNotesReader   // 答题轨读缝（测试注入假内核）
	References    ReferenceNotesFunc // seed manifest 缝
	AnswerSeeder     AnswerSeeder    // 答题轨自动预置缝（FIX-PRACTICE2-SEED-1；nil=该步声明 answer_seed 时 fail-honest）
	AuditionStopper  AuditionStopper // 切步/推进前停止试听缝（FIX-PRACTICE-AUDITION-ADVANCE-1；nil=不接）
	TempoReader   TempoReader        // 工程运行时速度缝（522；loop 步拍→秒换算默认依据）
	Saver         ProjectSaver       // E9 保存门
	MaterialNotes MaterialNotesFunc  // E14 材料读数缝（缺省=corpusPaths 语料查表，懒建）
	Versions      SongRenderer       // S19 单版生成缝（FIX-S19-YUE2-SINGLE-1；生产=lessonrender.YueRenderer；测试注入 fake）
	Now           func() time.Time   // 时钟注入（缺省 UTC now；测试可固定）
}

// Engine 是课程流程引擎（每 server 一个；会话状态按工程落盘）。
type Engine struct {
	mu           sync.Mutex
	cfg          *CourseConfig
	bankPath     string
	corpusPaths  []string
	presets      PresetRunner
	notes        TrackNotesReader
	clips        AnswerClipReader // 562 答题片段行读缝（nil=seam_not_configured 如实披露）
	refs         ReferenceNotesFunc
	seeder       AnswerSeeder         // FIX-PRACTICE2-SEED-1 答题轨自动预置缝（nil=该步声明时 fail-honest）
	auditionStop AuditionStopper      // FIX-PRACTICE-AUDITION-ADVANCE-1 切步/推进前停试听缝（nil=不接）
	tempo        TempoReader
	saver        ProjectSaver
	reviewer     SoftReviewer     // A-4 落地后由 server 注入；本包不调用
	versions     SongRenderer           // S19 单版生成缝（nil=seam_not_configured 如实披露）
	versionsBusy map[string]bool         // prepare 单飞守卫（projectUUID → in-flight）
	versionsCancel map[string]context.CancelFunc // 在飞生成的取消句柄（cancel 端点）
	now          func() time.Time

	materialNotes      MaterialNotesFunc // 注入缝（E14；nil=用语料缺省实现）
	materialDefault    MaterialNotesFunc // 缺省实现懒建缓存（mu 保护）
	materialDefaultErr error

	// 621 S6：课程配置未注入时的构造错误（旧缺省课程已退场；fail-closed）。
	// Start 一律显式失败 course_unavailable，绝不静默回落缺省课程。
	courseErr error

	bankMu      sync.Mutex
	loaded      *lessonbank.LoadedBank
	bankErr     error
	teachBodies map[string]TeachBody // 532：乐局文档讲稿块（装配侧注入；nil=无讲稿面）
	// 608 S4：材料目录路径快照（ensureBank 时解析；课程试听 ref→MIDI/音频源
	// 解析用，避免每次请求重复读 env/回溯仓库锚）。
	materialCatalogPath string
}

// NewEngine 构造引擎。621 S6：课程配置必须由装配桥注入——nil Course 不再回落
// 旧缺省课程（已退场）；记录构造错误，Start 显式返回 course_unavailable。
func NewEngine(o Options) *Engine {
	var courseErr error
	if o.Course == nil {
		courseErr = &Error{
			Code:    ErrCodeCourseUnavailable,
			Message: "课程配置未注入（DefaultCourse 已退场）：装配桥未提供 CourseConfig——课不可启动",
		}
	}
	now := o.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &Engine{
		courseErr: courseErr,
		cfg:       o.Course, bankPath: o.BankPath, corpusPaths: o.CorpusPaths,
		presets: o.Presets, notes: o.Notes, refs: o.References, seeder: o.AnswerSeeder, tempo: o.TempoReader,
		auditionStop: o.AuditionStopper,
		saver: o.Saver, materialNotes: o.MaterialNotes, versions: o.Versions, now: now,
	}
}

// SetSoftReviewer 注入 A-4 评议实现（engine 不主动调用；回执/记录面引用）。
func (e *Engine) SetSoftReviewer(r SoftReviewer) { e.reviewer = r }

// SetNotesReader 注入答题轨权威读缝（527 D6：生产真实现=lessonrender 经内核
// 发送缝；装配侧未注入=practice 提交与 versions 面保持 seam_not_configured
// 诚实披露，与 PresetRunner 同型）。
func (e *Engine) SetNotesReader(r TrackNotesReader) { e.notes = r }

// SetVersionsRenderer 注入 S19 单版生成缝（FIX-S19-YUE2-SINGLE-1；生产=
// lessonrender.YueRenderer）。nil=seam_not_configured 如实披露。
func (e *Engine) SetVersionsRenderer(r SongRenderer) { e.versions = r }

// SetSaver 注入 E9 保存门的生产实现（532 E-2 窗缺口：server 装配侧此前未接，
// /agent/lesson/close 在生产栈恒 save_failed）。nil=保持既有
// seam_not_configured 如实披露。
func (e *Engine) SetSaver(s ProjectSaver) { e.saver = s }

// SetAnswerSeeder 注入答题轨自动预置缝（FIX-PRACTICE2-SEED-1；生产=lessonpreset
// 适配器）。nil=声明了 answer_seed 的步进题时 seam_not_configured 如实失败。
func (e *Engine) SetAnswerSeeder(s AnswerSeeder) { e.seeder = s }

// SetAuditionStopper 注入切步/推进前停止试听缝（FIX-PRACTICE-AUDITION-ADVANCE-1；
// 生产=chat Server）。nil=不接（未接内核/零栈测试）→ 不阻断推进。
func (e *Engine) SetAuditionStopper(s AuditionStopper) { e.auditionStop = s }

// stopAuditionsForAdvance 在进入新步/推进前停掉试听（幂等；无试听在响=实现侧零命令）。
// 失败=推进被拒（fail-honest：不让循环残留跟着推进继续响）。
func (e *Engine) stopAuditionsForAdvance(t PresetTarget) error {
	if e.auditionStop == nil {
		return nil
	}
	if err := e.auditionStop.StopAuditionsForAdvance(t); err != nil {
		return &Error{Code: ErrCodeAuditionStopFailed, Message: "切步/推进前停止试听失败（避免循环残留继续响）: " + err.Error()}
	}
	return nil
}

func (e *Engine) at() string { return e.now().UTC().Format(time.RFC3339) }

// ensureBank 惰性加载题库（失败缓存，不静默重试掩盖）。
func (e *Engine) ensureBank() (*lessonbank.LoadedBank, error) {
	e.bankMu.Lock()
	defer e.bankMu.Unlock()
	if e.loaded != nil {
		return e.loaded, nil
	}
	if e.bankErr != nil {
		return nil, e.bankErr
	}
	if e.bankPath == "" {
		e.bankErr = &Error{Code: ErrCodeBankNotReady, Message: "lesson bank path not configured (D-4 未就绪：题库路径未注入，课不可启动)"}
		return nil, e.bankErr
	}
	corpus, err := lessonbank.LoadCorpus(e.corpusPaths...)
	if err != nil {
		e.bankErr = &Error{Code: ErrCodeBankNotReady, Message: fmt.Sprintf("语料加载失败: %v", err)}
		return nil, e.bankErr
	}
	loaded, err := lessonbank.LoadBankFile(e.bankPath, corpus)
	if err != nil {
		e.bankErr = &Error{Code: ErrCodeBankNotReady, Message: fmt.Sprintf("题库加载/三验失败: %v", err)}
		return nil, e.bankErr
	}
	// 530：材料音频 manifest（env VIT_LESSON_MATERIAL_WAV_MANIFEST，缺省仓库
	// 相对锚 assets/wav/material-wav-manifest.json；存在性门控沿 516）。缺失/
	// 不可解析 → 无映射（载荷 audio_file_path 缺席，试听不可用如实显形），
	// 不阻断题库加载与材料谱面呈现。
	if manifestPath := lessonbank.ResolveWavManifestPath(); manifestPath != "" {
		if wavAudio, err := lessonbank.LoadWavManifest(manifestPath); err == nil {
			loaded.WavAudio = wavAudio
		}
	}
	// 592 LESSON-AUDITION-BARS-1：材料目录 demo 速度表（env
	// VIT_LESSON_MATERIAL_CATALOG，缺省仓库相对锚 assets/catalog.yaml；
	// 存在性门控沿 516/530）。缺失/不可解析 → 无速度表（载荷
	// start_seconds/duration_seconds 缺席，试听回退整条，不假装按窗播放），
	// 不阻断题库加载与课程流程。
	if catalogPath := lessonbank.ResolveMaterialCatalogPath(); catalogPath != "" {
		e.materialCatalogPath = catalogPath
		if tempos, err := lessonbank.LoadMaterialTempos(catalogPath); err == nil {
			loaded.MaterialTempoBPM = tempos
		}
		// 608 S4：同一材料目录的 MIDI 资产表（ref→.mid；v1 沿 superseded_by 链
		// 取现役条目）。缺失/不可解析 → 无 MIDI 表（课程试听端点回退音频源或
		// 404 fail-honest），不阻断题库加载与课程流程。
		if midi, err := lessonbank.LoadMaterialMIDI(catalogPath); err == nil {
			loaded.MaterialMidi = midi
		}
	}
	// D-4 自描述绑定（532 E-2 窗缺口）：课程配置未注入任何题目绑定时，按题库
	// 结构派生（主用题=带 equivalent_question 的题；见
	// lessonbank.DeriveStepBindings）。显式注入的 Course 绑定优先，零栈测试注入
	// 的配置不受影响；派生失败=保持未绑定，由 validateKnowledgeBindings 以
	// 既有 bank_integrity 披露（不静默通过）。
	if !e.courseHasQuestionBindings() {
		if bindings, derr := lessonbank.DeriveStepBindings(loaded.Bank); derr == nil && len(bindings) > 0 {
			e.cfg = e.cfg.WithQuestionBindings(bindings)
		}
	}
	e.loaded = loaded
	return e.loaded, nil
}

// courseHasQuestionBindings 报告课程配置是否已显式注入题目绑定（任一非空即
// 视为显式；D-4 派生只补空前状态，不覆盖显式配置）。
func (e *Engine) courseHasQuestionBindings() bool {
	for i := range e.cfg.Steps {
		if e.cfg.Steps[i].MainQuestionID != "" || e.cfg.Steps[i].EquivalentQuestionID != "" {
			return true
		}
	}
	return false
}

// payloadOf 构造固定载荷（P5 唯一构造口）；失败=bank_integrity。
// FIX-AUDITION-CLICK-PER-AUDITION-1：载荷材料补 effective click（见
// applyPayloadAuditionClick；答案面不受影响，仍只由 BuildPayload 复算）。
func (e *Engine) payloadOf(questionID string) (*lessonbank.QuestionPayload, error) {
	loaded, err := e.ensureBank()
	if err != nil {
		return nil, err
	}
	payload, err := lessonbank.BuildPayload(loaded, questionID)
	if err != nil {
		return nil, errf(ErrCodeBankIntegrity, "题 %q 载荷构造失败（拒绝发题）: %v", questionID, err)
	}
	e.applyPayloadAuditionClick(payload, questionID)
	return payload, nil
}

// applyPayloadAuditionClick 给载荷材料补 effective 节拍器真值（FIX-AUDITION-CLICK-
// PER-AUDITION-1）：click 是节点/试听属性——缺省=题目绑定步的 click_enabled；该步
// 讲稿试听声明同一 ref 且恰一条时用其 effective 值（多条同 ref 视为歧义，回落步值，
// 不猜）。题未绑定步（旧文档/无 click 语义）=不注入（缺席，前端不猜、不携带）。
// FEAT-AUDITION-CLICK-TOGGLE-1：同时补 click_locked（节点 locks 含 metronome），
// 与 click 同源步（显式 false 也写指针，面板不把「不知道」当锁定）。
func (e *Engine) applyPayloadAuditionClick(payload *lessonbank.QuestionPayload, questionID string) {
	if payload == nil || len(payload.Materials) == 0 || e == nil || e.cfg == nil {
		return
	}
	cs, ok := e.stepByQuestion(questionID)
	if !ok {
		return
	}
	body := e.teachBodies[cs.StepID]
	for i := range payload.Materials {
		ref := payload.Materials[i].Ref
		click := cs.ClickEnabled
		matches, matched := 0, false
		for k := range body.Audition {
			audition := &body.Audition[k]
			if audition.Ref != ref || audition.Click == nil {
				continue
			}
			matches++
			matched = *audition.Click
		}
		if matches == 1 {
			click = matched
		}
		value := click
		payload.Materials[i].Click = &value
		// FEAT-AUDITION-CLICK-TOGGLE-1：锁定事实随载荷下发（节点 locks 含
		// metronome → 面板开关禁用、零命令）。显式 false 也写指针，避免面板把
		// 「不知道」当成锁定。
		locked := cs.ClickLocked
		payload.Materials[i].ClickLocked = &locked
	}
}

// stepByQuestion 返回绑定该题（主用/等价）的步配置；未绑定=ok=false。
func (e *Engine) stepByQuestion(questionID string) (StepConfig, bool) {
	for i := range e.cfg.Steps {
		cs := &e.cfg.Steps[i]
		if cs.MainQuestionID == questionID || cs.EquivalentQuestionID == questionID {
			return *cs, true
		}
	}
	return StepConfig{}, false
}

// validateKnowledgeBindings 校验全部 knowledge 步骤的题目绑定可解析且过三验
// （T5 的等价题登记在此一并核；任一失败=bank_integrity 聚合披露）。
func (e *Engine) validateKnowledgeBindings() error {
	loaded, err := e.ensureBank()
	if err != nil {
		return err
	}
	var reasons []string
	for i := range e.cfg.Steps {
		cs := &e.cfg.Steps[i]
		if cs.Kind != KindKnowledge {
			continue
		}
		if cs.MainQuestionID == "" || cs.EquivalentQuestionID == "" {
			reasons = append(reasons, fmt.Sprintf("%s: 题目绑定未配置（D-4）", cs.StepID))
			continue
		}
		for _, qid := range []string{cs.MainQuestionID, cs.EquivalentQuestionID} {
			if _, err := lessonbank.BuildPayload(loaded, qid); err != nil {
				reasons = append(reasons, fmt.Sprintf("%s: 题 %q: %v", cs.StepID, qid, err))
			}
		}
	}
	if len(reasons) > 0 {
		return errf(ErrCodeBankIntegrity, "课程题目绑定校验失败 %d 项: %v", len(reasons), reasons)
	}
	return nil
}

// agentRoot 从工程身份解析存储根（路径由本包派生；无绑定=invalid_input）。
func agentRoot(projectPath, projectUUID string) (string, error) {
	roots, err := projectstore.Resolve(projectPath, projectUUID)
	if err != nil {
		return "", errf(ErrCodeInvalidInput, "%v", err)
	}
	return roots.Agent, nil
}

// loadSession 读会话（no_session 映射；A13 空读不落盘）。
func (e *Engine) loadSession(agentRoot, projectUUID string) (*SessionState, error) {
	st, _, err := LoadSession(agentRoot, projectUUID, e.cfg)
	if err != nil {
		if errors.Is(err, ErrNoSessionOnDisk) {
			return nil, errf(ErrCodeNoSession, "no lesson session for project %s", projectUUID)
		}
		return nil, err
	}
	return st, nil
}

// applyAndRecordPreset 执行进题预置（A2）并落 T14 事件；Engine 不吞预置失败。
func (e *Engine) applyAndRecordPreset(st *SessionState, t PresetTarget, stepID string) (*PresetReceipt, error) {
	if e.presets == nil {
		return nil, &Error{Code: ErrCodePresetFailed, Message: "preset runner not configured (A-5 未合入；零栈测试请注入 fake PresetRunner)"}
	}
	cs, ok := e.cfg.Step(stepID)
	if !ok {
		return nil, errf(ErrCodeStepNotFound, "step %q not in roster", stepID)
	}
	// 522 LOOPTEMPO-1：loop 步的速度解析（引擎交「拍区间+速度」给预置缝，
	// 拍→秒换算在 lessonpreset 侧）。优先级=步配置显式 bpm > 工程运行时读数
	// （默认口径，避免配置与工程漂移）；皆不可得=该步 loop 拒配（fail-closed
	// +披露，零命令下发）。
	tempoSource := ""
	if cs.LoopEnd > cs.LoopStart {
		switch {
		case cs.TempoBPM > 0:
			tempoSource = TempoSourceStepConfig
		case e.tempo != nil:
			bpm, ok := e.tempo.ProjectTempoBPM(t)
			if !ok || bpm <= 0 {
				return nil, &Error{Code: ErrCodePresetFailed, Message: fmt.Sprintf(
					"step %s: loop [%v,%v] beats needs a tempo but project tempo read is unavailable "+
						"(ok=%v bpm=%v)——loop 拒配（fail-closed，不折算不猜测）", stepID, cs.LoopStart, cs.LoopEnd, ok, bpm)}
			}
			cs.TempoBPM = bpm
			tempoSource = TempoSourceProjectRuntime
		default:
			return nil, &Error{Code: ErrCodeSeamNotConfigured, Message: fmt.Sprintf(
				"step %s: loop [%v,%v] beats needs a tempo but no source is configured "+
					"(TempoReader 未注入且步无显式 bpm)——loop 拒配（fail-closed）", stepID, cs.LoopStart, cs.LoopEnd)}
		}
	}
	receipt, err := e.presets.EnterStepPreset(t, cs)
	if err != nil {
		return nil, &Error{Code: ErrCodePresetFailed, Message: err.Error()}
	}
	if tempoSource != "" {
		receipt.LoopTempoBPM = cs.TempoBPM
		receipt.TempoSource = tempoSource
	}
	// FIX-PRACTICE2-SEED-1：进题 preset 之后自动预置答题轨内容（声明了 answer_seed
	// 的步）。失败=该步进题失败（fail-honest，不假装预置成功）；跳过（轨非空）仍
	// 成功并如实披露。
	seedReceipt, seedErr := e.applyAnswerSeed(t, cs)
	if seedErr != nil {
		return nil, seedErr
	}
	detail := map[string]any{
		"unmuted_track": receipt.UnmutedTrack, "meter_applied": receipt.MeterApplied,
		"meter": receipt.Meter, "loop_applied": receipt.LoopApplied,
		"click_enabled":  receipt.ClickEnabled,
		"loop_tempo_bpm": receipt.LoopTempoBPM, "tempo_source": receipt.TempoSource,
	}
	if seedReceipt != nil {
		receipt.AnswerSeed = seedReceipt
		detail["answer_seed_seeded"] = seedReceipt.Seeded
		detail["answer_seed_skipped"] = seedReceipt.Skipped
		detail["answer_seed_note_count"] = seedReceipt.NoteCount
		detail["answer_seed_clip_alias"] = seedReceipt.ClipAlias
		if seedReceipt.Reason != "" {
			detail["answer_seed_reason"] = seedReceipt.Reason
		}
	}
	RecordPresetApplied(st, e.cfg, stepID, detail, e.at())
	return &receipt, nil
}

// answerSeedWindow 计算预置区拍窗（FIX-PRACTICE2-SEED-1）：start=判定窗起点（无界
// 判定窗从 0 起），长度=bars×BeatsPerBar；声明了有界判定窗时预置区不得越出判定窗
// （bars 与判定窗矛盾=失败，不裁剪不猜）。
func answerSeedWindow(cs StepConfig) ([2]float64, error) {
	seed := cs.AnswerSeed
	if seed == nil {
		return [2]float64{}, nil
	}
	if seed.Bars < 1 {
		return [2]float64{}, errf(ErrCodeInvalidInput, "step %s: answer_seed.bars 须 ≥1（got %d）", cs.StepID, seed.Bars)
	}
	if cs.BeatsPerBar <= 0 {
		return [2]float64{}, errf(ErrCodeInvalidInput, "step %s: answer_seed 需要正拍号拍数（BeatsPerBar=%v）——预置区拍窗不可换算", cs.StepID, cs.BeatsPerBar)
	}
	start := 0.0
	if cs.JudgeWindow[1] > 0 {
		start = cs.JudgeWindow[0]
	}
	if start < 0 {
		return [2]float64{}, errf(ErrCodeInvalidInput, "step %s: answer_seed 预置区起点为负（%v）", cs.StepID, start)
	}
	end := start + float64(seed.Bars)*cs.BeatsPerBar
	if cs.JudgeWindow[1] > 0 && end > cs.JudgeWindow[1]+1e-6 {
		return [2]float64{}, errf(ErrCodeInvalidInput,
			"step %s: answer_seed 预置区 [%v,%v] 超出判定窗 [%v,%v]（bars=%d × %v 拍/小节；不裁剪不猜）",
			cs.StepID, start, end, cs.JudgeWindow[0], cs.JudgeWindow[1], seed.Bars, cs.BeatsPerBar)
	}
	return [2]float64{start, end}, nil
}

// applyAnswerSeed 执行进题答题轨自动预置（FIX-PRACTICE2-SEED-1）：
//   - 该步无 AnswerSeed 声明=nil（既有行为零变化）；
//   - 声明了但写入缝未注入/读缝未注入=seam_not_configured 如实失败（不静默跳过）；
//   - 先整轨读音符（window End=0=开区间）：非空=skipped（学生已有内容/重进/redo 都
//     不覆盖、不重复）；
//   - 空轨→经 References 缝解析 material 的音符（与判定同一份 seed manifest），
//     校验音符落在预置区拍窗内→调用 AnswerSeeder 写轨；写入失败=该步失败。
func (e *Engine) applyAnswerSeed(t PresetTarget, cs StepConfig) (*AnswerSeedReceipt, error) {
	if cs.AnswerSeed == nil {
		return nil, nil
	}
	if strings.TrimSpace(cs.AnswerTrack) == "" {
		return nil, errf(ErrCodePresetFailed, "step %s: answer_seed 需要该步 AnswerTrack（空=无法定位预置轨）", cs.StepID)
	}
	if e.seeder == nil {
		return nil, &Error{Code: ErrCodeSeamNotConfigured, Message: fmt.Sprintf(
			"step %s: answer_seed requires an answer-track seeder (AnswerSeeder 未注入；不能静默跳过预置)", cs.StepID)}
	}
	if e.notes == nil {
		return nil, &Error{Code: ErrCodeSeamNotConfigured, Message: fmt.Sprintf(
			"step %s: answer_seed requires the answer-track notes reader (TrackNotesReader 未注入；无法确认轨内是否已有内容，拒绝覆盖)", cs.StepID)}
	}
	window, err := answerSeedWindow(cs)
	if err != nil {
		return nil, err
	}
	// 非空=跳过：整轨读（开区间），任何既有音符都视为学生内容（不覆盖/不重复）。
	existing, err := e.notes.AnswerTrackNotes(t, cs.AnswerTrack, [2]float64{0, 0})
	if err != nil {
		return nil, &Error{Code: ErrCodePresetFailed, Message: fmt.Sprintf(
			"step %s: 读答题轨 %q 现有音符失败（无法确认是否空轨，拒绝预置）: %v", cs.StepID, cs.AnswerTrack, err)}
	}
	if len(existing) > 0 {
		return &AnswerSeedReceipt{
			Skipped:   true,
			Reason:    fmt.Sprintf("答题轨 %q 已有 %d 个音符（学生内容不覆盖、不重复）", cs.AnswerTrack, len(existing)),
			Track:     cs.AnswerTrack,
			ClipAlias: cs.AnswerSeed.ClipAlias,
			Window:    window,
		}, nil
	}
	if e.refs == nil {
		return nil, &Error{Code: ErrCodeSeamNotConfigured, Message: fmt.Sprintf(
			"step %s: answer_seed material %q 需要 reference notes 缝（References 未注入）", cs.StepID, cs.AnswerSeed.Material)}
	}
	notes, ok := e.refs(cs.AnswerSeed.Material)
	if !ok || len(notes) == 0 {
		return nil, errf(ErrCodeReferenceMissing,
			"step %s: answer_seed material %q 无参照音符（seed manifest 缺键/空表；不预置空片段）", cs.StepID, cs.AnswerSeed.Material)
	}
	seedNotes := make([]SnapNote, 0, len(notes))
	maxEnd := 0.0
	for _, n := range notes {
		if n.Start < 0 || n.Duration <= 0 {
			return nil, errf(ErrCodeInvalidInput,
				"step %s: answer_seed material %q 音符非法（start=%v duration=%v；不猜）", cs.StepID, cs.AnswerSeed.Material, n.Start, n.Duration)
		}
		end := window[0] + n.Start + n.Duration
		if end > maxEnd {
			maxEnd = end
		}
		seedNotes = append(seedNotes, SnapNote{Start: window[0] + n.Start, Duration: n.Duration, Pitch: n.Pitch})
	}
	if maxEnd > window[1]+1e-6 {
		return nil, errf(ErrCodeInvalidInput,
			"step %s: answer_seed material %q 的音符超出预置区 [%v,%v]（末音止于 %v 拍；bars=%d 不足，不裁剪不猜）",
			cs.StepID, cs.AnswerSeed.Material, window[0], window[1], maxEnd, cs.AnswerSeed.Bars)
	}
	receipt, err := e.seeder.SeedAnswerClip(t, cs.AnswerTrack, *cs.AnswerSeed, window, seedNotes)
	if err != nil {
		return nil, &Error{Code: ErrCodePresetFailed, Message: fmt.Sprintf(
			"step %s: 答题轨自动预置失败（track=%q clip_alias=%q）: %v", cs.StepID, cs.AnswerTrack, cs.AnswerSeed.ClipAlias, err)}
	}
	if receipt.Track == "" {
		receipt.Track = cs.AnswerTrack
	}
	if receipt.ClipAlias == "" {
		receipt.ClipAlias = cs.AnswerSeed.ClipAlias
	}
	if receipt.Window == [2]float64{} {
		receipt.Window = window
	}
	return &receipt, nil
}

// ---- 回执形态（契约 §3）----

// ErrBody 是统一封套的错误体。
type ErrBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Envelope 内嵌于每个回执（ok/error 封套）。
type Envelope struct {
	OK    bool     `json:"ok"`
	Error *ErrBody `json:"error,omitempty"`
}

// StepView 是步骤的呈现视图。
type StepView struct {
	StepID       string `json:"step_id"`
	Kind         string `json:"kind"`
	Title        string `json:"title,omitempty"`
	State        string `json:"state"`
	Phase        string `json:"phase,omitempty"`
	Result       string `json:"result,omitempty"`
	Attempt      int    `json:"attempt"`
	ClickEnabled bool   `json:"click_enabled"`
	// ClickLocked 披露本步节拍器是否被设计节点 locks 锁定（FEAT-AUDITION-CLICK-
	// TOGGLE-1）：true=试听卡开关禁用、显示「本步固定」，运行期不得发 set_click
	// 切换。旧 document 路径=false（无 locks 词汇）。
	ClickLocked bool `json:"click_locked"`
	// Exercise 是实践步题面（556 LESSON-EXERCISE-STATEMENT-1；文档 exercise
	// 块经步配置透传）。nil=缺席（旧文档/非实践步），键不出现（fail-honest）。
	Exercise *ExerciseSpec `json:"exercise,omitempty"`
	// AnswerWindow 是实践步判定窗口 [start,end]（拍，工程时间轴；560
	// PRACTICE-WINDOW-CLIP-1——前端据此把编辑器绑到本题窗口的片段）。取
	// cs.JudgeWindow，仅 End>0 的闭区间披露（实践一四步与实践三）；无窗口的
	// 步（知识点、实践二开区间）nil，键不出现。
	AnswerWindow []float64 `json:"answer_window,omitempty"`
	// AnswerGrid / AnswerDurations 是实践步作答约束（566 EDITOR-GENERIC-
	// PALETTE-1 A）：AnswerGrid 来自乐局文档 answer.grid（eighth/sixteenth），
	// 声明后编辑器落点网格与判分网格同源；AnswerDurations 是可选允许时值清单
	// （文档 answer.durations 逐字透传）。未声明/旧文档=两键不出现（编辑器缺省
	// 十六分网格+全时值面板；判分缺省十六分）。
	AnswerGrid      string   `json:"answer_grid,omitempty"`
	AnswerDurations []string `json:"answer_durations,omitempty"`
	// ReferenceKey / ReferenceNotes 是实践二原型 / 实践三参照节奏的只读披露
	// （586 PRACTICE2-PROTOTYPE-SEED-1 / 588 PRACTICE3-REFERENCE-CARD-1）：
	// 音符来自 D-3 seed manifest（cs.ReferenceKey 经 ReferenceNotesFunc 解析，
	// 与判分消费同一份 lessonjudge.Note），按拍/MIDI 音高下发供答题界面呈现与
	// 「放进答题轨」。只对 practice2_technique（原型原音高）与
	// practice3_reference（参照节奏音高统一 60，C4 同音占位）生效；其余步既有
	// 字段不变、两键不出现。参照缝未注入/键不可解析=两键都不出现（fail-honest，
	// 不猜音符）。
	ReferenceKey   string          `json:"reference_key,omitempty"`
	ReferenceNotes []ReferenceNote `json:"reference_notes,omitempty"`
	// ReferenceAudioPath 是参照节奏 wav 的绝对路径（588）：经引擎既有材料音频
	// 映射（LoadedBank.WavAudio，与 teach 的 audio_file_path 同源）按
	// cs.ReferenceKey 解析；无映射（manifest 无该 ref/文件不在盘）=字段缺席
	// （fail-honest）。593 语义分工：参照节奏**不是用来听的**，它是放进答题轨的
	// 写作参照；学生试听位只放原旋律（见 ReferenceMelodyAudioPath）。本字段保留
	// 作引擎兼容披露，webui 不再为它渲染试听按钮。
	ReferenceAudioPath string `json:"reference_audio_path,omitempty"`
	// ReferenceMelodyAudioPath 是实践三「先听《三十里铺》前两句原旋律」试听音频
	// 的绝对路径（593 PRACTICE3-LISTEN-RHYTHM-USE-1）：固定 ref
	// practice3ReferenceMelodyRef（常量在引擎，不改课程文档）经同一材料音频映射
	// 解析；无映射=字段缺席（fail-honest，面板显示「试听未就绪（缺少渲染件）」，
	// 不出假按钮）。仅 practice3_reference 下发。
	ReferenceMelodyAudioPath string `json:"reference_melody_audio_path,omitempty"`
}

// ReferenceNote 是参照音符的只读行（586/588）：起拍/时值（拍）与 MIDI 音高。
type ReferenceNote struct {
	StartBeats    float64 `json:"start_beats"`
	DurationBeats float64 `json:"duration_beats"`
	Pitch         int     `json:"pitch"`
}

// practice3ReferencePlaceholderPitch 是实践三参照节奏的下发音高（60=C4）。
// 种子 sanhilipu-first-two-phrases-rhythm 在 589 前 pitch=GM37 纯节奏占位
// （画在谱表外），589 已把节奏例音高归一 60；引擎此处仍统一强制 60 作为
// 呈现/写入的谱表内同音占位（不依赖种子音高字段，防再次漂移）。判分 s18
// 不看音高（总拍 16 + 起点十六分网格），不影响通过。
const practice3ReferencePlaceholderPitch = 60

// practice3ReferenceMelodyRef 是实践三「先听原旋律」的固定材料 ref（593）：
// 用户现场判定——第一个试听必须是《三十里铺》前两句原旋律（听原曲），参照
// 节奏只用于放进答题轨写。ref 写死在引擎（不改课程文档/哈希）；
// material-wav-manifest 已登记同名条目，经 LoadedBank.WavAudio 解析。
const practice3ReferenceMelodyRef = "reference-sanshilipu-melody-v2"

// answerWindowOf：JudgeWindow → StepView 披露切片（End=0=开区间不披露）。
func answerWindowOf(cs StepConfig) []float64 {
	if cs.JudgeWindow[1] > 0 {
		return []float64{cs.JudgeWindow[0], cs.JudgeWindow[1]}
	}
	return nil
}

// referenceViewOf 解析实践二原型 / 实践三参照节奏的只读披露（586/588）：
//   - practice2_technique：原型音符原样下发（音高=种子值 exercise2-prototype）；
//   - practice3_reference：参照节奏下发，pitch 统一 60=C4 同音占位（种子
//     pitch=37 是纯节奏占位，见 practice3ReferencePlaceholderPitch 注释）。
//
// 其余步两键缺席（行为不变）；参照缝未注入/键不可解析=不下发（fail-honest）。
func (e *Engine) referenceViewOf(cs StepConfig) (string, []ReferenceNote) {
	if cs.Kind != KindPractice2Technique && cs.Kind != KindPractice3Reference {
		return "", nil
	}
	if cs.ReferenceKey == "" || e.refs == nil {
		return "", nil
	}
	notes, ok := e.refs(cs.ReferenceKey)
	if !ok || len(notes) == 0 {
		return "", nil
	}
	out := make([]ReferenceNote, len(notes))
	for i, n := range notes {
		pitch := n.Pitch
		if cs.Kind == KindPractice3Reference {
			pitch = practice3ReferencePlaceholderPitch
		}
		out[i] = ReferenceNote{StartBeats: n.Start, DurationBeats: n.Duration, Pitch: pitch}
	}
	return cs.ReferenceKey, out
}

// referenceAudioPathOf 按材料音频映射解析参照试听 wav（588）：与 teach 的
// AudioFilePath 同源（LoadedBank.WavAudio，ensureBank 时从材料音频 manifest
// 载入，键=ref，值=wav 绝对路径；文件不在盘该键自动缺席）。bank 未加载/
// 无映射=空串（fail-honest，不猜路径）。
func (e *Engine) referenceAudioPathOf(ref string) string {
	if e.loaded == nil || e.loaded.WavAudio == nil || ref == "" {
		return ""
	}
	return e.loaded.WavAudio[ref]
}

func (e *Engine) stepView(stepID string) StepView {
	v := StepView{StepID: stepID, State: StepPending}
	if cs, ok := e.cfg.Step(stepID); ok {
		v.Kind, v.Title, v.Phase = cs.Kind, cs.Title, initialPhase(cs.Kind)
		v.ClickEnabled = cs.ClickEnabled
		v.ClickLocked = cs.ClickLocked
		v.Exercise = cs.Exercise
		v.AnswerWindow = answerWindowOf(cs)
		// 566：作答约束（文档 answer 块注入；未声明=两键省略，前端/判分走
		// 缺省十六分口径）。
		v.AnswerGrid = cs.AnswerGrid
		v.AnswerDurations = append([]string(nil), cs.AnswerDurations...)
		v.ReferenceKey, v.ReferenceNotes = e.referenceViewOf(cs)
		if v.ReferenceKey != "" {
			v.ReferenceAudioPath = e.referenceAudioPathOf(v.ReferenceKey)
		}
		// 593：实践三的试听位=《三十里铺》原旋律（与参照节奏披露解耦——节奏表
		// 缺席也要能听原曲；路径解析只看 kind 与材料音频映射）。
		if cs.Kind == KindPractice3Reference {
			v.ReferenceMelodyAudioPath = e.referenceAudioPathOf(practice3ReferenceMelodyRef)
		}
	}
	return v
}

func (e *Engine) stepViewOf(s StepState) StepView {
	v := e.stepView(s.StepID)
	v.State, v.Phase, v.Result, v.Attempt = s.State, s.Phase, s.Result, s.Attempt
	return v
}

// SessionSummary 是 E1 的会话摘要。
type SessionSummary struct {
	LessonID      string     `json:"lesson_id"`
	ProjectUUID   string     `json:"project_uuid"`
	CurrentStepID string     `json:"current_step_id,omitempty"`
	Completed     bool       `json:"completed"`
	Steps         []StepView `json:"steps"`
}

func (e *Engine) summaryOf(st *SessionState) *SessionSummary {
	s := &SessionSummary{LessonID: st.LessonID, ProjectUUID: st.ProjectUUID, Completed: st.AllStepsDone(), Steps: make([]StepView, 0, len(st.Steps))}
	if idx := st.currentStepIndex(); idx >= 0 {
		s.CurrentStepID = st.Steps[idx].StepID
	}
	for i := range st.Steps {
		s.Steps = append(s.Steps, e.stepViewOf(st.Steps[i]))
	}
	return s
}

// StartReceipt（E1）。
type StartReceipt struct {
	Envelope
	Session *SessionSummary `json:"session,omitempty"`
	Preset  *PresetReceipt  `json:"preset,omitempty"`
	// AnswerArea 是本次 start 重放的 A1 答题区预置回执（FIX-LESSON-RESUME-A1-1）：
	// fresh/resumed 都会在 A2 之前跑 A1；resumed 回执据此披露实际补建的答题轨
	//（tracks_added=缺轨补建、tracks_skipped=已存在只补静音）。fresh 路径与
	// Preset 同值（旧形状兼容）。
	AnswerArea *PresetReceipt `json:"answer_area,omitempty"`
	Resumed    bool           `json:"resumed"`
}

// Start 处理 E1：A1 预置 + 建会话/恢复（幂等：已有会话→resumed）。
func (e *Engine) Start(projectPath, projectUUID, conversationID string) (*StartReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	// 621 S6：课程配置未注入 = 构造错误（旧缺省课程已退场）——start 显式失败
	// course_unavailable，不建会话、不下发预置命令。
	if e.courseErr != nil {
		return nil, e.courseErr
	}
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	t := PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}
	if err := e.validateKnowledgeBindings(); err != nil {
		return nil, err
	}
	if st, _, err := LoadSession(root, projectUUID, e.cfg); err == nil {
		// 恢复路径（A12）：换会话允许（conversation_id 仅记录），重放当前
		// 节点预置拉回静音/拍号/loop。
		if conversationID != "" {
			st.ConversationID = conversationID
		}
		receipt := &StartReceipt{Envelope: Envelope{OK: true}, Resumed: true, Session: e.summaryOf(st)}
		if idx := st.currentStepIndex(); idx >= 0 {
			if e.presets == nil {
				return nil, &Error{Code: ErrCodePresetFailed, Message: "preset runner not configured (A-5 未合入；零栈测试请注入 fake PresetRunner)"}
			}
			// FIX-LESSON-RESUME-A1-1（620 真栈：工程被覆盖后恢复路径只剩答题三/鼓，
			// A2 仍按「四条都在」返回成功，下游编辑器/answer_clip 全断）：恢复路径也必须
			// 先重放 A1——A1 幂等（按名复用已存在轨、只补静音；缺轨则 add_track+
			// rename_track 补建），A2 才能拿到真实存在的四条答题轨。顺序=先 A1 后 A2，
			// 不再等 A2 失败才兜底（旧兜底见下：A2 若仍失败=直接 fail-closed）。
			base, a1Err := e.presets.PresetAnswerArea(t)
			if a1Err != nil {
				return nil, &Error{Code: ErrCodePresetFailed, Message: "恢复路径 A1 答题区预置失败（答题轨补建/补静音未完成）: " + a1Err.Error()}
			}
			receipt.AnswerArea = &base
			// A1 若补建了答题轨，先落盘（避免「恢复补轨只在内存、重启后又丢」；
			// 即使随后 A2 失败，补建的轨也已持久化）。
			if len(base.TracksAdded) > 0 {
				if err := e.saveProjectAfterPreset(t); err != nil {
					return nil, err
				}
			}
			pr, presetErr := e.applyAndRecordPreset(st, t, st.Steps[idx].StepID)
			if presetErr != nil {
				// A2 fail-closed：不拿旧回执冒充成功，也不再二次重放 A1（A1 已在上面跑过；
				// 仍失败=工程/内核不允许补齐答题轨，交给调用方如实失败）。
				return nil, presetErr
			}
			receipt.Preset = pr
		}
		if err := SaveSession(root, st); err != nil {
			return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
		}
		return receipt, nil
	} else if !errors.Is(err, ErrNoSessionOnDisk) {
		return nil, err
	}
	// 新课：A1 预置（轨名闭集「答题一/二/三/鼓」= 清单 §5-5）。
	if e.presets == nil {
		return nil, &Error{Code: ErrCodePresetFailed, Message: "preset runner not configured (A-5 未合入；零栈测试请注入 fake PresetRunner)"}
	}
	preset, err := e.presets.PresetAnswerArea(t)
	if err != nil {
		return nil, &Error{Code: ErrCodePresetFailed, Message: err.Error()}
	}
	st, err := NewSession(e.cfg, projectUUID, conversationID, e.at())
	if err != nil {
		return nil, err
	}
	RecordPresetApplied(st, e.cfg, st.Steps[0].StepID, map[string]any{
		"answer_area": true, "tracks_added": preset.TracksAdded, "all_muted": preset.AllMuted,
	}, e.at())
	if err := SaveSession(root, st); err != nil {
		return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
	}
	// A1 预置改写了工程（加四轨+全静音）；立即落盘，避免"会话在、工程轨不在"的
	// 重启错位（532 E2E 复现：create 后未保存 → 重启后 lesson/start preset_failed）。
	if len(preset.TracksAdded) > 0 {
		if err := e.saveProjectAfterPreset(t); err != nil {
			return nil, err
		}
	}
	return &StartReceipt{Envelope: Envelope{OK: true}, Session: e.summaryOf(st), Preset: &preset, AnswerArea: &preset}, nil
}

// saveProjectAfterPreset 把预置后的工程落盘（保存缝未注入=跳过；失败=save_failed）。
func (e *Engine) saveProjectAfterPreset(t PresetTarget) error {
	if e.saver == nil {
		return nil
	}
	if err := e.saver.SaveProject(t); err != nil {
		return &Error{Code: ErrCodeSaveFailed, Message: "lesson 预置后保存工程失败: " + err.Error()}
	}
	return nil
}

// EnterReceipt（E2）。
type EnterReceipt struct {
	Envelope
	Mode    string                      `json:"mode"`
	Step    StepView                    `json:"step"`
	Preset  *PresetReceipt              `json:"preset,omitempty"`
	Payload *lessonbank.QuestionPayload `json:"payload,omitempty"`
	// Teach 是 teach 相位的瘦身材料载荷（530）：只带材料（呈现/试听寻址），
	// 不带题目/选项/答案/点选集合——P5 红线：答案面不得在 teach 相到达客户端
	// （独立形状，不复用整只 QuestionPayload；负例断言见 engine_test.go）。
	Teach *TeachPayload `json:"teach,omitempty"`
}

// TeachPayload 是 E2 teach 相位的瘦身载荷（530）＝主用题载荷的 materials 切片。
type TeachPayload struct {
	Materials []lessonbank.PayloadMaterial `json:"materials"`
	TeachBody
}

// teachPayloadFor 取主用题载荷的 materials 切片（530）。bank 未就绪/题未过
// 三验/主用题未绑定 → nil（teach 材料卡缺席=面板维持既有讲解卡，不阻断
// teach 相位流程）。
func (e *Engine) teachPayloadFor(cs StepConfig) *TeachPayload {
	var materials []lessonbank.PayloadMaterial
	if cs.MainQuestionID != "" {
		if payload, err := e.payloadOf(cs.MainQuestionID); err == nil {
			materials = append(materials, payload.Materials...)
		}
	}
	body, hasBody := e.teachBodies[cs.StepID]
	if len(materials) == 0 && !hasBody {
		return nil
	}
	out := &TeachPayload{Materials: materials}
	if hasBody {
		out.TeachBody = body
		// 试听条目按材料音频映射解析 audio_file_path（ref 别名同样有效）；
		// 解析不到保持空=面板「试听未就绪」如实披露。
		for i := range out.Audition {
			if out.Audition[i].AudioFilePath != "" {
				continue
			}
			if e.loaded != nil && e.loaded.WavAudio != nil {
				if path, ok := e.loaded.WavAudio[out.Audition[i].Ref]; ok {
					out.Audition[i].AudioFilePath = path
				}
			}
		}
	}
	return out
}

// EnterStep 处理 E2：A2 预置切换（work：当前步重放幂等）+ 导航守卫
// （work=当前步；done 步走 redo；其余 blocked_by_gate——裁定 D2）+ review
// 只读（不触状态、不触音频）。
func (e *Engine) EnterStep(projectPath, projectUUID, stepID, mode string) (*EnterReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return nil, err
	}
	cs, ok := e.cfg.Step(stepID)
	if !ok {
		return nil, errf(ErrCodeStepNotFound, "课里没有这一步（%q），不能进入/重做", stepID)
	}
	switch mode {
	case "review":
		// 只读：任何步可看（讲解/题目/快照）；不触状态不触音频；提交被
		// SubmitAnswer/SubmitPractice 以 review_mode_no_submit 拒收（裁定 D2）。
		view := e.stepView(stepID)
		for i := range st.Steps {
			if st.Steps[i].StepID == stepID {
				view = e.stepViewOf(st.Steps[i])
				break
			}
		}
		receipt := &EnterReceipt{Envelope: Envelope{OK: true}, Mode: mode, Step: view}
		if cs.Kind == KindKnowledge && cs.MainQuestionID != "" {
			if payload, err := e.payloadOf(cs.MainQuestionID); err == nil {
				receipt.Payload = payload
			}
		}
		// 530：teach 相位只读回看同样呈现材料卡（瘦身载荷无答案面，只读无害）。
		// 532：乐局文档讲稿块——knowledge 步保持只在 teach 相下发（P5 纪律与
		// 既有测试锁定「main 相不得附 teach 载荷」）；非 knowledge 步（开场/实践/
		// 成曲/收局）的讲稿卡依赖该载荷，按步下发。
		if cs.Kind == KindKnowledge {
			if view.Phase == PhaseTeach {
				receipt.Teach = e.teachPayloadFor(cs)
			}
		} else if teach := e.teachPayloadFor(cs); teach != nil {
			receipt.Teach = teach
		}
		return receipt, nil
	case "work":
		idx := st.currentStepIndex()
		if idx < 0 {
			return nil, errf(ErrCodeLessonComplete, "lesson completed; no active step to work on (可用 redo 重做 done 步)")
		}
		if st.Steps[idx].StepID != stepID {
			if s, _ := e.cfg.Step(stepID); s.StepID == stepID {
				if state := stepStateOf(st, stepID); state == StepDone {
					return nil, errf(ErrCodeNotActiveStep, "step %s is done; use mode=redo (Q6 课后重做)", stepID)
				}
			}
			return nil, errf(ErrCodeBlockedByGate, "work requires the active step %s (硬条件未过禁止前进，§5-3)", st.Steps[idx].StepID)
		}
		// FIX-PRACTICE-AUDITION-ADVANCE-1：进题（work）前先停掉上一轮试听（幂等），
		// 避免 answer 循环/课程试听跟着切步继续响；失败=拒绝进题（fail-honest）。
		if err := e.stopAuditionsForAdvance(PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}); err != nil {
			return nil, err
		}
		pr, err := e.applyAndRecordPreset(st, PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}, stepID)
		if err != nil {
			return nil, err
		}
		if err := SaveSession(root, st); err != nil {
			return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
		}
		receipt := &EnterReceipt{Envelope: Envelope{OK: true}, Mode: mode, Step: e.stepViewOf(st.Steps[idx]), Preset: pr}
		if cs.Kind == KindKnowledge && st.Steps[idx].Phase == PhaseMain {
			if payload, err := e.payloadOf(cs.MainQuestionID); err == nil {
				receipt.Payload = payload
			}
		}
		// 530：teach 相位附瘦身材料载荷（materials 切片，答案面零到达——
		// E7 teach→main 才附整只主用题载荷，相位语义不变）。
		// 532：knowledge 步保持 teach 相限定（P5 与既有测试）；非 knowledge 步
		// （开场/实践/成曲/收局）按步下发讲稿卡载荷（无答案面）。
		if cs.Kind == KindKnowledge {
			if st.Steps[idx].Phase == PhaseTeach {
				receipt.Teach = e.teachPayloadFor(cs)
			}
		} else if teach := e.teachPayloadFor(cs); teach != nil {
			receipt.Teach = teach
		}
		return receipt, nil
	case "redo":
		// FIX-PRACTICE-AUDITION-ADVANCE-1：redo 也是「进入该步」——先停试听再重放 A2。
		if err := e.stopAuditionsForAdvance(PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}); err != nil {
			return nil, err
		}
		if err := RedoStep(st, e.cfg, stepID, e.at()); err != nil {
			return nil, err
		}
		pr, err := e.applyAndRecordPreset(st, PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}, stepID)
		if err != nil {
			return nil, err
		}
		if err := SaveSession(root, st); err != nil {
			return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
		}
		// 533-D4：redo 回执按 work 同规则附题目载荷与讲稿卡（根因 2：重做进来
		// 讲稿卡/题目是空的）。相位判定读 RedoStep 之后的步状态——redo 入口恒为
		// initialPhase（knowledge=teach）→ knowledge 步附 Teach 不附 Payload
		// （P5：答案面零到达；推进到 main 的题目载荷经 E7 Continue 既有缝携带）；
		// 非 knowledge 步（开场/实践/成曲/收局）讲稿卡按步下发。Mode 保持
		// "redo"；RedoStep 守卫与记录语义不动（machine.go，裁定 D3）。
		idx := st.currentStepIndex()
		receipt := &EnterReceipt{Envelope: Envelope{OK: true}, Mode: mode, Step: e.stepViewOf(st.Steps[idx]), Preset: pr}
		if cs.Kind == KindKnowledge && st.Steps[idx].Phase == PhaseMain {
			if payload, err := e.payloadOf(cs.MainQuestionID); err == nil {
				receipt.Payload = payload
			}
		}
		if cs.Kind == KindKnowledge {
			if st.Steps[idx].Phase == PhaseTeach {
				receipt.Teach = e.teachPayloadFor(cs)
			}
		} else if teach := e.teachPayloadFor(cs); teach != nil {
			receipt.Teach = teach
		}
		return receipt, nil
	}
	return nil, errf(ErrCodeInvalidInput, "mode must be work|review|redo (got %q)", mode)
}

func stepStateOf(st *SessionState, stepID string) string {
	for i := range st.Steps {
		if st.Steps[i].StepID == stepID {
			return st.Steps[i].State
		}
	}
	return ""
}

// ---- E3 客观题提交 ----

// HighlightBody 是 Q5 高亮（程序算出；点选=复算集合，选择题=整窗 fallback，
// 裁定 D1）。
type HighlightBody struct {
	Kind      string                       `json:"kind"` // ordinals | window
	Ordinals  []int                        `json:"ordinals,omitempty"`
	Materials []lessonbank.PayloadMaterial `json:"materials,omitempty"`
}

// AnswerReceipt（E3）。
type AnswerReceipt struct {
	Envelope
	Outcome    string                      `json:"outcome"` // correct | hint | highlight | failed
	Attempt    int                         `json:"attempt,omitempty"`
	Result     string                      `json:"result,omitempty"`
	Hint       string                      `json:"hint,omitempty"`
	Highlight  *HighlightBody              `json:"highlight,omitempty"`
	Equivalent *lessonbank.QuestionPayload `json:"equivalent,omitempty"`
	Record     *QuestionRecord             `json:"record,omitempty"`
	NextStep   *StepView                   `json:"next_step,omitempty"`
}

// SubmitAnswer 处理 E3（Q3–Q6）。
func (e *Engine) SubmitAnswer(projectPath, projectUUID, stepID, choiceKey string, clickOrdinals []int) (*AnswerReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return nil, err
	}
	idx := st.currentStepIndex()
	if idx < 0 {
		return nil, errf(ErrCodeLessonComplete, "lesson completed")
	}
	current := &st.Steps[idx]
	if current.Kind != KindKnowledge {
		return nil, errf(ErrCodeNotActiveStep, "objective submission requires active knowledge step (got %s)", current.Kind)
	}
	// review 模式拒收（裁定 D2）：提交带 step_id 且非当前步 → 拒。
	if stepID != "" && stepID != current.StepID {
		return nil, errf(ErrCodeReviewModeNoSubmit, "submission targets %q which is not the active step %q (review 只读拒收)", stepID, current.StepID)
	}
	cs := mustStep(e.cfg, current.StepID)
	questionID := cs.MainQuestionID
	if current.Phase == PhaseEquivalent {
		questionID = cs.EquivalentQuestionID
	}
	payload, err := e.payloadOf(questionID)
	if err != nil {
		return nil, err
	}
	sel := lessonbank.GradeSelection{ChoiceKey: choiceKey, ClickOrdinals: clickOrdinals}
	grade := lessonbank.Grade(payload, sel)
	// FIX-PRACTICE-AUDITION-ADVANCE-1：答对=推进节点——推进前先停试听（幂等），
	// 不让课程/answer 试听跟着切步继续响；停止失败=本题提交失败（状态未迁移）。
	if grade.Correct {
		if err := e.stopAuditionsForAdvance(PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}); err != nil {
			return nil, err
		}
	}
	out, err := SubmitObjective(st, e.cfg, ObjectiveInput{
		Correct: grade.Correct, QuestionID: payload.QuestionID, EquivalentQuestionID: cs.EquivalentQuestionID,
	}, e.at())
	if err != nil {
		return nil, err
	}
	if err := SaveSession(root, st); err != nil {
		return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
	}
	receipt := &AnswerReceipt{Envelope: Envelope{OK: true}, Outcome: out.Outcome, Attempt: out.Attempt, Result: out.Result}
	switch out.Outcome {
	case "correct", "failed":
		if rec := st.recordOf(current.StepID); rec != nil {
			cp := *rec
			receipt.Record = &cp
		}
		if out.NextStepID != "" {
			nv := e.stepView(out.NextStepID)
			receipt.NextStep = &nv
		}
	case "hint":
		receipt.Hint = payload.Hint
	case "highlight":
		if payload.Type == lessonbank.TypeScoreClick {
			receipt.Highlight = &HighlightBody{Kind: "ordinals", Ordinals: append([]int(nil), payload.ClickOrdinals...)}
		} else {
			// D1 v0 fallback：选择题高亮=材料片段整窗（程序从读数段复算的窗口身份）。
			receipt.Highlight = &HighlightBody{Kind: "window", Materials: append([]lessonbank.PayloadMaterial(nil), payload.Materials...)}
		}
		eq, err := e.payloadOf(cs.EquivalentQuestionID)
		if err != nil {
			return nil, err
		}
		receipt.Equivalent = eq
	}
	return receipt, nil
}

// ---- E4 实践提交 ----

// PracticeReceipt（E4）。
type PracticeReceipt struct {
	Envelope
	Snapshot     *SnapIndexRow           `json:"snapshot,omitempty"`
	Judgment     *lessonjudge.StepResult `json:"judgment,omitempty"`
	Outcome      string                  `json:"outcome"` // retry | phase_advanced | node_done
	SoftReviewID string                  `json:"soft_review_id,omitempty"`
	Record       *QuestionRecord         `json:"record,omitempty"`
	NextStep     *StepView               `json:"next_step,omitempty"`
}

// SubmitPractice 处理 E4（A8 两步作答/S13–S18）：读答题轨（内核权威）→ 判定
// （lessonjudge）→ 快照（判定合法结果必存，A9）→ 迁移。notes 不收自客户端。
func (e *Engine) SubmitPractice(projectPath, projectUUID, phase, technique, explanation string) (*PracticeReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return nil, err
	}
	idx := st.currentStepIndex()
	if idx < 0 {
		return nil, errf(ErrCodeLessonComplete, "lesson completed")
	}
	current := &st.Steps[idx]
	cs := mustStep(e.cfg, current.StepID)
	// 相位预检：被拒的提交不是「提交」——快照（A9）只对合法提交落盘。
	// （机器守卫是权威，这里是快照前置的同一守卫。）
	if current.Kind == KindPractice1Form || current.Kind == KindPractice2Technique || current.Kind == KindPractice3Reference {
		if current.Phase != phase {
			return nil, errf(ErrCodeInvalidInput, "submit phase %q mismatches step phase %q", phase, current.Phase)
		}
	} else {
		return nil, errf(ErrCodeNotActiveStep, "practice submission requires active practice step (got %s)", current.Kind)
	}
	// 手法闭集 + P3 门（清单 §5-4：第 4 手法判定器未实现，展前不启用）。
	if cs.Kind == KindPractice2Technique {
		switch technique {
		case "ornament", "rhythm_change", "melody_shift":
		case "amplify_meter_change":
			return nil, errf(ErrCodeInvalidInput, "technique amplify_meter_change gated (P3 门：第 4 手法判定器未实现，展前不启用)")
		default:
			return nil, errf(ErrCodeInvalidInput, "technique must be ornament|rhythm_change|melody_shift|amplify_meter_change (got %q)", technique)
		}
	}
	if e.notes == nil {
		return nil, &Error{Code: ErrCodeSeamNotConfigured, Message: "track notes reader not configured (答题轨权威读缝未注入；零栈测试注入 fake)"}
	}
	snapNotes, err := e.notes.AnswerTrackNotes(PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}, cs.AnswerTrack, cs.JudgeWindow)
	if err != nil {
		return nil, errf(ErrCodeInvalidInput, "answer track notes read failed: %v", err)
	}
	judged, err := e.judgePractice(cs, phase, technique, snapNotes)
	if err != nil {
		return nil, err
	}
	// 快照先于迁移落库（A9：提交 N 次 N 份；未过也存）。
	store := NewSnapshotStore(root, projectUUID)
	row, err := store.Save(cs.StepID, phase, cs.AnswerTrack, snapNotes, e.at())
	if err != nil {
		return nil, err
	}
	facts := make([]string, 0, len(judged.Conditions))
	for i := range judged.Conditions {
		if judged.Conditions[i].Fact != "" {
			facts = append(facts, judged.Conditions[i].ID+"="+judged.Conditions[i].Fact)
		}
	}
	// FIX-PRACTICE-AUDITION-ADVANCE-1：提交通过=推进（相位前进/节点完成）——先停试听
	//（answer 循环/课程试听不跟着推进继续响；快照已按 A9 落库）；停止失败=提交失败，
	// 状态不迁移（下一次重试可再停）。
	if judged.Pass {
		if err := e.stopAuditionsForAdvance(PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}); err != nil {
			return nil, err
		}
	}
	out, err := SubmitPractice(st, e.cfg, PracticeInput{		Phase: phase, Pass: judged.Pass,
		Snap:  RecordSnapRef{SnapshotID: row.SnapshotID, Seq: row.Seq, Phase: phase, At: row.At},
		Facts: facts, ConditionText: "", Explanation: explanation,
	}, e.at())
	if err != nil {
		return nil, err
	}
	if err := SaveSession(root, st); err != nil {
		return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
	}
	receipt := &PracticeReceipt{Envelope: Envelope{OK: true}, Snapshot: &row, Judgment: judged, Outcome: out.Outcome, SoftReviewID: out.SoftReviewID}
	if rec := st.recordOf(cs.StepID); rec != nil {
		cp := *rec
		receipt.Record = &cp
	}
	if out.NextStepID != "" {
		nv := e.stepView(out.NextStepID)
		receipt.NextStep = &nv
	}
	return receipt, nil
}

// judgePractice 按 step kind/phase 分发 lessonjudge 五判定函数（契约 §4.2）。
// 566 EDITOR-GENERIC-PALETTE-1 A：节奏步的起点网格从步配置读（cs.AnswerGrid，
// 乐局文档 answer.grid 注入；空=缺省十六分），判定器不再按 step kind 硬编码。
func (e *Engine) judgePractice(cs StepConfig, phase, technique string, notes []SnapNote) (*lessonjudge.StepResult, error) {
	jn := make([]lessonjudge.Note, len(notes))
	for i, n := range notes {
		jn[i] = lessonjudge.Note{Start: n.Start, Duration: n.Duration, Pitch: n.Pitch}
	}
	// 未注入/旧文档=空串 → 缺省十六分；非法声明值 fail-closed（不静默取缺省）。
	rhythmGrid, err := lessonjudge.ParseGrid(cs.AnswerGrid)
	if err != nil {
		return nil, errf(ErrCodeInvalidInput, "step %s answer grid invalid: %v", cs.StepID, err)
	}
	switch cs.Kind {
	case KindPractice1Form:
		if phase == PhaseRhythm {
			return lessonjudge.JudgePractice1Rhythm(jn, rhythmGrid)
		}
		if phase == PhasePitch {
			return lessonjudge.JudgePractice1Pitch(lessonjudge.MelodyForm(cs.Form), jn)
		}
	case KindPractice2Technique:
		if phase != PhaseTechnique {
			break
		}
		if e.refs == nil {
			return nil, &Error{Code: ErrCodeSeamNotConfigured, Message: "reference notes not configured (seed manifest 缝未注入)"}
		}
		proto, ok := e.refs(cs.ReferenceKey)
		if !ok || len(proto) == 0 {
			return nil, errf(ErrCodeReferenceMissing, "reference notes %q not resolvable (seed manifest 缺键)", cs.ReferenceKey)
		}
		return lessonjudge.JudgePractice2Technique(lessonjudge.TechniqueKind(technique), cs.BeatsPerBar, proto, jn)
	case KindPractice3Reference:
		if phase == PhaseRhythm {
			return lessonjudge.JudgePractice3Rhythm(jn, rhythmGrid)
		}
		if phase == PhasePitch {
			return lessonjudge.JudgePractice3Pitch(jn)
		}
	}
	return nil, errf(ErrCodeInvalidInput, "phase %q not submittable for step kind %s", phase, cs.Kind)
}

// ---- E5–E9 ----

// HintReceipt（E5）。
type HintReceipt struct {
	Envelope
	Available bool   `json:"available"`
	Hint      string `json:"hint,omitempty"`
	Attempt   int    `json:"attempt,omitempty"`
	StepID    string `json:"step_id,omitempty"`
}

// Hint 处理 E5（Q4 提示复显；只读）。
func (e *Engine) Hint(projectPath, projectUUID string) (*HintReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return nil, err
	}
	idx := st.currentStepIndex()
	if idx < 0 {
		return nil, errf(ErrCodeLessonComplete, "lesson completed")
	}
	current := &st.Steps[idx]
	if current.Kind != KindKnowledge {
		return nil, errf(ErrCodeNotActiveStep, "hint requires active knowledge step (got %s)", current.Kind)
	}
	receipt := &HintReceipt{Envelope: Envelope{OK: true}, StepID: current.StepID}
	if current.Phase == PhaseMain || current.Phase == PhaseEquivalent {
		cs := mustStep(e.cfg, current.StepID)
		questionID := cs.MainQuestionID
		if current.Phase == PhaseEquivalent {
			questionID = cs.EquivalentQuestionID
		}
		payload, err := e.payloadOf(questionID)
		if err != nil {
			return nil, err
		}
		receipt.Available = current.Attempt >= 1
		receipt.Hint = payload.Hint
		receipt.Attempt = current.Attempt
	}
	return receipt, nil
}

// EquivalentReceipt（E6）。
type EquivalentReceipt struct {
	Envelope
	Active  bool                        `json:"active"`
	StepID  string                      `json:"step_id,omitempty"`
	Payload *lessonbank.QuestionPayload `json:"payload,omitempty"`
}

// Equivalent 处理 E6（Q5/Q6 等价题内容；只读幂等）。
func (e *Engine) Equivalent(projectPath, projectUUID string) (*EquivalentReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return nil, err
	}
	idx := st.currentStepIndex()
	if idx < 0 {
		return nil, errf(ErrCodeLessonComplete, "lesson completed")
	}
	current := &st.Steps[idx]
	if current.Kind != KindKnowledge {
		return nil, errf(ErrCodeNotActiveStep, "equivalent requires active knowledge step (got %s)", current.Kind)
	}
	receipt := &EquivalentReceipt{Envelope: Envelope{OK: true}, StepID: current.StepID}
	if current.Phase == PhaseEquivalent {
		cs := mustStep(e.cfg, current.StepID)
		payload, err := e.payloadOf(cs.EquivalentQuestionID)
		if err != nil {
			return nil, err
		}
		receipt.Active = true
		receipt.Payload = payload
	}
	return receipt, nil
}

// ContinueReceipt（E7）。
type ContinueReceipt struct {
	Envelope
	Transition    string                      `json:"transition,omitempty"` // phase_advanced | node_done | soft_review_recorded
	NextStep      *StepView                   `json:"next_step,omitempty"`
	Payload       *lessonbank.QuestionPayload `json:"payload,omitempty"` // teach→main 时的新题载荷
	ReviewID      string                      `json:"review_id,omitempty"`
	StudentChoice string                      `json:"student_choice,omitempty"`
}

// Continue 处理 E7：讲解跳过（T2）或软条件学生选择（A7「可保留观点并提出
// 继续」——永远放行，choice 只落记录）。
func (e *Engine) Continue(projectPath, projectUUID, reviewID, studentChoice string) (*ContinueReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return nil, err
	}
	if studentChoice != "" {
		if err := RecordSoftReviewChoice(st, e.cfg, reviewID, studentChoice, e.at()); err != nil {
			return nil, err
		}
		if err := SaveSession(root, st); err != nil {
			return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
		}
		return &ContinueReceipt{Envelope: Envelope{OK: true}, Transition: "soft_review_recorded", ReviewID: reviewID, StudentChoice: studentChoice}, nil
	}
	idx := st.currentStepIndex()
	if idx < 0 {
		return nil, errf(ErrCodeLessonComplete, "lesson completed")
	}
	stepID := st.Steps[idx].StepID
	// FIX-PRACTICE-AUDITION-ADVANCE-1：continue 推进前先停试听（幂等）；studentChoice
	// 非空的 soft_review_recorded 路径不推进，已在上面提前返回。停止失败=推进被拒。
	if err := e.stopAuditionsForAdvance(PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}); err != nil {
		return nil, err
	}
	transition, err := ContinuePassed(st, e.cfg, e.at())
	if err != nil {
		return nil, err
	}
	if err := SaveSession(root, st); err != nil {
		return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
	}
	receipt := &ContinueReceipt{Envelope: Envelope{OK: true}, Transition: transition}
	if transition == "node_done" {
		if nid := st.currentStepIndex(); nid >= 0 {
			nv := e.stepViewOf(st.Steps[nid])
			receipt.NextStep = &nv
		}
	}
	// teach→main：附主用题载荷（呈现侧无需二次请求）。
	if cs, ok := e.cfg.Step(stepID); ok && cs.Kind == KindKnowledge {
		if cidx := st.currentStepIndex(); cidx >= 0 && st.Steps[cidx].StepID == stepID && st.Steps[cidx].Phase == PhaseMain {
			if payload, err := e.payloadOf(cs.MainQuestionID); err == nil {
				receipt.Payload = payload
			}
		}
	}
	return receipt, nil
}

// PreferenceReceipt（E8）。
type PreferenceReceipt struct {
	Envelope
	Record   *QuestionRecord `json:"record,omitempty"`
	NextStep *StepView       `json:"next_step,omitempty"`
}

// Preference 处理 E8（S19；D5：引擎只记偏好+如实披露，生成/回放属 K-1/W-5）。
func (e *Engine) Preference(projectPath, projectUUID, preferred string) (*PreferenceReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return nil, err
	}
	idx := st.currentStepIndex()
	if idx < 0 {
		return nil, errf(ErrCodeLessonComplete, "lesson completed")
	}
	stepID := st.Steps[idx].StepID
	out, err := RecordPreference(st, e.cfg, preferred, e.at())
	if err != nil {
		return nil, err
	}
	if err := SaveSession(root, st); err != nil {
		return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
	}
	receipt := &PreferenceReceipt{Envelope: Envelope{OK: true}}
	if rec := st.recordOf(stepID); rec != nil {
		cp := *rec
		receipt.Record = &cp
	}
	if out.NextStepID != "" {
		nv := e.stepView(out.NextStepID)
		receipt.NextStep = &nv
	}
	return receipt, nil
}

// CloseReceipt（E9）。
type CloseReceipt struct {
	Envelope
	LessonSaved bool     `json:"lesson_saved"`
	Summary     *Summary `json:"summary,omitempty"`
}

// Close 处理 E9（S20）：保存门（ProjectSaver 缝，失败=save_failed 如实报）
// → T11 → 摘要可用。
func (e *Engine) Close(projectPath, projectUUID, projectName string) (*CloseReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		return nil, err
	}
	if e.saver == nil {
		return nil, &Error{Code: ErrCodeSaveFailed, Message: "project saver not configured (保存命令缝未注入)"}
	}
	if err := e.saver.SaveProject(PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}); err != nil {
		return nil, &Error{Code: ErrCodeSaveFailed, Message: err.Error()}
	}
	if err := LessonSaved(st, e.cfg, projectName, e.at()); err != nil {
		return nil, err
	}
	if err := SaveSession(root, st); err != nil {
		return nil, errf(ErrCodeSaveFailed, "session persist: %v", err)
	}
	return &CloseReceipt{Envelope: Envelope{OK: true}, LessonSaved: true, Summary: Summarize(st)}, nil
}

// ---- E10–E13 ----

// SnapshotsReceipt（E10）。
type SnapshotsReceipt struct {
	Envelope
	Exists bool           `json:"exists"` // false=该工程无课数据（A13 空视图）
	Items  []SnapIndexRow `json:"items"`
}

// Snapshots 处理 E10（A9 回看列表）。
func (e *Engine) Snapshots(projectPath, projectUUID, stepID string) (*SnapshotsReceipt, error) {
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	store := NewSnapshotStore(root, projectUUID)
	receipt := &SnapshotsReceipt{Envelope: Envelope{OK: true}, Items: []SnapIndexRow{}}
	if _, _, err := LoadSession(root, projectUUID, e.cfg); errors.Is(err, ErrNoSessionOnDisk) {
		return receipt, nil // A13：没上过课=空视图，不建目录
	}
	items, err := store.List(stepID)
	if err != nil {
		return nil, err
	}
	receipt.Exists = true
	receipt.Items = items
	return receipt, nil
}

// SnapshotReceipt（E11）。
type SnapshotReceipt struct {
	Envelope
	Row  SnapIndexRow `json:"row"`
	Item SnapItem     `json:"item"`
}

// Snapshot 处理 E11（快照回看渲染素材）。
func (e *Engine) Snapshot(projectPath, projectUUID, snapshotID string) (*SnapshotReceipt, error) {
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	row, item, err := NewSnapshotStore(root, projectUUID).Load(snapshotID)
	if err != nil {
		return nil, err
	}
	return &SnapshotReceipt{Envelope: Envelope{OK: true}, Row: row, Item: item}, nil
}

// StateReceipt（E13；A12 恢复读的显式口）。
type StateReceipt struct {
	Envelope
	Exists        bool           `json:"exists"`
	State         *SessionState  `json:"state,omitempty"`
	RestoreReport *RestoreReport `json:"restore_report,omitempty"`
}

// State 处理 E13（重开后首个 lesson 调用即惰性恢复；本端点是恢复读）。
func (e *Engine) State(projectPath, projectUUID string) (*StateReceipt, error) {
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, report, err := LoadSession(root, projectUUID, e.cfg)
	if err != nil {
		if errors.Is(err, ErrNoSessionOnDisk) {
			return &StateReceipt{Envelope: Envelope{OK: true}}, nil // exists=false
		}
		return nil, err
	}
	return &StateReceipt{Envelope: Envelope{OK: true}, Exists: true, State: st, RestoreReport: &report}, nil
}

// Summary 处理 E12（A11 纯函数投影；无会话=Exists=false 空视图）。
func (e *Engine) Summary(projectPath, projectUUID string) (*Summary, error) {
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	st, _, err := LoadSession(root, projectUUID, e.cfg)
	if err != nil {
		if errors.Is(err, ErrNoSessionOnDisk) {
			return Summarize(nil), nil
		}
		return nil, err
	}
	return Summarize(st), nil
}

// LoadSeedManifestReferences 是 References 缝的仓库实现：解析 D-3 seed
// manifest（expected_notes[].start_quarter/duration_quarter/pitch →
// lessonjudge.Note）。manifest 缺键返回 false（fail-closed 披露）。
func LoadSeedManifestReferences(path string) (ReferenceNotesFunc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("lessonrun: seed manifest read: %w", err)
	}
	var manifest struct {
		Products []struct {
			SourceID      string `json:"source_id"`
			ExpectedNotes []struct {
				StartQuarter    float64 `json:"start_quarter"`
				DurationQuarter float64 `json:"duration_quarter"`
				Pitch           int     `json:"pitch"`
			} `json:"expected_notes"`
		} `json:"products"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("lessonrun: seed manifest unmarshal: %w", err)
	}
	table := map[string][]lessonjudge.Note{}
	for _, p := range manifest.Products {
		notes := make([]lessonjudge.Note, 0, len(p.ExpectedNotes))
		for _, n := range p.ExpectedNotes {
			notes = append(notes, lessonjudge.Note{Start: n.StartQuarter, Duration: n.DurationQuarter, Pitch: n.Pitch})
		}
		table[p.SourceID] = notes
	}
	return func(key string) ([]lessonjudge.Note, bool) {
		notes, ok := table[key]
		return notes, ok && len(notes) > 0
	}, nil
}
