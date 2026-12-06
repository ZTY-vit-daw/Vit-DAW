package legamedesign

// W01-B 编译器：设计源 vit.legame_design.v0 → 运行时乐局卡 vit.level_card.v0
// + compile manifest（契约 §6.2 映射表 T-1..T-21；§6.3 装配绑定；§6.4 缺项
// 诊断/缺省注入；§6.5 缓存键与 fail-closed 失效）。
//
// 硬约束（卡面 G0-LEGAME-COMPILE-1）：
//   - 编译入口必须先调 ValidateCompileReadiness(d, overrides)（R5 fail-closed 落点）；
//     源校验允许设计期 tempo/budget 显式 null，无覆盖参数时 R5=3E，给覆盖=0E。
//   - R5 之外歧义/缺项一律聚合 E/W/I 返回，禁止静默纠正；产物最终必须通过现行
//     edu.ParseLevelCard（=ValidateLevelCard）终检，不得绕过/复制/弱化该门。
//   - 单向依赖 compile→edu：本包 import edu，edu 不 import 本包。
//   - 表接口：T-14 判定面登记表（JudgementRegistry）/ T-17 CAP-BRIDGE 闭包表
//     （CapabilityBridge）本卡给出表结构与 first-course 登记条目；运行期接线归 W01-C。
//
// 编译期规则号（契约 §6 未给编译规则号，W01-B 落定；§5.2 规则号继续复用）：
//   E-MAP   §6.2 映射无法产出合法卡（T-4 混写/T-11 推导歧义/终检失败/SMF 无法产出
//           判定参照/写边界为空等）
//   E-FLOW  T-16 节点无可编译完成条件（节点不可运行）
//   W-MAP   §6.2/§6.4 缺项模板/默认注入/拆分降级（T-3/T-15/T-18/R6 落点）
// 其余沿用 W-CHK（T-14 判定面降级）、W-MAT（材料准入排除）、E-CAP/E-REF/E-MAT/
// E-REQ（T-12/T-13/T-17 与源校验）、I-NOTE（设计层字段不进卡）。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"vit-daw-agent/internal/edu"
)

// 编译期版本常量（进入缓存四元组；映射表/模板变更须同步 bump）。
const (
	// CompilerVersion 是编译器版本号（缓存键四元组之一，§6.5）。
	// S2/605：新增侧车 vit.legame_audition_plan.v0 与 audio/answer_track 编译分叉 → bump v1
	// （旧缓存无侧车，凭版本键失效重编译）。
	CompilerVersion = "legamedesign-compile.v1"
	// ManifestSchemaVersion 是 compile manifest 的 schema 版本（S2/605 增侧车文件/哈希字段）。
	ManifestSchemaVersion = "vit.legame_compile_manifest.v1"
	// MappingTableVersion 是映射表版本（T-1..T-21 + R3/R4/R5/R6 落点 + S2 侧车/准入分叉）。
	MappingTableVersion = "vit.legame_design.v0.mapping.v1"
	// AuditionPlanSchemaVersion 是试听/装配侧车 schema 版本（S2/605；JSON，随编译卡目录）。
	AuditionPlanSchemaVersion = "vit.legame_audition_plan.v0"
	// CardSchemaVersion 是编译目标卡 schema 版本（=edu 现行校验门版本）。
	CardSchemaVersion = edu.LevelCardSchemaVersion
)

// 编译期规则号（见包注释）。
const (
	RuleMapping = "E-MAP"
	RuleFlow    = "E-FLOW"
	RuleDefault = "W-MAP"
)

// defaultCatalogRel 是工程包内材料目录的默认相对路径（TEXTBOOK-ALIGNMENT §3）。
const defaultCatalogRel = "assets/catalog.yaml"

// CompileInput 是编译一次设计源所需的全部装配上下文（零隐式全局态）。
type CompileInput struct {
	// DesignPath 是设计源 YAML 路径（必填；材料相对路径基准=所在目录=工程包根）。
	DesignPath string
	// PackageRoot 是工程包根（空=设计源所在目录）；materials[].file 与 catalog
	// 均相对此根解析（§6.3 第 2 条）。
	PackageRoot string
	// CatalogPath 是 catalog 相对包根路径（空=assets/catalog.yaml）。
	CatalogPath string
	// OutputDir 是编译产物目录（RefreshCompiled/WriteCompiled 使用）。
	OutputDir string
	// Overrides 是 R5 显式覆盖参数（tempo/budget；nil=未提供）。
	Overrides CompileOverrides
	// Judgements 是 T-14 判定面登记表（零值=无登记，全部降级 W-CHK/E-FLOW）。
	Judgements JudgementRegistry
	// Capabilities 是 T-17 CAP-BRIDGE 闭包表（零值=无登记，required 全部 E-CAP）。
	Capabilities CapabilityBridge
	// CompilerVersion 覆盖编译器版本（空=CompilerVersion 常量；测试/灰度用）。
	CompilerVersion string
}

