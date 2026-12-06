package legamedesign

// 609-B LEGAME-FORMAT-V2-1（格式修订 v2：教学乐局分区）测试——行为面（YAML→E/W/I）。
//
// 口径（609-B 卡 + 2026-12-03-legame-format-v2-draft.md + 用户 12-03 晚续裁）：
//   - 纯加法（同一 schema_version）：题库区 bank.sources[]、谱例面 show[]、弱起
//     materials[].pickup_beats、节点加锁 locks 闭集 {instrument, fx, question,
//     metronome, tempo}（用户 12-03 晚：加节拍器、速度；metronome/tempo 不做无作用面
//     检查、不与 timing/set_timing 矛盾）、乐器 params + 随包插件路径引用、
//     set_timing 命令组（取值来源=节点 timing 声明；表命令仅登记 W-CHK）；
//   - 新规则号：E-SHOW / W-LOCK / W-TIMING；asks.ref 增 <题源 id>#<题 id> 形态；
//   - 旧文档回归：v1 示例的 audition.switchable 出 I-NOTE（v2 起缺省可切换），
//     其余诊断不变（13 份仓库文档逐条对比见 coord/runs/609-B-LEGAME-FORMAT-V2-1/）。
//
// `10 纪律：测试只读 testdata 夹具；需要写盘的用例写 t.TempDir()。

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// ---- 示例夹具：testdata/format-v2/ ----

func readFormatV2Fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "format-v2", name))
	if err != nil {
		t.Fatalf("读取 v2 格式示例 %s 失败: %v", name, err)
	}
	// 仓库 core.autocrlf=true：干净检出为 CRLF；归一为 LF 供文本变异锚点使用。
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

// ---- 增量最小夹具（v2 全词汇基线，便于定向变异）----

const (
	yamlV2Materials = `materials:
  - id: m-midi
    kind: midi
    file: assets/midi/m.mid
    purpose: 试听
    source: 教学示例
    pickup_beats: 1
  - {id: m-sym, kind: symbolic_reference, file: assets/symbolic/s.json, purpose: 谱例, source: 教学示例}
  - {id: m-audio, kind: audio, file: assets/audio/a.wav, purpose: 原曲, source: 教材配套}
`
	yamlV2Bank = `bank:
  sources:
    - {id: qb, kind: question_bank, file: lessonbank/bank.yaml}
`
	yamlV2Instruments = `instruments:
  - id: inst-path
    plugin: plugins/juicysf/JuicySF.vst3
    display_name: 钢琴
    params: {soundfont: assets/soundfonts/gs.sf2, bank: 0, preset: 0}
  - {id: inst-token, plugin: "VST3-Surge XT-1e1bcfb-190e4fbd", display_name: 中性键盘}
`
	yamlV2Chains = `fx_chains:
  - id: chain-a
    display_name: 直通链
    slots: []
`
	yamlV2Workspace = `workspace:
  timing: {time_signature: 4/4, tempo_bpm: 90}
  tracks:
    - {id: t-ref, name: 参考轨, role: reference, instrument: inst-path, fx_chain: chain-a}
`
	yamlV2Ops = `runtime_operations:
  - {id: op-meter, kind: set_timing, node: s1, commands: [set_time_signature, set_tempo]}
  - {id: op-asm, kind: assemble_track, track: t-ref, commands: [add_track]}
`
	yamlV2Nodes = `flow:
  progression: ordered
  nodes:
    - id: s1
      title: 拍号与谱例
      task: 听并看谱例
      lead: human
      timing: {time_signature: 2/4, tempo_bpm: 84}
      show:
        - {material: m-midi, bars: [1, 4]}
      audition:
        source_kind: material_midi
        material: m-midi
        instrument: inst-token
        chain: chain-a
      locks: [instrument, fx, question]
      asks:
        - {id: q1, ref: "qb#q-main"}
`
	yamlV2Head = `schema_version: vit.legame_design.v0
id: v2-demo
title: v2 增量演示
`
	// yamlV2 是 v2 全词汇最小正例基线（0 E / 0 W / 4 I：三段缺省注入提示 + runtime 计数）。
	yamlV2 = yamlV2Head + yamlV2Bank + yamlV2Materials + yamlV2Instruments + yamlV2Chains + yamlV2Workspace + yamlV2Ops + yamlV2Nodes
)

// ============================================================================
// 全量正例：testdata/format-v2/design-v2-full.yaml（0 E；W/I 清单精确断言）
// ============================================================================

