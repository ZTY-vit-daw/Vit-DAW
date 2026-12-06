package chat

// 613-C INSTRUMENT-WIRING-1：设计源乐器带音色库（instruments[].soundfont）时的
// 运行时接线。只在乐器声明了 soundfont 时启用；缺省 = 不动插件状态（旧行为不变）。
//
// 流程（材料轨装配 / 已有轨补挂乐器之后、播放之前）：
//  1. 路径解析（resolveMaterialTarget 内先做，失败零内核写）：设计源相对路径 →
//     课例包根（工程包模式=<package>/legame；显式侧车模式=侧车目录，同 S3b 资产
//     基准）；找不到再 <可执行文件目录>/resources/<同一相对路径>（611 随包布局）；
//     两处都没有 = 失败并列出两处候选（不猜）。
//  2. get_plugin_state → pluginstate.PatchSoundFontPath → set_plugin_state。同一
//     (插件引用, 音色库绝对路径) 的 get/patch 只做一次：补丁后的状态串进进程内
//     缓存，键含两者规范化路径与文件 mtime；文件变化 → 缓存失效重取。set 每个
//     插件实例仍执行（新实例必须有状态）。
//  3. 载入校验：轮询 plugin_list_programs，首项不是 "Preset N" 形态 = 音色库真
//     载入；一直是 "Preset N" = 失败（不静默回退、不静音继续播）。
//  4. set_plugin_param 应用声明里的数值参数（bank / 音色号等；键=内核参数标识，
//     内核找不到时按参数显示名精确匹配一次；重名=不可猜→失败）。
// 任一步失败 = 该乐器装载失败，端点返回错误（非 200），不进入播放。
//
// 失败码：soundfont_not_found（422，路径解析）/ soundfont_load_failed（503，状态
// 补丁、载入校验、参数应用任一失败）。完整消息带步骤名，不吞错。

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"vit-daw-agent/internal/auditionnode"
	"vit-daw-agent/internal/pluginstate"
	"vit-daw-agent/internal/projectpackage"
)

const (
	// soundFontCommandTimeoutMs 是外挂插件状态/程序/参数命令超时（与试听装载同量级）。
	soundFontCommandTimeoutMs = 120_000
	// soundFontErrNotFound / soundFontErrLoadFailed 是 soundfont 接线的两个失败码。
	soundFontErrNotFound   = "soundfont_not_found"
	soundFontErrLoadFailed = "soundfont_load_failed"
)

// 程序列表轮询节奏（包级变量：零栈测试可缩短；生产 250ms × 最长 3s）。
var (
	soundFontProgramPollInterval = 250 * time.Millisecond
	soundFontProgramWaitTimeout  = 3 * time.Second
)

// soundFontFactoryPresetName 是「音色库未载入」的工厂预设名形态（Preset N）。
var soundFontFactoryPresetName = regexp.MustCompile(`^Preset \d+$`)

// soundFontRunError 是音色库接线的可映射错误（HTTP 状态 + 稳定失败码 + 中文消息）。
type soundFontRunError struct {
	status  int
	code    string
	message string
}

func (e *soundFontRunError) Error() string {
	if e == nil {
		return ""
	}
	return e.code + ": " + e.message
}

func newSoundFontRunError(status int, code, format string, args ...any) *soundFontRunError {
	return &soundFontRunError{status: status, code: code, message: fmt.Sprintf(format, args...)}
}

// soundFontLoadReceipt 是一次音色库装载回执（诊断面：soundfont_loaded /
// program_name_sample / 缓存命中）。
type soundFontLoadReceipt struct {
	Loaded            bool
	ProgramNameSample string
	AbsPath           string
	CacheHit          bool
	Commands          []string
}

// soundFontCacheKey 是进程内补丁缓存键：插件引用（路径形态时=规范化绝对路径）+
// 插件文件 mtime + 音色库规范化绝对路径 + 音色库 mtime。仅进程内，不落盘。
type soundFontCacheKey struct {
	PluginRef        string
	PluginModTime    int64
	SoundFontPath    string
	SoundFontModTime int64
}

