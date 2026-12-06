package lessonpreset

// 假内核（仿 harness 测试 fakeKernelClient 先例 + tutor_sim 命令链断言形态）：
// 维护最小工程状态（轨序/名/静音/拍号/拍号表/循环/节拍器），记录全部命令。
// 零栈运行状态零落盘（无 t.TempDir 需求；AGENTS §5 测试卫生）。

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

type fkTrack struct {
	id        string
	name      string
	mute      bool
	clipCount int // 学生内容锚点：clip 数在预置前后必须不变
}

type fkCommand struct {
	cmd string
	all map[string]any
}

type fakeKernel struct {
	tracks     []fkTrack
	nextID     int
	meterNum   int
	meterDen   int
	meterTable []map[string]any
	loop       *LoopRegion
	click      bool
	commands   []fkCommand
}

func newFakeKernel(studentTracks ...fkTrack) *fakeKernel {
	k := &fakeKernel{tracks: append([]fkTrack(nil), studentTracks...), nextID: 1}
	for i := range k.tracks {
		k.tracks[i].id = fmt.Sprintf("t%d", k.nextID)
		k.nextID++
	}
	return k
}

func (k *fakeKernel) send(_ context.Context, cmd map[string]any) (map[string]any, error) {
	name, _ := cmd["cmd"].(string)
	k.commands = append(k.commands, fkCommand{cmd: name, all: cmd})
	switch name {
	case "get_project_state":
		rows := make([]any, 0, len(k.tracks))
		for _, t := range k.tracks {
			clips := make([]any, 0, t.clipCount)
			for i := 0; i < t.clipCount; i++ {
				clips = append(clips, map[string]any{"clip_id": fmt.Sprintf("%s_c%d", t.id, i)})
			}
			rows = append(rows, map[string]any{
				"track_id": t.id, "track_name": t.name, "mute": t.mute, "clips": clips,
			})
		}
		return map[string]any{"status": "ok", "tracks": rows}, nil
	case "add_track":
		// 内核语义（503 §5.3-5）：入参被忽略，固定名 "Track N"，末尾插入。
		k.nextID++
		id := fmt.Sprintf("t%d", k.nextID)
		k.tracks = append(k.tracks, fkTrack{id: id, name: fmt.Sprintf("Track %d", k.nextID-1)})
		return map[string]any{"status": "ok", "track_id": id}, nil
	case "rename_track":
		trackID, _ := cmd["track_id"].(string)
		newName, _ := cmd["name"].(string)
		for i := range k.tracks {
			if k.tracks[i].id == trackID {
				k.tracks[i].name = newName
				return map[string]any{"status": "ok"}, nil
			}
		}
		return map[string]any{"status": "error", "error": "rename_track: track not found"}, nil
	case "set_mute":
		trackID, _ := cmd["track_id"].(string)
		mute, _ := cmd["mute"].(bool)
		for i := range k.tracks {
			if k.tracks[i].id == trackID {
				k.tracks[i].mute = mute
				return map[string]any{"status": "ok"}, nil
			}
		}
		return map[string]any{"status": "error", "error": "set_mute: track not found"}, nil
	case "set_time_signature":
		k.meterNum = intOf(cmd["numerator"])
		k.meterDen = intOf(cmd["denominator"])
		k.meterTable = nil
		return map[string]any{"status": "ok"}, nil
	case "set_time_signature_table":
		rows, _ := cmd["entries"].([]any)
		// 整表替换语义：表成为工程拍号唯一形态，单值形态清零。
		k.meterNum, k.meterDen = 0, 0
		k.meterTable = make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			m, _ := row.(map[string]any)
			k.meterTable = append(k.meterTable, m)
		}
		return map[string]any{"status": "ok"}, nil
	case "transport_set_loop":
		k.loop = &LoopRegion{
			StartSeconds: floatOf(cmd["start_seconds"]),
			EndSeconds:   floatOf(cmd["end_seconds"]),
		}
		return map[string]any{"status": "ok"}, nil
	case "set_click":
		k.click, _ = cmd["enabled"].(bool)
		return map[string]any{"status": "ok"}, nil
	default:
		return map[string]any{"status": "error", "error": fmt.Sprintf("unexpected command %q", name)}, nil
	}
}

