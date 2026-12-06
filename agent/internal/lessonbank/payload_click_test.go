package lessonbank

// FIX-AUDITION-CLICK-PER-AUDITION-1：PayloadMaterial.click 是可选的 effective
// 节拍器真值（引擎按题目绑定的步填入）；缺席=不写键（旧载荷/无步绑定，前端不猜）。

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPayloadMaterialClickJSON(t *testing.T) {
	click := true
	raw, err := json.Marshal(PayloadMaterial{Ref: "m1", Click: &click})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"click":true`) {
		t.Fatalf("显式 click=true 须落到 JSON，got %s", raw)
	}
	raw, err = json.Marshal(PayloadMaterial{Ref: "m1"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "click") {
		t.Fatalf("未声明 click 须缺席（omitempty，旧载荷形状不变），got %s", raw)
	}
}

// FEAT-AUDITION-CLICK-TOGGLE-1：click_locked 可选（节点 locks 含 metronome 时
// 由引擎填入；缺席=旧载荷 → 前端不显示开关）。
func TestPayloadMaterialClickLockedJSON(t *testing.T) {
	locked := true
	raw, err := json.Marshal(PayloadMaterial{Ref: "m1", Click: boolPtr(true), ClickLocked: &locked})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"click_locked":true`) {
		t.Fatalf("显式 click_locked 须落到 JSON，got %s", raw)
	}
	raw, err = json.Marshal(PayloadMaterial{Ref: "m1"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "click_locked") {
		t.Fatalf("未声明 click_locked 须缺席（旧载荷兼容），got %s", raw)
	}
}

func boolPtr(v bool) *bool { return &v }
