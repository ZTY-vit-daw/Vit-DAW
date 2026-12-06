package legamedesign

// 617 LEGAME-FORMAT-V3-1（格式 v3：教学流词汇）测试——行为面（YAML→E/W/I）与结构读出。
//
// 口径：coord/cards/todo/2026-12-04-617-LEGAME-FORMAT-V3-1.md +
// coord/decisions/2026-12-04-legame-format-v3-teaching-vocab.md（617 冻结草案；
// lead 2026-12-04 口述修订：form 无 answer 结构不可达→不设 E-REQ；click 负例改用
// 真正的非布尔值；`"yes"` 被 yaml.v3 按 YAML 1.1 兼容解为 true 属已知行为，不在本测试钉住）。
//
// 覆盖：
//   - 正例 testdata/format-v3/teaching-flow.yaml（2–3 节点覆盖五类字段）：0 E、逐字段读出；
//   - 正例守卫：`answer: {form: free_curve}`（无 grid/durations）合法（566 口径 grid 缺省）；
//   - 负例 8 类：kind 闭集外 / answer.form 闭集外 / click_enabled 非布尔（解码报错，
//     字符串+整数两用例）/ audition 与 auditions 互斥 / auditions 空列表 /
//     auditions[i] 沿用既有 audition 规则（混写、材料 kind、listen_for 空）/ figures
//     material kind≠image / figures 缺 material（+ 悬空 E-REF）；
//   - 兼容：旧字段/旧文档诊断不变由既有 v1/v2 测试与 13 份文档对拍守卫（见 run 目录）。
//
// `10 纪律：测试只读 testdata 夹具；无运行时写盘（如需写盘只落 t.TempDir()）。

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---- 示例夹具：testdata/format-v3/ ----

func readFormatV3Fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "format-v3", name))
	if err != nil {
		t.Fatalf("读取 v3 格式示例 %s 失败: %v", name, err)
	}
	// 仓库 core.autocrlf=true：干净检出为 CRLF；归一为 LF 供文本变异锚点使用。
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

// yamlV3 返回 v3 教学流最小正例文本（作为负例变异的基线）。
func yamlV3(t *testing.T) string {
	t.Helper()
	return string(readFormatV3Fixture(t, "teaching-flow.yaml"))
}

// yamlV3AuditionsBlock 是 s2 的 auditions[] 段（负例替换锚点）。
const yamlV3AuditionsBlock = `      auditions:
        - {source_kind: material_midi, material: m-step-up, bars: [1, 4], listen_for: 每个音是不是只比前一个高一点点}
        - {source_kind: material_midi, material: m-step-down, listen_for: 下行级进的方向与平和的语感}
`

// ============================================================================
// 全量正例：testdata/format-v3/teaching-flow.yaml（0 E / 0 W / 3 I；逐字段读出）
// ============================================================================

