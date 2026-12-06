// Package legamedesign 实现乐局设计源 vit.legame_design.v0 的解析与语义校验门。
//
// 卡：G0-LEGAME-PARSE-1（W01-A）；格式修订 S1：603 LEGAME-FORMAT-V1-1（架构 S1）。
// 权威契约 docs/LEGAME_DESIGN_CONTRACT_V0.md（v0-frozen，2026-11-18 用户裁定 R1–R6 回填）
// 与修订草案 coord/decisions/2026-12-02-legame-format-v1-draft.md（603 S1；不覆盖冻结 V0 契约）。
//
// 603 S1 增量（同一 schema_version，additive；旧文档仍解析/校验通过）：
//   - 必需段最小化：schema_version / id / title / materials（非空）必填；
//     flow 0..N 节点（白页合法）、objectives/checks/workspace 等其余段可缺省；
//     节点 complete_when 可缺省（纯对话/纯试听环）；不强制固定环节模板或版式。
//   - 新词汇：instruments[]（插件标识/可选 preset 文件+sha/显示名）、fx_chains[]
//     （槽位按信号序：插件/preset/参数/显示名）、workspace.tracks[].instrument/fx_chain
//     （可选引用）、节点 audition（试听=DAW MIDI 轨/音频轨+乐器+FX 链，不是 wav；
//     source_kind 四值 material_midi/material_audio/answer_track/track）、
//     asks[]（题库/内联题面引用）、answer{grid,durations}（沿用 566 词汇）、顶层 persona、
//     runtime_operations（装配/换 FX 的确定性 runtime 操作；不进 CAP-BRIDGE 写边界）。
//   - 材料 kind 保留全闭集并补 audio（text/image/symbolic_reference/midi/audio/
//     midi_or_audio/material_group）；MIDI 不是唯一材料，audio 材料试听不声明 instrument，
//     audio 文件形态检查（扩展名 wav/aif/aiff/flac/mp3，不做解码）。
//   - audition.produces_audio_asset 恒 false（试听/返听不产 wav）。
//   - 校验增量：E-AUD（instrument/fx 引用与槽位格式）、E-MAT（preset 路径/缺失）、
//     E-REF（instrument/fx_chain/material/region 引用）、E-REQ（必需段最小化）。
//
// 边界（越界不属于本包）：
//
//   - 只做 Parse+Validate：不实现 design→level_card 编译（W01-B），不做工程包装配、
//     也不做"是否启用乐局"的判定（W01-C/425）。启用由项目包元数据
//     legame.{enabled,design} 决定（R2）；YAML 的 schema_version 仅承担版本键职责。
//   - 新词汇的编译映射（instruments/fx_chains/audition → 卡/侧车 vit.legame_audition_plan.v0）
//     归 S2（603 卡明确不在 S1）；本包只做格式与语义校验。
//   - 预留版本 vit.project_intent.v0 仅登记（R1）：识别为预留值、不报错、不做 L1
//     校验；非乐局解析路径（M2+）不在本包实现。
//   - 零 IO：Parse 只接受字节流。materials[].file 的存在性/哈希对账（MAT-FILE）、
//     catalog 核验状态（W-MAT 第三触发）、§4.11 显式关闭证据记录的 W、§4.3 空
//     evidence_checks 的 W、T-15/T-16 映射降级 W 等编译期规则归 W01-B（契约 §5.2
//     未给这些项规则号，本包不抢实现）。S1 另提供显式 IO 入口 ValidateAssetFiles
//     （设计期检查器用：材料/preset/persona 文件存在性），不由 Parse 自动调用。
//   - 禁止静默纠正：未知字段（yaml KnownFields(true)）、未知枚举、类型错、引用悬空、
//     必需段缺失一律聚合为 E 诊断返回；唯一允许的归一是 R6b 明示的
//     locator.music_region 单值/列表→[]string（契约 §4.4）。
//   - R5（tempo/budget 缺失→E，不注入缺省）是编译期 fail-closed 规则：源校验入口
//     （Parse/Validate）允许设计期显式 null（契约 §4.6/§4.14 的"编译 E+覆盖参数"），
//     R5 判定由 ValidateCompileReadiness 在"未提供的值也无显式覆盖参数"时执行，
//     W01-B 编译前必须调用（卡面 R5 与本卡"正例 0 E"并存的落点，见回执说明）。
//
// 609-B v2 增量（同一 schema_version，additive；旧文档诊断不变，唯一新差异 =
// 声明了 audition.switchable 的面试出一行 I-NOTE「v2 起缺省可切换，声明仅作备注」）：
//   - 题库区 bank.sources[]（教学向）：题源索引（id/kind/file），题目本体在题源文件；
//     asks[].ref 支持 <题源 id>#<题 id> 形态（前缀 ⊆ bank.sources[].id，零 IO 可校验），
//     无 '#' 的 ref 维持 v1 非空 token 口径；
//   - 谱例面 flow.nodes[].show[]：material（kind ∈ {midi, symbolic_reference}）+
//     bars 1 基页面小节窗（弱起不占号）；显示数据源与试听同一份 MIDI；
//   - 弱起逐材料登记 materials[].pickup_beats（可选 ≥0；仅 midi/midi_or_audio 可声明；
//     缺省回落 workspace.timing.pickup_beats 再 0；换算语义归 609-D，本包不实现）；
//   - 节点级加锁 flow.nodes[].locks 闭集 {instrument, fx, question, metronome, tempo}
//     （缺省空=一切可切换；试听/乐器/效果器默认可切换，v1 audition.switchable 仅作
//     备注出 I-NOTE；metronome/tempo 锁运行期切换，不与 timing/set_timing 矛盾）；
//   - 乐器参数 instruments[].params（参数名→有限数或非空字符串；含 '/' 的字符串值按
//     包内文件引用查存在）；plugin/fx slot plugin 增随包插件路径形态（含 '/' 或以
//     .vst3 结尾 → MAT-PATH + 扩展 .vst3；本机标识 token 兼容）；
//   - 速度/拍号命令组：runtime_operations[].kind 闭集增 set_timing；命令闭集增
//     set_tempo/set_time_signature/set_time_signature_table（仅属 set_timing；
//     取值来源=节点 timing{time_signature, tempo_bpm} 声明；表命令仅登记，出现出
//     W-CHK 降级；节点 timing 无 set_timing 指向出 W-TIMING）。
//     依据：coord/decisions/2026-12-03-legame-format-v2-draft.md（教学乐局分区草案）。
//
// 613-C v2 增量（同一 schema_version，additive；旧文档诊断不变）：
//   - instruments[].soundfont（可选）：包内采样器音色库相对路径（MAT-PATH 同口径，
//     扩展名 .sf2/.sf3；存在性归 ValidateAssetFiles/装配期）。缺省 = 不声明音色库，
//     运行时不动插件状态（旧设计源行为不变）；仅采样器类乐器声明。
//   - 编译侧车 vit.legame_audition_plan.v0 的 instruments[] 随之携带 soundfont 与
//     数值型 params（运行时 set_plugin_param 设 bank/音色号的取值来源）。
//
// 617 v3 增量（同一 schema_version，additive；旧文档缺省=既有行为、诊断逐条不变；
// 本包只做解析/校验，不改 unit2 设计源、不改编译桥、不改运行时）：
//   - flow.nodes[].kind（可选 8 值闭集，对齐 lessonrun.StepConfig.Kind 相位机）；
//     flow.nodes[].click_enabled（可选布尔；缺省 nil=false 语义：该节点不出节拍器）。
//     模板按节点显式声明（kind→click 缺省表不成立：unit2 s1=false 而 s2..s11=true）。
//   - flow.nodes[].answer.form（可选 4 值闭集，实践一判定形态，对齐
//     lessonjudge.MelodyForm）；form 是 answer 子字段，answer 存在才有 form——
//     「form 存在但无 answer」在结构上不可达，不设该 E-REQ（空 answer 合法，566 口径）。
//   - flow.nodes[].auditions[]（可选非空列表；每条 = Audition + listen_for）替代聚合进
//     材料 purpose 的听点；与单数 audition 互斥（同时出现=E-SCHEMA），无 auditions 时
//     桥用 [audition]；每条沿用既有 audition 全部校验，路径前缀 auditions[i]。
//   - flow.nodes[].auditions[].click（可选 *bool，FIX-AUDITION-CLICK-PER-AUDITION-1）：
//     逐条节拍器声明，缺省继承节点 click_enabled；节点 locks 含 metronome 时须与节点值
//     一致（否则 E-AUD）。运行期只读（学生/agent 不切换，面板不出按钮）。
//   - flow.nodes[].figures[]（{material, caption}）：教材页图（material 须 kind=image）
//     + 本步 caption，替代把多步文案用「／」合并进材料 purpose。
//   - 桥接契约（609-D 续卡实现，本卡不实现）：Score=show[0]；试听=auditions[]（无则
//     [audition]）；教材页图=figures[]；不再从 show[1:] 反推试听。
package legamedesign