// legameLessonRoot 返回设计源包根（课例包根）：
//   - 工程包模式：<project package>/legame（设计源树随包目录）；
//   - 显式侧车模式：侧车文件所在目录（与 S3b 侧车资产解析基准一致）。
func legameLessonRoot(loaded *projectpackage.LegameAuditionPlanResult) string {
	if loaded == nil {
		return ""
	}
	if dir := strings.TrimSpace(loaded.PackageDir); dir != "" {
		return filepath.Join(dir, projectpackage.LegameDirName)
	}
	if planPath := strings.TrimSpace(loaded.PlanPath); planPath != "" {
		return filepath.Dir(planPath)
	}
	return ""
}

// validateSoundFontRelPath 校验侧车携带的音色库相对路径（设计期已由
// legamedesign MAT-PATH + 扩展名校验；运行时对可能被手改的侧车再做一次 fail-closed）。
func validateSoundFontRelPath(rel string) error {
	return validateBundledRelPath(rel, "音色库", []string{"sf2", "sf3"})
}

// validateBundledRelPath 校验随包资源相对路径（613-D 通用抽象，613-C 音色库语义/消息
// 逐字不变）：POSIX 斜杠、非绝对、无 '..' 段、扩展名 ∈ allowedExts（小写不含点）。
// noun 只用于错误消息（如「音色库」「插件」）。
func validateBundledRelPath(rel, noun string, allowedExts []string) error {
	if strings.TrimSpace(rel) == "" {
		return fmt.Errorf("%s相对路径为空", noun)
	}
	if strings.Contains(rel, "\\") {
		return fmt.Errorf("%s相对路径不得含反斜杠（须 POSIX 斜杠）", noun)
	}
	if strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, "//") {
		return fmt.Errorf("%s相对路径不得为绝对路径", noun)
	}
	if len(rel) >= 2 && rel[1] == ':' {
		return fmt.Errorf("%s相对路径不得含 Windows 盘符", noun)
	}
	for _, segment := range strings.Split(rel, "/") {
		if segment == ".." {
			return fmt.Errorf("%s相对路径不得含 '..' 段（禁止越出包根）", noun)
		}
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(rel)), ".")
	for _, allowed := range allowedExts {
		if ext == allowed {
			return nil
		}
	}
	display := make([]string, 0, len(allowedExts))
	for _, allowed := range allowedExts {
		display = append(display, "."+allowed)
	}
	return fmt.Errorf("%s文件扩展名须为 %s（got %q）", noun, strings.Join(display, "/"), filepath.Ext(rel))
}

// bundledResourceRoots 是一次「随包资源」解析的两处根（613-C 语义；613-D 课程路径复用）：
//   - LessonRoot：课例包根（设计源包根/课程材料包根；不可得=空）；
//   - ResourcesRoot：随包资源根 <可执行文件目录>/resources（dev 可用
//     VIT_DAW_RESOURCES_ROOT 显式覆盖；产品路径不变）。
type bundledResourceRoots struct {
	LessonRoot    string
	ResourcesRoot string
}

// roots 返回去重后的搜索根（课例包根 → 随包资源根；空根跳过）。
func (r bundledResourceRoots) roots() []string {
	roots := make([]string, 0, 2)
	add := func(root string) {
		if strings.TrimSpace(root) == "" {
			return
		}
		for _, existing := range roots {
			if existing == root {
				return
			}
		}
		roots = append(roots, root)
	}
	add(r.LessonRoot)
	add(r.ResourcesRoot)
	return roots
}

// candidates 返回随包相对路径在两处根下的候选（去重、保持顺序；空根跳过）。
func (r bundledResourceRoots) candidates(relPath string) []string {
	candidates := make([]string, 0, 2)
	for _, root := range r.roots() {
		candidate := filepath.Join(root, filepath.FromSlash(relPath))
		duplicate := false
		for _, existing := range candidates {
			if existing == candidate {
				duplicate = true
				break
			}
		}
		if !duplicate {
			candidates = append(candidates, candidate)
		}
	}
	return candidates
}

// findBundledResource 在候选中找已存在的随包资源（零内核写、零猜）。allowDir=true 时
// 目录也算命中（Windows VST3 可为目录 bundle）；音色库等资产文件须为普通文件。
func findBundledResource(candidates []string, allowDir bool) (string, bool) {
	for _, candidate := range candidates {
		absolute, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		info, statErr := os.Stat(absolute)
		if statErr != nil {
			continue
		}
		if info.IsDir() && !allowDir {
			continue
		}
		return filepath.Clean(absolute), true
	}
	return "", false
}

