package legamedesign

// 2026-12-05 FIX-RHYTHM-CONTENT-1：内容守卫。
// 锁定：s1 click、s4-s8 的讲稿 show/auditions ↔ 课程文档 score/audition 同源、
// 引用的 ref 在读数卷有对应且 catalog 有 tempo、题库主问题 materials/bars 与题面第N小节一致。
// s3 已纳入（2026-12-05：v2 MIDI bar1 onset2=71；v2 读数；s3-click 7 处）。

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type guardReadings struct {
	Entries []struct {
		ID   string `yaml:"id"`
		Bars []struct {
			Index int `yaml:"index"`
		} `yaml:"bars"`
	} `yaml:"entries"`
}

type guardCatalog struct {
	Items []struct {
		ID    string  `yaml:"id"`
		Tempo float64 `yaml:"demo_tempo_bpm"`
	} `yaml:"items"`
}

type guardMaterial struct {
	Ref  string `yaml:"ref"`
	Bars []int  `yaml:"bars"`
}

type guardBank struct {
	Questions []struct {
		ID        string          `yaml:"id"`
		Prompt    string          `yaml:"prompt"`
		Materials []guardMaterial `yaml:"materials"`
	} `yaml:"questions"`
}

type guardBankQuestion struct {
	prompt    string
	materials []guardMaterial
}

type guardRawSeed struct {
	Material  string `yaml:"material"`
	ClipAlias string `yaml:"clip_alias"`
	Bars      int    `yaml:"bars"`
}

type guardRawNode struct {
	ID            string        `yaml:"id"`
	UsesMaterials []string      `yaml:"uses_materials"`
	AnswerSeed    *guardRawSeed `yaml:"answer_seed"`
}

type guardRawDesign struct {
	Flow struct {
		Nodes []guardRawNode `yaml:"nodes"`
	} `yaml:"flow"`
}

