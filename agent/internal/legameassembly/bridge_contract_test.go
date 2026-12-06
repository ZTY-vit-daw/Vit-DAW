package legameassembly

// 609-D 桥接契约 v3 钉住测试（卡面 2026-12-04 恢复裁定）：
//   - 多试听顺序：s1/s2/s5/s12 的 auditions[] 按设计源声明序装配（不再从 show[1:] 反推）；
//   - 乐器缺省分支：audition 不声明 instrument = 设计源默认乐器（609-C 契约②）；
//   - 弱起材料窗口换算：三材料（pitch-large-leap / contour-smooth / contour-wave）
//     × v1/v2 的设计源 [1,4] + pickup_beats → 运行期/课程文档 [0,4]；
//   - 设计源缺 v3 词汇（kind/click_enabled/answer.form）= 桥报错停止（不回落常量）。
//
// `10 纪律：只读 coord/ 课例包；零写盘、零 LLM、零栈。

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/legamedesign"
)

// findDesignNode 按 id 取设计源节点（缺失 = 测试失败）。
func findDesignNode(t *testing.T, d *legamedesign.Design, id string) *legamedesign.Node {
	t.Helper()
	for i := range d.Flow.Nodes {
		if d.Flow.Nodes[i].ID == id {
			return &d.Flow.Nodes[i]
		}
	}
	t.Fatalf("设计源缺节点 %q", id)
	return nil
}

func stringPtr(s string) *string { return &s }

// TestBridgeAuditionOrderFromDesign 钉住多试听还原顺序（v3：auditions[] 声明序）。
func TestBridgeAuditionOrderFromDesign(t *testing.T) {
	p := unit2Fixtures(t)
	design := parseUnit2Design(t, p)
	bridge, err := Assemble(design, p.designInputs())
	if err != nil {
		t.Fatalf("设计源装配失败: %v", err)
	}
	cases := map[string][]string{
		"s1":         {"pitch-repeat-v2", "pitch-repeat-lieshimuqian"},
		"s2":         {"pitch-step-up-v2", "pitch-step-down-v2"},
		"s5":         {"rhythm-long-short-v2", "rhythm-long-short-v2"},
		"s12_listen": {"analysis-huainian-v2", "analysis-xiaocao-v2"},
	}
	for nodeID, wantRefs := range cases {
		node := findDesignNode(t, design, nodeID)
		if len(node.Auditions) != 2 || len(wantRefs) != 2 {
			t.Fatalf("%s 设计源 auditions 须恰 2 条（声明序钉住），got %d", nodeID, len(node.Auditions))
		}
		body, ok := bridge.TeachBodies[nodeID]
		if !ok {
			t.Fatalf("%s 讲稿块缺席", nodeID)
		}
		if len(body.Audition) != 2 {
			t.Fatalf("%s 装配试听须 2 条，got %d: %+v", nodeID, len(body.Audition), body.Audition)
		}
		for k := range wantRefs {
			if node.Auditions[k].Material == nil || *node.Auditions[k].Material != wantRefs[k] {
				t.Fatalf("%s auditions[%d] 设计源 ref 不符: %+v", nodeID, k, node.Auditions[k].Material)
			}
			if body.Audition[k].Ref != wantRefs[k] {
				t.Fatalf("%s 装配 auditions[%d] 顺序/ref 不符：got %q want %q（须按声明序）",
					nodeID, k, body.Audition[k].Ref, wantRefs[k])
			}
			wantListenFor := ""
			if node.Auditions[k].ListenFor != nil {
				wantListenFor = *node.Auditions[k].ListenFor
			}
			if body.Audition[k].ListenFor != wantListenFor {
				t.Fatalf("%s 装配 auditions[%d].listen_for=%q ≠ 设计源 %q", nodeID, k, body.Audition[k].ListenFor, wantListenFor)
			}
		}
	}
	// s5 第二条窗口 [3,3] 原样（非弱起窗不做 +1/弱起换算）。
	s5 := bridge.TeachBodies["s5"]
	if s5.Audition[1].Bars != [2]int{3, 3} {
		t.Fatalf("s5 第二条试听窗口须 [3,3]（a≥1 原样），got %v", s5.Audition[1].Bars)
	}
}