// displayCandidates 把候选转成回显形态（正斜杠，稳定顺序）。
func displayCandidates(candidates []string) []string {
	display := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		display = append(display, filepath.ToSlash(candidate))
	}
	return display
}

// candidateDisplay 按「候选1(课例包根)/候选2(随包资源根)」两个根位返回回显
// （缺位=占位说明；两处同根时说明，不隐去根位）。
func (r bundledResourceRoots) candidateDisplay(relPath string) (string, string) {
	lesson := "（无可用课例包根）"
	resources := "（无可用随包资源根）"
	if strings.TrimSpace(r.LessonRoot) != "" {
		lesson = filepath.ToSlash(filepath.Join(r.LessonRoot, filepath.FromSlash(relPath)))
	}
	if strings.TrimSpace(r.ResourcesRoot) != "" {
		resources = filepath.ToSlash(filepath.Join(r.ResourcesRoot, filepath.FromSlash(relPath)))
	}
	if lesson == resources {
		resources = resources + "（与课例包根同一位置）"
	}
	return lesson, resources
}

// twoCandidateMessage 按「候选1(课例包根)/候选2(随包资源根)」口径组织两处候选
// （缺位时给占位说明，不隐去根位）。
func twoCandidateMessage(display []string) (string, string) {
	first := "（无可用课例包根）"
	second := "（无可用随包资源根）"
	if len(display) > 0 {
		first = display[0]
	}
	if len(display) > 1 {
		second = display[1]
	}
	return first, second
}

// soundFontResourcesRootPath 返回随包资源根：<可执行文件目录>/resources（611 布局
// 例：resources/vst3/juicysfplugin.vst3、resources/soundfonts/GeneralUser-GS.sf2）。
// Server 字段可注入（测试/运维）优先；其次 dev 覆盖 env VIT_DAW_RESOURCES_ROOT
// （仅显式设置时生效；未设置=产品路径不变）；空则按 os.Executable() 解析。
func (s *Server) soundFontResourcesRootPath() string {
	if s != nil && strings.TrimSpace(s.soundFontResourcesRoot) != "" {
		return s.soundFontResourcesRoot
	}
	if devRoot := strings.TrimSpace(os.Getenv("VIT_DAW_RESOURCES_ROOT")); devRoot != "" {
		return devRoot
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(exe), "resources")
}

// soundFontRoots 返回一次音色库解析的两处根（课例包根 → 随包资源根）。
func (s *Server) soundFontRoots(loaded *projectpackage.LegameAuditionPlanResult) bundledResourceRoots {
	return bundledResourceRoots{
		LessonRoot:    legameLessonRoot(loaded),
		ResourcesRoot: s.soundFontResourcesRootPath(),
	}
}

// resolveSoundFontPath 把设计源相对路径解析为已存在的音色库绝对路径；两处都没有
// = 失败并给出两处候选（不猜）。
func (s *Server) resolveSoundFontPath(loaded *projectpackage.LegameAuditionPlanResult, relPath string) (string, error) {
	return s.resolveSoundFontPathInRoots(s.soundFontRoots(loaded), relPath)
}

// resolveSoundFontPathInRoots 是不依赖 LegameAuditionPlanResult 的通用解析口
// （613-D 课程路径复用；613-C 语义不变）。
func (s *Server) resolveSoundFontPathInRoots(roots bundledResourceRoots, relPath string) (string, error) {
	if err := validateSoundFontRelPath(relPath); err != nil {
		return "", newSoundFontRunError(http.StatusUnprocessableEntity, soundFontErrNotFound,
			"音色库声明非法：%v（设计源 %q）", err, relPath)
	}
	candidates := roots.candidates(relPath)
	if absolute, ok := findBundledResource(candidates, false); ok {
		return absolute, nil
	}
	display := displayCandidates(candidates)
	first, second := twoCandidateMessage(display)
	return "", newSoundFontRunError(http.StatusUnprocessableEntity, soundFontErrNotFound,
		"音色库文件不存在：设计源声明 %q；候选1(课例包根)=%s；候选2(随包资源根)=%s",
		relPath, first, second)
}

// canonicalCachePath 规范化缓存键路径（Windows 大小写不敏感 → 统一小写）。
func canonicalCachePath(path string) string {
	cleaned := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		return strings.ToLower(cleaned)
	}
	return cleaned
}

