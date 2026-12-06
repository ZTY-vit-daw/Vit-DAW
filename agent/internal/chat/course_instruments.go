package chat

// 613-D COURSE-INSTRUMENT-DEFAULTS-1：课程默认音色从 Surge XT 切换到
// Juicy SF + GeneralUser GS（用户 2026-12-03 耳听裁定，见
// coord/decisions/2026-12-03-instrument-default-timbres-ruling.md）。
//
// 课程链路（材料试听 / 答题轨返听）不再使用 Surge XT：
//   - 默认乐器 = Juicy SF（随包 vst3/juicysfplugin.vst3）+ GeneralUser GS
//     （随包 soundfonts/GeneralUser-GS.sf2）+ bank 0 / preset 2（Electric Grand Piano）；
//   - 节奏例 ref（前缀 `rhythm-`，含 v1 别名 v2 与后续新增）→ **bank 128 / preset 16
//     （Power 原声鼓组）**；其余 MIDI 材料 → bank 0 / preset 2。用户 2026-12-05 裁定
//     「这种课程，当然是用原声鼓」（coord/decisions/2026-12-05-rhythm-acoustic-drums-ruling.md），
//     取代 613-D 的 0/12 Marimba；lead 2026-12-04 的前缀口径继续沿用（不要精确清单）；
//     `sanshilipu-first-two-phrases-rhythm`（实践三参照节奏）暂不扩，保持默认钢琴（待裁定）；
//   - 808/909 电子鼓（bank 128 / preset 25）只在 courseDrumKitRegistry 登记，不消费；
//   - 打拍子目标 Wood Block（0/115）只登记：内核 click 是引擎 ClickNode、命令面
//     只有开关，换采样需另开内核 C++ 卡（见 coord/runs/613-D-.../CLICK-RECON.md）。
//
// 资源解析沿用 613-C 口径（课例包根 → <exe>/resources/，dev 可显式设
// VIT_DAW_RESOURCES_ROOT 覆盖随包资源根）；应用链复用 613-C 的通用口
// resolveSoundFontPathInRoots / applySoundFont（不改 613-C 语义）：
//   get_plugin_state → PatchSoundFontPath → set_plugin_state（校验 bytes/readback）
//   → plugin_list_programs 首项非 Preset N → set_plugin_param bank/preset。
//
// 失败 = 端点 fail-honest（不回落 Surge、不静音播放）：缺插件/音色库 = 422（消息列
// 课例包根与随包资源根两处候选）；装载/校验/参数失败 = 503；全部在 play 之前失败。

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"vit-daw-agent/internal/auditionnode"
)

const (
	// courseInstrumentPluginRel 是课程默认乐器插件（611 随包布局：resources/vst3/…）。
	courseInstrumentPluginRel = "vst3/juicysfplugin.vst3"
	// courseInstrumentSoundFontRel 是课程默认采样器音色库（611 随包布局）。
	courseInstrumentSoundFontRel = "soundfonts/GeneralUser-GS.sf2"
	// courseInstrumentBank 是课程默认音色的 bank（GeneralUser GS bank 0 = 旋律音色）。
	courseInstrumentBank = 0
	// courseDefaultPreset 是默认钢琴音色号（0/2 Electric Grand Piano，用户裁定「钢琴 03」）。
	courseDefaultPreset = 2
	// courseRhythmBank 是节奏例默认音色的 bank（GeneralUser GS bank 128 = 鼓组/打击乐；
	// 用户 2026-12-05 裁定「原声鼓」，与 courseDrumKitRegistry 的 Power 同一 SF2 bank）。
	courseRhythmBank = 128
	// courseRhythmPreset 是节奏例默认音色号（128/16 Power 原声鼓组；用户 2026-12-05
	// 裁定，取代 613-D 的 0/12 Marimba）。808/909（128/25）不用、只登记。
	courseRhythmPreset = 16
	// courseRhythmRefPrefix 是节奏例材料 ref 前缀（lead 2026-12-04 裁定：按前缀映射
	// 节奏音色（2026-12-05 起=Power 鼓组 128/16），覆盖 v1 别名与后续新增，不用精确
	// 清单；`sanshilipu-first-two-phrases-rhythm` 不以该前缀开头，保持默认钢琴）。
	courseRhythmRefPrefix = "rhythm-"
	// juiceSFBankParamID / juiceSFProgramParamID 是 Juicy SF 3.1.0 的 bank / 音色号
	// 自动化参数 id（613 选定实测与 613-B 烟测同口径；参数面为归一值 + 显示值）。
	juiceSFBankParamID    = "3016252"
	juiceSFProgramParamID = "1167385311"
	// courseInstrumentCommandTimeoutMs 是课程乐器装配类外挂插件命令超时（与试听装载同量级）。
	courseInstrumentCommandTimeoutMs = 120_000
	// courseInstrumentErrNotFound / courseInstrumentErrLoadFailed 是课程默认乐器的两个
	// 稳定失败码（缺随包资源 / 装配或装载失败）。
	courseInstrumentErrNotFound   = "course_instrument_not_found"
	courseInstrumentErrLoadFailed = "course_instrument_load_failed"
)

