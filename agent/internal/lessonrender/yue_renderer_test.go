package lessonrender

// FIX-S19-YUE2-SINGLE-1：YuE2 单版生成器（lessonrun.SongRenderer 生产实现）的零进程测试。
// 全部 genapi 调用用函数字段替身（不启动 YuE2、不发网络请求）：验证 score→prepare→
// 两段生成→产物拷贝/实测/回执，以及失败映射（yue_engine_unavailable/timeout/
// cancelled/parse/generation）。

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/genapi"
	"vit-daw-agent/internal/lessonrun"
)

// fakeYueDeps 组装一个可控的 YueRenderer（genapi 零真实调用）。
func fakeYueDeps(t *testing.T, artifacts []genapi.Artifact, genErr error) (*YueRenderer, *int) {
	t.Helper()
	preparedCalls := 0
	renderer := &YueRenderer{
		ProviderID: "yue-local",
		FindProvider: func(id string) (genapi.ProviderConfig, string, error) {
			return genapi.ProviderConfig{ID: id, Dialect: "yue_local", BaseURL: "http://127.0.0.1:8087"}, "/tmp/genapi_providers.json", nil
		},
		PrepareRequest: func(req genapi.GenerationRequest, opts genapi.YuePrepareOptions) (genapi.YuePrepareResult, error) {
			preparedCalls++
			if opts.Score == nil || len(opts.Score.Notes) == 0 {
				t.Fatalf("prepare 必须收到 Score（学员音符）")
			}
			req.ABC = "X:1\nK:C\n"
			return genapi.YuePrepareResult{Request: req, Actions: []string{"abc: converted"}}, nil
		},
		Generate: func(ctx context.Context, cfg genapi.ProviderConfig, req genapi.GenerationRequest, opts genapi.YueTwoStageOptions) (*genapi.YueTwoStageResult, error) {
			if req.ABC == "" || !req.Instrumental {
				t.Fatalf("两段生成请求须带 ABC 且 Instrumental=true: %+v", req)
			}
			if genErr != nil {
				return nil, genErr
			}
			pass2 := &genapi.Result{ProviderID: cfg.ID, Dialect: cfg.Dialect, TaskID: "task-pass2", Artifacts: artifacts}
			return &genapi.YueTwoStageResult{Pass1: &genapi.Result{TaskID: "task-pass1"}, Pass2: pass2}, nil
		},
	}
	return renderer, &preparedCalls
}

// writeYueTestWav 写一个非静音 PCM wav（8 样本 16-bit），返回绝对路径。
func writeYueTestWav(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, makeWavBytes([]int16{1000, -1000, 1000, -1000, 1000, -1000, 1000, -1000}, 44100, 1, 16), 0o600); err != nil {
		t.Fatalf("write wav: %v", err)
	}
	return path
}

func yueTestRequest(t *testing.T, outDir string) lessonrun.SongRenderRequest {
	t.Helper()
	return lessonrun.SongRenderRequest{
		Notes: []lessonrun.SnapNote{
			{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 64},
			{Start: 4, Duration: 2, Pitch: 62}, {Start: 6, Duration: 2, Pitch: 67},
		},
		MeterNum: 2, MeterDen: 4, TempoBPM: 80,
		OutputDir: outDir, BitDepth: 16,
	}
}

// TestYueRendererIdentity 路由身份：kind=yue2_generated / provider=yue-local。
func TestYueRendererIdentity(t *testing.T) {
	identity := NewYueRenderer().Identity()
	if identity.Kind != lessonrun.VersionsTimbreYueKind || identity.PresetID != lessonrun.VersionsYueProviderID {
		t.Fatalf("YuE2 identity: %+v", identity)
	}
}

// TestYueRendererGenerateSongHappyPath：一条音频拷贝进 seq 目录 + sha/时长/非静音 + 回执。
func TestYueRendererGenerateSongHappyPath(t *testing.T) {
	outDir := t.TempDir()
	cacheDir := t.TempDir()
	artifactPath := writeYueTestWav(t, cacheDir, "pass2.wav")
	renderer, prepareCalls := fakeYueDeps(t, []genapi.Artifact{{
		Kind: "audio", Format: "wav", LocalPath: artifactPath, Bytes: 128, Title: "yue",
	}}, nil)

	rendered, err := renderer.GenerateSong(context.Background(), yueTestRequest(t, outDir))
	if err != nil {
		t.Fatalf("GenerateSong: %v", err)
	}
	if *prepareCalls != 1 {
		t.Fatalf("prepare calls = %d, want 1", *prepareCalls)
	}
	dest := filepath.Join(outDir, "yue_generated.wav")
	if rendered.AudioFilePath != dest {
		t.Fatalf("产物应拷进 seq 目录 %s，got %s", dest, rendered.AudioFilePath)
	}
	if !rendered.NonSilent || rendered.DurationSeconds <= 0 || rendered.SHA256 == "" {
		t.Fatalf("实测回执不符: %+v", rendered)
	}
	if _, err := os.Stat(dest); err != nil {
		t.Fatalf("产物未落盘: %v", err)
	}
	// 生成取证回执（task id/actions）落盘。
	raw, err := os.ReadFile(filepath.Join(outDir, "yue_receipt.json"))
	if err != nil {
		t.Fatalf("yue_receipt.json 缺失: %v", err)
	}
	var receipt map[string]any
	if err := json.Unmarshal(raw, &receipt); err != nil {
		t.Fatalf("receipt JSON: %v", err)
	}
	if receipt["final_task_id"] != "task-pass2" {
		t.Fatalf("回执缺 final_task_id: %v", receipt)
	}
}