func TestFormatV2FullExample(t *testing.T) {
	d, r := Parse(readFormatV2Fixture(t, "design-v2-full.yaml"))
	if d == nil || r.HasErrors() {
		t.Fatalf("v2 全量正例须 0 E（report:\n%s）", r.String())
	}
	// W 清单精确：唯一 W = set_time_signature_table 的 W-CHK 降级。
	if got := len(r.Warnings()); got != 1 {
		t.Fatalf("v2 正例 W 须恰 1 条（set_time_signature_table 降级），got %d:\n%s", got, r.String())
	}
	assertDiag(t, r, SeverityWarning, RuleCheckWarn, "runtime_operations[1].commands")
	// I 清单精确：三段缺省注入 + runtime_operations 计数 + s19 switchable 备注。
	if got := len(r.Infos()); got != 5 {
		t.Fatalf("v2 正例 I 须恰 5 条，got %d:\n%s", got, r.String())
	}
	for _, path := range []string{
		"evidence_recording", "submission", "completion", "runtime_operations",
		"flow.nodes[1].audition.switchable",
	} {
		assertDiag(t, r, SeverityInfo, RuleNote, path)
	}
	// 结构化断言：v2 新词汇确实进入 Design 结构（609-D 编译桥接消费面）。
	if d.Bank == nil || len(d.Bank.Sources) != 3 {
		t.Fatalf("bank.sources 解析不符: %+v", d.Bank)
	}
	if d.Bank.Sources[0].ID != "unit2-questions" || d.Bank.Sources[1].Kind != "readings" || d.Bank.Sources[2].File == "" {
		t.Fatalf("bank.sources 条目解析不符: %+v", d.Bank.Sources)
	}
	if d.Materials[0].PickupBeats == nil || *d.Materials[0].PickupBeats != 1 {
		t.Fatalf("materials[0].pickup_beats 解析不符: %+v", d.Materials[0])
	}
	inst := d.Instruments[0]
	if len(inst.Params) != 3 {
		t.Fatalf("instruments[0].params 解析不符: %+v", inst.Params)
	}
	if node := d.Instruments[0]; node.Plugin != "plugins/juicysf/JuicySF.vst3" {
		t.Fatalf("路径形态 plugin 解析不符: %q", node.Plugin)
	}
	s18 := d.Flow.Nodes[0]
	if s18.Timing == nil || s18.Timing.TimeSignature == nil || *s18.Timing.TimeSignature != "2/4" || s18.Timing.TempoBPM == nil || *s18.Timing.TempoBPM != 84 {
		t.Fatalf("flow.nodes[0].timing 解析不符: %+v", s18.Timing)
	}
	if len(s18.Show) != 1 || s18.Show[0].Material != "dongfang-midi" || len(s18.Show[0].Bars) != 2 || s18.Show[0].Bars[0] != 1 || s18.Show[0].Bars[1] != 4 {
		t.Fatalf("flow.nodes[0].show 解析不符: %+v", s18.Show)
	}
	if len(s18.Locks) != 3 || s18.Locks[2] != "question" {
		t.Fatalf("flow.nodes[0].locks 解析不符: %+v", s18.Locks)
	}
	if len(s18.Asks) != 1 || s18.Asks[0].Ref == nil || *s18.Asks[0].Ref != "unit2-questions#s18-main-contour" {
		t.Fatalf("asks.ref 题库区引用解析不符: %+v", s18.Asks)
	}
	s19 := d.Flow.Nodes[1]
	if len(s19.Locks) != 2 || s19.Locks[0] != "metronome" || s19.Locks[1] != "tempo" {
		t.Fatalf("flow.nodes[1].locks（metronome/tempo 续裁）解析不符: %+v", s19.Locks)
	}
	if len(s19.Show) != 2 || s19.Show[1].Material != "contour-ref" || len(s19.Show[1].Bars) != 0 {
		t.Fatalf("flow.nodes[1].show（两条并排，第二条无 bars）解析不符: %+v", s19.Show)
	}
	if len(d.RuntimeOperations) != 3 || d.RuntimeOperations[0].Kind != "set_timing" || d.RuntimeOperations[0].Node == nil || *d.RuntimeOperations[0].Node != "s18" {
		t.Fatalf("set_timing 操作解析不符: %+v", d.RuntimeOperations)
	}
	// metronome/tempo 锁与 timing/set_timing 并存不矛盾（用户 12-03 晚续裁）。
	for _, dg := range r.Diagnostics() {
		if dg.Severity == SeverityError && strings.Contains(dg.Path, "locks") {
			t.Fatalf("metronome/tempo 锁不应产生 E: %s", dg.String())
		}
	}
}

// TestFormatV2AssetFiles：全量正例的包内资产存在性（含 bank/路径 plugin/params 文件值）。
func TestFormatV2AssetFiles(t *testing.T) {
	dir := "testdata/format-v2"
	d, r := Parse(readFormatV2Fixture(t, "design-v2-full.yaml"))
	if d == nil || r.HasErrors() {
		t.Fatalf("v2 正例须先 0 E:\n%s", r.String())
	}
	if ar := ValidateAssetFiles(d, dir); ar.HasErrors() {
		t.Fatalf("v2 正例资产存在性须 0 E:\n%s", ar.String())
	}
}

