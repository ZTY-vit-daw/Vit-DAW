package lessonrun

// 课程配置（契约 §1.1/§4.3）：roster 闭集由配置给出，代码不硬编码具体题目
// id——客观题绑定（MainQuestionID/EquivalentQuestionID）与软条件内容属 D-4
// 内容卡，未注入时 Engine.Start 以 bank_not_ready / bank_integrity 如实披露，
// 课不可启动（契约 §4.1）。
//
// 课程骨架由装配桥产出（621 S6：lessonrun 生产包不再内置 unit2 缺省课程；
// 旧缺省课程已退场，document 旧路径的骨架由 legameassembly 装配持有）。
// 题目绑定留空；接线侧（chat server）用 WithQuestionBindings 注入 D-4 绑定。

import "fmt"

// MeterTableEntry 是谱内换拍号的单小节表项（进题预置可下发拍号表）。
type MeterTableEntry struct {
	Bar int `json:"bar"`
	Num int `json:"num"`
	Den int `json:"den"`
}

// ExerciseSpec 是实践步题面（556 LESSON-EXERCISE-STATEMENT-1；乐局文档
// exercise 块的引擎/回执镜像）。字段名与前端 StepView.exercise 逐字对齐；
// task/criteria 由文档校验保证非空；注入后视为不可变（引擎只读透传）。
type ExerciseSpec struct {
	Task      string   `json:"task"`
	Scope     string   `json:"scope,omitempty"`
	Reference string   `json:"reference,omitempty"`
	Criteria  []string `json:"criteria,omitempty"`
}

// AnswerSpec 是实践步作答约束（566 EDITOR-GENERIC-PALETTE-1 A；乐局文档
// answer 块的引擎镜像）：网格由课程数据声明（grid，eighth/sixteenth；空=
// 缺省十六分），可选允许时值清单（durations；空=该网格下的全部可用时值）。
// 引擎只读透传（StepView.answer_grid/answer_durations 与判分网格口径同源），
// 不解释时值语义。
type AnswerSpec struct {
	Grid      string   `json:"grid,omitempty"`
	Durations []string `json:"durations,omitempty"`
}

// StepConfig 是一个步骤的静态配置。
type StepConfig struct {
	StepID               string
	Kind                 string
	Title                string
	KnowledgePoint       string        // knowledge 专用（s1..s11）
	MainQuestionID       string        // knowledge 专用（D-4 绑定）
	EquivalentQuestionID string        // knowledge 专用（Q5；缺失=启动时 bank_integrity）
	Form                 string        // practice1_form：lessonjudge.MelodyForm 值
	Technique            string        // practice2_technique：学生可选手法闭集备注（实际手法在提交入参）
	AnswerTrack          string        // 该步作答/试听用答题轨；空=进入时全部答题轨保持静音（A2 配置驱动）
	Exercise             *ExerciseSpec // 556：实践步题面（装配侧注入；nil=缺席，StepView 不带 exercise 键）
	// AnswerGrid / AnswerDurations 是实践步作答约束（566 EDITOR-GENERIC-
	// PALETTE-1 A；乐局文档 answer 块注入）。AnswerGrid 空=缺省十六分网格
	// （判分与编辑器同口径）；AnswerDurations 空=该网格下的全部可用时值。
	// 未注入（旧文档/非文档路径）=既有行为按缺省口径，StepView 两键省略。
	AnswerGrid         string
	AnswerDurations    []string
	MeterNum, MeterDen int // 工程拍号（0=该步不动拍号，回执如实披露 meter_applied=false）
	MeterTable         []MeterTableEntry
	LoopStart, LoopEnd float64 // 循环区间（拍；0,0=不设循环）
	// TempoBPM 是该步的显式速度（522 LOOPTEMPO-1 additive）。缺省 0=不显式
	// 定速：引擎进题时读工程 music_context.tempo_bpm 运行时值做拍→秒换算
	// （默认口径=工程实际速度——transport_set_loop 参数面是秒，换算依据若
	// 写死在课程配置里，学生改速度后循环区就会漂移；读运行时值天然同源）。
	// 显式值仅用于确需固定速度的步（如材料自带定速的听辨步，清单 §5-6），
	// 覆盖运行时读数。两者皆不可得时该步 loop 拒配（fail-closed+回执披露，
	// 522 卡目标 2）。非 loop 步本字段不参与任何换算。
	TempoBPM     float64    // 0=读工程运行时速度；>0=显式覆盖
	ClickEnabled bool       // click 门：该步是否带节拍器出题；s1/s12 谱内换拍号材料=false（原 P3 限制；P3 已达成，值保留）
	// ClickLocked 是设计节点 locks 含 metronome 的只读披露（FEAT-AUDITION-CLICK-
	// TOGGLE-1）：true=本步节拍器由作者锁定——试听卡开关禁用、显示「本步固定」，
	// 运行期不得发 set_click 切换。旧 document 路径=false（无 locks 词汇）。
	ClickLocked bool
	JudgeWindow  [2]float64 // practice：判定/快照窗口（拍，工程时间轴；End=0 视为开区间）
	BeatsPerBar  float64    // practice2：每小节拍数（判定器入参）
	ReferenceKey string     // practice2/3：参照音符表键（D-3 seed manifest 注入）
	// AnswerSeed 是进题自动预置答题轨的声明（FIX-PRACTICE2-SEED-1；装配桥由设计源
	// flow.nodes[].answer_seed 搬运）。nil=不预置（旧课程配置行为不变）。预置只在
	// 答题轨**整轨为空**时发生（学生编辑后重进不覆盖/不重复；redo 仅空轨重放）。
	AnswerSeed *AnswerSeedSpec
}

