package lessonrun

// S19 成曲面（527 LESSON-FINALVERSION-1 起；FIX-S19-YUE2-SINGLE-1 改为 YuE2 单版）：
// 学员八小节（答题三/S18 窗口）→ genapi 生成**一条**音频 → 作为 S19 唯一版本；
// 不再有 A/B 两版与偏好选择（旧 A/B 索引行只读兼容）。
//
// 职责分界（契约 §2/§8）：
//   - 本文件=编排与数据面：守卫、指纹、seq 索引库、Status/Prepare/Cancel；
//   - 生成本体在 SongRenderer 缝（生产=lessonrender.YueRenderer；零栈测试注入 fake）；
//   - prepare 的会话校验持 e.mu，生成执行锁外（YuE2 两段生成长时延不得阻塞既有
//     lesson 端点）；同工程单飞（并发第二次调用如实拒绝）。
//
// 资产域（契约 §3）：.vit_agent/<projectUUID>/lesson/versions/{index.json,
// seq_NNNNNN/…}；append-only 永不覆盖删除；A13 键=project UUID，路径包内派生。
// 本包对会话状态零写入（S19 完成=Preference「听过」确认）。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// versions 面常量（契约 §1.2/§2/§3；FIX-S19-YUE2-SINGLE-1 起单版）。
const (
	VersionsSchemaVersion = "vit.lesson_versions.v0"
	VersionsDirName       = "versions"
	VersionsIndexFileName = "index.json"
	VersionsBitDepth      = 16 // 契约 §2.2：16-bit wav（513 同参）
	// VersionsTimbreAKind / VersionsTimbreBKind / VersionsTimbreAID 是 527 旧两版
	// 路径的音色身份常量（lessonrender 旧实现与旧索引行兼容读取仍引用；新单版
	// 生成不再使用——FIX-S19-YUE2-SINGLE-1）。
	VersionsTimbreAKind = "soft_keys_v1"
	VersionsTimbreBKind = "transcript"
	VersionsTimbreAID   = "soft_keys_v1" // 384 legD 中性旋律音色（513 先例）
	// VersionsTimbreYueKind 是 YuE2 生成音色的身份 kind（单版 timbre 披露）。
	VersionsTimbreYueKind = "yue2_generated"
	// VersionsYueProviderID 是生成路由的 provider id（genapi，不改 provider 配置）。
	VersionsYueProviderID = "yue-local"
)

// 版本资产状态闭集（契约 §4.1）。
const (
	VersionStateReady   = "ready"
	VersionStateMissing = "missing"
	VersionStateFailed  = "failed"
)

// VersionTimbre 是单版音色身份（指纹输入 + 状态披露）。
type VersionTimbre struct {
	Kind             string `json:"kind"` // soft_keys_v1 | transcript
	PresetID         string `json:"preset_id,omitempty"`
	PresetName       string `json:"preset_name,omitempty"`
	TranscriptSHA256 string `json:"transcript_sha256,omitempty"`
}

// VersionAsset 是单版就绪态（契约 §4.1 形状）。State 由引擎按写入时点+文件
// 在场性折算；NonSilent 是 NON-SILENCE 判定（ready 的必要条件，契约 §5）。
type VersionAsset struct {
	State           string        `json:"state"`
	NonSilent       bool          `json:"non_silent"`
	DurationSeconds float64       `json:"duration_seconds,omitempty"`
	SHA256          string        `json:"sha256,omitempty"`
	AudioFilePath   string        `json:"audio_file_path,omitempty"` // 回放=510 play_material 直用（契约 §4.1）
	RenderedAt      string        `json:"rendered_at,omitempty"`
	Timbre          VersionTimbre `json:"timbre"`
	Failure         string        `json:"failure,omitempty"` // state=failed 的如实披露
}

// VersionsPair 是 527 旧两版索引行的只读兼容形态（FIX-S19-YUE2-SINGLE-1 起不再
// 生成/展示；仅为读取旧工程 index.json 保留，避免旧资产让 status fail-closed）。
type VersionsPair struct {
	VersionA VersionAsset `json:"version_a"`
	VersionB VersionAsset `json:"version_b"`
}

// Ready 报告双版可听（527 旧两版语义；单版面已不用）。
func (p VersionsPair) Ready() bool {
	return p.VersionA.State == VersionStateReady && p.VersionB.State == VersionStateReady
}

// VersionsSourceFacts 是渲染源事实（答题轨实读 + 指纹；契约 §4.2 source）。
type VersionsSourceFacts struct {
	Track         string  `json:"track"`
	NoteCount     int     `json:"note_count"`
	FirstNoteBeat float64 `json:"first_note_beat,omitempty"`
	TempoBPM      float64 `json:"tempo_bpm"`
	Fingerprint   string  `json:"fingerprint"`
}

