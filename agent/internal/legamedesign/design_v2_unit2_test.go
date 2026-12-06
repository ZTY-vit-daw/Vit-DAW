package legamedesign

// 609-C UNIT2-DESIGN-SOURCE-1 守护测试（零栈、零写盘；产物入 t.TempDir）：
//   - design.v2.yaml（unit2 课例包）Parse+Validate 0 E；
//   - ValidateAssetFiles 0 E（材料/题库/读数卷/随包文件存在性）；
//   - ValidateCompileReadiness（无覆盖参数）0 E；
//   - Compile（LessonCourseCapabilityBridge + FirstCourseJudgementRegistry）0 E；
//   - 21 节点 id 与课程文档 course.steps[].id 逐项相同（课程文档只做最小 YAML 读取）；
//   - 课程文档每个带题步在设计源对应节点上恰有一条 asks[].ref（unit2-questions#<主用题>）；
//   - 主读数卷副本与原件逐字节相同（sha256；缺任一份则 skip，不因此失败）。
//
// `10 纪律：本测试只读 coord/ 课例包与课程文档；编译产物写 t.TempDir()。

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

// unit2PackageDir 返回 unit2 课例包目录（仓库内 coord/lesson-designs/music-creation-unit2）。
func unit2PackageDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	root, err := filepath.Abs(filepath.Join(wd, "..", "..", ".."))
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	return filepath.Join(root, "coord", "lesson-designs", "music-creation-unit2")
}

// unit2LessonDocument 是课程文档的最小读取面（609-C：步 id 与主用题 ref；
// 618 v3 转写增读权威字段：kind/form/click_enabled、teach.audition[]、teach.images[]）。
type unit2LessonDocument struct {
	Brief struct {
		MusicTask        string `yaml:"music_task"`
		FinalDeliverable string `yaml:"final_deliverable"`
	} `yaml:"brief"`
	Course struct {
		MusicTask        string `yaml:"music_task"`
		FinalDeliverable string `yaml:"final_deliverable"`
		Steps            []struct {
			ID           string `yaml:"id"`
			Title        string `yaml:"title"`
			Kind         string `yaml:"kind"`
			Form         string `yaml:"form"`
			ClickEnabled *bool  `yaml:"click_enabled"` // 课程文档偶有显式声明（s7）；与 装配桥课程骨架夹具 对拍用
			Versions     any    `yaml:"versions"`
			// question.main 只存在于 knowledge 步（map 形态）。
			Question *struct {
				Main string `yaml:"main"`
			} `yaml:"question"`
			ReferenceKey string `yaml:"reference_key"`
			AnswerSeed   *struct {
				Material  string `yaml:"material"`
				ClipAlias string `yaml:"clip_alias"`
				Bars      int    `yaml:"bars"`
			} `yaml:"answer_seed"`
			// teach 是 618 v3 转写的权威来源（audition/images 逐条）。
			Teach struct {
				Text  string `yaml:"text"`
				Score *struct {
					Ref  string `yaml:"ref"`
					Bars []int  `yaml:"bars"`
				} `yaml:"score"`
				Audition []struct {
					Ref       string `yaml:"ref"`
					Bars      []int  `yaml:"bars"`
					ListenFor string `yaml:"listen_for"`
				} `yaml:"audition"`
				Images []struct {
					File    string `yaml:"file"`
					Caption string `yaml:"caption"`
				} `yaml:"images"`
			} `yaml:"teach"`
		} `yaml:"steps"`
	} `yaml:"course"`
}