func intOf(v any) int {
	f, ok := v.(int)
	if ok {
		return f
	}
	ff, ok := v.(float64)
	if ok {
		return int(ff)
	}
	return 0
}

func floatOf(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	default:
		return 0
	}
}

// ---- 断言辅助 ----

func cmdCount(k *fakeKernel, cmd string) int {
	n := 0
	for _, c := range k.commands {
		if c.cmd == cmd {
			n++
		}
	}
	return n
}

func cmdsSince(k *fakeKernel, start int, cmd string) int {
	n := 0
	for _, c := range k.commands[start:] {
		if c.cmd == cmd {
			n++
		}
	}
	return n
}

func trackByName(t *testing.T, k *fakeKernel, name string) fkTrack {
	t.Helper()
	for _, tr := range k.tracks {
		if tr.name == name {
			return tr
		}
	}
	t.Fatalf("track %q not found; tracks=%+v", name, k.tracks)
	return fkTrack{}
}

func studentTrackByID(t *testing.T, k *fakeKernel, id string) fkTrack {
	t.Helper()
	for _, tr := range k.tracks {
		if tr.id == id {
			return tr
		}
	}
	t.Fatalf("track id %q not found", id)
	return fkTrack{}
}

func fatalIfErr(t *testing.T, err error, what string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: unexpected error: %v", what, err)
	}
}

func mustContainOnce(t *testing.T, got, want int, what string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %d, want %d", what, got, want)
	}
}

// 学生既有轨（非答题闭集）：A1 断言的原内容锚点。
func studentFixture() []fkTrack {
	return []fkTrack{{name: "主旋律", mute: false, clipCount: 2}}
}

// ---- A1：启动预置 ----

// A1 主链：空工程之外（含一条学生轨）→ 四轨按闭集序追加在现有轨之后、
// 全静音；add_track→rename_track→set_mute(true) 每轨一套；学生轨零触碰。
func TestPresetAnswerAreaCreatesFourMutedTracksAfterExisting(t *testing.T) {
	k := newFakeKernel(studentFixture()...)
	studentID := k.tracks[0].id
	r := NewPresetRunner(k.send)

	rec, err := r.PresetAnswerArea(PresetTarget{ProjectUUID: "pu-1"})
	fatalIfErr(t, err, "PresetAnswerArea")

	if !reflect.DeepEqual(rec.TracksAdded, AnswerTrackNames) {
		t.Fatalf("tracks_added=%v, want %v", rec.TracksAdded, AnswerTrackNames)
	}
	if len(rec.TracksSkipped) != 0 {
		t.Fatalf("tracks_skipped=%v, want empty", rec.TracksSkipped)
	}
	if !rec.AllMuted || !rec.ExistingContentUntouched || rec.ProjectUUID != "pu-1" {
		t.Fatalf("receipt=%+v", rec)
	}

	// 建轨顺序与位置：学生轨在最前，四条答题轨按闭集序紧随其后。
	wantOrder := append([]string{"主旋律"}, AnswerTrackNames...)
	gotOrder := make([]string, 0, len(k.tracks))
	for _, tr := range k.tracks {
		gotOrder = append(gotOrder, tr.name)
	}
	if !reflect.DeepEqual(gotOrder, wantOrder) {
		t.Fatalf("track order=%v, want %v", gotOrder, wantOrder)
	}

	// 每轨命令链：add_track ×1 → rename_track ×1（闭集名）→ set_mute(true) ×1。
	mustContainOnce(t, cmdCount(k, "add_track"), 4, "add_track count")
	mustContainOnce(t, cmdCount(k, "rename_track"), 4, "rename_track count")
	mustContainOnce(t, cmdCount(k, "set_mute"), 4, "set_mute count")
	renamed := 0
	for _, c := range k.commands {
		if c.cmd == "rename_track" && containsName(AnswerTrackNames, c.all["name"].(string)) {
			renamed++
		}
	}
	mustContainOnce(t, renamed, 4, "rename to closed-set names")
	for _, c := range k.commands {
		if c.cmd == "set_mute" && c.all["mute"] != true {
			t.Fatalf("A1 set_mute must be true: %+v", c.all)
		}
	}

	// 状态终值：四轨全静音。
	for _, name := range AnswerTrackNames {
		if tr := trackByName(t, k, name); !tr.mute {
			t.Fatalf("answer track %q not muted", name)
		}
	}

	// 学生原内容零触碰：学生轨 id 上零 mutation 命令；clip 数不变。
	for _, c := range k.commands {
		if c.cmd == "get_project_state" {
			continue
		}
		if c.all["track_id"] == studentID {
			t.Fatalf("student track %s was mutated: %+v", studentID, c.all)
		}
	}
	if got := studentTrackByID(t, k, studentID); got.clipCount != 2 || got.mute {
		t.Fatalf("student track changed: %+v", got)
	}
}

