package llm

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"vit-daw-agent/internal/config"
)

const TelemetrySchemaVersion = "vit_llm_telemetry.v1"

type telemetryRecord struct {
	SchemaVersion     string         `json:"schema_version"`
	CreatedAt         string         `json:"created_at"`
	Source            string         `json:"source,omitempty"`
	ConversationID    string         `json:"conversation_id,omitempty"`
	GoalID            string         `json:"goal_id,omitempty"`
	Model             string         `json:"model,omitempty"`
	PromptFingerprint string         `json:"prompt_fingerprint,omitempty"`
	SectionStats      map[string]any `json:"section_stats,omitempty"`
	MessageCount      int            `json:"message_count"`
	RequestBuildMs    int64          `json:"request_build_ms"`
	HTTPMs            int64          `json:"http_ms"`
	TotalMs           int64          `json:"total_ms"`
	Usage             Usage          `json:"usage"`
	Error             string         `json:"error"`
	// 481 LLM-SAMPLING-CONFIG-1: the sampling parameters this request
	// actually used plus their provenance. reasoning_effort is a nullable
	// string (null = env unset, field absent from request bodies);
	// sampling_config_error is empty unless an env value failed validation
	// and fell back to the default. Old records without these fields decode
	// unchanged (absent → zero values).
	Temperature           float64 `json:"temperature"`
	TemperatureSource     string  `json:"temperature_source"`
	ReasoningEffort       *string `json:"reasoning_effort"`
	ReasoningEffortSource string  `json:"reasoning_effort_source"`
	SamplingConfigError   string  `json:"sampling_config_error,omitempty"`
}

func recordTelemetry(cfg config.EngineConfig, req Request, resp Response, callErr error, sampling samplingSettings) {
	source := strings.TrimSpace(req.Metadata.Source)
	if source == "" {
		return
	}
	path := telemetryPath()
	if path == "" {
		return
	}
	record := telemetryRecord{
		SchemaVersion:     TelemetrySchemaVersion,
		CreatedAt:         time.Now().UTC().Format(time.RFC3339Nano),
		Source:            source,
		ConversationID:    strings.TrimSpace(req.Metadata.ConversationID),
		GoalID:            strings.TrimSpace(req.Metadata.GoalID),
		Model:             strings.TrimSpace(cfg.DefaultModel),
		PromptFingerprint: strings.TrimSpace(req.Metadata.PromptFingerprint),
		SectionStats:      cloneStats(req.Metadata.PromptStats),
		MessageCount:      len(req.Messages),
		RequestBuildMs:    resp.Timings.RequestBuildMs,
		HTTPMs:            resp.Timings.HTTPMs,
		TotalMs:           resp.Timings.TotalMs,
		Usage:             resp.Usage,
		Temperature:       sampling.Temperature,
		TemperatureSource: sampling.TemperatureSource,
		ReasoningEffort:   sampling.ReasoningEffort,
		// Unset effort keeps the "default" provenance so the field is always
		// populated like temperature_source.
		ReasoningEffortSource: sampling.ReasoningEffortSource,
		SamplingConfigError:   sampling.ConfigError,
	}
	if callErr != nil {
		record.Error = callErr.Error()
	}
	_ = appendTelemetryJSONL(path, record)
}

func telemetryPath() string {
	if override := strings.TrimSpace(os.Getenv("VIT_AGENT_LLM_TELEMETRY_PATH")); override != "" {
		if strings.EqualFold(override, "off") || strings.EqualFold(override, "disabled") {
			return ""
		}
		return override
	}
	return DefaultTelemetryPath()
}

// agentTestProcessLogDir resolves once per process. Only binaries built by
// `go test` register the "test.v" flag (testing.Init runs from the generated
// test main), so this stays empty in product runs and the workspace default
// below is unchanged. In a test process the agent's diagnostic logs default
// to a process-specific temp directory instead of the source tree, so
// `go test` runs never write into the checkout (card FIX-TEST-AGENT-LOGS-1;
// previously each full test run dropped tens of MB of JSONL into
// VitApp/Workspace/Logs). The directory is created eagerly and left for OS
// temp cleanup; each `go test` binary (its own process) gets its own unique
// directory, so parallel package binaries never share a file handle.
var agentTestProcessLogDir = sync.OnceValue(func() string {
	if flag.Lookup("test.v") == nil {
		return ""
	}
	dir, err := os.MkdirTemp("", "vit-agent-test-logs-")
	if err != nil {
		// os.TempDir-based fallback keeps the "outside the source tree"
		// guarantee even if the temp-dir creation itself fails.
		dir = filepath.Join(os.TempDir(), fmt.Sprintf("vit-agent-test-logs-%d", os.Getpid()))
	}
	return dir
})

// DefaultTelemetryPath is the single resolution point for the agent's
// diagnostic log defaults: internal/agentloop derives both the message-loop
// debug path and the prompt-render path from this path's directory (they are
// written next to the telemetry file), so the test-process redirection here
// covers all three. An explicit env override (VIT_AGENT_LLM_TELEMETRY_PATH /
// VIT_AGENT_MESSAGE_LOOP_DEBUG_PATH / VIT_AGENT_PROMPT_RENDER_PATH, checked
// at each call site) always wins over this default.
func DefaultTelemetryPath() string {
	if dir := agentTestProcessLogDir(); dir != "" {
		return filepath.Join(dir, "agent_llm_telemetry.jsonl")
	}
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	if root := detectWorkspaceRoot(wd); root != "" {
		return filepath.Join(root, "VitApp", "Workspace", "Logs", "agent_llm_telemetry.jsonl")
	}
	return filepath.Join(wd, "VitApp", "Workspace", "Logs", "agent_llm_telemetry.jsonl")
}

func appendTelemetryJSONL(path string, record telemetryRecord) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	return enc.Encode(record)
}

func cloneStats(in map[string]any) map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func detectWorkspaceRoot(start string) string {
	for dir := start; dir != ""; dir = filepath.Dir(dir) {
		if fileExists(filepath.Join(dir, "agent", "go.mod")) && dirExists(filepath.Join(dir, "VitApp")) {
			return dir
		}
		if filepath.Base(dir) == "agent" && fileExists(filepath.Join(dir, "go.mod")) {
			root := filepath.Dir(dir)
			if dirExists(filepath.Join(root, "VitApp")) {
				return root
			}
		}
		if filepath.Base(dir) == "VitApp" && dirExists(filepath.Join(dir, "Workspace")) {
			return filepath.Dir(dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}
	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
