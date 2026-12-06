package legamedesign

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// windowsDrivePathPattern 识别 Windows 盘符绝对路径（MAT-PATH：禁止绝对路径）。
var windowsDrivePathPattern = regexp.MustCompile(`^[A-Za-z]:`)

// presetSHA256Pattern 是 preset_sha256 的形态（64 位小写十六进制；MAT-FILE）。
var presetSHA256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// validator 持有一次校验的上下文（id 索引 + REG-METER 基准）。
type validator struct {
	d    *Design
	opts Options
	r    *Report

	objectiveIDs  map[string]bool
	materialIDs   map[string]bool
	checkIDs      map[string]bool
	trackIDs      map[string]bool
	regionIDs     map[string]bool
	capabilityIDs map[string]bool
	nodeIDs       map[string]bool

	// 603 S1：乐器/链/runtime 操作索引与材料 kind 索引（audition 语义校验用）。
	instrumentIDs  map[string]bool
	chainIDs       map[string]bool
	runtimeOpIDs   map[string]bool
	materialKinds  map[string]string
	trackFXChains  map[string]*string // track id → 该轨声明的 fx_chain（audition.switchable 链上下文）
	chainSlotIDs   map[string]map[string]bool
	nodeAuditionAt map[string]int // node id → flow.nodes 索引（诊断路径用）

	// 609-B v2：题库区 id 索引（asks[].ref '#' 前缀校验）与节点 timing 声明
	// （set_timing 取值来源对齐 + W-TIMING 未消费判定）。
	bankSourceIDs map[string]bool
	nodeTiming    map[string]*NodeTiming // node id → timing 声明（仅查表，不迭代；W-TIMING 按 flow 文档序遍历）

	// clipAliases 是 clip alias → 首次声明路径（REG-ALIAS 全局唯一）：workspace regions
	// 与 flow.nodes[].answer_seed.clip_alias 共用同一作业身份域（FIX-PRACTICE2-SEED-1）。
	clipAliases map[string]string

	// workspaceTimeSignature 是已通过 N/D 格式校验的工程拍号（REG-METER 比对基准）。
	workspaceTimeSignature *string
}

// validateDesign 是 Parse/Validate 共用的校验入口（契约 §5.2 规则逐条落地）。
func validateDesign(d *Design, opts Options) *Report {
	r := newReport()
	if d == nil {
		r.errorf(RuleSchema, "", "设计源为空（nil）")
		return r
	}
	switch d.SchemaVersion {
	case SchemaVersionLegameDesign:
	case SchemaVersionProjectIntent:
		r.infof(RuleNote, "schema_version", "预留值 %q 仅登记（R1）：非乐局解析路径（M2+）未实现，本包不做 L1 校验、不按乐局报错（R2：启用判定在项目包元数据，归 W01-C/425）", d.SchemaVersion)
		return r
	default:
		r.errorf(RuleSchema, "schema_version", "schema_version 缺失或未知：%q（唯一认知值 %q；预留 %q 仅登记；未知版本 fail-closed 拒绝，R1/R2）", d.SchemaVersion, SchemaVersionLegameDesign, SchemaVersionProjectIntent)
		return r
	}

	v := &validator{
		d:              d,
		opts:           opts,
		r:              r,
		objectiveIDs:   map[string]bool{},
		materialIDs:    map[string]bool{},
		checkIDs:       map[string]bool{},
		trackIDs:       map[string]bool{},
		regionIDs:      map[string]bool{},
		capabilityIDs:  map[string]bool{},
		nodeIDs:        map[string]bool{},
		instrumentIDs:  map[string]bool{},
		chainIDs:       map[string]bool{},
		runtimeOpIDs:   map[string]bool{},
		materialKinds:  map[string]string{},
		trackFXChains:  map[string]*string{},
		chainSlotIDs:   map[string]map[string]bool{},
		nodeAuditionAt: map[string]int{},
		bankSourceIDs:  map[string]bool{},
		nodeTiming:     map[string]*NodeTiming{},
		clipAliases:    map[string]string{},
	}
	v.validateL0()
	v.collectIDs()
	v.requireCoreSections()
	v.validateObjectives()
	v.validateMaterials()
	v.validateBank()
	v.validateInstruments()
	v.validateFXChains()
	v.validateWorkspace()
	v.validateCapabilities()
	v.validateChecks()
	v.validateFlow()
	v.validatePersona()
	v.validateRuntimeOperations()
	v.validateEvidenceRecording()
	v.validateSubmission()
	v.validateCompletion()
	v.validateBudget()
	return r
}

// ---- 小工具 ----

func enumContains(allowed []string, value string) bool { return slices.Contains(allowed, value) }

func enumText(allowed []string) string { return strings.Join(allowed, "|") }

// validateRequiredEnum 校验必填枚举：缺失/空白→E-REQ；非空但闭集外→E-SCHEMA。
func validateRequiredEnum(r *Report, rulePath, field, value string, allowed []string) {
	if strings.TrimSpace(value) == "" {
		r.errorf(RuleRequired, rulePath, "%s 必填（v0 闭集: %s）", field, enumText(allowed))
		return
	}
	if !enumContains(allowed, value) {
		r.errorf(RuleSchema, rulePath, "%s 枚举外取值 %q（v0 闭集: %s；扩值须先扩契约）", field, value, enumText(allowed))
	}
}

// validateOptionalEnum 校验可选枚举：nil=缺省（不提示）；非 nil 但闭集外→E-SCHEMA。
func validateOptionalEnum(r *Report, rulePath, field string, value *string, allowed []string) {
	if value == nil {
		return
	}
	if !enumContains(allowed, *value) {
		r.errorf(RuleSchema, rulePath, "%s 枚举外取值 %q（v0 闭集: %s）", field, *value, enumText(allowed))
	}
}

// validateListEnum 校验列表项枚举（枚举外→E-SCHEMA）。
func validateListEnum(r *Report, rulePath, field string, items []string, allowed []string) {
	for k, item := range items {
		if !enumContains(allowed, item) {
			r.errorf(RuleSchema, fmt.Sprintf("%s[%d]", rulePath, k), "%s 枚举外取值 %q（v0 闭集: %s）", field, item, enumText(allowed))
		}
	}
}

// requireText 校验必填非空字符串（E-REQ）。
func requireText(r *Report, rulePath, field, value string) {
	if strings.TrimSpace(value) == "" {
		r.errorf(RuleRequired, rulePath, "%s 必填且非空", field)
	}
}

// validateTimeSignature 校验 "N/D" 形态（N,D 正整数；契约 §4.6）；返回空串=合法。
func validateTimeSignature(sig string) string {
	parts := strings.Split(sig, "/")
	if len(parts) != 2 {
		return fmt.Sprintf("time_signature %q 须为 N/D 形态（N,D 正整数）", sig)
	}
	n, errN := strconv.Atoi(parts[0])
	d, errD := strconv.Atoi(parts[1])
	if errN != nil || errD != nil || n < 1 || d < 1 {
		return fmt.Sprintf("time_signature %q 非法规格：N,D 须为正整数", sig)
	}
	return ""
}

func isValidTempo(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}

// collectIDs 收集各段 id 并就地校验空 id（E-REQ）与段内重复（E-REF）。
func (v *validator) collectIDs() {
	d := v.d
	v.objectiveIDs = collectSectionIDs(v.r, "objectives", len(d.Objectives), func(i int) string { return d.Objectives[i].ID })
	v.materialIDs = collectSectionIDs(v.r, "materials", len(d.Materials), func(i int) string { return d.Materials[i].ID })
	v.checkIDs = collectSectionIDs(v.r, "checks", len(d.Checks), func(i int) string { return d.Checks[i].ID })
	v.capabilityIDs = collectSectionIDs(v.r, "capability_requests", len(d.CapabilityRequests), func(i int) string { return d.CapabilityRequests[i].ID })
	// 603 S1：新段 id 索引（引用完整性用；空 id/段内重复同口径）。
	v.instrumentIDs = collectSectionIDs(v.r, "instruments", len(d.Instruments), func(i int) string { return d.Instruments[i].ID })
	v.chainIDs = collectSectionIDs(v.r, "fx_chains", len(d.FXChains), func(i int) string { return d.FXChains[i].ID })
	v.runtimeOpIDs = collectSectionIDs(v.r, "runtime_operations", len(d.RuntimeOperations), func(i int) string { return d.RuntimeOperations[i].ID })
	// 609-B v2：题库区 id 索引（asks[].ref 的 '#' 前缀引用完整性）。
	if d.Bank != nil {
		v.bankSourceIDs = collectSectionIDs(v.r, "bank.sources", len(d.Bank.Sources), func(i int) string { return d.Bank.Sources[i].ID })
	}
	for i := range d.Materials {
		if d.Materials[i].ID != "" {
			v.materialKinds[d.Materials[i].ID] = d.Materials[i].Kind
		}
	}
	if d.Workspace != nil {
		v.trackIDs = collectSectionIDs(v.r, "workspace.tracks", len(d.Workspace.Tracks), func(i int) string { return d.Workspace.Tracks[i].ID })
		v.regionIDs = collectSectionIDs(v.r, "workspace.regions", len(d.Workspace.Regions), func(i int) string { return d.Workspace.Regions[i].ID })
		for i := range d.Workspace.Tracks {
			t := &d.Workspace.Tracks[i]
			if t.ID != "" {
				v.trackFXChains[t.ID] = t.FXChain
			}
		}
	} else {
		v.trackIDs = map[string]bool{}
		v.regionIDs = map[string]bool{}
	}
	if d.Flow != nil {
		v.nodeIDs = collectSectionIDs(v.r, "flow.nodes", len(d.Flow.Nodes), func(i int) string { return d.Flow.Nodes[i].ID })
		for i := range d.Flow.Nodes {
			if d.Flow.Nodes[i].ID != "" {
				v.nodeAuditionAt[d.Flow.Nodes[i].ID] = i
			}
		}
	} else {
		v.nodeIDs = map[string]bool{}
	}
}

// collectSectionIDs 收集一段的 id：空 id→E-REQ；段内重复→E-REF（§5.2 各列表 id 唯一）。
func collectSectionIDs(r *Report, section string, n int, idAt func(int) string) map[string]bool {
	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		id := idAt(i)
		rulePath := fmt.Sprintf("%s[%d].id", section, i)
		if strings.TrimSpace(id) == "" {
			r.errorf(RuleRequired, rulePath, "必填 id 为空")
			continue
		}
		if seen[id] {
			r.errorf(RuleRef, rulePath, "id 重复: %q（各列表 id 须唯一，§5.2 E-REF）", id)
			continue
		}
		seen[id] = true
	}
	return seen
}

// requireCoreSections 校验 603 S1 修订后的最小必需段（E-REQ）：
// schema_version / id / title / materials（非空）。
// flow 0..N（白页合法）、objectives/checks/workspace/regions 等其余段均可缺省；
// 不强制固定环节模板或版式（603 卡 §目标 7；旧 v0 文档仍通过——它们本来就含全部段）。
func (v *validator) requireCoreSections() {
	d := v.d
	requireText(v.r, "id", "id", d.ID)
	requireText(v.r, "title", "title", d.Title)
	if len(d.Materials) == 0 {
		v.r.errorf(RuleRequired, "materials", "materials 必填且非空（603 格式最小骨架仅 schema_version/id/title/materials 四段必需；其余段可缺省）")
	}
}

// validateL0 校验 L0 意图层（除 schema_version 外全可选；§4.1/§4.2）。
func (v *validator) validateL0() {
	d := v.d
	if d.Revision != nil && *d.Revision < 1 {
		v.r.errorf(RuleSchema, "revision", "revision 须 ≥1（got %d；缺省 0=未修订跟踪，§4.1）", *d.Revision)
	}
	if d.Brief != nil && d.Brief.EstimatedMinutes == nil {
		v.r.infof(RuleNote, "brief.estimated_minutes", "estimated_minutes=null：不以课时限制（仅提示；不阻塞编译，§4.2）")
	}
	if len(d.PendingQuestions) > 0 {
		v.r.infof(RuleNote, "pending_questions", "pending_questions 共 %d 条：编译回执原样罗列（I；T-21）", len(d.PendingQuestions))
	}
}