// A1 幂等：重入时已对名轨跳过建轨（零 add_track/rename_track）；已全静音
// 时零 set_mute（命令面完全静默）。
func TestPresetAnswerAreaIdempotentReentry(t *testing.T) {
	k := newFakeKernel(studentFixture()...)
	r := NewPresetRunner(k.send)
	_, err := r.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "first PresetAnswerArea")

	before := len(k.commands)
	rec, err := r.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "second PresetAnswerArea")

	if cmdsSince(k, before, "add_track") != 0 || cmdsSince(k, before, "rename_track") != 0 {
		t.Fatalf("reentry must skip creation: commands=%+v", k.commands[before:])
	}
	mustContainOnce(t, cmdsSince(k, before, "set_mute"), 0, "reentry set_mute (already muted)")
	if !reflect.DeepEqual(rec.TracksSkipped, AnswerTrackNames) {
		t.Fatalf("tracks_skipped=%v, want %v", rec.TracksSkipped, AnswerTrackNames)
	}
	if len(rec.TracksAdded) != 0 || !rec.AllMuted {
		t.Fatalf("receipt=%+v", rec)
	}
}

// A1 幂等补静音：重入时某答题轨被人解静音 → 只对该轨补 set_mute(true)。
func TestPresetAnswerAreaReentryRemutesDriftedTrack(t *testing.T) {
	k := newFakeKernel()
	r := NewPresetRunner(k.send)
	_, err := r.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "first PresetAnswerArea")

	// 漂移：答题二被解静音（模拟内核侧漂移）。
	drifted := trackByName(t, k, "答题二")
	drifted.mute = false
	for i := range k.tracks {
		if k.tracks[i].id == drifted.id {
			k.tracks[i].mute = false
		}
	}

	before := len(k.commands)
	rec, err := r.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "reentry PresetAnswerArea")

	mustContainOnce(t, cmdsSince(k, before, "set_mute"), 1, "reentry remute count")
	if !trackByName(t, k, "答题二").mute {
		t.Fatalf("drifted track not remuted")
	}
	if !reflect.DeepEqual(rec.TracksSkipped, AnswerTrackNames) {
		t.Fatalf("tracks_skipped=%v", rec.TracksSkipped)
	}
}

// A1 负例（零触碰）：学生轨/clip/拍号在预置前后不变；拍号命令零下发。
func TestPresetAnswerAreaExistingContentUntouchedNegative(t *testing.T) {
	k := newFakeKernel(studentFixture()...)
	k.meterNum, k.meterDen = 3, 4 // 学生工程既有拍号 3/4
	r := NewPresetRunner(k.send)

	_, err := r.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "PresetAnswerArea")

	mustContainOnce(t, cmdCount(k, "set_time_signature"), 0, "set_time_signature")
	mustContainOnce(t, cmdCount(k, "set_time_signature_table"), 0, "set_time_signature_table")
	mustContainOnce(t, cmdCount(k, "transport_set_loop"), 0, "transport_set_loop")
	mustContainOnce(t, cmdCount(k, "set_click"), 0, "set_click")
	if k.meterNum != 3 || k.meterDen != 4 {
		t.Fatalf("project meter changed: %d/%d", k.meterNum, k.meterDen)
	}
}