import (
	"fmt"
	"math"
	"strings"

	"gopkg.in/yaml.v3"
)

// ---- 版本键（契约 §3.3 / §4.1）----

const (
	// SchemaVersionLegameDesign 是乐局设计源唯一认知的版本键。
	SchemaVersionLegameDesign = "vit.legame_design.v0"
	// SchemaVersionProjectIntent 是预留的非乐局意图文档版本键（R1=A）：
	// 仅登记；非乐局解析/注入路径（M2+）未实现，本包识别后不按乐局校验、不报错。
	SchemaVersionProjectIntent = "vit.project_intent.v0"
)

// ---- 闭集枚举（契约 §4；"枚举"为 v0 闭集，新增值须先扩契约再扩实现）----

var (
	// ObjectiveKinds 是 objectives[].kind 闭集。
	ObjectiveKinds = []string{"learning", "music_task"}
	// MaterialKinds 是 materials[].kind 闭集（603 S1 补 audio：材料不只有 MIDI；
	// 用户可按设计需求用原曲音频等）。
	MaterialKinds = []string{"text", "image", "symbolic_reference", "midi_or_audio", "midi", "material_group", "audio"}
	// AuditionMaterialKinds 是 audition.material 可加载的材料 kind（试听=DAW 轨播放：
	// MIDI 材料走乐器轨，audio 材料走音频轨）。
	AuditionMaterialKinds = []string{"midi", "audio", "midi_or_audio"}
	// AuditionSourceKinds 是 audition.source_kind 闭集（604 勘察口径）：
	// material_midi（MIDI 材料）/ material_audio（音频材料）/ answer_track（答题轨返听）/
	// track（工程内已有轨）。
	AuditionSourceKinds = []string{"material_midi", "material_audio", "answer_track", "track"}
	// AudioMaterialExtensions 是 audio 材料文件的扩展名闭集（604 S1；不做 SMF 解析，
	// 只做文件形态检查；真实解码/听核在装配/运行期）。
	AudioMaterialExtensions = []string{"wav", "aif", "aiff", "flac", "mp3"}
	// SoundFontExtensions 是 instruments[].soundfont 的扩展名闭集（613-C：只收采样器
	// 音色库 .sf2/.sf3；包内相对路径 + MAT-PATH 同口径，存在性归 ValidateAssetFiles）。
	SoundFontExtensions = []string{"sf2", "sf3"}
	// TrackRoles 是 workspace.tracks[].role 闭集。
	TrackRoles = []string{"reference", "user_work", "assist_generated", "generated_result"}
	// CheckPurposes 是 checks[].purpose 闭集。
	CheckPurposes = []string{"task_progress", "learning_evidence"}
	// CheckMethods 是 checks[].method 闭集。
	CheckMethods = []string{"user_judgment", "rubric", "deterministic"}
	// CheckOnUnavailable 是 checks[].on_unavailable 闭集。
	CheckOnUnavailable = []string{"request_review", "pause_and_report"}
	// NodeLeads 是 flow.nodes[].lead 闭集。
	NodeLeads = []string{"human", "model"}
	// FlowProgressions 是 flow.progression 闭集（v0 仅 ordered）。
	FlowProgressions = []string{"ordered"}
	// LocatorScopes 是 workspace.regions[].locator.scope 闭集。
	LocatorScopes = []string{"selected_reference_excerpt", "four_clips", "prototype_and_variant", "generated_audio_versions"}
	// AuditionTransportStops 是 audition.transport.stop 闭集（user=由用户/流程停止；
	// range_end=播到窗口末尾自动停）。
	AuditionTransportStops = []string{"user", "range_end"}
	// AuditionSwitchableKinds 是 audition.switchable[].kind 的 v0 接受闭集：
	// 仅 fx_load（换效果器/链）。instrument_preset/fx_bypass 内核当前无对应命令，
	// 归入 AuditionSwitchableDeferredKinds 出 W 降级诊断（不静默、不冒充可用）。
	AuditionSwitchableKinds = []string{"fx_load"}
	// AuditionSwitchableDeferredKinds 是内核暂无命令、v0 只降级不生效的可切换项 kind
	// （plugin_load_preset 未实现、无 bypass 命令；见 584 报告 §2.2/§2.3）。
	AuditionSwitchableDeferredKinds = []string{"instrument_preset", "fx_bypass"}
	// AnswerGrids 是 answer.grid 闭集（沿用 566 EDITOR-GENERIC-PALETTE-1 A 段词汇）。
	AnswerGrids = []string{"eighth", "sixteenth"}
	// AnswerDurations 是 answer.durations 的时值符号名闭集（沿用 566 A/B 段词汇；
	// 与 webui ScoreDuration 名对齐）。
	AnswerDurations = []string{"whole", "half", "dotted_half", "quarter", "dotted_quarter", "eighth", "dotted_eighth", "sixteenth"}
	// RuntimeOperationKinds 是 runtime_operations[].kind 闭集（装配面操作：
	// assemble_track=建轨/载素材/挂乐器与 FX；switch_fx=运行期换 FX 槽位；
	// 609-B v2 增 set_timing=设速度/拍号，取值来源=节点 timing 声明）。
	RuntimeOperationKinds = []string{"assemble_track", "switch_fx", "set_timing"}
	// RuntimeOperationCommands 是 runtime_operations[].commands 的 v0 闭集：
	// 装配/换 FX 的确定性写命令（lead 裁定 B：走 runtime 段，不进 CAP-BRIDGE
	// write_boundary / LLM 写面）。只读+transport 控制命令归 CAP-BRIDGE 闭包表。
	// S1 增量（lead 复核）：补 rename_track（轨命名）与 import_media_to_track（audio 材料
	// 装配；604 REPORT §1.1/§4 A1 音频最小切片 add_track+rename_track+import_media_to_track）。
	// 609-B v2 增量：补 set_tempo/set_time_signature/set_time_signature_table
	// （内核 tempo-and-meter 组已登记，compile_tables.go 注释「登记≠启用」）。
	RuntimeOperationCommands = []string{"add_track", "rename_track", "import_midi_to_track", "import_media_to_track", "instantiate_plugin", "rack_add_node", "delete_plugin", "set_plugin_param", "set_tempo", "set_time_signature", "set_time_signature_table"}
	// TimingOperationCommands 是 set_timing 专属命令子闭集（609-B v2）：速度/拍号的
	// 确定性写命令，只允许出现在 kind=set_timing 的操作下（出现在 assemble_track/
	// switch_fx 下 = E-SCHEMA）。set_time_signature_table 仅登记（表形态未启用），
	// 出现即 W-CHK 降级，不冒充可用。
	TimingOperationCommands = []string{"set_tempo", "set_time_signature", "set_time_signature_table"}
	// EvidenceGranularities 是 evidence_recording.requested_granularity 闭集。
	EvidenceGranularities = []string{"key_action", "region", "saved_revision"}
	// EvidenceCheckpoints 是 evidence_recording.checkpoints 闭集。
	EvidenceCheckpoints = []string{"node_entry", "meaningful_revision", "submission"}
	// EvidenceUnknownSources 是 evidence_recording.unknown_source 闭集（v0 仅此值）。
	EvidenceUnknownSources = []string{"mark_unverified"}
	// SubmissionOnReturns 是 submission.on_return 闭集（v0 仅此值）。
	SubmissionOnReturns = []string{"preserve_history_and_continue"}
	// SubmissionReports 是 submission.reports 闭集。
	SubmissionReports = []string{"assignment_report", "key_context_summary"}
	// CompletionExports 是 completion.export 闭集（v0 仅此值）。
	CompletionExports = []string{"optional"}
	// BudgetOnLimits 是 budget.on_limit 闭集（v0 仅此值）。
	BudgetOnLimits = []string{"preserve_and_pause"}

	// ---- 609-B v2 新闭集（教学乐局分区；additive）----

	// BankSourceKinds 是 bank.sources[].kind 闭集（题库区题源索引）：
	// question_bank=题库 / readings=读数卷 / seed_manifest=种子 MIDI 清单。
	BankSourceKinds = []string{"question_bank", "readings", "seed_manifest"}
	// NodeLockKinds 是 flow.nodes[].locks 闭集（节点级加锁；缺省空=一切可切换）。
	// instrument/fx=本节点试听面固定（不得换乐器/效果器）；question=本节点题目
	// 不得被现出的等价题替换；metronome=节拍器开关状态固定（click 门）；
	// tempo=速度固定（用户 2026-12-03 晚裁定：加节拍器、速度）。
	// metronome/tempo 与节点 timing/set_timing 不矛盾（课程自己设速度是设计行为，
	// 加锁约束的是运行期切换），也不做无作用面检查（每个节点都有对应面）。
	NodeLockKinds = []string{"instrument", "fx", "question", "metronome", "tempo"}
	// ShowMaterialKinds 是 show[].material 可引用的材料 kind 闭集
	// （谱例从 MIDI/符号参考加载，与试听同一份数据源；音频/文本/图片不走 show）。
	ShowMaterialKinds = []string{"midi", "symbolic_reference"}
	// PickupMaterialKinds 是可声明 pickup_beats 的材料 kind 闭集
	// （弱起量只对可播放材料有意义；其它 kind 声明 = E-REQ）。
	PickupMaterialKinds = []string{"midi", "midi_or_audio"}

	// ---- 617 v3 新闭集（教学流词汇；additive）----

	// NodeKinds 是 flow.nodes[].kind 闭集（教学流相位机，对齐 lessonrun.StepConfig.Kind
	// 8 值）：opening=开场 / listen_only=纯听 / knowledge=知识点 / practice1_form=实践一
	// （线形）/ practice2_technique=实践二（手法）/ practice3_reference=实践三（参照）/
	// final_versions=成曲两版 / closing=收束。缺省 nil=不声明（旧文档行为不变）。
	NodeKinds = []string{"opening", "listen_only", "knowledge", "practice1_form", "practice2_technique", "practice3_reference", "final_versions", "closing"}
	// AnswerForms 是 flow.nodes[].answer.form 闭集（实践一判定形态，对齐
	// lessonjudge.MelodyForm 4 值）。仅在 answer 内声明；缺省=既有行为。
	AnswerForms = []string{"free_curve", "flat_line", "gentle_motion", "undulating"}
	// FigureMaterialKinds 是 figures[].material 可引用的材料 kind 闭集
	// （教材页图=image 材料；谱例走 show[]，不混用）。
	FigureMaterialKinds = []string{"image"}
)