// soundFontPatchCacheKey 构造补丁缓存键：插件引用（路径形态时按课例包根/随包资源
// 根定位文件并取 mtime）+ 音色库绝对路径 + 音色库 mtime。
func (s *Server) soundFontPatchCacheKey(loaded *projectpackage.LegameAuditionPlanResult, pluginRef, sfAbsPath string) soundFontCacheKey {
	return s.soundFontPatchCacheKeyInRoots(s.soundFontRoots(loaded), pluginRef, sfAbsPath)
}

// soundFontPatchCacheKeyInRoots 是不依赖 LegameAuditionPlanResult 的通用缓存键
// （613-D 课程路径复用；613-C 语义不变）。
func (s *Server) soundFontPatchCacheKeyInRoots(roots bundledResourceRoots, pluginRef, sfAbsPath string) soundFontCacheKey {
	key := soundFontCacheKey{
		PluginRef:     canonicalCachePath(pluginRef),
		SoundFontPath: canonicalCachePath(sfAbsPath),
	}
	if info, err := os.Stat(sfAbsPath); err == nil {
		key.SoundFontModTime = info.ModTime().UnixNano()
	}
	// 路径形态的插件引用（613-D/611 随包布局）也进缓存键：路径与 mtime 双要素。
	if soundFontPluginRefIsPath(pluginRef) {
		for _, candidate := range roots.candidates(pluginRef) {
			absolute, err := filepath.Abs(candidate)
			if err != nil {
				continue
			}
			info, statErr := os.Stat(absolute)
			if statErr != nil {
				continue
			}
			key.PluginRef = canonicalCachePath(absolute)
			key.PluginModTime = info.ModTime().UnixNano()
			break
		}
	}
	return key
}

// soundFontPluginRefIsPath 报告插件引用是否为路径形态（与 legamedesign 同判别：
// 含 '/' 或以 .vst3 结尾；本机标识 token 按原串进缓存键）。
func soundFontPluginRefIsPath(pluginRef string) bool {
	trimmed := strings.TrimSpace(pluginRef)
	return strings.Contains(trimmed, "/") || strings.HasSuffix(strings.ToLower(trimmed), ".vst3")
}

// soundFontCacheLookup 读取进程内补丁缓存。
func (s *Server) soundFontCacheLookup(key soundFontCacheKey) (string, bool) {
	if s == nil {
		return "", false
	}
	s.soundFontCacheMu.Lock()
	defer s.soundFontCacheMu.Unlock()
	patched, ok := s.soundFontCache[key]
	return patched, ok
}

// soundFontCacheStore 写入进程内补丁缓存（仅进程内，不落盘）。
func (s *Server) soundFontCacheStore(key soundFontCacheKey, patched string) {
	if s == nil {
		return
	}
	s.soundFontCacheMu.Lock()
	defer s.soundFontCacheMu.Unlock()
	if s.soundFontCache == nil {
		s.soundFontCache = map[soundFontCacheKey]string{}
	}
	s.soundFontCache[key] = patched
}

// sendSoundFontKernel 发一条音色库接线命令并做最小回执校验（status=error → 失败）。
func (s *Server) sendSoundFontKernel(ctx context.Context, send func(ctx context.Context, cmd map[string]any) (map[string]any, error), command map[string]any, label string) (map[string]any, error) {
	if send == nil {
		return nil, newSoundFontRunError(http.StatusServiceUnavailable, auditionnode.CodeKernelUnavailable,
			"内核发送缝未接（%s），音色库装载不可用", label)
	}
	reply, err := send(ctx, command)
	if err != nil {
		return nil, newSoundFontRunError(http.StatusServiceUnavailable, auditionnode.CodeKernelUnavailable,
			"%s 发送失败: %v", label, err)
	}
	if reply == nil {
		return nil, newSoundFontRunError(http.StatusServiceUnavailable, auditionnode.CodeKernelUnavailable,
			"%s 无回执", label)
	}
	if status, _ := reply["status"].(string); strings.EqualFold(status, "error") {
		code, _ := reply["code"].(string)
		message, _ := reply["message"].(string)
		if strings.TrimSpace(message) == "" {
			message = code
		}
		return nil, newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
			"%s 内核拒绝: %s", label, message)
	}
	return reply, nil
}

// soundFontIntValue 读取回执里的整数值（JSON 解码后可能是 float64/int/int64）。
func soundFontIntValue(value any) (int64, bool) {
	switch typed := value.(type) {
	case float64:
		return int64(typed), true
	case int:
		return int64(typed), true
	case int64:
		return typed, true
	default:
		return 0, false
	}
}