// AnswerSeedSpec 是答题轨自动预置声明（FIX-PRACTICE2-SEED-1）：
//   - Material：参照材料键（= D-3 seed manifest 的键，与 ReferenceKey 同源；音符由
//     Engine 的 References 缝解析，预置层只写音符不读文件）；
//   - ClipAlias：预置片段别名（作业身份；回执/诊断用，内核 clip 无命名参数）；
//   - Bars：预置区小节数（>0；换算成拍窗=start+bars×BeatsPerBar）。
type AnswerSeedSpec struct {
	Material  string
	ClipAlias string
	Bars      int
}

// 速度来源闭集（PresetReceipt.TempoSource / T14 事件 detail.tempo_source）。
const (
	TempoSourceStepConfig     = "step_config"     // 步配置显式 bpm 覆盖
	TempoSourceProjectRuntime = "project_runtime" // 工程 music_context.tempo_bpm 运行时读数
)

// CourseConfig 是一门课的固定配置。
type CourseConfig struct {
	LessonID string
	Steps    []StepConfig
}

// Step 返回步骤配置（step_not_found 语义由调用方按 ok 处理）。
func (c *CourseConfig) Step(stepID string) (StepConfig, bool) {
	for i := range c.Steps {
		if c.Steps[i].StepID == stepID {
			return c.Steps[i], true
		}
	}
	return StepConfig{}, false
}

// QuestionBearing 报告步骤是否建 A10 记录行（含题/含作品步骤）。
func QuestionBearing(kind string) bool {
	switch kind {
	case KindKnowledge, KindPractice1Form, KindPractice2Technique, KindPractice3Reference, KindFinalVersions:
		return true
	}
	return false
}

// initialPhase 返回节点进入时的首相（契约 §1.2 phase 表）。
func initialPhase(kind string) string {
	switch kind {
	case KindKnowledge:
		return PhaseTeach
	case KindPractice1Form, KindPractice2Technique, KindPractice3Reference:
		return PhaseBrief
	case KindFinalVersions:
		return PhaseBrief
	}
	return PhaseNone
}