// ============================================================================
// 题库区 bank.sources[] / asks.ref '#' 形态
// ============================================================================

func TestFormatV2Bank(t *testing.T) {
	t.Run("valid-baseline", func(t *testing.T) {
		parseOK(t, yamlV2)
	})
	t.Run("sources-empty", func(t *testing.T) {
		src := mutate(t, yamlV2, "    - {id: qb, kind: question_bank, file: lessonbank/bank.yaml}\n", "")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "bank.sources")
	})
	t.Run("kind-closed-set", func(t *testing.T) {
		src := mutate(t, yamlV2, "kind: question_bank", "kind: exam")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "bank.sources[0].kind")
	})
	t.Run("id-duplicate", func(t *testing.T) {
		src := mutate(t, yamlV2, "    - {id: qb, kind: question_bank, file: lessonbank/bank.yaml}\n",
			"    - {id: qb, kind: question_bank, file: lessonbank/bank.yaml}\n    - {id: qb, kind: readings, file: lessonbank/r.yaml}\n")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRef, "bank.sources[1].id")
	})
	t.Run("id-empty", func(t *testing.T) {
		src := mutate(t, yamlV2, "{id: qb,", "{id: \"\",")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "bank.sources[0].id")
	})
	t.Run("file-empty", func(t *testing.T) {
		src := mutate(t, yamlV2, "file: lessonbank/bank.yaml}", "file: \"\"}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "bank.sources[0].file")
	})
	t.Run("file-absolute", func(t *testing.T) {
		src := mutate(t, yamlV2, "file: lessonbank/bank.yaml}", "file: \"C:/bank.yaml\"}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleMat, "bank.sources[0].file")
	})
	t.Run("file-parent-escape", func(t *testing.T) {
		src := mutate(t, yamlV2, "file: lessonbank/bank.yaml}", "file: ../bank.yaml}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleMat, "bank.sources[0].file")
	})
}

func TestFormatV2AskRefBankForm(t *testing.T) {
	t.Run("bank-form-valid", func(t *testing.T) {
		parseOK(t, yamlV2) // ref: "qb#q-main" 且 qb ∈ bank.sources[].id
	})
	t.Run("unknown-prefix", func(t *testing.T) {
		src := mutate(t, yamlV2, `ref: "qb#q-main"`, `ref: "nope#q-main"`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRef, "flow.nodes[0].asks[0].ref")
	})
	t.Run("two-hashes", func(t *testing.T) {
		src := mutate(t, yamlV2, `ref: "qb#q-main"`, `ref: "qb#a#b"`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRef, "flow.nodes[0].asks[0].ref")
	})
	t.Run("empty-prefix", func(t *testing.T) {
		src := mutate(t, yamlV2, `ref: "qb#q-main"`, `ref: "#q-main"`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRef, "flow.nodes[0].asks[0].ref")
	})
	t.Run("empty-suffix", func(t *testing.T) {
		src := mutate(t, yamlV2, `ref: "qb#q-main"`, `ref: "qb#"`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRef, "flow.nodes[0].asks[0].ref")
	})
	t.Run("legacy-token-still-valid", func(t *testing.T) {
		src := mutate(t, yamlV2, `ref: "qb#q-main"`, `ref: "legacy-token"`)
		parseOK(t, src) // 不含 '#'：维持 v1 非空 token 口径（装配期解析）
	})
}

// ============================================================================
// 谱例面 show[]（E-SHOW）与弱起 pickup_beats
// ============================================================================

func TestFormatV2Show(t *testing.T) {
	t.Run("valid-with-and-without-bars", func(t *testing.T) {
		src := mutate(t, yamlV2, "        - {material: m-midi, bars: [1, 4]}\n",
			"        - {material: m-midi, bars: [1, 4]}\n        - {material: m-sym}\n")
		parseOK(t, src)
	})
	t.Run("material-missing", func(t *testing.T) {
		src := mutate(t, yamlV2, "- {material: m-midi, bars: [1, 4]}", "- {bars: [1, 4]}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "flow.nodes[0].show[0].material")
	})
	t.Run("material-dangling", func(t *testing.T) {
		src := mutate(t, yamlV2, "material: m-midi, bars: [1, 4]}", "material: m-nope, bars: [1, 4]}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRef, "flow.nodes[0].show[0].material")
	})
	t.Run("material-kind-outside", func(t *testing.T) {
		src := mutate(t, yamlV2, "material: m-midi, bars: [1, 4]}", "material: m-audio, bars: [1, 4]}")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleShow, "flow.nodes[0].show[0].material")
		if !strings.Contains(d.Message, "midi|symbolic_reference") {
			t.Fatalf("E-SHOW 须说明闭集，got: %s", d.Message)
		}
	})
	t.Run("bars-zero-start", func(t *testing.T) {
		src := mutate(t, yamlV2, "bars: [1, 4]}", "bars: [0, 4]}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleShow, "flow.nodes[0].show[0].bars")
	})
	t.Run("bars-end-before-start", func(t *testing.T) {
		src := mutate(t, yamlV2, "bars: [1, 4]}", "bars: [4, 2]}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleShow, "flow.nodes[0].show[0].bars")
	})
	t.Run("bars-three-elements", func(t *testing.T) {
		src := mutate(t, yamlV2, "bars: [1, 4]}", "bars: [1, 4, 8]}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleShow, "flow.nodes[0].show[0].bars")
	})
}

func TestFormatV2PickupBeats(t *testing.T) {
	t.Run("midi-declares-ok", func(t *testing.T) {
		parseOK(t, yamlV2) // pickup_beats: 1 on m-midi
	})
	t.Run("midi-or-audio-declares-ok", func(t *testing.T) {
		src := mutate(t, yamlV2, "kind: audio, file: assets/audio/a.wav", "kind: midi_or_audio, file: assets/audio/a.wav")
		src = mutate(t, src, "purpose: 原曲, source: 教材配套}", "purpose: 原曲, source: 教材配套, pickup_beats: 2}")
		parseOK(t, src)
	})
	t.Run("audio-declares-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "purpose: 原曲, source: 教材配套}", "purpose: 原曲, source: 教材配套, pickup_beats: 1}")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "materials[2].pickup_beats")
		if !strings.Contains(d.Message, "midi|midi_or_audio") {
			t.Fatalf("E-REQ 须说明可声明闭集，got: %s", d.Message)
		}
	})
	t.Run("negative-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "    pickup_beats: 1\n", "    pickup_beats: -0.5\n")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "materials[0].pickup_beats")
	})
	t.Run("nan-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "    pickup_beats: 1\n", "    pickup_beats: .nan\n")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "materials[0].pickup_beats")
	})
	t.Run("zero-ok", func(t *testing.T) {
		src := mutate(t, yamlV2, "    pickup_beats: 1\n", "    pickup_beats: 0\n")
		parseOK(t, src)
	})
}

// ============================================================================
// 节点加锁 locks（闭集 + W-LOCK + fx/switchable 矛盾；metronome/tempo 续裁）
// ============================================================================

func TestFormatV2Locks(t *testing.T) {
	t.Run("full-lock-baseline-ok", func(t *testing.T) {
		_, r := parseOK(t, yamlV2) // [instrument, fx, question] 且 audition/asks 在场
		if r.RuleCount(RuleLock) != 0 {
			t.Fatalf("有对应面的 locks 不应 W-LOCK:\n%s", r.String())
		}
	})
	t.Run("metronome-ok-no-facet-check", func(t *testing.T) {
		src := mutate(t, yamlV2, "locks: [instrument, fx, question]", "locks: [metronome]")
		_, r := parseOK(t, src)
		if r.RuleCount(RuleLock) != 0 {
			t.Fatalf("metronome 锁不做无作用面检查:\n%s", r.String())
		}
	})
	t.Run("tempo-ok-no-facet-check", func(t *testing.T) {
		src := mutate(t, yamlV2, "locks: [instrument, fx, question]", "locks: [tempo]")
		_, r := parseOK(t, src)
		if r.RuleCount(RuleLock) != 0 {
			t.Fatalf("tempo 锁不做无作用面检查:\n%s", r.String())
		}
	})
	t.Run("metronome-tempo-with-timing-and-set-timing-ok", func(t *testing.T) {
		// 用户 12-03 晚续裁：metronome/tempo 与节点 timing、指向本节点的 set_timing
		// 操作不矛盾（课程自己设速度是设计行为；锁约束的是运行期切换）。
		src := mutate(t, yamlV2, "locks: [instrument, fx, question]", "locks: [metronome, tempo]")
		_, r := parseOK(t, src)
		if r.HasErrors() {
			t.Fatalf("metronome/tempo 锁与 timing/set_timing 并存不应 E:\n%s", r.String())
		}
	})
	t.Run("outside-closed-set", func(t *testing.T) {
		src := mutate(t, yamlV2, "locks: [instrument, fx, question]", "locks: [click]")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "flow.nodes[0].locks[0]")
	})
	t.Run("duplicate", func(t *testing.T) {
		src := mutate(t, yamlV2, "locks: [instrument, fx, question]", "locks: [fx, fx]")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "flow.nodes[0].locks[1]")
	})
	t.Run("lock-without-audition-warns", func(t *testing.T) {
		src := mutate(t, yamlV2, "      audition:\n        source_kind: material_midi\n        material: m-midi\n        instrument: inst-token\n        chain: chain-a\n", "")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityWarning, RuleLock, "flow.nodes[0].locks")
		if !strings.Contains(d.Message, "audition") {
			t.Fatalf("W-LOCK 须说明无 audition 面，got: %s", d.Message)
		}
		if r.HasErrors() {
			t.Fatalf("W-LOCK 是降级不是拦截:\n%s", r.String())
		}
	})
	t.Run("question-lock-without-asks-warns", func(t *testing.T) {
		src := mutate(t, yamlV2, "      asks:\n        - {id: q1, ref: \"qb#q-main\"}\n", "")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityWarning, RuleLock, "flow.nodes[0].locks")
	})
	t.Run("fx-lock-plus-switchable-contradicts", func(t *testing.T) {
		src := mutate(t, yamlV2, "        chain: chain-a\n      locks:", "        chain: chain-a\n        switchable:\n          - {id: sw1, kind: fx_load, options: [chain-a]}\n      locks:")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityError, RuleAudition, "flow.nodes[0].locks")
		if !strings.Contains(d.Message, "矛盾") {
			t.Fatalf("E-AUD 须说明自相矛盾，got: %s", d.Message)
		}
	})
}

