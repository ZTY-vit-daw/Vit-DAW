package lessonrender

// VERSIONB-ARRANGE-1：版本 B 真编配配方（纯函数、确定性、零随机）。
//
// 同一段学生音符（答题三 16 拍窗口）在版本 B 展开为三轨：
//   - melody：学生音符原样（渲染源 SMF 复用 req.SourceMIDFileName）。
//   - bass：每小节取该小节首音（start 最小；同 start 取低音高——sortedNotes
//     稳定序），低八度；起点=小节起点，时值=小节长（卡片规则逐字）。
//   - harmony：每 min(小节长, 2) 拍一个窗口（4/4 → 每两拍换，2/4、3/4 →
//     每小节换），取窗口首音构大三和弦——根=首音低八度、三度=根+4、五度=
//     根+7，三音同起同止，起点=窗口起点，时值=窗口长（卡片「根/三/五」）。
//
// 三和弦质量是显式配方常数：学生音符只提供根音，调式归内容/判定面，渲染器
// 不猜（一致性优先）；用户裁定 B 要有可听出的编配差异，低音+和声垫即差异面。
// 越界音（根 < 0 或五度 > 127）跳过并计数披露——buildSMF 对越界同样
// fail-closed，不静默产半套。
//
// 不用鼓：本机无鼓音源（卡片明示）。

import (
	"fmt"
	"math"

	"vit-daw-agent/internal/lessonrun"
)

// B 编配三轨的内核轨名（render_report、清理、台账亲证共用同一真源）。
const (
	versionBMelodyTrackName  = "成曲渲染·版本B"
	versionBBassTrackName    = "成曲渲染·版本B·低音"
	versionBHarmonyTrackName = "成曲渲染·版本B·和声"
	versionBBassMIDIName     = "render_bass.mid"
	versionBHarmonyMIDIName  = "render_harmony.mid"
)

// 编配角色（披露面与断言面共用的稳定字符串）。
const (
	arrangeRoleMelody  = "melody"
	arrangeRoleBass    = "bass"
	arrangeRoleHarmony = "harmony"
)

// 和声窗口上限：每两拍换一次（4/4 时半小节；小节短于两拍则每小节）。
const versionBHarmonyStepCap = 2.0

// arrangeLayer 是 B 版一条渲染轨的配方（角色 + 轨名 + SMF 名 + 音符）。
type arrangeLayer struct {
	Role     string
	Name     string
	MIDIName string
	Notes    []lessonrun.SnapNote
}

// versionBArrangement 是一次 B 编配的完整确定性产物（渲染器只消费，不改写）。
type versionBArrangement struct {
	Layers           []arrangeLayer
	BarBeats         float64
	HarmonyStepBeats float64
	SkippedBass      int
	SkippedHarmony   int
}

// meterBarBeats 把拍号换成小节拍数（4/4=4、2/4=2、6/8=3）；非法拍号返回 0
// （调用侧 fail-closed，不猜默认拍号）。
func meterBarBeats(num, den int) float64 {
	if num <= 0 || den <= 0 {
		return 0
	}
	return float64(num) * 4 / float64(den)
}