// checkRefs 校验引用列表（每项须在 known 集合内；空项/悬空→E-REF）。
func (v *validator) checkRefs(rulePath, ruleName string, refs []string, known map[string]bool) {
	for k, ref := range refs {
		if strings.TrimSpace(ref) == "" {
			v.r.errorf(RuleRef, fmt.Sprintf("%s[%d]", rulePath, k), "%s 引用为空 id", ruleName)
			continue
		}
		if !known[ref] {
			v.r.errorf(RuleRef, fmt.Sprintf("%s[%d]", rulePath, k), "%s 引用不存在的 id %q", ruleName, ref)
		}
	}
}

// ---- objectives / materials ----

func (v *validator) validateObjectives() {
	for i := range v.d.Objectives {
		o := &v.d.Objectives[i]
		base := fmt.Sprintf("objectives[%d]", i)
		validateRequiredEnum(v.r, base+".kind", "kind", o.Kind, ObjectiveKinds)
		requireText(v.r, base+".description", "description", o.Description)
		v.checkRefs(base+".evidence_checks", "REF-OBJ", o.EvidenceChecks, v.checkIDs)
	}
}

func (v *validator) validateMaterials() {
	for i := range v.d.Materials {
		m := &v.d.Materials[i]
		base := fmt.Sprintf("materials[%d]", i)
		validateRequiredEnum(v.r, base+".kind", "kind", m.Kind, MaterialKinds)
		requireText(v.r, base+".purpose", "purpose", m.Purpose)
		requireText(v.r, base+".source", "source", m.Source)
		if m.Source != "" && (strings.Contains(m.Source, "未听核") || strings.Contains(m.Source, "待转写")) {
			v.r.warnf(RuleMatWarn, base+".source", "source 声明含 未听核/待转写 字样：内容面待核（catalog 核验状态决定资产准入，§4.4/§6.3）")
		}
		switch {
		case m.File == nil:
			v.r.warnf(RuleMatWarn, base+".file", "file:null=登记未备料（合法；不阻塞编译，但不得编译为可播放资产，§4.5）")
		default:
			if msg := validateMaterialFilePath(*m.File); msg != "" {
				v.r.errorf(RuleMat, base+".file", "%s", msg)
			} else if m.Kind == "audio" {
				// 604 S1：audio 材料只做文件形态检查（存在性由 ValidateAssetFiles/装配期）。
				if msg := validateAudioMaterialExtension(*m.File); msg != "" {
					v.r.errorf(RuleMat, base+".file", "%s", msg)
				}
			}
		}
		// 609-B v2：弱起量逐材料登记（show/audition.bars 是 1 基页面小节号，弱起不占号）。
		if m.PickupBeats != nil {
			if !enumContains(PickupMaterialKinds, m.Kind) {
				v.r.errorf(RuleRequired, base+".pickup_beats", "pickup_beats 仅 %s 材料可声明（材料 kind=%q；弱起量只对可播放材料有意义）", enumText(PickupMaterialKinds), m.Kind)
			} else if math.IsNaN(*m.PickupBeats) || math.IsInf(*m.PickupBeats, 0) || *m.PickupBeats < 0 {
				v.r.errorf(RuleSchema, base+".pickup_beats", "pickup_beats 须 ≥0 的有限数（got %v；缺省回落 workspace.timing.pickup_beats 再缺省 0）", *m.PickupBeats)
			}
		}
	}
}

// validateBank 校验题库区（609-B v2 可选段）：只放题源索引，不内联题目。
// id 空/段内重复由 collectIDs（bank.sources）先行；此处校验 sources 非空、
// kind 闭集、file 非空 + MAT-PATH 形态（存在性归 ValidateAssetFiles/装配期）。
func (v *validator) validateBank() {
	b := v.d.Bank
	if b == nil {
		return
	}
	if len(b.Sources) == 0 {
		v.r.errorf(RuleRequired, "bank.sources", "bank 段存在但 sources 为空（题库区至少登记 1 条题源；否则省略整段）")
		return
	}
	for i := range b.Sources {
		s := &b.Sources[i]
		base := fmt.Sprintf("bank.sources[%d]", i)
		validateRequiredEnum(v.r, base+".kind", "kind", s.Kind, BankSourceKinds)
		requireText(v.r, base+".file", "file", s.File)
		if strings.TrimSpace(s.File) != "" {
			if msg := validateMaterialFilePath(s.File); msg != "" {
				v.r.errorf(RuleMat, base+".file", "%s（题源文件为包内相对路径）", msg)
			}
		}
	}
}

// validateAudioMaterialExtension 校验 audio 材料扩展名闭集（604 S1；不做解码/听核）。
func validateAudioMaterialExtension(file string) string {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(file)), ".")
	if ext == "" {
		return "MAT-FILE：audio 材料文件缺少扩展名（须 " + enumText(AudioMaterialExtensions) + "）"
	}
	if !enumContains(AudioMaterialExtensions, ext) {
		return fmt.Sprintf("MAT-FILE：audio 材料扩展名 %q 不在闭集（%s；仅形态检查，不做 SMF/音频解码）", ext, enumText(AudioMaterialExtensions))
	}
	return ""
}

// validateMaterialFilePath 校验材料相对路径（MAT-PATH：绝对路径/含 ".." 段/反斜杠→E）。
// 存在性与哈希对账（MAT-FILE）归装配/编译期（§4.4/§6.3），本包零 IO 不查；
// 设计期需要显式查文件存在性时用 ValidateAssetFiles。
func validateMaterialFilePath(file string) string {
	if file == "" {
		return "MAT-PATH：file 为空字符串（未备料须写 null；空串不是合法相对路径）"
	}
	if strings.Contains(file, "\\") {
		return "MAT-PATH：须用 POSIX 斜杠 '/',不得含反斜杠（包内相对路径，§4.4）"
	}
	if windowsDrivePathPattern.MatchString(file) || path.IsAbs(file) || strings.HasPrefix(file, "//") {
		return fmt.Sprintf("MAT-PATH：禁止绝对路径 %q（须相对设计源 YAML 所在目录）", file)
	}
	for _, seg := range strings.Split(file, "/") {
		if seg == ".." {
			return fmt.Sprintf("MAT-PATH：路径 %q 含 '..' 段（禁止越出包根，fail-closed）", file)
		}
	}
	return ""
}

// ---- 603 S1：instruments[] / fx_chains[]（E-AUD 槽位格式 / E-MAT preset 路径）----

func (v *validator) validateInstruments() {
	for i := range v.d.Instruments {
		inst := &v.d.Instruments[i]
		base := fmt.Sprintf("instruments[%d]", i)
		requireText(v.r, base+".plugin", "plugin", inst.Plugin)
		requireText(v.r, base+".display_name", "display_name", inst.DisplayName)
		v.validatePluginRef(base+".plugin", inst.Plugin)
		v.validatePresetDeclaration(base+".preset_file", base+".preset_sha256", inst.PresetFile, inst.PresetSHA256)
		v.validateInstrumentSoundFont(base+".soundfont", inst.SoundFont)
		v.validateInstrumentParams(base+".params", inst.Params)
	}
}

// validateInstrumentSoundFont 校验 instruments[].soundfont（613-C 可选字段）：
// 包内 POSIX 相对路径（MAT-PATH：禁绝对路径/'..'/反斜杠；存在性归
// ValidateAssetFiles/装配期）且扩展名 ∈ {.sf2, .sf3}。缺省（nil）= 不动插件状态。
func (v *validator) validateInstrumentSoundFont(rulePath string, soundFont *string) {
	if soundFont == nil {
		return
	}
	if msg := validateMaterialFilePath(*soundFont); msg != "" {
		v.r.errorf(RuleMat, rulePath, "%s（soundfont 为包内采样器音色库相对路径）", msg)
		return
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(*soundFont)), ".")
	if !enumContains(SoundFontExtensions, ext) {
		v.r.errorf(RuleMat, rulePath, "soundfont 的扩展名须为 %s（got %q；仅采样器音色库）", enumText(SoundFontExtensions), filepath.Ext(*soundFont))
	}
}

// isPluginPathRef 报告插件引用是否为路径形态（609-B v2 判别）：含 '/' 或以 .vst3
// 结尾即按随包插件路径校验；否则视为本机标识 token（v1 原样，含安装路径哈希）。
func isPluginPathRef(plugin string) bool {
	return strings.Contains(plugin, "/") || strings.HasSuffix(strings.ToLower(plugin), ".vst3")
}

// validatePluginRef 校验插件引用的路径形态（609-B v2）：随包插件路径须满足 MAT-PATH
// 形态且扩展名为 .vst3（违例 E-MAT）。存在性归 ValidateAssetFiles（MAT-FILE）；
// 运行期如何交给内核（plugin_path）不在本包（613 系后续）。
func (v *validator) validatePluginRef(rulePath, plugin string) {
	if strings.TrimSpace(plugin) == "" {
		return // 空值已由 requireText 报 E-REQ
	}
	if !isPluginPathRef(plugin) {
		return // 本机标识 token：v1 原样
	}
	if msg := validateMaterialFilePath(plugin); msg != "" {
		v.r.errorf(RuleMat, rulePath, "%s（随包插件引用按包内相对路径校验）", msg)
		return
	}
	if ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(plugin)), "."); ext != "vst3" {
		v.r.errorf(RuleMat, rulePath, "随包插件引用的扩展名须为 .vst3（got %q；本机标识 token 不得含 '/' 或以 .vst3 结尾）", filepath.Ext(plugin))
	}
}

// validateInstrumentParams 校验 instruments[].params（609-B v2）：键非空；值为有限数
// 或非空字符串（null/布尔/序列/映射 = E-SCHEMA）；含 '/' 的字符串值按包内文件引用做
// MAT-PATH 形态检查（存在性归 ValidateAssetFiles）。与 preset_file 可并存（顺序语义
// 只写文档：先载 preset 再设 params）。按 key 排序遍历，诊断顺序确定（map 迭代无序）。
func (v *validator) validateInstrumentParams(rulePath string, params map[string]yaml.Node) {
	if len(params) == 0 {
		return
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		node := params[key]
		for node.Kind == yaml.AliasNode {
			node = *node.Alias
		}
		itemPath := rulePath + "." + key
		if strings.TrimSpace(key) == "" {
			v.r.errorf(RuleSchema, itemPath, "params 参数名为空（params 为 参数名→数值或文本 映射）")
			continue
		}
		switch node.Tag {
		case "!!str":
			var s string
			if err := node.Decode(&s); err != nil {
				v.r.errorf(RuleSchema, itemPath, "params 字符串值解码失败: %v", err)
				continue
			}
			if strings.TrimSpace(s) == "" {
				v.r.errorf(RuleSchema, itemPath, "params 字符串值须非空（无值须省略键）")
				continue
			}
			if strings.Contains(s, "/") {
				if msg := validateMaterialFilePath(s); msg != "" {
					v.r.errorf(RuleMat, itemPath, "%s（params 含 '/' 的字符串值按包内文件引用校验；存在性由 ValidateAssetFiles 查）", msg)
				}
			}
		case "!!int", "!!float":
			var f float64
			if err := node.Decode(&f); err != nil {
				v.r.errorf(RuleSchema, itemPath, "params 数值解码失败: %v", err)
				continue
			}
			if math.IsNaN(f) || math.IsInf(f, 0) {
				v.r.errorf(RuleSchema, itemPath, "params 数值须为有限数（got %v）", f)
			}
		default:
			v.r.errorf(RuleSchema, itemPath, "params 值须为有限数或非空字符串（got YAML %s；null/布尔/序列/映射不接受）", node.Tag)
		}
	}
}