// VersionsCrosscheck 是 s18 最新已过快照的交叉核对 fact（不阻断，契约 §4.2）。
type VersionsCrosscheck struct {
	Seq       int  `json:"seq"`
	NoteCount int  `json:"note_count"`
	Match     bool `json:"match"`
}

// VersionsIndexRow 是 versions 索引行（append-only；failed seq 留档取证，
// 复用判定只认单版 ready 行——FIX-S19-YUE2-SINGLE-1）。
// Versions 是 527 旧两版行的只读兼容字段（新行写 Version、不写 Versions）。
type VersionsIndexRow struct {
	Seq         int                 `json:"seq"`
	Fingerprint string              `json:"fingerprint"`
	At          string              `json:"at"`
	Source      VersionsSourceFacts `json:"source"`
	// Version 是单版生成资产（YuE2 一条音频；失败行也留档 state=failed）。
	Version VersionAsset `json:"version"`
	// Versions 是旧两版行兼容读取（新逻辑不写、不展示、不复用）。
	Versions  *VersionsPair `json:"versions,omitempty"`
	LastError *ErrBody      `json:"last_error,omitempty"`
}

// Ready 报告该行单版 ready（文件在场性由调用方另行核）。
func (r VersionsIndexRow) Ready() bool { return r.Version.State == VersionStateReady }

// BothReady 是 527 旧两版 API 的兼容别名（等价 Ready；旧测试/旧调用面）。
func (r VersionsIndexRow) BothReady() bool { return r.Ready() }

// VersionsLastError 是 status.last_error 的形状（契约 §4.1：code/message/at）。
type VersionsLastError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	At      string `json:"at,omitempty"`
}

// VersionsIndex 是 versions 索引文档。LastError 是「最近一次生成失败」游标
// （§4.1/§10-A5：不占 seq 的失败——如 versions_source_empty——也必须跨
// status 请求可见、重进相位可见；成功 prepare 清空游标，失败历史保留在
// items 行）。additive 字段：旧索引文件缺省 nil=无游标（§11 兼容语义）。
type VersionsIndex struct {
	SchemaVersion string             `json:"schema_version"`
	ProjectUUID   string             `json:"project_uuid"`
	NextSeq       int                `json:"next_seq"`
	Items         []VersionsIndexRow `json:"items"`
	LastError     *VersionsLastError `json:"last_error,omitempty"`
}

// ---- 回执（契约 §4）----

// VersionsStatusReceipt 是 GET /agent/lesson/versions/status 回执（单版）。
type VersionsStatusReceipt struct {
	Envelope
	Exists      bool               `json:"exists"` // false=无版本资产（A13 空视图）
	Ready       bool               `json:"ready"`
	Seq         int                `json:"seq"`
	Fingerprint string             `json:"fingerprint,omitempty"`
	SourceFresh bool               `json:"source_fresh"` // false=答题轨已变需重生成（或现读不可得，保守取 false）
	Version     *VersionAsset      `json:"version,omitempty"`
	LastError   *VersionsLastError `json:"last_error,omitempty"` // 行级失败或游标（§4.1 形状）
}

// VersionsPrepareReceipt 是 POST /agent/lesson/versions/prepare 回执（单版）。
type VersionsPrepareReceipt struct {
	Envelope
	Reused             bool                `json:"reused"`
	Seq                int                 `json:"seq"`
	Fingerprint        string              `json:"fingerprint"`
	Source             VersionsSourceFacts `json:"source"`
	SnapshotCrosscheck *VersionsCrosscheck `json:"snapshot_crosscheck,omitempty"`
	Version            *VersionAsset       `json:"version,omitempty"`
}

// ---- 渲染缝（生产实现=internal/lessonrender；D5/D6 主管裁定）----

// RenderPairRequest 是一次双版渲染的输入（引擎定 seq 目录；渲染器只写目录内
// 文件，不触 index——单写者=引擎，契约 §3）。
type RenderPairRequest struct {
	Target            PresetTarget
	Notes             []SnapNote // 答题轨实读副本（渲染源取证件）
	MeterNum          int
	MeterDen          int
	TempoBPM          float64
	OutputDir         string // 已创建的 seq 目录
	SourceMIDFileName string // render_src.mid（渲染器写盘）
	TimbreB           VersionTimbre
	BitDepth          int
	PerVersionTimeout time.Duration // D2：120s/版（渲染器内部 deadline）
}

// RenderedVersion 是渲染器对单版的实测（时长为披露位；两阈值判定与 sha256
// 由渲染器给出，引擎不再复算——渲染器的 NON-SILENCE 判定阈值=513 同参）。
type RenderedVersion struct {
	NonSilent       bool    `json:"non_silent"`
	PeakAbs         float64 `json:"peak_abs,omitempty"`
	RMSAbs          float64 `json:"rms_abs,omitempty"`
	DurationSeconds float64 `json:"duration_seconds,omitempty"`
	SHA256          string  `json:"sha256,omitempty"`
	AudioFilePath   string  `json:"audio_file_path,omitempty"`
}