// applyInstrumentSoundFont 把设计源音色库写入插件状态、校验真的载入、再应用声明
// 的数值参数。返回回执；任一步失败返回 soundFontRunError（不静默回退）。
func (s *Server) applyInstrumentSoundFont(
	ctx context.Context,
	send func(ctx context.Context, cmd map[string]any) (map[string]any, error),
	loaded *projectpackage.LegameAuditionPlanResult,
	trackID, pluginID, pluginRef, soundFontAbsPath string,
	params map[string]float64,
) (*soundFontLoadReceipt, error) {
	return s.applySoundFont(ctx, send, s.soundFontRoots(loaded), trackID, pluginID, pluginRef, soundFontAbsPath, params)
}

// applySoundFont 是不依赖 LegameAuditionPlanResult 的通用应用口（613-D 课程路径复用；
// 613-C 语义不变）：get_plugin_state → 补丁 → set_plugin_state（校验 bytes/readback）
// → plugin_list_programs 首项非 Preset N → set_plugin_param。任一步失败=失败回执。
func (s *Server) applySoundFont(
	ctx context.Context,
	send func(ctx context.Context, cmd map[string]any) (map[string]any, error),
	roots bundledResourceRoots,
	trackID, pluginID, pluginRef, soundFontAbsPath string,
	params map[string]float64,
) (*soundFontLoadReceipt, error) {
	if strings.TrimSpace(trackID) == "" || strings.TrimSpace(pluginID) == "" {
		return nil, newSoundFontRunError(http.StatusInternalServerError, soundFontErrLoadFailed,
			"音色库接线缺 track_id/plugin_id（乐器未装载到轨上；不静默）")
	}
	receipt := &soundFontLoadReceipt{AbsPath: soundFontAbsPath}
	cacheKey := s.soundFontPatchCacheKeyInRoots(roots, pluginRef, soundFontAbsPath)

	patchedState, cacheHit, err := s.soundFontPatchedState(ctx, send, trackID, pluginID, cacheKey, soundFontAbsPath)
	if err != nil {
		return nil, err
	}
	receipt.CacheHit = cacheHit
	if cacheHit {
		receipt.Commands = append(receipt.Commands, "get_plugin_state(cache_hit)")
	} else {
		receipt.Commands = append(receipt.Commands, "get_plugin_state")
	}
	patchedBytes, decodeErr := pluginstate.DecodeJUCEBase64(patchedState)
	if decodeErr != nil {
		return nil, newSoundFontRunError(http.StatusInternalServerError, soundFontErrLoadFailed,
			"补丁后的状态串无法按 JUCE MemoryBlock base64 解码: %v", decodeErr)
	}

	setReply, err := s.sendSoundFontKernel(ctx, send, map[string]any{
		"cmd": "set_plugin_state", "track_id": trackID, "plugin_id": pluginID,
		"state_base64": patchedState, "command_timeout_ms": soundFontCommandTimeoutMs,
	}, "set_plugin_state")
	if err != nil {
		return nil, err
	}
	applied, appliedOK := soundFontIntValue(setReply["bytes_applied"])
	if !appliedOK || applied != int64(len(patchedBytes)) {
		return nil, newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
			"set_plugin_state 回执 bytes_applied=%v 与补丁长度 %d 不符（状态可能被截断，不静默）",
			setReply["bytes_applied"], len(patchedBytes))
	}
	if readback, ok := soundFontIntValue(setReply["readback_size_bytes"]); !ok || readback <= 0 {
		return nil, newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
			"set_plugin_state 回执 readback_size_bytes=%v 缺失/为 0（插件可能拒绝状态块）",
			setReply["readback_size_bytes"])
	}
	receipt.Commands = append(receipt.Commands, "set_plugin_state")

	programName, err := s.soundFontPollProgramName(ctx, send, pluginID)
	if err != nil {
		return nil, err
	}
	receipt.Commands = append(receipt.Commands, "plugin_list_programs")
	if soundFontFactoryPresetName.MatchString(programName) {
		return nil, newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
			"音色库未载入：plugin_list_programs 首项仍为 %q（Preset N 形态；状态已写但插件没加载音色库）", programName)
	}
	receipt.Loaded = true
	receipt.ProgramNameSample = programName

	if err := s.soundFontApplyParams(ctx, send, trackID, pluginID, params); err != nil {
		return nil, err
	}
	if len(params) > 0 {
		receipt.Commands = append(receipt.Commands, "set_plugin_param")
	}
	return receipt, nil
}

