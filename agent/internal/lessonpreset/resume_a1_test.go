package lessonpreset

// FIX-LESSON-RESUME-A1-1：A1 幂等补轨 + A2 四条答题轨 fail-closed 的 lessonpreset 侧测试。
//
// 620 真栈：工程只剩答题三/鼓，A2 仍按「四条都在」返回成功。修法：
//   - A1 PresetAnswerArea 按名查缺补建（答题一/二 补 add_track+rename+set_mute），
//     已存在轨只补静音（幂等）；
//   - A2 EnterStepPreset 前置校验四条真实存在，缺任一=中文 fail-closed（零 mute 命令）。

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// silentAddKernel 模拟「内核声称建轨成功但轨面不变」的异常内核（A1 后仍缺轨）。
type silentAddKernel struct {
	inner *fakeKernel
}

func (k *silentAddKernel) send(_ context.Context, cmd map[string]any) (map[string]any, error) {
	name, _ := cmd["cmd"].(string)
	switch name {
	case "add_track", "rename_track", "set_mute":
		// 记录命令但不动轨表（吞掉建轨语义）。
		k.inner.commands = append(k.inner.commands, fkCommand{cmd: name, all: cmd})
		if name == "add_track" {
			k.inner.nextID++
			return map[string]any{"status": "ok", "track_id": fmt.Sprintf("t%d", k.inner.nextID)}, nil
		}
		return map[string]any{"status": "ok"}, nil
	default:
		return k.inner.send(context.Background(), cmd)
	}
}

// TestPresetAnswerAreaRestoresMissingAnswerTracks 只剩答题三/鼓时 A1 补出答题一/二，
// 已存在轨只补静音（幂等），随后 A2 成功（A2 依赖 A1 的真实轨面）。
func TestPresetAnswerAreaRestoresMissingAnswerTracks(t *testing.T) {
	kernel := newFakeKernel(fkTrack{name: "答题三"}, fkTrack{name: "鼓"})
	runner := NewPresetRunner(kernel.send)
	receipt, err := runner.PresetAnswerArea(PresetTarget{})
	if err != nil {
		t.Fatalf("PresetAnswerArea: %v", err)
	}
	if len(receipt.TracksAdded) != 2 || receipt.TracksAdded[0] != "答题一" || receipt.TracksAdded[1] != "答题二" {
		t.Fatalf("A1 应补建答题一/二（闭集顺序），got %v", receipt.TracksAdded)
	}
	if len(receipt.TracksSkipped) != 2 {
		t.Fatalf("A1 应跳过已存在的答题三/鼓，got %v", receipt.TracksSkipped)
	}
	if len(kernel.tracks) != 4 {
		t.Fatalf("A1 后应有四条答题轨，got %d：%+v", len(kernel.tracks), kernel.tracks)
	}
	for _, track := range kernel.tracks {
		if !track.mute {
			t.Fatalf("A1 后四条答题轨应全静音：%+v", track)
		}
	}
	// A2 在 A1 之后应成功（真实轨面齐全）。
	rec, err := runner.EnterStepPreset(PresetTarget{}, cfgA())
	if err != nil {
		t.Fatalf("A1 补齐后 A2 应成功：%v", err)
	}
	if rec.UnmutedTrack != cfgA().AnswerTrack {
		t.Fatalf("A2 unmuted=%q want %q", rec.UnmutedTrack, cfgA().AnswerTrack)
	}
}

// TestEnterStepPresetMissingTracksFailClosed A2 缺任一答题轨=中文 fail-closed（零 mute 命令）。
func TestEnterStepPresetMissingTracksFailClosed(t *testing.T) {
	kernel := newFakeKernel()
	runner := NewPresetRunner(kernel.send)
	_, err := runner.EnterStepPreset(PresetTarget{}, cfgA())
	if err == nil {
		t.Fatalf("四条答题轨全缺时 A2 应 fail-closed")
	}
	message := err.Error()
	for _, needle := range []string{"答题轨缺失", "答题一", "答题二", "答题三", "鼓", "PresetAnswerArea", "fail-closed"} {
		if !strings.Contains(message, needle) {
			t.Fatalf("A2 失败消息应含 %q：%q", needle, message)
		}
	}
	// 校验先于写：缺轨不得下发任何 mute/拍号/click 命令（只有 get_project_state 读）。
	for _, command := range kernel.commands {
		switch command.cmd {
		case "set_mute", "set_time_signature", "set_time_signature_table", "transport_set_loop", "set_click":
			t.Fatalf("缺轨校验失败不得下发写命令（got %s）：%+v", command.cmd, kernel.commands)
		}
	}
}

// TestEnterStepPresetAfterA1StillMissingFailClosed A1 声称成功但轨面仍缺（异常内核）：
// A2 仍报中文 fail-closed，不假装成功。
func TestEnterStepPresetAfterA1StillMissingFailClosed(t *testing.T) {
	inner := newFakeKernel()
	silent := &silentAddKernel{inner: inner}
	runner := NewPresetRunner(silent.send)
	receipt, err := runner.PresetAnswerArea(PresetTarget{})
	if err != nil {
		t.Fatalf("异常内核下 A1 应自报成功（用于复现「A1 后仍缺」）：%v", err)
	}
	if len(receipt.TracksAdded) != 4 {
		t.Fatalf("A1 应声称补建四条，got %v", receipt.TracksAdded)
	}
	if len(inner.tracks) != 0 {
		t.Fatalf("异常内核轨表应仍为空，got %+v", inner.tracks)
	}
	if _, err := runner.EnterStepPreset(PresetTarget{}, cfgA()); err == nil || !strings.Contains(err.Error(), "答题轨缺失") {
		t.Fatalf("A1 后仍缺轨时 A2 应中文 fail-closed，got %v", err)
	}
}