// RenderPairReceipt 是渲染管线回执（部分失败时也尽量带已得实测——契约 §5
// 部分成功披露语义）。
type RenderPairReceipt struct {
	VersionA      RenderedVersion `json:"version_a"`
	VersionB      RenderedVersion `json:"version_b"`
	TracksBefore  int             `json:"tracks_before"`
	TracksAfter   int             `json:"tracks_after"`
	MutesRestored bool            `json:"mutes_restored"` // D7：读前写后台账还原亲证
	ReportPath    string          `json:"report_path,omitempty"`
}

// VersionsRenderer 是 527 旧两版渲染缝（lessonrender 旧实现仍满足；引擎已不再
// 消费——FIX-S19-YUE2-SINGLE-1 起改用 SongRenderer）。
type VersionsRenderer interface {
	// VersionBTimbre 暴露版本 B 音色身份（指纹输入）；ok=false=版本 B 缝未
	// 配置（转写文件缺失/不可解析）→ 引擎以 seam_not_configured 如实披露。
	VersionBTimbre() (VersionTimbre, bool)
	// RenderPair 执行 §2.2 管线（瞬态渲染轨 + 读前写后台账 + 逐版 NON-SILENCE
	// 判定）。返回 error 为 *Error（本包闭集错误码透传，引擎不换码）。
	RenderPair(ctx context.Context, req RenderPairRequest) (RenderPairReceipt, error)
}

// SongRenderRequest 是 S19 单版生成（YuE2）的输入（FIX-S19-YUE2-SINGLE-1）：
// 引擎已从答题三/S18 窗口读出 notes（学员八小节），渲染器只负责 score→ABC→
// gen.generate→一条音频落到 OutputDir（不触 index；单写者=引擎）。
type SongRenderRequest struct {
	Target    PresetTarget
	Notes     []SnapNote
	MeterNum  int
	MeterDen  int
	TempoBPM  float64
	OutputDir string // 已创建的 seq 目录
	BitDepth  int
}

// SongRenderer 是 S19 单版生成缝（生产=lessonrender.YueRenderer；零栈测试注入 fake）。
// Identity 是路由身份（指纹输入 + status timbre 披露；变化=需重新生成）。
// GenerateSong 返回一条音频的实测（sha256/时长/NON-SILENCE）；失败必须带本包
// Error 闭集码（yue_* / versions_*），不伪造第二条。
type SongRenderer interface {
	Identity() VersionTimbre
	GenerateSong(ctx context.Context, req SongRenderRequest) (RenderedVersion, error)
}

// ---- 指纹（契约 §1.3）----

// versionsFingerprintInput 是指纹的 canonical 输入（notes 排序后编 JSON 取
// sha256；generator 携带生成路由身份——YuE2 单版：provider/模型/音色身份变化
// 自然重新生成）。
type versionsFingerprintInput struct {
	LessonID    string        `json:"lesson_id"`
	ProjectUUID string        `json:"project_uuid"`
	Notes       []SnapNote    `json:"notes"`
	MeterNum    int           `json:"meter_num"`
	MeterDen    int           `json:"meter_den"`
	TempoBPM    float64       `json:"tempo_bpm"`
	Generator   VersionTimbre `json:"generator"`
	BitDepth    int           `json:"bit_depth"`
}

func versionsFingerprint(in versionsFingerprintInput) (string, error) {
	notes := append([]SnapNote(nil), in.Notes...)
	sort.Slice(notes, func(i, j int) bool {
		if notes[i].Start != notes[j].Start {
			return notes[i].Start < notes[j].Start
		}
		return notes[i].Pitch < notes[j].Pitch
	})
	in.Notes = notes
	payload, err := json.Marshal(in)
	if err != nil {
		return "", fmt.Errorf("versions fingerprint marshal: %w", err)
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]), nil
}

// ---- 索引库（契约 §3；快照库同款纪律：append-only、原子写、fail-closed）----

// VersionsRoot 返回 versions 资产目录（agentRoot = .vit_agent/<projectUUID>）。
func VersionsRoot(agentRoot string) string {
	return filepath.Join(agentRoot, LessonDirName, VersionsDirName)
}

// VersionsStore 是一个工程的 versions 索引库句柄（惰性：首写才建目录）。
type VersionsStore struct {
	root        string
	projectUUID string
}

// NewVersionsStore 构造句柄。
func NewVersionsStore(agentRoot, projectUUID string) *VersionsStore {
	return &VersionsStore{root: VersionsRoot(agentRoot), projectUUID: projectUUID}
}

// SeqDirName 是 seq 子目录名（seq_NNNNNN）。
func seqDirName(seq int) string { return fmt.Sprintf("seq_%06d", seq) }

// SeqDir 返回 seq 子目录绝对路径（第 N 次渲染的全部资产）。
func (s *VersionsStore) SeqDir(seq int) string { return filepath.Join(s.root, seqDirName(seq)) }