// ---- A2：进题切状态（绝对设定值） ----

func cfgA() StepAudioConfig {
	return StepAudioConfig{
		AnswerTrack:  "答题一",
		Meter:        MeterSpec{Numerator: 4, Denominator: 4},
		Loop:         &LoopRegion{StartSeconds: 0, EndSeconds: 8},
		ClickEnabled: true,
	}
}

func cfgB() StepAudioConfig {
	return StepAudioConfig{
		AnswerTrack:  "答题三",
		Meter:        MeterSpec{Table: []MeterTableEntry{{StartBar: 1, Numerator: 2, Denominator: 4}, {StartBar: 5, Numerator: 3, Denominator: 4}}},
		Loop:         &LoopRegion{StartSeconds: 16, EndSeconds: 24},
		ClickEnabled: false,
	}
}

func assertState(t *testing.T, k *fakeKernel, cfg StepAudioConfig) {
	t.Helper()
	for _, tr := range k.tracks {
		if !containsName(AnswerTrackNames, tr.name) {
			continue
		}
		wantMute := tr.name != cfg.AnswerTrack
		if tr.mute != wantMute {
			t.Fatalf("track %q mute=%v, want %v", tr.name, tr.mute, wantMute)
		}
	}
	if len(cfg.Meter.Table) > 0 {
		if k.meterTable == nil || len(k.meterTable) != len(cfg.Meter.Table) {
			t.Fatalf("meter table=%+v, want %d entries", k.meterTable, len(cfg.Meter.Table))
		}
		for i, want := range cfg.Meter.Table {
			got := k.meterTable[i]
			if intOf(got["start_bar"]) != want.StartBar || intOf(got["numerator"]) != want.Numerator || intOf(got["denominator"]) != want.Denominator {
				t.Fatalf("meter table[%d]=%+v, want %+v", i, got, want)
			}
		}
		if k.meterNum != 0 || k.meterDen != 0 {
			t.Fatalf("single meter leaked past table set: %d/%d", k.meterNum, k.meterDen)
		}
	} else if cfg.Meter.Numerator != 0 {
		if k.meterNum != cfg.Meter.Numerator || k.meterDen != cfg.Meter.Denominator || k.meterTable != nil {
			t.Fatalf("meter=%d/%d table=%+v, want %d/%d nil", k.meterNum, k.meterDen, k.meterTable, cfg.Meter.Numerator, cfg.Meter.Denominator)
		}
	}
	if cfg.Loop == nil {
		if k.loop != nil {
			t.Fatalf("loop=%+v, want nil", k.loop)
		}
	} else if k.loop == nil || *k.loop != *cfg.Loop {
		t.Fatalf("loop=%+v, want %+v", k.loop, *cfg.Loop)
	}
	if k.click != cfg.ClickEnabled {
		t.Fatalf("click=%v, want %v", k.click, cfg.ClickEnabled)
	}
}

func assertReceiptA2(t *testing.T, rec PresetReceipt, cfg StepAudioConfig) {
	t.Helper()
	if rec.UnmutedTrack != cfg.AnswerTrack {
		t.Fatalf("unmuted=%q, want %q", rec.UnmutedTrack, cfg.AnswerTrack)
	}
	wantMuted := make([]string, 0, 3)
	for _, name := range AnswerTrackNames {
		if name != cfg.AnswerTrack {
			wantMuted = append(wantMuted, name)
		}
	}
	if !reflect.DeepEqual(rec.MutedTracks, wantMuted) {
		t.Fatalf("muted=%v, want %v", rec.MutedTracks, wantMuted)
	}
	if rec.ClickEnabled != cfg.ClickEnabled {
		t.Fatalf("receipt click=%v, want %v", rec.ClickEnabled, cfg.ClickEnabled)
	}
	if rec.Meter == nil {
		t.Fatalf("receipt meter nil")
	}
}