func (in CompileInput) packageRoot() string {
	if strings.TrimSpace(in.PackageRoot) != "" {
		return in.PackageRoot
	}
	return filepath.Dir(in.DesignPath)
}

func (in CompileInput) catalogRel() string {
	if strings.TrimSpace(in.CatalogPath) != "" {
		return in.CatalogPath
	}
	return defaultCatalogRel
}

func (in CompileInput) compilerVersion() string {
	if strings.TrimSpace(in.CompilerVersion) != "" {
		return in.CompilerVersion
	}
	return CompilerVersion
}

// CompileResult 是一次成功编译的产物（零写入；写盘走 WriteCompiled）。
type CompileResult struct {
	Design   *Design
	CardYAML []byte
	Manifest *CompileManifest

	// AuditionPlan/AuditionPlanJSON 是 S2/605 侧车（试听/装配；JSON 字节确定性）。
	AuditionPlan     *AuditionPlan
	AuditionPlanJSON []byte

	// admitted 保存已准入材料的文件字节（WriteCompiled 复制进包资产区）。
	admitted []admittedMaterial
}

// LevelCard 用现行校验门解析编译产物（供调用方读取卡结构）。
func (res *CompileResult) LevelCard() (*edu.LevelCard, error) {
	if res == nil {
		return nil, fmt.Errorf("legamedesign: nil compile result")
	}
	return edu.ParseLevelCard(res.CardYAML)
}

// absorb 把另一份报告的诊断并入本报告（编译诊断=源校验+R5+映射的聚合）。
func (r *Report) absorb(other *Report) {
	if other == nil {
		return
	}
	r.diags = append(r.diags, other.diags...)
}

