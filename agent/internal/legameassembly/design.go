package legameassembly

// 设计源装配（609-D v3 重启核心）：vit.legame_design.v0（v3 教学流词汇）→
// lessonrun 装配输入。桥接契约（卡面 2026-12-04 恢复裁定）：
//   - Score = show[0]（无 show = 无谱例面）；
//   - 试听清单 = auditions[]（按声明序）；无 auditions 时 = [audition]；不再从 show[1:] 反推；
//   - 教材页图 = figures[]（按声明序，带本步 caption）；
//   - 相位机 kind / answer.form / click_enabled = 节点字段逐节点读；缺失即报错，
//     不回落 unit2 常量、不写 kind→缺省表。
//
// D 类派生（609-D REPORT §3「可推导项」，形状规则不依赖 unit2 步 id）：
//   - KnowledgePoint = objective_refs[0]；MainQuestionID = asks[0].ref '#' 后缀（与题库
//     派生绑定交叉核对，不一致 = 停）；
//   - AnswerTrack = kind→答题轨缺省（答题一/二/三，契约 §5-5 默认命名）；
//   - Meter/BeatsPerBar = 节点 timing.time_signature；JudgeWindow = 区域拍窗按轨累计
//     （scope 型 locator = 开区间 [0,0]）；
//   - ReferenceKey = uses_materials 中唯一 MIDI 材料 id；
//   - tags：guidance.hint_ladder[0]「听点：…」→ listening_focus、「易错：…」→
//     common_mistakes；guidance.teaching_points「参照：…」/「范围：…」→ exercise
//     reference/scope（609-C 覆盖表 B 类映射）。
//
// 设计与课程文档的 B 类位置差异（如 exercise.scope/reference 在 guidance 文本内）
// 属 609-C 已登记的可等价映射；无法映射即 error（回格式卡），不在桥里造常量。

import (
	"fmt"
	"path/filepath"
	"strings"

	"vit-daw-agent/internal/legamedesign"
	"vit-daw-agent/internal/lessonbank"
	"vit-daw-agent/internal/lessonrun"
)

const (
	// prefixListeningFocus / prefixCommonMistake 是 guidance.hint_ladder 的条目前缀
	// （609-C 覆盖表：hint_ladder[0]「听点：…」、其余「易错：…」）。
	prefixListeningFocus = "听点："
	prefixCommonMistake  = "易错："
	// prefixExerciseReference / prefixExerciseScope 是 guidance.teaching_points 的
	// 「参照：…」/「范围：…」追加条目前缀（609-C 覆盖表 B 类映射）。
	prefixExerciseReference = "参照："
	prefixExerciseScope     = "范围："
)

// answerTrackByKind 是 kind→作答轨缺省命名（契约 §5-5：答题一/二/三；桥不按步 id 写）。
var answerTrackByKind = map[string]string{
	lessonrun.KindPractice1Form:      "答题一",
	lessonrun.KindPractice2Technique: "答题二",
	lessonrun.KindPractice3Reference: "答题三",
}

// isPracticeKind 报告 kind 是否实践步（practice1/2/3）。
func isPracticeKind(kind string) bool {
	switch kind {
	case lessonrun.KindPractice1Form, lessonrun.KindPractice2Technique, lessonrun.KindPractice3Reference:
		return true
	}
	return false
}

// nodeMetronomeLocked 报告设计节点是否用 locks 固定节拍器（FEAT-AUDITION-CLICK-
// TOGGLE-1）：`locks: [metronome]` = 作者锁定本步节拍器——试听卡开关禁用、显示
// 「本步固定」，运行期不得发 set_click 切换。只读搬运锁定事实，不改 click 值。
func nodeMetronomeLocked(n *legamedesign.Node) bool {
	if n == nil {
		return false
	}
	for _, lock := range n.Locks {
		if strings.TrimSpace(lock) == "metronome" {
			return true
		}
	}
	return false
}