// A2 绝对性：A→B→A（任意两题互跳）后，状态与首次进 A 完全一致——
// 验收清单 A2「从任何一题直接跳到另一题也一致（不依赖上一题）」。
func TestEnterStepPresetAbsoluteStateAnyToAny(t *testing.T) {
	k := newFakeKernel()
	r := NewPresetRunner(k.send)
	_, err := r.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "PresetAnswerArea")

	recA, err := r.EnterStepPreset(PresetTarget{ProjectUUID: "pu-1"}, cfgA())
	fatalIfErr(t, err, "enter A")
	assertState(t, k, cfgA())
	assertReceiptA2(t, recA, cfgA())
	if recA.Meter.Mode != "single" || recA.Meter.Numerator != 4 || recA.Meter.Denominator != 4 {
		t.Fatalf("A meter receipt=%+v", recA.Meter)
	}
	if recA.LoopRegion == nil || *recA.LoopRegion != *cfgA().Loop {
		t.Fatalf("A loop receipt=%+v", recA.LoopRegion)
	}

	recB, err := r.EnterStepPreset(PresetTarget{}, cfgB())
	fatalIfErr(t, err, "enter B")
	assertState(t, k, cfgB())
	assertReceiptA2(t, recB, cfgB())
	if recB.Meter.Mode != "table" || len(recB.Meter.Entries) != 2 {
		t.Fatalf("B meter receipt=%+v", recB.Meter)
	}

	if _, err := r.EnterStepPreset(PresetTarget{}, cfgA()); err != nil {
		t.Fatalf("re-enter A: %v", err)
	}
	assertState(t, k, cfgA())
}

// A2 连续两次进同一题：状态一致（重入幂等重放），且第二次命令序列与
// 第一次逐条同形（绝对值无条件重发，漂移被拉回）。
func TestEnterStepPresetSameStepTwiceDeterministic(t *testing.T) {
	k := newFakeKernel()
	r := NewPresetRunner(k.send)
	_, err := r.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "PresetAnswerArea")

	first := len(k.commands)
	if _, err := r.EnterStepPreset(PresetTarget{}, cfgB()); err != nil {
		t.Fatalf("enter B: %v", err)
	}
	second := len(k.commands)
	if _, err := r.EnterStepPreset(PresetTarget{}, cfgB()); err != nil {
		t.Fatalf("re-enter B: %v", err)
	}
	assertState(t, k, cfgB())

	seq1 := k.commands[first:second]
	seq2 := k.commands[second:]
	if len(seq1) != len(seq2) {
		t.Fatalf("command sequence length drift: %d vs %d", len(seq1), len(seq2))
	}
	for i := range seq1 {
		if seq1[i].cmd != seq2[i].cmd {
			t.Fatalf("command %d differs: %q vs %q", i, seq1[i].cmd, seq2[i].cmd)
		}
	}
	// 闭集四轨每轨一条 set_mute。
	mustContainOnce(t, cmdsSince(k, second, "set_mute"), 4, "set_mute per enter")
}

// A2 knowledge 步（无答题轨出声、无拍号、无循环）：四轨全静音、
// 不发拍号/循环命令、set_click(false) 显式下发（P3 门绝对设定）。
func TestEnterStepPresetKnowledgeStepAllMuted(t *testing.T) {
	k := newFakeKernel()
	r := NewPresetRunner(k.send)
	_, err := r.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "PresetAnswerArea")

	start := len(k.commands)
	rec, err := r.EnterStepPreset(PresetTarget{}, StepAudioConfig{})
	fatalIfErr(t, err, "enter knowledge step")

	assertState(t, k, StepAudioConfig{})
	if rec.UnmutedTrack != "" || len(rec.MutedTracks) != 4 {
		t.Fatalf("receipt mute face=%+v", rec)
	}
	if rec.Meter == nil || rec.Meter.Mode != "none" || rec.LoopRegion != nil || rec.ClickEnabled {
		t.Fatalf("receipt=%+v", rec)
	}
	mustContainOnce(t, cmdsSince(k, start, "set_time_signature"), 0, "set_time_signature")
	mustContainOnce(t, cmdsSince(k, start, "set_time_signature_table"), 0, "set_time_signature_table")
	mustContainOnce(t, cmdsSince(k, start, "transport_set_loop"), 0, "transport_set_loop")
	mustContainOnce(t, cmdsSince(k, start, "set_click"), 1, "set_click")
	if k.click {
		t.Fatalf("click should be explicitly off")
	}
}

