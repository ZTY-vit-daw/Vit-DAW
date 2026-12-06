package lessonrun

// 586 PRACTICE2-PROTOTYPE-SEED-1 / 588 PRACTICE3-REFERENCE-CARD-1：实践二
// （s17_technique）与实践三（s18_reference）步视图只读披露参照音符（来源=
// D-3 seed manifest，与判分同一份 lessonjudge.Note）：
//   - practice2 = exercise2-prototype 原型（7 音，音高原样）；
//   - practice3 = sanhilipu-first-two-phrases-rhythm（22 音，2/4 第 1–8 小节；
//     589 前种子 pitch=GM37 纯节奏占位、589 已归一 60；588 呈现/写入仍统一
//     强制 60=C4 同音占位，判分 s18 不看音高）。
//
// 588 真试听：practice3 视图另带 reference_audio_path（材料音频映射解析的
// 渲染 wav 绝对路径，与 teach AudioFilePath 同源；无映射=字段缺席 fail-honest）。
//
// 先红后绿：本文件只按 JSON 键名/值断言。

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonjudge"
)

const practice3ReferenceStepID = "s18_reference"

const practice2PrototypeStepID = "s17_technique"

// practice2ReferenceCourse 放实践一/实践二/实践三两实践步（无 knowledge 步，
// 无需题库绑定）。实践一也配了 ReferenceKey，用于证明「其余步两键仍不出现」
// ——参照披露只认 practice2_technique / practice3_reference 两种 kind。
func practice2ReferenceCourse() *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s13_form_free_curve", Kind: KindPractice1Form, Title: "实践一·自由曲线（第 1–2 小节）",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4, ReferenceKey: "exercise2-prototype"},
		{StepID: practice2PrototypeStepID, Kind: KindPractice2Technique, Title: "实践二·用一种手法发展一段旋律",
			AnswerTrack: "答题二", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 0}, BeatsPerBar: 4, ReferenceKey: "exercise2-prototype"},
		{StepID: practice3ReferenceStepID, Kind: KindPractice3Reference, Title: "实践三·参照《三十里铺》节奏写八小节",
			AnswerTrack: "答题三", MeterNum: 2, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 16}, BeatsPerBar: 2, ReferenceKey: "sanshilipu-first-two-phrases-rhythm"},
	}}
}

// seedManifestRefs 加载仓库在卷 D-3 seed manifest（只读；与生产接线同一实现）。
func seedManifestRefs(t *testing.T) ReferenceNotesFunc {
	t.Helper()
	manifest := filepath.Join(pkgDir(t), "..", "..", "..", "coord", "lesson-designs", "music-creation-unit2", "assets", "seed-midi-manifest.json")
	refs, err := LoadSeedManifestReferences(manifest)
	if err != nil {
		t.Fatalf("seed manifest refs: %v", err)
	}
	return refs
}

// referenceViewJSON 是视图里原型只读披露的形状（JSON 键名逐字对齐前端镜像）。
type referenceViewJSON struct {
	ReferenceKey   string `json:"reference_key"`
	ReferenceNotes []struct {
		StartBeats    float64 `json:"start_beats"`
		DurationBeats float64 `json:"duration_beats"`
		Pitch         int     `json:"pitch"`
	} `json:"reference_notes"`
}

func decodeReferenceView(t *testing.T, v StepView) referenceViewJSON {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal step view: %v", err)
	}
	var got referenceViewJSON
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal step view: %v", err)
	}
	return got
}

