package legamedesign

// FIX-AUDITION-CLICK-PER-AUDITION-1：试听侧车携带 auditions[].click（编译透传）。
//
// 口径：PlanAudition.click 是设计源 declarations 的原样搬运（可选；缺省不写键），
// effective 值由装配层（legameassembly）计算，侧车只保证「声明不丢」。

import (
	"testing"
)

// TestS2AuditionPlanCarriesClick 侧车节点 audition 带 click=false 时原样落盘；
// 未声明时 JSON 不出现 click 键（旧文档行为不变）。
func TestS2AuditionPlanCarriesClick(t *testing.T) {
	p := setupS2ExamplePackage(t, "design-midi-audition.yaml", func(src string) string {
		src = addS2Prereqs(t, src, "reference-track", "      lead: human\n      uses_materials: [motif-midi]\n")
		src = mutate(t, src,
			"        chain: chain-clean\n        transport: {loop: true, stop: user}",
			"        chain: chain-clean\n        click: false\n        transport: {loop: true, stop: user}")
		return src
	})
	input := p.s2Input(t)
	res, _ := compileOK(t, input)
	if _, _, err := WriteCompiled(res, input.OutputDir); err != nil {
		t.Fatalf("WriteCompiled: %v", err)
	}
	plan := readPlanJSON(t, input.OutputDir, res.Design.ID)
	nodes := asList(t, plan["nodes"], "nodes")
	if len(nodes) != 1 {
		t.Fatalf("nodes=%v", nodes)
	}
	aud := asMap(t, asMap(t, nodes[0], "nodes[0]")["audition"], "nodes[0].audition")
	click, ok := aud["click"].(bool)
	if !ok || click != false {
		t.Fatalf("侧车 audition.click 须原样携带 false（声明不丢），got %v", aud["click"])
	}
}

// TestS2AuditionPlanOmitsAbsentClick 未声明 click 时侧车不写 click 键（旧 JSON 不变）。
func TestS2AuditionPlanOmitsAbsentClick(t *testing.T) {
	p := setupS2ExamplePackage(t, "design-midi-audition.yaml", func(src string) string {
		return addS2Prereqs(t, src, "reference-track", "      lead: human\n      uses_materials: [motif-midi]\n")
	})
	input := p.s2Input(t)
	res, _ := compileOK(t, input)
	if _, _, err := WriteCompiled(res, input.OutputDir); err != nil {
		t.Fatalf("WriteCompiled: %v", err)
	}
	plan := readPlanJSON(t, input.OutputDir, res.Design.ID)
	aud := asMap(t, asMap(t, asList(t, plan["nodes"], "nodes")[0], "nodes[0]")["audition"], "audition")
	if _, present := aud["click"]; present {
		t.Fatalf("未声明 click 时侧车不得写 click 键（旧文档行为不变），got %v", aud["click"])
	}
}