func TestUnit2DesignV2(t *testing.T) {
	pkgDir := unit2PackageDir(t)
	designPath := filepath.Join(pkgDir, "design.v2.yaml")
	data, err := os.ReadFile(designPath)
	if os.IsNotExist(err) {
		t.Skipf("设计源未落盘（%s），守护测试跳过", designPath)
	}
	if err != nil {
		t.Fatalf("读取设计源失败: %v", err)
	}

	t.Run("parse-validate-zero-errors", func(t *testing.T) {
		d, r := Parse(data)
		if d == nil || r.HasErrors() {
			t.Fatalf("design.v2 须 Parse 0 E:\n%s", r.String())
		}
	})

	d, _ := Parse(data)
	if d == nil {
		t.Fatalf("Parse 返回 nil Design（前置用例已失败）")
	}

	t.Run("asset-files-zero-errors", func(t *testing.T) {
		if ar := ValidateAssetFiles(d, pkgDir); ar.HasErrors() {
			t.Fatalf("design.v2 资产存在性须 0 E:\n%s", ar.String())
		}
	})

	t.Run("compile-readiness-zero-errors", func(t *testing.T) {
		if rr := ValidateCompileReadiness(d, CompileOverrides{}); rr.HasErrors() {
			t.Fatalf("design.v2 编译就绪（无覆盖参数）须 0 E:\n%s", rr.String())
		}
	})

	t.Run("compile-zero-errors", func(t *testing.T) {
		input := CompileInput{
			DesignPath:   designPath,
			PackageRoot:  pkgDir,
			OutputDir:    filepath.Join(t.TempDir(), "out"),
			Judgements:   Unit2LessonJudgementRegistry(), // 609-C 收尾：unit2 专属 T-14 登记表（lead 裁定）
			Capabilities: LessonCourseCapabilityBridge(),
		}
		compiled, r := Compile(input)
		if r.HasErrors() || compiled == nil {
			t.Fatalf("design.v2 Compile 须 0 E:\n%s", r.String())
		}
	})

	t.Run("node-ids-match-lesson-document", func(t *testing.T) {
		docData, err := os.ReadFile(filepath.Join(pkgDir, "lesson-document.v0.yaml"))
		if err != nil {
			t.Fatalf("读取课程文档失败: %v", err)
		}
		var doc unit2LessonDocument
		if err := yaml.Unmarshal(docData, &doc); err != nil {
			t.Fatalf("课程文档最小读取失败: %v", err)
		}
		if len(doc.Course.Steps) != 21 {
			t.Fatalf("课程文档步数须 21，got %d", len(doc.Course.Steps))
		}
		if len(d.Flow.Nodes) != len(doc.Course.Steps) {
			t.Fatalf("设计源节点数 %d ≠ 课程文档步数 %d", len(d.Flow.Nodes), len(doc.Course.Steps))
		}
		for i := range doc.Course.Steps {
			if d.Flow.Nodes[i].ID != doc.Course.Steps[i].ID {
				t.Fatalf("节点[%d] id=%q ≠ 课程步 id=%q（顺序也须相同）", i, d.Flow.Nodes[i].ID, doc.Course.Steps[i].ID)
			}
		}
	})

	t.Run("asked-steps-have-bank-refs", func(t *testing.T) {
		docData, err := os.ReadFile(filepath.Join(pkgDir, "lesson-document.v0.yaml"))
		if err != nil {
			t.Fatalf("读取课程文档失败: %v", err)
		}
		var doc unit2LessonDocument
		if err := yaml.Unmarshal(docData, &doc); err != nil {
			t.Fatalf("课程文档最小读取失败: %v", err)
		}
		nodeByID := map[string]*Node{}
		for i := range d.Flow.Nodes {
			nodeByID[d.Flow.Nodes[i].ID] = &d.Flow.Nodes[i]
		}
		bankIDs := map[string]bool{}
		for _, s := range d.Bank.Sources {
			bankIDs[s.ID] = true
		}
		asked := 0
		for i := range doc.Course.Steps {
			step := &doc.Course.Steps[i]
			if step.Question == nil || step.Question.Main == "" {
				continue
			}
			asked++
			node := nodeByID[step.ID]
			if node == nil || len(node.Asks) == 0 {
				t.Fatalf("带题步 %s 在设计源节点上缺少 asks", step.ID)
			}
			want := "unit2-questions#" + step.Question.Main
			found := false
			for _, ask := range node.Asks {
				if ask.Ref == nil {
					continue
				}
				const prefix = "unit2-questions#"
				if len(*ask.Ref) > len(prefix) && (*ask.Ref)[:len(prefix)] == prefix {
					if !bankIDs["unit2-questions"] {
						t.Fatalf("asks.ref 前缀 unit2-questions 不在 bank.sources[].id")
					}
					if *ask.Ref == want {
						found = true
					}
				}
			}
			if !found {
				t.Fatalf("步 %s 须有 asks[].ref=%q", step.ID, want)
			}
		}
		if asked != 11 {
			t.Fatalf("课程文档带主用题的步须 11 个，got %d", asked)
		}
	})
}

// ============================================================================
// 618 UNIT2-DESIGN-V3-RESYNC-1：v3 教学流词汇逐节点对拍（在 609-C 既有断言之外只加断言）
// ============================================================================

