package legameassembly

// Package legameassembly 是「乐局设计源 / 课程文档 → lessonrun 装配输入」的装配桥
// （609-D LESSON-COMPILE-BRIDGE-1 v3 重启）。
//
// 目标（卡面口径）：
//   - Assemble(d *legamedesign.Design, in Inputs) (*Assembly, error)：v3 设计源 →
//     lessonrun 需要的同一组输入（课程配置、三组内容、题目绑定、材料引用、乐器计划、
//     诊断），纯函数式、零内核、不依赖 chat.Server；
//   - AssembleFromDocument(in Inputs)：旧路径（courses 文档 + 装配桥课程骨架）
//     的同构装配，供 chat 装配段抽函数与黄金门旧路径一侧复用；
//   - 桥接契约 v3：Score=show[0]；试听=auditions[]（无则 [audition]）；教材页图=figures[]；
//     kind/form/click 逐节点读——设计源缺失即报错（不回落 unit2 常量）。
//
// 边界：本包只做「内容 → 装配输入」的纯映射与路径换算；引擎构造、环境变量解析、
// 真栈/渲染/内核命令均不在此包（chat 侧负责）。

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"vit-daw-agent/internal/legamedesign"
	"vit-daw-agent/internal/lessonrun"
)

// SourceKind 标识装配来源（文档来源=现行课程文档路径；设计来源=vit.legame_design.v0）。
const (
	SourceDocument = "document"
	SourceDesign   = "design"
)

// Inputs 是装配的宿主环境输入（路径/资源锚，非教学内容）。教学内容一律来自
// 设计源或课程文档；本结构只承载「文件在哪」与设计源未表达的运行期资源锚。
type Inputs struct {
	// PackageRoot 是设计源/课程文档所在课例包根目录（相对路径解析基准）。
	// 文档来源：课程文档所在目录；设计来源：设计源 YAML 所在目录（二者在 unit2 同为
	// coord/lesson-designs/music-creation-unit2）。
	PackageRoot string
	// DocumentPath 是课程文档路径（document 来源必填；design 来源仅登记来源身份）。
	DocumentPath string
	// DesignPath 是设计源路径（design 来源必填；document 来源为空）。
	DesignPath string
	// BankPath / CorpusPaths 是题库与读数语料（document 来源直接使用；design 来源
	// 由设计源 bank.sources[] 派生，输入仅作两者一致性核对/兜底）。
	BankPath    string
	CorpusPaths []string
	// SeedManifestPath 是 D-3 seed manifest（设计源无该词汇：运行期资源锚，由调用侧给）。
	SeedManifestPath string
	// VersionBPreset 是 S19 版本 B 音色 preset 锚（设计源当前无随包 preset_file，
	// chat 侧 env/缺省锚传入；609-C 已登记待随包化）。
	VersionBPreset string
}

// Anchors 是装配结果的来源锚（路径面）：黄金门比较与回执披露用。
type Anchors struct {
	// Source 是来源种类（SourceDocument / SourceDesign）。
	Source string
	// SourcePath 是来源文件路径（课程文档或设计源）。
	SourcePath string
	// Bank 是题库文件路径；Corpus 是读数语料路径（按加载顺序）。
	Bank   string
	Corpus []string
	// SeedManifest / VersionBPreset 是设计源未表达、由 Inputs 透传的资源锚。
	SeedManifest   string
	VersionBPreset string
}

// MaterialRef 是设计源材料引用的一条（设计来源产物；document 来源为空）。
type MaterialRef struct {
	ID   string
	Kind string
	File string
	// PickupBeats 是材料弱起量（设计源 materials[].pickup_beats；缺省回落
	// workspace.timing.pickup_beats 再 0）。
	PickupBeats float64
}

// InstrumentPlanItem 是一条可引用乐器（设计源 instruments[] 的装配视图）。
type InstrumentPlanItem struct {
	ID           string
	Plugin       string
	DisplayName  string
	PresetFile   *string
	PresetSHA256 *string
	SoundFont    *string
	Params       map[string]legamedesign.InstrumentParam
}

// InstrumentPlan 是设计来源的乐器计划：默认乐器（audition 不声明 instrument 时
// 运行时缺省，见 609-C 桥接契约②）+ 全部可引用乐器。
type InstrumentPlan struct {
	// DefaultID 是默认乐器 id（设计源 instruments[] 首条；无 instruments 时为空）。
	DefaultID string
	Items     []InstrumentPlanItem
}

// Assembly 是装配产物：lessonrun 今天运行所需的同一组输入 + 设计来源的附加计划。
type Assembly struct {
	// Source 是装配来源（SourceDocument / SourceDesign）。
	Source string
	// LessonID 是课程 id（document=documentCourse().LessonID；design=design.id）。
	LessonID string
	// Course 是课程配置（design 来源为按设计源逐节点构造；document 来源为
	// documentCourse()）。题目绑定不在 Course 上预注入（见 Bindings）。
	Course *lessonrun.CourseConfig
	// Bindings 是 knowledge 步题目绑定（step_id → [主用题 id, 等价题 id]）。
	// document 来源=nil（引擎按题库惰性派生，保持现行行为）；design 来源=按题库
	// 派生并与设计源 asks[] 主用题交叉核对后的结果。
	Bindings map[string][2]string
	// TeachBodies / ExerciseBodies / AnswerBodies 是注入 lessonrun 引擎的三组内容。
	TeachBodies    map[string]lessonrun.TeachBody
	ExerciseBodies map[string]lessonrun.ExerciseSpec
	AnswerBodies   map[string]lessonrun.AnswerSpec
	// Materials 是设计来源的材料引用表（document 来源为 nil）。
	Materials []MaterialRef
	// Instruments 是设计来源的乐器计划（document 来源为零值）。
	Instruments InstrumentPlan
	// Anchors 是来源/资源路径锚。
	Anchors Anchors
	// Diagnostics 是校验 W/I 诊断文本（E 级由 error 表达；只透传不吞）。
	Diagnostics []string
}