// TestYueRendererFailureMapping：genapi 失败 → yue 闭集错误码（fail-honest，不伪造第二条）。
func TestYueRendererFailureMapping(t *testing.T) {
	cases := []struct {
		name    string
		genErr  error
		wantErr string
	}{
		{"network", &genapi.Error{Class: genapi.ClassNetworkError, ProviderMessage: "connection refused"}, lessonrun.ErrCodeYueEngineUnavailable},
		{"timeout", &genapi.Error{Class: genapi.ClassTimeoutError, ProviderMessage: "poll timeout"}, lessonrun.ErrCodeYueTimeout},
		{"parse", &genapi.Error{Class: genapi.ClassParseError, ProviderMessage: "bad body"}, lessonrun.ErrCodeYueParseError},
		{"provider", &genapi.Error{Class: genapi.ClassProviderError, ProviderMessage: "engine failed"}, lessonrun.ErrCodeYueGenerationFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			renderer, _ := fakeYueDeps(t, nil, tc.genErr)
			_, err := renderer.GenerateSong(context.Background(), yueTestRequest(t, t.TempDir()))
			lessonErr, ok := err.(*lessonrun.Error)
			if !ok || lessonErr.Code != tc.wantErr {
				t.Fatalf("err = %v, want %s", err, tc.wantErr)
			}
		})
	}
}

// TestYueRendererCancelled：上下文取消 → versions_cancelled（不产出音频）。
func TestYueRendererCancelled(t *testing.T) {
	renderer, _ := fakeYueDeps(t, nil, context.Canceled)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := renderer.GenerateSong(ctx, yueTestRequest(t, t.TempDir()))
	lessonErr, ok := err.(*lessonrun.Error)
	if !ok || lessonErr.Code != lessonrun.ErrCodeVersionsCancelled {
		t.Fatalf("err = %v, want versions_cancelled", err)
	}
}

// TestYueRendererNoAudioArtifact：生成回执无音频产物 → yue_parse_error（不假装成功）。
func TestYueRendererNoAudioArtifact(t *testing.T) {
	renderer, _ := fakeYueDeps(t, []genapi.Artifact{{Kind: "replay", Format: "json", LocalPath: filepath.Join(t.TempDir(), "replay.json")}}, nil)
	_, err := renderer.GenerateSong(context.Background(), yueTestRequest(t, t.TempDir()))
	lessonErr, ok := err.(*lessonrun.Error)
	if !ok || lessonErr.Code != lessonrun.ErrCodeYueParseError {
		t.Fatalf("err = %v, want yue_parse_error", err)
	}
}

// TestYueRendererProviderUnavailable：provider 配置不可用 → yue_engine_unavailable。
func TestYueRendererProviderUnavailable(t *testing.T) {
	renderer := &YueRenderer{
		ProviderID: "yue-local",
		FindProvider: func(string) (genapi.ProviderConfig, string, error) {
			return genapi.ProviderConfig{}, "/home/u/.vit/genapi_providers.json", os.ErrNotExist
		},
	}
	_, err := renderer.GenerateSong(context.Background(), yueTestRequest(t, t.TempDir()))
	lessonErr, ok := err.(*lessonrun.Error)
	if !ok || lessonErr.Code != lessonrun.ErrCodeYueEngineUnavailable {
		t.Fatalf("err = %v, want yue_engine_unavailable", err)
	}
	if !strings.Contains(lessonErr.Message, "genapi_providers.json") {
		t.Fatalf("错误消息应指出 provider 配置文件: %q", lessonErr.Message)
	}
}

// yueLocalProviderWithEngine 是带 engine 块的真实 yue-local provider 形态。
func yueLocalProviderWithEngine() genapi.ProviderConfig {
	return genapi.ProviderConfig{
		ID: "yue-local", Dialect: "yue_local", BaseURL: "http://127.0.0.1:8087",
		Engine: &genapi.EngineConfig{
			Command:             "E:/AI/YuE2/engine/yue-server.exe",
			Args:                []string{"--port", "8087"},
			WorkingDir:          "E:/AI/YuE2",
			ReadyTimeoutSeconds: 300,
		},
	}
}

