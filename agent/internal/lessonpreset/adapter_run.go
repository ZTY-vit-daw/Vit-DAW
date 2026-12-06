package lessonpreset

// 516 LESSON-WIRING-1 薄适配层：把本包内核脚本执行器（preset.go 的
// PresetRunner 实现）适配成 511 LESSONRUN-1 契约 §4.3 的
// lessonrun.PresetRunner 消费缝，供 chat/server.go 装配段注入
// lessonrun.Engine（commit b0708fca 注记的接线点）。
//
// 两包类型面各自冻结（511/514 已合入），本层只做类型搬运与回执投影，
// 双方既有语义、类型与测试零改动（卡 516 边界）：
//   - PresetTarget：lessonrun 侧带 ProjectPath+ProjectUUID；本包只消费
//     ProjectUUID（回执留痕；工程身份核验属引擎层，契约 §5）。ProjectPath
//     不进内核命令面（命令经 server 注入的发送缝打到活跃工程）。
//   - StepConfig → StepAudioConfig：只搬运预置缝的绝对设定值字段
//     （AnswerTrack/拍号单值或表/循环/节拍器）；判定域字段（Form/
//     JudgeWindow/ReferenceKey 等）不属于 §4.3 预置缝，不搬运。
//   - PresetReceipt → lessonrun.PresetReceipt（511 侧 A1/A2 断言载体），
//     映射规则见 runReceiptOf。
//
// 已知单位差异（522 LOOPTEMPO-1 已收口）：lessonrun.StepConfig 的
// LoopStart/LoopEnd 以拍计（工程时间轴），本包 LoopRegion 是绝对秒
// （transport_set_loop 参数面）。速度来源由引擎在进题时解析并以
// StepConfig.TempoBPM 下发（>0 恒为已解析的有效速度：显式 bpm=step_config
// 覆盖，或工程 music_context.tempo_bpm 运行时读数=project_runtime 默认
// 口径——两者皆不可得时引擎先行拒配，适配层收到的 loop 步恒带有效速度）。
// 拍→秒折算在本层完成（LoopSeconds，带换算式显式注释；折算依据仍不进
// 预置脚本——包文档纪律）：秒=拍×60/每分钟拍数。适配层对 TempoBPM<=0 的
// loop 步仍保持 fail-closed 拒配（防御引擎侧回归，绝不把拍当秒下发）。

import (
	"fmt"

	"vit-daw-agent/internal/lessonrun"
)

// RunPresetRunner 是 lessonrun.PresetRunner（511 消费缝）的实现：内部委托
// 本包 PresetRunner 真实现。send 另存一份供 FIX-PRACTICE2-SEED-1 的
// lessonrun.AnswerSeeder 扩展（SeedAnswerClip）复用同一条内核发送缝。
type RunPresetRunner struct {
	inner PresetRunner
	send  SendFunc
}

// 编译期断言：适配器满足 511 契约 §4.3 消费缝。
var _ lessonrun.PresetRunner = (*RunPresetRunner)(nil)

// 编译期断言：适配器同时实现答题轨自动预置缝（FIX-PRACTICE2-SEED-1）。
var _ lessonrun.AnswerSeeder = (*RunPresetRunner)(nil)

// NewRunPresetRunner 以内核发送缝构造 511 缝适配器（send 语义同 SendFunc，
// 生产=chat server 的 kernel SendCommand 包装）。
func NewRunPresetRunner(send SendFunc) *RunPresetRunner {
	return &RunPresetRunner{inner: NewPresetRunner(send), send: send}
}

// PresetAnswerArea 实现 A1（四轨闭集建轨两步命名+全静音，幂等；见 inner）。
func (r *RunPresetRunner) PresetAnswerArea(t lessonrun.PresetTarget) (lessonrun.PresetReceipt, error) {
	receipt, err := r.inner.PresetAnswerArea(PresetTarget{ProjectUUID: t.ProjectUUID})
	if err != nil {
		return lessonrun.PresetReceipt{}, err
	}
	return runReceiptOf(receipt), nil
}

// EnterStepPreset 实现 A2（mute 切换+拍号单值/表+循环+节拍器，绝对设定值
// 全量重发；见 inner）。loop 步的拍区间经 LoopSeconds 折算成秒后下发
// （522 LOOPTEMPO-1；速度=引擎已解析的 StepConfig.TempoBPM，见包注释）。
func (r *RunPresetRunner) EnterStepPreset(t lessonrun.PresetTarget, cfg lessonrun.StepConfig) (lessonrun.PresetReceipt, error) {
	audio, err := stepAudioConfigOf(cfg)
	if err != nil {
		return lessonrun.PresetReceipt{}, err
	}
	receipt, err := r.inner.EnterStepPreset(PresetTarget{ProjectUUID: t.ProjectUUID}, audio)
	if err != nil {
		return lessonrun.PresetReceipt{}, err
	}
	return runReceiptOf(receipt), nil
}

