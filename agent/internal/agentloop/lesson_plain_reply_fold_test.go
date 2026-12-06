package agentloop

// LESSON-FINAL-GATE-EXEMPT-1 (545) disclosure tests — A4 leg. 544 Q8
// "口语免修复": on a lesson session turn, a plain-speech model reply (zero
// JSON candidates, no invoke markers) is folded as
// {"final":true,"reply":<原文>} WITHOUT burning a repair model call; a DSML
// tag wrapper around valid JSON is stripped as an extra parse candidate
// (safe for every model: only inner valid JSON decodes). Text carrying
// invoke markers is NEVER folded as plain final — the existing repair chain
// handles it. Non-lesson turns keep the exact repair behavior.
//
// On the pre-fix tree TestLessonTurnPlainReplyFoldsWithoutRepair FAILS (the
// plain reply burns a repair call and then fails the goal); the marker /
// non-lesson / DSML-parse tests are pins that must stay green on both sides.

import (
	"context"
	"strings"
	"testing"

	agentruntime "vit-daw-agent/internal/runtime"
	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/contextruntime"
	executorpkg "vit-daw-agent/internal/executor"
	"vit-daw-agent/internal/llm"
)

// lesson545Completer is a scripted MessageCompleter counting model calls.
type lesson545Completer struct {
	replies []string
	calls   int
}

func (c *lesson545Completer) Complete(_ context.Context, _ config.EngineConfig, _ []llm.Message) (string, error) {
	reply := "好的。"
	if c.calls < len(c.replies) {
		reply = c.replies[c.calls]
	}
	c.calls++
	return reply, nil
}

// lesson545StubExecutor records tool executions.
type lesson545StubExecutor struct {
	calls    int
	lastTool string
}

func (e *lesson545StubExecutor) RunToolCall(_ context.Context, in executorpkg.Input) (executorpkg.Result, error) {
	e.calls++
	e.lastTool = in.ToolCall.Tool
	return executorpkg.Result{ToolCallID: in.ToolCall.ID, Tool: in.ToolCall.Tool, Status: "ok", Result: map[string]any{"status": "ok"}}, nil
}

func lesson545Loop(client *lesson545Completer, executor ToolExecutor) *MessageLoop {
	loop := &MessageLoop{
		Client: client,
		Config: config.EngineConfig{BaseURL: "http://example.invalid", APIKey: "test", DefaultModel: "test"},
		Budget: Budget{MaxTurns: 4, MaxToolCalls: 3, MaxConsecutiveErrors: 2},
	}
	if executor != nil {
		loop.Executor = executor
	}
	return loop
}

func lesson545Input(lesson bool, userText string, allowed []string) Input {
	ctx := map[string]any{}
	if lesson {
		ctx[contextruntime.LessonContextKey] = map[string]any{
			"schema_version": contextruntime.LessonContextSchemaVersion,
			"node":           map[string]any{"id": "s1", "kind": "knowledge", "phase": "main"},
		}
	}
	return Input{UserText: userText, Context: ctx, AllowedTools: allowed}
}

// Disclosure A4 main leg — lesson turn + plain-speech reply folds as final
// with ZERO extra model calls.
func TestLessonTurnPlainReplyFoldsWithoutRepair(t *testing.T) {
	client := &lesson545Completer{replies: []string{"好的，我们继续上课。"}}
	res := lesson545Loop(client, nil).Start(context.Background(), lesson545Input(true, "好，我们做一道小测验吧。", nil))
	if client.calls != 1 {
		t.Fatalf("lesson plain reply burned %d model calls (want exactly 1 — fold must not repair)", client.calls)
	}
	if res.Error != "" || res.Status != agentruntime.StatusCompleted {
		t.Fatalf("folded plain reply did not complete: status=%v err=%q reply=%q", res.Status, res.Error, res.Reply)
	}
	if !strings.Contains(res.Reply, "好的，我们继续上课。") {
		t.Fatalf("folded final lost the plain reply text: %q", res.Reply)
	}
}

// Pin — non-lesson turns keep the exact repair chain behavior (parse fail →
// repair call → still unparseable → honest failure).
func TestNonLessonPlainReplyKeepsRepairBehavior(t *testing.T) {
	client := &lesson545Completer{replies: []string{"好的，我们继续上课。", "好的，我们继续上课。"}}
	res := lesson545Loop(client, nil).Start(context.Background(), lesson545Input(false, "检查一下工程。", nil))
	if client.calls < 2 {
		t.Fatalf("non-lesson plain reply must still take the repair chain: %d calls", client.calls)
	}
	if res.Error == "" {
		t.Fatalf("non-lesson plain reply behavior changed (repair should honestly fail on non-JSON): status=%v reply=%q", res.Status, res.Reply)
	}
}