// TestUnit2DesignV3Resync 守卫 design.v2.yaml 21 节点的 v3 转写与权威源逐项一致：
//   - kind / form = 课程文档 course.steps[]，并与 lessonrun.装配桥课程骨架夹具 的 StepConfig 对拍；
//   - click_enabled = 装配桥课程骨架夹具().ClickEnabled 真值（逐节点抄，不用 kind 推）；
//   - auditions[] = 课程文档 teach.audition[] 逐条（bars 按 609-C 换算：[0,n]→[1,n]；
//     listen_for 原文）+ s18 的 593 引擎写死 ref 显式登记 1 条（lead 2026-12-04 裁定 b；
//     总数 20 = 课程文档 19 + 登记 1）；单数 audition 已删除；
//   - figures[] = 课程文档 teach.images[] 逐条（file→materials 同 file 的 image 材料 id；
//     caption 原文），总 22；逐节点计数与 caption 非空；
//   - 闭集：kind ∈ NodeKinds、form ∈ AnswerForms；三族计数 = kind 21 / click 21 / form 4。
func TestUnit2DesignV3Resync(t *testing.T) {
	pkgDir := unit2PackageDir(t)
	data, err := os.ReadFile(filepath.Join(pkgDir, "design.v2.yaml"))
	if err != nil {
		t.Fatalf("读取设计源失败: %v", err)
	}
	d, r := Parse(data)
	if d == nil || r.HasErrors() {
		t.Fatalf("design.v2 须 Parse 0 E:\n%s", r.String())
	}
	docData, err := os.ReadFile(filepath.Join(pkgDir, "lesson-document.v0.yaml"))
	if err != nil {
		t.Fatalf("读取课程文档失败: %v", err)
	}
	var doc unit2LessonDocument
	if err := yaml.Unmarshal(docData, &doc); err != nil {
		t.Fatalf("课程文档最小读取失败: %v", err)
	}
	course := unit2CourseFixture()
	if d.Flow == nil || len(d.Flow.Nodes) != 21 || len(doc.Course.Steps) != 21 || len(course.Steps) != 21 {
		t.Fatalf("节点数须 design/doc/default = 21/21/21，got %d/%d/%d", len(d.Flow.Nodes), len(doc.Course.Steps), len(course.Steps))
	}
	imageByFile := map[string]string{}
	for _, m := range d.Materials {
		if m.Kind == "image" && m.File != nil && *m.File != "" {
			imageByFile[*m.File] = m.ID
		}
	}
	// 609-C 口径：课程文档弱起窗 [0,n] → 1 基页面小节号 [1,n]；[a,b] a≥1 原样。
	convertBars := func(bars []int) []int {
		if len(bars) == 2 && bars[0] == 0 {
			return []int{1, bars[1]}
		}
		return bars
	}
	nodeByID := map[string]*Node{}
	for i := range d.Flow.Nodes {
		nodeByID[d.Flow.Nodes[i].ID] = &d.Flow.Nodes[i]
	}

	kindCount, clickCount, formCount, auditionCount, figureCount, s18Registered := 0, 0, 0, 0, 0, 0
	for i := range d.Flow.Nodes {
		node := &d.Flow.Nodes[i]
		step := doc.Course.Steps[i]
		cfg := course.Steps[i]
		if node.ID != step.ID || node.ID != cfg.StepID {
			t.Fatalf("节点[%d] id 三源不一致：design=%q doc=%q default=%q", i, node.ID, step.ID, cfg.StepID)
		}

		// ---- kind（21 全显式 + 闭集 + 课程文档/装配桥课程骨架夹具 双源一致）----
		if node.Kind == nil {
			t.Fatalf("node %s 缺 kind（v3 要求 21 节点逐节点显式声明）", node.ID)
		}
		if !enumContains(NodeKinds, *node.Kind) {
			t.Fatalf("node %s kind=%q 不在闭集 %v", node.ID, *node.Kind, NodeKinds)
		}
		if *node.Kind != step.Kind || *node.Kind != cfg.Kind {
			t.Fatalf("node %s kind 三源不一致：design=%q doc=%q default=%q", node.ID, *node.Kind, step.Kind, cfg.Kind)
		}
		kindCount++

		// ---- click_enabled（21 全显式 + 与 装配桥课程骨架夹具 真值逐节点一致，不用 kind 推）----
		if node.ClickEnabled == nil {
			t.Fatalf("node %s 缺 click_enabled（v3 要求 21 节点逐节点显式声明）", node.ID)
		}
		if *node.ClickEnabled != cfg.ClickEnabled {
			t.Fatalf("node %s click_enabled=%v ≠ 装配桥课程骨架夹具.ClickEnabled=%v", node.ID, *node.ClickEnabled, cfg.ClickEnabled)
		}
		if step.ClickEnabled != nil && *step.ClickEnabled != *node.ClickEnabled {
			t.Fatalf("node %s click_enabled=%v 与课程文档显式声明 %v 矛盾", node.ID, *node.ClickEnabled, *step.ClickEnabled)
		}
		clickCount++

		// ---- answer.form（仅 装配桥课程骨架夹具.Form 非空的 4 个实践一节点；闭集）----
		if cfg.Form == "" {
			if node.Answer != nil && node.Answer.Form != nil {
				t.Fatalf("node %s 非实践一节点不得声明 answer.form（got %q）", node.ID, *node.Answer.Form)
			}
		} else {
			if node.Answer == nil || node.Answer.Form == nil {
				t.Fatalf("node %s 实践一节点缺 answer.form（装配桥课程骨架夹具.Form=%q）", node.ID, cfg.Form)
			}
			if *node.Answer.Form != cfg.Form || *node.Answer.Form != step.Form {
				t.Fatalf("node %s form 三源不一致：design=%q doc=%q default=%q", node.ID, *node.Answer.Form, step.Form, cfg.Form)
			}
			if !enumContains(AnswerForms, *node.Answer.Form) {
				t.Fatalf("node %s form=%q 不在闭集 %v", node.ID, *node.Answer.Form, AnswerForms)
			}
			formCount++
		}

		// ---- 单数 audition 已删除；auditions[] 逐条对拍（含 s18 引擎写死登记）----
		if node.Audition != nil {
			t.Fatalf("node %s 仍声明单数 audition（v3 统一写 auditions[]）", node.ID)
		}
		type wantAud struct {
			material  string
			bars      []int
			listenFor string
		}
		var want []wantAud
		for _, a := range step.Teach.Audition {
			want = append(want, wantAud{material: a.Ref, bars: convertBars(a.Bars), listenFor: a.ListenFor})
		}
		registeredHere := 0
		if node.ID == "s18_reference" {
			// lead 2026-12-04 裁定 (b)：609-C 对 593「先听原旋律」引擎写死 ref 的显式化登记，
			// 非新增内容；丢掉会让 609-D 黄金门比 legacy 少一条试听。
			want = append(want, wantAud{material: "reference-sanshilipu-melody-v2"})
			registeredHere = 1
		}
		if len(node.Auditions) != len(want) {
			t.Fatalf("node %s auditions 条数=%d ≠ 权威源 %d（课程文档 %d + 引擎写死登记 %d）",
				node.ID, len(node.Auditions), len(want), len(step.Teach.Audition), registeredHere)
		}
		for k := range want {
			aud := node.Auditions[k]
			if aud.SourceKind == nil || *aud.SourceKind != "material_midi" {
				t.Fatalf("node %s auditions[%d].source_kind 须为 material_midi（got %v）", node.ID, k, aud.SourceKind)
			}
			if aud.Material == nil || *aud.Material != want[k].material {
				t.Fatalf("node %s auditions[%d].material=%v ≠ %q", node.ID, k, aud.Material, want[k].material)
			}
			if !slices.Equal(aud.Bars, want[k].bars) {
				t.Fatalf("node %s auditions[%d].bars=%v ≠ 换算后 %v（609-C [0,n]→[1,n]）", node.ID, k, aud.Bars, want[k].bars)
			}
			if want[k].listenFor == "" {
				if aud.ListenFor != nil {
					t.Fatalf("node %s auditions[%d].listen_for 应缺省（got %q）", node.ID, k, *aud.ListenFor)
				}
			} else if aud.ListenFor == nil || *aud.ListenFor != want[k].listenFor {
				t.Fatalf("node %s auditions[%d].listen_for=%v ≠ %q", node.ID, k, aud.ListenFor, want[k].listenFor)
			}
			auditionCount++
		}
		s18Registered += registeredHere

		// ---- figures[] 逐条对拍（file→image 材料 id + caption 原文；逐节点计数/非空）----
		if len(node.Figures) != len(step.Teach.Images) {
			t.Fatalf("node %s figures 条数=%d ≠ 课程文档 teach.images=%d", node.ID, len(node.Figures), len(step.Teach.Images))
		}
		for k, im := range step.Teach.Images {
			fig := node.Figures[k]
			id, ok := imageByFile[im.File]
			if !ok || id == "" {
				t.Fatalf("node %s teach.images[%d].file=%q 在 design materials 中无同 file 的 image 材料", node.ID, k, im.File)
			}
			if fig.Material != id {
				t.Fatalf("node %s figures[%d].material=%q ≠ 图片文件 %q 对应材料 id %q", node.ID, k, fig.Material, im.File, id)
			}
			if fig.Caption != im.Caption {
				t.Fatalf("node %s figures[%d].caption 与课程文档原文不一致：%q ≠ %q", node.ID, k, fig.Caption, im.Caption)
			}
			if fig.Caption == "" {
				t.Fatalf("node %s figures[%d].caption 须非空", node.ID, k)
			}
			figureCount++
		}
	}

	// ---- 计数口径（卡面）：kind 21 / click 21 / form 4 / auditions 20（=19+1）/ figures 22 ----
	if kindCount != 21 || clickCount != 21 || formCount != 4 {
		t.Fatalf("v3 计数不符：kind=%d click=%d form=%d（应 21/21/4）", kindCount, clickCount, formCount)
	}
	if auditionCount != 22 || s18Registered != 1 {
		t.Fatalf("auditions 总数=%d（s18 登记=%d），应 22 = 课程文档 21 + s18 引擎写死登记 1", auditionCount, s18Registered)
	}
	if figureCount != 22 {
		t.Fatalf("figures 总数=%d，应 22", figureCount)
	}

	// ---- s12 两条 auditions（lead 抽查点：逐字）----
	s12 := nodeByID["s12_listen"]
	if s12 == nil || len(s12.Auditions) != 2 {
		t.Fatalf("s12_listen 须恰 2 条 auditions")
	}
	for k, wantLF := range []string{
		"同音反复、二度级进和大跳合在一句里的效果，还有 2/4 与 3/4 的切换",
		"重复的节奏怎样让主题句的印象不断加深",
	} {
		a := s12.Auditions[k]
		if a.ListenFor == nil || *a.ListenFor != wantLF {
			t.Fatalf("s12 auditions[%d].listen_for 不符: %v", k, a.ListenFor)
		}
	}

	// ---- 弱起换算 spot-check（609-C 口径）：5 个 [0,4] 行 → auditions[0].bars=[1,4] ----
	for _, id := range []string{"s3", "s10", "s11", "s15_form_gentle_motion", "s16_form_undulating"} {
		node := nodeByID[id]
		if node == nil || len(node.Auditions) == 0 || !slices.Equal(node.Auditions[0].Bars, []int{1, 4}) {
			t.Fatalf("弱起换算 spot-check 失败：node %s auditions[0].bars 应 [1,4]", id)
		}
	}
}