// 实践二视图：reference_key=exercise2-prototype，7 个原型音的起拍/时值/音高
// 与 seed manifest 逐音一致（教材原型 1 3 2 5｜3 6 5 -，4/4）。
func TestPractice2StepViewDisclosesSeedPrototype(t *testing.T) {
	f := newEngineFixture(t, practice2ReferenceCourse())
	f.engine.refs = seedManifestRefs(t)

	// stepView 直取（E2/摘要/next_step 的共同来源）。
	got := decodeReferenceView(t, f.engine.stepView(practice2PrototypeStepID))
	if got.ReferenceKey != "exercise2-prototype" {
		t.Fatalf("practice2 视图 reference_key 期望 exercise2-prototype，实际 %q", got.ReferenceKey)
	}
	wantStarts := []float64{0, 1, 2, 3, 4, 5, 6}
	wantDurations := []float64{1, 1, 1, 1, 1, 1, 2}
	wantPitches := []int{60, 64, 62, 67, 64, 69, 67}
	if len(got.ReferenceNotes) != 7 {
		t.Fatalf("practice2 视图应带 7 个原型音，实际 %d：%+v", len(got.ReferenceNotes), got.ReferenceNotes)
	}
	for i := range wantPitches {
		n := got.ReferenceNotes[i]
		if n.StartBeats != wantStarts[i] || n.DurationBeats != wantDurations[i] || n.Pitch != wantPitches[i] {
			t.Fatalf("原型音 %d 期望 start=%v dur=%v pitch=%d，实际 %+v", i+1, wantStarts[i], wantDurations[i], wantPitches[i], n)
		}
	}

	// JSON 键名必须带下划线（前端镜像 start_beats/duration_beats/pitch）。
	raw, err := json.Marshal(f.engine.stepView(practice2PrototypeStepID))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"reference_key":"exercise2-prototype"`, `"start_beats":0`, `"duration_beats":`, `"pitch":60`} {
		if !strings.Contains(string(raw), key) {
			t.Fatalf("practice2 视图 JSON 应含键 %s，got %s", key, dataSnippet(raw))
		}
	}

	// Start 回执的 session.steps 同样带出（面板首屏即可见原型）。
	start, err := f.engine.Start(f.path, f.uuid, "c-586")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if start.Session == nil {
		t.Fatalf("start 回执缺 session")
	}
	found := false
	for i := range start.Session.Steps {
		if start.Session.Steps[i].StepID != practice2PrototypeStepID {
			continue
		}
		found = true
		sessionView := decodeReferenceView(t, start.Session.Steps[i])
		if sessionView.ReferenceKey != "exercise2-prototype" || len(sessionView.ReferenceNotes) != 7 {
			t.Fatalf("Start session 里的 practice2 步应带 7 个原型音（key=%q n=%d）", sessionView.ReferenceKey, len(sessionView.ReferenceNotes))
		}
	}
	if !found {
		t.Fatalf("Start session 缺 %s 步", practice2PrototypeStepID)
	}
}

// 588：实践三视图披露《三十里铺》前两句参照节奏（22 音，2/4 第 1–8 小节）：
// reference_key=种子键；start_beats/duration_beats 与 seed manifest 逐音一致
// （按拍，种子难度 1/4=1 拍）；pitch 呈现统一 60（C4 同音占位——种子 GM37 是
// 纯节奏占位，判分 s18 不看音高）；既有字段（kind/title/answer_window）不变。
func TestPractice3StepViewDisclosesSeedRhythmReference(t *testing.T) {
	f := newEngineFixture(t, practice2ReferenceCourse())
	refs := seedManifestRefs(t)
	f.engine.refs = refs

	seed, ok := refs("sanshilipu-first-two-phrases-rhythm")
	if !ok {
		t.Fatalf("seed manifest 应含 sanhilipu-first-two-phrases-rhythm")
	}
	if len(seed) != 22 {
		t.Fatalf("种子参照节奏应为 22 音（卡面口径），实际 %d", len(seed))
	}

	got := decodeReferenceView(t, f.engine.stepView(practice3ReferenceStepID))
	if got.ReferenceKey != "sanshilipu-first-two-phrases-rhythm" {
		t.Fatalf("practice3 视图 reference_key 期望 sanhilipu-first-two-phrases-rhythm，实际 %q", got.ReferenceKey)
	}
	if len(got.ReferenceNotes) != 22 {
		t.Fatalf("practice3 视图应带 22 个参照音，实际 %d：%+v", len(got.ReferenceNotes), got.ReferenceNotes)
	}
	for i, n := range got.ReferenceNotes {
		// 起拍/时值必须逐音等于种子（按拍；种子 start_quarter/duration_quarter）。
		if n.StartBeats != seed[i].Start || n.DurationBeats != seed[i].Duration {
			t.Fatalf("参照音 %d 起拍/时值期望 seed(%v,%v)，实际 (%v,%v)",
				i+1, seed[i].Start, seed[i].Duration, n.StartBeats, n.DurationBeats)
		}
		// pitch 统一 60（C4 同音占位，非种子 GM37）。
		if n.Pitch != 60 {
			t.Fatalf("参照音 %d pitch 期望统一 60（C4 同音占位），实际 %d", i+1, n.Pitch)
		}
	}
	// 首尾逐字锁定（第 1–8 小节：拍 [0,16)；前两句各 8 拍）。
	first, last := got.ReferenceNotes[0], got.ReferenceNotes[len(got.ReferenceNotes)-1]
	if first.StartBeats != 0 || first.DurationBeats != 0.5 {
		t.Fatalf("首音期望 start=0 dur=0.5，实际 %+v", first)
	}
	if last.StartBeats != 14 || last.DurationBeats != 2 {
		t.Fatalf("末音期望 start=14 dur=2，实际 %+v", last)
	}
	total := 0.0
	for _, n := range got.ReferenceNotes {
		total += n.DurationBeats
		// 起点必须落在十六分音符网格上（判分 s18 口径；四舍五入回读一致）。
		if math.Abs(n.StartBeats*4-math.Round(n.StartBeats*4)) > 1e-9 {
			t.Fatalf("参照音起点 %v 不在十六分网格上", n.StartBeats)
		}
	}
	if math.Abs(total-16) > 1e-9 {
		t.Fatalf("参照节奏总拍期望 16（2/4 八小节），实际 %v", total)
	}
	if math.Abs(last.StartBeats+last.DurationBeats-16) > 1e-9 {
		t.Fatalf("参照节奏结束拍期望 16，实际 %v", last.StartBeats+last.DurationBeats)
	}

	// 既有字段不变（kind/title/click_enabled/answer_window）。
	raw, err := json.Marshal(f.engine.stepView(practice3ReferenceStepID))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var shape struct {
		StepID       string    `json:"step_id"`
		Kind         string    `json:"kind"`
		Title        string    `json:"title"`
		ClickEnabled bool      `json:"click_enabled"`
		AnswerWindow []float64 `json:"answer_window"`
	}
	if err := json.Unmarshal(raw, &shape); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if shape.Kind != KindPractice3Reference || shape.Title != "实践三·参照《三十里铺》节奏写八小节" || !shape.ClickEnabled {
		t.Fatalf("practice3 既有字段应不变，got %+v", shape)
	}
	if len(shape.AnswerWindow) != 2 || shape.AnswerWindow[0] != 0 || shape.AnswerWindow[1] != 16 {
		t.Fatalf("practice3 answer_window 应保持 [0,16]，got %+v", shape.AnswerWindow)
	}
	for _, key := range []string{`"reference_key":"sanshilipu-first-two-phrases-rhythm"`, `"start_beats":0`, `"duration_beats":`, `"pitch":60`} {
		if !strings.Contains(string(raw), key) {
			t.Fatalf("practice3 视图 JSON 应含键 %s，got %s", key, dataSnippet(raw))
		}
	}
	if strings.Contains(string(raw), `"pitch":37`) {
		t.Fatalf("practice3 视图不得下发种子 GM37 占位音高，got %s", dataSnippet(raw))
	}

	// Start 回执的 session.steps 同样带出（面板首屏即可见参照节奏）。
	start, err := f.engine.Start(f.path, f.uuid, "c-588")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if start.Session == nil {
		t.Fatalf("start 回执缺 session")
	}
	found := false
	for i := range start.Session.Steps {
		if start.Session.Steps[i].StepID != practice3ReferenceStepID {
			continue
		}
		found = true
		sessionView := decodeReferenceView(t, start.Session.Steps[i])
		if sessionView.ReferenceKey != "sanshilipu-first-two-phrases-rhythm" || len(sessionView.ReferenceNotes) != 22 {
			t.Fatalf("Start session 里的 practice3 步应带 22 个参照音（key=%q n=%d）",
				sessionView.ReferenceKey, len(sessionView.ReferenceNotes))
		}
		for _, n := range sessionView.ReferenceNotes {
			if n.Pitch != 60 {
				t.Fatalf("Start session 参照音 pitch 应统一 60，实际 %d", n.Pitch)
			}
		}
	}
	if !found {
		t.Fatalf("Start session 缺 %s 步", practice3ReferenceStepID)
	}
}

// 其余步两键仍不出现（588）：practice1 步即便配了 reference_key 也不披露，
// 披露面只认 practice2_technique / practice3_reference。
func TestOtherStepKindsDoNotDiscloseReference(t *testing.T) {
	f := newEngineFixture(t, practice2ReferenceCourse())
	f.engine.refs = seedManifestRefs(t)
	raw, err := json.Marshal(f.engine.stepView("s13_form_free_curve"))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, forbidden := range []string{"reference_key", "reference_notes"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("practice1 视图不得出现 %s 键，got %s", forbidden, dataSnippet(raw))
		}
	}
}

// 参照缝缺席/键不可解析：practice2、practice3 视图两键都不出现（fail-honest，不猜音符）。
func TestReferenceViewHonestWhenUnresolvable(t *testing.T) {
	f := newEngineFixture(t, practice2ReferenceCourse())
	for _, stepID := range []string{practice2PrototypeStepID, practice3ReferenceStepID} {
		got := decodeReferenceView(t, f.engine.stepView(stepID))
		if got.ReferenceKey != "" || len(got.ReferenceNotes) != 0 {
			t.Fatalf("%s: refs 未注入时不得披露参照（key=%q n=%d）", stepID, got.ReferenceKey, len(got.ReferenceNotes))
		}
	}
	f.engine.refs = func(string) ([]lessonjudge.Note, bool) { return nil, false }
	for _, stepID := range []string{practice2PrototypeStepID, practice3ReferenceStepID} {
		got := decodeReferenceView(t, f.engine.stepView(stepID))
		if got.ReferenceKey != "" || len(got.ReferenceNotes) != 0 {
			t.Fatalf("%s: 键不可解析时不得披露参照（key=%q n=%d）", stepID, got.ReferenceKey, len(got.ReferenceNotes))
		}
	}
}

// 588：实践二披露不受 practice3 扩展影响（同缝同 manifest，pitch 仍原样）。
func TestPractice2ReferenceNotesKeepSeedPitches(t *testing.T) {
	f := newEngineFixture(t, practice2ReferenceCourse())
	refs := seedManifestRefs(t)
	f.engine.refs = refs
	seed, ok := refs("exercise2-prototype")
	if !ok || len(seed) != 7 {
		t.Fatalf("seed exercise2-prototype 应可解析且 7 音（ok=%v n=%d）", ok, len(seed))
	}
	view := decodeReferenceView(t, f.engine.stepView(practice2PrototypeStepID))
	if len(view.ReferenceNotes) != 7 {
		t.Fatalf("practice2 仍应 7 音，实际 %d", len(view.ReferenceNotes))
	}
	wantPitch := make([]int, len(seed))
	for i := range seed {
		wantPitch[i] = seed[i].Pitch
	}
	gotPitch := make([]int, len(view.ReferenceNotes))
	for i := range view.ReferenceNotes {
		gotPitch[i] = view.ReferenceNotes[i].Pitch
	}
	if !reflect.DeepEqual(gotPitch, wantPitch) {
		t.Fatalf("practice2 pitch 应与种子一致（不参与 practice3 的 60 占位映射），want %v got %v", wantPitch, gotPitch)
	}
}

// 588 真试听输入：practice3 视图的 reference_audio_path 经引擎既有的材料音频
// 映射（LoadedBank.WavAudio，与 teach AudioFilePath 同源）解析到仓库内实际
// 渲染件绝对路径；practice2 原型无试听映射 → 字段缺席（不冒充可听）。
func TestPractice3StepViewCarriesReferenceAudioPath(t *testing.T) {
	manifest := filepath.Join(pkgDir(t), "..", "..", "..", "coord", "lesson-designs",
		"music-creation-unit2", "assets", "wav", "material-wav-manifest.json")
	t.Setenv("VIT_LESSON_MATERIAL_WAV_MANIFEST", manifest)

	f := newEngineFixture(t, practice2ReferenceCourse())
	f.engine.refs = seedManifestRefs(t)
	// Start 触发 ensureBank → 加载材料音频映射（与生产首屏同序）。
	if _, err := f.engine.Start(f.path, f.uuid, "c-588-audio"); err != nil {
		t.Fatalf("start: %v", err)
	}

	want := filepath.Join(filepath.Dir(manifest), "sanshilipu-first-two-phrases-rhythm.wav")
	view := f.engine.stepView(practice3ReferenceStepID)
	if view.ReferenceAudioPath != want {
		t.Fatalf("practice3 reference_audio_path 期望 %q，实际 %q", want, view.ReferenceAudioPath)
	}
	if info, err := os.Stat(want); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		t.Fatalf("参照节奏渲染 wav 应在盘且非空（%q）：err=%v", want, err)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"reference_audio_path":"`) {
		t.Fatalf("practice3 视图 JSON 应含 reference_audio_path，got %s", dataSnippet(raw))
	}
	// ② prototype 参照（exercise2-prototype）无音频映射：字段缺席。
	p2 := f.engine.stepView(practice2PrototypeStepID)
	if p2.ReferenceAudioPath != "" {
		t.Fatalf("practice2 原型无试听映射，reference_audio_path 应缺席，实际 %q", p2.ReferenceAudioPath)
	}
	rawP2, err := json.Marshal(p2)
	if err != nil {
		t.Fatalf("marshal practice2: %v", err)
	}
	if strings.Contains(string(rawP2), "reference_audio_path") {
		t.Fatalf("practice2 视图不得出现 reference_audio_path，got %s", dataSnippet(rawP2))
	}
}