// WithQuestionBindings 返回注入了客观题绑定的副本（接线侧消费 D-4 产物）。
func (c *CourseConfig) WithQuestionBindings(bindings map[string][2]string) *CourseConfig {
	out := *c
	out.Steps = append([]StepConfig(nil), c.Steps...)
	for i := range out.Steps {
		if b, ok := bindings[out.Steps[i].StepID]; ok {
			out.Steps[i].MainQuestionID = b[0]
			out.Steps[i].EquivalentQuestionID = b[1]
		}
	}
	return &out
}

// WithExerciseBodies 返回注入了实践步题面的副本（556 LESSON-EXERCISE-
// STATEMENT-1；接线侧消费乐局文档 exercise 块）。不命中步/空表=原样返回，
// 既有配置零变化；spec 深拷贝（criteria 复制底层切片，注入后互不共享）。
func (c *CourseConfig) WithExerciseBodies(bodies map[string]ExerciseSpec) *CourseConfig {
	if len(bodies) == 0 {
		return c
	}
	out := *c
	out.Steps = append([]StepConfig(nil), c.Steps...)
	for i := range out.Steps {
		if spec, ok := bodies[out.Steps[i].StepID]; ok {
			spec.Criteria = append([]string(nil), spec.Criteria...)
			out.Steps[i].Exercise = &spec
		}
	}
	return &out
}

// SetExerciseBodies 注入乐局文档的实践步题面（556；step_id → spec，装配侧在
// 启动时从文档读取一次）。注入走 WithExerciseBodies 副本（不改调用方共享的
// 配置）；未注入/空表/不命中步=既有行为零变化（StepView 不带 exercise 键）。
func (e *Engine) SetExerciseBodies(bodies map[string]ExerciseSpec) {
	if e == nil || len(bodies) == 0 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cfg = e.cfg.WithExerciseBodies(bodies)
}

// WithAnswerBodies 返回注入了实践步作答约束的副本（566 EDITOR-GENERIC-
// PALETTE-1 A；接线侧消费乐局文档 answer 块，与 556 ExerciseBodies 同型）。
// 不命中步/空表=原样返回，既有配置零变化；spec 的 durations 深拷贝（注入后
// 互不共享）。
func (c *CourseConfig) WithAnswerBodies(bodies map[string]AnswerSpec) *CourseConfig {
	if len(bodies) == 0 {
		return c
	}
	out := *c
	out.Steps = append([]StepConfig(nil), c.Steps...)
	for i := range out.Steps {
		if spec, ok := bodies[out.Steps[i].StepID]; ok {
			spec.Durations = append([]string(nil), spec.Durations...)
			out.Steps[i].AnswerGrid = spec.Grid
			out.Steps[i].AnswerDurations = spec.Durations
		}
	}
	return &out
}

// SetAnswerBodies 注入乐局文档的实践步作答约束（566；step_id → spec，装配侧
// 启动时从文档读取一次）。注入走 WithAnswerBodies 副本；未注入/空表/不命中步
// =既有行为零变化（StepView 不带 answer_grid/answer_durations，判分/编辑器按
// 缺省十六分口径）。
func (e *Engine) SetAnswerBodies(bodies map[string]AnswerSpec) {
	if e == nil || len(bodies) == 0 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cfg = e.cfg.WithAnswerBodies(bodies)
}

// validate 检查课程配置结构性合法（roster 非空、step_id 唯一非空、kind 闭集）。
func (c *CourseConfig) validate() error {
	if c == nil || c.LessonID == "" || len(c.Steps) == 0 {
		return fmt.Errorf("course config: lesson id and steps are required")
	}
	seen := map[string]bool{}
	for i := range c.Steps {
		s := &c.Steps[i]
		if s.StepID == "" || seen[s.StepID] {
			return fmt.Errorf("course config: step ids must be non-empty and unique (got %q)", s.StepID)
		}
		seen[s.StepID] = true
		switch s.Kind {
		case KindOpening, KindListenOnly, KindKnowledge, KindPractice1Form,
			KindPractice2Technique, KindPractice3Reference, KindFinalVersions, KindClosing:
		default:
			return fmt.Errorf("course config: step %s has unknown kind %q", s.StepID, s.Kind)
		}
	}
	return nil
}