// Assemble 按 v3 设计源装配 lessonrun 输入（纯函数；零内核/零 LLM）。
// 设计源 E 级校验失败、v3 汇缺失（kind/click/form）、课程文档结构无法由设计源
// 表达（exercise scope/reference 等）、题库绑定与设计源 asks 不一致 → error。
func Assemble(d *legamedesign.Design, in Inputs) (*Assembly, error) {
	if d == nil {
		return nil, fmt.Errorf("legameassembly: 设计源为空（nil）")
	}
	r := legamedesign.Validate(d)
	if r.HasErrors() {
		return nil, fmt.Errorf("legameassembly: 设计源校验失败（E 级阻断，不装配）:\n%s", r.Err())
	}
	if d.Flow == nil || len(d.Flow.Nodes) == 0 {
		return nil, fmt.Errorf("legameassembly: 设计源无 flow.nodes（无可装配课程骨架）")
	}
	if strings.TrimSpace(d.ID) == "" {
		return nil, fmt.Errorf("legameassembly: 设计源缺 id（课程 id 装配输入）")
	}
	designPath := in.DesignPath
	if designPath == "" {
		return nil, fmt.Errorf("legameassembly: design 来源缺设计源路径（materials/bank 相对路径解析基准）")
	}
	pkgRoot := in.PackageRoot
	if pkgRoot == "" {
		pkgRoot = filepath.Dir(designPath)
	}
	matIdx := buildMaterialIndex(d)
	checksIdx := buildCheckIndex(d)

	anchors, err := designAnchors(d, pkgRoot, designPath, in)
	if err != nil {
		return nil, err
	}
	bindings, err := deriveDesignBindings(d, anchors)
	if err != nil {
		return nil, err
	}
	course, err := buildCourse(d, matIdx)
	if err != nil {
		return nil, err
	}
	teach, exercise, answer, err := buildBodies(d, matIdx, checksIdx)
	if err != nil {
		return nil, err
	}
	materials, instruments := buildPlans(d, matIdx)

	assembly := &Assembly{
		Source:         SourceDesign,
		LessonID:       d.ID,
		Course:         course,
		Bindings:       bindings,
		TeachBodies:    teach,
		ExerciseBodies: exercise,
		AnswerBodies:   answer,
		Materials:      materials,
		Instruments:    instruments,
		Anchors:        anchors,
	}
	for _, diag := range r.Diagnostics() {
		if diag.Severity == legamedesign.SeverityError {
			continue
		}
		assembly.Diagnostics = append(assembly.Diagnostics, diag.String())
	}
	return assembly, nil
}

// buildCheckIndex 建 checks id → check 索引（criteria 提取用）。
func buildCheckIndex(d *legamedesign.Design) map[string]*legamedesign.Check {
	idx := make(map[string]*legamedesign.Check, len(d.Checks))
	for i := range d.Checks {
		idx[d.Checks[i].ID] = &d.Checks[i]
	}
	return idx
}

// designAnchors 由设计源 bank.sources[] 派生题库/读数卷路径（设计源唯一事实源）；
// design 未声明对应来源时回落 Inputs；seed_manifest 若设计源声明则用设计源，
// 否则用 Inputs（设计源当前无版本 B preset 词汇，透传 Inputs）。
func designAnchors(d *legamedesign.Design, pkgRoot, designPath string, in Inputs) (Anchors, error) {
	anchors := Anchors{
		Source:         SourceDesign,
		SourcePath:     slashPath(designPath),
		SeedManifest:   slashPath(in.SeedManifestPath),
		VersionBPreset: in.VersionBPreset,
	}
	if d.Bank != nil {
		for i := range d.Bank.Sources {
			src := &d.Bank.Sources[i]
			if strings.TrimSpace(src.File) == "" {
				return Anchors{}, fmt.Errorf("legameassembly: 设计源 bank.sources[%d] 缺 file（题库/读数卷路径锚不可解析）", i)
			}
			resolved := slashPath(filepath.Join(pkgRoot, filepath.FromSlash(src.File)))
			switch src.Kind {
			case "question_bank":
				if anchors.Bank != "" {
					return Anchors{}, fmt.Errorf("legameassembly: 设计源 bank.sources[] 声明多个 question_bank（题库路径歧义，不猜到首条）")
				}
				anchors.Bank = resolved
			case "readings":
				anchors.Corpus = append(anchors.Corpus, resolved)
			case "seed_manifest":
				anchors.SeedManifest = resolved
			}
		}
	}
	// 设计源未声明题库/读数卷：回落调用侧输入（不静默：两者都空时由 deriveDesignBindings 报错）。
	if anchors.Bank == "" {
		anchors.Bank = slashPath(in.BankPath)
	}
	if len(anchors.Corpus) == 0 {
		anchors.Corpus = slashPaths(in.CorpusPaths)
	}
	return anchors, nil
}