// Compile 执行 design→level_card 编译（零写入；E 级存在时返回 nil result）。
//
// 顺序：设计源解析+校验（复用 W01-A 门）→ R5 编译就绪（强制）→ 材料准入/
// MAT-FILE → T-1..T-21 映射 → yaml 序列化 → 现行 ValidateLevelCard 终检。
func Compile(input CompileInput) (*CompileResult, *Report) {
	r := newReport()
	if strings.TrimSpace(input.DesignPath) == "" {
		r.errorf(RuleMapping, "", "CompileInput.DesignPath 为空（须提供设计源路径）")
		return nil, r
	}
	pkgRoot := input.packageRoot()

	designData, err := os.ReadFile(input.DesignPath)
	if err != nil {
		r.errorf(RuleMapping, "design", "读取设计源失败: %v", err)
		return nil, r
	}

	// 1) 源解析+语义校验（W01-A 门；未知字段/枚举/引用/必填段 fail-closed）。
	d, srcReport := ParseWithOptions(designData, Options{})
	r.absorb(srcReport)
	if srcReport.HasErrors() {
		return nil, r
	}

	// 2) R5 编译就绪（硬约束：编译入口必须调用；无覆盖参数时 tempo+2 budget=3E）。
	r.absorb(ValidateCompileReadiness(d, input.Overrides))
	if r.HasErrors() {
		return nil, r
	}

	// 3) 材料准入：catalog 状态 + 可播放类 + file 非空（T-13；未准入→W-MAT 待备料清单）。
	catalog, catalogErr := loadMaterialCatalog(pkgRoot, input.catalogRel())
	if catalogErr != nil {
		r.errorf(RuleMapping, input.catalogRel(), "catalog 读取/解析失败（装配输入非法，fail-closed）: %v", catalogErr)
		return nil, r
	}
	plan := planMaterialAdmission(d, catalog)
	for _, ex := range plan.excluded {
		// file:null 材料已由源校验出 W-MAT（登记未备料），此处只补偿"有文件但未进卡"项。
		if ex.material.File == nil {
			continue
		}
		r.warnf(RuleMatWarn, fmt.Sprintf("materials[%d].file", ex.index), "未进卡资产（待备料清单，§4.5/T-13）：%s", ex.reason)
	}

	// 4) MAT-FILE 收口：读准入文件、sha256、SMF→notes 表（判定参照输入）。
	//    S2/605：audio 材料只做文件存在+扩展名+sha256 准入（不解析 SMF、不做音频解码），
	//    audio_clip 资产只进侧车、不进卡 assets（卡 v0 本体不动）。
	admitted := make([]admittedMaterial, 0, len(plan.admitted))
	for _, ap := range plan.admitted {
		abs := filepath.Join(pkgRoot, filepath.FromSlash(ap.fileRel))
		data, readErr := os.ReadFile(abs)
		if readErr != nil {
			r.errorf(RuleMat, fmt.Sprintf("materials[%d].file", ap.index), "MAT-FILE：材料文件缺失/不可读（%s，§4.4/§6.3）: %v", ap.fileRel, readErr)
			continue
		}
		if ap.material.Kind == "audio" {
			admitted = append(admitted, admittedMaterial{
				index:    ap.index,
				material: ap.material,
				catalog:  ap.catalog,
				fileRel:  ap.fileRel,
				sha256:   sha256Hex(data),
				data:     data,
			})
			r.infof(RuleNote, fmt.Sprintf("materials[%d].file", ap.index), "audio 材料准入=文件存在+扩展名+sha256（不解析 SMF/不做音频解码；audio_clip 只进侧车，听核待运行期，604 §7-5）")
			continue
		}
		notes, midiErr := parseSMFNotes(data)
		if midiErr != nil {
			r.errorf(RuleMapping, fmt.Sprintf("materials[%d].file", ap.index), "SMF 解析失败，无法产出卡 notes 判定参照（T-13）: %v", midiErr)
			continue
		}
		if len(notes) == 0 {
			r.errorf(RuleMapping, fmt.Sprintf("materials[%d].file", ap.index), "SMF 无可解析音符，notes 表为空（卡 v0 notes_ref 表不得为空，T-13）")
			continue
		}
		admitted = append(admitted, admittedMaterial{
			index:    ap.index,
			material: ap.material,
			catalog:  ap.catalog,
			fileRel:  ap.fileRel,
			sha256:   sha256Hex(data),
			data:     data,
			notes:    notes,
		})
		if sc := strings.TrimSpace(ap.catalog.SoundCheck); sc != "" && sc != "performed" {
			r.infof(RuleNote, fmt.Sprintf("materials[%d].file", ap.index), "准入资产 catalog.sound_check=%q（判定面=符号数据；音频听核待运行期，不冒充已完成，§4.4 第 4 条）", sc)
		}
	}
	if r.HasErrors() {
		return nil, r
	}

	// 5) T-1..T-21 映射（产出卡结构；E/W/I 聚合到同一报告）+ S2 侧车。
	card, trackMapping, auditionPlan, mapErr := buildCompiledCard(d, input, admitted, r)
	// 先判定映射诊断（避免把已定位到字段的 E 再包一层 E-MAP），再看内部映射错误。
	if r.HasErrors() {
		return nil, r
	}
	if mapErr != nil {
		r.errorf(RuleMapping, "", "编译映射失败: %v", mapErr)
		return nil, r
	}
	cardBytes, marshalErr := yaml.Marshal(card)
	if marshalErr != nil {
		r.errorf(RuleMapping, "", "卡 yaml 序列化失败: %v", marshalErr)
		return nil, r
	}
	// S2 侧车 JSON（确定性序列化；随卡目录落盘，不进卡本体）。
	auditionPlanJSON, planErr := marshalAuditionPlan(auditionPlan)
	if planErr != nil {
		r.errorf(RuleMapping, "", "试听/装配侧车 JSON 序列化失败: %v", planErr)
		return nil, r
	}

	// 6) 终检：编译产物必须通过现行 ValidateLevelCard（单向依赖 compile→edu；
	//    不得绕过/复制/弱化该校验门，§6.1）。
	if _, gateErr := edu.ParseLevelCard(cardBytes); gateErr != nil {
		r.errorf(RuleMapping, "", "编译产物未过现行 ValidateLevelCard 终检（§6.1）: %v", gateErr)
		return nil, r
	}

	// 7) manifest：四元组键 + 卡/侧车哈希 + W 清单 + 映射/回执记录（§6.5）。
	manifest, manifestErr := buildCompileManifest(d, cardBytes, input, admitted, plan, trackMapping, designData, pkgRoot, auditionPlan, auditionPlanJSON, r)
	if manifestErr != nil {
		r.errorf(RuleMapping, "", "compile manifest 构建失败: %v", manifestErr)
		return nil, r
	}

	return &CompileResult{
		Design:           d,
		CardYAML:         cardBytes,
		Manifest:         manifest,
		AuditionPlan:     auditionPlan,
		AuditionPlanJSON: auditionPlanJSON,
		admitted:         admitted,
	}, r
}

// CompiledPaths 返回某设计源 id 对应的编译产物路径（§6.5 命名）。
func CompiledPaths(outDir, id string) (cardPath, manifestPath string) {
	cardPath = filepath.Join(outDir, id+".compiled.level.yaml")
	manifestPath = filepath.Join(outDir, id+".compile.manifest.json")
	return cardPath, manifestPath
}

// AuditionPlanPath 返回 S2 试听/装配侧车路径（与卡/manifest 同目录，随包迁移）。
func AuditionPlanPath(outDir, id string) string {
	return filepath.Join(outDir, id+".audition.plan.json")
}