func TestFormatV3TeachingFlowExample(t *testing.T) {
	d, r := Parse(readFormatV3Fixture(t, "teaching-flow.yaml"))
	if d == nil || r.HasErrors() {
		t.Fatalf("v3 教学流正例须 0 E（report:\n%s）", r.String())
	}
	// 新字段合法使用不产生 W；I 恰 3 条 = evidence_recording/submission/completion 段缺省注入。
	if got := len(r.Warnings()); got != 0 {
		t.Fatalf("v3 正例 W 须 0 条，got %d:\n%s", got, r.String())
	}
	if got := len(r.Infos()); got != 3 {
		t.Fatalf("v3 正例 I 须恰 3 条（三段缺省注入），got %d:\n%s", got, r.String())
	}
	if d.Flow == nil || len(d.Flow.Nodes) != 3 {
		t.Fatalf("flow.nodes 须 3 个，got %+v", d.Flow)
	}

	// ---- node[0] s2：kind / click_enabled / figures[] / auditions[]（含 listen_for）----
	s2 := d.Flow.Nodes[0]
	if s2.ID != "s2" {
		t.Fatalf("node[0].id 解析不符: %q", s2.ID)
	}
	if s2.Kind == nil || *s2.Kind != "knowledge" {
		t.Fatalf("node[0].kind 解析不符: %+v", s2.Kind)
	}
	if s2.ClickEnabled == nil || *s2.ClickEnabled != true {
		t.Fatalf("node[0].click_enabled 解析不符: %+v", s2.ClickEnabled)
	}
	if s2.Audition != nil {
		t.Fatalf("单数 audition 缺省须 nil，got %+v", s2.Audition)
	}
	if len(s2.Auditions) != 2 {
		t.Fatalf("node[0].auditions 须 2 条，got %d: %+v", len(s2.Auditions), s2.Auditions)
	}
	a0, a1 := s2.Auditions[0], s2.Auditions[1]
	if a0.SourceKind == nil || *a0.SourceKind != "material_midi" || a0.Material == nil || *a0.Material != "m-step-up" {
		t.Fatalf("auditions[0] 来源解析不符: %+v", a0)
	}
	if len(a0.Bars) != 2 || a0.Bars[0] != 1 || a0.Bars[1] != 4 {
		t.Fatalf("auditions[0].bars 解析不符: %+v", a0.Bars)
	}
	if a0.ListenFor == nil || *a0.ListenFor != "每个音是不是只比前一个高一点点" {
		t.Fatalf("auditions[0].listen_for 解析不符: %+v", a0.ListenFor)
	}
	if a1.Material == nil || *a1.Material != "m-step-down" || len(a1.Bars) != 0 {
		t.Fatalf("auditions[1] 解析不符: %+v", a1)
	}
	if a1.ListenFor == nil || *a1.ListenFor != "下行级进的方向与平和的语感" {
		t.Fatalf("auditions[1].listen_for 解析不符: %+v", a1.ListenFor)
	}
	if len(s2.Figures) != 2 {
		t.Fatalf("node[0].figures 须 2 条，got %d: %+v", len(s2.Figures), s2.Figures)
	}
	if got := s2.Figures[0]; got.Material != "m-page-019" || got.Caption != "教材第 19 页：《小白菜》的下行级进。" {
		t.Fatalf("figures[0] 解析不符: %+v", got)
	}
	if got := s2.Figures[1]; got.Material != "m-page-019" || got.Caption != "" {
		t.Fatalf("figures[1]（caption 可选缺省）解析不符: %+v", got)
	}
	if len(s2.Show) != 1 || s2.Show[0].Material != "m-step-up" {
		t.Fatalf("node[0].show（旧字段）解析不符: %+v", s2.Show)
	}

	// ---- node[1] s13：kind=practice1_form / click_enabled=false（显式） / answer.form ----
	s13 := d.Flow.Nodes[1]
	if s13.Kind == nil || *s13.Kind != "practice1_form" {
		t.Fatalf("node[1].kind 解析不符: %+v", s13.Kind)
	}
	if s13.ClickEnabled == nil || *s13.ClickEnabled != false {
		t.Fatalf("node[1].click_enabled 须显式 false，got %+v", s13.ClickEnabled)
	}
	if s13.Answer == nil || s13.Answer.Grid == nil || *s13.Answer.Grid != "eighth" {
		t.Fatalf("node[1].answer.grid 解析不符: %+v", s13.Answer)
	}
	if s13.Answer.Form == nil || *s13.Answer.Form != "free_curve" {
		t.Fatalf("node[1].answer.form 解析不符: %+v", s13.Answer.Form)
	}

	// ---- node[2] s21：kind=closing；click/auditions/figures 缺省 = 既有行为 ----
	s21 := d.Flow.Nodes[2]
	if s21.Kind == nil || *s21.Kind != "closing" {
		t.Fatalf("node[2].kind 解析不符: %+v", s21.Kind)
	}
	if s21.ClickEnabled != nil {
		t.Fatalf("click_enabled 缺省须 nil（=false 语义，不注入），got %+v", s21.ClickEnabled)
	}
	if s21.Audition != nil || s21.Auditions != nil || s21.Figures != nil {
		t.Fatalf("node[2] 新字段缺省须 nil（既有行为不变），got audition=%+v auditions=%+v figures=%+v",
			s21.Audition, s21.Auditions, s21.Figures)
	}
}

