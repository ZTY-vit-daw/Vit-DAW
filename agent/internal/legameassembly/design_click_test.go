package legameassembly

// FIX-AUDITION-CLICK-PER-AUDITION-1：讲稿试听条目携带 effective click。
//
// 口径（用户 2026-12-06 裁定）：click 是节点/试听属性；装配层算 effective 值——
// auditions[].click 有值用值，缺省继承节点 click_enabled。装配产物
// lessonrun.TeachAudition.Click 即该 effective 真值（面板只读显示、运行期原样下发）。

import (
	"testing"

	"vit-daw-agent/internal/legamedesign"
	"vit-daw-agent/internal/lessonrun"
)

func designClickBool(v bool) *bool { return &v }

// clickDesign 造一个只有材料/节点/试听的极简设计源（装配桥只读字段）。
func clickDesign(nodeClick *bool, auditions []legamedesign.Audition) *legamedesign.Design {
	material := &legamedesign.Material{ID: "m-step-up", Kind: "midi", Purpose: "试听", Source: "test"}
	return &legamedesign.Design{
		ID:        "click-design",
		Materials: []legamedesign.Material{*material},
		Flow: &legamedesign.Flow{
			Progression: "ordered",
			Nodes: []legamedesign.Node{{
				ID: "s1", Title: "试听", Task: "听", Lead: "human",
				Kind:         stringPtr("knowledge"),
				ClickEnabled: nodeClick,
				Auditions:    auditions,
			}},
		},
	}
}

func auditionEntry(click *bool) legamedesign.Audition {
	sourceKind := "material_midi"
	material := "m-step-up"
	bars := []int{1, 4}
	return legamedesign.Audition{SourceKind: &sourceKind, Material: &material, Bars: bars, Click: click}
}

// TestBuildTeachBodyEffectiveClick 覆盖继承与逐条覆盖两种形态。
func TestBuildTeachBodyEffectiveClick(t *testing.T) {
	cases := []struct {
		name      string
		nodeClick *bool
		click     *bool
		want      bool
	}{
		{"inherit-true", designClickBool(true), nil, true},
		{"inherit-false", designClickBool(false), nil, false},
		{"override-false-over-true", designClickBool(true), designClickBool(false), false},
		{"override-true-over-false", designClickBool(false), designClickBool(true), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := clickDesign(tc.nodeClick, []legamedesign.Audition{auditionEntry(tc.click)})
			body, err := buildTeachBody(d, &d.Flow.Nodes[0], buildMaterialIndex(d))
			if err != nil {
				t.Fatalf("buildTeachBody: %v", err)
			}
			if body == nil || len(body.Audition) != 1 {
				t.Fatalf("试听条目须 1 条，got %+v", body)
			}
			entry := body.Audition[0]
			if entry.Click == nil {
				t.Fatalf("装配层必须给出 effective click（不得留 nil 让前端猜）")
			}
			if *entry.Click != tc.want {
				t.Fatalf("effective click=%v，want %v", *entry.Click, tc.want)
			}
		})
	}
}

// TestBuildTeachBodyEffectiveClickMultiple 多条目逐条独立：override 只影响本条。
func TestBuildTeachBodyEffectiveClickMultiple(t *testing.T) {
	second := auditionEntry(designClickBool(false))
	body, err := func() (*lessonrun.TeachBody, error) {
		d := clickDesign(designClickBool(true), []legamedesign.Audition{auditionEntry(nil), second})
		return buildTeachBody(d, &d.Flow.Nodes[0], buildMaterialIndex(d))
	}()
	if err != nil {
		t.Fatalf("buildTeachBody: %v", err)
	}
	if len(body.Audition) != 2 {
		t.Fatalf("试听条目须 2 条，got %+v", body.Audition)
	}
	if body.Audition[0].Click == nil || *body.Audition[0].Click != true {
		t.Fatalf("auditions[0] 缺省继承节点 click=true，got %+v", body.Audition[0].Click)
	}
	if body.Audition[1].Click == nil || *body.Audition[1].Click != false {
		t.Fatalf("auditions[1] 显式 click=false 须保留，got %+v", body.Audition[1].Click)
	}
}