// A2 fail-closed：配置非法 → 零命令下发；答题轨缺失/闭集外 → 报错不静默。
func TestEnterStepPresetFailClosed(t *testing.T) {
	r := NewPresetRunner(newFakeKernel().send)

	// 非法拍号表（首行非 bar 1）→ 校验先于一切命令，零下发。
	k := newFakeKernel()
	r = NewPresetRunner(k.send)
	if _, err := r.EnterStepPreset(PresetTarget{}, StepAudioConfig{
		Meter: MeterSpec{Table: []MeterTableEntry{{StartBar: 2, Numerator: 3, Denominator: 4}}},
	}); err == nil || !strings.Contains(err.Error(), "bar 1") {
		t.Fatalf("want first-bar-1 error, got %v", err)
	}
	mustContainOnce(t, len(k.commands), 0, "commands after invalid meter")

	// 非法拍号（分母越界）→ 零下发。
	k2 := newFakeKernel()
	r2 := NewPresetRunner(k2.send)
	if _, err := r2.EnterStepPreset(PresetTarget{}, StepAudioConfig{
		Meter: MeterSpec{Numerator: 4, Denominator: 0},
	}); err == nil {
		t.Fatalf("want denominator error, got nil")
	}
	mustContainOnce(t, len(k2.commands), 0, "commands after invalid single meter")

	// 非法循环（start >= end）→ 零下发。
	k3 := newFakeKernel()
	r3 := NewPresetRunner(k3.send)
	if _, err := r3.EnterStepPreset(PresetTarget{}, StepAudioConfig{
		Loop: &LoopRegion{StartSeconds: 8, EndSeconds: 8},
	}); err == nil {
		t.Fatalf("want loop range error, got nil")
	}
	mustContainOnce(t, len(k3.commands), 0, "commands after invalid loop")

	// 答题轨未建（A1 未先行）→ 报错点名 PresetAnswerArea。
	k4 := newFakeKernel()
	r4 := NewPresetRunner(k4.send)
	if _, err := r4.EnterStepPreset(PresetTarget{}, cfgA()); err == nil || !strings.Contains(err.Error(), "PresetAnswerArea") {
		t.Fatalf("want missing-track error, got %v", err)
	}

	// 闭集外答题轨名 → 拒绝。
	k5 := newFakeKernel()
	r5 := NewPresetRunner(k5.send)
	_, err := r5.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "PresetAnswerArea")
	if _, err := r5.EnterStepPreset(PresetTarget{}, StepAudioConfig{AnswerTrack: "主旋律"}); err == nil || !strings.Contains(err.Error(), "closed set") {
		t.Fatalf("want closed-set error, got %v", err)
	}
}

// 回执 Meter.Entries 是输入拷贝（改回执不影响调用方配置）。
func TestReceiptMeterEntriesAreCopies(t *testing.T) {
	k := newFakeKernel()
	r := NewPresetRunner(k.send)
	_, err := r.PresetAnswerArea(PresetTarget{})
	fatalIfErr(t, err, "PresetAnswerArea")

	cfg := cfgB()
	rec, err := r.EnterStepPreset(PresetTarget{}, cfg)
	fatalIfErr(t, err, "enter")
	rec.Meter.Entries[0].StartBar = 99
	if cfg.Meter.Table[0].StartBar != 1 {
		t.Fatalf("caller config mutated through receipt")
	}
}