// TestFormatV3AnswerFormWithoutGrid 守卫 lead 裁定的正例：`answer: {form: free_curve}`
// 不带 grid/durations 合法（566 口径空 grid = 缺省十六分；form 不附加「须有 grid」限制）。
func TestFormatV3AnswerFormWithoutGrid(t *testing.T) {
	src := mutate(t, yamlV3(t), "        grid: eighth\n", "")
	d, r := Parse([]byte(src))
	if d == nil || r.HasErrors() {
		t.Fatalf("answer 仅 form（无 grid/durations）须 0 E（report:\n%s）", r.String())
	}
	ans := d.Flow.Nodes[1].Answer
	if ans == nil || ans.Form == nil || *ans.Form != "free_curve" {
		t.Fatalf("form 须可从无 grid 的 answer 读出: %+v", ans)
	}
	if ans.Grid != nil || len(ans.Durations) != 0 {
		t.Fatalf("grid/durations 须缺省: %+v", ans)
	}
}

// ============================================================================
// 负例 1/8：kind 闭集外（E-SCHEMA，路径 flow.nodes[i].kind）
// ============================================================================

func TestFormatV3KindClosedSet(t *testing.T) {
	t.Run("unknown-kind", func(t *testing.T) {
		src := mutate(t, yamlV3(t), "      kind: knowledge\n", "      kind: lecture\n")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "flow.nodes[0].kind")
		if !strings.Contains(d.Message, "opening") || !strings.Contains(d.Message, "closing") {
			t.Fatalf("E-SCHEMA 须说明 8 值闭集，got: %s", d.Message)
		}
	})
	t.Run("empty-kind", func(t *testing.T) {
		src := mutate(t, yamlV3(t), "      kind: knowledge\n", "      kind: \"\"\n")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "flow.nodes[0].kind")
	})
}

// ============================================================================
// 负例 2/8：answer.form 闭集外（E-SCHEMA，路径 flow.nodes[i].answer.form）
// ============================================================================

func TestFormatV3AnswerFormClosedSet(t *testing.T) {
	src := mutate(t, yamlV3(t), "        form: free_curve\n", "        form: swing\n")
	d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "flow.nodes[1].answer.form")
	if !strings.Contains(d.Message, "free_curve") || !strings.Contains(d.Message, "undulating") {
		t.Fatalf("E-SCHEMA 须说明 4 值闭集，got: %s", d.Message)
	}
}

// ============================================================================
// 负例 3/8：click_enabled 非布尔 → YAML 解码报 E-SCHEMA（字符串与整数两用例）
// 已知行为（不钉绿测）：yaml.v3 按 YAML 1.1 兼容把 "yes"/yes/"on" 装入 typed bool=true。
// ============================================================================

func TestFormatV3ClickEnabledType(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"string", `"loud"`},
		{"int", "1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := mutate(t, yamlV3(t), "      click_enabled: true\n", "      click_enabled: "+tc.value+"\n")
			r := reportOf(t, src, Options{})
			d := assertDiag(t, r, SeverityError, RuleSchema, "") // 解码错误无字段路径（Parse 聚合）
			if !strings.Contains(d.Message, "cannot unmarshal") || !strings.Contains(d.Message, "bool") {
				t.Fatalf("click_enabled 非布尔须解码失败并指向 bool，got: %s", d.Message)
			}
		})
	}
}

// ============================================================================
// 负例 4/8：audition（单数）与 auditions[] 同时出现 = E-SCHEMA
// ============================================================================