func (s *VersionsStore) indexPath() string { return filepath.Join(s.root, VersionsIndexFileName) }

// loadIndex 读索引；缺失=空库（不建目录，A13 惰性）；schema/绑定 fail-closed
// （快照库同款）；next_seq<1 拒绝（防 seq 复用）。
func (s *VersionsStore) loadIndex() (*VersionsIndex, error) {
	empty := &VersionsIndex{SchemaVersion: VersionsSchemaVersion, ProjectUUID: s.projectUUID, NextSeq: 1, Items: []VersionsIndexRow{}}
	data, err := os.ReadFile(s.indexPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return empty, nil
		}
		return nil, fmt.Errorf("lessonrun: versions index read: %w", err)
	}
	var idx VersionsIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("lessonrun: versions index unmarshal: %w", err)
	}
	if idx.SchemaVersion != VersionsSchemaVersion {
		return nil, &Error{Code: ErrCodeSchemaUnsupported, Message: fmt.Sprintf("versions index schema_version %q != %q", idx.SchemaVersion, VersionsSchemaVersion)}
	}
	if idx.ProjectUUID != s.projectUUID {
		return nil, fmt.Errorf("%w: versions index %q != store %q", ErrProjectMismatch, idx.ProjectUUID, s.projectUUID)
	}
	if idx.Items == nil {
		idx.Items = []VersionsIndexRow{}
	}
	if idx.NextSeq < 1 {
		return nil, errf(ErrCodeInvalidInput, "versions index next_seq=%d invalid (防 seq 复用，fail-closed)", idx.NextSeq)
	}
	return &idx, nil
}

// Latest 返回最新 seq 行（append-only 尾行；空库 ok=false）。
func (s *VersionsStore) Latest() (VersionsIndexRow, bool, error) {
	idx, err := s.loadIndex()
	if err != nil {
		return VersionsIndexRow{}, false, err
	}
	if len(idx.Items) == 0 {
		return VersionsIndexRow{}, false, nil
	}
	return idx.Items[len(idx.Items)-1], true, nil
}

// AllocSeq 分配下一个 seq 并创建其目录（渲染器只往里写文件）。
func (s *VersionsStore) AllocSeq() (int, string, error) {
	idx, err := s.loadIndex()
	if err != nil {
		return 0, "", err
	}
	dir := s.SeqDir(idx.NextSeq)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, "", fmt.Errorf("lessonrun: versions seq dir: %w", err)
	}
	return idx.NextSeq, dir, nil
}

// AppendRow 原子追加一行（ready 或 failed 均记录——取证留档；永不覆盖删除）。
func (s *VersionsStore) AppendRow(row VersionsIndexRow) error {
	idx, err := s.loadIndex()
	if err != nil {
		return err
	}
	if row.Seq != idx.NextSeq {
		return errf(ErrCodeInvalidInput, "versions append seq %d != next_seq %d (fail-closed)", row.Seq, idx.NextSeq)
	}
	idx.Items = append(idx.Items, row)
	idx.NextSeq++
	return s.writeIndex(idx)
}

// RecordFailure 更新索引顶层的「最近一次生成失败」游标（§4.1 status
// last_error 的跨请求载体；不占 seq、不改 items——append-only 纪律不动）。
// 仅 §5 四个失败类入游标（versionsFailureCode 守卫在引擎侧）；成功 prepare
// 清空游标。
func (s *VersionsStore) RecordFailure(code, message, at string) error {
	idx, err := s.loadIndex()
	if err != nil {
		return err
	}
	idx.LastError = &VersionsLastError{Code: code, Message: message, At: at}
	return s.writeIndex(idx)
}

// ClearLastError 清空失败游标（prepare 成功后调用——ready 态下「上次生成
// 失败」是陈旧披露；失败历史仍在 items 行内）。
func (s *VersionsStore) ClearLastError() error {
	idx, err := s.loadIndex()
	if err != nil {
		return err
	}
	idx.LastError = nil
	return s.writeIndex(idx)
}

// FailureCursor 读失败游标（无则 nil）。
func (s *VersionsStore) FailureCursor() (*VersionsLastError, error) {
	idx, err := s.loadIndex()
	if err != nil {
		return nil, err
	}
	return idx.LastError, nil
}

// writeIndex 是索引原子写尾段（AppendRow/RecordFailure/ClearLastError 共用）。
func (s *VersionsStore) writeIndex(idx *VersionsIndex) error {
	idx.SchemaVersion = VersionsSchemaVersion
	idx.ProjectUUID = s.projectUUID
	if idx.Items == nil {
		idx.Items = []VersionsIndexRow{}
	}
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return fmt.Errorf("lessonrun: versions index marshal: %w", err)
	}
	if err := writeFileAtomic(s.indexPath(), append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("lessonrun: versions index write: %w", err)
	}
	return nil
}