func (v *validator) validateFXChains() {
	for i := range v.d.FXChains {
		ch := &v.d.FXChains[i]
		base := fmt.Sprintf("fx_chains[%d]", i)
		requireText(v.r, base+".display_name", "display_name", ch.DisplayName)
		slotIDs := map[string]bool{}
		v.chainSlotIDs[ch.ID] = slotIDs
		for k := range ch.Slots {
			slot := &ch.Slots[k]
			slotPath := fmt.Sprintf("%s.slots[%d]", base, k)
			// 槽位格式（603 S1 E-AUD）：id/plugin 必填且非空，id 链内唯一，params 为有限数。
			if strings.TrimSpace(slot.ID) == "" {
				v.r.errorf(RuleAudition, slotPath+".id", "E-AUD：槽位 id 必填且非空（槽位按信号序声明；id 是链内引用/切换单位）")
			} else if slotIDs[slot.ID] {
				v.r.errorf(RuleRef, slotPath+".id", "槽位 id 重复: %q（链内须唯一）", slot.ID)
			} else {
				slotIDs[slot.ID] = true
			}
			if strings.TrimSpace(slot.Plugin) == "" {
				v.r.errorf(RuleAudition, slotPath+".plugin", "E-AUD：槽位 plugin 必填且非空（插件标识 token，如 VST3-<name>-<id>）")
			}
			// 609-B v2：槽位 plugin 同样接受随包插件的包内相对 .vst3 路径。
			v.validatePluginRef(slotPath+".plugin", slot.Plugin)
			v.validatePresetDeclaration(slotPath+".preset_file", slotPath+".preset_sha256", slot.PresetFile, slot.PresetSHA256)
			v.validateSlotParams(slotPath+".params", slot.Params)
		}
	}
}

// validatePresetDeclaration 校验 preset_file/preset_sha256 声明（603 S1 E-MAT）：
//   - preset_file 须为包内 POSIX 相对路径（MAT-PATH）；
//   - preset_sha256 须为 64 位小写十六进制且必须绑定 preset_file（MAT-FILE）；
//   - 存在性/哈希对账在装配期（ValidateAssetFiles 可查存在性）。
func (v *validator) validatePresetDeclaration(filePath, shaPath string, presetFile, presetSHA *string) {
	if presetFile != nil {
		if msg := validateMaterialFilePath(*presetFile); msg != "" {
			v.r.errorf(RuleMat, filePath, "%s", msg)
		}
	}
	if presetSHA == nil {
		return
	}
	if presetFile == nil {
		v.r.errorf(RuleMat, shaPath, "MAT-FILE：preset_sha256 声明但缺 preset_file（sha 须绑定包内 preset 文件；未备料不得只写 sha）")
		return
	}
	if !presetSHA256Pattern.MatchString(*presetSHA) {
		v.r.errorf(RuleMat, shaPath, "MAT-FILE：preset_sha256 须为 64 位小写十六进制（got %q）", *presetSHA)
	}
}

// validateSlotParams 校验槽位参数表（E-AUD）：参数名非空、值为有限数。
// 按 key 排序遍历保证诊断顺序确定（map 迭代无序）。
func (v *validator) validateSlotParams(rulePath string, params map[string]float64) {
	if len(params) == 0 {
		return
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		val := params[key]
		itemPath := rulePath + "." + key
		if strings.TrimSpace(key) == "" {
			v.r.errorf(RuleAudition, itemPath, "E-AUD：槽位参数名为空（params 为 参数名→归一值 映射）")
			continue
		}
		if math.IsNaN(val) || math.IsInf(val, 0) {
			v.r.errorf(RuleAudition, itemPath, "E-AUD：槽位参数值须为有限数（got %v）", val)
		}
	}
}

// ---- workspace（timing / tracks / regions）----

func (v *validator) validateWorkspace() {
	ws := v.d.Workspace
	if ws == nil {
		return
	}
	v.validateTiming(ws)
	v.validateTracks(ws)
	v.validateRegions(ws)
}

func (v *validator) validateTiming(ws *Workspace) {
	t := ws.Timing
	if t == nil {
		return
	}
	if t.TimeSignature != nil {
		if msg := validateTimeSignature(*t.TimeSignature); msg != "" {
			v.r.errorf(RuleSchema, "workspace.timing.time_signature", "%s", msg)
		} else {
			v.workspaceTimeSignature = t.TimeSignature
		}
	}
	if t.KeySignature != nil {
		if !IsValidKeySignature(*t.KeySignature) {
			v.r.errorf(RuleSchema, "workspace.timing.key_signature", "key_signature %q 不在 R6a=C 的 30 调封闭枚举（15 大调+15 关系小调；token=大写根音+可选 #/b+小调后缀 m）", *t.KeySignature)
		} else {
			v.r.infof(RuleNote, "workspace.timing.key_signature", "设计层字段 %q 不迁移进卡（T-10）；消费方=记谱拼写+YuE2 ABC K:", *t.KeySignature)
		}
	}
	if t.TempoBPM != nil {
		if !isValidTempo(*t.TempoBPM) {
			v.r.errorf(RuleSchema, "workspace.timing.tempo_bpm", "tempo_bpm 须为 >0 的有限数（got %v）；null=未定（R5：编译 E+显式覆盖参数）", *t.TempoBPM)
		}
	}
	if t.PickupBeats != nil {
		if math.IsNaN(*t.PickupBeats) || math.IsInf(*t.PickupBeats, 0) || *t.PickupBeats < 0 {
			v.r.errorf(RuleSchema, "workspace.timing.pickup_beats", "pickup_beats 须 ≥0 的有限数（got %v）", *t.PickupBeats)
		}
	}
}

func (v *validator) validateTracks(ws *Workspace) {
	editableDeclared := 0
	for i := range ws.Tracks {
		t := &ws.Tracks[i]
		base := fmt.Sprintf("workspace.tracks[%d]", i)
		requireText(v.r, base+".name", "name", t.Name)
		validateRequiredEnum(v.r, base+".role", "role", t.Role, TrackRoles)
		if t.InitialMaterial != nil {
			switch {
			case *t.InitialMaterial == "":
				v.r.errorf(RuleRequired, base+".initial_material", "initial_material 为空字符串（无预置须写 null）")
			case !v.materialIDs[*t.InitialMaterial]:
				v.r.errorf(RuleRef, base+".initial_material", "REF-MAT 引用不存在的 material id %q", *t.InitialMaterial)
			}
		}
		// 603 S1：轨的乐器/FX 链可选引用（不强制所有轨都有乐器；audio 轨通常无乐器）。
		v.validateOptionalRef(base+".instrument", "REF-TRACK-INST", t.Instrument, v.instrumentIDs, "instrument")
		v.validateOptionalRef(base+".fx_chain", "REF-TRACK-FX", t.FXChain, v.chainIDs, "fx_chain")
		if t.EditableByUser != nil {
			editableDeclared++
		}
	}
	if editableDeclared > 0 {
		v.r.infof(RuleNote, "workspace.tracks[*].editable_by_user", "设计层字段（共 %d 处声明）不迁移进卡：前端/交互层消费（I-NOTE）", editableDeclared)
	}
}

// validateOptionalRef 校验可选的可空引用字段：空串→E-REQ；悬空→E-REF（规则名可读）。
func (v *validator) validateOptionalRef(rulePath, ruleName string, ref *string, known map[string]bool, field string) {
	if ref == nil {
		return
	}
	if strings.TrimSpace(*ref) == "" {
		v.r.errorf(RuleRequired, rulePath, "%s 为空字符串（无引用须写 null）", field)
		return
	}
	if !known[*ref] {
		v.r.errorf(RuleRef, rulePath, "%s 引用不存在的 id %q", ruleName, *ref)
	}
}

func (v *validator) validateRegions(ws *Workspace) {
	aliases := v.clipAliases // clip alias → 首次声明路径（REG-ALIAS 全局唯一）
	for i := range ws.Regions {
		rg := &ws.Regions[i]
		base := fmt.Sprintf("workspace.regions[%d]", i)
		if strings.TrimSpace(rg.Track) == "" {
			v.r.errorf(RuleRequired, base+".track", "track 必填（⊆ tracks[].id）")
		} else if !v.trackIDs[rg.Track] {
			v.r.errorf(RuleRef, base+".track", "REF-REGION 引用不存在的 track id %q", rg.Track)
		}
		requireText(v.r, base+".purpose", "purpose", rg.Purpose)
		if rg.Locator == nil {
			v.r.errorf(RuleRequired, base+".locator", "locator 必填（联合形态闭集：scope 型或 clip_alias 型，§4.6）")
			continue
		}
		loc := rg.Locator
		lb := base + ".locator"
		hasScope := loc.Scope != nil
		hasClipAlias := loc.ClipAlias != nil
		switch {
		case hasScope && hasClipAlias:
			v.r.errorf(RuleRequired, lb, "REG-LOC：scope 与 clip_alias 混写（须恰一种寻址语义，§4.6）")
		case !hasScope && !hasClipAlias:
			v.r.errorf(RuleRequired, lb, "REG-LOC：缺寻址形态（须 scope 型或 clip_alias 型；clip_aliases 不能单独作寻址）")
		}
		if hasScope {
			if !enumContains(LocatorScopes, *loc.Scope) {
				v.r.errorf(RuleSchema, lb+".scope", "scope 枚举外取值 %q（v0 闭集: %s）", *loc.Scope, enumText(LocatorScopes))
			}
		}
		switch {
		case hasScope && !hasClipAlias:
			// scope 型（可选 clip_aliases；bars 不适用；bars_per_clip 仅 four_clips）
			if loc.Bars != nil {
				v.r.errorf(RuleRequired, lb+".bars", "REG-LOC：bars 仅 clip 型 locator 可用（scope 型不得声明）")
			}
			if loc.BarsPerClip != nil {
				if loc.Scope == nil || *loc.Scope != "four_clips" {
					v.r.errorf(RuleRequired, lb+".bars_per_clip", "REG-LOC：bars_per_clip 仅 scope=four_clips 可用")
				} else if *loc.BarsPerClip < 1 {
					v.r.errorf(RuleRequired, lb+".bars_per_clip", "REG-LOC：bars_per_clip 须 ≥1（got %d）", *loc.BarsPerClip)
				}
			}
		case hasClipAlias && !hasScope:
			// clip 型（可选 time_signature/bars；不接受 clip_aliases/bars_per_clip）
			if len(loc.ClipAliases) > 0 {
				v.r.errorf(RuleRequired, lb, "REG-LOC：clip_alias 与 clip_aliases 混写（多 clip 型须 scope=four_clips）")
			}
			if loc.BarsPerClip != nil {
				v.r.errorf(RuleRequired, lb+".bars_per_clip", "REG-LOC：bars_per_clip 仅 scope=four_clips 可用")
			}
			if *loc.ClipAlias == "" {
				v.r.errorf(RuleRequired, lb+".clip_alias", "REG-ALIAS：clip_alias 为空字符串")
			}
			if loc.Bars != nil && *loc.Bars < 1 {
				v.r.errorf(RuleRequired, lb+".bars", "REG-LOC：bars 须 ≥1（got %d）", *loc.Bars)
			}
		}
		// clip alias 全局唯一（REG-ALIAS；H3 作业身份，跨区域重复→E）
		if hasClipAlias && *loc.ClipAlias != "" {
			v.recordClipAlias(aliases, *loc.ClipAlias, lb+".clip_alias")
		}
		for k, alias := range loc.ClipAliases {
			itemPath := fmt.Sprintf("%s.clip_aliases[%d]", lb, k)
			if alias == "" {
				v.r.errorf(RuleRequired, itemPath, "REG-ALIAS：clip alias 为空字符串")
				continue
			}
			v.recordClipAlias(aliases, alias, itemPath)
		}
		// REG-METER：region 级 time_signature 须等于 workspace.timing.time_signature
		if loc.TimeSignature != nil {
			if msg := validateTimeSignature(*loc.TimeSignature); msg != "" {
				v.r.errorf(RuleSchema, lb+".time_signature", "%s", msg)
			} else if v.workspaceTimeSignature == nil {
				v.r.errorf(RuleRequired, lb+".time_signature", "REG-METER：region 声明 time_signature 但 workspace.timing.time_signature 缺失/非法（region 不得覆盖工程计量，§4.6）")
			} else if *loc.TimeSignature != *v.workspaceTimeSignature {
				v.r.errorf(RuleRequired, lb+".time_signature", "REG-METER：%q ≠ workspace.timing.time_signature %q（region 不得覆盖工程拍号）", *loc.TimeSignature, *v.workspaceTimeSignature)
			}
		}
	}
}