// deriveDesignBindings 按题库结构派生 knowledge 步题目绑定（同 lessonbank.DeriveStepBindings，
// 与旧路径同源），并与设计源 asks[].ref 的主用题 id 交叉核对：不一致 = 停（题量/绑定 id 差异）。
func deriveDesignBindings(d *legamedesign.Design, anchors Anchors) (map[string][2]string, error) {
	if anchors.Bank == "" {
		return nil, fmt.Errorf("legameassembly: 设计源装配需要题库路径（bank.sources[] 无 question_bank 且输入未提供）")
	}
	corpus, err := lessonbank.LoadCorpus(anchors.Corpus...)
	if err != nil {
		return nil, fmt.Errorf("legameassembly: 读数语料加载失败: %w", err)
	}
	loaded, err := lessonbank.LoadBankFile(anchors.Bank, corpus)
	if err != nil {
		return nil, fmt.Errorf("legameassembly: 题库加载/三验失败 path=%s: %w", anchors.Bank, err)
	}
	bindings, err := lessonbank.DeriveStepBindings(loaded.Bank)
	if err != nil {
		return nil, fmt.Errorf("legameassembly: 题目绑定派生失败: %w", err)
	}
	// 交叉核对：knowledge 节点 asks[0].ref 的题 id 必须等于题库派生主用题。
	for i := range d.Flow.Nodes {
		n := &d.Flow.Nodes[i]
		if n.Kind == nil || *n.Kind != lessonrun.KindKnowledge {
			continue
		}
		if len(n.Asks) == 0 {
			return nil, fmt.Errorf("legameassembly: knowledge 节点 %s 未声明 asks（主用题信息缺失；设计源须显式登记）", n.ID)
		}
		want, ok := questionIDFromAsk(n.Asks[0])
		if !ok {
			return nil, fmt.Errorf("legameassembly: knowledge 节点 %s 的 asks[0].ref 无法解析为 <bank.sources id>#<题 id> 形态", n.ID)
		}
		bound, ok := bindings[n.ID]
		if !ok {
			return nil, fmt.Errorf("legameassembly: 题库派生绑定缺 knowledge 步 %s（题库结构完整性/设计源步对应不一致）", n.ID)
		}
		if bound[0] != want {
			return nil, fmt.Errorf("legameassembly: 设计源 asks 主用题 %q ≠ 题库派生绑定主用题 %q（节点 %s；题量/绑定 id 差异，停）", want, bound[0], n.ID)
		}
	}
	return bindings, nil
}

// questionIDFromAsk 从 asks[].ref（<题源 id>#<题 id>）取题 id 后缀。
func questionIDFromAsk(ask legamedesign.Ask) (string, bool) {
	if ask.Ref == nil {
		return "", false
	}
	ref := strings.TrimSpace(*ask.Ref)
	parts := strings.Split(ref, "#")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return "", false
	}
	return parts[1], true
}