// courseInstrumentDefinition 是一条课程默认乐器声明（随包相对路径 + bank/preset）。
type courseInstrumentDefinition struct {
	Name         string
	PluginRel    string
	SoundFontRel string
	Bank         int
	Preset       int
}

// coursePresetRef 是登记档（打拍子目标/未消费鼓组；Power 128/16 已由 rhythm-* 消费）。
type coursePresetRef struct {
	Name   string
	Bank   int
	Preset int
}

// courseDrumKit 是 GeneralUser GS bank 128 的鼓组登记（unit2 不消费；后续乐局用）。
type courseDrumKit = coursePresetRef

var (
	// courseDefaultInstrument 是课程默认乐器：Juicy SF + GeneralUser GS 的 0/2
	// Electric Grand Piano（knowledge 旋律例、答题轨返听、其余 MIDI 材料）。
	courseDefaultInstrument = courseInstrumentDefinition{
		Name:         "默认钢琴（Electric Grand Piano）",
		PluginRel:    courseInstrumentPluginRel,
		SoundFontRel: courseInstrumentSoundFontRel,
		Bank:         courseInstrumentBank,
		Preset:       courseDefaultPreset,
	}
	// courseDrumKitRegistry 是鼓组登记。GeneralUser GS bank 128：16 = Power（标准参考，
	// 2026-12-05 用户裁定后由 `rhythm-*` 消费）、25 = 808/909（流行，只登记不消费）。
	courseDrumKitRegistry = []courseDrumKit{
		{Name: "Power", Bank: 128, Preset: 16},
		{Name: "808/909", Bank: 128, Preset: 25},
	}
	// courseClickPreset 是打拍子目标音色（0/115 Wood Block，用户裁定「节奏例 01 是木鱼」）。
	// 613-D 只登记不消费：内核 click 是引擎 ClickNode（非插件轨、命令面只有开关），
	// 换采样/音色需另开内核 C++ 卡，见 CLICK-RECON.md。
	courseClickPreset = coursePresetRef{Name: "Wood Block", Bank: 0, Preset: 115}
)

// courseInstrumentForRef 返回一个课程材料 ref 对应的默认乐器：ref 前缀 `rhythm-`
// （含 v1 别名 `rhythm-short-long`/`rhythm-syncopation` 与后续新增节奏材料）→
// bank 128 / preset 16（Power 原声鼓组，用户 2026-12-05 裁定），其余 → 默认钢琴 0/2；
// ref 大小写/空白不敏感（与 courseAuditionKey 同口径）。
func courseInstrumentForRef(ref string) courseInstrumentDefinition {
	instrument := courseDefaultInstrument
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(ref)), courseRhythmRefPrefix) {
		instrument.Bank = courseRhythmBank
		instrument.Preset = courseRhythmPreset
		instrument.Name = "节奏例默认音色（Power 原声鼓组）"
	}
	return instrument
}

// courseInstrumentParams 把乐器声明的 bank/preset 转成 613-C 参数面（整数按显示值下发）。
func courseInstrumentParams(instrument courseInstrumentDefinition) map[string]float64 {
	return map[string]float64{
		juiceSFBankParamID:    float64(instrument.Bank),
		juiceSFProgramParamID: float64(instrument.Preset),
	}
}