func (v *validator) recordClipAlias(seen map[string]string, alias, rulePath string) {
	if first, ok := seen[alias]; ok {
		v.r.errorf(RuleRequired, rulePath, "REG-ALIAS：clip alias %q 跨区域重复（首次声明于 %s；clip_alias 是作业身份，须全局唯一，§6.3）", alias, first)
		return
	}
	seen[alias] = rulePath
}

// ---- capability_requests / checks ----

func (v *validator) validateCapabilities() {
	for i := range v.d.CapabilityRequests {
		c := &v.d.CapabilityRequests[i]
		base := fmt.Sprintf("capability_requests[%d]", i)
		requireText(v.r, base+".request", "request", c.Request)
		if c.Required == nil {
			v.r.errorf(RuleRequired, base+".required", "required 必填（bool；缺省不得视为 false）")
			continue
		}
		if v.opts.CapabilityClosure == nil {
			continue // stub 未接线：CAP-BRIDGE 闭包表由 W01-C 登记（本卡 E-CAP 表接口）
		}
		if *c.Required && strings.TrimSpace(c.ID) != "" && !v.opts.CapabilityClosure.HasCommandClosure(c.ID) {
			v.r.errorf(RuleCap, base, "CAP-BRIDGE：required=true 但闭包表无登记条目（capability_request %q；写边界来源=登记闭包表，禁止 request 文本猜测，§6.3）→ 编译拒绝", c.ID)
		}
	}
}

func (v *validator) validateChecks() {
	for i := range v.d.Checks {
		c := &v.d.Checks[i]
		base := fmt.Sprintf("checks[%d]", i)
		validateRequiredEnum(v.r, base+".purpose", "purpose", c.Purpose, CheckPurposes)
		validateRequiredEnum(v.r, base+".method", "method", c.Method, CheckMethods)
		validateRequiredEnum(v.r, base+".on_unavailable", "on_unavailable", c.OnUnavailable, CheckOnUnavailable)
		if strings.TrimSpace(c.Target) == "" {
			v.r.errorf(RuleRequired, base+".target", "target 必填（region id 或唯一非 region 目标 submission_snapshot）")
		} else if c.Target != "submission_snapshot" && !v.regionIDs[c.Target] {
			v.r.errorf(RuleRef, base+".target", "REF-CHK 引用未知 region %q（合法目标=regions[].id ∪ {submission_snapshot}）", c.Target)
		}
		requireText(v.r, base+".criterion", "criterion", c.Criterion)
		requireText(v.r, base+".evidence", "evidence", c.Evidence)
		if v.opts.CheckMapping == nil {
			continue // stub 未接线：判定面映射表由 W01-B 登记（本卡 W-CHK 表接口）
		}
		if strings.TrimSpace(c.ID) != "" && !v.opts.CheckMapping.MapsToCardJudgement(c.ID) {
			v.r.warnf(RuleCheckWarn, base, "check %q 无法映射到卡判定面（T-14 白名单/事件映射表未登记）→ 编译期降 advisory_checks；禁止从 criterion 文本生成判定（§2 纪律 2）", c.ID)
		}
	}
}

// ---- flow ----

func (v *validator) validateFlow() {
	f := v.d.Flow
	if f == nil {
		return
	}
	if strings.TrimSpace(f.Progression) == "" {
		v.r.errorf(RuleRequired, "flow.progression", "progression 必填（v0 闭集: %s）", enumText(FlowProgressions))
	} else if !enumContains(FlowProgressions, f.Progression) {
		v.r.errorf(RuleSchema, "flow.progression", "progression 枚举外取值 %q（v0 仅 ordered；扩值须扩门）", f.Progression)
	}
	usesMaterials, usesRegions, usesCapabilities := 0, 0, 0
	humanDecides, freedom, leavesBehind, transition := 0, 0, 0, 0
	for j := range f.Nodes {
		n := &f.Nodes[j]
		base := fmt.Sprintf("flow.nodes[%d]", j)
		requireText(v.r, base+".title", "title", n.Title)
		v.checkRefs(base+".objective_refs", "REF-NODE-OBJ", n.ObjectiveRefs, v.objectiveIDs)
		requireText(v.r, base+".task", "task", n.Task)
		validateRequiredEnum(v.r, base+".lead", "lead", n.Lead, NodeLeads)
		v.checkRefs(base+".uses_materials", "REF-NODE-MAT", n.UsesMaterials, v.materialIDs)
		v.checkRefs(base+".uses_regions", "REF-NODE-REG", n.UsesRegions, v.regionIDs)
		v.checkRefs(base+".uses_capabilities", "REF-NODE-CAP", n.UsesCapabilities, v.capabilityIDs)
		// 603 S1：complete_when 可缺省（纯对话/纯试听环合法；不强制固定环节模板）。
		// 非空时仍逐项校验引用与判定面映射（既有规则不弱化）。
		if len(n.CompleteWhen) > 0 {
			v.checkRefs(base+".complete_when", "REF-NODE-CHK", n.CompleteWhen, v.checkIDs)
			if v.opts.CheckMapping != nil && !anyCheckMapped(v.opts.CheckMapping, n.CompleteWhen) {
				v.r.warnf(RuleCheckWarn, base+".complete_when", "节点完成条件全部无法映射到卡判定面（编译期无 done_when 叶；W01-B 按 E-FLOW 处理）")
			}
		}
		v.checkRefs(base+".collect_evidence", "REF-NODE-CHK", n.CollectEvidence, v.checkIDs)
		// 609-B v2：节点可选内容块——谱例面 / 加锁 / 计量声明。
		v.validateNodeShow(base, n)
		v.validateNodeLocks(base, n)
		v.validateNodeTiming(base, n)
		// 603 S1：节点可选 facet——试听（DAW 轨，不是 wav）/ 题面 / 作答约束。
		v.validateNodeAudition(base, n)
		v.validateNodeAsks(base, n)
		v.validateNodeAnswer(base, n)
		// 617 v3：教学流词汇——相位机 kind / 试听列表 auditions[] / 教材页图 figures[]
		// （click_enabled 为 *bool：非布尔由 YAML 解码 fail-closed；nil=缺省 false 语义，
		// 无附加语义校验，也不注入缺省提示）。
		v.validateNodeKind(base, n)
		v.validateNodeAuditions(base, n)
		v.validateNodeFigures(base, n)
		v.validateNodeAnswerSeed(base, n)

		usesMaterials += len(n.UsesMaterials)
		usesRegions += len(n.UsesRegions)
		usesCapabilities += len(n.UsesCapabilities)
		if len(n.HumanDecides) > 0 {
			humanDecides++
		}
		if n.Freedom != nil {
			freedom++
		}
		if strings.TrimSpace(n.LeavesBehind) != "" {
			leavesBehind++
		}
		if strings.TrimSpace(n.Transition) != "" {
			transition++
		}
	}
	if usesMaterials > 0 {
		v.r.infof(RuleNote, "flow.nodes[*].uses_materials", "设计层引用（共 %d 项）不进卡：编译进每轮注入语境（W02/H2 域；T-16 I）", usesMaterials)
	}
	if usesRegions > 0 {
		v.r.infof(RuleNote, "flow.nodes[*].uses_regions", "设计层引用（共 %d 项）不进卡：编译进每轮注入语境（W02/H2 域；T-16 I）", usesRegions)
	}
	if usesCapabilities > 0 {
		v.r.infof(RuleNote, "flow.nodes[*].uses_capabilities", "设计层引用（共 %d 项）不进卡：编译进每轮注入语境（W02/H2 域；T-16 I）", usesCapabilities)
	}
	if humanDecides > 0 {
		v.r.infof(RuleNote, "flow.nodes[*].human_decides", "设计层字段（共 %d 个节点声明）不进卡：每轮注入语境（W02/H2 域；T-16 I）", humanDecides)
	}
	if freedom > 0 {
		v.r.infof(RuleNote, "flow.nodes[*].freedom", "设计层字段（共 %d 个节点声明）不进卡：注入语境（W02；T-16 I）", freedom)
	}
	if leavesBehind > 0 {
		v.r.infof(RuleNote, "flow.nodes[*].leaves_behind", "设计层字段（共 %d 个节点声明）不进卡：回执摘要（T-16 I）", leavesBehind)
	}
	if transition > 0 {
		v.r.infof(RuleNote, "flow.nodes[*].transition", "设计层字段（共 %d 个节点声明）不迁移为卡 then（语义不同；T-16 I）", transition)
	}
}

func anyCheckMapped(m CheckJudgementMapping, checkIDs []string) bool {
	for _, id := range checkIDs {
		if m.MapsToCardJudgement(id) {
			return true
		}
	}
	return false
}

// ---- 609-B v2：节点 show[]（谱例面）/ locks（加锁）/ timing（计量声明）----

// validateNodeShow 校验节点谱例面 show[]（609-B v2）：
//   - material 必填非空（E-REQ）且 ⊆ materials[].id（悬空 E-REF）；
//   - 材料 kind ∈ {midi, symbolic_reference}（谱例从 MIDI/符号参考加载；违例 E-SHOW）；
//   - bars 形态同 audition.bars：[起,止] 两元素、起点 ≥1、止 ≥ 起（1 基页面小节号，
//     弱起不占号；违例 E-SHOW）。
func (v *validator) validateNodeShow(nodeBase string, n *Node) {
	for k := range n.Show {
		entry := &n.Show[k]
		base := fmt.Sprintf("%s.show[%d]", nodeBase, k)
		if strings.TrimSpace(entry.Material) == "" {
			v.r.errorf(RuleRequired, base+".material", "material 必填且非空（谱例条目须引用 materials[].id）")
			continue
		}
		if !v.materialIDs[entry.Material] {
			v.r.errorf(RuleRef, base+".material", "REF-SHOW-MAT 引用不存在的 material id %q", entry.Material)
			continue
		}
		if kind := v.materialKinds[entry.Material]; !enumContains(ShowMaterialKinds, kind) {
			v.r.errorf(RuleShow, base+".material", "E-SHOW：谱例材料 kind=%q 须 ∈ {%s}（谱例从 MIDI/符号参考加载，与试听同源；音频/文本/图片不走 show）", kind, enumText(ShowMaterialKinds))
		}
		switch {
		case len(entry.Bars) == 0:
		case len(entry.Bars) != 2:
			v.r.errorf(RuleShow, base+".bars", "E-SHOW：bars 须为 [起,止] 两元素小节窗口（1 基页面小节号，弱起不占号；got %v）", entry.Bars)
		case entry.Bars[0] < 1:
			v.r.errorf(RuleShow, base+".bars", "E-SHOW：bars 起点须 ≥1（1 基页面小节号；got %v）", entry.Bars)
		case entry.Bars[1] < entry.Bars[0]:
			v.r.errorf(RuleShow, base+".bars", "E-SHOW：bars 终点须 ≥ 起点（got %v）", entry.Bars)
		}
	}
}