// TestYueRendererAutoStartsEngine 引擎未起→prepare 前自动 ensure/start（用户不再手动
// start_engine.ps1）；顺序 ensure→prepare→generate，回执披露 self-started 引擎。
func TestYueRendererAutoStartsEngine(t *testing.T) {
	cacheDir := t.TempDir()
	artifactPath := writeYueTestWav(t, cacheDir, "pass2.wav")
	events := make([]string, 0, 3)
	renderer := &YueRenderer{
		ProviderID: "yue-local",
		FindProvider: func(id string) (genapi.ProviderConfig, string, error) {
			return yueLocalProviderWithEngine(), "/tmp/genapi_providers.json", nil
		},
		EnsureEngine: func(_ context.Context, cfg genapi.ProviderConfig) (*genapi.EngineHandle, error) {
			events = append(events, "ensure")
			if cfg.Engine == nil || cfg.Engine.Command == "" {
				t.Fatalf("ensure 应收到 provider engine 块: %+v", cfg.Engine)
			}
			return &genapi.EngineHandle{BaseURL: cfg.BaseURL, PID: 4242, Command: cfg.Engine.Command, ReadyAfter: 12 * time.Millisecond}, nil
		},
		PrepareRequest: func(req genapi.GenerationRequest, opts genapi.YuePrepareOptions) (genapi.YuePrepareResult, error) {
			events = append(events, "prepare")
			req.ABC = "X:1\nK:C\n"
			return genapi.YuePrepareResult{Request: req}, nil
		},
		Generate: func(_ context.Context, cfg genapi.ProviderConfig, req genapi.GenerationRequest, _ genapi.YueTwoStageOptions) (*genapi.YueTwoStageResult, error) {
			events = append(events, "generate")
			return &genapi.YueTwoStageResult{
				Pass1: &genapi.Result{TaskID: "pass1"},
				Pass2: &genapi.Result{TaskID: "pass2", Artifacts: []genapi.Artifact{{
					Kind: "audio", Format: "wav", LocalPath: artifactPath, Bytes: 128,
				}}},
			}, nil
		},
	}
	outDir := t.TempDir()
	if _, err := renderer.GenerateSong(context.Background(), yueTestRequest(t, outDir)); err != nil {
		t.Fatalf("GenerateSong: %v", err)
	}
	want := []string{"ensure", "prepare", "generate"}
	if len(events) != len(want) {
		t.Fatalf("调用顺序应为 %v，got %v", want, events)
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("调用顺序应为 %v，got %v", want, events)
		}
	}
	raw, err := os.ReadFile(filepath.Join(outDir, "yue_receipt.json"))
	if err != nil {
		t.Fatalf("yue_receipt.json: %v", err)
	}
	var receipt map[string]any
	if err := json.Unmarshal(raw, &receipt); err != nil {
		t.Fatalf("receipt: %v", err)
	}
	engine, _ := receipt["engine"].(map[string]any)
	if engine == nil || engine["pid"] != float64(4242) || engine["external"] != false {
		t.Fatalf("回执应披露自动拉起的引擎（pid/external）: %v", receipt["engine"])
	}
}

// TestYueRendererEngineStartFailure 引擎起不来→503 yue_engine_unavailable，
// 不进入 prepare/generate（不伪造生成/版本）。
func TestYueRendererEngineStartFailure(t *testing.T) {
	prepareCalls, generateCalls := 0, 0
	renderer := &YueRenderer{
		ProviderID: "yue-local",
		FindProvider: func(string) (genapi.ProviderConfig, string, error) {
			return yueLocalProviderWithEngine(), "/tmp/genapi_providers.json", nil
		},
		EnsureEngine: func(context.Context, genapi.ProviderConfig) (*genapi.EngineHandle, error) {
			return nil, &genapi.Error{Class: genapi.ClassProviderError, ProviderMessage: "engine process exited before becoming ready (code 1)"}
		},
		PrepareRequest: func(req genapi.GenerationRequest, opts genapi.YuePrepareOptions) (genapi.YuePrepareResult, error) {
			prepareCalls++
			return genapi.YuePrepareResult{Request: req}, nil
		},
		Generate: func(context.Context, genapi.ProviderConfig, genapi.GenerationRequest, genapi.YueTwoStageOptions) (*genapi.YueTwoStageResult, error) {
			generateCalls++
			return nil, nil
		},
	}
	_, err := renderer.GenerateSong(context.Background(), yueTestRequest(t, t.TempDir()))
	lessonErr, ok := err.(*lessonrun.Error)
	if !ok || lessonErr.Code != lessonrun.ErrCodeYueEngineUnavailable {
		t.Fatalf("err = %v, want yue_engine_unavailable", err)
	}
	if !strings.Contains(lessonErr.Message, "自动启动失败") || !strings.Contains(lessonErr.Message, "yue-server.exe") {
		t.Fatalf("失败消息应可操作（自动启动失败 + engine.command）: %q", lessonErr.Message)
	}
	if prepareCalls != 0 || generateCalls != 0 {
		t.Fatalf("引擎起不来不得进入生成（prepare=%d generate=%d）", prepareCalls, generateCalls)
	}
}