func TestUnit2ContentGuard(t *testing.T) {
	pkgDir := unit2PackageDir(t)
	designData, err := os.ReadFile(filepath.Join(pkgDir, "design.v2.yaml"))
	if err != nil {
		t.Fatalf("读取 design.v2.yaml: %v", err)
	}
	d, r := Parse(designData)
	if d == nil || r.HasErrors() {
		t.Fatalf("design.v2 Parse 0 E 失败:\n%s", r.String())
	}
	docData, err := os.ReadFile(filepath.Join(pkgDir, "lesson-document.v0.yaml"))
	if err != nil {
		t.Fatalf("读取 lesson-document: %v", err)
	}
	var doc unit2LessonDocument
	if err := yaml.Unmarshal(docData, &doc); err != nil {
		t.Fatalf("解析 lesson-document: %v", err)
	}

	readings := map[string]map[int]bool{}
	tempos := map[string]float64{}
	for _, rel := range []string{
		filepath.Join("lessonbank", "unit2-main.readings.yaml"),
		filepath.Join("lessonbank", "unit2-core-materials.readings.yaml"),
	} {
		raw, err := os.ReadFile(filepath.Join(pkgDir, rel))
		if err != nil {
			t.Fatalf("读取读数卷 %s: %v", rel, err)
		}
		var gr guardReadings
		if err := yaml.Unmarshal(raw, &gr); err != nil {
			t.Fatalf("解析读数卷 %s: %v", rel, err)
		}
		for _, e := range gr.Entries {
			set := map[int]bool{}
			for _, b := range e.Bars {
				set[b.Index] = true
			}
			readings[e.ID] = set
		}
	}
	catRaw, err := os.ReadFile(filepath.Join(pkgDir, "assets", "catalog.yaml"))
	if err != nil {
		t.Fatalf("读取 catalog: %v", err)
	}
	var cat guardCatalog
	if err := yaml.Unmarshal(catRaw, &cat); err != nil {
		t.Fatalf("解析 catalog: %v", err)
	}
	for _, it := range cat.Items {
		if it.Tempo > 0 {
			tempos[it.ID] = it.Tempo
		}
	}
	bankRaw, err := os.ReadFile(filepath.Join(pkgDir, "lessonbank", "bank.yaml"))
	if err != nil {
		t.Fatalf("读取 bank: %v", err)
	}
	var bank guardBank
	if err := yaml.Unmarshal(bankRaw, &bank); err != nil {
		t.Fatalf("解析 bank: %v", err)
	}
	questions := map[string]guardBankQuestion{}
	for _, q := range bank.Questions {
		questions[q.ID] = guardBankQuestion{prompt: q.Prompt, materials: q.Materials}
	}

	check := func(where, ref string, bars []int) {
		t.Helper()
		set, ok := readings[ref]
		if !ok {
			t.Fatalf("%s: ref %q 不在读数卷", where, ref)
		}
		if len(bars) != 2 || !set[bars[0]] || !set[bars[1]] {
			t.Fatalf("%s: ref %q bars=%v 超出读数小节 %v", where, ref, bars, set)
		}
		if _, ok := tempos[ref]; !ok {
			t.Fatalf("%s: ref %q 在 catalog 无 demo_tempo_bpm", where, ref)
		}
	}

	// s1 click：design / document / 测试夹具三源 true。
	nodeByID := map[string]*Node{}
	for i := range d.Flow.Nodes {
		nodeByID[d.Flow.Nodes[i].ID] = &d.Flow.Nodes[i]
	}
	if n := nodeByID["s1"]; n == nil || n.ClickEnabled == nil || !*n.ClickEnabled {
		t.Fatalf("design s1 click_enabled 须 true")
	}
	if len(doc.Course.Steps) != 21 || doc.Course.Steps[1].ID != "s1" || doc.Course.Steps[1].ClickEnabled == nil || !*doc.Course.Steps[1].ClickEnabled {
		t.Fatalf("document s1 click_enabled 须显式 true")
	}
	if fixture := unit2CourseFixture(); len(fixture.Steps) != 21 || !fixture.Steps[1].ClickEnabled {
		t.Fatalf("装配桥课程骨架夹具 s1 click_enabled 须 true（Go 线 DefaultCourse 同步）")
	}

	// s17 实践二 answer_seed（content 声明；Go schema/engine 由 exec-answer）
	var rawDesign guardRawDesign
	if err := yaml.Unmarshal(designData, &rawDesign); err != nil {
		t.Fatalf("解析 design raw: %v", err)
	}
	var s17Seed *guardRawSeed
	var s17Uses []string
	for i := range rawDesign.Flow.Nodes {
		if rawDesign.Flow.Nodes[i].ID == "s17_technique" {
			s17Seed = rawDesign.Flow.Nodes[i].AnswerSeed
			s17Uses = rawDesign.Flow.Nodes[i].UsesMaterials
		}
	}
	if s17Seed == nil {
		t.Fatalf("s17 缺 answer_seed")
	}
	if s17Seed.Material != "exercise2-prototype" || s17Seed.ClipAlias != "answer2-exercise2-prototype" || s17Seed.Bars != 2 {
		t.Fatalf("s17 answer_seed=%+v，须 material=exercise2-prototype/alias=answer2-exercise2-prototype/bars=2", s17Seed)
	}
	uses := false
	for _, u := range s17Uses {
		if u == s17Seed.Material {
			uses = true
		}
	}
	if !uses {
		t.Fatalf("s17 answer_seed.material %q 不在 uses_materials %v", s17Seed.Material, s17Uses)
	}
	kindOK := false
	for i := range d.Materials {
		if d.Materials[i].ID == s17Seed.Material && d.Materials[i].Kind == "midi" {
			kindOK = true
		}
	}
	if !kindOK {
		t.Fatalf("s17 answer_seed.material %q 须为 design materials 中 kind=midi 的材料", s17Seed.Material)
	}
	var docSeed *guardRawSeed
	var docRef string
	for i := range doc.Course.Steps {
		if doc.Course.Steps[i].ID != "s17_technique" {
			continue
		}
		docRef = doc.Course.Steps[i].ReferenceKey
		if doc.Course.Steps[i].AnswerSeed != nil {
			docSeed = &guardRawSeed{
				Material:  doc.Course.Steps[i].AnswerSeed.Material,
				ClipAlias: doc.Course.Steps[i].AnswerSeed.ClipAlias,
				Bars:      doc.Course.Steps[i].AnswerSeed.Bars,
			}
		}
	}
	if docSeed == nil || docSeed.Material != s17Seed.Material || docSeed.ClipAlias != s17Seed.ClipAlias || docSeed.Bars != s17Seed.Bars {
		t.Fatalf("document s17 answer_seed=%+v ≠ design %+v", docSeed, s17Seed)
	}
	if docRef != s17Seed.Material {
		t.Fatalf("document s17 reference_key=%q 须 = answer_seed.material %q", docRef, s17Seed.Material)
	}

	// s19 YuE2 单版 / s20 摘要（content 声明；Go/UI 由 exec-answer/exec-webui）
	if d.Brief == nil || !strings.Contains(d.Brief.MusicTask, "YuE2") || strings.Contains(d.Brief.MusicTask, "两版") ||
		strings.Contains(d.Brief.FinalDeliverable, "偏好") || !strings.Contains(d.Brief.FinalDeliverable, "YuE2") {
		t.Fatalf("brief 须成曲一版（YuE2）：music_task=%q final_deliverable=%q", d.Brief.MusicTask, d.Brief.FinalDeliverable)
	}
	s19 := nodeByID["s19_versions"]
	if s19 == nil || !strings.Contains(s19.Title, "YuE2") || strings.Contains(s19.Title, "两版") || strings.Contains(s19.Task, "偏好") {
		t.Fatalf("s19 标题/task 须 YuE2 单版：%+v", s19)
	}
	complete := false
	for _, c := range s19.CompleteWhen {
		if c == "c-s19-choice" {
			complete = true
		}
	}
	if !complete {
		t.Fatalf("s19 complete_when 须含 c-s19-choice，got %v", s19.CompleteWhen)
	}
	var s19Check *Check
	for i := range d.Checks {
		if d.Checks[i].ID == "c-s19-choice" {
			s19Check = &d.Checks[i]
		}
	}
	if s19Check == nil || !strings.Contains(s19Check.Criterion, "生成失败") || !strings.Contains(s19Check.Criterion, "一版") {
		t.Fatalf("c-s19-choice criterion 须单版/失败披露：%+v", s19Check)
	}
	if !strings.Contains(doc.Brief.MusicTask, "YuE2") || !strings.Contains(doc.Brief.FinalDeliverable, "YuE2") ||
		strings.Contains(doc.Brief.FinalDeliverable, "偏好") {
		t.Fatalf("document brief 须成曲一版（YuE2）：%q / %q", doc.Brief.MusicTask, doc.Brief.FinalDeliverable)
	}
	var docS19 *struct {
		ID       string `yaml:"id"`
		Title    string `yaml:"title"`
		Versions any    `yaml:"versions"`
		Teach    struct {
			Text string `yaml:"text"`
		} `yaml:"teach"`
	}
	for i := range doc.Course.Steps {
		if doc.Course.Steps[i].ID == "s19_versions" {
			s := doc.Course.Steps[i]
			docS19 = &struct {
				ID       string `yaml:"id"`
				Title    string `yaml:"title"`
				Versions any    `yaml:"versions"`
				Teach    struct {
					Text string `yaml:"text"`
				} `yaml:"teach"`
			}{ID: s.ID, Title: s.Title, Versions: s.Versions, Teach: struct {
				Text string `yaml:"text"`
			}{Text: s.Teach.Text}}
		}
	}
	if docS19 == nil || !strings.Contains(docS19.Title, "YuE2") || docS19.Versions != nil {
		t.Fatalf("document s19 须 YuE2 单版且无 versions：%+v", docS19)
	}
	if !strings.Contains(docS19.Teach.Text, "生成失败") || !strings.Contains(docS19.Teach.Text, "YuE2") {
		t.Fatalf("document s19 teach.text 须单版/失败披露：%q", docS19.Teach.Text)
	}

	// 固定步：show/auditions ↔ document score/audition 同源 + 读数/tempo。
	fixed := []string{"s3", "s4", "s5", "s6", "s7", "s8"}
	for i, id := range fixed {
		node := nodeByID[id]
		if node == nil {
			t.Fatalf("design 缺节点 %s", id)
		}
		step := doc.Course.Steps[3+i] // s3 在文档 steps[3]（s0/s1/s2 前）
		if step.ID != id {
			t.Fatalf("文档 step 位置漂移：steps[%d]=%s，want %s", 4+i, step.ID, id)
		}
		if len(node.Show) != 1 {
			t.Fatalf("%s show 须 1 条（桥只取 show[0]），got %d", id, len(node.Show))
		}
		show := node.Show[0]
		check(id+".show", show.Material, show.Bars)
		if step.Teach.Score == nil || step.Teach.Score.Ref != show.Material || !equalInts(convBars(step.Teach.Score.Bars), show.Bars) {
			t.Fatalf("%s 文档 score=%+v ≠ design show[0] %s %v", id, step.Teach.Score, show.Material, show.Bars)
		}
		if len(node.Auditions) != len(step.Teach.Audition) {
			t.Fatalf("%s auditions 条数=%d ≠ 文档 %d", id, len(node.Auditions), len(step.Teach.Audition))
		}
		for k := range node.Auditions {
			aud := node.Auditions[k]
			if aud.Material == nil {
				t.Fatalf("%s auditions[%d] 缺 material", id, k)
			}
			da := step.Teach.Audition[k]
			if da.Ref != *aud.Material || !equalInts(convBars(da.Bars), aud.Bars) {
				t.Fatalf("%s auditions[%d]=%s %v ≠ 文档 %s %v", id, k, *aud.Material, aud.Bars, da.Ref, da.Bars)
			}
			check(id+".audition", *aud.Material, aud.Bars)
		}
	}

	// 具体目标：s4 谱面=第3小节、补 2 条 auditions；s5 show[1] 死数据已去；s6-s8 谱面切 v2。
	if len(nodeByID["s4"].Show) != 1 || nodeByID["s4"].Show[0].Material != "rhythm-even" || !equalInts(nodeByID["s4"].Show[0].Bars, []int{3, 3}) {
		t.Fatalf("s4 show 须 rhythm-even [3,3]")
	}
	if len(nodeByID["s4"].Auditions) != 2 {
		t.Fatalf("s4 auditions 须 2 条")
	}
	if len(nodeByID["s5"].Show) != 1 || nodeByID["s5"].Show[0].Material != "rhythm-long-short-v2" || !equalInts(nodeByID["s5"].Show[0].Bars, []int{1, 1}) {
		t.Fatalf("s5 show 须 rhythm-long-short-v2 [1,1]（show[1] 死数据已去）")
	}
	for id, ref := range map[string]string{
		"s6": "rhythm-short-long-v2", "s7": "rhythm-syncopation-v2", "s8": "contour-free-v2",
	} {
		if got := nodeByID[id].Show[0].Material; got != ref {
			t.Fatalf("%s show ref=%q，须 %q", id, got, ref)
		}
	}

	// 题库（s4-s8 全部题目材料：读数 + tempo；题面第N小节与 bars 一致）。
	rhythmQuestionIDs := []string{
		"s3-main-large-leap-listen", "s3-click-large-leap-landings",
		"s4-main-uniform-pair", "s4-equiv-uniform-pair", "s4-score-uniform-bar",
		"s5-main-long-short-listen", "s5-equiv-long-short-listen", "s5-click-longest",
		"s6-main-short-long-listen", "s6-equiv-short-long-pair", "s6-click-longest",
		"s7-main-syncopation-click-beat", "s7-equiv-syncopation-score",
		"s8-main-free-curve-listen", "s8-equiv-free-curve-score", "s8-click-core-pitch",
	}
	barRe := regexp.MustCompile(`第\s*([1-9][0-9]*)\s*小节`)
	for _, qid := range rhythmQuestionIDs {
		q, ok := questions[qid]
		if !ok {
			t.Fatalf("bank 缺题 %s", qid)
		}
		for _, m := range q.materials {
			check(qid, m.Ref, m.Bars)
		}
		matches := barRe.FindAllStringSubmatch(q.prompt, -1)
		if len(matches) == len(q.materials) {
			for idx, m := range q.materials {
				want, _ := strconv.Atoi(matches[idx][1])
				if m.Bars[0] != want {
					t.Fatalf("%s 题面第%d小节 vs material %s bars=%v", qid, want, m.Ref, m.Bars)
				}
			}
		} else if len(matches) == 1 && len(q.materials) == 1 {
			want, _ := strconv.Atoi(matches[0][1])
			if q.materials[0].Bars[0] != want {
				t.Fatalf("%s 题面第%d小节 vs material %s bars=%v", qid, want, q.materials[0].Ref, q.materials[0].Bars)
			}
		}
	}

	// 不允许再出现 v1 节奏 ref（rhythm-even 无 v2，是唯一例外；s3 已切 pitch-large-leap-v2）。
	v1Rhythm := map[string]bool{"rhythm-long-short": true, "rhythm-short-long": true, "rhythm-syncopation": true, "contour-free": true}
	for _, id := range fixed {
		for _, s := range nodeByID[id].Show {
			if v1Rhythm[s.Material] {
				t.Fatalf("%s show 仍用 v1 %q", id, s.Material)
			}
		}
		for _, a := range nodeByID[id].Auditions {
			if a.Material != nil && v1Rhythm[*a.Material] {
				t.Fatalf("%s audition 仍用 v1 %q", id, *a.Material)
			}
		}
	}
	for _, qid := range rhythmQuestionIDs {
		for _, m := range questions[qid].materials {
			if v1Rhythm[m.Ref] {
				t.Fatalf("%s 仍用 v1 %q", qid, m.Ref)
			}
		}
	}
}

func convBars(b []int) []int {
	if len(b) == 2 && b[0] == 0 {
		return []int{1, b[1]}
	}
	return b
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
