package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/config"
)

// 481 LLM-SAMPLING-CONFIG-1：采样参数配置面测试。零真栈、零真实 LLM 调用、
// 零 LLM 计费——全部走本地 httptest 假端点，环境变量经 t.Setenv/显式 unset
// 管理，warn 走注入捕获不触真实 stderr。

// unsetEnv 恢复「未设置」语义：t.Setenv 只能设空串，而本卡把 set-but-empty
// 视为非法值（fail-closed），所以回归测试需要真正的 unset。
func unsetEnv(t *testing.T, name string) {
	t.Helper()
	old, had := os.LookupEnv(name)
	if !had {
		return
	}
	if err := os.Unsetenv(name); err != nil {
		t.Fatalf("unset %s: %v", name, err)
	}
	t.Cleanup(func() {
		_ = os.Setenv(name, old)
	})
}

// captureSamplingWarn 替换包级 warn 注入点并返回恢复函数——测试间零全局
// 状态残留（与 timeout_test.go 的 captureWarn 同一模式）。
func captureSamplingWarn(t *testing.T) func() string {
	t.Helper()
	var captured []string
	original := warnSamplingConfigFallback
	warnSamplingConfigFallback = func(reason string) { captured = append(captured, reason) }
	t.Cleanup(func() { warnSamplingConfigFallback = original })
	return func() string { return strings.Join(captured, " | ") }
}