// TestBridgeInstrumentDefaultBranch 钉住乐器缺省分支（节点不声明 instrument = 默认乐器）。
func TestBridgeInstrumentDefaultBranch(t *testing.T) {
	p := unit2Fixtures(t)
	design := parseUnit2Design(t, p)
	bridge, err := Assemble(design, p.designInputs())
	if err != nil {
		t.Fatalf("设计源装配失败: %v", err)
	}
	if len(bridge.Instruments.Items) != 2 {
		t.Fatalf("unit2 设计源 instruments 须 2 条，got %d", len(bridge.Instruments.Items))
	}
	if want := design.Instruments[0].ID; bridge.Instruments.DefaultID != want {
		t.Fatalf("默认乐器须=设计源 instruments[0].id %q，got %q", want, bridge.Instruments.DefaultID)
	}
	hadAudition := 0
	for i := range design.Flow.Nodes {
		node := &design.Flow.Nodes[i]
		auditions := node.Auditions
		if auditions == nil && node.Audition != nil {
			auditions = []legamedesign.Audition{*node.Audition}
		}
		for k := range auditions {
			hadAudition++
			if auditions[k].Instrument != nil {
				t.Fatalf("unit2 设计源 auditions[%d] 不应显式声明 instrument（缺省分支用例前提），got %q", k, *auditions[k].Instrument)
			}
			item, ok := ResolveAuditionInstrument(bridge.Instruments, &auditions[k])
			if !ok {
				t.Fatalf("节点 %s auditions[%d] 缺省乐器分支未命中（应回落默认乐器）", node.ID, k)
			}
			if item.ID != bridge.Instruments.DefaultID {
				t.Fatalf("节点 %s auditions[%d] 缺省分支乐器=%q，应=默认 %q", node.ID, k, item.ID, bridge.Instruments.DefaultID)
			}
		}
	}
	if hadAudition == 0 {
		t.Fatalf("unit2 设计源无 auditions（缺省分支用例前提不成立）")
	}
	// 显式声明：命中该乐器。
	explicit := &legamedesign.Audition{Instrument: stringPtr(bridge.Instruments.Items[1].ID)}
	item, ok := ResolveAuditionInstrument(bridge.Instruments, explicit)
	if !ok || item.ID != bridge.Instruments.Items[1].ID {
		t.Fatalf("显式 instrument 分支未命中：got %+v ok=%v", item, ok)
	}
	// 无乐器设计源：缺省分支不命中（不造常量；由运行期缺省口径处理）。
	if _, ok := ResolveAuditionInstrument(InstrumentPlan{}, &legamedesign.Audition{}); ok {
		t.Fatalf("无 instruments 的设计源不应凭空解析出乐器")
	}
	// 显式引用不存在乐器：不静默回落默认。
	if _, ok := ResolveAuditionInstrument(bridge.Instruments, &legamedesign.Audition{Instrument: stringPtr("missing-instrument")}); ok {
		t.Fatalf("显式声明不存在的乐器不应回落默认乐器")
	}
}