// ---- 调号 30 调封闭枚举（R6a=C）----

// MajorKeySignatures 是 15 个大调（R6a=C；扩值须先扩契约）。
var MajorKeySignatures = []string{"C", "G", "D", "A", "E", "B", "F#", "C#", "F", "Bb", "Eb", "Ab", "Db", "Gb", "Cb"}

// MinorKeySignatures 是 15 个关系小调（R6a=C）。
var MinorKeySignatures = []string{"Am", "Em", "Bm", "F#m", "C#m", "G#m", "D#m", "A#m", "Dm", "Gm", "Cm", "Fm", "Bbm", "Ebm", "Abm"}

var keySignatureSet = func() map[string]bool {
	m := make(map[string]bool, len(MajorKeySignatures)+len(MinorKeySignatures))
	for _, k := range MajorKeySignatures {
		m[k] = true
	}
	for _, k := range MinorKeySignatures {
		m[k] = true
	}
	return m
}()

// IsValidKeySignature 报告 token 是否属于 R6a=C 的 30 调封闭枚举
// （token 写法=大写根音+可选 #/b，小调加后缀 m；集合外一律 E-SCHEMA）。
func IsValidKeySignature(token string) bool { return keySignatureSet[token] }

// ---- 结构（yaml 标签与 coord/lesson-designs/music-creation-unit2/design.v1.yaml 逐键对齐）----