// courseLessonRootFromSource 从课程材料文件路径推出课例包根：向上找名为 assets 的
// 祖先目录，其父目录即课例包根（课程材料资产按 <包根>/assets/{midi,wav} 布局；
// 613-C 的课例包根同理）。文件路径不可解析/无 assets 祖先 = 空（不猜）。
func courseLessonRootFromSource(filePath string) string {
	if strings.TrimSpace(filePath) == "" {
		return ""
	}
	absolute, err := filepath.Abs(filePath)
	if err != nil {
		return ""
	}
	for dir := filepath.Dir(absolute); ; dir = filepath.Dir(dir) {
		if strings.EqualFold(filepath.Base(dir), "assets") {
			return filepath.Dir(dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
	}
}

// courseResourceRoots 返回课程默认乐器的两处资源根：课例包根（课程材料来源推出；
// 答题轨返听没有材料文件=空）→ 随包资源根（<exe>/resources/，dev 可用 env 覆盖）。
func (s *Server) courseResourceRoots(sourceFilePath string) bundledResourceRoots {
	return bundledResourceRoots{
		LessonRoot:    courseLessonRootFromSource(sourceFilePath),
		ResourcesRoot: s.soundFontResourcesRootPath(),
	}
}

// resolvedCourseInstrument 是一次课程默认乐器的解析结果（零内核写；播放前解析）。
type resolvedCourseInstrument struct {
	Definition   courseInstrumentDefinition
	PluginAbs    string
	SoundFontAbs string
	Roots        bundledResourceRoots
	Params       map[string]float64
}

// resolveCourseResource 在课程两处资源根下解析一件随包资源（插件/音色库）；找不到 =
// 422 稳定失败码并列出两处候选（不猜、不回落）。
func (s *Server) resolveCourseResource(roots bundledResourceRoots, relPath, label, noun string, allowedExts []string, code string, allowDir bool) (string, error) {
	if err := validateBundledRelPath(relPath, noun, allowedExts); err != nil {
		return "", newSoundFontRunError(http.StatusUnprocessableEntity, code,
			"%s声明非法：%v（%q）", label, err, relPath)
	}
	candidates := roots.candidates(relPath)
	if absolute, ok := findBundledResource(candidates, allowDir); ok {
		return absolute, nil
	}
	lessonCandidate, resourcesCandidate := roots.candidateDisplay(relPath)
	return "", newSoundFontRunError(http.StatusUnprocessableEntity, code,
		"%s文件不存在：声明 %q；候选1(课例包根)=%s；候选2(随包资源根)=%s",
		label, relPath, lessonCandidate, resourcesCandidate)
}

// resolveCourseInstrument 解析一次课程默认乐器（ref 决定钢琴/鼓组音色号）：插件
// 与音色库两件随包资源都在播放前解析，缺任何一件=失败且零内核命令。
func (s *Server) resolveCourseInstrument(sourceFilePath, ref string) (*resolvedCourseInstrument, error) {
	instrument := courseInstrumentForRef(ref)
	roots := s.courseResourceRoots(sourceFilePath)
	pluginAbs, err := s.resolveCourseResource(roots, instrument.PluginRel, "课程默认插件", "插件",
		[]string{"vst3"}, courseInstrumentErrNotFound, true)
	if err != nil {
		return nil, err
	}
	soundFontAbs, err := s.resolveCourseResource(roots, instrument.SoundFontRel, "课程默认音色库", "音色库",
		[]string{"sf2", "sf3"}, soundFontErrNotFound, false)
	if err != nil {
		return nil, err
	}
	return &resolvedCourseInstrument{
		Definition:   instrument,
		PluginAbs:    pluginAbs,
		SoundFontAbs: soundFontAbs,
		Roots:        roots,
		Params:       courseInstrumentParams(instrument),
	}, nil
}

// mountCourseInstrument 在已装配轨上按随包绝对路径挂课程乐器（rack_add_node 的
// plugin_path 形态：611 随包插件不在内核默认扫描路径，按路径装载是产品路径）。
func (s *Server) mountCourseInstrument(
	ctx context.Context,
	send func(ctx context.Context, cmd map[string]any) (map[string]any, error),
	trackID, pluginAbsPath string,
) (string, error) {
	if strings.TrimSpace(trackID) == "" {
		return "", newSoundFontRunError(http.StatusInternalServerError, courseInstrumentErrLoadFailed,
			"课程乐器装配缺 track_id（乐器未装载到轨上；不静默）")
	}
	if strings.TrimSpace(pluginAbsPath) == "" {
		return "", newSoundFontRunError(http.StatusInternalServerError, courseInstrumentErrLoadFailed,
			"课程乐器装配缺插件路径（随包资源未解析；不猜）")
	}
	if send == nil {
		return "", newSoundFontRunError(http.StatusServiceUnavailable, auditionnode.CodeKernelUnavailable,
			"内核发送缝未接（rack_add_node），课程乐器装载不可用")
	}
	reply, err := send(ctx, map[string]any{
		"cmd": "rack_add_node", "track_id": trackID, "plugin_path": pluginAbsPath,
		"auto_connect": true, "x": 0, "y": 0,
		"command_timeout_ms": courseInstrumentCommandTimeoutMs,
	})
	if err != nil {
		return "", newSoundFontRunError(http.StatusServiceUnavailable, courseInstrumentErrLoadFailed,
			"课程乐器 rack_add_node 发送失败: %v", err)
	}
	if reply == nil {
		return "", newSoundFontRunError(http.StatusServiceUnavailable, courseInstrumentErrLoadFailed,
			"课程乐器 rack_add_node 无回执")
	}
	if status, _ := reply["status"].(string); strings.EqualFold(status, "error") {
		code, _ := reply["code"].(string)
		message, _ := reply["message"].(string)
		if strings.TrimSpace(message) == "" {
			message = code
		}
		return "", newSoundFontRunError(http.StatusServiceUnavailable, courseInstrumentErrLoadFailed,
			"课程乐器 rack_add_node 内核拒绝: %s", message)
	}
	pluginID := firstStringFromMap(reply, "plugin_id", "node_id")
	if strings.TrimSpace(pluginID) == "" {
		return "", newSoundFontRunError(http.StatusServiceUnavailable, courseInstrumentErrLoadFailed,
			"课程乐器 rack_add_node 回执无 plugin_id（插件未就绪）")
	}
	return pluginID, nil
}

// writeCourseAuditionSoundFontError 输出课程材料试听的默认乐器失败（422/503 + 失败码
// + 中文消息；不回落 Surge、不静音播放）。
func writeCourseAuditionSoundFontError(w http.ResponseWriter, err error) {
	var soundFontErr *soundFontRunError
	if errors.As(err, &soundFontErr) {
		writeCourseAuditionError(w, soundFontErr.status, soundFontErr.code, soundFontErr.message)
		return
	}
	writeCourseAuditionError(w, http.StatusConflict, "course_instrument_failed",
		"课程默认乐器装配失败："+err.Error())
}