// DesignOrderedNodes 返回设计源 flow 节点（保持声明序）；nil flow = 空。
func DesignOrderedNodes(d *legamedesign.Design) []legamedesign.Node {
	if d == nil || d.Flow == nil {
		return nil
	}
	return d.Flow.Nodes
}

// EffectiveCourse 返回注入题目绑定后的课程配置（document 来源 Bindings 为空=原样；
// design 来源=设计源课程配置 + 题库派生/交叉核对过的绑定）。引擎装配直接使用。
func (a *Assembly) EffectiveCourse() *lessonrun.CourseConfig {
	if a == nil {
		return nil
	}
	if a.Course == nil || len(a.Bindings) == 0 {
		return a.Course
	}
	return a.Course.WithQuestionBindings(a.Bindings)
}

// ResolveAuditionInstrument 解析一条试听的乐器计划（609-C 桥接契约②）：
//   - audition.instrument 显式声明 → 该乐器（不在 instruments[] = ok=false）；
//   - 未声明 → 默认乐器（设计源 instruments[] 首条，运行时缺省）；
//   - 设计源无乐器 → ok=false（调用侧按缺省运行期口径处理，不在此造常量）。
func ResolveAuditionInstrument(plan InstrumentPlan, audition *legamedesign.Audition) (InstrumentPlanItem, bool) {
	wantID := ""
	if audition != nil && audition.Instrument != nil {
		wantID = strings.TrimSpace(*audition.Instrument)
	}
	if wantID == "" {
		wantID = plan.DefaultID
	}
	if wantID == "" {
		return InstrumentPlanItem{}, false
	}
	for i := range plan.Items {
		if plan.Items[i].ID == wantID {
			return plan.Items[i], true
		}
	}
	return InstrumentPlanItem{}, false
}

// materialIndex 是设计源材料的只读索引：id → 材料。
type materialIndex map[string]*legamedesign.Material

// buildMaterialIndex 建材料索引；id 为空/重复由 legamedesign.Validate 先行，
// 这里对重复只取首条（Validate 已报 E，调用方不会在 E 状态下装配）。
func buildMaterialIndex(d *legamedesign.Design) materialIndex {
	idx := make(materialIndex, len(d.Materials))
	for i := range d.Materials {
		m := &d.Materials[i]
		if _, ok := idx[m.ID]; !ok {
			idx[m.ID] = m
		}
	}
	return idx
}

// pickupBeatsOf 返回材料弱起量：materials[].pickup_beats 优先，缺省回落
// workspace.timing.pickup_beats 再 0（609-B v2 口径）。
func pickupBeatsOf(d *legamedesign.Design, m *legamedesign.Material) float64 {
	if m != nil && m.PickupBeats != nil {
		return *m.PickupBeats
	}
	if d != nil && d.Workspace != nil && d.Workspace.Timing != nil && d.Workspace.Timing.PickupBeats != nil {
		return *d.Workspace.Timing.PickupBeats
	}
	return 0
}

// runtimeBars 把设计源 1 基页面小节窗换算为运行期/课程文档 0 基小节窗（609-C 口径）：
//   - 空窗（未声明）= [0,0]（整曲/缺省，调用侧按旧语义处理）；
//   - 窗口起点=第 1 小节且材料弱起量 > 0 → [0, 止]（弱起窗带弱起导入）；
//   - 其余 [a,b] 原样（1 基页面号与 0 基课程号在非弱起窗上同为 a≥1）。
func runtimeBars(bars []int, pickupBeats float64) [2]int {
	if len(bars) != 2 {
		return [2]int{}
	}
	if bars[0] == 1 && pickupBeats > 0 {
		return [2]int{0, bars[1]}
	}
	return [2]int{bars[0], bars[1]}
}

// formatBars 仅供错误消息可读化。
func formatBars(bars [2]int) string { return fmt.Sprintf("[%d,%d]", bars[0], bars[1]) }

// parseTimeSignature 解析 "N/D"，返回分子/分母；非法返回 error。
func parseTimeSignature(sig string) (num, den int, err error) {
	parts := strings.Split(strings.TrimSpace(sig), "/")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("time_signature %q 须为 N/D 形态", sig)
	}
	num, errN := strconv.Atoi(parts[0])
	den, errD := strconv.Atoi(parts[1])
	if errN != nil || errD != nil || num < 1 || den < 1 {
		return 0, 0, fmt.Errorf("time_signature %q 非法规格（N,D 须正整数）", sig)
	}
	return num, den, nil
}

// beatsPerBar 由拍号算每小节拍数（四分音符=1 拍口径）：N * 4/D。
func beatsPerBar(num, den int) float64 {
	if den <= 0 {
		return 0
	}
	return float64(num) * 4 / float64(den)
}

// slashPath 把路径统一成 POSIX 斜杠形态（保留原相对/绝对语义；不做 IO 判断）。
// 装配锚路径的可读化与黄金门比较用；chat 侧引擎直接使用未改写的原始路径。
func slashPath(p string) string {
	if p == "" {
		return ""
	}
	return filepath.ToSlash(filepath.Clean(p))
}