// ============================================================================
// 乐器 params / 路径形态 plugin（含 fx 槽位）
// ============================================================================

func TestFormatV2InstrumentParamsAndPluginRef(t *testing.T) {
	t.Run("baseline-ok", func(t *testing.T) {
		parseOK(t, yamlV2) // 路径 plugin + 数值/文件型 params 并存；token plugin 兼容
	})
	t.Run("param-null-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "bank: 0, preset: 0}", "bank: null, preset: 0}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "instruments[0].params.bank")
	})
	t.Run("param-bool-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "bank: 0, preset: 0}", "bank: true, preset: 0}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "instruments[0].params.bank")
	})
	t.Run("param-seq-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "bank: 0, preset: 0}", "bank: [0], preset: 0}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "instruments[0].params.bank")
	})
	t.Run("param-map-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "bank: 0, preset: 0}", "bank: {v: 0}, preset: 0}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "instruments[0].params.bank")
	})
	t.Run("param-empty-string-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "bank: 0, preset: 0}", `bank: "", preset: 0}`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "instruments[0].params.bank")
	})
	t.Run("param-empty-key-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "params: {soundfont:", `params: {"": 1, soundfont:`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "instruments[0].params.")
	})
	t.Run("param-nan-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "bank: 0, preset: 0}", "bank: .nan, preset: 0}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "instruments[0].params.bank")
	})
	t.Run("param-file-ref-parent-escape", func(t *testing.T) {
		src := mutate(t, yamlV2, "soundfont: assets/soundfonts/gs.sf2", "soundfont: ../gs.sf2")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleMat, "instruments[0].params.soundfont")
	})
	t.Run("param-file-ref-absolute", func(t *testing.T) {
		src := mutate(t, yamlV2, "soundfont: assets/soundfonts/gs.sf2", `soundfont: "C:/gs.sf2"`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleMat, "instruments[0].params.soundfont")
	})
	t.Run("param-diagnostics-sorted", func(t *testing.T) {
		// map 迭代无序：诊断按 key 排序遍历，顺序确定（aaa → mmm → zzz）。
		src := mutate(t, yamlV2, "params: {soundfont: assets/soundfonts/gs.sf2, bank: 0, preset: 0}",
			"params: {zzz: null, mmm: null, aaa: null}")
		r := reportOf(t, src, Options{})
		var idx [3]int
		for i, key := range []string{"aaa", "mmm", "zzz"} {
			d := assertDiag(t, r, SeverityError, RuleSchema, "instruments[0].params."+key)
			idx[i] = indexOfDiagnostic(r, d)
		}
		if !(idx[0] < idx[1] && idx[1] < idx[2]) {
			t.Fatalf("params 诊断须按 key 排序（aaa<mmm<zzz），got %v", idx)
		}
	})
	t.Run("plugin-absolute-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "plugin: plugins/juicysf/JuicySF.vst3", `plugin: "C:/x/JuicySF.vst3"`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleMat, "instruments[0].plugin")
	})
	t.Run("plugin-backslash-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "plugin: plugins/juicysf/JuicySF.vst3", `plugin: 'plugins\x\JuicySF.vst3'`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleMat, "instruments[0].plugin")
	})
	t.Run("plugin-parent-escape-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "plugin: plugins/juicysf/JuicySF.vst3", "plugin: plugins/../JuicySF.vst3")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleMat, "instruments[0].plugin")
	})
	t.Run("plugin-wrong-extension-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "plugin: plugins/juicysf/JuicySF.vst3", "plugin: plugins/juicysf/JuicySF.dll")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleMat, "instruments[0].plugin")
		if !strings.Contains(d.Message, ".vst3") {
			t.Fatalf("E-MAT 须说明扩展名闭集 .vst3，got: %s", d.Message)
		}
	})
	t.Run("plugin-bare-vst3-filename-ok", func(t *testing.T) {
		src := mutate(t, yamlV2, `plugin: "VST3-Surge XT-1e1bcfb-190e4fbd"`, `plugin: "Bundle.VST3"`)
		parseOK(t, src) // 以 .vst3 结尾即路径形态：包内相对、扩展合法 → 通过
	})
	t.Run("token-plugin-unchanged-ok", func(t *testing.T) {
		parseOK(t, yamlV2) // inst-token 本机标识原样
	})
	t.Run("slot-plugin-path-form-ok", func(t *testing.T) {
		src := mutate(t, yamlV2, "    slots: []\n", "    slots:\n      - {id: slot-eq, plugin: plugins/eq/EQ.vst3}\n")
		parseOK(t, src)
	})
	t.Run("slot-plugin-wrong-extension-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "    slots: []\n", "    slots:\n      - {id: slot-eq, plugin: plugins/eq/EQ.so}\n")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleMat, "fx_chains[0].slots[0].plugin")
	})
}