// buildVersionBArrangement 生成 B 版三轨配方。错误=配置前提不成立（非法拍号/
// 无可派生低音）——在任何内核 mutation 之前返回，渲染器据此如实报错。
func buildVersionBArrangement(req lessonrun.RenderPairRequest) (versionBArrangement, error) {
	barBeats := meterBarBeats(req.MeterNum, req.MeterDen)
	if barBeats <= 0 {
		return versionBArrangement{}, fmt.Errorf("invalid meter %d/%d", req.MeterNum, req.MeterDen)
	}
	if len(req.Notes) == 0 {
		return versionBArrangement{}, fmt.Errorf("no student notes to arrange")
	}
	notes := sortedNotes(req.Notes)
	step := barBeats
	if step > versionBHarmonyStepCap {
		step = versionBHarmonyStepCap
	}
	bass, skippedBass := arrangeBassNotes(notes, barBeats)
	if len(bass) == 0 {
		return versionBArrangement{}, fmt.Errorf("no bass note derivable (all roots out of MIDI range)")
	}
	harmony, skippedHarmony := arrangeHarmonyNotes(notes, step)
	if len(harmony) == 0 {
		return versionBArrangement{}, fmt.Errorf("no harmony chord derivable (all roots out of MIDI range)")
	}
	return versionBArrangement{
		Layers: []arrangeLayer{
			{Role: arrangeRoleMelody, Name: versionBMelodyTrackName, MIDIName: req.SourceMIDFileName, Notes: sortedNotes(req.Notes)},
			{Role: arrangeRoleBass, Name: versionBBassTrackName, MIDIName: versionBBassMIDIName, Notes: bass},
			{Role: arrangeRoleHarmony, Name: versionBHarmonyTrackName, MIDIName: versionBHarmonyMIDIName, Notes: harmony},
		},
		BarBeats:         barBeats,
		HarmonyStepBeats: step,
		SkippedBass:      skippedBass,
		SkippedHarmony:   skippedHarmony,
	}, nil
}

// arrangeBassNotes：每小节首音低八度，起点=小节起点，时值=小节长。
// notes 须已按 (start,pitch) 排序（sortedNotes 契约）。
func arrangeBassNotes(notes []lessonrun.SnapNote, barBeats float64) ([]lessonrun.SnapNote, int) {
	out := make([]lessonrun.SnapNote, 0, len(notes))
	skipped := 0
	lastBar := -1
	for _, n := range notes {
		bar := int(math.Floor(n.Start/barBeats + 1e-9))
		if bar == lastBar {
			continue
		}
		lastBar = bar
		pitch := n.Pitch - 12
		if pitch < 0 || pitch > 127 {
			skipped++
			continue
		}
		out = append(out, lessonrun.SnapNote{Start: float64(bar) * barBeats, Duration: barBeats, Pitch: pitch})
	}
	return out, skipped
}

// arrangeHarmonyNotes：每 step 拍窗口取首音构大三和弦（根/三/五），三音各低
// 八度基准（根=首音-12，三=根+4，五=根+7），同起同止，时值=窗口长。
// 窗口内后续音符不另起和弦（一个窗口一个和弦=「每两拍或每小节换一次」）。
func arrangeHarmonyNotes(notes []lessonrun.SnapNote, step float64) ([]lessonrun.SnapNote, int) {
	out := make([]lessonrun.SnapNote, 0, len(notes)*3)
	skipped := 0
	lastWindow := -1
	for _, n := range notes {
		window := int(math.Floor(n.Start/step + 1e-9))
		if window == lastWindow {
			continue
		}
		lastWindow = window
		root := n.Pitch - 12
		third, fifth := root+4, root+7
		if root < 0 || fifth > 127 {
			skipped++
			continue
		}
		start := float64(window) * step
		for _, pitch := range []int{root, third, fifth} {
			out = append(out, lessonrun.SnapNote{Start: start, Duration: step, Pitch: pitch})
		}
	}
	return out, skipped
}

// reportFacts 是 render_report 的编配披露面（规则逐条 + 越界计数 + 三轨音符数）。
func (a versionBArrangement) reportFacts() map[string]any {
	layers := make([]any, 0, len(a.Layers))
	for _, layer := range a.Layers {
		layers = append(layers, map[string]any{
			"role": layer.Role, "track_name": layer.Name,
			"midi": layer.MIDIName, "note_count": len(layer.Notes),
		})
	}
	return map[string]any{
		"bar_beats":                    a.BarBeats,
		"harmony_step_beats":           a.HarmonyStepBeats,
		"bass_rule":                    "每小节首音低八度；起点=小节起点，时值=小节长",
		"harmony_rule":                 "每 min(小节长,2) 拍窗口取首音构大三和弦（根/三/五各低八度）",
		"skipped_bass_out_of_range":    a.SkippedBass,
		"skipped_harmony_out_of_range": a.SkippedHarmony,
		"layers":                       layers,
	}
}