// Design 是 vit.legame_design.v0 设计源的结构化形态（契约 §4.1 顶层 17 段 +
// 603 S1 新增 additive 段 instruments/fx_chains/persona/runtime_operations +
// 609-B v2 新增 additive 段 bank）。
type Design struct {
	SchemaVersion      string              `yaml:"schema_version"`
	ID                 string              `yaml:"id"`
	Revision           *int                `yaml:"revision"`
	Title              string              `yaml:"title"`
	Brief              *BriefBlock         `yaml:"brief"`
	Objectives         []Objective         `yaml:"objectives"`
	Materials          []Material          `yaml:"materials"`
	Instruments        []Instrument        `yaml:"instruments"` // 603 S1：可选（可引用词汇）
	FXChains           []FXChain           `yaml:"fx_chains"`   // 603 S1：可选（可切换效果器链）
	Bank               *Bank               `yaml:"bank"`        // 609-B v2：可选题库区（题源索引，不内联题目）
	Workspace          *Workspace          `yaml:"workspace"`
	CapabilityRequests []CapabilityRequest `yaml:"capability_requests"`
	Checks             []Check             `yaml:"checks"`
	Flow               *Flow               `yaml:"flow"`
	Guidance           *GuidanceBlock      `yaml:"guidance"`
	EvidenceRecording  *EvidenceRecording  `yaml:"evidence_recording"`
	Submission         *Submission         `yaml:"submission"`
	Completion         *Completion         `yaml:"completion"`
	Budget             *Budget             `yaml:"budget"`
	PendingQuestions   []string            `yaml:"pending_questions"`
	Persona            *Persona            `yaml:"persona"`            // 603 S1：可选乐局级人设
	RuntimeOperations  []RuntimeOperation  `yaml:"runtime_operations"` // 603 S1：装配/换 FX（不进写边界）
}

// BriefBlock 是 brief（L0 可选，全子字段可选；契约 §4.2）。
type BriefBlock struct {
	Audience         string   `yaml:"audience"`
	MusicTask        string   `yaml:"music_task"`
	FinalDeliverable string   `yaml:"final_deliverable"`
	Prerequisites    []string `yaml:"prerequisites"`
	EstimatedMinutes *int     `yaml:"estimated_minutes"` // null=不以课时限制（仅 I-NOTE）
}

// Objective 是 objectives[]（L1 必填段；契约 §4.3）。
type Objective struct {
	ID             string   `yaml:"id"`
	Kind           string   `yaml:"kind"`
	Description    string   `yaml:"description"`
	EvidenceChecks []string `yaml:"evidence_checks"`
}

// Material 是 materials[]（L1 必填段；契约 §4.4）。
type Material struct {
	ID          string           `yaml:"id"`
	Kind        string           `yaml:"kind"`
	File        *string          `yaml:"file"` // null=登记未备料（合法；W-MAT）
	Purpose     string           `yaml:"purpose"`
	Source      string           `yaml:"source"`
	Locator     *MaterialLocator `yaml:"locator"`
	PickupBeats *float64         `yaml:"pickup_beats"` // 609-B v2：可选弱起量（≥0；仅 midi/midi_or_audio；缺省回落 workspace.timing.pickup_beats 再 0；换算归 609-D）
}

// MaterialLocator 是材料 locator（§4.4；pdf/printed pages 可空可缺，music_region 三态归一）。
type MaterialLocator struct {
	PDFPages     []int       `yaml:"pdf_pages"`
	PrintedPages []int       `yaml:"printed_pages"`
	MusicRegion  MusicRegion `yaml:"music_region"`
}

// MusicRegion 是 locator.music_region 的归一形态（R6b=A）：设计源允许单字符串、
// 字符串列表或 null，解析后统一为 []string（null/缺省=nil）。
// 该归一是契约明示的归一，不属于"静默纠正"。
type MusicRegion []string

// UnmarshalYAML 接受标量字符串/字符串列表/null 三态并归一为 []string；
// 其他 YAML 形态/类型一律返回错误（经 Parse 聚合为 E-SCHEMA）。
func (m *MusicRegion) UnmarshalYAML(value *yaml.Node) error {
	for value.Kind == yaml.AliasNode {
		value = value.Alias
	}
	switch value.Kind {
	case yaml.ScalarNode:
		if value.Tag == "!!null" {
			*m = nil
			return nil
		}
		if value.Tag != "!!str" {
			return fmt.Errorf("music_region 须为字符串或字符串列表（got %s 标量）", value.Tag)
		}
		var s string
		if err := value.Decode(&s); err != nil {
			return fmt.Errorf("music_region 须为字符串或字符串列表: %w", err)
		}
		*m = MusicRegion{s}
		return nil
	case yaml.SequenceNode:
		var list []string
		if err := value.Decode(&list); err != nil {
			return fmt.Errorf("music_region 列表项须为字符串: %w", err)
		}
		*m = MusicRegion(list)
		return nil
	default:
		return fmt.Errorf("music_region 须为字符串/字符串列表/null（got YAML kind %v）", value.Kind)
	}
}

