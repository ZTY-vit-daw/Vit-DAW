package lessonpreset

// 516 LESSON-WIRING-1 薄适配层测试：lessonrun.PresetRunner 消费面 → 本包
// 真实现的类型搬运、回执映射与拍计 loop fail-closed。fakeKernel 复用
// preset_test.go（同包）；零栈、运行状态零落盘（AGENTS §5 测试卫生）。

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonrun"
)

// 编译期断言：适配器满足 511 契约 §4.3 消费缝（chat/server.go 装配注入面）。
var _ lessonrun.PresetRunner = (*RunPresetRunner)(nil)

// runAdapterLessonTracks 返回已建好四条答题轨的假内核（A2 场景）。
func runAdapterLessonTracks() *fakeKernel {
	return newFakeKernel(
		fkTrack{name: "答题一"},
		fkTrack{name: "答题二"},
		fkTrack{name: "答题三"},
		fkTrack{name: "鼓"},
	)
}

func TestRunAdapterPresetAnswerAreaMapsReceipt(t *testing.T) {
	k := newFakeKernel(studentFixture()...) // 学生轨在前，四轨建在其后
	adapter := NewRunPresetRunner(k.send)

	receipt, err := adapter.PresetAnswerArea(lessonrun.PresetTarget{ProjectPath: "p.vit", ProjectUUID: "uuid-run"})
	fatalIfErr(t, err, "PresetAnswerArea")

	if len(receipt.TracksAdded) != len(AnswerTrackNames) {
		t.Fatalf("tracks_added mapping: got %v, want closed set %v", receipt.TracksAdded, AnswerTrackNames)
	}
	if len(receipt.TracksRenamed) != len(AnswerTrackNames) {
		// A1 建轨=add_track+rename_track 两步命名：511 侧 TracksRenamed 同全集。
		t.Fatalf("tracks_renamed mapping: got %v, want %v (added tracks are two-step named)", receipt.TracksRenamed, receipt.TracksAdded)
	}
	if !receipt.AllMuted || !receipt.ExistingContentUntouched {
		t.Fatalf("all_muted/existing_content_untouched mapping: %+v", receipt)
	}

	// 命令链：1×get_project_state + 4×(add_track+rename_track+set_mute)。
	mustContainOnce(t, cmdCount(k, "get_project_state"), 1, "get_project_state count")
	mustContainOnce(t, cmdCount(k, "add_track"), len(AnswerTrackNames), "add_track count")
	mustContainOnce(t, cmdCount(k, "rename_track"), len(AnswerTrackNames), "rename_track count")
	mustContainOnce(t, cmdCount(k, "set_mute"), len(AnswerTrackNames), "set_mute count")
	// 学生既有轨零触碰：无任何以学生轨为目标的 mutation（结构断言：全部
	// set_mute 的 track_id 都属于四条新增轨）。
	added := map[string]bool{}
	for _, name := range receipt.TracksAdded {
		added[trackByName(t, k, name).id] = true
	}
	for _, c := range k.commands {
		if c.cmd != "set_mute" {
			continue
		}
		id, _ := c.all["track_id"].(string)
		if !added[id] {
			t.Fatalf("set_mute touched non-answer-track %q (existing content must be untouched)", id)
		}
	}
}

func TestRunAdapterPresetAnswerAreaReentrySkipsNotRenamed(t *testing.T) {
	k := newFakeKernel() // 空工程：首跑建四轨，重跑应只补静音
	adapter := NewRunPresetRunner(k.send)
	_, err := adapter.PresetAnswerArea(lessonrun.PresetTarget{ProjectUUID: "u"})
	fatalIfErr(t, err, "first A1")

	receipt, err := adapter.PresetAnswerArea(lessonrun.PresetTarget{ProjectUUID: "u"})
	fatalIfErr(t, err, "reentry A1")

	// 幂等重入：TracksSkipped 语义不得冒充 TracksRenamed（511 侧如实缺省）。
	if len(receipt.TracksAdded) != 0 {
		t.Fatalf("reentry must not report new tracks: %v", receipt.TracksAdded)
	}
	if len(receipt.TracksRenamed) != 0 {
		t.Fatalf("reentry skips must not masquerade as renamed: %v", receipt.TracksRenamed)
	}
	if !receipt.AllMuted {
		t.Fatal("reentry receipt must keep all_muted=true")
	}
	// add_track 总量仍=4（首跑建轨；重跑零新增）。
	mustContainOnce(t, cmdCount(k, "add_track"), len(AnswerTrackNames), "no new add_track on reentry")
}