// validateNodeLocks 校验节点加锁 locks（609-B v2；用户 12-03 晚扩充：加 metronome/tempo）：
//   - 闭集 {instrument, fx, question, metronome, tempo}，闭集外或重复 = E-SCHEMA
//     （缺省空=一切可切换）；
//   - 节点没有对应面：instrument/fx 而无 audition（617 v3 起含 auditions[] 列表）、
//     question 而无 asks = W-LOCK 降级（加锁对象不存在，不拦截）；metronome/tempo
//     每个节点都有对应面，不做无作用面检查；
//   - metronome/tempo 与节点 timing / 指向本节点的 set_timing 不矛盾（课程自己设速度
//     是设计行为，加锁约束运行期切换），不为此出 E；
//   - locks 含 metronome（节拍器锁定）时，auditions[].click 须与节点 click_enabled 一致
//     （FIX-AUDITION-CLICK-PER-AUDITION-1；逐条覆盖与锁定自相矛盾 = E-AUD）；
//   - 同节点 locks 含 fx 又声明 audition.switchable = E-AUD（自相矛盾：
//     一边锁死效果器一边声明可切换）。
func (v *validator) validateNodeLocks(nodeBase string, n *Node) {
	if len(n.Locks) == 0 {
		return
	}
	base := nodeBase + ".locks"
	seen := map[string]bool{}
	for k, lock := range n.Locks {
		p := fmt.Sprintf("%s[%d]", base, k)
		name := strings.TrimSpace(lock)
		switch {
		case name == "":
			v.r.errorf(RuleSchema, p, "locks 项为空字符串（v2 闭集: %s）", enumText(NodeLockKinds))
		case !enumContains(NodeLockKinds, name):
			v.r.errorf(RuleSchema, p, "locks 枚举外取值 %q（v2 闭集: %s；其它加锁种类以后按加法扩）", name, enumText(NodeLockKinds))
		case seen[name]:
			v.r.errorf(RuleSchema, p, "locks 重复: %q（去重后声明）", name)
		default:
			seen[name] = true
		}
	}
	if (seen["instrument"] || seen["fx"]) && n.Audition == nil && len(n.Auditions) == 0 {
		v.r.warnf(RuleLock, base, "W-LOCK：声明 instrument/fx 加锁但节点无 audition 面（加锁对象不存在；本节点无可固定的试听面）")
	}
	if seen["question"] && len(n.Asks) == 0 {
		v.r.warnf(RuleLock, base, "W-LOCK：声明 question 加锁但节点无 asks（无可被等价题替换的题目）")
	}
	if seen["fx"] && n.Audition != nil && len(n.Audition.Switchable) > 0 {
		v.r.errorf(RuleAudition, base, "E-AUD：locks 含 fx（本节点效果器固定）又声明 audition.switchable（可切换）——自相矛盾")
	}
	if seen["metronome"] {
		// FIX-AUDITION-CLICK-PER-AUDITION-1：锁定节拍器时，逐条 click 不得与节点值矛盾。
		nodeClick := n.EffectiveClick()
		checkClick := func(audBase string, aud *Audition) {
			if aud == nil || aud.Click == nil || *aud.Click == nodeClick {
				return
			}
			v.r.errorf(RuleAudition, audBase+".click", "E-AUD：节点 locks 含 metronome（节拍器锁定）时试听 click=%v 须与节点 click_enabled=%v 一致（逐条覆盖与锁定自相矛盾）", *aud.Click, nodeClick)
		}
		checkClick(nodeBase+".audition", n.Audition)
		for k := range n.Auditions {
			checkClick(fmt.Sprintf("%s.auditions[%d]", nodeBase, k), &n.Auditions[k])
		}
	}
}

// validateNodeTiming 校验节点 timing 声明（609-B v2）：set_timing 操作的取值来源。
// time_signature 形态同 workspace.timing.time_signature（E-SCHEMA）；tempo_bpm
// 须 >0 有限数（E-SCHEMA）。声明登记进 v.nodeTiming 供 set_timing 命令对齐与
// W-TIMING（声明但无 set_timing 操作指向）判定。
func (v *validator) validateNodeTiming(nodeBase string, n *Node) {
	t := n.Timing
	if t == nil {
		return
	}
	base := nodeBase + ".timing"
	if t.TimeSignature != nil {
		if msg := validateTimeSignature(*t.TimeSignature); msg != "" {
			v.r.errorf(RuleSchema, base+".time_signature", "%s（形态同 workspace.timing.time_signature）", msg)
		}
	}
	if t.TempoBPM != nil {
		if !isValidTempo(*t.TempoBPM) {
			v.r.errorf(RuleSchema, base+".tempo_bpm", "tempo_bpm 须为 >0 的有限数（got %v）", *t.TempoBPM)
		}
	}
	if n.ID != "" {
		v.nodeTiming[n.ID] = t
	}
}

// ---- 603 S1：节点 audition（试听=DAW 轨播放，不是 wav）/ asks / answer ----

// validateNodeAudition 校验节点可选单数 audition facet（603/604 S1）：基路径
// flow.nodes[i].audition；规则全部委托 validateAuditionAt（617 v3 起与 auditions[] 条目
// 共用同一套规则，仅基路径不同——不得削弱既有规则）。
func (v *validator) validateNodeAudition(nodeBase string, n *Node) {
	if n.Audition == nil {
		return
	}
	v.validateAuditionAt(nodeBase+".audition", n.Audition)
}

// validateAuditionAt 按给定基路径（`...audition` 或 `...auditions[i]`）校验一条试听
// （603/604 S1；617 v3 把基路径参数化供列表条目复用）：
//   - source_kind 必填四值（material_midi|material_audio|answer_track|track），
//     并按 source_kind 校验来源引用：material / step（AnswerClip 定位步骤）/ track；
//   - 来源引用/instrument/chain/transport.start 引用完整性（E-REF）；
//   - 材料 kind 须与 source_kind 匹配（material_midi↔midi|midi_or_audio；
//     material_audio↔audio|midi_or_audio）；audio 材料不得声明 instrument（E-AUD）；
//   - produces_audio_asset 恒 false（试听/返听不产 wav；true=E-AUD）；
//   - switchable：kind 闭集 v0 {fx_load}，instrument_preset/fx_bypass 出 W 降级（内核无命令），
//     options 非空且 ⊆ fx_chains[].id，且须有链上下文；槽位/窗口形态 E-AUD；
//   - 617 v3：listen_for 可选非空字符串（空串=E-REQ）。
//   - FIX-AUDITION-CLICK-PER-AUDITION-1：click 可选 *bool（缺省继承节点；非布尔由 YAML
//     解码 fail-closed）；locks 含 metronome 时与节点值的一致性在 validateNodeLocks 校验。
func (v *validator) validateAuditionAt(base string, aud *Audition) {
	sourceKind := ""
	if aud.SourceKind == nil {
		v.r.errorf(RuleRequired, base+".source_kind", "source_kind 必填（四值闭集: %s）", enumText(AuditionSourceKinds))
	} else if strings.TrimSpace(*aud.SourceKind) == "" {
		v.r.errorf(RuleRequired, base+".source_kind", "source_kind 为空字符串（四值闭集: %s）", enumText(AuditionSourceKinds))
	} else if !enumContains(AuditionSourceKinds, *aud.SourceKind) {
		v.r.errorf(RuleSchema, base+".source_kind", "source_kind 枚举外取值 %q（v0 闭集: %s；试听=DAW 轨播放，不是 wav）", *aud.SourceKind, enumText(AuditionSourceKinds))
	} else {
		sourceKind = *aud.SourceKind
	}

	// 617 v3：逐条听点 listen_for 可选非空（空串=E-REQ；无听点须省略字段）。
	if aud.ListenFor != nil && strings.TrimSpace(*aud.ListenFor) == "" {
		v.r.errorf(RuleRequired, base+".listen_for", "listen_for 为空字符串（逐条听点须非空；无听点须省略字段）")
	}

	// 来源引用：按 source_kind 校验必选引用（E-REQ/悬空 E-REF）。
	var materialKind string
	resolveMaterial := func() {
		if strings.TrimSpace(*aud.Material) == "" {
			v.r.errorf(RuleRequired, base+".material", "material 为空字符串（试听来源须引用 materials[].id）")
			return
		}
		if !v.materialIDs[*aud.Material] {
			v.r.errorf(RuleRef, base+".material", "REF-AUD-MAT 引用不存在的 material id %q", *aud.Material)
			return
		}
		materialKind = v.materialKinds[*aud.Material]
	}
	switch sourceKind {
	case "material_midi", "material_audio":
		if aud.Material == nil {
			v.r.errorf(RuleRequired, base+".material", "source_kind=%s 时 material 必填（⊆ materials[].id）", sourceKind)
		} else {
			resolveMaterial()
			if materialKind != "" {
				ok := false
				switch sourceKind {
				case "material_midi":
					ok = materialKind == "midi" || materialKind == "midi_or_audio"
				case "material_audio":
					ok = materialKind == "audio" || materialKind == "midi_or_audio"
				}
				if !ok {
					v.r.errorf(RuleAudition, base+".material", "E-AUD：source_kind=%s 与材料 kind=%q 不匹配（material_midi 须 midi|midi_or_audio；material_audio 须 audio|midi_or_audio）", sourceKind, materialKind)
				}
			}
		}
	case "answer_track":
		if aud.Step == nil {
			v.r.errorf(RuleRequired, base+".step", "source_kind=answer_track 时 step 必填（⊆ flow.nodes[].id；运行期按步骤定位 AnswerClip）")
		} else {
			v.validateOptionalRef(base+".step", "REF-AUD-STEP", aud.Step, v.nodeIDs, "step")
		}
	case "track":
		if aud.Track == nil {
			v.r.errorf(RuleRequired, base+".track", "source_kind=track 时 track 必填（⊆ workspace.tracks[].id）")
		} else {
			v.validateOptionalRef(base+".track", "REF-AUD-TRACK", aud.Track, v.trackIDs, "track")
		}
	default:
		// source_kind 缺失/非法：仍逐项查引用，避免级联信息丢失（诊断已在上方报出）。
		if aud.Material != nil {
			resolveMaterial()
		}
		if aud.Step != nil {
			v.validateOptionalRef(base+".step", "REF-AUD-STEP", aud.Step, v.nodeIDs, "step")
		}
		if aud.Track != nil {
			v.validateOptionalRef(base+".track", "REF-AUD-TRACK", aud.Track, v.trackIDs, "track")
		}
	}
	// 非当前 source_kind 的其余来源字段多声明 → E-AUD 混写（不静默忽略）。
	switch sourceKind {
	case "material_midi", "material_audio":
		if aud.Step != nil {
			v.r.errorf(RuleAudition, base+".step", "E-AUD：source_kind=%s 时不得声明 step（来源字段混写；四类来源互斥）", sourceKind)
		}
		if aud.Track != nil {
			v.r.errorf(RuleAudition, base+".track", "E-AUD：source_kind=%s 时不得声明 track（来源字段混写；四类来源互斥）", sourceKind)
		}
	case "answer_track":
		if aud.Material != nil {
			v.r.errorf(RuleAudition, base+".material", "E-AUD：source_kind=answer_track 时不得声明 material（来源字段混写；四类来源互斥）")
		}
		if aud.Track != nil {
			v.r.errorf(RuleAudition, base+".track", "E-AUD：source_kind=answer_track 时不得声明 track（来源字段混写；四类来源互斥）")
		}
	case "track":
		if aud.Material != nil {
			v.r.errorf(RuleAudition, base+".material", "E-AUD：source_kind=track 时不得声明 material（来源字段混写；四类来源互斥）")
		}
		if aud.Step != nil {
			v.r.errorf(RuleAudition, base+".step", "E-AUD：source_kind=track 时不得声明 step（来源字段混写；四类来源互斥）")
		}
	}
	if aud.Instrument != nil {
		v.validateOptionalRef(base+".instrument", "REF-AUD-INST", aud.Instrument, v.instrumentIDs, "instrument")
		// audio 材料不经乐器（604 S1：material_audio 出现 instrument = E 诊断）。
		if sourceKind == "material_audio" || materialKind == "audio" {
			v.r.errorf(RuleAudition, base+".instrument", "E-AUD：audio 材料试听不声明 instrument（音频源不经乐器；instrument 仅对 MIDI 源有意义）")
		}
	}
	// 试听/返听不产 wav：produces_audio_asset 恒 false（604 S1）。
	if aud.ProducesAudioAsset != nil && *aud.ProducesAudioAsset {
		v.r.errorf(RuleAudition, base+".produces_audio_asset", "E-AUD：produces_audio_asset 恒 false（试听/返听在 DAW 轨上播放，不产生 wav 资产；S2 侧车同口径）")
	}
	if aud.Chain != nil {
		v.validateOptionalRef(base+".chain", "REF-AUD-FX", aud.Chain, v.chainIDs, "chain")
	}
	// 可选小节窗口 [起,止]（1 基）。
	switch {
	case len(aud.Bars) == 0:
	case len(aud.Bars) != 2:
		v.r.errorf(RuleAudition, base+".bars", "E-AUD：bars 须为 [起,止] 两元素小节窗口（1 基；got %v）", aud.Bars)
	case aud.Bars[0] < 1:
		v.r.errorf(RuleAudition, base+".bars", "E-AUD：bars 起点须 ≥1（1 基；got %v）", aud.Bars)
	case aud.Bars[1] < aud.Bars[0]:
		v.r.errorf(RuleAudition, base+".bars", "E-AUD：bars 终点须 ≥ 起点（got %v）", aud.Bars)
	}
	if t := aud.Transport; t != nil {
		if t.Start != nil {
			if strings.TrimSpace(*t.Start) == "" {
				v.r.errorf(RuleRequired, base+".transport.start", "transport.start 为空字符串（窗口区域须引用 regions[].id 或写 null）")
			} else if !v.regionIDs[*t.Start] {
				v.r.errorf(RuleRef, base+".transport.start", "REF-AUD-REGION 引用不存在的 region id %q", *t.Start)
			}
		}
		validateOptionalEnum(v.r, base+".transport.stop", "transport.stop", t.Stop, AuditionTransportStops)
	}
	if len(aud.Switchable) == 0 {
		return
	}
	// 609-B v2：v2 起试听面缺省可切换（locks 缺省空），switchable 声明仅作备注。
	v.r.infof(RuleNote, base+".switchable", "v2 起缺省可切换（节点 locks 缺省空=乐器/效果器随时可换）；audition.switchable 声明仅作备注（fx_load 照旧解析，instrument_preset/fx_bypass 降级口径不变）")
	// switchable 须有链上下文：audition.chain；track 来源可用其 fx_chain。
	hasChainContext := aud.Chain != nil && strings.TrimSpace(*aud.Chain) != ""
	if !hasChainContext && sourceKind == "track" && aud.Track != nil && v.trackIDs[*aud.Track] {
		trackChain := v.trackFXChains[*aud.Track]
		hasChainContext = trackChain != nil && strings.TrimSpace(*trackChain) != ""
	}
	if !hasChainContext {
		v.r.errorf(RuleAudition, base+".switchable", "E-AUD：switchable 缺链上下文（声明 audition.chain；track 来源可用其 fx_chain；answer_track/material 来源须显式 chain）")
	}
	seenSwitch := map[string]bool{}
	for k := range aud.Switchable {
		sw := &aud.Switchable[k]
		swPath := fmt.Sprintf("%s.switchable[%d]", base, k)
		if strings.TrimSpace(sw.ID) == "" {
			v.r.errorf(RuleRequired, swPath+".id", "可切换项 id 必填且非空（节点内唯一）")
		} else if seenSwitch[sw.ID] {
			v.r.errorf(RuleRef, swPath+".id", "switchable id 重复: %q（节点内须唯一）", sw.ID)
		} else {
			seenSwitch[sw.ID] = true
		}
		switch {
		case strings.TrimSpace(sw.Kind) == "":
			v.r.errorf(RuleRequired, swPath+".kind", "kind 必填（v0 闭集: %s）", enumText(AuditionSwitchableKinds))
		case enumContains(AuditionSwitchableKinds, sw.Kind):
			// v0 接受：fx_load（运行期换效果器/链；S2/S4 接线）。
		case enumContains(AuditionSwitchableDeferredKinds, sw.Kind):
			v.r.warnf(RuleCheckWarn, swPath+".kind", "W-CHK：switchable.kind=%q 内核当前无对应命令（plugin_load_preset 未实现 / 无 bypass 命令），v0 仅接受 fx_load；该切换项编译期降级不生效（不冒充可用；见 584 报告 §2.2/§2.3）", sw.Kind)
		default:
			v.r.errorf(RuleSchema, swPath+".kind", "kind 枚举外取值 %q（v0 闭集: %s；instrument_preset/fx_bypass 已登记为降级 W）", sw.Kind, enumText(AuditionSwitchableKinds))
		}
		if len(sw.Options) == 0 {
			v.r.errorf(RuleRequired, swPath+".options", "options 必填且非空（可切换目标 ⊆ fx_chains[].id）")
		}
		v.checkRefs(swPath+".options", "REF-AUD-SW", sw.Options, v.chainIDs)
	}
}

