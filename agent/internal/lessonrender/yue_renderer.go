package lessonrender

// FIX-S19-YUE2-SINGLE-1：S19 成曲「YuE2 单版」生成器（lessonrun.SongRenderer 生产
// 实现）。学员八小节 notes（引擎已从答题三/S18 窗口实读）→ genapi.YuePrepareRequest
// （Score→ABC、器乐 recipe、style 自动）→ YueGenerateInstrumentalTwoStage（provider
// yue-local；pass1→transfer→pass2）→ 一条 wav 拷进 versions seq 目录 → 实测回执
// （sha256/时长/NON-SILENCE）。
//
// 边界：
//   - 不改 genapi provider 配置（provider id/yue-local、E:/AI/YuE2 与 result path 均
//     由用户 genapi_providers.json 决定；本文件只读复用）；
//   - 单版：YuE2 只给一条；失败 fail-honest（yue_* / versions_cancelled 错误码），
//     不伪造第二条、不回落旧 A/B MIDI 渲染；
//   - 取消：ctx 取消（versions/cancel 端点或请求断连）→ 映射 versions_cancelled；
//   - 旧 kernel 两版渲染路径（NewRenderer/RenderPair）保留仅测试，生产装配不再使用。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"vit-daw-agent/internal/genapi"
	"vit-daw-agent/internal/lessonrun"
)

// YueRendererProviderID 是 S19 生成使用的 genapi provider id（用户配置既有条目）。
const YueRendererProviderID = "yue-local"

// YueRenderer 是 lessonrun.SongRenderer 的生产实现；函数字段可在测试里替换
// （零进程：不真正调用 genapi / 不真正拉起引擎）。
type YueRenderer struct {
	ProviderID     string
	FindProvider   func(id string) (genapi.ProviderConfig, string, error)
	EnsureEngine   func(ctx context.Context, cfg genapi.ProviderConfig) (*genapi.EngineHandle, error)
	PrepareRequest func(req genapi.GenerationRequest, opts genapi.YuePrepareOptions) (genapi.YuePrepareResult, error)
	Generate       func(ctx context.Context, cfg genapi.ProviderConfig, req genapi.GenerationRequest, opts genapi.YueTwoStageOptions) (*genapi.YueTwoStageResult, error)
}

// NewYueRenderer 构造生产实现（genapi 真调用：provider 配置 + 引擎按需拉起 +
// YuePrepare + 两段生成）。
func NewYueRenderer() *YueRenderer {
	return &YueRenderer{
		ProviderID:     YueRendererProviderID,
		FindProvider:   genapi.FindProvider,
		EnsureEngine:   genapi.EnsureYueEngine,
		PrepareRequest: genapi.YuePrepareRequest,
		Generate:       genapi.YueGenerateInstrumentalTwoStage,
	}
}

var _ lessonrun.SongRenderer = (*YueRenderer)(nil)

// Identity 是生成路由身份（指纹输入 + status timbre 披露）。
func (r *YueRenderer) Identity() lessonrun.VersionTimbre {
	providerID := strings.TrimSpace(r.ProviderID)
	if providerID == "" {
		providerID = YueRendererProviderID
	}
	return lessonrun.VersionTimbre{
		Kind:       lessonrun.VersionsTimbreYueKind,
		PresetID:   providerID,
		PresetName: "YuE2 · 学员八小节生成（单版）",
	}
}

// classifyEnsureError 把引擎按需拉起/就绪等待失败映射成闭集错误码：取消/超时
// 沿用生成语境；其余（配置缺 engine 块/进程早退/ready 超时）=yue 不可用（503）。
func classifyEnsureError(ctx context.Context, provider genapi.ProviderConfig, err error) *lessonrun.Error {
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return yueError(lessonrun.ErrCodeVersionsCancelled, "S19 生成已取消（YuE2 启动/就绪等待中止）")
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return yueError(lessonrun.ErrCodeYueTimeout, "S19 生成超时（YuE2 启动/就绪等待超时）: %v", err)
	}
	command := ""
	if provider.Engine != nil {
		command = provider.Engine.Command
	}
	return yueError(lessonrun.ErrCodeYueEngineUnavailable,
		"YuE2 未运行且自动启动失败（provider %q，engine.command=%q，base_url=%s）: %v；请检查 E:/AI/YuE2 部署与引擎日志",
		provider.ID, command, provider.BaseURL, err)
}