// buildCourse 由设计源逐节点构造 lessonrun.CourseConfig（不写任何 unit2 步 id 常量）。
func buildCourse(d *legamedesign.Design, matIdx materialIndex) (*lessonrun.CourseConfig, error) {
	course := &lessonrun.CourseConfig{LessonID: d.ID}
	// 区域分配状态：作答轨（按 track 显示名匹配）→ 下一个 region 声明下标 / 已用拍数。
	regionCursor := map[string]int{}
	beatCursor := map[string]float64{}
	for i := range d.Flow.Nodes {
		n := &d.Flow.Nodes[i]
		if n.Kind == nil {
			return nil, fmt.Errorf("legameassembly: 节点 %s 缺 kind（v3 要求逐节点显式；桥不回落缺省，停）", n.ID)
		}
		kind := *n.Kind
		if n.ClickEnabled == nil {
			return nil, fmt.Errorf("legameassembly: 节点 %s 缺 click_enabled（v3 要求逐节点显式；桥不回落缺省，停）", n.ID)
		}
		step := lessonrun.StepConfig{
			StepID:       n.ID,
			Kind:         kind,
			Title:        n.Title,
			ClickEnabled: *n.ClickEnabled,
			ClickLocked:  nodeMetronomeLocked(n),
		}
		if len(n.ObjectiveRefs) > 0 {
			step.KnowledgePoint = n.ObjectiveRefs[0]
		}
		// answer.form：仅 practice1 节点合法；practice1 缺 form = 停。
		if kind == lessonrun.KindPractice1Form {
			if n.Answer == nil || n.Answer.Form == nil {
				return nil, fmt.Errorf("legameassembly: practice1 节点 %s 缺 answer.form（实践一判定形态缺失，停）", n.ID)
			}
			step.Form = *n.Answer.Form
		} else if n.Answer != nil && n.Answer.Form != nil {
			return nil, fmt.Errorf("legameassembly: 非 practice1 节点 %s 声明了 answer.form（格式语义非法，停）", n.ID)
		}
		step.AnswerTrack = answerTrackByKind[kind]
		// meter / beats_per_bar：节点 timing 声明（practice 步缺拍号 = 停）。
		if n.Timing != nil && n.Timing.TimeSignature != nil {
			num, den, err := parseTimeSignature(*n.Timing.TimeSignature)
			if err != nil {
				return nil, fmt.Errorf("legameassembly: 节点 %s timing.time_signature: %w", n.ID, err)
			}
			step.MeterNum, step.MeterDen = num, den
			step.BeatsPerBar = beatsPerBar(num, den)
		}
		if isPracticeKind(kind) {
			if step.BeatsPerBar == 0 {
				return nil, fmt.Errorf("legameassembly: 实践节点 %s 缺 timing.time_signature（判定窗拍数不可换算，停）", n.ID)
			}
			window, err := assignJudgeWindow(d, n, step.AnswerTrack, step.BeatsPerBar, regionCursor, beatCursor)
			if err != nil {
				return nil, err
			}
			step.JudgeWindow = window
		}
		step.ReferenceKey = referenceKeyForNode(n, matIdx)
		// FIX-PRACTICE2-SEED-1：answer_seed → 引擎进题自动预置声明（material/clip_alias/
		// bars 逐字段搬运；设计校验已在 legamedesign 侧完成，桥不猜测/不推导）。
		if n.AnswerSeed != nil {
			step.AnswerSeed = &lessonrun.AnswerSeedSpec{
				Material:  n.AnswerSeed.Material,
				ClipAlias: n.AnswerSeed.ClipAlias,
				Bars:      n.AnswerSeed.Bars,
			}
		}
		course.Steps = append(course.Steps, step)
	}
	return course, nil
}