// verifyReuse 核对复用条件（单版：wav 在场 + sha256 与索引行一致）。任一不满足=
// 不可复用（返回 false 与原因）。
func (s *VersionsStore) verifyReuse(row VersionsIndexRow) (bool, string) {
	asset := row.Version
	if asset.State != VersionStateReady {
		return false, "latest seq not ready"
	}
	if asset.SHA256 == "" || asset.AudioFilePath == "" {
		return false, "asset missing hash or path"
	}
	st, err := os.Stat(asset.AudioFilePath)
	if err != nil || st.Size() <= 44 {
		return false, "wav file missing or truncated: " + asset.AudioFilePath
	}
	data, err := os.ReadFile(asset.AudioFilePath)
	if err != nil {
		return false, "wav read failed: " + asset.AudioFilePath
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != asset.SHA256 {
		return false, "wav sha256 mismatch: " + asset.AudioFilePath
	}
	return true, ""
}

// ---- 引擎方法（守卫/Status/Prepare）----

// versionsGuard：prepare 要求 active 步=s19_versions 且 phase=versions
// （RecordPreference 同口径 fail-closed；brief 相位未点「继续」不可渲）。
// FIX-S19-YUE2-SERVICING-1：错误消息给学生可操作文案，不只内部码。
func versionsGuard(st *SessionState) error {
	idx := st.currentStepIndex()
	if idx < 0 {
		return errf(ErrCodeLessonComplete,
			"课已全部完成，S19 生成已不可用；如需重做 s19 请先按 redo 重开该步（当前没有进行中的步骤）")
	}
	s := &st.Steps[idx]
	if s.Kind != KindFinalVersions || s.Phase != PhaseVersions {
		return errf(ErrCodeNotActiveStep,
			"S19 生成需要当前处于「成曲生成」步的生成相（现在是 %s/%s）：请先进入 s19 并点「继续」到生成/听过相，再点「生成」",
			s.Kind, s.Phase)
	}
	return nil
}

// finalSourceStep 定位成曲源步骤配置（roster 内 KindPractice3Reference=答题三
// 八小节；契约 §2.1 源=答题轨窗口实读）。
func (c *CourseConfig) finalSourceStep() (StepConfig, bool) {
	for i := range c.Steps {
		if c.Steps[i].Kind == KindPractice3Reference {
			return c.Steps[i], true
		}
	}
	return StepConfig{}, false
}

// versionsSource 读取渲染源（答题轨窗口实读 + 速度 + 指纹）。 seams 缺失=
// seam_not_configured（E4 同口径）；空窗口=versions_source_empty；速度不可得=
// versions_render_failed（拍→秒换算依据必须真实，522 纪律）。
func (e *Engine) versionsSource(t PresetTarget) (cs StepConfig, notes []SnapNote, bpm float64, fingerprint string, err error) {
	if e.notes == nil {
		return StepConfig{}, nil, 0, "", &Error{Code: ErrCodeSeamNotConfigured, Message: "track notes reader not configured (答题轨权威读缝未注入——D6 装配未接线)"}
	}
	if e.tempo == nil {
		return StepConfig{}, nil, 0, "", errf(ErrCodeVersionsRenderFailed, "tempo reader not configured (拍→秒换算依据必须真实——TempoReader 缝未注入)")
	}
	if e.versions == nil {
		return StepConfig{}, nil, 0, "", &Error{Code: ErrCodeSeamNotConfigured, Message: "versions renderer not configured (成曲渲染缝未注入——装配未完成)"}
	}
	src, ok := e.cfg.finalSourceStep()
	if !ok {
		return StepConfig{}, nil, 0, "", errf(ErrCodeBankIntegrity, "no practice3_reference step in roster (成曲源步骤缺失)")
	}
	notes, err = e.notes.AnswerTrackNotes(t, src.AnswerTrack, src.JudgeWindow)
	if err != nil {
		return StepConfig{}, nil, 0, "", errf(ErrCodeInvalidInput, "answer track notes read failed: %v", err)
	}
	if len(notes) == 0 {
		// FIX-S19-YUE2-SERVICING-1：可操作文案（源空=学员还没写完 s18 八小节）。
		return StepConfig{}, nil, 0, "", &Error{Code: ErrCodeVersionsSourceEmpty, Message: fmt.Sprintf(
			"答题三还没有可生成的八小节，先完成 s18 写作（答题轨 %s 窗口 %v 内 0 个音符）；写完 s18 再回 s19 点「生成」",
			src.AnswerTrack, src.JudgeWindow)}
	}
	bpm, ok = e.tempo.ProjectTempoBPM(t)
	if !ok || bpm <= 0 {
		return StepConfig{}, nil, 0, "", errf(ErrCodeVersionsRenderFailed, "project tempo unavailable (ok=%v bpm=%v)——生成时长依据缺失，fail-closed", ok, bpm)
	}
	generator := e.versions.Identity()
	fp, err := versionsFingerprint(versionsFingerprintInput{
		LessonID:    e.cfg.LessonID,
		ProjectUUID: t.ProjectUUID,
		Notes:       notes,
		MeterNum:    src.MeterNum,
		MeterDen:    src.MeterDen,
		TempoBPM:    bpm,
		Generator:   generator,
		BitDepth:    VersionsBitDepth,
	})
	if err != nil {
		return StepConfig{}, nil, 0, "", errf(ErrCodeInvalidInput, "%v", err)
	}
	return src, notes, bpm, fp, nil
}

// VersionsStatus 处理 versions/status（只读；A13 空视图；不做 s19 相位守卫
// ——回顾/重进语境同样可读）。ready 定义见 VersionsPair.Ready；文件缺失在
// status 面降级 missing（复用判定才做哈希亲证）。
func (e *Engine) VersionsStatus(projectPath, projectUUID string) (*VersionsStatusReceipt, error) {
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		return nil, err
	}
	receipt := &VersionsStatusReceipt{Envelope: Envelope{OK: true}}
	store := NewVersionsStore(root, projectUUID)
	latest, found, err := store.Latest()
	if err != nil {
		return nil, err
	}
	if !found {
		// 无 seq 行≠无失败：A13 空视图也要带出「最近一次生成失败」游标
		// （versions_source_empty 不产生资产——§10-A5/520 §9 场景 8 呈现依赖）。
		receipt.SourceFresh = false
		if cursor, cursorErr := store.FailureCursor(); cursorErr == nil {
			receipt.LastError = cursor
		}
		return receipt, nil
	}
	receipt.Exists = true
	receipt.Seq = latest.Seq
	receipt.Fingerprint = latest.Fingerprint
	// 单版资产（FIX-S19-YUE2-SINGLE-1）：旧两版行没有 version 字段（零值=missing，
	// 不把旧 A/B 冒充成 YuE2 生成版）；文件在场性轻量核（hash 只在 prepare 复用时亲证）。
	if latest.Version.State != "" || latest.Version.AudioFilePath != "" {
		asset := settleAssetState(latest.Version)
		receipt.Version = &asset
		receipt.Ready = asset.State == VersionStateReady
	}
	// last_error 取数口径：最新行失败（render 类，带行时间戳）优先；否则回
	// 退索引顶层游标（source_empty 等无 seq 失败）。成功后游标已清——ready
	// 态不再报陈旧失败（§5 不假装，也不报旧账）。
	if latest.LastError != nil {
		receipt.LastError = &VersionsLastError{Code: latest.LastError.Code, Message: latest.LastError.Message, At: latest.At}
	} else if cursor, cursorErr := store.FailureCursor(); cursorErr == nil {
		receipt.LastError = cursor
	}
	// 现读指纹 vs 最新 seq 指纹（失败=保守 false；生成中面板 busy 不轮询，
	// 该分支主要是 redo 改答题轨后的「需重新生成」披露）。
	if _, _, _, fp, err := e.versionsSource(PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}); err == nil {
		receipt.SourceFresh = fp == latest.Fingerprint && receipt.Ready
	}
	return receipt, nil
}