func indexOfDiagnostic(r *Report, want Diagnostic) int {
	for i, d := range r.Diagnostics() {
		if d == want {
			return i
		}
	}
	return -1
}

// TestFormatV2InstrumentParamValues：带类型的 params 读取口（609-D 消费面；
// 数值/字符串/别名/非法节点四类）。
func TestFormatV2InstrumentParamValues(t *testing.T) {
	t.Run("number-string-alias", func(t *testing.T) {
		src := mutate(t, yamlV2, "params: {soundfont: assets/soundfonts/gs.sf2, bank: 0, preset: 0}",
			"params: {soundfont: &sf assets/soundfonts/gs.sf2, bank: 0, preset: 0, gain: 1.5, ref: *sf}")
		d, r := Parse([]byte(src))
		if d == nil || r.HasErrors() {
			t.Fatalf("合法 params（含别名）应 0 E:\n%s", r.String())
		}
		pv := d.Instruments[0].ParamValues()
		if len(pv) != 5 {
			t.Fatalf("ParamValues 须含 5 键，got %d: %+v", len(pv), pv)
		}
		if got := pv["bank"]; got.IsText || got.Number != 0 || got.Text != "" {
			t.Fatalf("bank 须数值 0，got %+v", got)
		}
		if got := pv["gain"]; got.IsText || got.Number != 1.5 {
			t.Fatalf("gain 须数值 1.5，got %+v", got)
		}
		for _, key := range []string{"soundfont", "ref"} { // ref 为别名 → 解析为同一字符串
			if got := pv[key]; !got.IsText || got.Text != "assets/soundfonts/gs.sf2" || got.Number != 0 {
				t.Fatalf("%s 须文本 %q，got %+v", key, "assets/soundfonts/gs.sf2", got)
			}
		}
	})
	t.Run("illegal-node-zero-value", func(t *testing.T) {
		// null/布尔/序列/映射：Validate 报 E-SCHEMA；ParamValues 返回零值条目，不 panic。
		src := mutate(t, yamlV2, "params: {soundfont: assets/soundfonts/gs.sf2, bank: 0, preset: 0}",
			"params: {bank: null, flag: true, list: [1], obj: {a: 1}}")
		var d Design
		dec := yaml.NewDecoder(bytes.NewReader([]byte(src)))
		dec.KnownFields(true)
		if err := dec.Decode(&d); err != nil {
			t.Fatalf("YAML 解码失败: %v", err)
		}
		pv := d.Instruments[0].ParamValues()
		if len(pv) != 4 {
			t.Fatalf("ParamValues 须含 4 键，got %d: %+v", len(pv), pv)
		}
		for _, key := range []string{"bank", "flag", "list", "obj"} {
			if got, ok := pv[key]; !ok || got != (InstrumentParam{}) {
				t.Fatalf("非法节点 %q 须返回零值条目，got %+v (present=%v)", key, got, ok)
			}
		}
	})
}