// captureRawBody 起一个本地假端点，把请求体原样字节回传给断言方。
func captureRawBody(t *testing.T, path string) (chan []byte, *httptest.Server) {
	t.Helper()
	bodies := make(chan []byte, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if path != "" && r.URL.Path != path {
			t.Errorf("path = %q, want %q", r.URL.Path, path)
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		bodies <- raw
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"output_text":"ok"}`))
	}))
	t.Cleanup(server.Close)
	return bodies, server
}

// readTelemetryLines 读取遥测 JSONL 并按行返回原始字节。
func readTelemetryLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read telemetry: %v", err)
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		t.Fatalf("telemetry file %s is empty", path)
	}
	return strings.Split(text, "\n")
}

// 缺省（三个采样 env 全部未设置）时，text 请求体必须与改动前逐字节一致：
// chat 与 responses 两种形态都测。
func TestSamplingDefaultsKeepTextRequestBodyByteIdentical(t *testing.T) {
	unsetEnv(t, samplingTemperatureEnvVar)
	unsetEnv(t, samplingReasoningEffortEnvVar)

	t.Run("chat form", func(t *testing.T) {
		bodies, server := captureRawBody(t, "/v1/chat/completions")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteRequest(context.Background(), config.EngineConfig{
			BaseURL:      server.URL + "/v1",
			APIKey:       "test",
			DefaultModel: "test-model",
		}, Request{Messages: []Message{{Role: "user", Content: "hello"}}}); err != nil {
			t.Fatalf("CompleteRequest error: %v", err)
		}
		raw := <-bodies
		// 黄金字节取自改动前实现（2026-11-23 现场捕获），逐字节回归锚点。
		if want := `{"messages":[{"role":"user","content":"hello"}],"model":"test-model","temperature":0.2}`; string(raw) != want {
			t.Fatalf("default chat body mismatch:\n got: %s\nwant: %s", raw, want)
		}
		if strings.Contains(string(raw), "reasoning_effort") {
			t.Fatalf("unset reasoning_effort must not appear in the body: %s", raw)
		}
	})

	t.Run("responses form", func(t *testing.T) {
		bodies, server := captureRawBody(t, "/v1/responses")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteRequest(context.Background(), config.EngineConfig{
			BaseURL:      server.URL + "/v1/responses",
			APIKey:       "test",
			DefaultModel: "test-model",
		}, Request{Messages: []Message{{Role: "user", Content: "hello"}}}); err != nil {
			t.Fatalf("CompleteRequest error: %v", err)
		}
		raw := <-bodies
		if want := `{"input":[{"content":"hello","role":"user"}],"model":"test-model","temperature":0.2}`; string(raw) != want {
			t.Fatalf("default responses body mismatch:\n got: %s\nwant: %s", raw, want)
		}
		if strings.Contains(string(raw), "reasoning_effort") {
			t.Fatalf("unset reasoning_effort must not appear in the body: %s", raw)
		}
	})
}

// 缺省（采样 env 未设置）时，vision 请求体必须与改动前逐字节一致：
// responses 形态（默认路由）与 chat 形态（显式路由）都测。
func TestSamplingDefaultsKeepVisionRequestBodyByteIdentical(t *testing.T) {
	unsetEnv(t, samplingVisionTemperatureEnvVar)
	unsetEnv(t, samplingReasoningEffortEnvVar)

	t.Run("responses form", func(t *testing.T) {
		bodies, server := captureRawBody(t, "/v1/responses")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteImageUnderstanding(context.Background(), config.EngineConfig{
			BaseURL:      server.URL + "/v1/responses",
			APIKey:       "test",
			DefaultModel: "vision-model",
			MultimodalRoutes: map[string]config.RouteConfig{
				"image_understanding": {Enabled: true, Provider: "default"},
			},
		}, VisionRequest{Prompt: "inspect", Images: []ImageInput{{URL: "https://example.test/ui.png"}}}); err != nil {
			t.Fatalf("CompleteImageUnderstanding error: %v", err)
		}
		raw := <-bodies
		if want := `{"input":[{"content":[{"text":"inspect","type":"input_text"},{"detail":"auto","image_url":"https://example.test/ui.png","type":"input_image"}],"role":"user"}],"model":"vision-model","temperature":0}`; string(raw) != want {
			t.Fatalf("default vision responses body mismatch:\n got: %s\nwant: %s", raw, want)
		}
	})

	t.Run("chat form", func(t *testing.T) {
		bodies, server := captureRawBody(t, "/v1/chat/completions")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteImageUnderstanding(context.Background(), config.EngineConfig{
			BaseURL:      server.URL + "/v1",
			APIKey:       "test",
			DefaultModel: "vision-model",
			MultimodalRoutes: map[string]config.RouteConfig{
				"image_understanding": {Enabled: true, Provider: "default", BaseURL: server.URL + "/v1/chat/completions"},
			},
		}, VisionRequest{Prompt: "inspect", Images: []ImageInput{{URL: "https://example.test/ui.png"}}}); err != nil {
			t.Fatalf("CompleteImageUnderstanding error: %v", err)
		}
		raw := <-bodies
		if want := `{"messages":[{"content":[{"text":"inspect","type":"text"},{"image_url":{"detail":"auto","url":"https://example.test/ui.png"},"type":"image_url"}],"role":"user"}],"model":"vision-model","temperature":0}`; string(raw) != want {
			t.Fatalf("default vision chat body mismatch:\n got: %s\nwant: %s", raw, want)
		}
	})
}

// 环境变量覆盖生效：text 温度、vision 温度、reasoning_effort 都要真实传到
// 请求体；且边界值 0 与 2 属于合法区间。
func TestSamplingEnvOverridesReachRequestBodies(t *testing.T) {
	unsetEnv(t, samplingTemperatureEnvVar)
	unsetEnv(t, samplingVisionTemperatureEnvVar)
	unsetEnv(t, samplingReasoningEffortEnvVar)

	t.Run("text chat temperature override", func(t *testing.T) {
		t.Setenv(samplingTemperatureEnvVar, "0.7")
		bodies, server := captureRawBody(t, "/v1/chat/completions")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteRequest(context.Background(), config.EngineConfig{
			BaseURL: server.URL + "/v1", APIKey: "test", DefaultModel: "test-model",
		}, Request{Messages: []Message{{Role: "user", Content: "hello"}}}); err != nil {
			t.Fatalf("CompleteRequest error: %v", err)
		}
		var body map[string]any
		raw := <-bodies
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode body: %v (%s)", err, raw)
		}
		if got, ok := body["temperature"].(float64); !ok || got != 0.7 {
			t.Fatalf("temperature = %v, want 0.7 (%s)", body["temperature"], raw)
		}
	})

	t.Run("text responses boundary temperature 2 accepted", func(t *testing.T) {
		t.Setenv(samplingTemperatureEnvVar, "2")
		bodies, server := captureRawBody(t, "/v1/responses")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteRequest(context.Background(), config.EngineConfig{
			BaseURL: server.URL + "/v1/responses", APIKey: "test", DefaultModel: "test-model",
		}, Request{Messages: []Message{{Role: "user", Content: "hello"}}}); err != nil {
			t.Fatalf("CompleteRequest error: %v", err)
		}
		var body map[string]any
		raw := <-bodies
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode body: %v (%s)", err, raw)
		}
		if got, ok := body["temperature"].(float64); !ok || got != 2 {
			t.Fatalf("temperature = %v, want 2 (max bound must be accepted)", body["temperature"])
		}
	})

	t.Run("vision responses temperature override", func(t *testing.T) {
		t.Setenv(samplingVisionTemperatureEnvVar, "0.35")
		bodies, server := captureRawBody(t, "/v1/responses")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteImageUnderstanding(context.Background(), config.EngineConfig{
			BaseURL:      server.URL + "/v1/responses",
			APIKey:       "test",
			DefaultModel: "vision-model",
			MultimodalRoutes: map[string]config.RouteConfig{
				"image_understanding": {Enabled: true, Provider: "default"},
			},
		}, VisionRequest{Prompt: "inspect", Images: []ImageInput{{URL: "https://example.test/ui.png"}}}); err != nil {
			t.Fatalf("CompleteImageUnderstanding error: %v", err)
		}
		var body map[string]any
		raw := <-bodies
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode body: %v (%s)", err, raw)
		}
		if got, ok := body["temperature"].(float64); !ok || got != 0.35 {
			t.Fatalf("vision temperature = %v, want 0.35 (%s)", body["temperature"], raw)
		}
	})

	t.Run("reasoning_effort set joins both body kinds", func(t *testing.T) {
		t.Setenv(samplingReasoningEffortEnvVar, " medium ")
		bodies, server := captureRawBody(t, "/v1/chat/completions")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteRequest(context.Background(), config.EngineConfig{
			BaseURL: server.URL + "/v1", APIKey: "test", DefaultModel: "test-model",
		}, Request{Messages: []Message{{Role: "user", Content: "hello"}}}); err != nil {
			t.Fatalf("CompleteRequest error: %v", err)
		}
		var body map[string]any
		raw := <-bodies
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode body: %v (%s)", err, raw)
		}
		if body["reasoning_effort"] != "medium" {
			t.Fatalf("reasoning_effort = %v, want trimmed \"medium\" (%s)", body["reasoning_effort"], raw)
		}
		if body["temperature"] != 0.2 {
			t.Fatalf("effort-only env must not touch temperature, got %v", body["temperature"])
		}
	})

	t.Run("vision body also carries reasoning_effort when set", func(t *testing.T) {
		t.Setenv(samplingVisionTemperatureEnvVar, "0")
		t.Setenv(samplingReasoningEffortEnvVar, "low")
		bodies, server := captureRawBody(t, "/v1/responses")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteImageUnderstanding(context.Background(), config.EngineConfig{
			BaseURL:      server.URL + "/v1/responses",
			APIKey:       "test",
			DefaultModel: "vision-model",
			MultimodalRoutes: map[string]config.RouteConfig{
				"image_understanding": {Enabled: true, Provider: "default"},
			},
		}, VisionRequest{Prompt: "inspect", Images: []ImageInput{{URL: "https://example.test/ui.png"}}}); err != nil {
			t.Fatalf("CompleteImageUnderstanding error: %v", err)
		}
		var body map[string]any
		raw := <-bodies
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode body: %v (%s)", err, raw)
		}
		if body["reasoning_effort"] != "low" {
			t.Fatalf("vision reasoning_effort = %v, want \"low\" (%s)", body["reasoning_effort"], raw)
		}
	})
}

// 非法值三情形（非数字 / 越界 / 空串）：fail-closed 用缺省、非静默——
// 请求体回到缺省温度、warn 注入点捕获到理由、遥测记 sampling_config_error。
func TestSamplingInvalidEnvValuesFallBackNonSilently(t *testing.T) {
	unsetEnv(t, samplingVisionTemperatureEnvVar)
	unsetEnv(t, samplingReasoningEffortEnvVar)

	cases := []struct {
		name       string
		value      string
		wantErrHas string
	}{
		{name: "non-numeric", value: "abc", wantErrHas: "not a number"},
		{name: "above max", value: "2.5", wantErrHas: "out-of-range"},
		{name: "below min", value: "-0.1", wantErrHas: "out-of-range"},
		{name: "empty string", value: "", wantErrHas: "(empty)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			unsetEnv(t, samplingTemperatureEnvVar)
			t.Setenv(samplingTemperatureEnvVar, tc.value)
			warnings := captureSamplingWarn(t)
			path := filepath.Join(t.TempDir(), "agent_llm_telemetry.jsonl")
			t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", path)
			bodies, server := captureRawBody(t, "/v1/chat/completions")
			client := &Client{HTTPClient: server.Client()}
			if _, err := client.CompleteRequest(context.Background(), config.EngineConfig{
				BaseURL: server.URL + "/v1", APIKey: "test", DefaultModel: "test-model",
			}, Request{
				Messages: []Message{{Role: "user", Content: "hello"}},
				Metadata: RequestMetadata{Source: "chat"},
			}); err != nil {
				t.Fatalf("CompleteRequest error: %v", err)
			}
			var body map[string]any
			raw := <-bodies
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatalf("decode body: %v (%s)", err, raw)
			}
			if body["temperature"] != 0.2 {
				t.Fatalf("invalid env %q must fall back to default 0.2, got %v", tc.value, body["temperature"])
			}
			if !strings.Contains(body["model"].(string), "test-model") {
				t.Fatalf("model untouched by invalid env, got %v", body["model"])
			}
			if warnings() == "" || !strings.Contains(warnings(), tc.wantErrHas) {
				t.Fatalf("invalid env must be recorded non-silently, got warn %q", warnings())
			}
			lines := readTelemetryLines(t, path)
			if len(lines) != 1 {
				t.Fatalf("telemetry lines = %d, want 1", len(lines))
			}
			var record telemetryRecord
			if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
				t.Fatalf("decode telemetry: %v", err)
			}
			if record.Temperature != 0.2 {
				t.Fatalf("telemetry temperature = %v, want default 0.2", record.Temperature)
			}
			if record.TemperatureSource != "default" {
				t.Fatalf("telemetry temperature_source = %q, want default (override did not take effect)", record.TemperatureSource)
			}
			if !strings.Contains(record.SamplingConfigError, tc.wantErrHas) {
				t.Fatalf("telemetry sampling_config_error = %q, want contains %q", record.SamplingConfigError, tc.wantErrHas)
			}
			if !strings.Contains(record.SamplingConfigError, samplingTemperatureEnvVar) {
				t.Fatalf("sampling_config_error must name the env var, got %q", record.SamplingConfigError)
			}
		})
	}

	t.Run("empty reasoning_effort is invalid and omitted", func(t *testing.T) {
		unsetEnv(t, samplingTemperatureEnvVar)
		t.Setenv(samplingReasoningEffortEnvVar, "")
		warnings := captureSamplingWarn(t)
		path := filepath.Join(t.TempDir(), "agent_llm_telemetry.jsonl")
		t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", path)
		bodies, server := captureRawBody(t, "/v1/chat/completions")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteRequest(context.Background(), config.EngineConfig{
			BaseURL: server.URL + "/v1", APIKey: "test", DefaultModel: "test-model",
		}, Request{
			Messages: []Message{{Role: "user", Content: "hello"}},
			Metadata: RequestMetadata{Source: "chat"},
		}); err != nil {
			t.Fatalf("CompleteRequest error: %v", err)
		}
		raw := <-bodies
		if strings.Contains(string(raw), "reasoning_effort") {
			t.Fatalf("invalid reasoning_effort must be omitted from the body: %s", raw)
		}
		if warnings() == "" {
			t.Fatal("invalid reasoning_effort must be recorded non-silently")
		}
		lines := readTelemetryLines(t, path)
		var record telemetryRecord
		if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
			t.Fatalf("decode telemetry: %v", err)
		}
		if record.ReasoningEffort != nil {
			t.Fatalf("invalid reasoning_effort must record null, got %q", *record.ReasoningEffort)
		}
		if record.SamplingConfigError == "" {
			t.Fatal("telemetry sampling_config_error must be recorded for invalid effort")
		}
	})
}

// 遥测字段齐备：缺省路径记 default/null；env 路径记实际值/env；
// reasoning_effort 未设置时 JSON 里必须是显式 null 字段而非缺字段。
func TestTelemetryRecordsEffectiveSamplingSettings(t *testing.T) {
	unsetEnv(t, samplingTemperatureEnvVar)
	unsetEnv(t, samplingVisionTemperatureEnvVar)
	unsetEnv(t, samplingReasoningEffortEnvVar)

	t.Run("default provenance", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "agent_llm_telemetry.jsonl")
		t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", path)
		_, server := captureRawBody(t, "/v1/chat/completions")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteRequest(context.Background(), config.EngineConfig{
			BaseURL: server.URL + "/v1", APIKey: "test", DefaultModel: "test-model",
		}, Request{
			Messages: []Message{{Role: "user", Content: "hello"}},
			Metadata: RequestMetadata{Source: "chat"},
		}); err != nil {
			t.Fatalf("CompleteRequest error: %v", err)
		}
		lines := readTelemetryLines(t, path)
		if len(lines) != 1 {
			t.Fatalf("telemetry lines = %d, want 1", len(lines))
		}
		var record telemetryRecord
		if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
			t.Fatalf("decode telemetry: %v", err)
		}
		if record.Temperature != 0.2 {
			t.Fatalf("temperature = %v, want 0.2", record.Temperature)
		}
		if record.TemperatureSource != "default" || record.ReasoningEffortSource != "default" {
			t.Fatalf("sources = %q/%q, want default/default", record.TemperatureSource, record.ReasoningEffortSource)
		}
		if record.ReasoningEffort != nil {
			t.Fatalf("unset reasoning_effort must be null, got %q", *record.ReasoningEffort)
		}
		if record.SamplingConfigError != "" {
			t.Fatalf("clean default path must not record a config error, got %q", record.SamplingConfigError)
		}
		if !strings.Contains(lines[0], `"reasoning_effort":null`) {
			t.Fatalf("unset reasoning_effort must appear as explicit JSON null: %s", lines[0])
		}
		if !strings.Contains(lines[0], `"temperature":0.2`) {
			t.Fatalf("temperature must appear in the raw record: %s", lines[0])
		}
	})

	t.Run("env provenance", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "agent_llm_telemetry.jsonl")
		t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", path)
		t.Setenv(samplingTemperatureEnvVar, "1.25")
		t.Setenv(samplingReasoningEffortEnvVar, "high")
		_, server := captureRawBody(t, "/v1/chat/completions")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteRequest(context.Background(), config.EngineConfig{
			BaseURL: server.URL + "/v1", APIKey: "test", DefaultModel: "test-model",
		}, Request{
			Messages: []Message{{Role: "user", Content: "hello"}},
			Metadata: RequestMetadata{Source: "chat"},
		}); err != nil {
			t.Fatalf("CompleteRequest error: %v", err)
		}
		lines := readTelemetryLines(t, path)
		var record telemetryRecord
		if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
			t.Fatalf("decode telemetry: %v", err)
		}
		if record.Temperature != 1.25 || record.TemperatureSource != "env" {
			t.Fatalf("temperature = %v/%q, want 1.25/env", record.Temperature, record.TemperatureSource)
		}
		if record.ReasoningEffort == nil || *record.ReasoningEffort != "high" || record.ReasoningEffortSource != "env" {
			t.Fatalf("reasoning_effort = %v/%q, want high/env", record.ReasoningEffort, record.ReasoningEffortSource)
		}
		if record.SamplingConfigError != "" {
			t.Fatalf("valid env path must not record a config error, got %q", record.SamplingConfigError)
		}
	})

	t.Run("vision telemetry records vision temperature env", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "agent_llm_telemetry.jsonl")
		t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", path)
		unsetEnv(t, samplingTemperatureEnvVar)
		t.Setenv(samplingVisionTemperatureEnvVar, "0.5")
		bodies, server := captureRawBody(t, "/v1/responses")
		client := &Client{HTTPClient: server.Client()}
		if _, err := client.CompleteImageUnderstanding(context.Background(), config.EngineConfig{
			BaseURL:      server.URL + "/v1/responses",
			APIKey:       "test",
			DefaultModel: "vision-model",
			MultimodalRoutes: map[string]config.RouteConfig{
				"image_understanding": {Enabled: true, Provider: "default"},
			},
		}, VisionRequest{
			Prompt:   "inspect",
			Images:   []ImageInput{{URL: "https://example.test/ui.png"}},
			Metadata: RequestMetadata{Source: "image_understanding"},
		}); err != nil {
			t.Fatalf("CompleteImageUnderstanding error: %v", err)
		}
		<-bodies
		lines := readTelemetryLines(t, path)
		var record telemetryRecord
		if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
			t.Fatalf("decode telemetry: %v", err)
		}
		if record.Temperature != 0.5 || record.TemperatureSource != "env" {
			t.Fatalf("vision temperature = %v/%q, want 0.5/env", record.Temperature, record.TemperatureSource)
		}
	})
}

// 解析纯函数矩阵：温度非法值三情形与边界、effort 设置/未设置/空串。
func TestResolveSamplingSettingsMatrix(t *testing.T) {
	t.Run("temperature", func(t *testing.T) {
		cases := []struct {
			name       string
			value      string
			present    bool
			wantValue  float64
			wantSource string
			wantErrSub string
		}{
			{name: "unset keeps default silently", present: false, wantValue: 0.2, wantSource: "default"},
			{name: "in-range override", value: "0.9", present: true, wantValue: 0.9, wantSource: "env"},
			{name: "padded number accepted", value: " 0.5 ", present: true, wantValue: 0.5, wantSource: "env"},
			{name: "zero is valid", value: "0", present: true, wantValue: 0, wantSource: "env"},
			{name: "two is valid max", value: "2", present: true, wantValue: 2, wantSource: "env"},
			{name: "non-numeric falls back", value: "abc", present: true, wantValue: 0.2, wantSource: "default", wantErrSub: "not a number"},
			{name: "above max falls back", value: "2.01", present: true, wantValue: 0.2, wantSource: "default", wantErrSub: "out-of-range"},
			{name: "below min falls back", value: "-0.5", present: true, wantValue: 0.2, wantSource: "default", wantErrSub: "out-of-range"},
			{name: "empty falls back", value: "", present: true, wantValue: 0.2, wantSource: "default", wantErrSub: "(empty)"},
			{name: "blank falls back", value: "   ", present: true, wantValue: 0.2, wantSource: "default", wantErrSub: "(empty)"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, source, errReason := resolveTemperatureSetting(samplingTemperatureEnvVar, tc.value, tc.present, 0.2)
				if got != tc.wantValue || source != tc.wantSource {
					t.Fatalf("resolve = %v/%q, want %v/%q", got, source, tc.wantValue, tc.wantSource)
				}
				if tc.wantErrSub != "" {
					if errReason == "" || !strings.Contains(errReason, tc.wantErrSub) || !strings.Contains(errReason, samplingTemperatureEnvVar) {
						t.Fatalf("errReason = %q, want contains %q and env var name", errReason, tc.wantErrSub)
					}
				} else if errReason != "" {
					t.Fatalf("valid value must not error, got %q", errReason)
				}
			})
		}
	})

	t.Run("reasoning_effort", func(t *testing.T) {
		cases := []struct {
			name       string
			value      string
			present    bool
			wantNil    bool
			wantValue  string
			wantErrSub string
		}{
			{name: "unset keeps field out", present: false, wantNil: true},
			{name: "set passes through trimmed", value: " medium ", present: true, wantValue: "medium"},
			{name: "empty is invalid", value: "", present: true, wantNil: true, wantErrSub: "(empty)"},
			{name: "blank is invalid", value: "  ", present: true, wantNil: true, wantErrSub: "(empty)"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, errReason := resolveReasoningEffortSetting(tc.value, tc.present)
				if tc.wantNil && got != nil {
					t.Fatalf("resolve = %q, want nil", *got)
				}
				if !tc.wantNil && (got == nil || *got != tc.wantValue) {
					t.Fatalf("resolve = %v, want %q", got, tc.wantValue)
				}
				if tc.wantErrSub != "" && (errReason == "" || !strings.Contains(errReason, samplingReasoningEffortEnvVar)) {
					t.Fatalf("errReason = %q, want contains %q and env var name", errReason, samplingReasoningEffortEnvVar)
				}
				if tc.wantErrSub == "" && errReason != "" {
					t.Fatalf("valid value must not error, got %q", errReason)
				}
			})
		}
	})

	t.Run("combined settings warn on invalid temperature", func(t *testing.T) {
		warnings := captureSamplingWarn(t)
		settings := resolveSamplingSettings(samplingTemperatureEnvVar, "abc", true, 0.2)
		if settings.Temperature != 0.2 || settings.TemperatureSource != "default" {
			t.Fatalf("settings = %v/%q, want fallback 0.2/default", settings.Temperature, settings.TemperatureSource)
		}
		if settings.ConfigError == "" {
			t.Fatal("invalid temperature must populate ConfigError")
		}
		if warnings() == "" {
			t.Fatal("fallback must warn via injection point (non-silent)")
		}
	})

	t.Run("combined settings carry provenance", func(t *testing.T) {
		value, present := "0.8", true
		settings := resolveSamplingSettings(samplingTemperatureEnvVar, value, present, 0.2)
		if settings.Temperature != 0.8 || settings.TemperatureSource != "env" {
			t.Fatalf("settings = %v/%q, want 0.8/env", settings.Temperature, settings.TemperatureSource)
		}
		if settings.ReasoningEffort != nil || settings.ReasoningEffortSource != "default" {
			t.Fatalf("effort = %v/%q, want nil/default", settings.ReasoningEffort, settings.ReasoningEffortSource)
		}
		if settings.ConfigError != "" {
			t.Fatalf("clean settings must not error, got %q", settings.ConfigError)
		}
	})
}

// 旧遥测记录（缺新增采样字段）读入不受影响：缺省零值/nil，反序列化不报错
// ——兼容声明的行为级证明。
func TestTelemetryOldRecordsWithoutSamplingFieldsStillDecode(t *testing.T) {
	oldLine := `{"schema_version":"vit_llm_telemetry.v1","created_at":"2026-01-01T00:00:00Z","source":"chat","message_count":1,"request_build_ms":1,"http_ms":2,"total_ms":3,"usage":{"input_tokens":1},"error":""}`
	var record telemetryRecord
	if err := json.Unmarshal([]byte(oldLine), &record); err != nil {
		t.Fatalf("old telemetry record must still decode: %v", err)
	}
	if record.Source != "chat" || record.MessageCount != 1 {
		t.Fatalf("old record fields = %+v", record)
	}
	if record.ReasoningEffort != nil {
		t.Fatalf("old record reasoning_effort must decode as nil, got %v", *record.ReasoningEffort)
	}
	if record.Temperature != 0 || record.SamplingConfigError != "" {
		t.Fatalf("old record sampling fields must decode as zero values: %+v", record)
	}
}
