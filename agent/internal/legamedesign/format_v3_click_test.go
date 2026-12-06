package legamedesign

// FIX-AUDITION-CLICK-PER-AUDITION-1：auditions[].click 解析/校验测试。
//
// 口径（用户 2026-12-06 裁定）：click 是节点/试听属性，不是全局开关——
//   - auditions[].click 可选 *bool；缺省 nil=继承节点 click_enabled（旧文档解析不变）；
//   - 节点 locks 含 metronome 时，auditions[].click 须与节点 click_enabled 一致，否则 E；
//   - 非布尔 click 由 YAML 解码 fail-closed（E-SCHEMA，与 click_enabled 同口径）。
//
// `10 纪律：测试只读 testdata 夹具（变异在内存字符串上做，不写源码树）。

import (
	"strings"
	"testing"
)

// yamlV3FirstAuditionClick 把 s2 auditions[0] 的声明替换为带 click 的形态。
func yamlV3WithFirstAuditionClick(t *testing.T, value string) string {
	t.Helper()
	return mutate(t, yamlV3(t),
		"material: m-step-up, bars: [1, 4], listen_for",
		"material: m-step-up, bars: [1, 4], click: "+value+", listen_for")
}

// TestFormatV3AuditionsClickParse 正例：逐条 click 读出；缺省 nil（继承节点）。
func TestFormatV3AuditionsClickParse(t *testing.T) {
	src := yamlV3WithFirstAuditionClick(t, "false")
	d, r := Parse([]byte(src))
	if d == nil || r.HasErrors() {
		t.Fatalf("auditions[].click 合法声明须 0 E（report:\n%s）", r.String())
	}
	a0 := d.Flow.Nodes[0].Auditions[0]
	if a0.Click == nil || *a0.Click != false {
		t.Fatalf("auditions[0].click 须读出显式 false，got %+v", a0.Click)
	}
	a1 := d.Flow.Nodes[0].Auditions[1]
	if a1.Click != nil {
		t.Fatalf("auditions[1] 未声明 click 须 nil（缺省继承节点），got %+v", a1.Click)
	}
	// 节点 click_enabled 语义不变。
	if node := d.Flow.Nodes[0]; node.ClickEnabled == nil || !*node.ClickEnabled {
		t.Fatalf("节点 click_enabled=true 解析须不变，got %+v", node.ClickEnabled)
	}
}

// TestFormatV3AuditionsClickType 负例：click 非布尔 → YAML 解码报 E-SCHEMA（fail-closed）。
func TestFormatV3AuditionsClickType(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"string", `"loud"`},
		{"int", "1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := yamlV3WithFirstAuditionClick(t, tc.value)
			r := reportOf(t, src, Options{})
			d := assertDiag(t, r, SeverityError, RuleSchema, "") // 解码错误无字段路径（Parse 聚合）
			if !strings.Contains(d.Message, "cannot unmarshal") || !strings.Contains(d.Message, "bool") {
				t.Fatalf("auditions[].click 非布尔须解码失败并指向 bool，got: %s", d.Message)
			}
		})
	}
}

// TestFormatV3AuditionsClickLocksMetronome 负例：locks 含 metronome 时
// auditions[].click 与节点 click_enabled 矛盾 = E（路径指向具体条目）。
func TestFormatV3AuditionsClickLocksMetronome(t *testing.T) {
	withMetronomeLock := func(t *testing.T) string {
		t.Helper()
		return mutate(t, yamlV3(t),
			"      click_enabled: true\n",
			"      click_enabled: true\n      locks: [metronome]\n")
	}
	t.Run("contradiction", func(t *testing.T) {
		// 节点 click_enabled=true，试听 click=false：锁定节拍器时自相矛盾。
		src := mutate(t, withMetronomeLock(t),
			"material: m-step-up, bars: [1, 4], listen_for",
			"material: m-step-up, bars: [1, 4], click: false, listen_for")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleAudition, "flow.nodes[0].auditions[0].click")
		if !strings.Contains(d.Message, "metronome") || !strings.Contains(d.Message, "click_enabled") {
			t.Fatalf("E-AUD 须说明 metronome 锁与 click_enabled 矛盾，got: %s", d.Message)
		}
	})
	t.Run("consistent", func(t *testing.T) {
		// 节点 true + 试听 true：一致，无 E。
		src := mutate(t, withMetronomeLock(t),
			"material: m-step-up, bars: [1, 4], listen_for",
			"material: m-step-up, bars: [1, 4], click: true, listen_for")
		if r := reportOf(t, src, Options{}); r.HasErrors() {
			t.Fatalf("locks 含 metronome 且 click 一致须 0 E（report:\n%s）", r.String())
		}
	})
	t.Run("no-lock-operator-override", func(t *testing.T) {
		// 无 metronome 锁：逐条覆盖合法（per-audition 属性）。
		src := yamlV3WithFirstAuditionClick(t, "false")
		if r := reportOf(t, src, Options{}); r.HasErrors() {
			t.Fatalf("无 metronome 锁时 auditions[].click 覆盖须合法，report:\n%s", r.String())
		}
	})
	t.Run("singular-audition-contradiction", func(t *testing.T) {
		// 单数 audition 走同一规则（与 auditions[] 等价语义）。
		src := mutate(t, yamlV3(t),
			"      auditions:\n        - {source_kind: material_midi, material: m-step-up, bars: [1, 4], listen_for: 每个音是不是只比前一个高一点点}\n        - {source_kind: material_midi, material: m-step-down, listen_for: 下行级进的方向与平和的语感}\n",
			"      locks: [metronome]\n      audition: {source_kind: material_midi, material: m-step-up, click: false}\n")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleAudition, "flow.nodes[0].audition.click")
	})
}