func TestRunAdapterEnterStepPresetMapsMeterMuteClick(t *testing.T) {
	k := runAdapterLessonTracks()
	adapter := NewRunPresetRunner(k.send)

	receipt, err := adapter.EnterStepPreset(lessonrun.PresetTarget{ProjectUUID: "uuid-run"}, lessonrun.StepConfig{
		StepID: "s14_form_flat_line", AnswerTrack: "答题二",
		MeterNum: 4, MeterDen: 4, ClickEnabled: true,
	})
	fatalIfErr(t, err, "EnterStepPreset")

	if receipt.UnmutedTrack != "答题二" {
		t.Fatalf("unmuted_track: got %q, want 答题二", receipt.UnmutedTrack)
	}
	if strings.Join(receipt.MutedTracks, ",") != "答题一,答题三,鼓" {
		t.Fatalf("muted_tracks: got %v", receipt.MutedTracks)
	}
	if !receipt.MeterApplied || receipt.Meter != "4/4" {
		t.Fatalf("meter mapping: applied=%v meter=%q, want true/4-4", receipt.MeterApplied, receipt.Meter)
	}
	if !receipt.ClickEnabled {
		t.Fatal("click_enabled mapping lost")
	}

	// 内核面断言：答题二出声，其余三轨静音；拍号单值下发；节拍器开。
	for _, name := range AnswerTrackNames {
		track := trackByName(t, k, name)
		wantMute := name != "答题二"
		if track.mute != wantMute {
			t.Fatalf("track %q mute=%v, want %v", name, track.mute, wantMute)
		}
	}
	if k.meterNum != 4 || k.meterDen != 4 || k.meterTable != nil {
		t.Fatalf("kernel meter single-value state: %d/%d table=%v", k.meterNum, k.meterDen, k.meterTable)
	}
	if !k.click {
		t.Fatal("kernel click state should be enabled")
	}
	mustContainOnce(t, cmdCount(k, "set_time_signature"), 1, "set_time_signature count")
	mustContainOnce(t, cmdCount(k, "set_click"), 1, "set_click count")
}

func TestRunAdapterMeterTableMapsEntries(t *testing.T) {
	k := runAdapterLessonTracks()
	adapter := NewRunPresetRunner(k.send)

	receipt, err := adapter.EnterStepPreset(lessonrun.PresetTarget{ProjectUUID: "uuid-run"}, lessonrun.StepConfig{
		StepID: "s_spec", AnswerTrack: "答题一",
		MeterTable: []lessonrun.MeterTableEntry{
			{Bar: 1, Num: 2, Den: 4},
			{Bar: 5, Num: 3, Den: 4},
		},
		ClickEnabled: false, // P3 门：false 也显式下发
	})
	fatalIfErr(t, err, "EnterStepPreset meter table")

	if !receipt.MeterApplied || receipt.Meter != "table:2 entries" {
		t.Fatalf("table meter mapping: applied=%v meter=%q", receipt.MeterApplied, receipt.Meter)
	}
	if k.meterNum != 0 || k.meterDen != 0 {
		t.Fatalf("table replace must clear single-value form: %d/%d", k.meterNum, k.meterDen)
	}
	if len(k.meterTable) != 2 {
		t.Fatalf("kernel meter table rows: %d, want 2", len(k.meterTable))
	}
	wantBars := map[int][2]int{1: {2, 4}, 5: {3, 4}}
	for _, row := range k.meterTable {
		bar := intOf(row["start_bar"])
		want, ok := wantBars[bar]
		if !ok {
			t.Fatalf("unexpected table row start_bar=%d (want keys 1,5)", bar)
		}
		if intOf(row["numerator"]) != want[0] || intOf(row["denominator"]) != want[1] {
			t.Fatalf("table row %d: got %v/%v, want %d/%d", bar, row["numerator"], row["denominator"], want[0], want[1])
		}
	}
	mustContainOnce(t, cmdCount(k, "set_time_signature_table"), 1, "set_time_signature_table count")
	if k.click {
		t.Fatal("click_enabled=false must be sent explicitly (P3 门)")
	}
}