// settleAssetState 按文件在场性折算状态（ready 行文件丢失=missing 如实披露；
// failed 行保持 failed 不复活）。
func settleAssetState(asset VersionAsset) VersionAsset {
	if asset.State == VersionStateFailed {
		return asset
	}
	if asset.AudioFilePath == "" {
		asset.State = VersionStateMissing
		return asset
	}
	st, err := os.Stat(asset.AudioFilePath)
	if err != nil || st.Size() <= 44 {
		asset.State = VersionStateMissing
	}
	return asset
}

// VersionsPrepare 处理 versions/prepare（契约 §1.1 显式触发、§1.2 同步硬超时、
// §1.3 指纹幂等复用、§4.2 守卫+锁外渲染、§5 失败诚实）。
func (e *Engine) VersionsPrepare(ctx context.Context, projectPath, projectUUID string) (*VersionsPrepareReceipt, error) {
	// phase 1（持锁）：守卫 + 单飞占位。
	e.mu.Lock()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		e.mu.Unlock()
		return nil, err
	}
	st, err := e.loadSession(root, projectUUID)
	if err != nil {
		e.mu.Unlock()
		return nil, err
	}
	if err := versionsGuard(st); err != nil {
		e.mu.Unlock()
		return nil, err
	}
	if e.notes == nil || e.versions == nil || e.tempo == nil {
		e.mu.Unlock()
		return nil, &Error{Code: ErrCodeSeamNotConfigured, Message: "versions seams not configured (读缝/生成缝/速度缝未接线——装配未完成)"}
	}
	if e.versionsBusy == nil {
		e.versionsBusy = map[string]bool{}
	}
	busyKey := strings.ToLower(strings.TrimSpace(projectUUID))
	if e.versionsBusy[busyKey] {
		e.mu.Unlock()
		return nil, errf(ErrCodeInvalidInput, "versions prepare already in progress for project %s (单飞守卫；可用 versions/cancel 取消在飞生成)", projectUUID)
	}
	// FIX-S19-YUE2-SINGLE-1：单飞 + 取消登记（cancel 端点按 project 取消在飞生成）。
	runCtx, cancel := context.WithCancel(ctx)
	if e.versionsCancel == nil {
		e.versionsCancel = map[string]context.CancelFunc{}
	}
	e.versionsCancel[busyKey] = cancel
	e.versionsBusy[busyKey] = true
	e.mu.Unlock()
	defer func() {
		cancel()
		e.mu.Lock()
		delete(e.versionsBusy, busyKey)
		delete(e.versionsCancel, busyKey)
		e.mu.Unlock()
	}()

	// phase 2（锁外）：源读取 + 指纹 + 复用判定。
	target := PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}
	store := NewVersionsStore(root, projectUUID)
	src, notes, bpm, fp, srcErr := e.versionsSource(target)
	if srcErr != nil {
		// 一切 §5 失败类统一落「最近一次生成失败」游标（§10-A5：不占 seq 的
		// source_empty 也要跨 status 请求可见）；错误码透传不变。
		e.recordVersionsFailure(store, srcErr)
		return nil, srcErr
	}
	receipt := &VersionsPrepareReceipt{Envelope: Envelope{OK: true}, Fingerprint: fp}
	receipt.Source = VersionsSourceFacts{
		Track: src.AnswerTrack, NoteCount: len(notes), TempoBPM: bpm, Fingerprint: fp,
	}
	for _, n := range notes {
		receipt.Source.FirstNoteBeat = n.Start
		break
	}
	receipt.SnapshotCrosscheck = e.versionsCrosscheck(root, projectUUID, src.StepID, len(notes))

	if latest, found, err := store.Latest(); err == nil && found && latest.Fingerprint == fp && latest.Ready() {
		if ok, _ := store.verifyReuse(latest); ok {
			receipt.Reused = true
			receipt.Seq = latest.Seq
			asset := latest.Version
			receipt.Version = &asset
			// 复用成功同样清游标（陈旧失败账不得伴随 ready 态）。
			_ = store.ClearLastError()
			return receipt, nil
		}
	} else if err != nil {
		return nil, err
	}

	// phase 3（锁外）：YuE2 生成一条音频（同步；长时延由 provider/客户端预算承载，
	// 取消经 runCtx——cancel 端点或请求断连）。
	seq, dir, err := store.AllocSeq()
	if err != nil {
		return nil, errf(ErrCodeSaveFailed, "versions seq alloc: %v", err)
	}
	renderReq := SongRenderRequest{
		Target:    target,
		Notes:     append([]SnapNote(nil), notes...),
		MeterNum:  src.MeterNum,
		MeterDen:  src.MeterDen,
		TempoBPM:  bpm,
		OutputDir: dir,
		BitDepth:  VersionsBitDepth,
	}
	generator := e.versions.Identity()
	rendered, renderErr := e.versions.GenerateSong(runCtx, renderReq)
	// 取消/超时的诚实面：生成器返回裸 context 错误（fake/透传）时换成本包闭集码。
	if renderErr != nil && (errors.Is(renderErr, context.Canceled) || errors.Is(renderErr, context.DeadlineExceeded)) {
		if errors.Is(renderErr, context.DeadlineExceeded) || errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			renderErr = errf(ErrCodeYueTimeout, "S19 生成超时（上下文预算耗尽）: %v", renderErr)
		} else {
			renderErr = errf(ErrCodeVersionsCancelled, "S19 生成已取消（未产出音频）")
		}
	} else if renderErr == nil && runCtx.Err() != nil && rendered.AudioFilePath == "" {
		renderErr = errf(ErrCodeVersionsCancelled, "S19 生成已取消（%v）", runCtx.Err())
	}
	row := e.versionsRowFrom(seq, fp, receipt.Source, generator, rendered, renderErr)
	if err := store.AppendRow(row); err != nil {
		return nil, errf(ErrCodeSaveFailed, "versions index append: %v", err)
	}
	if renderErr != nil {
		e.recordVersionsFailure(store, renderErr) // failed 行已留档；游标同步（§10-A5）
		return nil, renderErr                     // 闭集错误码透传（契约 §5）
	}
	// 引擎侧 ready 执法：NON-SILENCE 是 ready 必要条件（SILENT wav 不计入
	// ready——「不假装可听」）。渲染器回执静音=versions_render_failed 如实报。
	if !row.Ready() {
		err := errf(ErrCodeVersionsRenderFailed, "generated version not audible (state=%s non_silent=%v)——不假装可听",
			row.Version.State, row.Version.NonSilent)
		e.recordVersionsFailure(store, err)
		return nil, err
	}
	_ = store.ClearLastError() // 成功清游标（ready 态不报旧账；失败历史在 items）
	receipt.Seq = seq
	asset := row.Version
	receipt.Version = &asset
	return receipt, nil
}