// assignJudgeWindow 按「区域拍窗按轨累计」分配判定窗（609-D REPORT §3 可推导项）：
//   - 找到名称匹配作答轨缺省命名的 workspace track；
//   - 按 regions 声明序取该 track 的下一个区域；
//   - scope 型 locator（开区间，如 prototype_and_variant）= [0,0]；
//   - bars 型 locator = [已用拍数, 已用拍数 + bars×BeatsPerBar]，并推进该轨已用拍数；
//   - 无区域 = [0,0]（开区间缺省；legacy 无区域步同为 [0,0]）。
func assignJudgeWindow(
	d *legamedesign.Design,
	n *legamedesign.Node,
	answerTrack string,
	beatsPerBarValue float64,
	regionCursor map[string]int,
	beatCursor map[string]float64,
) ([2]float64, error) {
	if d.Workspace == nil {
		return [2]float64{}, nil
	}
	trackID := ""
	for i := range d.Workspace.Tracks {
		if d.Workspace.Tracks[i].Name == answerTrack {
			trackID = d.Workspace.Tracks[i].ID
			break
		}
	}
	if trackID == "" {
		return [2]float64{}, fmt.Errorf(
			"legameassembly: 实践节点 %s 的作答轨 %q 在 workspace.tracks[] 无同名轨（设计源表达不了判定窗归属，停）",
			n.ID, answerTrack)
	}
	var sameTrack []*legamedesign.Region
	for i := range d.Workspace.Regions {
		region := &d.Workspace.Regions[i]
		if region.Track == trackID {
			sameTrack = append(sameTrack, region)
		}
	}
	idx := regionCursor[answerTrack]
	if idx >= len(sameTrack) {
		return [2]float64{}, nil // 无区域：开区间缺省
	}
	regionCursor[answerTrack] = idx + 1
	region := sameTrack[idx]
	if region.Locator == nil {
		return [2]float64{}, fmt.Errorf("legameassembly: 实践节点 %s 判定区域 %s 缺 locator（设计源校验应已拒绝）", n.ID, region.ID)
	}
	if region.Locator.Scope != nil {
		return [2]float64{}, nil // scope 型 = 开区间（整轨，不承载小节窗）
	}
	if region.Locator.Bars == nil {
		return [2]float64{}, nil
	}
	start := beatCursor[answerTrack]
	length := float64(*region.Locator.Bars) * beatsPerBarValue
	beatCursor[answerTrack] = start + length
	return [2]float64{start, start + length}, nil
}

// referenceKeyForNode 由 uses_materials 中唯一 MIDI 材料派生 reference_key（practice2/3 用；
// 其它 kind 同样规则但通常为空 = legacy 缺省）。多条 MIDI 材料 = 歧义 → 空（不猜）。
func referenceKeyForNode(n *legamedesign.Node, matIdx materialIndex) string {
	var midi []string
	for _, id := range n.UsesMaterials {
		m := matIdx[id]
		if m == nil {
			continue
		}
		if m.Kind == "midi" || m.Kind == "midi_or_audio" {
			midi = append(midi, m.ID)
		}
	}
	if len(midi) == 1 {
		return midi[0]
	}
	return ""
}

// buildBodies 由设计源构造三组内容（teach/exercise/answer）。
func buildBodies(
	d *legamedesign.Design,
	matIdx materialIndex,
	checksIdx map[string]*legamedesign.Check,
) (map[string]lessonrun.TeachBody, map[string]lessonrun.ExerciseSpec, map[string]lessonrun.AnswerSpec, error) {
	var teach map[string]lessonrun.TeachBody
	var exercise map[string]lessonrun.ExerciseSpec
	var answer map[string]lessonrun.AnswerSpec
	for i := range d.Flow.Nodes {
		n := &d.Flow.Nodes[i]
		kind := ""
		if n.Kind != nil {
			kind = *n.Kind
		}
		body, err := buildTeachBody(d, n, matIdx)
		if err != nil {
			return nil, nil, nil, err
		}
		if body != nil {
			if teach == nil {
				teach = make(map[string]lessonrun.TeachBody, len(d.Flow.Nodes))
			}
			teach[n.ID] = *body
		}
		if isPracticeKind(kind) {
			spec, err := buildExerciseSpec(n, checksIdx)
			if err != nil {
				return nil, nil, nil, err
			}
			if exercise == nil {
				exercise = make(map[string]lessonrun.ExerciseSpec, 6)
			}
			exercise[n.ID] = *spec
		}
		if n.Answer != nil {
			spec := lessonrun.AnswerSpec{}
			if n.Answer.Grid != nil {
				spec.Grid = *n.Answer.Grid
			}
			spec.Durations = append([]string(nil), n.Answer.Durations...)
			if answer == nil {
				answer = make(map[string]lessonrun.AnswerSpec, 6)
			}
			answer[n.ID] = spec
		}
	}
	return teach, exercise, answer, nil
}