// soundFontPatchedState 返回补丁后的状态串（缓存命中则不 get/patch）。
func (s *Server) soundFontPatchedState(
	ctx context.Context,
	send func(ctx context.Context, cmd map[string]any) (map[string]any, error),
	trackID, pluginID string,
	cacheKey soundFontCacheKey,
	soundFontAbsPath string,
) (string, bool, error) {
	if cached, ok := s.soundFontCacheLookup(cacheKey); ok {
		return cached, true, nil
	}
	reply, err := s.sendSoundFontKernel(ctx, send, map[string]any{
		"cmd": "get_plugin_state", "track_id": trackID, "plugin_id": pluginID,
		"command_timeout_ms": soundFontCommandTimeoutMs,
	}, "get_plugin_state")
	if err != nil {
		return "", false, err
	}
	if encoding, _ := reply["state_encoding"].(string); strings.TrimSpace(encoding) != "" && encoding != "juce-memoryblock-base64" {
		return "", false, newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
			"get_plugin_state 返回 state_encoding=%q（期望 juce-memoryblock-base64）", encoding)
	}
	stateBase64, _ := reply["state_base64"].(string)
	if strings.TrimSpace(stateBase64) == "" {
		return "", false, newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
			"get_plugin_state 未返回 state_base64（插件状态不可读；不猜）")
	}
	patched, patchErr := pluginstate.PatchSoundFontPath(stateBase64, soundFontAbsPath)
	if patchErr != nil {
		return "", false, newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
			"音色库状态补丁失败（插件状态布局不受支持；不猜）: %v", patchErr)
	}
	s.soundFontCacheStore(cacheKey, patched)
	return patched, false, nil
}

// soundFontPollProgramName 轮询 plugin_list_programs 直到首项不是 "Preset N" 形态
// （音色库真载入）或超时；返回最后一次观察到的首项名（可能仍是 Preset N，由
// 调用方判定失败）。
func (s *Server) soundFontPollProgramName(ctx context.Context, send func(ctx context.Context, cmd map[string]any) (map[string]any, error), pluginID string) (string, error) {
	deadline := time.Now().Add(soundFontProgramWaitTimeout)
	var lastFirst string
	var lastErr error
	for {
		reply, err := s.sendSoundFontKernel(ctx, send, map[string]any{
			"cmd": "plugin_list_programs", "plugin_id": pluginID,
			"command_timeout_ms": soundFontCommandTimeoutMs,
		}, "plugin_list_programs")
		if err != nil {
			lastErr = err
		} else {
			first, nameErr := firstProgramNameFromReply(reply)
			if nameErr != nil {
				lastErr = nameErr
			} else if !soundFontFactoryPresetName.MatchString(first) {
				return first, nil
			} else {
				lastFirst = first
				lastErr = nil
			}
		}
		if !time.Now().Before(deadline) {
			break
		}
		select {
		case <-ctx.Done():
			return "", newSoundFontRunError(http.StatusServiceUnavailable, auditionnode.CodeKernelUnavailable,
				"音色库载入校验被取消: %v", ctx.Err())
		case <-time.After(soundFontProgramPollInterval):
		}
	}
	if lastFirst != "" {
		return lastFirst, nil
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
		"plugin_list_programs 在 %v 内没有返回程序名（无法校验音色库载入）", soundFontProgramWaitTimeout)
}

// firstProgramNameFromReply 取 plugin_list_programs 回执首项程序名。
func firstProgramNameFromReply(reply map[string]any) (string, error) {
	if programs, ok := reply["programs"].([]any); ok {
		for _, row := range programs {
			entry, ok := row.(map[string]any)
			if !ok {
				continue
			}
			if name, _ := entry["name"].(string); strings.TrimSpace(name) != "" {
				return name, nil
			}
		}
	}
	for _, key := range []string{"program_names", "names"} {
		rows, _ := reply[key].([]any)
		for _, row := range rows {
			if name, ok := row.(string); ok && strings.TrimSpace(name) != "" {
				return name, nil
			}
		}
	}
	return "", newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
		"plugin_list_programs 回执没有程序名（插件无程序列表或参数面不支持）")
}