// VersionsCancel 取消某工程在飞的 S19 生成（FIX-S19-YUE2-SINGLE-1；幂等）。
// 返回 true=确实取消了在飞生成（在飞 prepare 将以 versions_cancelled 失败）；
// false=当前没有在生成。
func (e *Engine) VersionsCancel(projectPath, projectUUID string) (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.versionsCancel == nil {
		return false, nil
	}
	cancel, ok := e.versionsCancel[strings.ToLower(strings.TrimSpace(projectUUID))]
	if !ok || cancel == nil {
		return false, nil
	}
	cancel()
	return true, nil
}

// VersionsPerVersionTimeout 是 527 旧两版 D2 冻结值（120s/版；旧 lessonrender 测试
// 仍引用）。YuE2 单版不再用该值——时延由 provider 配置与客户端预算承载。
const VersionsPerVersionTimeout = 120 * time.Second

// versionsCrosscheck 取 s18 最新快照做 note_count 交叉核对（fact，不阻断）。
func (e *Engine) versionsCrosscheck(root, projectUUID, sourceStepID string, noteCount int) *VersionsCrosscheck {
	rows, err := NewSnapshotStore(root, projectUUID).List(sourceStepID)
	if err != nil || len(rows) == 0 {
		return nil
	}
	last := rows[len(rows)-1]
	return &VersionsCrosscheck{Seq: last.Seq, NoteCount: last.NoteCount, Match: last.NoteCount == noteCount}
}