// ---- 617 v3：教学流词汇（kind / auditions[] / figures[]）----

// validateNodeKind 校验节点可选教学流相位机 kind（617 v3）：缺省 nil=不声明（旧文档
// 行为不变）；非 nil 须 ∈ 8 值闭集（闭集外=E-SCHEMA，含空字符串——零声明须省略字段）。
func (v *validator) validateNodeKind(nodeBase string, n *Node) {
	validateOptionalEnum(v.r, nodeBase+".kind", "kind", n.Kind, NodeKinds)
}

// validateNodeAuditions 校验节点试听列表 auditions[]（617 v3）：
//   - 与单数 audition 同时出现 = E-SCHEMA（单数/列表互斥，歧义不允许静默取一）；
//   - 字段存在（YAML 显式 `[]`）但空列表 = E-REQ（不用时须省略整字段）；
//   - 每条沿用既有 audition 全部规则（validateAuditionAt，规则不削弱），
//     诊断路径前缀为 auditions[i]。
func (v *validator) validateNodeAuditions(nodeBase string, n *Node) {
	if n.Audition != nil && n.Auditions != nil {
		v.r.errorf(RuleSchema, nodeBase+".auditions", "audition 与 auditions 同时声明（单数/列表互斥；试听面请只写 auditions[] 或只写 audition）")
	}
	if n.Auditions == nil {
		return
	}
	if len(n.Auditions) == 0 {
		v.r.errorf(RuleRequired, nodeBase+".auditions", "auditions 存在但为空列表（须至少 1 条；不用时省略整字段）")
		return
	}
	for k := range n.Auditions {
		v.validateAuditionAt(fmt.Sprintf("%s.auditions[%d]", nodeBase, k), &n.Auditions[k])
	}
}

// validateNodeFigures 校验节点教材页图 figures[]（617 v3）：
//   - material 必填非空（E-REQ）且 ⊆ materials[].id（E-REF）；
//   - 材料 kind 须为 image（E-SCHEMA；教材页图与 show[] 谱例分工，不混用）；
//   - caption 可选（自由文本；空字符串=未声明，不设 E）。
func (v *validator) validateNodeFigures(nodeBase string, n *Node) {
	for k := range n.Figures {
		fig := &n.Figures[k]
		base := fmt.Sprintf("%s.figures[%d]", nodeBase, k)
		if strings.TrimSpace(fig.Material) == "" {
			v.r.errorf(RuleRequired, base+".material", "material 必填且非空（教材页图须引用 kind=image 的 materials[].id）")
			continue
		}
		if !v.materialIDs[fig.Material] {
			v.r.errorf(RuleRef, base+".material", "REF-FIG-MAT 引用不存在的 material id %q", fig.Material)
			continue
		}
		if kind := v.materialKinds[fig.Material]; !enumContains(FigureMaterialKinds, kind) {
			v.r.errorf(RuleSchema, base+".material", "figures[].material kind=%q 须为 image（教材页图=image 材料；谱例走 show[]，不混用）", kind)
		}
	}
}

// validateNodeAnswerSeed 校验节点 answer_seed（FIX-PRACTICE2-SEED-1）：
//   - 仅 practice2_technique / practice3_reference 合法（kind 缺省/其它= E-SCHEMA）；
//   - material 必填非空（E-REQ）且 ⊆ materials[].id（E-REF），kind 须 midi（E-SCHEMA；
//     音符来源=seed manifest 同一份参照表，音频/符号参考/页图不作为预置音符源）；
//   - clip_alias 必填非空（E-REQ）且与 workspace.regions[].locator.clip_alias 同域唯一
//     （REG-ALIAS；作业身份不得重名）；
//   - bars 必填 ≥1（E-REQ；预置区小节数，装配期换算成拍窗）。
func (v *validator) validateNodeAnswerSeed(nodeBase string, n *Node) {
	seed := n.AnswerSeed
	if seed == nil {
		return
	}
	base := nodeBase + ".answer_seed"
	switch {
	case n.Kind == nil:
		v.r.errorf(RuleSchema, base, "answer_seed 仅 practice2_technique/practice3_reference 可声明（本节点未声明 kind；不猜）")
	case *n.Kind != "practice2_technique" && *n.Kind != "practice3_reference":
		v.r.errorf(RuleSchema, base, "answer_seed 仅 practice2_technique/practice3_reference 可声明（kind=%q；其它步不预置答题轨）", *n.Kind)
	}
	switch {
	case strings.TrimSpace(seed.Material) == "":
		v.r.errorf(RuleRequired, base+".material", "material 必填且非空（预置音符来源=参照材料 id）")
	case !v.materialIDs[seed.Material]:
		v.r.errorf(RuleRef, base+".material", "REF-SEED-MAT 引用不存在的 material id %q", seed.Material)
	case v.materialKinds[seed.Material] != "midi":
		v.r.errorf(RuleSchema, base+".material", "answer_seed.material kind=%q 须为 midi（预置音符来自 MIDI 参照材料）", v.materialKinds[seed.Material])
	}
	if strings.TrimSpace(seed.ClipAlias) == "" {
		v.r.errorf(RuleRequired, base+".clip_alias", "clip_alias 必填且非空（预置片段作业身份）")
	} else {
		v.recordClipAlias(v.clipAliases, seed.ClipAlias, base+".clip_alias")
	}
	if seed.Bars < 1 {
		v.r.errorf(RuleRequired, base+".bars", "bars 须 ≥1（预置区小节数；got %d）", seed.Bars)
	}
}

