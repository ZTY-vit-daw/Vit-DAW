package legamedesign

// FIX-PRACTICE2-SEED-1：设计源 flow.nodes[].answer_seed 的解析与校验测试。
//
// 形态（内容线在 s17 落地，字段形状见卡）：
//
//	answer_seed: {material: exercise2-prototype, clip_alias: answer2-exercise2-prototype, bars: 2}
//
// 覆盖：正例逐字段读出；kind 作用域（仅 practice2/3）；material 非空/存在/kind=midi；
// clip_alias 非空且与 regions 共用唯一域；bars ≥1；缺省字段=nil（v3 兼容）。
//
// 测试只读 testdata 夹具并以文本变异造负例（与 format_v3_test.go 同法）。

import (
	"strings"
	"testing"
)

// yamlAnswerSeedPractice2 把 v3 正例的 s13（practice1）改成 practice2 + answer_seed。
func yamlAnswerSeedPractice2(t *testing.T) string {
	t.Helper()
	src := yamlV3(t)
	anchor := "      kind: practice1_form\n      click_enabled: false\n      answer:\n        grid: eighth\n        form: free_curve\n"
	replacement := "      kind: practice2_technique\n      click_enabled: false\n      answer_seed: {material: m-step-up, clip_alias: seed-s13, bars: 2}\n"
	if !strings.Contains(src, anchor) {
		t.Fatalf("v3 夹具锚点漂移（practice1_form 段），请同步 format-v3/teaching-flow.yaml")
	}
	return strings.Replace(src, anchor, replacement, 1)
}

func parseAnswerSeed(t *testing.T, src string) (*Design, *Report) {
	t.Helper()
	d, r := Parse([]byte(src))
	if r == nil {
		t.Fatalf("Parse 返回 nil report")
	}
	return d, r
}

// TestAnswerSeedParsesAndValidates 正例：逐字段读出、0 E。
func TestAnswerSeedParsesAndValidates(t *testing.T) {
	d, r := parseAnswerSeed(t, yamlAnswerSeedPractice2(t))
	if d == nil || r.HasErrors() {
		t.Fatalf("answer_seed 正例须可解析且 0 E（report:\n%s）", r.String())
	}
	var s13 *Node
	for i := range d.Flow.Nodes {
		if d.Flow.Nodes[i].ID == "s13" {
			s13 = &d.Flow.Nodes[i]
		}
	}
	if s13 == nil || s13.AnswerSeed == nil {
		t.Fatalf("s13.answer_seed 未解析：%+v", s13)
	}
	if s13.AnswerSeed.Material != "m-step-up" || s13.AnswerSeed.ClipAlias != "seed-s13" || s13.AnswerSeed.Bars != 2 {
		t.Fatalf("answer_seed 字段解析不符：%+v", *s13.AnswerSeed)
	}
	// v3 兼容：未声明 answer_seed 的节点保持 nil。
	for _, id := range []string{"s2", "s21"} {
		for i := range d.Flow.Nodes {
			if d.Flow.Nodes[i].ID == id && d.Flow.Nodes[i].AnswerSeed != nil {
				t.Fatalf("%s 未声明 answer_seed 须为 nil：%+v", id, d.Flow.Nodes[i].AnswerSeed)
			}
		}
	}
}

// TestAnswerSeedRejectsOutsidePractice2And3 kind 作用域：knowledge/closing 声明= E。
func TestAnswerSeedRejectsOutsidePractice2And3(t *testing.T) {
	src := strings.Replace(yamlAnswerSeedPractice2(t), "      kind: practice2_technique\n", "      kind: knowledge\n", 1)
	_, r := parseAnswerSeed(t, src)
	if !hasRuleError(r, "answer_seed 仅 practice2_technique/practice3_reference") {
		t.Fatalf("kind=knowledge 声明 answer_seed 应报 E（report:\n%s）", r.String())
	}
}

// TestAnswerSeedMaterialRules material 空/悬空/非 MIDI = E。
func TestAnswerSeedMaterialRules(t *testing.T) {
	cases := []struct {
		name string
		to   string
		want string
	}{
		{"empty-material", "answer_seed: {clip_alias: seed-s13, bars: 2}", "material 必填且非空"},
		{"unknown-material", "answer_seed: {material: m-nope, clip_alias: seed-s13, bars: 2}", "REF-SEED-MAT"},
		{"image-material", "answer_seed: {material: m-page-019, clip_alias: seed-s13, bars: 2}", "须为 midi"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(yamlAnswerSeedPractice2(t),
				"answer_seed: {material: m-step-up, clip_alias: seed-s13, bars: 2}", tc.to, 1)
			_, r := parseAnswerSeed(t, src)
			if !hasRuleError(r, tc.want) {
				t.Fatalf("%s 应报 E（report:\n%s）", tc.name, r.String())
			}
		})
	}
}

// TestAnswerSeedClipAliasRules clip_alias 空/跨节点重复 = E（与 regions 共用唯一域）。
func TestAnswerSeedClipAliasRules(t *testing.T) {
	t.Run("empty-alias", func(t *testing.T) {
		src := strings.Replace(yamlAnswerSeedPractice2(t),
			"answer_seed: {material: m-step-up, clip_alias: seed-s13, bars: 2}",
			`answer_seed: {material: m-step-up, clip_alias: "", bars: 2}`, 1)
		_, r := parseAnswerSeed(t, src)
		if !hasRuleError(r, "clip_alias 必填且非空") {
			t.Fatalf("空 clip_alias 应报 E（report:\n%s）", r.String())
		}
	})
	t.Run("duplicate-across-nodes", func(t *testing.T) {
		src := strings.Replace(yamlAnswerSeedPractice2(t),
			"      kind: closing\n",
			"      kind: practice2_technique\n      answer_seed: {material: m-step-down, clip_alias: seed-s13, bars: 2}\n", 1)
		_, r := parseAnswerSeed(t, src)
		if !hasRuleError(r, "跨区域重复") {
			t.Fatalf("clip_alias 跨节点重复应报 E（report:\n%s）", r.String())
		}
	})
}

// TestAnswerSeedBarsRules bars 0/负 = E。
func TestAnswerSeedBarsRules(t *testing.T) {
	for _, bars := range []string{"0", "-1"} {
		src := strings.Replace(yamlAnswerSeedPractice2(t),
			"clip_alias: seed-s13, bars: 2}", "clip_alias: seed-s13, bars: "+bars+"}", 1)
		_, r := parseAnswerSeed(t, src)
		if !hasRuleError(r, "bars 须 ≥1") {
			t.Fatalf("bars=%s 应报 E（report:\n%s）", bars, r.String())
		}
	}
}

// hasRuleError 报告诊断里是否含指定文案的 E。
func hasRuleError(r *Report, needle string) bool {
	if r == nil {
		return false
	}
	for _, d := range r.Errors() {
		if strings.Contains(d.Message, needle) {
			return true
		}
	}
	return false
}