// 588 无映射（manifest 无该 ref / 未注入）：reference_audio_path 缺席
// （fail-honest，面板显示「试听未就绪（缺少渲染件）」而不是假按钮）。
func TestPractice3ReferenceAudioPathAbsentWhenUnmapped(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "material-wav-manifest.json")
	if err := os.WriteFile(manifestPath, []byte(`{"materials":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIT_LESSON_MATERIAL_WAV_MANIFEST", manifestPath)

	f := newEngineFixture(t, practice2ReferenceCourse())
	f.engine.refs = seedManifestRefs(t)
	if _, err := f.engine.Start(f.path, f.uuid, "c-588-noaudio"); err != nil {
		t.Fatalf("start: %v", err)
	}
	view := f.engine.stepView(practice3ReferenceStepID)
	if view.ReferenceAudioPath != "" {
		t.Fatalf("无音频映射时 reference_audio_path 应缺席，实际 %q", view.ReferenceAudioPath)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "reference_audio_path") {
		t.Fatalf("无映射时视图不得出现 reference_audio_path，got %s", dataSnippet(raw))
	}
	// 音符披露不受音频映射影响（仍 22 音 / pitch 全 60）。
	if len(view.ReferenceNotes) != 22 {
		t.Fatalf("无音频映射不应影响参照音符披露，got %d 音", len(view.ReferenceNotes))
	}
	for _, n := range view.ReferenceNotes {
		if n.Pitch != 60 {
			t.Fatalf("无音频映射不应影响 pitch=60 占位，got %d", n.Pitch)
		}
	}
}

// 593 PRACTICE3-LISTEN-RHYTHM-USE-1：practice3「先听《三十里铺》原旋律」——
// 步视图新增 reference_melody_audio_path（固定 ref 常量
// reference-sanshilipu-melody-v2，不改课程文档），经同一材料音频映射解析到
// 实际渲染件；与 588 的节奏 wav 字段语义分工并存（节奏=放进答题轨的写作参照）。
func TestPractice3StepViewCarriesReferenceMelodyAudioPath(t *testing.T) {
	manifest := filepath.Join(pkgDir(t), "..", "..", "..", "coord", "lesson-designs",
		"music-creation-unit2", "assets", "wav", "material-wav-manifest.json")
	t.Setenv("VIT_LESSON_MATERIAL_WAV_MANIFEST", manifest)

	f := newEngineFixture(t, practice2ReferenceCourse())
	f.engine.refs = seedManifestRefs(t)
	if _, err := f.engine.Start(f.path, f.uuid, "c-593-melody"); err != nil {
		t.Fatalf("start: %v", err)
	}

	want := filepath.Join(filepath.Dir(manifest), "reference-sanshilipu-melody-v2.wav")
	view := f.engine.stepView(practice3ReferenceStepID)
	if view.ReferenceMelodyAudioPath != want {
		t.Fatalf("practice3 reference_melody_audio_path 期望 %q，实际 %q", want, view.ReferenceMelodyAudioPath)
	}
	if info, err := os.Stat(want); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		t.Fatalf("原旋律渲染 wav 应在盘且非空（%q）：err=%v", want, err)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"reference_melody_audio_path":"`) {
		t.Fatalf("practice3 视图 JSON 应含 reference_melody_audio_path，got %s", dataSnippet(raw))
	}
	// 588 的节奏 wav 字段仍在（本卡不改其引擎语义；webui 侧只把试听位让给原旋律）。
	rhythmWant := filepath.Join(filepath.Dir(manifest), "sanshilipu-first-two-phrases-rhythm.wav")
	if view.ReferenceAudioPath != rhythmWant {
		t.Fatalf("588 reference_audio_path 应保持解析 %q，实际 %q", rhythmWant, view.ReferenceAudioPath)
	}
	// practice2 原型卡无原旋律试听位（行为不变）。
	p2 := f.engine.stepView(practice2PrototypeStepID)
	if p2.ReferenceMelodyAudioPath != "" {
		t.Fatalf("practice2 不应有原旋律试听路径，实际 %q", p2.ReferenceMelodyAudioPath)
	}
	rawP2, err := json.Marshal(p2)
	if err != nil {
		t.Fatalf("marshal practice2: %v", err)
	}
	if strings.Contains(string(rawP2), "reference_melody_audio_path") {
		t.Fatalf("practice2 视图不得出现 reference_melody_audio_path，got %s", dataSnippet(rawP2))
	}
}