// yueError 构造 lessonrun 闭集错误（yue_* / versions_cancelled）。
func yueError(code, format string, args ...any) *lessonrun.Error {
	return &lessonrun.Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// classifyYueError 把 genapi/上下文失败映射成本包闭集错误码（fail-honest，不猜成功）。
func classifyYueError(ctx context.Context, err error) *lessonrun.Error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return yueError(lessonrun.ErrCodeVersionsCancelled, "S19 生成已取消（YuE2 两段生成中止；未产出音频）")
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return yueError(lessonrun.ErrCodeYueTimeout, "S19 生成超时（YuE2 两段生成未在预算内完成）: %v", err)
	}
	var ge *genapi.Error
	if errors.As(err, &ge) {
		switch ge.Class {
		case genapi.ClassTimeoutError:
			return yueError(lessonrun.ErrCodeYueTimeout, "S19 生成超时（YuE2 %s）: %v", ge.Class, err)
		case genapi.ClassNetworkError, genapi.ClassConfigError, genapi.ClassNotFoundError, genapi.ClassAuthError:
			return yueError(lessonrun.ErrCodeYueEngineUnavailable, "YuE2 不可用（请确认 E:/AI/YuE2 已启动、provider %q 配置正确）: %v", YueRendererProviderID, err)
		case genapi.ClassParseError, genapi.ClassUnsupportedFormat:
			return yueError(lessonrun.ErrCodeYueParseError, "YuE2 回执/产物不可解析: %v", err)
		default:
			return yueError(lessonrun.ErrCodeYueGenerationFailed, "YuE2 生成失败（%s）: %v", ge.Class, err)
		}
	}
	return yueError(lessonrun.ErrCodeYueGenerationFailed, "YuE2 生成失败: %v", err)
}

// GenerateSong 实现 lessonrun.SongRenderer：一条生成音频落到 req.OutputDir 并实测。
func (r *YueRenderer) GenerateSong(ctx context.Context, req lessonrun.SongRenderRequest) (lessonrun.RenderedVersion, error) {
	if len(req.Notes) == 0 {
		return lessonrun.RenderedVersion{}, yueError(lessonrun.ErrCodeVersionsSourceEmpty, "答题三/S18 窗口没有音符（没有可交给 YuE2 的八小节内容）")
	}
	if strings.TrimSpace(req.OutputDir) == "" {
		return lessonrun.RenderedVersion{}, yueError(lessonrun.ErrCodeInvalidInput, "S19 生成缺少输出目录")
	}
	providerID := strings.TrimSpace(r.ProviderID)
	if providerID == "" {
		providerID = YueRendererProviderID
	}
	findProvider := r.FindProvider
	if findProvider == nil {
		findProvider = genapi.FindProvider
	}
	provider, configPath, err := findProvider(providerID)
	if err != nil {
		return lessonrun.RenderedVersion{}, yueError(lessonrun.ErrCodeYueEngineUnavailable,
			"genapi provider %q 不可用（检查 %s）: %v", providerID, configPath, err)
	}
	// FIX-S19-YUE2-SERVICING-1：YuE2 没在跑时按 provider 的 engine 块自动拉起
	// （E:/AI/YuE2/engine/yue-server.exe + args/working_dir；ready 轮询 8087，
	// ready_timeout_seconds=300）；用户不再需要手动 start_engine.ps1。已在跑=
	// External 复用（不接管别人起的进程）。起不来才 503 yue_engine_unavailable。
	var engineHandle *genapi.EngineHandle
	if provider.Engine != nil && strings.TrimSpace(provider.Engine.Command) != "" {
		ensure := r.EnsureEngine
		if ensure == nil {
			ensure = genapi.EnsureYueEngine
		}
		handle, ensureErr := ensure(ctx, provider)
		if ensureErr != nil {
			return lessonrun.RenderedVersion{}, classifyEnsureError(ctx, provider, ensureErr)
		}
		engineHandle = handle
	}

	// score → ABC 的输入面（学员音符 + 拍号/速度；Key 缺省 C，风格走器乐 recipe）。
	score := &genapi.YueScoreInput{
		Notes:       make([]genapi.YueNote, 0, len(req.Notes)),
		Numerator:   req.MeterNum,
		Denominator: req.MeterDen,
		TempoBPM:    req.TempoBPM,
		Key:         "C",
		Title:       "学员八小节（S19 成曲生成）",
	}
	for _, note := range req.Notes {
		score.Notes = append(score.Notes, genapi.YueNote{Pitch: note.Pitch, Start: note.Start, Length: note.Duration})
	}
	prepare := r.PrepareRequest
	if prepare == nil {
		prepare = genapi.YuePrepareRequest
	}
	prepared, err := prepare(genapi.GenerationRequest{
		Instrumental: true,
		TempoBPM:     req.TempoBPM,
		Prompt:       "学员八小节旋律，简洁器乐改编",
	}, genapi.YuePrepareOptions{Score: score, UserPrompt: "学员八小节旋律，简洁器乐改编"})
	if err != nil {
		return lessonrun.RenderedVersion{}, classifyYueError(ctx, err)
	}

	generate := r.Generate
	if generate == nil {
		generate = genapi.YueGenerateInstrumentalTwoStage
	}
	twoStage, err := generate(ctx, provider, prepared.Request, genapi.YueTwoStageOptions{})
	if err != nil {
		return lessonrun.RenderedVersion{}, classifyYueError(ctx, err)
	}
	var final *genapi.Result
	if twoStage != nil {
		final = twoStage.Final()
	}
	if final == nil {
		return lessonrun.RenderedVersion{}, yueError(lessonrun.ErrCodeYueGenerationFailed, "YuE2 两段生成未返回最终版本（pass2 缺失）")
	}

	// 取最终音频产物（pass2 的 WAV；优先 wav，其次任一 audio）。
	artifact, ok := pickAudioArtifact(final.Artifacts)
	if !ok {
		return lessonrun.RenderedVersion{}, yueError(lessonrun.ErrCodeYueParseError,
			"YuE2 job %s 未返回音频产物（artifacts=%d）", final.TaskID, len(final.Artifacts))
	}
	dest := filepath.Join(req.OutputDir, "yue_generated"+audioExt(artifact.Format, artifact.LocalPath))
	if err := copyFile(artifact.LocalPath, dest); err != nil {
		return lessonrun.RenderedVersion{}, yueError(lessonrun.ErrCodeYueGenerationFailed,
			"YuE2 产物复制到工程资产失败（%s → %s）: %v", artifact.LocalPath, dest, err)
	}
	if err := writeYueReceipt(req.OutputDir, provider, engineHandle, prepared, twoStage, artifact, dest); err != nil {
		// 回执写失败不掩盖音频；但如实记录在返回错误（fail-honest：产品在场但证据缺）。
		return lessonrun.RenderedVersion{}, yueError(lessonrun.ErrCodeYueGenerationFailed, "YuE2 生成回执写入失败: %v", err)
	}

	stats, statErr := decodeWavStats(dest)
	if statErr != nil {
		return lessonrun.RenderedVersion{}, yueError(lessonrun.ErrCodeYueParseError,
			"YuE2 产物不是可解析的 PCM wav（%s）: %v", dest, statErr)
	}
	sum, err := fileSHA256Hex(dest)
	if err != nil {
		return lessonrun.RenderedVersion{}, yueError(lessonrun.ErrCodeYueGenerationFailed, "YuE2 产物哈希失败: %v", err)
	}
	return lessonrun.RenderedVersion{
		NonSilent:       !isSilent(stats),
		PeakAbs:         stats.PeakAbs,
		RMSAbs:          stats.RMSAbs,
		DurationSeconds: stats.DurationSeconds,
		SHA256:          sum,
		AudioFilePath:   dest,
	}, nil
}