// soundFontApplyParams 应用乐器声明的数值参数（bank/音色号等）：先按内核参数标识
// 直接设；找不到时按参数显示名精确匹配一次（重名=不可猜→失败）。
//
// 取值口径：整数（如 bank 0 / program 2）按 value_text 下发（插件把显示文本换算成
// 归一值；Juicy SF 的 bank/preset 参数面是 0..1 归一、显示值是 GM 编号，613-B 烟测
// 同口径）；非整数按原始数值 value 下发。value_text 被内核拒绝时回退原始数值一次。
func (s *Server) soundFontApplyParams(ctx context.Context, send func(ctx context.Context, cmd map[string]any) (map[string]any, error), trackID, pluginID string, params map[string]float64) error {
	if len(params) == 0 {
		return nil
	}
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var names map[string]string
	setValue := func(paramID string, value float64) error {
		command := map[string]any{
			"cmd": "set_plugin_param", "track_id": trackID, "plugin_id": pluginID,
			"param_id": paramID, "confirmed": true,
			"command_timeout_ms": soundFontCommandTimeoutMs,
		}
		integral := !math.IsNaN(value) && !math.IsInf(value, 0) && value == math.Trunc(value)
		if integral {
			command["value_text"] = strconv.FormatFloat(value, 'f', 0, 64)
			if _, err := s.sendSoundFontKernel(ctx, send, command, "set_plugin_param"); err == nil {
				return nil
			}
			delete(command, "value_text")
		}
		command["value"] = value
		_, err := s.sendSoundFontKernel(ctx, send, command, "set_plugin_param")
		return err
	}
	for _, key := range keys {
		paramID := strings.TrimSpace(key)
		if paramID == "" {
			return newSoundFontRunError(http.StatusInternalServerError, soundFontErrLoadFailed, "乐器参数名为空（不猜）")
		}
		if err := setValue(paramID, params[key]); err == nil {
			continue
		}
		if names == nil {
			resolvedNames, nameErr := s.soundFontParameterNames(ctx, send, trackID, pluginID)
			if nameErr != nil {
				return nameErr
			}
			names = resolvedNames
		}
		resolved, ok := names[strings.ToLower(paramID)]
		if !ok {
			return newSoundFontRunError(http.StatusServiceUnavailable, soundFontErrLoadFailed,
				"乐器参数 %q 不可应用：内核按参数标识找不到，且参数显示名无唯一精确匹配（不猜）", paramID)
		}
		if err := setValue(resolved, params[key]); err != nil {
			return err
		}
	}
	return nil
}

// soundFontParameterNames 读取插件参数表并构造 显示名小写 → 参数标识 索引
// （同名重复项删除，避免按名猜参）。
func (s *Server) soundFontParameterNames(ctx context.Context, send func(ctx context.Context, cmd map[string]any) (map[string]any, error), trackID, pluginID string) (map[string]string, error) {
	reply, err := s.sendSoundFontKernel(ctx, send, map[string]any{
		"cmd": "get_plugin_parameters", "track_id": trackID, "plugin_id": pluginID,
		"command_timeout_ms": soundFontCommandTimeoutMs,
	}, "get_plugin_parameters")
	if err != nil {
		return nil, err
	}
	rows, _ := reply["parameters"].([]any)
	names := make(map[string]string, len(rows))
	duplicates := map[string]bool{}
	for _, row := range rows {
		entry, ok := row.(map[string]any)
		if !ok {
			continue
		}
		name, _ := entry["name"].(string)
		paramID, _ := entry["param_id"].(string)
		if strings.TrimSpace(name) == "" || strings.TrimSpace(paramID) == "" {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(name))
		if _, exists := names[key]; exists {
			duplicates[key] = true
			continue
		}
		names[key] = paramID
	}
	for key := range duplicates {
		delete(names, key)
	}
	return names, nil
}

// writeLegameAuditionSoundFontError 输出音色库接线失败（422/503 + 中文消息）。
func writeLegameAuditionSoundFontError(w http.ResponseWriter, err error) {
	var soundFontErr *soundFontRunError
	if errors.As(err, &soundFontErr) {
		writeLegameAuditionError(w, soundFontErr.status, soundFontErr.code, soundFontErr.message)
		return
	}
	writeLegameAuditionKernelError(w, err)
}