// TestUnit2MainReadings 守护主读数卷副本不漂移：副本（课例包内）与原件（LESSON-READINGS-1）
// sha256 须一致；任一份缺失则 skip（不因此失败）。
func TestUnit2MainReadings(t *testing.T) {
	pkgDir := unit2PackageDir(t)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	root, err := filepath.Abs(filepath.Join(wd, "..", "..", ".."))
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	original := filepath.Join(root, "coord", "runs", "LESSON-READINGS-1", "readings.yaml")
	copyPath := filepath.Join(pkgDir, "lessonbank", "unit2-main.readings.yaml")
	origData, origErr := os.ReadFile(original)
	copyData, copyErr := os.ReadFile(copyPath)
	if os.IsNotExist(origErr) || os.IsNotExist(copyErr) {
		t.Skipf("主读数卷原件或副本缺失（original=%v copy=%v），守护测试跳过", origErr, copyErr)
	}
	if origErr != nil || copyErr != nil {
		t.Fatalf("读取读数卷失败: original=%v copy=%v", origErr, copyErr)
	}
	origSum := sha256.Sum256(origData)
	copySum := sha256.Sum256(copyData)
	if hex.EncodeToString(origSum[:]) != hex.EncodeToString(copySum[:]) {
		t.Fatalf("主读数卷副本与原件 sha256 不一致（副本漂移）：原件=%s 副本=%s",
			hex.EncodeToString(origSum[:]), hex.EncodeToString(copySum[:]))
	}
}