// pickAudioArtifact 选最终音频产物（wav 优先；kind=audio）。
func pickAudioArtifact(artifacts []genapi.Artifact) (genapi.Artifact, bool) {
	var fallback genapi.Artifact
	hasFallback := false
	for _, artifact := range artifacts {
		if artifact.Kind != "audio" || strings.TrimSpace(artifact.LocalPath) == "" {
			continue
		}
		if strings.EqualFold(artifact.Format, "wav") || strings.HasSuffix(strings.ToLower(artifact.LocalPath), ".wav") {
			return artifact, true
		}
		if !hasFallback {
			fallback, hasFallback = artifact, true
		}
	}
	return fallback, hasFallback
}

// audioExt 返回产物扩展名（wav/其它按产物格式；缺省 .wav）。
func audioExt(format, localPath string) string {
	for _, candidate := range []string{format, filepath.Ext(localPath)} {
		trimmed := strings.TrimSpace(strings.TrimPrefix(strings.ToLower(candidate), "."))
		if trimmed != "" {
			return "." + trimmed
		}
	}
	return ".wav"
}

// copyFile 复制产物（versions 资产自包含，不依赖 genapi 缓存目录后续清理）。
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

// fileSHA256Hex 返回文件 sha256（小写十六进制）。
func fileSHA256Hex(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// writeYueReceipt 写生成取证回执（task id/actions/style/ABC 长度/产物来源），
// 供真栈复核时延与失败面；不含密钥。
func writeYueReceipt(dir string, provider genapi.ProviderConfig, engine *genapi.EngineHandle, prepared genapi.YuePrepareResult, twoStage *genapi.YueTwoStageResult, artifact genapi.Artifact, dest string) error {
	receipt := map[string]any{
		"provider":   provider.ID,
		"dialect":    provider.Dialect,
		"model":      provider.Model,
		"actions":    prepared.Actions,
		"dispatched": prepared.Dispatched,
		"final_task_id": "",
		"artifact": map[string]any{
			"kind": artifact.Kind, "format": artifact.Format,
			"source_local_path": artifact.LocalPath, "bytes": artifact.Bytes,
			"project_asset_path": dest,
		},
		"generated_abc_chars": len([]rune(prepared.Request.ABC)),
	}
	if engine != nil {
		receipt["engine"] = map[string]any{
			"external": engine.External, "pid": engine.PID, "base_url": engine.BaseURL,
			"command": engine.Command, "ready_after_ms": engine.ReadyAfter.Milliseconds(),
		}
	}
	if twoStage != nil {
		receipt["final_task_id"] = twoStage.Final().TaskID
		receipt["two_stage"] = twoStage.ReceiptMap(provider)
	}
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "yue_receipt.json"), append(data, '\n'), 0o600)
}