// WriteCompiled 把编译产物写入输出目录：先落资产（保留材料相对路径），再落卡，
// 再落 S2 侧车（试听/装配 JSON），最后落 manifest。manifest 最后写=缓存完整性哨兵：
// 中途失败时既有 manifest 保持旧值/缺失，校验门判定缓存不可用（fail-closed，§6.5）。
func WriteCompiled(res *CompileResult, outDir string) (cardPath, manifestPath string, err error) {
	if res == nil || res.Design == nil || res.Manifest == nil {
		return "", "", fmt.Errorf("legamedesign: WriteCompiled 需要成功编译结果")
	}
	if strings.TrimSpace(outDir) == "" {
		return "", "", fmt.Errorf("legamedesign: WriteCompiled 需要输出目录")
	}
	cardPath, manifestPath = CompiledPaths(outDir, res.Design.ID)
	for _, a := range res.admitted {
		dest := filepath.Join(outDir, filepath.FromSlash(a.fileRel))
		if err := writeFileAtomic(dest, a.data); err != nil {
			return "", "", fmt.Errorf("复制准入资产 %s: %w", a.fileRel, err)
		}
	}
	if err := writeFileAtomic(cardPath, res.CardYAML); err != nil {
		return "", "", fmt.Errorf("写编译卡: %w", err)
	}
	if len(res.AuditionPlanJSON) == 0 {
		return "", "", fmt.Errorf("legamedesign: 编译结果缺试听/装配侧车 JSON（S2 侧车必落盘）")
	}
	if err := writeFileAtomic(AuditionPlanPath(outDir, res.Design.ID), res.AuditionPlanJSON); err != nil {
		return "", "", fmt.Errorf("写试听/装配侧车: %w", err)
	}
	manifestJSON, err := json.MarshalIndent(res.Manifest, "", "  ")
	if err != nil {
		return cardPath, "", fmt.Errorf("manifest json 序列化: %w", err)
	}
	if err := writeFileAtomic(manifestPath, append(manifestJSON, '\n')); err != nil {
		return cardPath, "", fmt.Errorf("写 compile manifest: %w", err)
	}
	return cardPath, manifestPath, nil
}

// RefreshCompiled 是"缓存有效→复用 / 失效→重编译"的幂等入口（§6.5）：
//   - 既有 manifest+卡通过四元组与完整性校验 → 返回 cached=true（不重编译）；
//   - 否则重编译；成功则原子写新卡+新 manifest；失败则**不触碰**既有产物——
//     旧缓存保持校验失效状态=阻断使用（fail-closed，§6.5 失效动作幂等）。
//
// 返回的 Report 在 cached=true 时由 manifest 的 W 清单回填，便于回执对账。
func RefreshCompiled(input CompileInput) (*CompileResult, *Report, bool) {
	r := newReport()
	if strings.TrimSpace(input.OutputDir) == "" {
		r.errorf(RuleMapping, "", "RefreshCompiled 需要 CompileInput.OutputDir")
		return nil, r, false
	}
	designData, readErr := os.ReadFile(input.DesignPath)
	if readErr != nil {
		r.errorf(RuleMapping, "design", "读取设计源失败: %v", readErr)
		return nil, r, false
	}
	d, srcReport := ParseWithOptions(designData, Options{})
	r.absorb(srcReport)
	if srcReport.HasErrors() {
		return nil, r, false
	}
	cardPath, manifestPath := CompiledPaths(input.OutputDir, d.ID)
	if manifest, verifyErr := VerifyCompiled(cardPath, manifestPath, input); verifyErr == nil {
		cardBytes, readCardErr := os.ReadFile(cardPath)
		if readCardErr == nil {
			cachedReport := newReport()
			for _, w := range manifest.Warnings {
				cachedReport.warnf(w.Rule, w.Path, "%s", w.Message)
			}
			return &CompileResult{Design: d, CardYAML: cardBytes, Manifest: manifest}, cachedReport, true
		}
	}
	res, rep := Compile(input)
	if rep.HasErrors() {
		return nil, rep, false
	}
	if _, _, writeErr := WriteCompiled(res, input.OutputDir); writeErr != nil {
		rep.errorf(RuleMapping, "", "写编译产物失败: %v", writeErr)
		return nil, rep, false
	}
	return res, rep, false
}

// ---- 零碎工具 ----

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// fileSHA256OrMarker 返回文件 sha256；文件不可读时返回说明标记（缓存键据此变化→重编译）。
func fileSHA256OrMarker(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "unreadable:" + filepath.Base(path)
	}
	return sha256Hex(data)
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

// ==== S2/605：试听/装配侧车 vit.legame_audition_plan.v0 ====
//
// 卡 vit.level_card.v0 本体不动（KnownFields fail-closed，不新增卡字段/资产 kind）：
// 乐器/效果器链/试听节点/音频资产/装配操作全部落侧车，与卡/manifest 同目录随包迁移。
// 侧车是确定性 JSON（同一设计源+装配输入→字节一致），内容哈希进 manifest 与缓存键。

// PlanInstrument 是侧车乐器（卡外可引用定义；preset sha 编译期物化）。
// 613-C：携带可选 soundfont（包内采样器音色库相对路径）与数值型 params
// （运行时按 set_plugin_param 设 bank/音色号；文本型文件引用不进侧车）。
type PlanInstrument struct {
	ID           string             `json:"id"`
	Plugin       string             `json:"plugin"`
	PresetFile   string             `json:"preset_file,omitempty"`
	PresetSHA256 string             `json:"preset_sha256,omitempty"`
	DisplayName  string             `json:"display_name"`
	SoundFont    string             `json:"soundfont,omitempty"`
	Params       map[string]float64 `json:"params,omitempty"`
}