// 522 LOOPTEMPO-1：换算正反例（96bpm 16 拍=10s）+ 速度不可得拒配披露。
func TestRunAdapterLoopSecondsConversionPositive(t *testing.T) {
	// 换算式直测：96bpm × 16 拍 = 16×60/96 = 10s（正例）。
	loop, err := LoopSeconds(0, 16, 96)
	fatalIfErr(t, err, "LoopSeconds 96bpm/16beats")
	if loop.StartSeconds != 0 || loop.EndSeconds != 10 {
		t.Fatalf("96bpm 16 beats must be exactly [0,10]s, got %+v", loop)
	}
	// 反例：bpm<=0 拒算；区间逆序拒算。
	if _, err := LoopSeconds(0, 16, 0); err == nil {
		t.Fatal("bpm=0 must be rejected")
	}
	if _, err := LoopSeconds(0, 16, -5); err == nil {
		t.Fatal("negative bpm must be rejected")
	}
	if _, err := LoopSeconds(4, 4, 96); err == nil {
		t.Fatal("zero-length loop must be rejected")
	}
	if _, err := LoopSeconds(8, 4, 96); err == nil {
		t.Fatal("reversed loop must be rejected")
	}
	// 第二正例：120bpm × 8 拍 = 4s（非平凡分数路径 60/120）。
	loop, err = LoopSeconds(0, 8, 120)
	fatalIfErr(t, err, "LoopSeconds 120bpm/8beats")
	if loop.EndSeconds != 4 {
		t.Fatalf("120bpm 8 beats must be 4s, got %+v", loop)
	}
	// 适配层端到端：引擎解析后的速度随 StepConfig.TempoBPM 下发 → 内核收秒。
	k := runAdapterLessonTracks()
	adapter := NewRunPresetRunner(k.send)
	receipt, err := adapter.EnterStepPreset(lessonrun.PresetTarget{ProjectUUID: "uuid-run"}, lessonrun.StepConfig{
		StepID: "s13_form_free_curve", AnswerTrack: "答题一",
		LoopStart: 0, LoopEnd: 16, TempoBPM: 96, // 引擎已解析的有效速度
	})
	fatalIfErr(t, err, "EnterStepPreset loop conversion")
	if receipt.LoopApplied != true || receipt.LoopRegion[0] != 0 || receipt.LoopRegion[1] != 10 {
		t.Fatalf("loop receipt must be converted seconds [0,10], got %+v", receipt)
	}
	// 内核只收 transport_set_loop 的秒参数（不出现拍形态）。
	mustContainOnce(t, cmdCount(k, "transport_set_loop"), 1, "transport_set_loop count")
	for _, c := range k.commands {
		if c.cmd != "transport_set_loop" {
			continue
		}
		start, _ := c.all["start_seconds"].(float64)
		end, _ := c.all["end_seconds"].(float64)
		if start != 0 || end != 10 {
			t.Fatalf("kernel must receive seconds [0,10], got [%v,%v]", start, end)
		}
	}
}

// 522 目标 2：速度不可得（TempoBPM<=0）→ 维持拒配+披露原因，零命令下发。
func TestRunAdapterLoopBeatsFailClosed(t *testing.T) {
	k := runAdapterLessonTracks()
	adapter := NewRunPresetRunner(k.send)

	receipt, err := adapter.EnterStepPreset(lessonrun.PresetTarget{ProjectUUID: "uuid-run"}, lessonrun.StepConfig{
		StepID: "s13_form_free_curve", AnswerTrack: "答题一",
		LoopStart: 0, LoopEnd: 8, // 拍计；无速度=引擎侧应已拒配，此处防御回归
	})
	if err == nil {
		t.Fatal("loop without tempo must be rejected (fail-closed)")
	}
	if !strings.Contains(err.Error(), "fail-closed 拒配") {
		t.Fatalf("error must disclose the refusal reason, got: %v", err)
	}
	if len(k.commands) != 0 {
		t.Fatalf("fail-closed violated: %d commands reached the kernel before rejection", len(k.commands))
	}
	if receipt.UnmutedTrack != "" || len(receipt.MutedTracks) != 0 {
		t.Fatalf("rejected run must return zero receipt, got %+v", receipt)
	}
}