func TestFormatV3AuditionsMutualExclusion(t *testing.T) {
	singular := "      audition:\n        source_kind: material_midi\n        material: m-step-up\n"
	src := mutate(t, yamlV3(t), yamlV3AuditionsBlock, singular+yamlV3AuditionsBlock)
	d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "flow.nodes[0].auditions")
	if !strings.Contains(d.Message, "互斥") {
		t.Fatalf("E-SCHEMA 须说明单数/列表互斥，got: %s", d.Message)
	}
}

// ============================================================================
// 负例 5/8：auditions 存在但空列表 = E-REQ
// ============================================================================

func TestFormatV3AuditionsEmpty(t *testing.T) {
	src := mutate(t, yamlV3(t), yamlV3AuditionsBlock, "      auditions: []\n")
	d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "flow.nodes[0].auditions")
	if !strings.Contains(d.Message, "至少 1 条") {
		t.Fatalf("E-REQ 须说明空列表非法，got: %s", d.Message)
	}
}

// ============================================================================
// 负例 6/8：auditions[i] 沿用既有 audition 全部规则（路径前缀 auditions[i]）
// ============================================================================

func TestFormatV3AuditionsEntryRules(t *testing.T) {
	const second = "        - {source_kind: material_midi, material: m-step-down, listen_for: 下行级进的方向与平和的语感}\n"
	t.Run("source-field-mixed", func(t *testing.T) {
		// source_kind=material_midi 又声明 step（四类来源互斥）→ E-AUD，路径含 auditions[1]。
		src := mutate(t, yamlV3(t), second,
			"        - {source_kind: material_midi, material: m-step-down, step: s2, listen_for: 下行级进的方向与平和的语感}\n")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleAudition, "flow.nodes[0].auditions[1].step")
		if !strings.Contains(d.Message, "混写") {
			t.Fatalf("E-AUD 须说明来源字段混写，got: %s", d.Message)
		}
	})
	t.Run("material-kind-mismatch", func(t *testing.T) {
		// material_midi 引用 image 材料 → 沿用现有材料 kind 匹配规则（E-AUD）。
		src := mutate(t, yamlV3(t), second,
			"        - {source_kind: material_midi, material: m-page-019, listen_for: 下行级进的方向与平和的语感}\n")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleAudition, "flow.nodes[0].auditions[1].material")
	})
	t.Run("listen-for-empty", func(t *testing.T) {
		src := mutate(t, yamlV3(t), "listen_for: 每个音是不是只比前一个高一点点}", `listen_for: ""}`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "flow.nodes[0].auditions[0].listen_for")
	})
}

// ============================================================================
// 负例 7/8：figures[].material 的 kind ≠ image = E-SCHEMA
// ============================================================================

func TestFormatV3FiguresMaterialKind(t *testing.T) {
	src := mutate(t, yamlV3(t),
		`        - {material: m-page-019, caption: "教材第 19 页：《小白菜》的下行级进。"}`+"\n",
		`        - {material: m-step-up, caption: "教材第 19 页：《小白菜》的下行级进。"}`+"\n")
	d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "flow.nodes[0].figures[0].material")
	if !strings.Contains(d.Message, "image") {
		t.Fatalf("E-SCHEMA 须说明 material kind 须为 image，got: %s", d.Message)
	}
}

// ============================================================================
// 负例 8/8：figures[].material 缺失 = E-REQ（悬空 = E-REF 同组守卫）
// ============================================================================

func TestFormatV3FiguresMaterialMissing(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		src := mutate(t, yamlV3(t),
			`        - {material: m-page-019, caption: "教材第 19 页：《小白菜》的下行级进。"}`+"\n",
			`        - {caption: "教材第 19 页：《小白菜》的下行级进。"}`+"\n")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "flow.nodes[0].figures[0].material")
	})
	t.Run("dangling", func(t *testing.T) {
		src := mutate(t, yamlV3(t),
			`        - {material: m-page-019, caption: "教材第 19 页：《小白菜》的下行级进。"}`+"\n",
			`        - {material: m-nope, caption: "教材第 19 页：《小白菜》的下行级进。"}`+"\n")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRef, "flow.nodes[0].figures[0].material")
	})
}