// ============================================================================
// set_timing / 节点 timing（取值来源）/ W-TIMING
// ============================================================================

func TestFormatV2SetTiming(t *testing.T) {
	t.Run("baseline-ok", func(t *testing.T) {
		_, r := parseOK(t, yamlV2)
		if r.RuleCount(RuleTiming) != 0 {
			t.Fatalf("被 set_timing 指向的 timing 不应 W-TIMING:\n%s", r.String())
		}
	})
	t.Run("timing-command-under-assemble-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "commands: [add_track]}", "commands: [add_track, set_tempo]}")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "runtime_operations[1].commands[1]")
		if !strings.Contains(d.Message, "set_timing") {
			t.Fatalf("E-SCHEMA 须说明只属于 set_timing，got: %s", d.Message)
		}
	})
	t.Run("assembly-command-under-set-timing-rejected", func(t *testing.T) {
		// 验收尾项（lead 裁定从严，与上条对称）：set_timing 里混装配命令 = E-SCHEMA。
		src := mutate(t, yamlV2, "commands: [set_time_signature, set_tempo]}", "commands: [set_time_signature, add_track]}")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "runtime_operations[0].commands[1]")
		if !strings.Contains(d.Message, "set_timing") {
			t.Fatalf("E-SCHEMA 须说明 set_timing 专属闭集，got: %s", d.Message)
		}
	})
	t.Run("timing-command-under-switch-fx-rejected", func(t *testing.T) {
		src := mutate(t, yamlV2, "{id: op-asm, kind: assemble_track, track: t-ref, commands: [add_track]}",
			"{id: op-asm, kind: switch_fx, track: t-ref, commands: [set_time_signature]}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "runtime_operations[1].commands[0]")
	})
	t.Run("set-timing-requires-node", func(t *testing.T) {
		src := mutate(t, yamlV2, "kind: set_timing, node: s1,", "kind: set_timing,")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "runtime_operations[0].node")
	})
	t.Run("set-timing-must-not-declare-track", func(t *testing.T) {
		src := mutate(t, yamlV2, "kind: set_timing, node: s1,", "kind: set_timing, node: s1, track: t-ref,")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "runtime_operations[0].track")
	})
	t.Run("set-time-signature-requires-node-field", func(t *testing.T) {
		src := mutate(t, yamlV2, "timing: {time_signature: 2/4, tempo_bpm: 84}", "timing: {tempo_bpm: 84}")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "runtime_operations[0].commands")
		if !strings.Contains(d.Message, "timing.time_signature") {
			t.Fatalf("E-REQ 须指向节点 timing.time_signature 取值来源，got: %s", d.Message)
		}
	})
	t.Run("set-tempo-requires-node-field", func(t *testing.T) {
		src := mutate(t, yamlV2, "timing: {time_signature: 2/4, tempo_bpm: 84}", "timing: {time_signature: 2/4}")
		d := assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleRequired, "runtime_operations[0].commands")
		if !strings.Contains(d.Message, "timing.tempo_bpm") {
			t.Fatalf("E-REQ 须指向节点 timing.tempo_bpm 取值来源，got: %s", d.Message)
		}
	})
	t.Run("set-time-signature-table-degrades", func(t *testing.T) {
		src := mutate(t, yamlV2, "commands: [set_time_signature, set_tempo]}", "commands: [set_time_signature, set_time_signature_table]}")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityWarning, RuleCheckWarn, "runtime_operations[0].commands")
		if !strings.Contains(d.Message, "仅登记") {
			t.Fatalf("W-CHK 须说明表命令仅登记不冒充可用，got: %s", d.Message)
		}
		if r.HasErrors() {
			t.Fatalf("表命令是降级不是拦截:\n%s", r.String())
		}
	})
	t.Run("node-timing-without-set-timing-warns", func(t *testing.T) {
		src := mutate(t, yamlV2, "  - {id: op-meter, kind: set_timing, node: s1, commands: [set_time_signature, set_tempo]}\n", "")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityWarning, RuleTiming, "flow.nodes[0].timing")
		if !strings.Contains(d.Message, "set_timing") {
			t.Fatalf("W-TIMING 须说明缺 set_timing 消费，got: %s", d.Message)
		}
		if r.HasErrors() {
			t.Fatalf("W-TIMING 是降级不是拦截:\n%s", r.String())
		}
	})
	t.Run("node-timing-form", func(t *testing.T) {
		src := mutate(t, yamlV2, "timing: {time_signature: 2/4, tempo_bpm: 84}", `timing: {time_signature: "24", tempo_bpm: 84}`)
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "flow.nodes[0].timing.time_signature")
	})
	t.Run("node-timing-tempo-form", func(t *testing.T) {
		src := mutate(t, yamlV2, "timing: {time_signature: 2/4, tempo_bpm: 84}", "timing: {time_signature: 2/4, tempo_bpm: 0}")
		assertDiag(t, reportOf(t, src, Options{}), SeverityError, RuleSchema, "flow.nodes[0].timing.tempo_bpm")
	})
	t.Run("node-timing-alone-without-flow-op-ok", func(t *testing.T) {
		// 无 runtime_operations 时节点 timing 仍在（W-TIMING 提示，不拦截）。
		src := mutate(t, yamlV2, yamlV2Ops, "")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityWarning, RuleTiming, "flow.nodes[0].timing")
	})
}