// versionsRowFrom 把单版生成回执折算成索引行（ready/failed 均留档）。
func (e *Engine) versionsRowFrom(seq int, fp string, source VersionsSourceFacts, generator VersionTimbre, rendered RenderedVersion, renderErr error) VersionsIndexRow {
	row := VersionsIndexRow{
		Seq: seq, Fingerprint: fp, At: e.at(), Source: source,
		Version: versionAssetFrom(generator, rendered),
	}
	if renderErr != nil {
		var le *Error
		if errors.As(renderErr, &le) {
			row.LastError = &ErrBody{Code: le.Code, Message: le.Message}
		} else {
			row.LastError = &ErrBody{Code: ErrCodeVersionsRenderFailed, Message: renderErr.Error()}
		}
		// 失败相的资产如实降级 failed（渲染器只回执成功相的实测）。
		if row.Version.State != VersionStateReady {
			row.Version.State = VersionStateFailed
			if row.Version.Failure == "" {
				row.Version.Failure = row.LastError.Message
			}
		}
	}
	return row
}

// versionAssetFrom 把生成器实测折算成单版资产（NON-SILENCE=ready 必要条件）。
func versionAssetFrom(timbre VersionTimbre, rv RenderedVersion) VersionAsset {
	asset := VersionAsset{Timbre: timbre, NonSilent: rv.NonSilent, DurationSeconds: rv.DurationSeconds, SHA256: rv.SHA256, AudioFilePath: rv.AudioFilePath}
	switch {
	case rv.AudioFilePath == "" || rv.SHA256 == "":
		asset.State = VersionStateFailed
		asset.Failure = "generated audio missing"
	case !rv.NonSilent:
		asset.State = VersionStateFailed
		asset.Failure = "generated audio SILENT (peak/RMS below non-silence threshold)"
	default:
		asset.State = VersionStateReady
	}
	return asset
}

// versionsFailureCode 判定是否入「最近一次生成失败」游标：527 旧四类 + YuE2
// 单版生成失败类（FIX-S19-YUE2-SINGLE-1：yue_* / versions_cancelled）。
// 调用类错误（not_active_step/no_session/invalid_input）不是生成失败；装配
// 态（seam_not_configured）是持久配置态——两者不入游标（prepare 错误面已
// 如实，游标语义保持「上次生成失败」）。
func versionsFailureCode(code string) bool {
	switch code {
	case ErrCodeVersionsSourceEmpty, ErrCodeVersionsRenderFailed, ErrCodeVersionsRenderTimeout, ErrCodeVersionsTeardownIncomplete,
		ErrCodeVersionsCancelled, ErrCodeYueEngineUnavailable, ErrCodeYueTimeout, ErrCodeYueGenerationFailed, ErrCodeYueParseError:
		return true
	}
	return false
}

// recordVersionsFailure 把 §5 失败类写入索引顶层游标（游标写失败不掩盖原
// 错误——原错误已沿返回路径如实上报）。
func (e *Engine) recordVersionsFailure(store *VersionsStore, err error) {
	var le *Error
	if errors.As(err, &le) && versionsFailureCode(le.Code) {
		_ = store.RecordFailure(le.Code, le.Message, e.at())
	}
}
