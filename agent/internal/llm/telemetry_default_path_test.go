package llm

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// underTempDir reports whether path resolves inside the OS temp directory,
// case-insensitively (Windows drive letters).
func underTempDir(path string) bool {
	tmp := filepath.Clean(os.TempDir())
	clean := filepath.Clean(path)
	return strings.EqualFold(clean, tmp) || strings.HasPrefix(strings.ToLower(clean), strings.ToLower(tmp)+string(os.PathSeparator))
}

// Tripwire for card FIX-TEST-AGENT-LOGS-1: in a `go test` binary, with no
// environment variables set, all three agent diagnostic log defaults (LLM
// telemetry, message-loop debug, prompt render) must resolve outside the
// source tree. internal/agentloop derives the latter two from
// DefaultTelemetryPath's directory (message_loop.go messageLoopDiagnosticPath
// / messageLoopPromptRenderPath), so this package asserts the telemetry
// default plus the shared directory; if the directory leaves the temp area,
// all three regress into the checkout together.
func TestDefaultTelemetryPathInTestProcessStaysOutsideSourceTree(t *testing.T) {
	if flag.Lookup("test.v") == nil {
		t.Skip("this assertion only applies inside a go test binary")
	}
	// Neutralize any ambient machine-level values so this exercises the
	// default branch, not an inherited override.
	t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", "")
	t.Setenv("VIT_AGENT_MESSAGE_LOOP_DEBUG_PATH", "")
	t.Setenv("VIT_AGENT_PROMPT_RENDER_PATH", "")

	path := DefaultTelemetryPath()
	if path == "" {
		t.Fatal("DefaultTelemetryPath() returned an empty path in a test process")
	}
	if !underTempDir(path) {
		t.Fatalf("test-process default telemetry path %q is not under the OS temp dir %q", path, os.TempDir())
	}
	if root := detectWorkspaceRoot(mustWD(t)); root != "" && withinDir(root, path) {
		t.Fatalf("test-process default telemetry path %q is inside the source tree root %q", path, root)
	}

	// The two agentloop siblings resolve into the same directory; verify that
	// directory cannot land in the workspace Logs layout for any of the three
	// file names.
	dir := filepath.Dir(path)
	for _, name := range []string{
		"agent_llm_telemetry.jsonl",
		"agent_message_loop_debug.jsonl",
		"agent_prompt_render.jsonl",
	} {
		sibling := filepath.Join(dir, name)
		if !underTempDir(sibling) {
			t.Fatalf("derived diagnostic log path %q is not under the OS temp dir %q", sibling, os.TempDir())
		}
	}
}

func TestTelemetryPathEnvOverrideBeatsTestProcessDefault(t *testing.T) {
	explicit := filepath.Join(t.TempDir(), "explicit", "telemetry.jsonl")
	t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", explicit)
	if got := telemetryPath(); got != explicit {
		t.Fatalf("telemetryPath() with env override = %q, want %q", got, explicit)
	}

	t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", "disabled")
	if got := telemetryPath(); got != "" {
		t.Fatalf(`telemetryPath() with env "disabled" = %q, want empty`, got)
	}

	t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", "off")
	if got := telemetryPath(); got != "" {
		t.Fatalf(`telemetryPath() with env "off" = %q, want empty`, got)
	}

	// Whitespace-only values are treated as unset and fall through to the
	// (test-process) default, which must still stay outside the source tree.
	t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", "   ")
	got := telemetryPath()
	if got == "" || !underTempDir(got) {
		t.Fatalf("telemetryPath() with whitespace-only override = %q, want a path under %q", got, os.TempDir())
	}
}

func mustWD(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	return wd
}

// withinDir reports whether path is inside (or equal to) dir.
func withinDir(dir, path string) bool {
	dir = filepath.Clean(dir)
	path = filepath.Clean(path)
	return strings.EqualFold(path, dir) || strings.HasPrefix(strings.ToLower(path), strings.ToLower(dir)+string(os.PathSeparator))
}