// buildTeachBody 把节点 guidance/figures/show/auditions 转成 TeachBody（v3 桥接契约）。
// 节点无 guidance = 无讲稿面（返回 nil，不入表；与旧文档 teach 缺省同口径）。
func buildTeachBody(d *legamedesign.Design, n *legamedesign.Node, matIdx materialIndex) (*lessonrun.TeachBody, error) {
	if n.Guidance == nil && len(n.Show) == 0 && len(n.Auditions) == 0 && n.Audition == nil && len(n.Figures) == 0 {
		return nil, nil
	}
	body := &lessonrun.TeachBody{}
	if g := n.Guidance; g != nil {
		body.Text = g.Introduction
		for _, point := range g.TeachingPoints {
			switch {
			case strings.HasPrefix(point, prefixExerciseReference), strings.HasPrefix(point, prefixExerciseScope):
				// exercise.reference/scope：由 buildExerciseSpec 消费（不计入讲稿 points，
				// 与旧文档 teach.points 一致）。
			default:
				body.Points = append(body.Points, point)
			}
		}
		for k, hint := range g.HintLadder {
			switch {
			case strings.HasPrefix(hint, prefixListeningFocus):
				if body.ListeningFocus != "" {
					return nil, fmt.Errorf("legameassembly: 节点 %s guidance.hint_ladder 声明多条「听点：」（听点单值，停）", n.ID)
				}
				body.ListeningFocus = strings.TrimPrefix(hint, prefixListeningFocus)
			case strings.HasPrefix(hint, prefixCommonMistake):
				body.CommonMistakes = append(body.CommonMistakes, strings.TrimPrefix(hint, prefixCommonMistake))
			default:
				return nil, fmt.Errorf(
					"legameassembly: 节点 %s guidance.hint_ladder[%d] 条目 %q 无「%s」/「%s」前缀（设计源无法表达该讲稿字段，停）",
					n.ID, k, hint, prefixListeningFocus, prefixCommonMistake)
			}
		}
		body.CheckQuestion = g.OnStuck
	}
	// Score = show[0]（无 show = 无谱例面）。
	if len(n.Show) > 0 {
		entry := &n.Show[0]
		bars, err := runtimeBarsForMaterial(entry.Bars, entry.Material, d, matIdx)
		if err != nil {
			return nil, fmt.Errorf("legameassembly: 节点 %s show[0]: %w", n.ID, err)
		}
		body.Score = &lessonrun.TeachScoreRef{Ref: entry.Material, Bars: bars}
	}
	// 试听 = auditions[]（无则 [audition]）；不再从 show[1:] 反推。
	auditions := n.Auditions
	if auditions == nil && n.Audition != nil {
		auditions = []legamedesign.Audition{*n.Audition}
	}
	for k := range auditions {
		entry := &auditions[k]
		if entry.Material == nil {
			return nil, fmt.Errorf("legameassembly: 节点 %s auditions[%d] 缺 material（试听 ref 不可装配，停）", n.ID, k)
		}
		bars, err := runtimeBarsForMaterial(entry.Bars, *entry.Material, d, matIdx)
		if err != nil {
			return nil, fmt.Errorf("legameassembly: 节点 %s auditions[%d]: %w", n.ID, k, err)
		}
		teachAudition := lessonrun.TeachAudition{Ref: *entry.Material, Bars: bars}
		if entry.ListenFor != nil {
			teachAudition.ListenFor = *entry.ListenFor
		}
		// FIX-AUDITION-CLICK-PER-AUDITION-1：effective click 在装配层算好（逐条 click
		// 有值用值，缺省继承节点 click_enabled）；前端只读显示、运行期原样下发。
		click := entry.EffectiveClick(n.EffectiveClick())
		teachAudition.Click = &click
		// FEAT-AUDITION-CLICK-TOGGLE-1：锁定事实逐条下发（节点 locks 含 metronome
		// → 试听卡开关禁用、零命令）。显式 false 也写指针（旧 document 路径同口径）。
		locked := nodeMetronomeLocked(n)
		teachAudition.ClickLocked = &locked
		body.Audition = append(body.Audition, teachAudition)
	}
	// 教材页图 = figures[]（按声明序，带本步 caption）。
	for k := range n.Figures {
		fig := &n.Figures[k]
		m := matIdx[fig.Material]
		if m == nil || m.File == nil || strings.TrimSpace(*m.File) == "" {
			return nil, fmt.Errorf("legameassembly: 节点 %s figures[%d] 材料 %q 无文件（教材页图不可装配，停）", n.ID, k, fig.Material)
		}
		body.Images = append(body.Images, lessonrun.TeachImage{File: *m.File, Caption: fig.Caption})
	}
	return body, nil
}