// PlanFXChain 是可切换效果器链（slots 按信号序）。
type PlanFXChain struct {
	ID          string       `json:"id"`
	DisplayName string       `json:"display_name"`
	Slots       []PlanFXSlot `json:"slots"`
}

// PlanFXSlot 是链内一个效果器槽位（plugin/preset/params；params=参数名→归一值）。
type PlanFXSlot struct {
	ID           string             `json:"id"`
	Plugin       string             `json:"plugin"`
	PresetFile   string             `json:"preset_file,omitempty"`
	PresetSHA256 string             `json:"preset_sha256,omitempty"`
	Params       map[string]float64 `json:"params,omitempty"`
}

// PlanTrack 是侧车轨道装配声明（initial_material 的 source_kind 区分 midi/audio）。
type PlanTrack struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Role            string `json:"role"`
	InitialMaterial string `json:"initial_material,omitempty"`
	SourceKind      string `json:"source_kind,omitempty"` // material_midi | material_audio
	Material        string `json:"material,omitempty"`
	Instrument      string `json:"instrument,omitempty"`
	FXChain         string `json:"fx_chain,omitempty"`
}

// PlanNode 是带试听 facet 的节点（无 audition 的节点不入侧车）。
type PlanNode struct {
	NodeID   string        `json:"node_id"`
	Audition *PlanAudition `json:"audition"`
}

// PlanAudition 是节点试听声明（source_kind 四值：material_midi|material_audio|
// answer_track|track；秒域在编译期按 tempo 换算；answer_track End=0 留运行期定尾）。
type PlanAudition struct {
	SourceKind         string           `json:"source_kind"`
	Material           string           `json:"material,omitempty"`
	Step               string           `json:"step,omitempty"`
	Track              string           `json:"track,omitempty"`
	Instrument         string           `json:"instrument,omitempty"`
	Chain              string           `json:"chain,omitempty"`
	Bars               []int            `json:"bars,omitempty"`
	Transport          PlanTransport    `json:"transport"`
	Switchable         []PlanSwitchable `json:"switchable,omitempty"`
	ProducesAudioAsset bool             `json:"produces_audio_asset"` // 恒 false（不产 wav）
	// Click 是 FIX-AUDITION-CLICK-PER-AUDITION-1 的逐条节拍器声明（原样搬运；nil=未声明，
	// 缺省继承节点 click_enabled，effective 由装配层计算）。
	Click *bool `json:"click,omitempty"`
}

// PlanTransport 是试听播放控制（秒域；End=0=开窗/运行期定尾，不猜）。
type PlanTransport struct {
	Loop         bool    `json:"loop"`
	StartSeconds float64 `json:"start_seconds"`
	EndSeconds   float64 `json:"end_seconds"`
	Stop         string  `json:"stop"`
}

// PlanSwitchable 是可切换项（v0 仅 fx_load；options=候选 fx_chains[].id）。
type PlanSwitchable struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Options []string `json:"options"`
}

// PlanAsset 是侧车资产：MIDI midi_reference（与卡 assets 对应）或 audio_clip
// （file+sha256；不进卡 assets）。material_id=材料 id。
type PlanAsset struct {
	MaterialID string `json:"material_id"`
	Kind       string `json:"kind"`
	File       string `json:"file"`
	SHA256     string `json:"sha256"`
}

// PlanRuntimeOperation 是装配/换 FX 的确定性 runtime 操作（不进 CAP-BRIDGE 写边界）。
type PlanRuntimeOperation struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Node     string   `json:"node,omitempty"`
	Track    string   `json:"track,omitempty"`
	Commands []string `json:"commands"`
}

// AuditionPlan 是侧车 vit.legame_audition_plan.v0。
type AuditionPlan struct {
	SchemaVersion      string                 `json:"schema_version"`
	CardID             string                 `json:"card_id"`
	ProducesAudioAsset bool                   `json:"produces_audio_asset"` // 恒 false
	Instruments        []PlanInstrument       `json:"instruments"`
	FXChains           []PlanFXChain          `json:"fx_chains"`
	Tracks             []PlanTrack            `json:"tracks"`
	Nodes              []PlanNode             `json:"nodes"`
	Assets             []PlanAsset            `json:"assets"`
	RuntimeOperations  []PlanRuntimeOperation `json:"runtime_operations"`
}