// 593 无映射（manifest 无该 ref / 未注入）：原旋律试听路径缺席
// （fail-honest，面板显示「试听未就绪（缺少渲染件）」而不是假按钮）。
func TestPractice3ReferenceMelodyAudioPathAbsentWhenUnmapped(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "material-wav-manifest.json")
	if err := os.WriteFile(manifestPath, []byte(`{"materials":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIT_LESSON_MATERIAL_WAV_MANIFEST", manifestPath)

	f := newEngineFixture(t, practice2ReferenceCourse())
	f.engine.refs = seedManifestRefs(t)
	if _, err := f.engine.Start(f.path, f.uuid, "c-593-noaudio"); err != nil {
		t.Fatalf("start: %v", err)
	}
	view := f.engine.stepView(practice3ReferenceStepID)
	if view.ReferenceMelodyAudioPath != "" {
		t.Fatalf("无音频映射时 reference_melody_audio_path 应缺席，实际 %q", view.ReferenceMelodyAudioPath)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "reference_melody_audio_path") {
		t.Fatalf("无映射时视图不得出现 reference_melody_audio_path，got %s", dataSnippet(raw))
	}
	// 节奏音符披露不受影响（仍 22 音 / pitch 全 60）。
	if len(view.ReferenceNotes) != 22 {
		t.Fatalf("无原旋律映射不应影响参照音符披露，got %d 音", len(view.ReferenceNotes))
	}
}

func dataSnippet(raw []byte) string {
	s := string(raw)
	if len(s) > 600 {
		return s[:600] + "…"
	}
	return s
}