// runtimeBarsForMaterial 按材料弱起量做设计源 1 基窗 → 运行期 0 基窗换算。
func runtimeBarsForMaterial(bars []int, materialID string, d *legamedesign.Design, matIdx materialIndex) ([2]int, error) {
	m := matIdx[materialID]
	if m == nil {
		return [2]int{}, fmt.Errorf("材料 %q 不在 materials[]（引用完整性应由设计源校验拒绝）", materialID)
	}
	return runtimeBars(bars, pickupBeatsOf(d, m)), nil
}

// buildExerciseSpec 由实践节点构造 exercise 题面（task=节点 task；reference/scope 取
// guidance.teaching_points 的「参照：/范围：」条目；criteria=complete_when 判定项原文）。
func buildExerciseSpec(n *legamedesign.Node, checksIdx map[string]*legamedesign.Check) (*lessonrun.ExerciseSpec, error) {
	if n.Guidance == nil {
		return nil, fmt.Errorf("legameassembly: 实践节点 %s 缺 guidance（exercise 题面/范围无法装配，停）", n.ID)
	}
	spec := &lessonrun.ExerciseSpec{Task: n.Task}
	for _, point := range n.Guidance.TeachingPoints {
		switch {
		case strings.HasPrefix(point, prefixExerciseReference):
			if spec.Reference != "" {
				return nil, fmt.Errorf("legameassembly: 实践节点 %s guidance.teaching_points 声明多条「%s」（题面参照单值，停）", n.ID, prefixExerciseReference)
			}
			spec.Reference = strings.TrimPrefix(point, prefixExerciseReference)
		case strings.HasPrefix(point, prefixExerciseScope):
			if spec.Scope != "" {
				return nil, fmt.Errorf("legameassembly: 实践节点 %s guidance.teaching_points 声明多条「%s」（题面范围单值，停）", n.ID, prefixExerciseScope)
			}
			spec.Scope = strings.TrimPrefix(point, prefixExerciseScope)
		}
	}
	if spec.Scope == "" {
		return nil, fmt.Errorf("legameassembly: 实践节点 %s 缺「%s」条目（课程文档 exercise.scope 无法由设计源表达，停）", n.ID, prefixExerciseScope)
	}
	if spec.Reference == "" {
		return nil, fmt.Errorf("legameassembly: 实践节点 %s 缺「%s」条目（课程文档 exercise.reference 无法由设计源表达，停）", n.ID, prefixExerciseReference)
	}
	for _, checkID := range n.CompleteWhen {
		check := checksIdx[checkID]
		if check == nil {
			return nil, fmt.Errorf("legameassembly: 实践节点 %s complete_when 引用未定义 check %q（判定条件无法装配）", n.ID, checkID)
		}
		spec.Criteria = append(spec.Criteria, check.Criterion)
	}
	return spec, nil
}

// buildPlans 由设计源构造材料引用表与乐器计划（设计来源附加输入；不含运行期行为）。
func buildPlans(d *legamedesign.Design, matIdx materialIndex) ([]MaterialRef, InstrumentPlan) {
	materials := make([]MaterialRef, 0, len(d.Materials))
	for i := range d.Materials {
		m := &d.Materials[i]
		ref := MaterialRef{ID: m.ID, Kind: m.Kind, PickupBeats: pickupBeatsOf(d, m)}
		if m.File != nil {
			ref.File = *m.File
		}
		materials = append(materials, ref)
	}
	plan := InstrumentPlan{}
	for i := range d.Instruments {
		inst := &d.Instruments[i]
		item := InstrumentPlanItem{
			ID:           inst.ID,
			Plugin:       inst.Plugin,
			DisplayName:  inst.DisplayName,
			PresetFile:   inst.PresetFile,
			PresetSHA256: inst.PresetSHA256,
			SoundFont:    inst.SoundFont,
			Params:       inst.ParamValues(),
		}
		plan.Items = append(plan.Items, item)
	}
	if len(plan.Items) > 0 {
		plan.DefaultID = plan.Items[0].ID
	}
	return materials, plan
}