// Workspace 是 workspace（L0/L1 混合；契约 §4.6）。
type Workspace struct {
	Timing  *Timing  `yaml:"timing"`
	Tracks  []Track  `yaml:"tracks"`
	Regions []Region `yaml:"regions"` // L1 必填（非空）
}

// Timing 是 workspace.timing（L0 可选；§4.6 两层计量落点）。
type Timing struct {
	TimeSignature *string  `yaml:"time_signature"` // N/D（N,D 正整数）
	KeySignature  *string  `yaml:"key_signature"`  // R6a=C 30 调封闭枚举；设计层字段不进卡（T-10）
	TempoBPM      *float64 `yaml:"tempo_bpm"`      // >0；null=未定（R5 编译 E+覆盖参数）
	PickupBeats   *float64 `yaml:"pickup_beats"`   // >=0（缺省 0）
}

// Track 是 workspace.tracks[]（L1 可选；§4.6；603 S1 增 instrument/fx_chain 可选引用）。
type Track struct {
	ID              string  `yaml:"id"`
	Name            string  `yaml:"name"`
	Role            string  `yaml:"role"`
	InitialMaterial *string `yaml:"initial_material"` // null 合法；非 null ⊆ materials[].id（REF-MAT；midi 或 audio 均可）
	Instrument      *string `yaml:"instrument"`       // 603 S1：⊆ instruments[].id（REF-TRACK-INST；仅 MIDI 轨有意义）
	FXChain         *string `yaml:"fx_chain"`         // 603 S1：⊆ fx_chains[].id（REF-TRACK-FX；MIDI/audio 均可）
	EditableByUser  *bool   `yaml:"editable_by_user"` // 设计层字段不进卡（I-NOTE）
}

// Region 是 workspace.regions[]（L1 必填段；§4.6）。
type Region struct {
	ID      string         `yaml:"id"`
	Track   string         `yaml:"track"`   // ⊆ tracks[].id（REF-REGION）
	Locator *RegionLocator `yaml:"locator"` // 联合形态闭集，恰一种寻址语义（REG-LOC）
	Purpose string         `yaml:"purpose"`
}

// RegionLocator 是 region locator 联合形态闭集（§4.6）：
// scope 型 / clip 型（clip_alias）/ 多 clip 型（scope=four_clips + clip_aliases + bars_per_clip），
// 外加 region 级 time_signature 计量覆盖声明（须=工程计量，REG-METER）。
type RegionLocator struct {
	Scope         *string  `yaml:"scope"`
	ClipAlias     *string  `yaml:"clip_alias"`
	ClipAliases   []string `yaml:"clip_aliases"`
	Bars          *int     `yaml:"bars"`
	BarsPerClip   *int     `yaml:"bars_per_clip"`
	TimeSignature *string  `yaml:"time_signature"`
}

// CapabilityRequest 是 capability_requests[]（L1 可选；§4.7）。
type CapabilityRequest struct {
	ID       string  `yaml:"id"`
	Request  string  `yaml:"request"`
	Required *bool   `yaml:"required"` // required=true 且 CAP-BRIDGE 闭包表无条目→E-CAP
	Fallback *string `yaml:"fallback"` // null 合法=无 fallback
}

// Check 是 checks[]（L1 必填段；§4.8）。
type Check struct {
	ID            string `yaml:"id"`
	Purpose       string `yaml:"purpose"`
	Method        string `yaml:"method"`
	Target        string `yaml:"target"` // ⊆ regions[].id ∪ {submission_snapshot}（REF-CHK）
	Criterion     string `yaml:"criterion"`
	Evidence      string `yaml:"evidence"`
	OnUnavailable string `yaml:"on_unavailable"`
}

// Flow 是 flow（L1 必填段；§4.9）。
type Flow struct {
	Progression string `yaml:"progression"`
	Nodes       []Node `yaml:"nodes"`
}

// Node 是 flow.nodes[]（§4.9；603 S1 增 audition/asks/answer 可选 facet；
// 609-B v2 增 show/locks/timing；617 v3 增 kind/click_enabled/auditions/figures 教学流词汇）。
type Node struct {
	ID               string            `yaml:"id"`
	Title            string            `yaml:"title"`
	ObjectiveRefs    []string          `yaml:"objective_refs"` // 空表合法；每项 ⊆ objectives[].id
	Task             string            `yaml:"task"`
	Lead             string            `yaml:"lead"`
	Kind             *string           `yaml:"kind"`          // 617 v3：可选教学流相位机（8 值闭集；缺省=不声明，旧文档行为不变）
	ClickEnabled     *bool             `yaml:"click_enabled"` // 617 v3：可选节拍器门；缺省 nil=false 语义（该节点不出节拍器）
	UsesMaterials    []string          `yaml:"uses_materials"`    // 不进卡（I-NOTE；注入语境 W02）
	UsesRegions      []string          `yaml:"uses_regions"`      // 不进卡（I-NOTE）
	UsesCapabilities []string          `yaml:"uses_capabilities"` // 不进卡（I-NOTE）
	HumanDecides     []string          `yaml:"human_decides"`     // 不进卡（I-NOTE）
	ModelMayDo       []string          `yaml:"model_may_do"`      // 编译→卡 model_does（T-16）
	Freedom          *NodeFreedom      `yaml:"freedom"`           // 不进卡（I-NOTE）
	Guidance         *NodeGuidance     `yaml:"guidance"`
	CompleteWhen     []string          `yaml:"complete_when"` // 可缺省（603 S1：纯对话环合法）；非空时每项 ⊆ checks[].id
	CollectEvidence  []string          `yaml:"collect_evidence"`
	LeavesBehind     string            `yaml:"leaves_behind"` // 不进卡（I-NOTE）
	Transition       string            `yaml:"transition"`    // 不进卡（I-NOTE）
	Audition         *Audition         `yaml:"audition"`      // 603 S1：可选试听 facet（DAW 轨播放，非 wav）
	Auditions        []Audition        `yaml:"auditions"`     // 617 v3：可选试听列表（每条=Audition+listen_for；与 audition 互斥，存在须非空）
	Asks             []Ask             `yaml:"asks"`          // 603 S1：可选题面（题库/内联）
	Answer           *AnswerConstraint `yaml:"answer"`        // 603 S1：作答约束（grid/durations，沿用 566；617 v3 增 form）
	Show             []ShowEntry       `yaml:"show"`          // 609-B v2：可选谱例面（从 MIDI/符号参考加载，与试听同源）
	Figures          []Figure          `yaml:"figures"`       // 617 v3：可选教材页图（material 须 kind=image + 本步 caption）
	// AnswerSeed 是进题自动预置答题轨的声明（FIX-PRACTICE2-SEED-1，仅
	// practice2_technique / practice3_reference）：把 materials[] 中一条 MIDI 参照
	// 材料预置成答题轨上的片段（不进卡；装配桥→lessonrun.StepConfig.AnswerSeed）。
	// 缺省 nil=不预置（旧设计源行为不变）。
	AnswerSeed *NodeAnswerSeed `yaml:"answer_seed"`
	Locks      []string        `yaml:"locks"`  // 609-B v2：可选节点加锁闭集（缺省空=一切可切换）
	Timing     *NodeTiming     `yaml:"timing"` // 609-B v2：可选节点计量声明（set_timing 操作的取值来源）
}