// Pin — text carrying invoke markers is NEVER folded as plain final; the
// repair chain handles it.
func TestLessonTurnInvokeMarkerNotFolded(t *testing.T) {
	client := &lesson545Completer{replies: []string{
		"<invoke name=\"lesson.status\"></invoke>",
		`{"final":true,"reply":"状态已读。"}`,
	}}
	res := lesson545Loop(client, nil).Start(context.Background(), lesson545Input(true, "现在什么状态？", nil))
	if client.calls < 2 {
		t.Fatalf("invoke-marker text folded as plain final (must go through the repair chain): %d calls", client.calls)
	}
	if strings.Contains(res.Reply, "<invoke") {
		t.Fatalf("invoke marker text leaked as the final reply: %q", res.Reply)
	}
}

// Parse-level pin — DSML tag wrapper around valid JSON decodes directly.
func TestParseMessageLoopOutputStripsTagWrappedJSON(t *testing.T) {
	out, err := parseMessageLoopOutput("经过思考。<reply>{\"final\":true,\"reply\":\"好的。\"}</reply>")
	if err != nil {
		t.Fatalf("tag-wrapped valid JSON did not decode: %v", err)
	}
	if !out.Final || out.Reply != "好的。" {
		t.Fatalf("tag-wrapped decode wrong shape: %+v", out)
	}
}

// Flow pin — a DSML-wrapped tool call decodes into a tool execution (the
// wrapped inner JSON is valid, so only it can satisfy the shape gate).
func TestDSMLWrappedToolCallDirectDecode(t *testing.T) {
	client := &lesson545Completer{replies: []string{
		"好的，查询一下。<answer>{\"final\":false,\"reply\":\"查询\",\"tool_calls\":[{\"tool\":\"lesson.status\",\"args\":{}}]}</answer>",
		`{"final":true,"reply":"状态已读。"}`,
	}}
	executor := &lesson545StubExecutor{}
	res := lesson545Loop(client, executor).Start(context.Background(), lesson545Input(true, "现在什么状态？", []string{"lesson.status"}))
	if executor.calls == 0 || executor.lastTool != "lesson.status" {
		t.Fatalf("DSML-wrapped tool call was not direct-decoded (executor calls=%d last=%q)", executor.calls, executor.lastTool)
	}
	if res.Error != "" {
		t.Fatalf("DSML tool-call turn failed: %q", res.Error)
	}
}

// 545 acceptance rework leg a — the EXACT DeepSeek production shape (empty
// DSML call body, full-width separators; 535-REALSTACK-4 planner_error
// evidence): the text carries a tool-call intent but no JSON body, so it must
// NOT fold as plain final — it must go through the pre-545 repair chain (the
// path the current 4/4 consent rounds depend on).
func TestLessonTurnDSMLEmptyInvokeNotFolded(t *testing.T) {
	client := &lesson545Completer{replies: []string{
		`<｜DSML｜ calls><｜DSML｜ invoke name="lesson.enter_quiz"></｜DSML｜ invoke></｜DSML｜ calls>`,
		`{"final":true,"reply":"好的，进入测验。"}`,
	}}
	res := lesson545Loop(client, nil).Start(context.Background(), lesson545Input(true, "好，我们做一道小测验吧。", nil))
	if client.calls < 2 {
		t.Fatalf("empty-DSML invoke text folded as plain final (tool intent swallowed; repair chain required): %d calls", client.calls)
	}
	if strings.Contains(res.Reply, "DSML") {
		t.Fatalf("DSML invoke text leaked as the final reply: %q", res.Reply)
	}
}

// 545 acceptance rework leg d — conservative marker face: English prose that
// merely SAYS invoke/dsml must not fold either (a false-positive marker just
// falls back to the pre-545 repair chain; a false-negative swallows a tool
// call).
func TestLessonTurnEnglishMarkerWordsNotFolded(t *testing.T) {
	for _, raw := range []string{
		"I can invoke the status tool for you now.",
		"The dsml wrapper was malformed, let me retry.",
		"Let me write a function to enter the quiz.",
	} {
		client := &lesson545Completer{replies: []string{raw, `{"final":true,"reply":"好的。"}`}}
		res := lesson545Loop(client, nil).Start(context.Background(), lesson545Input(true, "现在什么状态？", nil))
		if client.calls < 2 {
			t.Fatalf("english prose %q folded as plain final despite marker words (conservative face required): %d calls", raw, client.calls)
		}
		if strings.Contains(res.Reply, raw) && client.calls == 1 {
			t.Fatalf("english prose leaked as folded final: %q", res.Reply)
		}
	}
}