// LoopSeconds 把拍计循环区间折算成秒（522 LOOPTEMPO-1；transport_set_loop
// 参数面是秒）。换算式（显式注释，包文档纪律：折算依据不进预置脚本）：
//
//	seconds = beats × 60 / bpm
//	（每拍 = 1/bpm 分钟 = 60/bpm 秒；96bpm × 16 拍 = 16×60/96 = 10s。）
//
// 校验 fail-closed：bpm<=0（无有效速度——引擎侧应已拒配，此处防御回归）、
// 区间逆序或零长、起点为负 → 拒绝且零命令下发（调用方据错误回执披露，
// 绝不把拍当秒下发）。
func LoopSeconds(startBeats, endBeats, bpm float64) (LoopRegion, error) {
	if bpm <= 0 {
		return LoopRegion{}, fmt.Errorf(
			"lessonpreset: loop beats→seconds needs a positive tempo (got %v); "+
				"fail-closed 拒配（不折算、不猜测、零命令下发）", bpm)
	}
	if startBeats < 0 || endBeats <= startBeats {
		return LoopRegion{}, fmt.Errorf(
			"lessonpreset: loop beats region requires 0 <= start < end (got [%v, %v])", startBeats, endBeats)
	}
	return LoopRegion{
		StartSeconds: startBeats * 60 / bpm,
		EndSeconds:   endBeats * 60 / bpm,
	}, nil
}

// stepAudioConfigOf 投影 StepConfig 的音频面；loop 步在此折算（速度由引擎
// 解析后随 StepConfig.TempoBPM 下发，>0 恒为有效速度）。折算失败=零命令
// 下发，内核零触碰（校验先于 get_project_state）。
func stepAudioConfigOf(cfg lessonrun.StepConfig) (StepAudioConfig, error) {
	audio := StepAudioConfig{
		AnswerTrack:  cfg.AnswerTrack,
		ClickEnabled: cfg.ClickEnabled,
		Meter: MeterSpec{
			Numerator:   cfg.MeterNum,
			Denominator: cfg.MeterDen,
		},
	}
	if cfg.LoopStart != 0 || cfg.LoopEnd != 0 {
		loop, err := LoopSeconds(cfg.LoopStart, cfg.LoopEnd, cfg.TempoBPM)
		if err != nil {
			return StepAudioConfig{}, fmt.Errorf("lessonpreset: step %q loop: %w", cfg.StepID, err)
		}
		audio.Loop = &loop
	}
	for _, e := range cfg.MeterTable {
		audio.Meter.Table = append(audio.Meter.Table, MeterTableEntry{
			StartBar:    e.Bar,
			Numerator:   e.Num,
			Denominator: e.Den,
		})
	}
	return audio, nil
}

// runReceiptOf 投影本包回执为 lessonrun.PresetReceipt（511 断言载体）：
//   - TracksAdded：本次实际建轨（add_track+rename_track 两步命名，故同时是
//     TracksRenamed）；TracksSkipped（幂等重入只补静音的已对名轨）=同名轨，
//     FIX-LESSON-RESUME-A1-1 起 511 回执新增同名字段（恢复路径回执披露补建/跳过）。
//   - Meter：single→"N/D"（511 fake 断言同形）；table→"table:<n> entries"
//     （表形态不折成单值字符串谎报）；none/缺→MeterApplied=false。
//   - LoopRegion：inner 只在成功下发后填（nil=该步未设循环）→ LoopApplied。
func runReceiptOf(receipt PresetReceipt) lessonrun.PresetReceipt {
	out := lessonrun.PresetReceipt{
		TracksAdded:              append([]string(nil), receipt.TracksAdded...),
		TracksRenamed:            append([]string(nil), receipt.TracksAdded...),
		TracksSkipped:            append([]string(nil), receipt.TracksSkipped...),
		AllMuted:                 receipt.AllMuted,
		UnmutedTrack:             receipt.UnmutedTrack,
		MutedTracks:              append([]string(nil), receipt.MutedTracks...),
		ClickEnabled:             receipt.ClickEnabled,
		ExistingContentUntouched: receipt.ExistingContentUntouched,
	}
	switch {
	case receipt.Meter != nil && receipt.Meter.Mode == "single":
		out.MeterApplied = true
		out.Meter = fmt.Sprintf("%d/%d", receipt.Meter.Numerator, receipt.Meter.Denominator)
	case receipt.Meter != nil && receipt.Meter.Mode == "table":
		out.MeterApplied = true
		out.Meter = fmt.Sprintf("table:%d entries", len(receipt.Meter.Entries))
	}
	if receipt.LoopRegion != nil {
		out.LoopApplied = true
		out.LoopRegion = [2]float64{receipt.LoopRegion.StartSeconds, receipt.LoopRegion.EndSeconds}
	}
	return out
}