// EffectiveClick 返回节点 click_enabled 的真值（缺省 nil=false 语义：该节点不出节拍器）。
// FIX-AUDITION-CLICK-PER-AUDITION-1：auditions[].click 缺省继承本值；locks 含
// metronome 时逐条点击须与本值一致（validateNodeLocks）。
func (n *Node) EffectiveClick() bool {
	return n != nil && n.ClickEnabled != nil && *n.ClickEnabled
}

// NodeAnswerSeed 是节点 answer_seed（FIX-PRACTICE2-SEED-1）：进题把参照材料预置进
// 该步答题轨的声明形态。
//
//	material   ⊆ materials[].id，kind 须 midi（音符来源=seed manifest 同一份参照表）
//	clip_alias 预置片段别名（非空；与 workspace.regions[].locator.clip_alias 同域唯一）
//	bars       预置区小节数（>0；判定窗换算用）
type NodeAnswerSeed struct {
	Material  string `yaml:"material"`
	ClipAlias string `yaml:"clip_alias"`
	Bars      int    `yaml:"bars"`
}

// ---- 603 S1 新词汇：乐器 / 效果器链 / 试听 / 提问 / 人设 / runtime 装配 ----

// Instrument 是 instruments[]（603 S1 可选段）：可引用乐器定义。
// 插件标识为自由 token（VST3 adapter identity / identifier）；preset 为可选包内相对文件，
// 声明 sha256 时必须同时有 preset_file（装配期对账；设计期存在性由 ValidateAssetFiles 查）。
// 609-B v2：plugin 兼接受随包插件的包内相对 .vst3 路径（含 '/' 或以 .vst3 结尾即按
// 路径形态校验；本机标识因含安装路径哈希、随包分发文档不能写死）；params 为可选
// 参数表（值=有限数或非空字符串，与 preset_file 可并存：先载 preset 再设 params）。
type Instrument struct {
	ID           string  `yaml:"id"`
	Plugin       string  `yaml:"plugin"`        // 插件标识 token 或包内相对 .vst3 路径（非空）
	PresetFile   *string `yaml:"preset_file"`   // 可选：包内相对路径（MAT-PATH）
	PresetSHA256 *string `yaml:"preset_sha256"` // 可选：64 位小写十六进制（须绑定 preset_file）
	DisplayName  string  `yaml:"display_name"`  // 非空显示名
	// SoundFont 是 613-C 可选字段：包内采样器音色库相对路径（MAT-PATH；扩展名
	// .sf2/.sf3）；缺省 = 不动插件状态（旧设计源行为不变）。仅采样器类乐器声明。
	SoundFont *string              `yaml:"soundfont"`
	Params    map[string]yaml.Node `yaml:"params"` // 609-B v2：可选 参数名→有限数或非空字符串（键排序遍历，含 '/' 的字符串按包内文件引用）
}

// InstrumentParam 是 instruments[].params 解析后的一个值（有限数或非空字符串，二者恰一）。
// 为编译桥接（609-D）等消费方提供带类型的读取口，避免各处手写 yaml.Node 解码。
type InstrumentParam struct {
	IsText bool
	Number float64
	Text   string
}

// ParamValues 返回 instruments[].params 的带类型视图；键序不确定（map）。
// 非法节点（Validate 已报 E-SCHEMA 的那些）返回零值且 IsText=false、Number=0、Text=""，不 panic。
func (in *Instrument) ParamValues() map[string]InstrumentParam {
	out := make(map[string]InstrumentParam, len(in.Params))
	for key, node := range in.Params {
		for node.Kind == yaml.AliasNode {
			node = *node.Alias
		}
		switch node.Tag {
		case "!!str":
			var s string
			if err := node.Decode(&s); err == nil && strings.TrimSpace(s) != "" {
				out[key] = InstrumentParam{IsText: true, Text: s}
				continue
			}
			out[key] = InstrumentParam{}
		case "!!int", "!!float":
			var f float64
			if err := node.Decode(&f); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
				out[key] = InstrumentParam{Number: f}
				continue
			}
			out[key] = InstrumentParam{}
		default:
			out[key] = InstrumentParam{} // null/布尔/序列/映射：零值（Validate 已报 E-SCHEMA）
		}
	}
	return out
}

// FXChain 是 fx_chains[]（603 S1 可选段）：可切换效果器链；slots 按信号序排列，
// 空 slots=直通链（可用于 A/B 的“不加效果器”基线）。
type FXChain struct {
	ID          string   `yaml:"id"`
	DisplayName string   `yaml:"display_name"`
	Slots       []FXSlot `yaml:"slots"` // 信号序（列表顺序=串接顺序）
}

// FXSlot 是 fx_chains[].slots[] 的一个效果器槽位（603 S1；槽位格式 E-AUD）。
type FXSlot struct {
	ID           string             `yaml:"id"`            // 链内唯一槽位 id（E-AUD）
	Plugin       string             `yaml:"plugin"`        // 插件标识（非空，E-AUD）
	PresetFile   *string            `yaml:"preset_file"`   // 可选：包内相对路径（MAT-PATH/E-MAT）
	PresetSHA256 *string            `yaml:"preset_sha256"` // 可选：64 位小写十六进制
	Params       map[string]float64 `yaml:"params"`        // 参数名→归一值（有限数；E-AUD）
}