// TestBridgePickupWindowConversion 钉住弱起材料窗口换算（三材料 × v1/v2）。
func TestBridgePickupWindowConversion(t *testing.T) {
	p := unit2Fixtures(t)
	design := parseUnit2Design(t, p)
	bridge, err := Assemble(design, p.designInputs())
	if err != nil {
		t.Fatalf("设计源装配失败: %v", err)
	}
	// 材料弱起量表（609-C：读数卷第 1 小节起始拍；v1/v2 同值）。
	wantPickup := map[string]float64{
		"pitch-large-leap": 1, "pitch-large-leap-v2": 1,
		"contour-smooth": 0.5, "contour-smooth-v2": 0.5,
		"contour-wave": 1, "contour-wave-v2": 1,
	}
	gotPickup := map[string]float64{}
	for _, m := range bridge.Materials {
		gotPickup[m.ID] = m.PickupBeats
	}
	for material, want := range wantPickup {
		if got, ok := gotPickup[material]; !ok || got != want {
			t.Fatalf("材料 %q pickup_beats 装配未命中：got %v（ok=%v）want %v", material, got, ok, want)
		}
	}

	type windowCase struct {
		nodeID   string
		material string
		audition bool // true=试听条目，false=Score(show[0])
	}
	cases := []windowCase{
		{"s3", "pitch-large-leap-v2", false},                  // v1：谱例
		{"s3", "pitch-large-leap-v2", true},                   // v2：试听
		{"s10", "contour-smooth", false},                      // v1：谱例
		{"s10", "contour-smooth-v2", true},                    // v2：试听
		{"s11", "contour-wave", false},                        // v1：谱例
		{"s11", "contour-wave-v2", true},                      // v2：试听
		{"s15_form_gentle_motion", "contour-smooth-v2", true}, // v2：试听
		{"s16_form_undulating", "contour-wave-v2", true},      // v2：试听
	}
	for _, tc := range cases {
		node := findDesignNode(t, design, tc.nodeID)
		body := bridge.TeachBodies[tc.nodeID]
		if tc.audition {
			// 设计源：audition 窗口为 1 基 [1,4]（弱起不占号）。
			found := false
			for k := range node.Auditions {
				if node.Auditions[k].Material != nil && *node.Auditions[k].Material == tc.material {
					found = true
					if got := node.Auditions[k].Bars; len(got) != 2 || got[0] != 1 || got[1] != 4 {
						t.Fatalf("%s 设计源 audition[%s] 窗口须 [1,4]（1 基弱起窗），got %v", tc.nodeID, tc.material, got)
					}
				}
			}
			if !found {
				t.Fatalf("%s 设计源缺 auditions[%s]", tc.nodeID, tc.material)
			}
			matched := false
			for k := range body.Audition {
				if body.Audition[k].Ref == tc.material {
					matched = true
					if body.Audition[k].Bars != [2]int{0, 4} {
						t.Fatalf("%s 装配 audition[%s] 窗口须 [0,4]（弱起导入），got %v", tc.nodeID, tc.material, body.Audition[k].Bars)
					}
				}
			}
			if !matched {
				t.Fatalf("%s 装配缺试听 %s", tc.nodeID, tc.material)
			}
			continue
		}
		if body.Score == nil || body.Score.Ref != tc.material {
			t.Fatalf("%s 装配 Score 须 %q，got %+v", tc.nodeID, tc.material, body.Score)
		}
		if body.Score.Bars != [2]int{0, 4} {
			t.Fatalf("%s 装配 Score[%s] 窗口须 [0,4]（弱起导入），got %v", tc.nodeID, tc.material, body.Score.Bars)
		}
	}

	// 非弱起窗不做换算：1 基页面号原样（s1 [1,4]、s9 [1,8]、s4 [3,3]）。
	for nodeID, want := range map[string][2]int{
		"s1": {1, 4}, "s9": {1, 8}, "s4": {3, 3},
	} {
		body := bridge.TeachBodies[nodeID]
		if body.Score == nil || body.Score.Bars != want {
			t.Fatalf("%s 非弱起 Score 窗口须原样 %v，got %+v", nodeID, want, body.Score)
		}
	}
}

// TestAssembleStopsOnMissingV3Vocab 钉住「设计源缺 v3 词汇 = 停（不回落常量）」。
func TestAssembleStopsOnMissingV3Vocab(t *testing.T) {
	p := unit2Fixtures(t)
	base := parseUnit2Design(t, p)
	clone := func() *legamedesign.Design {
		out := *base
		flow := *base.Flow
		flow.Nodes = append([]legamedesign.Node(nil), base.Flow.Nodes...)
		out.Flow = &flow
		return &out
	}
	t.Run("missing-kind", func(t *testing.T) {
		d := clone()
		node := findDesignNode(t, d, "s2")
		node.Kind = nil
		if _, err := Assemble(d, p.designInputs()); err == nil || !strings.Contains(err.Error(), "kind") {
			t.Fatalf("缺 kind 须报错（不回落缺省），got err=%v", err)
		}
	})
	t.Run("missing-click-enabled", func(t *testing.T) {
		d := clone()
		node := findDesignNode(t, d, "s2")
		node.ClickEnabled = nil
		if _, err := Assemble(d, p.designInputs()); err == nil || !strings.Contains(err.Error(), "click_enabled") {
			t.Fatalf("缺 click_enabled 须报错（不回落缺省），got err=%v", err)
		}
	})
	t.Run("missing-practice1-form", func(t *testing.T) {
		d := clone()
		node := findDesignNode(t, d, "s13_form_free_curve")
		answer := *node.Answer
		answer.Form = nil
		node.Answer = &answer
		if _, err := Assemble(d, p.designInputs()); err == nil || !strings.Contains(err.Error(), "form") {
			t.Fatalf("practice1 缺 answer.form 须报错（不回落缺省），got err=%v", err)
		}
	})
	t.Run("missing-exercise-scope", func(t *testing.T) {
		d := clone()
		node := findDesignNode(t, d, "s13_form_free_curve")
		guidance := *node.Guidance
		guidance.TeachingPoints = nil
		for _, point := range node.Guidance.TeachingPoints {
			if !strings.HasPrefix(point, "范围：") {
				guidance.TeachingPoints = append(guidance.TeachingPoints, point)
			}
		}
		node.Guidance = &guidance
		if _, err := Assemble(d, p.designInputs()); err == nil || !strings.Contains(err.Error(), "范围") {
			t.Fatalf("实践步缺「范围：」题面须报错（设计源表达不了，停），got err=%v", err)
		}
	})
}