// ============================================================================
// 旧文档回归钉死：v1 示例 audition.switchable → I-NOTE（v2 起缺省可切换）
// ============================================================================

func TestFormatV2SwitchableInfoNoteOnOldDocs(t *testing.T) {
	t.Run("midi-audition-one-note", func(t *testing.T) {
		_, r := Parse(readFormatFixture(t, "design-midi-audition.yaml"))
		n := 0
		for _, d := range r.Diagnostics() {
			if d.Rule == RuleNote && d.Path == "flow.nodes[0].audition.switchable" {
				n++
				if !strings.Contains(d.Message, "缺省可切换") {
					t.Fatalf("I-NOTE 须说明 v2 起缺省可切换，got: %s", d.Message)
				}
			}
		}
		if n != 1 {
			t.Fatalf("design-midi-audition 须恰 1 条 switchable I-NOTE，got %d", n)
		}
	})
	t.Run("answer-track-one-note", func(t *testing.T) {
		_, r := Parse(readFormatFixture(t, "design-answer-track.yaml"))
		n := 0
		for _, d := range r.Diagnostics() {
			if d.Rule == RuleNote && d.Path == "flow.nodes[1].audition.switchable" {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("design-answer-track 须恰 1 条 switchable I-NOTE，got %d", n)
		}
	})
}

// ============================================================================
// ValidateAssetFiles：v2 新增文件引用的存在性（bank/路径 plugin/params 文件值）
// ============================================================================

func copyFormatV2Tree(t *testing.T) string {
	t.Helper()
	src := filepath.Join("testdata", "format-v2")
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(src, p)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, readErr := os.ReadFile(p)
		if readErr != nil {
			return readErr
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("复制 v2 示例树失败: %v", err)
	}
	return dst
}

func TestFormatV2AssetFilesNegative(t *testing.T) {
	d, r := Parse(readFormatV2Fixture(t, "design-v2-full.yaml"))
	if d == nil || r.HasErrors() {
		t.Fatalf("v2 正例须先 0 E:\n%s", r.String())
	}
	t.Run("missing-bank-source-file", func(t *testing.T) {
		dir := copyFormatV2Tree(t)
		if err := os.Remove(filepath.Join(dir, "lessonbank", "bank.yaml")); err != nil {
			t.Fatalf("remove bank source: %v", err)
		}
		ar := ValidateAssetFiles(d, dir)
		dg := assertDiag(t, ar, SeverityError, RuleMat, "bank.sources[0].file")
		if !strings.Contains(dg.Message, "MAT-FILE") {
			t.Fatalf("bank 文件缺失诊断须带 MAT-FILE，got: %s", dg.Message)
		}
	})
	t.Run("missing-path-form-plugin", func(t *testing.T) {
		dir := copyFormatV2Tree(t)
		if err := os.Remove(filepath.Join(dir, "plugins", "juicysf", "JuicySF.vst3")); err != nil {
			t.Fatalf("remove plugin: %v", err)
		}
		ar := ValidateAssetFiles(d, dir)
		dg := assertDiag(t, ar, SeverityError, RuleMat, "instruments[0].plugin")
		if !strings.Contains(dg.Message, "MAT-FILE") {
			t.Fatalf("plugin 缺失诊断须带 MAT-FILE，got: %s", dg.Message)
		}
	})
	t.Run("missing-param-file-value", func(t *testing.T) {
		dir := copyFormatV2Tree(t)
		if err := os.Remove(filepath.Join(dir, "assets", "soundfonts", "GeneralUser_GS.sf2")); err != nil {
			t.Fatalf("remove soundfont: %v", err)
		}
		ar := ValidateAssetFiles(d, dir)
		dg := assertDiag(t, ar, SeverityError, RuleMat, "instruments[0].params.soundfont")
		if !strings.Contains(dg.Message, "MAT-FILE") {
			t.Fatalf("params 文件值缺失诊断须带 MAT-FILE，got: %s", dg.Message)
		}
	})
	t.Run("token-plugin-not-checked", func(t *testing.T) {
		// 本机标识 token 无法从设计源定位：ValidateAssetFiles 不查（无诊断即通过）。
		dir := copyFormatV2Tree(t)
		ar := ValidateAssetFiles(d, dir)
		for _, dg := range ar.Diagnostics() {
			if strings.Contains(dg.Path, "inst-token") || strings.Contains(dg.Path, "instruments[1]") {
				t.Fatalf("token plugin 不应被存在性检查: %s", dg.String())
			}
		}
	})
}