// Audition 是 flow 节点的可选试听 facet（603/604 S1）：
// **试听=DAW MIDI 轨/音频轨+乐器+FX 链，不是 wav；produces_audio_asset 恒 false（不产 wav）**。
// 由必填 `source_kind` 四值声明来源语义（604 勘察口径）：
//   - material_midi：MIDI 材料（可配乐器/FX/窗口）；
//   - material_audio：音频材料（原曲等；不声明 instrument）；
//   - answer_track：答题轨返听（`step` 指向产生 AnswerClip 的节点；运行期按步骤定位，不渲染 wav）；
//   - track：工程内已有轨（乐器/FX 可选）。
//
// instrument 仅对 MIDI 语义有意义（material_midi/answer_track/MIDI track）；audio 材料
// 出现 instrument = E 诊断。chain 对 MIDI/audio 都可选；transport 两者都需要；
// switchable 为可切换项（v0 仅 fx_load）。
type Audition struct {
	SourceKind         *string              `yaml:"source_kind"` // 必填，闭集四值
	Material           *string              `yaml:"material"`    // source_kind=material_midi|material_audio：⊆ materials[].id
	Step               *string              `yaml:"step"`        // source_kind=answer_track：⊆ flow.nodes[].id（AnswerClip 定位）
	Track              *string              `yaml:"track"`       // source_kind=track：⊆ tracks[].id
	Instrument         *string              `yaml:"instrument"`  // ⊆ instruments[].id（仅 MIDI 语义；material_audio 出现=E-AUD）
	Chain              *string              `yaml:"chain"`       // ⊆ fx_chains[].id
	Bars               []int                `yaml:"bars"`        // 可选小节窗口 [起,止]（1 基；E-AUD 形态）
	Transport          *AuditionTransport   `yaml:"transport"`
	Switchable         []AuditionSwitchable `yaml:"switchable"`
	ProducesAudioAsset *bool                `yaml:"produces_audio_asset"` // 恒 false（试听/返听不产 wav）；true=E-AUD
	// Click 是 FIX-AUDITION-CLICK-PER-AUDITION-1 可选逐条节拍器声明：nil=继承节点
	// click_enabled（旧文档解析不变）；非 nil=本试听专用值。节点 locks 含 metronome
	// 时须与节点 click_enabled 一致（否则 E-AUD；运行期只读，不提供切换）。
	Click *bool `yaml:"click"`
	// ListenFor 是 617 v3 可选逐条听点（非空字符串）：auditions[] 每条声明本步听什么；
	// 单数 audition 亦接受（等价语义）。缺省=不声明（桥不回退材料 purpose）。
	ListenFor *string `yaml:"listen_for"`
}

// EffectiveClick 返回本试听的节拍器真值：click 有值用值，缺省继承节点 click_enabled。
// 装配桥（legameassembly）用它在装配层算好 effective 值，前端/运行期只读消费。
func (a *Audition) EffectiveClick(nodeClick bool) bool {
	if a == nil || a.Click == nil {
		return nodeClick
	}
	return *a.Click
}

// AuditionTransport 是试听播放控制（MIDI/audio 源都适用）。
type AuditionTransport struct {
	Loop  *bool   `yaml:"loop"`  // 循环播放（缺省 false）
	Start *string `yaml:"start"` // ⊆ regions[].id（试听窗口区域，REF-AUD-REGION）
	Stop  *string `yaml:"stop"`  // 闭集 {user, range_end}（缺省 user）
}

// AuditionSwitchable 是可切换项（v0 仅 fx_load=换效果器/链）。
type AuditionSwitchable struct {
	ID      string   `yaml:"id"`      // 节点内唯一
	Kind    string   `yaml:"kind"`    // 闭集 v0 {fx_load}；instrument_preset/fx_bypass 出 W 降级
	Options []string `yaml:"options"` // 可切换目标 ⊆ fx_chains[].id（非空，REF-AUD-SW）
}

// Ask 是 flow.nodes[].asks[]（603 S1 可选）：题库引用或内联题面，二者恰一。
// 609-B v2：ref 支持 <题源 id>#<题 id> 形态（前缀 ⊆ bank.sources[].id，零 IO 可校验）；
// 不含 '#' 的 ref 维持 v1 非空 token 口径（装配期解析）。
type Ask struct {
	ID       string   `yaml:"id"`       // 节点内唯一
	Ref      *string  `yaml:"ref"`      // 题库/题面引用（非空 token；v2 增 <bank.sources[].id>#<题 id> 形态）
	Question *string  `yaml:"question"` // 内联题面（非空）
	Options  []string `yaml:"options"`  // 可选项（可选，客观题用）
}

// AnswerConstraint 是 flow.nodes[].answer（603 S1 可选；沿用 566 词汇；617 v3 增 form）。
type AnswerConstraint struct {
	Grid      *string  `yaml:"grid"`      // 闭集 {eighth, sixteenth}
	Durations []string `yaml:"durations"` // 时值符号名闭集（whole/half/.../sixteenth；不重复）
	// Form 是 617 v3 可选实践一判定形态（4 值闭集；对齐 lessonjudge.MelodyForm）。
	// 作为 answer 子字段声明：answer 存在才有 form，故「form 存在但无 answer」结构不可达；
	// 空 answer（无 grid/durations）合法（566 口径：grid 缺省=十六分），form 不附加该限制。
	Form *string `yaml:"form"`
}

// Persona 是顶层 persona（603 S1 可选）：乐局级人设/语气/开场白；
// 编译落卡 persona_slot（S2），运行时注入（S3）。
type Persona struct {
	ID       string  `yaml:"id"`       // 可选 persona_slot.id
	Name     string  `yaml:"name"`     // 可选称呼
	Form     *string `yaml:"form"`     // 可选卡 persona_slot.form
	Source   *string `yaml:"source"`   // 可选人设文件（包内相对路径；MAT-PATH/E-MAT）
	Style    *string `yaml:"style"`    // 可选内联语气/教学法（自由文本）
	Greeting *string `yaml:"greeting"` // 可选开场白/问候
}

