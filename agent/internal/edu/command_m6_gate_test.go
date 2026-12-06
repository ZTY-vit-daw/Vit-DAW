package edu

// 514 LESSON-PRESET-1 / M-6 守门钉死测试（依据 METER-CHANGE-RECON-1 REPORT
// M-6 行裁定：time_sig_setting_count>1 时按小节寻址不可核对，**维持
// fail-closed，不引入 Go 侧按表换算**）。
//
// 本文件不改 analyze 命令行为（command.go 零行为改动），只把裁定钉死：
// 若后续要改「按表换算」，须先改 M-6 裁定再改本测试——不得静默升级。

import (
	"strings"
	"testing"
)

// 多段拍号下 bar 字段必须保持 null + limitations 原因披露，命令本身不报错
// （降级非失败）；对照组：同一数据仅把拍号设点数改回 1，bar 即可用——证明
// 拦下 bar 的是多段拍号守门本身，而非 tempo/clip 起点等其他依据缺失。
func TestBarGateMultiTimeSigStaysFailClosed(t *testing.T) {
	args := map[string]any{"clip_id": "clipA", "key": map[string]any{"tonic": 0.0, "mode": "major"}}

	multi := stdFakeKernel()
	multi.state = map[string]any{"status": "ok", "music_context": map[string]any{
		"tempo_bpm": 100.0, "tempo_setting_count": 1.0,
		"time_signature": "2/4", "time_signature_numerator": 2.0, "time_signature_denominator": 4.0,
		"time_sig_setting_count": 2.0, // 谱内换拍号（《我向党来唱支歌》2/4+3/4）披露形态
	}}

	out := runAnalyze(t, multi, args)
	if out["status"] != "ok" {
		t.Fatalf("multi time-sig must degrade, not fail: status=%v", out["status"])
	}
	findings := findingsList(t, out)
	if len(findings) == 0 {
		t.Fatal("findings must survive bar gating")
	}
	for _, f := range findings {
		for _, role := range []string{"prototype", "match"} {
			seg := segmentOf(t, f, role)
			if seg["bar_start"] != nil || seg["bar_end"] != nil {
				t.Fatalf("role %s: bar fields must stay null under time_sig_setting_count>1: %v", role, seg)
			}
		}
	}
	lims := joinIDs(out["limitations"].([]any))
	if !strings.Contains(lims, "time_sig_setting_count=2") {
		t.Fatalf("limitations must disclose the multi-time-sig reason: %v", lims)
	}

	// 对照组：其余换算依据全同，仅拍号设点数=1 → bar 可用（守门定位锚）。
	single := stdFakeKernel()
	single.state = map[string]any{"status": "ok", "music_context": map[string]any{
		"tempo_bpm": 100.0, "tempo_setting_count": 1.0,
		"time_signature": "2/4", "time_signature_numerator": 2.0, "time_signature_denominator": 4.0,
		"time_sig_setting_count": 1.0,
	}}
	singleOut := runAnalyze(t, single, args)
	for _, f := range findingsList(t, singleOut) {
		for _, role := range []string{"prototype", "match"} {
			seg := segmentOf(t, f, role)
			if seg["bar_start"] == nil || seg["bar_end"] == nil {
				t.Fatalf("role %s: control case must carry bars (gate attribution): %v", role, seg)
			}
		}
	}
}