// validateNodeAsks 校验节点 asks[]（题库引用或内联题面，二者恰一；id 节点内唯一）。
func (v *validator) validateNodeAsks(nodeBase string, n *Node) {
	seen := map[string]bool{}
	for k := range n.Asks {
		ask := &n.Asks[k]
		base := fmt.Sprintf("%s.asks[%d]", nodeBase, k)
		if strings.TrimSpace(ask.ID) == "" {
			v.r.errorf(RuleRequired, base+".id", "题面 id 必填且非空（节点内唯一）")
		} else if seen[ask.ID] {
			v.r.errorf(RuleRef, base+".id", "题面 id 重复: %q（节点内须唯一）", ask.ID)
		} else {
			seen[ask.ID] = true
		}
		hasRef := ask.Ref != nil && strings.TrimSpace(*ask.Ref) != ""
		hasQuestion := ask.Question != nil && strings.TrimSpace(*ask.Question) != ""
		switch {
		case ask.Ref != nil && !hasRef:
			v.r.errorf(RuleRequired, base+".ref", "题面 ref 为空字符串（题库/题面引用须非空 token 或写 null）")
		case ask.Question != nil && !hasQuestion:
			v.r.errorf(RuleRequired, base+".question", "题面 question 为空字符串（内联题面须非空）")
		}
		switch {
		case hasRef && hasQuestion:
			v.r.errorf(RuleRequired, base, "题面 ref 与 question 混写（题库引用/内联题面恰选一种）")
		case !hasRef && !hasQuestion:
			v.r.errorf(RuleRequired, base, "题面须给 ref（题库/题面引用）或 question（内联题面）之一")
		}
		// 609-B v2：ref 支持 <题源 id>#<题 id> 形态（题库区索引引用，零 IO 可校验）；
		// 不含 '#' 的 ref 维持 v1 非空 token 口径（装配期解析）。
		if hasRef && strings.Contains(*ask.Ref, "#") {
			parts := strings.Split(*ask.Ref, "#")
			if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
				v.r.errorf(RuleRef, base+".ref", "asks.ref 含 '#' 须为 <bank.sources[].id>#<题 id> 形态（恰一个 '#' 且前后皆非空；got %q）", *ask.Ref)
			} else if !v.bankSourceIDs[parts[0]] {
				v.r.errorf(RuleRef, base+".ref", "REF-ASK-BANK 题源前缀 %q 不在 bank.sources[].id（v2 题库区索引引用；登记题源或改用无 '#' 的自由 token）", parts[0])
			}
		}
		for m, opt := range ask.Options {
			if strings.TrimSpace(opt) == "" {
				v.r.errorf(RuleRequired, fmt.Sprintf("%s.options[%d]", base, m), "options 选项为空字符串")
			}
		}
	}
}

// validateNodeAnswer 校验节点 answer{grid,durations,form}（603 S1 沿用 566 词汇闭集；
// 617 v3 增 form）。
func (v *validator) validateNodeAnswer(nodeBase string, n *Node) {
	ans := n.Answer
	if ans == nil {
		return
	}
	base := nodeBase + ".answer"
	if ans.Grid != nil {
		if strings.TrimSpace(*ans.Grid) == "" {
			v.r.errorf(RuleRequired, base+".grid", "answer.grid 为空字符串（零声明须省略字段）")
		} else if !enumContains(AnswerGrids, *ans.Grid) {
			v.r.errorf(RuleSchema, base+".grid", "grid 枚举外取值 %q（v0 闭集: %s；沿用 566 词汇）", *ans.Grid, enumText(AnswerGrids))
		}
	}
	seen := map[string]bool{}
	for k, raw := range ans.Durations {
		p := fmt.Sprintf("%s.durations[%d]", base, k)
		name := strings.TrimSpace(raw)
		switch {
		case name == "":
			v.r.errorf(RuleRequired, p, "answer.durations 时值为空字符串")
		case !enumContains(AnswerDurations, name):
			v.r.errorf(RuleSchema, p, "时值枚举外取值 %q（v0 闭集: %s；沿用 566 词汇）", name, enumText(AnswerDurations))
		case seen[name]:
			v.r.errorf(RuleSchema, p, "answer.durations 时值重复: %q", name)
		default:
			seen[name] = true
		}
	}
	// 617 v3：实践一判定形态 form（4 值闭集；闭集外含空字符串=E-SCHEMA）。
	// 注：form 是 answer 子字段，「form 存在但无 answer」在结构上不可达，故不设该 E-REQ；
	// 空 answer（无 grid/durations）合法（566 口径 grid 缺省=十六分），form 不附加该限制。
	if ans.Form != nil && !enumContains(AnswerForms, *ans.Form) {
		v.r.errorf(RuleSchema, base+".form", "form 枚举外取值 %q（v3 闭集: %s；实践一判定形态，对齐 lessonjudge.MelodyForm）", *ans.Form, enumText(AnswerForms))
	}
}

// ---- L1 可选段 ----

func (v *validator) validateEvidenceRecording() {
	er := v.d.EvidenceRecording
	if er == nil {
		v.r.infof(RuleNote, "evidence_recording", "段未声明：编译期按 §4.11 保守缺省表注入并出 I（§3.1/§6.4 缺省注入逐项出 I）")
		return
	}
	validateListEnum(v.r, "evidence_recording.requested_granularity", "requested_granularity", er.RequestedGranularity, EvidenceGranularities)
	validateOptionalEnum(v.r, "evidence_recording.unknown_source", "unknown_source", er.UnknownSource, EvidenceUnknownSources)
	validateListEnum(v.r, "evidence_recording.checkpoints", "checkpoints", er.Checkpoints, EvidenceCheckpoints)
}

func (v *validator) validateSubmission() {
	s := v.d.Submission
	if s == nil {
		v.r.infof(RuleNote, "submission", "段未声明：编译期按 §4.12 缺省表注入并出 I（§3.1/§6.4 缺省注入逐项出 I）")
		return
	}
	validateOptionalEnum(v.r, "submission.on_return", "on_return", s.OnReturn, SubmissionOnReturns)
	validateListEnum(v.r, "submission.reports", "reports", s.Reports, SubmissionReports)
}

func (v *validator) validateCompletion() {
	c := v.d.Completion
	if c == nil {
		v.r.infof(RuleNote, "completion", "段未声明：编译期按 §4.13 缺省表注入并出 I（§3.1/§6.4 缺省注入逐项出 I）")
		return
	}
	v.checkRefs("completion.required_checks", "REF-COMP", c.RequiredChecks, v.checkIDs)
	v.checkRefs("completion.learning_evidence_to_record", "REF-COMP", c.LearningEvidenceToRecord, v.checkIDs)
	validateOptionalEnum(v.r, "completion.export", "export", c.Export, CompletionExports)
}

func (v *validator) validateBudget() {
	b := v.d.Budget
	if b == nil {
		return
	}
	if b.MaxTurns != nil && *b.MaxTurns < 1 {
		v.r.errorf(RuleSchema, "budget.max_turns", "max_turns 须 ≥1（got %d；null=运行时决定，R5 编译 E+显式覆盖参数）", *b.MaxTurns)
	}
	if b.MaxLLMCalls != nil && *b.MaxLLMCalls < 1 {
		v.r.errorf(RuleSchema, "budget.max_llm_calls", "max_llm_calls 须 ≥1（got %d；null=运行时决定，R5 编译 E+显式覆盖参数）", *b.MaxLLMCalls)
	}
	validateOptionalEnum(v.r, "budget.on_limit", "on_limit", b.OnLimit, BudgetOnLimits)
}

// ---- 603 S1：persona / runtime_operations ----

// validatePersona 校验顶层可选 persona（至少声明一项内容；source 为包内相对路径）。
func (v *validator) validatePersona() {
	p := v.d.Persona
	if p == nil {
		return
	}
	nonEmpty := func(s string) bool { return strings.TrimSpace(s) != "" }
	declared := nonEmpty(p.ID) || nonEmpty(p.Name) ||
		(p.Form != nil && nonEmpty(*p.Form)) || (p.Source != nil && nonEmpty(*p.Source)) ||
		(p.Style != nil && nonEmpty(*p.Style)) || (p.Greeting != nil && nonEmpty(*p.Greeting))
	if !declared {
		v.r.errorf(RuleRequired, "persona", "persona 段为空：至少声明 name/style/source/greeting/form/id 之一（否则省略整段）")
		return
	}
	if p.Form != nil && !nonEmpty(*p.Form) {
		v.r.errorf(RuleRequired, "persona.form", "persona.form 为空字符串")
	}
	if p.Style != nil && !nonEmpty(*p.Style) {
		v.r.errorf(RuleRequired, "persona.style", "persona.style 为空字符串")
	}
	if p.Greeting != nil && !nonEmpty(*p.Greeting) {
		v.r.errorf(RuleRequired, "persona.greeting", "persona.greeting 为空字符串")
	}
	if p.Source != nil {
		if !nonEmpty(*p.Source) {
			v.r.errorf(RuleRequired, "persona.source", "persona.source 为空字符串（无文件须省略字段）")
		} else if msg := validateMaterialFilePath(*p.Source); msg != "" {
			v.r.errorf(RuleMat, "persona.source", "%s", msg)
		}
	}
}

// validateRuntimeOperations 校验顶层可选 runtime_operations（603 S1；lead 裁定 B；
// 609-B v2 增 set_timing 组）：装配/换 FX/设速度拍号的确定性写命令走本段，
// 不进 CAP-BRIDGE write_boundary / LLM 写面。
// v2 规则（口径 4 + 验收尾项从严）：三条 timing 命令只属于 set_timing（出现在
// assemble_track/switch_fx 下 = E-SCHEMA），反之 set_timing 操作里出现三条以外的
// 命令（如 add_track）同样 = E-SCHEMA；set_timing 必须指向节点、不得声明 track（E-REQ）；
// set_time_signature 要求目标节点 timing.time_signature、set_tempo 要求
// timing.tempo_bpm（缺 = E-REQ）；set_time_signature_table 仅登记（表形态未启用），
// 出现 = W-CHK 降级；节点声明 timing 但无 set_timing 指向 = W-TIMING。
func (v *validator) validateRuntimeOperations() {
	ops := v.d.RuntimeOperations
	for i := range ops {
		op := &ops[i]
		base := fmt.Sprintf("runtime_operations[%d]", i)
		validateRequiredEnum(v.r, base+".kind", "kind", op.Kind, RuntimeOperationKinds)
		if len(op.Commands) == 0 {
			v.r.errorf(RuleRequired, base+".commands", "commands 必填且非空（v0 闭集: %s）", enumText(RuntimeOperationCommands))
		}
		seen := map[string]bool{}
		for k, cmd := range op.Commands {
			p := fmt.Sprintf("%s.commands[%d]", base, k)
			name := strings.TrimSpace(cmd)
			switch {
			case name == "":
				v.r.errorf(RuleRequired, p, "命令名为空字符串")
			case !enumContains(RuntimeOperationCommands, name):
				v.r.errorf(RuleSchema, p, "命令枚举外取值 %q（v0 闭集: %s；只读+transport 控制命令归 CAP-BRIDGE 闭包，不属于本段）", name, enumText(RuntimeOperationCommands))
			case seen[name]:
				v.r.errorf(RuleSchema, p, "runtime_operations.commands 重复: %q", name)
			default:
				seen[name] = true
				// 609-B v2：速度/拍号命令只属于 kind=set_timing（取值来源=节点 timing 声明）。
				if enumContains(TimingOperationCommands, name) && op.Kind != "set_timing" {
					v.r.errorf(RuleSchema, p, "命令 %q 只属于 kind=set_timing（出现在 kind=%q 下非法；速度/拍号取值在目标节点的 timing 声明上）", name, op.Kind)
				}
				// 609-B 验收尾项（lead 裁定从严，与上条对称）：set_timing 操作里混入
				// 装配/换 FX 命令 = E-SCHEMA（书写错误，不静默接受）。
				if op.Kind == "set_timing" && !enumContains(TimingOperationCommands, name) {
					v.r.errorf(RuleSchema, p, "kind=set_timing 的命令须 ∈ set_timing 专属闭集（%s）；命令 %q 属装配/换 FX，不得混入设速度/拍号操作", enumText(TimingOperationCommands), name)
				}
			}
		}
		v.validateOptionalRef(base+".node", "REF-OP-NODE", op.Node, v.nodeIDs, "node")
		v.validateOptionalRef(base+".track", "REF-OP-TRACK", op.Track, v.trackIDs, "track")
		if op.Kind != "set_timing" {
			continue
		}
		if op.Node == nil || strings.TrimSpace(*op.Node) == "" {
			v.r.errorf(RuleRequired, base+".node", "kind=set_timing 必须指向节点（timing 取值来源=flow.nodes[].timing 声明）")
		}
		if op.Track != nil {
			v.r.errorf(RuleRequired, base+".track", "kind=set_timing 不得声明 track（设速度/拍号是工程计量写，不针对轨）")
		}
		if op.Node == nil || strings.TrimSpace(*op.Node) == "" {
			continue
		}
		t := v.nodeTiming[*op.Node]
		for _, cmd := range op.Commands {
			switch strings.TrimSpace(cmd) {
			case "set_time_signature":
				if t == nil || t.TimeSignature == nil {
					v.r.errorf(RuleRequired, base+".commands", "set_time_signature 要求目标节点 %q 声明 timing.time_signature（取值来源缺失）", *op.Node)
				}
			case "set_tempo":
				if t == nil || t.TempoBPM == nil {
					v.r.errorf(RuleRequired, base+".commands", "set_tempo 要求目标节点 %q 声明 timing.tempo_bpm（取值来源缺失）", *op.Node)
				}
			case "set_time_signature_table":
				v.r.warnf(RuleCheckWarn, base+".commands", "W-CHK：set_time_signature_table 仅登记（表形态未启用，compile_tables.go 登记≠启用）；出现即降级，不冒充可用")
			}
		}
	}
	// W-TIMING：节点声明了 timing 但没有指向它的 set_timing 操作（按 flow 文档序遍历，
	// 诊断顺序确定）。
	if v.d.Flow != nil {
		for j := range v.d.Flow.Nodes {
			n := &v.d.Flow.Nodes[j]
			if n.Timing == nil || n.ID == "" {
				continue
			}
			targeted := false
			for i := range ops {
				if ops[i].Kind == "set_timing" && ops[i].Node != nil && strings.TrimSpace(*ops[i].Node) != "" && *ops[i].Node == n.ID {
					targeted = true
					break
				}
			}
			if !targeted {
				v.r.warnf(RuleTiming, fmt.Sprintf("flow.nodes[%d].timing", j), "W-TIMING：节点 %q 声明了 timing 但没有指向它的 set_timing 操作（登记未消费；删除声明或补 set_time_signature/set_tempo 操作）", n.ID)
			}
		}
	}
	if len(ops) > 0 {
		v.r.infof(RuleNote, "runtime_operations", "runtime_operations 共 %d 条：装配/换 FX 的确定性 runtime 操作，不进 CAP-BRIDGE write_boundary / LLM 写面（lead 裁定 B；编译期 S2 消费）", len(ops))
	}
}