// RuntimeOperation 是 runtime_operations[]（603 S1 可选）：装配/换 FX 的确定性 runtime
// 操作声明。lead 裁定 B：本段不进 CAP-BRIDGE 闭包表/write_boundary/LLM 写面；
// 只读+transport 控制命令归 CAP-BRIDGE，装配/换 FX 写命令归本段（编译期 S2 消费）。
// 609-B v2：kind 增 set_timing（设速度/拍号）；操作条目列命令名，取值在被引用对象上
// （节点 timing 声明），沿用 v1「登记运行期确定性写」的格局。
type RuntimeOperation struct {
	ID       string   `yaml:"id"`
	Kind     string   `yaml:"kind"`     // 闭集 {assemble_track, switch_fx, set_timing}
	Node     *string  `yaml:"node"`     // 可选 ⊆ flow.nodes[].id（REF-OP-NODE；set_timing 必填）
	Track    *string  `yaml:"track"`    // 可选 ⊆ workspace.tracks[].id（REF-OP-TRACK；set_timing 不得声明）
	Commands []string `yaml:"commands"` // 非空；闭集 RuntimeOperationCommands（装配/换 FX/速度拍号写命令）
}

// ---- 609-B v2 新结构（教学乐局分区）----

// Bank 是题库区（609-B v2 可选段）：题源素材的索引，只放索引不内联题目；
// 题目本体、等价题关系都在题源文件里（等价题不进格式）。
type Bank struct {
	Sources []BankSource `yaml:"sources"` // 非空（段存在但 sources 空 = E-REQ）
}

// BankSource 是 bank.sources[]：一条题源（题库/读数卷/种子清单）。
type BankSource struct {
	ID   string `yaml:"id"`   // 非空、段内唯一；asks[].ref 的 '#' 前缀须 ∈ 此集合
	Kind string `yaml:"kind"` // 闭集 {question_bank, readings, seed_manifest}
	File string `yaml:"file"` // 非空；包内相对路径（MAT-PATH；存在性 ValidateAssetFiles/装配期查）
}

// ShowEntry 是 flow.nodes[].show[]：一段素材一个谱例条目（可多条，如两首并排）。
// 显示的数据源与试听同一份 MIDI（「看到的 = 听到的」）；教材页图不走 show（用
// materials.kind: image + figures[] 本步 caption）。
type ShowEntry struct {
	Material string `yaml:"material"` // ⊆ materials[].id；kind ∈ {midi, symbolic_reference}
	Bars     []int  `yaml:"bars"`     // 可选小节窗 [起,止]（1 基页面小节号，弱起不占号；弱起量由材料 pickup_beats 登记）
}

// Figure 是 flow.nodes[].figures[] 的一条教材页图（617 v3）：共享材料页 + 本步 caption。
// material 须引用 kind=image 的材料（缺 material=E-REQ；悬空=E-REF；kind≠image=E-SCHEMA）；
// caption 可选（自由文本；空字符串=未声明）。教材页图不走 show[]（show=谱例面）。
type Figure struct {
	Material string `yaml:"material"` // ⊆ materials[].id 且 kind=image
	Caption  string `yaml:"caption"`  // 可选本步 caption（自由文本）
}

// NodeTiming 是 flow.nodes[].timing（609-B v2 可选）：节点计量声明，
// set_time_signature/set_tempo 操作的取值来源（值放声明面，操作只登记命令）。
type NodeTiming struct {
	TimeSignature *string  `yaml:"time_signature"` // N/D（形态同 workspace.timing.time_signature）
	TempoBPM      *float64 `yaml:"tempo_bpm"`      // >0 有限数
}

// NodeFreedom 是节点 freedom（自由文本两栏；不进卡）。
type NodeFreedom struct {
	Fixed []string `yaml:"fixed"`
	Open  []string `yaml:"open"`
}

// NodeGuidance 是节点级教学（introduction/teaching_points/hint_ladder/on_stuck）。
type NodeGuidance struct {
	Introduction   string   `yaml:"introduction"`
	TeachingPoints []string `yaml:"teaching_points"`
	HintLadder     []string `yaml:"hint_ladder"`
	OnStuck        string   `yaml:"on_stuck"`
}

// GuidanceBlock 是顶层 guidance（L0 可选，全自由文本；§4.10）。
type GuidanceBlock struct {
	Approach              string `yaml:"approach"`
	HelpPolicy            string `yaml:"help_policy"`
	ExplorationPolicy     string `yaml:"exploration_policy"`
	LearnerDecisionPolicy string `yaml:"learner_decision_policy"`
}

// EvidenceRecording 是 evidence_recording（L1 可选；§4.11）。
// 段缺省=编译期保守缺省注入（I-NOTE）；显式 false→W 归 W01-B（§5.2 未给规则号）。
type EvidenceRecording struct {
	RequestedGranularity       []string `yaml:"requested_granularity"`
	RecordInitiatorAndExecutor *bool    `yaml:"record_initiator_and_executor"`
	RecordHelpDisclosed        *bool    `yaml:"record_help_disclosed"`
	RecordVerifiedProgression  *bool    `yaml:"record_verified_progression"`
	PinSubmissionLogRange      *bool    `yaml:"pin_submission_log_range"`
	UnknownSource              *string  `yaml:"unknown_source"`
	Checkpoints                []string `yaml:"checkpoints"`
}

// Submission 是 submission（L1 可选；§4.12）。
type Submission struct {
	FreezeProjectAndEvidenceSnapshot *bool    `yaml:"freeze_project_and_evidence_snapshot"`
	TeacherReviewRequired            *bool    `yaml:"teacher_review_required"`
	ReviewByObjective                *bool    `yaml:"review_by_objective"`
	RetainPreviousSubmissions        *bool    `yaml:"retain_previous_submissions"`
	OnReturn                         *string  `yaml:"on_return"`
	Reports                          []string `yaml:"reports"`
	IncludeRawEvidenceIndex          *bool    `yaml:"include_raw_evidence_index"`
	SummaryClaimsRequireEvidenceRefs *bool    `yaml:"summary_claims_require_evidence_refs"`
}

// Completion 是 completion（L1 可选；§4.13）。
type Completion struct {
	RequiredDeliverables     []string `yaml:"required_deliverables"`
	RequiredChecks           []string `yaml:"required_checks"`             // ⊆ checks[].id（REF-COMP）
	LearningEvidenceToRecord []string `yaml:"learning_evidence_to_record"` // ⊆ checks[].id（REF-COMP）
	UserConfirmClosure       *bool    `yaml:"user_confirm_closure"`
	Export                   *string  `yaml:"export"`
}

// Budget 是 budget（L0 可选；§4.14）。两数值 null=运行时决定；编译目标要求 ≥1（R5）。
type Budget struct {
	MaxTurns    *int    `yaml:"max_turns"`
	MaxLLMCalls *int    `yaml:"max_llm_calls"`
	OnLimit     *string `yaml:"on_limit"`
}