// marshalAuditionPlan 确定性序列化侧车（缩进 JSON + 行尾换行；空数组写 [] 不写 null）。
func marshalAuditionPlan(plan *AuditionPlan) ([]byte, error) {
	if plan == nil {
		return nil, fmt.Errorf("legamedesign: nil 试听/装配侧车")
	}
	raw, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// planMaterialView 是侧车构建所需材料视图（Compile/BuildCacheKey/BuildAuditionPlan 共用）。
type planMaterialView struct {
	index    int
	material *Material
	fileRel  string
	sha256   string
}

// auditionTiming 是侧车秒域换算上下文（T-11 clip_origins 与 workspace 区域索引）。
type auditionTiming struct {
	BPM         float64
	BeatsPerBar int
	ClipOrigins map[string]cardClipOrigin
	Regions     map[string]*Region
}

// auditionTimingFromDesign 从设计源+覆盖参数推导侧车秒域上下文（零诊断，可重复）。
func auditionTimingFromDesign(d *Design, ov CompileOverrides) auditionTiming {
	timing := auditionTiming{ClipOrigins: map[string]cardClipOrigin{}, Regions: map[string]*Region{}}
	if d.Workspace == nil {
		return timing
	}
	if ws := d.Workspace; ws.Timing != nil {
		if ov.TempoBPM != nil {
			timing.BPM = *ov.TempoBPM
		} else if ws.Timing.TempoBPM != nil {
			timing.BPM = *ws.Timing.TempoBPM
		}
		if ws.Timing.TimeSignature != nil {
			timing.BeatsPerBar = timeSignatureNumerator(*ws.Timing.TimeSignature)
		}
	}
	if timing.BeatsPerBar > 0 {
		origins, _, _ := deriveClipTiming(d, timing.BeatsPerBar)
		if origins != nil {
			timing.ClipOrigins = origins
		}
	}
	for i := range d.Workspace.Regions {
		rg := &d.Workspace.Regions[i]
		if rg.ID != "" {
			timing.Regions[rg.ID] = rg
		}
	}
	return timing
}

// auditionWindowSeconds 计算试听窗口秒域（bars 优先；否则 transport.start 指向的
// clip 型 region；都没有=0/0 开窗；answer_track 恒 0/0 由运行期 AnswerClip 定尾）。
func auditionWindowSeconds(aud *Audition, timing auditionTiming) (start, end float64) {
	if aud == nil {
		return 0, 0
	}
	if aud.SourceKind != nil && *aud.SourceKind == "answer_track" {
		return 0, 0
	}
	if timing.BPM <= 0 || timing.BeatsPerBar <= 0 {
		return 0, 0
	}
	secPerBeat := 60.0 / timing.BPM
	if len(aud.Bars) == 2 {
		start = float64(aud.Bars[0]-1) * float64(timing.BeatsPerBar) * secPerBeat
		end = float64(aud.Bars[1]) * float64(timing.BeatsPerBar) * secPerBeat
		return start, end
	}
	if aud.Transport != nil && aud.Transport.Start != nil {
		rg, ok := timing.Regions[*aud.Transport.Start]
		if !ok || rg.Locator == nil || rg.Locator.ClipAlias == nil || rg.Locator.Bars == nil || *rg.Locator.Bars < 1 {
			return 0, 0
		}
		origin, ok := timing.ClipOrigins[*rg.Locator.ClipAlias]
		if !ok {
			return 0, 0
		}
		start = origin.StartBeatsGlobal * secPerBeat
		end = start + float64(*rg.Locator.Bars)*float64(timing.BeatsPerBar)*secPerBeat
	}
	return start, end
}

// resolvePresetSHA 读取包内 preset 文件并物化 sha256（声明了 sha 则对账，E-MAT fail-closed）。
func resolvePresetSHA(r *Report, pkgRoot, rulePath string, presetFile, declared *string) string {
	if presetFile == nil || strings.TrimSpace(*presetFile) == "" {
		return ""
	}
	abs := filepath.Join(pkgRoot, filepath.FromSlash(*presetFile))
	data, err := os.ReadFile(abs)
	if err != nil {
		r.errorf(RuleMat, rulePath, "MAT-FILE：preset 文件缺失/不可读（%s，装配期须随包）: %v", *presetFile, err)
		return ""
	}
	sha := sha256Hex(data)
	if declared != nil && *declared != sha {
		r.errorf(RuleMat, rulePath, "MAT-FILE：preset_sha256 不符（声明 %s，实际 %s）", *declared, sha)
	}
	return sha
}

// buildAuditionPlan 由设计源+准入材料+秒域上下文构建侧车（诊断聚合进 r；确定性输出）。
func buildAuditionPlan(d *Design, pkgRoot string, materials []planMaterialView, timing auditionTiming, r *Report) *AuditionPlan {
	plan := &AuditionPlan{
		SchemaVersion:      AuditionPlanSchemaVersion,
		CardID:             d.ID,
		ProducesAudioAsset: false, // 恒 false：试听/返听不产 wav（604/S2）
		Instruments:        make([]PlanInstrument, 0, len(d.Instruments)),
		FXChains:           make([]PlanFXChain, 0, len(d.FXChains)),
		Tracks:             make([]PlanTrack, 0),
		Nodes:              make([]PlanNode, 0),
		Assets:             make([]PlanAsset, 0, len(materials)),
		RuntimeOperations:  make([]PlanRuntimeOperation, 0, len(d.RuntimeOperations)),
	}
	// instruments[]（preset sha 编译期物化；613-C 携带 soundfont + 数值参数）。
	for i := range d.Instruments {
		inst := &d.Instruments[i]
		pi := PlanInstrument{ID: inst.ID, Plugin: inst.Plugin, DisplayName: inst.DisplayName}
		if inst.PresetFile != nil {
			pi.PresetFile = *inst.PresetFile
			pi.PresetSHA256 = resolvePresetSHA(r, pkgRoot, fmt.Sprintf("instruments[%d].preset_file", i), inst.PresetFile, inst.PresetSHA256)
		}
		if inst.SoundFont != nil {
			pi.SoundFont = *inst.SoundFont
		}
		// 数值型 params 进侧车（运行时 set_plugin_param 设 bank/音色号的取值来源）；
		// 文本型值是包内文件引用，不是可自动化参数，不进侧车（609-B 语义不变）。
		if values := inst.ParamValues(); len(values) > 0 {
			numeric := make(map[string]float64, len(values))
			keys := make([]string, 0, len(values))
			for key := range values {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				if values[key].IsText {
					continue
				}
				numeric[key] = values[key].Number
			}
			if len(numeric) > 0 {
				pi.Params = numeric
			}
		}
		plan.Instruments = append(plan.Instruments, pi)
	}
	// fx_chains[]（slots 按信号序；params 拷贝避免别名）。
	for i := range d.FXChains {
		chain := &d.FXChains[i]
		pc := PlanFXChain{ID: chain.ID, DisplayName: chain.DisplayName, Slots: make([]PlanFXSlot, 0, len(chain.Slots))}
		for k := range chain.Slots {
			slot := &chain.Slots[k]
			ps := PlanFXSlot{ID: slot.ID, Plugin: slot.Plugin}
			if slot.PresetFile != nil {
				ps.PresetFile = *slot.PresetFile
				ps.PresetSHA256 = resolvePresetSHA(r, pkgRoot, fmt.Sprintf("fx_chains[%d].slots[%d].preset_file", i, k), slot.PresetFile, slot.PresetSHA256)
			}
			if len(slot.Params) > 0 {
				ps.Params = make(map[string]float64, len(slot.Params))
				for name, val := range slot.Params {
					ps.Params[name] = val
				}
			}
			pc.Slots = append(pc.Slots, ps)
		}
		plan.FXChains = append(plan.FXChains, pc)
	}
	// tracks[]：instrument/fx_chain 引用 + initial_material 的 midi/audio 来源标记。
	materialByID := make(map[string]planMaterialView, len(materials))
	for _, mv := range materials {
		materialByID[mv.material.ID] = mv
	}
	if d.Workspace != nil {
		for i := range d.Workspace.Tracks {
			t := &d.Workspace.Tracks[i]
			pt := PlanTrack{ID: t.ID, Name: t.Name, Role: t.Role}
			if t.Instrument != nil {
				pt.Instrument = *t.Instrument
			}
			if t.FXChain != nil {
				pt.FXChain = *t.FXChain
			}
			if t.InitialMaterial != nil {
				pt.InitialMaterial = *t.InitialMaterial
				if mv, ok := materialByID[*t.InitialMaterial]; ok {
					pt.Material = *t.InitialMaterial
					if mv.material.Kind == "audio" {
						pt.SourceKind = "material_audio"
					} else {
						pt.SourceKind = "material_midi"
					}
				}
			}
			plan.Tracks = append(plan.Tracks, pt)
		}
	}
	// nodes[]：仅带 audition 的节点；秒域按 tempo 换算（answer_track 开窗留运行期定尾）。
	if d.Flow != nil {
		for i := range d.Flow.Nodes {
			n := &d.Flow.Nodes[i]
			if n.Audition == nil {
				continue
			}
			aud := n.Audition
			pa := &PlanAudition{ProducesAudioAsset: false}
			if aud.SourceKind != nil {
				pa.SourceKind = *aud.SourceKind
			}
			if aud.Material != nil {
				pa.Material = *aud.Material
			}
			if aud.Step != nil {
				pa.Step = *aud.Step
			}
			if aud.Track != nil {
				pa.Track = *aud.Track
			}
			if aud.Instrument != nil {
				pa.Instrument = *aud.Instrument
			}
			if aud.Chain != nil {
				pa.Chain = *aud.Chain
			}
			if len(aud.Bars) > 0 {
				pa.Bars = append([]int(nil), aud.Bars...)
			}
			loop := false
			stop := "user"
			if aud.Transport != nil {
				if aud.Transport.Loop != nil {
					loop = *aud.Transport.Loop
				}
				if aud.Transport.Stop != nil {
					stop = *aud.Transport.Stop
				}
			}
			start, end := auditionWindowSeconds(aud, timing)
			pa.Transport = PlanTransport{Loop: loop, StartSeconds: start, EndSeconds: end, Stop: stop}
			if len(aud.Switchable) > 0 {
				pa.Switchable = make([]PlanSwitchable, 0, len(aud.Switchable))
				for k := range aud.Switchable {
					sw := &aud.Switchable[k]
					pa.Switchable = append(pa.Switchable, PlanSwitchable{ID: sw.ID, Kind: sw.Kind, Options: append([]string(nil), sw.Options...)})
				}
			}
			if aud.Click != nil {
				click := *aud.Click
				pa.Click = &click
			}
			plan.Nodes = append(plan.Nodes, PlanNode{NodeID: n.ID, Audition: pa})
		}
	}
	// assets[]：MIDI 与卡 assets 对应（midi_reference）；audio 只在侧车（audio_clip）。
	for _, mv := range materials {
		kind := "midi_reference"
		if mv.material.Kind == "audio" {
			kind = "audio_clip"
		}
		plan.Assets = append(plan.Assets, PlanAsset{MaterialID: mv.material.ID, Kind: kind, File: mv.fileRel, SHA256: mv.sha256})
	}
	// runtime_operations[]（装配/换 FX；命令闭集由源校验保证）。
	for i := range d.RuntimeOperations {
		op := &d.RuntimeOperations[i]
		po := PlanRuntimeOperation{ID: op.ID, Kind: op.Kind}
		if op.Node != nil {
			po.Node = *op.Node
		}
		if op.Track != nil {
			po.Track = *op.Track
		}
		po.Commands = append([]string(nil), op.Commands...)
		plan.RuntimeOperations = append(plan.RuntimeOperations, po)
	}
	return plan
}

// materializeAdmission 解析设计源+准入并物化材料视图（sha256；不解析 SMF）。
// Compile 之外的 BuildAuditionPlan / BuildCacheKey 共用；文件不可读时视图用标记哈希。
func materializeAdmission(d *Design, pkgRoot string, catalogRel string) (admissionPlan, string, []planMaterialView, error) {
	catalog, err := loadMaterialCatalog(pkgRoot, catalogRel)
	if err != nil {
		return admissionPlan{}, "", nil, fmt.Errorf("catalog 不可读: %w", err)
	}
	plan := planMaterialAdmission(d, catalog)
	views := make([]planMaterialView, 0, len(plan.admitted))
	for _, ap := range plan.admitted {
		views = append(views, planMaterialView{
			index:    ap.index,
			material: ap.material,
			fileRel:  ap.fileRel,
			sha256:   fileSHA256OrMarker(filepath.Join(pkgRoot, filepath.FromSlash(ap.fileRel))),
		})
	}
	catalogSHA := fileSHA256OrMarker(filepath.Join(pkgRoot, filepath.FromSlash(catalogRel)))
	return plan, catalogSHA, views, nil
}

// planMaterialViewsFromAdmitted 由 Compile 的物化准入材料构造侧车材料视图。
func planMaterialViewsFromAdmitted(admitted []admittedMaterial) []planMaterialView {
	views := make([]planMaterialView, 0, len(admitted))
	for _, a := range admitted {
		views = append(views, planMaterialView{index: a.index, material: a.material, fileRel: a.fileRel, sha256: a.sha256})
	}
	return views
}

// BuildAuditionPlan 是侧车 plan-only 构建入口（零写入；不要求卡 v0 运行必需段）：
// 设计期检查器/S1 格式示例黄金测试与 Compile 共用同一构建逻辑；E 级存在时仍返回
// best-effort 侧车（调用方以 report.HasErrors 判失败），不回退到"看起来可用"。
func BuildAuditionPlan(input CompileInput) (*AuditionPlan, []byte, *Report) {
	r := newReport()
	if strings.TrimSpace(input.DesignPath) == "" {
		r.errorf(RuleMapping, "", "BuildAuditionPlan: DesignPath 为空")
		return nil, nil, r
	}
	pkgRoot := input.packageRoot()
	designData, err := os.ReadFile(input.DesignPath)
	if err != nil {
		r.errorf(RuleMapping, "design", "读取设计源失败: %v", err)
		return nil, nil, r
	}
	d, srcReport := ParseWithOptions(designData, Options{})
	r.absorb(srcReport)
	if srcReport.HasErrors() {
		return nil, nil, r
	}
	_, _, views, admissionErr := materializeAdmission(d, pkgRoot, input.catalogRel())
	if admissionErr != nil {
		r.errorf(RuleMapping, input.catalogRel(), "catalog 读取/解析失败: %v", admissionErr)
		return nil, nil, r
	}
	plan := buildAuditionPlan(d, pkgRoot, views, auditionTimingFromDesign(d, input.Overrides), r)
	raw, marshalErr := marshalAuditionPlan(plan)
	if marshalErr != nil {
		r.errorf(RuleMapping, "", "侧车 JSON 序列化失败: %v", marshalErr)
		return nil, nil, r
	}
	if r.HasErrors() {
		return nil, nil, r
	}
	return plan, raw, r
}