// ==== R5：tempo/budget 编译就绪判定（fail-closed，不注入缺省）====

// CompileOverrides 是编译期显式覆盖参数（R5=A 的"或显式覆盖参数"落点）。
// nil 表示未提供该覆盖；编译入口须把命令行/用户问清后的值传进来。
type CompileOverrides struct {
	TempoBPM    *float64
	MaxTurns    *int
	MaxLLMCalls *int
}

// ValidateCompileReadiness 执行 R5 编译就绪判定（契约 §5.2 W-BUDGET / §6.4 缺项表）：
//   - tempo_bpm 为 null/未声明且无显式覆盖参数 → E（不注入缺省，诊断可行动）；
//   - budget.max_turns / max_llm_calls 为 null/未声明且无显式覆盖参数 → E（同上）；
//   - 提供了覆盖参数时补写该值并出 I（"使用显式覆盖参数"），不产生缺省注入 W。
//
// 该入口与源校验（Validate）分离：设计期允许显式 null（§4.6/§4.14），
// 编译前必须调用本函数（W01-B 编译入口），未通过即拒绝编译。
func ValidateCompileReadiness(d *Design, ov CompileOverrides) *Report {
	r := newReport()
	if d == nil {
		r.errorf(RuleSchema, "", "设计源为空（nil）")
		return r
	}
	if d.SchemaVersion != SchemaVersionLegameDesign {
		r.errorf(RuleSchema, "schema_version", "schema_version %q 不是乐局设计源（%q），不参与乐局编译（R2：启用判定在项目包元数据）", d.SchemaVersion, SchemaVersionLegameDesign)
		return r
	}

	var srcTempo *float64
	if d.Workspace != nil && d.Workspace.Timing != nil {
		srcTempo = d.Workspace.Timing.TempoBPM
	}
	switch {
	case ov.TempoBPM != nil:
		if !isValidTempo(*ov.TempoBPM) {
			r.errorf(RuleSchema, "workspace.timing.tempo_bpm", "覆盖参数 tempo 须为 >0 的有限数（got %v）", *ov.TempoBPM)
		} else if srcTempo == nil {
			r.infof(RuleNote, "workspace.timing.tempo_bpm", "R5：设计源未声明 tempo_bpm，使用显式覆盖参数 %v（不注入缺省）", *ov.TempoBPM)
		}
	case srcTempo == nil:
		r.errorf(RuleBudget, "workspace.timing.tempo_bpm", "R5=A fail-closed：tempo_bpm 缺失（null/未声明）且无显式覆盖参数；不注入缺省——请补写设计源或显式传入 tempo 覆盖参数（用户/LLM 问清后填）")
	}

	var srcTurns, srcCalls *int
	if d.Budget != nil {
		srcTurns = d.Budget.MaxTurns
		srcCalls = d.Budget.MaxLLMCalls
	}
	checkR5Int(r, "budget.max_turns", srcTurns, ov.MaxTurns, "轮次预算")
	checkR5Int(r, "budget.max_llm_calls", srcCalls, ov.MaxLLMCalls, "LLM 调用预算")
	return r
}

func checkR5Int(r *Report, rulePath string, src, ov *int, label string) {
	switch {
	case ov != nil:
		if *ov < 1 {
			r.errorf(RuleSchema, rulePath, "覆盖参数 %s 须 ≥1（got %d）", label, *ov)
		} else if src == nil {
			r.infof(RuleNote, rulePath, "R5：设计源未声明 %s，使用显式覆盖参数 %d（不注入缺省）", label, *ov)
		}
	case src == nil:
		r.errorf(RuleBudget, rulePath, "R5=A fail-closed：%s 缺失（null/未声明）且无显式覆盖参数；不注入缺省——请补写设计源或显式传入覆盖参数（用户/LLM 问清后填）", label)
	}
}

// ==== 603 S1：显式 IO 的设计期资产检查入口（ValidateAssetFiles）====
//
// 与 Parse/Validate 的边界（包注释已声明）：Parse/Validate 零 IO，只做格式与语义；
// 本入口提供设计期检查器用的“文件存在性 + preset sha 对账”，不由 Parse 自动调用。
// 编译期 MAT-FILE 收口仍在 compile.go（S2 之前的既有路径），本入口不替代它。

// ValidateAssetFiles 检查设计源声明的包内文件是否存在（603 S1；零写）：
//   - materials[].file（非 null；text/image/symbolic/midi/audio 全 kind 通用）；
//   - instruments[].preset_file、fx_chains[].slots[].preset_file；
//   - instruments[].soundfont（613-C：采样器音色库 .sf2/.sf3）；
//   - persona.source；
//   - 声明了 preset_sha256 的文件做 sha256 对账（不匹配→E-MAT）。
//
// sourceDir=设计源 YAML 所在目录（包根）。调用方应先 Parse/Validate（本入口不做路径
// 合法性/引用完整性校验，只做 IO 存在性与哈希对账；诊断规则=E-MAT MAT-FILE）。
// 缺失不阻断设计期编辑（设计期允许未备料：file:null 已由 W-MAT 披露），但显式调用
// 检查器时须 fail-closed 如实报 E，不得静默。
func ValidateAssetFiles(d *Design, sourceDir string) *Report {
	r := newReport()
	if d == nil {
		r.errorf(RuleSchema, "", "设计源为空（nil）")
		return r
	}
	if d.SchemaVersion != SchemaVersionLegameDesign {
		r.errorf(RuleSchema, "schema_version", "schema_version %q 不是乐局设计源（%q），不做资产检查", d.SchemaVersion, SchemaVersionLegameDesign)
		return r
	}

	// checkFile 做存在性/常规文件检查；sha 非 nil 时核对 hash（形态合法性已由
	// Parse/Validate 校验，此处仅在形态合法时对账）。
	checkFile := func(rulePath string, file *string, sha *string) {
		if file == nil || strings.TrimSpace(*file) == "" {
			return
		}
		abs := filepath.Join(sourceDir, filepath.FromSlash(*file))
		info, err := os.Stat(abs)
		if err != nil {
			r.errorf(RuleMat, rulePath, "MAT-FILE：文件缺失/不可读（%s，相对设计源目录；装配期须随包）: %v", *file, err)
			return
		}
		if info.IsDir() {
			r.errorf(RuleMat, rulePath, "MAT-FILE：期望文件、实为目录（%s）", *file)
			return
		}
		if sha == nil || !presetSHA256Pattern.MatchString(*sha) {
			return
		}
		data, readErr := os.ReadFile(abs)
		if readErr != nil {
			r.errorf(RuleMat, rulePath, "MAT-FILE：文件不可读（%s）: %v", *file, readErr)
			return
		}
		sum := sha256.Sum256(data)
		actual := hex.EncodeToString(sum[:])
		if actual != *sha {
			r.errorf(RuleMat, rulePath, "MAT-FILE：preset_sha256 不符（声明 %s，实际 %s；文件已变更，须更新声明或还原文件）", *sha, actual)
		}
	}

	for i := range d.Materials {
		checkFile(fmt.Sprintf("materials[%d].file", i), d.Materials[i].File, nil)
	}
	// 609-B v2：题库区题源文件存在性。
	if d.Bank != nil {
		for i := range d.Bank.Sources {
			if strings.TrimSpace(d.Bank.Sources[i].File) == "" {
				continue // 空值已由 Validate 报 E-REQ
			}
			f := d.Bank.Sources[i].File
			checkFile(fmt.Sprintf("bank.sources[%d].file", i), &f, nil)
		}
	}
	for i := range d.Instruments {
		checkFile(fmt.Sprintf("instruments[%d].preset_file", i), d.Instruments[i].PresetFile, d.Instruments[i].PresetSHA256)
		// 613-C：采样器音色库文件存在性（形态/扩展名已由 Validate 校验）。
		checkFile(fmt.Sprintf("instruments[%d].soundfont", i), d.Instruments[i].SoundFont, nil)
		// 609-B v2：路径形态的 plugin 引用查存在（本机标识 token 不查，无法从设计源定位）。
		if isPluginPathRef(d.Instruments[i].Plugin) {
			p := d.Instruments[i].Plugin
			checkFile(fmt.Sprintf("instruments[%d].plugin", i), &p, nil)
		}
		// 609-B v2：params 含 '/' 的字符串值按包内文件引用查存在（键排序，顺序确定）。
		if len(d.Instruments[i].Params) > 0 {
			keys := make([]string, 0, len(d.Instruments[i].Params))
			for k := range d.Instruments[i].Params {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, key := range keys {
				node := d.Instruments[i].Params[key]
				for node.Kind == yaml.AliasNode {
					node = *node.Alias
				}
				if node.Tag != "!!str" {
					continue
				}
				var s string
				if err := node.Decode(&s); err != nil || !strings.Contains(s, "/") {
					continue
				}
				sv := s
				checkFile(fmt.Sprintf("instruments[%d].params.%s", i, key), &sv, nil)
			}
		}
	}
	for i := range d.FXChains {
		for k := range d.FXChains[i].Slots {
			checkFile(fmt.Sprintf("fx_chains[%d].slots[%d].preset_file", i, k), d.FXChains[i].Slots[k].PresetFile, d.FXChains[i].Slots[k].PresetSHA256)
			// 609-B v2：槽位 plugin 的路径形态引用查存在。
			if isPluginPathRef(d.FXChains[i].Slots[k].Plugin) {
				p := d.FXChains[i].Slots[k].Plugin
				checkFile(fmt.Sprintf("fx_chains[%d].slots[%d].plugin", i, k), &p, nil)
			}
		}
	}
	if d.Persona != nil {
		checkFile("persona.source", d.Persona.Source, nil)
	}
	return r
}
