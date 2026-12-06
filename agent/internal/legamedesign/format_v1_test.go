package legamedesign

// 603 LEGAME-FORMAT-V1-1（架构 S1：格式修订/校验器/示例）测试——行为面（YAML→E/W/I）。
//
// 口径（603 卡 + 2026-12-02 用户更正 + 584 勘察）：
//   - 必需段最小化：schema_version / id / title / materials（非空）；flow 0..N
//     （白页合法）、其余可缺省；不强制固定环节模板/固定版式；
//   - 材料 kind 保留全闭集（text/image/symbolic_reference/midi/audio/midi_or_audio/
//     material_group），MIDI 不是唯一材料；
//   - 新词汇：instruments[] / fx_chains[] / workspace.tracks[].instrument/fx_chain /
//     节点 audition（三类来源 material|answer_track|track；DAW MIDI 轨/音频轨+乐器+FX 链，
//     不是 wav）/ asks[] / answer{grid,durations} / persona / runtime_operations
//     （装配面，不进 LLM 写边界）；
//   - 校验增量：E-AUD（instrument/fx 引用与槽位格式）、E-MAT（preset 路径/缺失）、
//     E-REF（instrument/fx_chain/material/region 引用）、E-REQ（必需段最小化）；
//   - 旧 v0 文档（testdata/design.v1.yaml）仍解析/校验通过（既有测试守卫）。
//
// `10 纪律：测试只读 testdata 夹具；需要写盘的用例写 t.TempDir()。

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---- 示例夹具：testdata/format-v1/ ----

func readFormatFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "format-v1", name))
	if err != nil {
		t.Fatalf("读取格式示例 %s 失败: %v", name, err)
	}
	// 仓库 core.autocrlf=true：干净检出为 CRLF；归一为 LF 供测试内文本变异锚点使用。
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

// ---- 增量最小夹具（仅用既有夹具片段上叠新段，便于定向变异）----

const (
	yamlFmtHead = `schema_version: vit.legame_design.v0
id: fmt-demo
title: 格式增量演示
`

	yamlFmtMaterials = `materials:
  - id: m-midi
    kind: midi
    file: assets/midi/motif.mid
    purpose: 参考动机
    source: 用户提供
`

	yamlFmtInstruments = `instruments:
  - id: inst-keys
    plugin: VST3-Surge-XT
    preset_file: assets/presets/soft-keys.fxp
    display_name: 中性键盘
`

	yamlFmtChains = `fx_chains:
  - id: chain-a
    display_name: 直通链
    slots: []
  - id: chain-b
    display_name: 混响链
    slots:
      - id: slot-r
        plugin: VST3-Pro-R
        params: {mix: 0.3}
`

	yamlFmtTracks = `workspace:
  tracks:
    - id: t-ref
      name: 参考轨
      role: reference
      initial_material: m-midi
      instrument: inst-keys
      fx_chain: chain-a
`

	yamlFmtAuditionNode = `flow:
  progression: ordered
  nodes:
    - id: n1
      title: 试听
      task: 试听参考动机
      lead: human
      audition:
        source_kind: track
        track: t-ref
        instrument: inst-keys
        chain: chain-a
        transport: {loop: true, stop: user}
        switchable:
          - {id: sw1, kind: fx_load, options: [chain-a, chain-b]}
`

	// yamlFmtV1 是“新词汇全量正例”基线（0 E）：可选段齐全，但无 objectives/checks、
	// 节点无 complete_when——证明这些段/字段在新口径下可缺省。
	yamlFmtV1 = yamlFmtHead + yamlFmtMaterials + yamlFmtInstruments + yamlFmtChains + yamlFmtTracks + yamlFmtAuditionNode
)

// ============================================================================
// 正例：S1 三份示例设计源 + 最小骨架 + 材料全闭集
// ============================================================================

// TestFormatV1ExamplesParse 钉住 603 S1 示例：MIDI 材料试听 / 音频材料试听 /
// answer_track 返听 / 白页 0 节点，全部 Parse 0 E（旧 v0 文档由既有测试守卫）。
func TestFormatV1ExamplesParse(t *testing.T) {
	for _, name := range []string{
		"design-midi-audition.yaml",
		"design-audio-audition.yaml",
		"design-answer-track.yaml",
		"design-blank.yaml",
	} {
		t.Run(name, func(t *testing.T) {
			data := readFormatFixture(t, name)
			d, r := Parse(data)
			if d == nil || r.HasErrors() {
				t.Fatalf("S1 示例 %s 须 0 E（report:\n%s）", name, r.String())
			}
		})
	}
	t.Run("blank-whiteboard-zero-nodes", func(t *testing.T) {
		d, r := Parse(readFormatFixture(t, "design-blank.yaml"))
		if d == nil || r.HasErrors() {
			t.Fatalf("白页 0 节点示例须 0 E（report:\n%s）", r.String())
		}
		if d.Flow == nil || len(d.Flow.Nodes) != 0 {
			t.Fatalf("白页示例 flow.nodes 须为 0 且 flow 在场: %+v", d.Flow)
		}
		if len(d.Objectives) != 0 || len(d.Checks) != 0 || len(d.Materials) != 1 {
			t.Fatalf("白页只应有 materials 必填段: objectives=%d checks=%d materials=%d", len(d.Objectives), len(d.Checks), len(d.Materials))
		}
	})
	t.Run("new-vocabulary-baseline", func(t *testing.T) {
		_, r := parseOK(t, yamlFmtV1)
		if r.RuleCount(RuleAudition) != 0 {
			t.Fatalf("正例不应有 E-AUD:\n%s", r.String())
		}
	})
}

// TestFormatV1MaterialKinds 钉住“材料不是只有 MIDI”：全闭集 7 种 kind 均可声明
// （file:null=登记未备料，仅 W-MAT 不阻塞）。
func TestFormatV1MaterialKinds(t *testing.T) {
	for _, kind := range []string{"text", "image", "symbolic_reference", "midi", "audio", "midi_or_audio", "material_group"} {
		t.Run(kind, func(t *testing.T) {
			src := `schema_version: vit.legame_design.v0
id: kind-` + kind + `
title: 材料 kind 正例
materials:
  - {id: m1, kind: ` + kind + `, file: null, purpose: 说明, source: 用户提供}
`
			parseOK(t, src)
		})
	}
	t.Run("audio-kind-in-closed-set", func(t *testing.T) {
		_, r := parseOK(t, string(readFormatFixture(t, "design-audio-audition.yaml")))
		if r.HasErrors() {
			t.Fatalf("audio 材料示例不应 E:\n%s", r.String())
		}
	})
	// 604 S1：audio 材料只做文件形态检查（不做解码/听核）：扩展名闭集
	// {wav,aif,aiff,flac,mp3}；midi_or_audio 保留、不做扩展名约束。
	audioDoc := func(file string) string {
		return `schema_version: vit.legame_design.v0
id: audio-ext
title: audio 扩展名
materials:
  - {id: m1, kind: audio, file: ` + file + `, purpose: 原曲, source: 教材配套}
`
	}
	for _, file := range []string{"assets/audio/reference.wav", "assets/audio/reference.AIFF", "assets/audio/x.flac", "assets/audio/x.mp3", "assets/audio/x.aif"} {
		t.Run("audio-ext-ok-"+file, func(t *testing.T) {
			parseOK(t, audioDoc(file))
		})
	}
	for _, file := range []string{"assets/audio/reference.txt", "assets/audio/reference", "assets/audio/reference.ogg"} {
		t.Run("audio-ext-rejected-"+file, func(t *testing.T) {
			r := reportOf(t, audioDoc(file), Options{})
			d := assertDiag(t, r, SeverityError, RuleMat, "materials[0].file")
			if !strings.Contains(d.Message, "MAT-FILE") {
				t.Fatalf("audio 扩展名诊断须带 MAT-FILE，got: %s", d.Message)
			}
		})
	}
	t.Run("midi-or-audio-no-extension-constraint", func(t *testing.T) {
		src := `schema_version: vit.legame_design.v0
id: moa
title: midi_or_audio
materials:
  - {id: m1, kind: midi_or_audio, file: assets/audio/reference.ogg, purpose: 待定, source: 用户提供}
`
		parseOK(t, src)
	})
}

// TestFormatV1MinimalSkeleton 钉住“必需段最小化”：只有 schema_version/id/title/
// materials 必需；flow 0..N（白页合法）、objectives/checks/workspace/regions 可缺省；
// 节点 complete_when 可缺省（纯对话/纯试听环）。
func TestFormatV1MinimalSkeleton(t *testing.T) {
	const onlyRequired = `schema_version: vit.legame_design.v0
id: white-page
title: 白页
materials:
  - {id: m1, kind: text, file: notes.md, purpose: 白页说明, source: 用户提供}
`
	t.Run("only-required-sections", func(t *testing.T) {
		d, r := parseOK(t, onlyRequired)
		if len(d.Objectives) != 0 || len(d.Checks) != 0 || d.Workspace != nil || d.Flow != nil {
			t.Fatalf("可选段缺省应为零值")
		}
		if r.HasErrors() {
			t.Fatalf("可选段缺省不应 E:\n%s", r.String())
		}
	})
	t.Run("flow-zero-nodes", func(t *testing.T) {
		_, r := parseOK(t, onlyRequired+`flow:
  progression: ordered
  nodes: []
`)
		if r.RuleCount(RuleRequired) != 0 {
			t.Fatalf("flow.nodes=0（白页）不应 E-REQ:\n%s", r.String())
		}
	})
	t.Run("node-without-complete-when", func(t *testing.T) {
		_, r := parseOK(t, yamlFmtV1)
		for _, d := range r.Errors() {
			if strings.Contains(d.String(), "complete_when") {
				t.Fatalf("节点 complete_when 可缺省，不应出 E: %s", d.String())
			}
		}
	})
	t.Run("materials-missing", func(t *testing.T) {
		r := reportOf(t, mutate(t, yamlFmtV1, yamlFmtMaterials, ""), Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "materials")
	})
	t.Run("materials-empty", func(t *testing.T) {
		r := reportOf(t, mutate(t, yamlFmtV1, yamlFmtMaterials, "materials: []\n"), Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "materials")
	})
	t.Run("id-missing", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "id: fmt-demo\n", "")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "id")
	})
	t.Run("title-missing", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "title: 格式增量演示\n", "")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "title")
	})
}

// ============================================================================
// instruments[] / fx_chains[]：格式 + E-REF/E-MAT/E-AUD
// ============================================================================

func TestFormatV1InstrumentsAndFXChains(t *testing.T) {
	cases := []struct {
		name   string
		src    string
		sev    Severity
		rule   string
		path   string
		substr string
	}{
		{
			"instrument-id-duplicate",
			mutate(t, yamlFmtV1, "    display_name: 中性键盘\n", "    display_name: 中性键盘\n  - {id: inst-keys, plugin: VST3-Other, display_name: 第二个}\n"),
			SeverityError, RuleRef, "instruments[1].id", "",
		},
		{
			"instrument-plugin-missing",
			mutate(t, yamlFmtV1, "    plugin: VST3-Surge-XT\n", ""),
			SeverityError, RuleRequired, "instruments[0].plugin", "",
		},
		{
			"instrument-display-name-missing",
			mutate(t, yamlFmtV1, "    display_name: 中性键盘\n", ""),
			SeverityError, RuleRequired, "instruments[0].display_name", "",
		},
		{
			"instrument-preset-absolute",
			mutate(t, yamlFmtV1, "preset_file: assets/presets/soft-keys.fxp", "preset_file: C:/presets/soft-keys.fxp"),
			SeverityError, RuleMat, "instruments[0].preset_file", "MAT-PATH",
		},
		{
			"instrument-preset-sha-bad-form",
			mutate(t, yamlFmtV1, "    preset_file: assets/presets/soft-keys.fxp\n", "    preset_file: assets/presets/soft-keys.fxp\n    preset_sha256: not-a-sha\n"),
			SeverityError, RuleMat, "instruments[0].preset_sha256", "MAT-FILE",
		},
		{
			"instrument-preset-sha-without-file",
			mutate(t, yamlFmtV1, "    preset_file: assets/presets/soft-keys.fxp\n", "    preset_sha256: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n"),
			SeverityError, RuleMat, "instruments[0].preset_sha256", "preset_file",
		},
		{
			"chain-display-name-missing",
			mutate(t, yamlFmtV1, "    display_name: 直通链\n", ""),
			SeverityError, RuleRequired, "fx_chains[0].display_name", "",
		},
		{
			"chain-id-duplicate",
			mutate(t, yamlFmtV1, "  - id: chain-b\n", "  - id: chain-a\n"),
			SeverityError, RuleRef, "fx_chains[1].id", "",
		},
		{
			"slot-plugin-empty",
			mutate(t, yamlFmtV1, "    slots: []\n", "    slots:\n      - {id: slot-x, plugin: ''}\n"),
			SeverityError, RuleAudition, "fx_chains[0].slots[0].plugin", "E-AUD",
		},
		{
			"slot-id-duplicate",
			mutate(t, yamlFmtV1, "    slots: []\n", "    slots:\n      - {id: slot-x, plugin: VST3-Pro-R}\n      - {id: slot-x, plugin: VST3-Delay}\n"),
			SeverityError, RuleRef, "fx_chains[0].slots[1].id", "",
		},
		{
			"slot-param-non-finite",
			mutate(t, yamlFmtV1, "    slots: []\n", "    slots:\n      - {id: slot-x, plugin: VST3-Pro-R, params: {mix: .nan}}\n"),
			SeverityError, RuleAudition, "fx_chains[0].slots[0].params.mix", "E-AUD",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := reportOf(t, c.src, Options{})
			d := assertDiag(t, r, c.sev, c.rule, c.path)
			if c.substr != "" && !strings.Contains(d.Message, c.substr) {
				t.Fatalf("诊断须含 %q，got: %s", c.substr, d.Message)
			}
		})
	}
}

// TestFormatV1TrackRefs 钉住 workspace.tracks[].instrument/fx_chain 引用完整性；
// 轨道不必都有乐器（audio 轨/纯 MIDI 轨都可只声明 fx_chain 或都不声明）。
func TestFormatV1TrackRefs(t *testing.T) {
	t.Run("dangling-instrument", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "      instrument: inst-keys\n      fx_chain: chain-a", "      instrument: inst-nope\n      fx_chain: chain-a")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "workspace.tracks[0].instrument")
	})
	t.Run("dangling-fx-chain", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "      instrument: inst-keys\n      fx_chain: chain-a", "      instrument: inst-keys\n      fx_chain: chain-nope")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "workspace.tracks[0].fx_chain")
	})
	t.Run("empty-instrument-string", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "      instrument: inst-keys\n      fx_chain: chain-a", "      instrument: ''\n      fx_chain: chain-a")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "workspace.tracks[0].instrument")
	})
	t.Run("track-without-instrument-ok", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "initial_material: m-midi\n      instrument: inst-keys\n", "initial_material: m-midi\n")
		parseOK(t, src)
	})
}

// ============================================================================
// 节点 audition：三类来源 / 引用 / transport / switchable（E-AUD）
// ============================================================================

func TestFormatV1Audition(t *testing.T) {
	srcKindLine := "        source_kind: track\n"
	trackLine := "        track: t-ref\n"
	baseSource := srcKindLine + trackLine
	instLine := "        instrument: inst-keys\n        chain: chain-a"
	materialSource := func(kind, ref string) string {
		return mutate(t, yamlFmtV1, baseSource, "        source_kind: "+kind+"\n        material: "+ref+"\n")
	}
	t.Run("valid-midi-material", func(t *testing.T) {
		src := materialSource("material_midi", "m-midi")
		_, r := parseOK(t, src)
		if r.RuleCount(RuleAudition) != 0 {
			t.Fatalf("material_midi + instrument 试听正例不应 E-AUD:\n%s", r.String())
		}
	})
	t.Run("valid-answer-track", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, baseSource, "        source_kind: answer_track\n        step: n1\n")
		parseOK(t, src)
	})
	t.Run("valid-audio-material-example", func(t *testing.T) {
		parseOK(t, string(readFormatFixture(t, "design-audio-audition.yaml")))
	})
	t.Run("source-kind-required", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, srcKindLine, "")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "flow.nodes[0].audition.source_kind")
	})
	t.Run("source-kind-closed-set", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, srcKindLine, "        source_kind: magic\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleSchema, "flow.nodes[0].audition.source_kind")
	})
	t.Run("source-field-mixed-rejected", func(t *testing.T) {
		// source_kind=track 时多声明 material：四类来源互斥，E-AUD 混写。
		src := mutate(t, yamlFmtV1, trackLine, trackLine+"        material: m-midi\n")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityError, RuleAudition, "flow.nodes[0].audition.material")
		if !strings.Contains(d.Message, "混写") {
			t.Fatalf("E-AUD 来源混写诊断须说明混写，got: %s", d.Message)
		}
	})
	t.Run("dangling-track", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, trackLine, "        track: t-nope\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "flow.nodes[0].audition.track")
	})
	t.Run("dangling-step", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, baseSource, "        source_kind: answer_track\n        step: n-nope\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "flow.nodes[0].audition.step")
	})
	t.Run("dangling-material", func(t *testing.T) {
		src := materialSource("material_midi", "m-nope")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "flow.nodes[0].audition.material")
	})
	t.Run("material-kind-mismatch", func(t *testing.T) {
		// material_midi 指向 audio 材料：kind 与 source_kind 不匹配（E-AUD）。
		src := mutate(t, yamlFmtV1, "    kind: midi\n", "    kind: audio\n")
		src = mutate(t, src, "file: assets/midi/motif.mid", "file: assets/audio/reference.wav")
		src = mutate(t, src, baseSource, "        source_kind: material_midi\n        material: m-midi\n")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityError, RuleAudition, "flow.nodes[0].audition.material")
		if !strings.Contains(d.Message, "不匹配") {
			t.Fatalf("材料 kind 与 source_kind 不匹配诊断须说明，got: %s", d.Message)
		}
	})
	t.Run("audio-material-with-instrument-rejected", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "    kind: midi\n", "    kind: audio\n")
		src = mutate(t, src, "file: assets/midi/motif.mid", "file: assets/audio/reference.wav")
		src = mutate(t, src, baseSource, "        source_kind: material_audio\n        material: m-midi\n")
		// instrument 行保留（audio 源不经乐器）
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityError, RuleAudition, "flow.nodes[0].audition.instrument")
		if !strings.Contains(d.Message, "audio") && !strings.Contains(d.Message, "音频") {
			t.Fatalf("E-AUD 须说明音频源不使用乐器，got: %s", d.Message)
		}
	})
	t.Run("produces-audio-asset-must-be-false", func(t *testing.T) {
		// 604 S1：试听/返听不产 wav；produces_audio_asset 恒 false，true=E-AUD。
		src := mutate(t, yamlFmtV1, trackLine, trackLine+"        produces_audio_asset: true\n")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityError, RuleAudition, "flow.nodes[0].audition.produces_audio_asset")
		if !strings.Contains(d.Message, "false") {
			t.Fatalf("produces_audio_asset 诊断须说明恒 false，got: %s", d.Message)
		}
	})
	t.Run("dangling-instrument", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, instLine, "        instrument: inst-nope\n        chain: chain-a")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "flow.nodes[0].audition.instrument")
	})
	t.Run("dangling-chain", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, instLine, "        instrument: inst-keys\n        chain: chain-nope")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "flow.nodes[0].audition.chain")
	})
	t.Run("dangling-switchable-option", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "options: [chain-a, chain-b]", "options: [chain-a, chain-nope]")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "flow.nodes[0].audition.switchable[0].options[1]")
	})
	t.Run("switchable-deferred-kind-warns", func(t *testing.T) {
		// instrument_preset/fx_bypass 内核无对应命令：v0 只接受 fx_load，其余出 W 降级诊断。
		for _, kind := range []string{"instrument_preset", "fx_bypass"} {
			src := mutate(t, yamlFmtV1, "kind: fx_load", "kind: "+kind)
			r := reportOf(t, src, Options{})
			assertDiag(t, r, SeverityWarning, RuleCheckWarn, "flow.nodes[0].audition.switchable[0].kind")
			if r.HasErrors() {
				t.Fatalf("deferred switchable.kind=%s 应 W 降级而非 E:\n%s", kind, r.String())
			}
		}
	})
	t.Run("switchable-unknown-kind-rejected", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "kind: fx_load", "kind: do_magic")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleSchema, "flow.nodes[0].audition.switchable[0].kind")
	})
	t.Run("switchable-options-empty", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "options: [chain-a, chain-b]", "options: []")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "flow.nodes[0].audition.switchable[0].options")
	})
	t.Run("switchable-without-chain-context", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "      fx_chain: chain-a\n", "      fx_chain: null\n")
		src = mutate(t, src, "        chain: chain-a\n", "")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityError, RuleAudition, "flow.nodes[0].audition.switchable")
		if !strings.Contains(d.Message, "链") {
			t.Fatalf("E-AUD 须说明 switchable 缺链上下文，got: %s", d.Message)
		}
	})
	t.Run("transport-stop-closed-set", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "stop: user", "stop: whenever")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleSchema, "flow.nodes[0].audition.transport.stop")
	})
	t.Run("transport-start-dangling-region", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "transport: {loop: true, stop: user}", "transport: {loop: true, start: r-nope, stop: user}")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "flow.nodes[0].audition.transport.start")
	})
	t.Run("bars-window-shape", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, trackLine, trackLine+"        bars: [0, 4]\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleAudition, "flow.nodes[0].audition.bars")
	})
	t.Run("unknown-field", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, trackLine, trackLine+"        mystery: 1\n")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityError, RuleSchema, "")
		if !strings.Contains(d.Message, "KnownFields") {
			t.Fatalf("未知字段须 fail-closed，got: %s", d.Message)
		}
	})
}

// ============================================================================
// asks[] / answer / persona
// ============================================================================

func TestFormatV1AsksAnswerPersona(t *testing.T) {
	addNodeBlock := func(block string) string {
		return mutate(t, yamlFmtV1, "      lead: human\n", "      lead: human\n"+block)
	}
	t.Run("ask-ref-and-question-conflict", func(t *testing.T) {
		src := addNodeBlock("      asks:\n        - {id: q1, ref: bank#q1, question: 内联题面}\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "flow.nodes[0].asks[0]")
	})
	t.Run("ask-empty", func(t *testing.T) {
		src := addNodeBlock("      asks:\n        - {id: q1}\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "flow.nodes[0].asks[0]")
	})
	t.Run("ask-id-duplicate", func(t *testing.T) {
		src := addNodeBlock("      asks:\n        - {id: q1, question: 第一问}\n        - {id: q1, question: 第二问}\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "flow.nodes[0].asks[1].id")
	})
	t.Run("ask-inline-question-ok", func(t *testing.T) {
		src := addNodeBlock("      asks:\n        - {id: q1, question: 这段旋律用了哪种进行？, options: [级进, 跳进]}\n")
		parseOK(t, src)
	})
	t.Run("answer-grid-closed-set", func(t *testing.T) {
		src := addNodeBlock("      answer: {grid: quarter}\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleSchema, "flow.nodes[0].answer.grid")
	})
	t.Run("answer-durations-closed-set", func(t *testing.T) {
		src := addNodeBlock("      answer: {grid: eighth, durations: [quarter, triplet]}\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleSchema, "flow.nodes[0].answer.durations[1]")
	})
	t.Run("answer-durations-duplicate", func(t *testing.T) {
		src := addNodeBlock("      answer: {grid: eighth, durations: [quarter, quarter]}\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleSchema, "flow.nodes[0].answer.durations[1]")
	})
	t.Run("persona-source-path", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "flow:\n", "persona:\n  source: C:/persona/p.md\nflow:\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleMat, "persona.source")
	})
	t.Run("persona-empty", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "flow:\n", "persona: {}\nflow:\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "persona")
	})
	t.Run("persona-valid", func(t *testing.T) {
		src := mutate(t, yamlFmtV1, "flow:\n", "persona:\n  name: 老师\n  style: 少说多听\nflow:\n")
		parseOK(t, src)
	})
}

// ============================================================================
// runtime_operations（装配面；不进 CAP-BRIDGE write_boundary / LLM 写面）
// ============================================================================

func TestFormatV1RuntimeOperations(t *testing.T) {
	const opsBlock = `runtime_operations:
  - id: op1
    kind: assemble_track
    node: n1
    track: t-ref
    commands: [add_track, import_midi_to_track]
`
	addOps := func(t *testing.T, block string) string {
		t.Helper()
		return mutate(t, yamlFmtV1, "flow:\n", block+"flow:\n")
	}
	t.Run("valid", func(t *testing.T) {
		_, r := parseOK(t, addOps(t, opsBlock))
		if r.RuleCount(RuleAudition) != 0 {
			t.Fatalf("合法 runtime_operations 不应有 E-AUD:\n%s", r.String())
		}
	})
	t.Run("kind-closed-set", func(t *testing.T) {
		src := mutate(t, addOps(t, opsBlock), "kind: assemble_track", "kind: do_magic")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleSchema, "runtime_operations[0].kind")
	})
	t.Run("command-outside-v0-set", func(t *testing.T) {
		src := mutate(t, addOps(t, opsBlock), "commands: [add_track, import_midi_to_track]", "commands: [add_track, rm_rf]")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleSchema, "runtime_operations[0].commands[1]")
	})
	t.Run("commands-empty", func(t *testing.T) {
		src := mutate(t, addOps(t, opsBlock), "commands: [add_track, import_midi_to_track]", "commands: []")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRequired, "runtime_operations[0].commands")
	})
	t.Run("node-ref", func(t *testing.T) {
		src := mutate(t, addOps(t, opsBlock), "node: n1", "node: n-nope")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "runtime_operations[0].node")
	})
	t.Run("track-ref", func(t *testing.T) {
		src := mutate(t, addOps(t, opsBlock), "\n    track: t-ref\n", "\n    track: t-nope\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "runtime_operations[0].track")
	})
	t.Run("id-duplicate", func(t *testing.T) {
		src := mutate(t, addOps(t, opsBlock), "commands: [add_track, import_midi_to_track]\n", "commands: [add_track, import_midi_to_track]\n  - {id: op1, kind: switch_fx, track: t-ref, commands: [delete_plugin]}\n")
		r := reportOf(t, src, Options{})
		assertDiag(t, r, SeverityError, RuleRef, "runtime_operations[1].id")
	})
	t.Run("unknown-field", func(t *testing.T) {
		src := mutate(t, addOps(t, opsBlock), "\n    track: t-ref\n", "\n    track: t-ref\n    mystery: 1\n")
		r := reportOf(t, src, Options{})
		d := assertDiag(t, r, SeverityError, RuleSchema, "")
		if !strings.Contains(d.Message, "KnownFields") {
			t.Fatalf("未知字段须 fail-closed，got: %s", d.Message)
		}
	})
}

// ============================================================================
// 示例结构化断言：新词汇确实进入 Design 结构（便于 S2 编译消费 / S3 运行时引用）
// ============================================================================

func TestFormatV1ExampleStructures(t *testing.T) {
	t.Run("midi-audition", func(t *testing.T) {
		d, r := Parse(readFormatFixture(t, "design-midi-audition.yaml"))
		if d == nil || r.HasErrors() {
			t.Fatalf("示例须 0 E:\n%s", r.String())
		}
		if d.Materials[0].Kind != "midi" {
			t.Fatalf("MIDI 示例材料 kind=%q", d.Materials[0].Kind)
		}
		if len(d.Instruments) != 1 || d.Instruments[0].ID != "keys-soft" || d.Instruments[0].Plugin == "" || d.Instruments[0].PresetFile == nil {
			t.Fatalf("instruments 解析不符: %+v", d.Instruments)
		}
		if len(d.FXChains) != 2 || len(d.FXChains[1].Slots) != 1 || d.FXChains[1].Slots[0].Params["mix"] != 0.3 {
			t.Fatalf("fx_chains 解析不符: %+v", d.FXChains)
		}
		tr := d.Workspace.Tracks[0]
		if tr.Instrument == nil || *tr.Instrument != "keys-soft" || tr.FXChain == nil || *tr.FXChain != "chain-clean" {
			t.Fatalf("track instrument/fx_chain 解析不符: %+v", tr)
		}
		n := d.Flow.Nodes[0]
		aud := n.Audition
		if aud == nil || aud.SourceKind == nil || *aud.SourceKind != "material_midi" {
			t.Fatalf("audition.source_kind 解析不符: %+v", aud)
		}
		if aud.Material == nil || *aud.Material != "motif-midi" || aud.Track != nil || aud.Step != nil {
			t.Fatalf("material_midi 来源形态不符: %+v", aud)
		}
		if aud.ProducesAudioAsset != nil && *aud.ProducesAudioAsset {
			t.Fatalf("produces_audio_asset 须恒 false（试听不产 wav）: %+v", aud)
		}
		if aud.Instrument == nil || *aud.Instrument != "keys-soft" || aud.Chain == nil || *aud.Chain != "chain-clean" {
			t.Fatalf("audition instrument/chain 解析不符: %+v", aud)
		}
		if aud.Transport == nil || aud.Transport.Loop == nil || !*aud.Transport.Loop || aud.Transport.Stop == nil || *aud.Transport.Stop != "user" {
			t.Fatalf("audition.transport 解析不符: %+v", aud.Transport)
		}
		if len(aud.Switchable) != 1 || aud.Switchable[0].Kind != "fx_load" || len(aud.Switchable[0].Options) != 2 {
			t.Fatalf("audition.switchable 解析不符: %+v", aud.Switchable)
		}
		if len(n.Asks) != 1 || n.Asks[0].Question == nil || len(n.Asks[0].Options) != 2 {
			t.Fatalf("asks 解析不符: %+v", n.Asks)
		}
		if n.Answer == nil || n.Answer.Grid == nil || *n.Answer.Grid != "eighth" || len(n.Answer.Durations) != 2 {
			t.Fatalf("answer 解析不符: %+v", n.Answer)
		}
		if d.Persona == nil || d.Persona.Name != "和弦老师" || d.Persona.Greeting == nil {
			t.Fatalf("persona 解析不符: %+v", d.Persona)
		}
		if len(d.RuntimeOperations) != 1 || d.RuntimeOperations[0].Kind != "assemble_track" || len(d.RuntimeOperations[0].Commands) != 5 {
			t.Fatalf("runtime_operations 解析不符: %+v", d.RuntimeOperations)
		}
	})

	t.Run("audio-audition", func(t *testing.T) {
		d, r := Parse(readFormatFixture(t, "design-audio-audition.yaml"))
		if d == nil || r.HasErrors() {
			t.Fatalf("音频材料示例须 0 E:\n%s", r.String())
		}
		if d.Materials[0].Kind != "audio" || len(d.Instruments) != 0 {
			t.Fatalf("音频示例材料/乐器不符: kind=%q instruments=%d", d.Materials[0].Kind, len(d.Instruments))
		}
		if d.Workspace.Tracks[0].InitialMaterial == nil || *d.Workspace.Tracks[0].InitialMaterial != "reference-audio" {
			t.Fatalf("音频示例 track.initial_material 应为 audio 材料: %+v", d.Workspace.Tracks[0])
		}
		if d.Workspace.Tracks[0].Instrument != nil {
			t.Fatalf("audio 轨不应声明 instrument: %+v", d.Workspace.Tracks[0])
		}
		aud := d.Flow.Nodes[0].Audition
		if aud == nil || aud.Material == nil || *aud.Material != "reference-audio" || aud.Instrument != nil {
			t.Fatalf("audio audition 解析不符: %+v", aud)
		}
		if aud.SourceKind == nil || *aud.SourceKind != "material_audio" {
			t.Fatalf("audio audition.source_kind 应为 material_audio: %+v", aud.SourceKind)
		}
		if aud.Chain == nil || *aud.Chain != "chain-eq" || aud.Transport == nil || aud.Transport.Loop == nil || *aud.Transport.Loop {
			t.Fatalf("audio audition chain/transport 解析不符: %+v", aud)
		}
		// 604 音频装配最小切片：add_track + rename_track + import_media_to_track。
		if len(d.RuntimeOperations) != 1 || d.RuntimeOperations[0].Kind != "assemble_track" {
			t.Fatalf("audio 示例 runtime_operations 解析不符: %+v", d.RuntimeOperations)
		}
		wantCmds := []string{"add_track", "rename_track", "import_media_to_track"}
		if got := d.RuntimeOperations[0].Commands; len(got) != len(wantCmds) {
			t.Fatalf("audio 装配命令闭集=%v, want %v", got, wantCmds)
		} else {
			for i := range wantCmds {
				if got[i] != wantCmds[i] {
					t.Fatalf("audio 装配命令[%d]=%q, want %q", i, got[i], wantCmds[i])
				}
			}
		}
	})

	t.Run("answer-track", func(t *testing.T) {
		d, r := Parse(readFormatFixture(t, "design-answer-track.yaml"))
		if d == nil || r.HasErrors() {
			t.Fatalf("answer_track 返听示例须 0 E:\n%s", r.String())
		}
		if len(d.Workspace.Tracks) != 2 || d.Workspace.Tracks[1].Role != "user_work" {
			t.Fatalf("答题轨解析不符: %+v", d.Workspace.Tracks)
		}
		if len(d.Flow.Nodes) != 2 || d.Flow.Nodes[1].Audition == nil {
			t.Fatalf("返听节点解析不符: %+v", d.Flow.Nodes)
		}
		aud := d.Flow.Nodes[1].Audition
		if aud == nil || aud.SourceKind == nil || *aud.SourceKind != "answer_track" {
			t.Fatalf("answer_track source_kind 解析不符: %+v", aud)
		}
		if aud.Step == nil || *aud.Step != "n1-write" || aud.Material != nil || aud.Track != nil {
			t.Fatalf("answer_track 来源形态不符（step 指向答题步骤）: %+v", aud)
		}
		if aud.Instrument == nil || *aud.Instrument != "keys-soft" || aud.Chain == nil || *aud.Chain != "chain-hall" {
			t.Fatalf("返听 instrument/chain 解析不符: %+v", aud)
		}
		if len(aud.Switchable) != 1 || len(aud.Switchable[0].Options) != 2 {
			t.Fatalf("返听 switchable 解析不符: %+v", aud.Switchable)
		}
		if d.Flow.Nodes[0].Answer == nil || len(d.Flow.Nodes[1].Asks) != 1 {
			t.Fatalf("返听示例 answer/asks 解析不符")
		}
	})
}

// ============================================================================
// ValidateAssetFiles：显式 IO 的设计期存在性 + preset sha 对账
// ============================================================================

// formatFixtureDir 是 S1 示例树（设计源+资产）在 testdata 下的目录。
func formatFixtureDir() string { return filepath.Join("testdata", "format-v1") }

// copyFormatFixtureTree 把示例树复制到 t.TempDir（`10：测试不改只读夹具）。
func copyFormatFixtureTree(t *testing.T) string {
	t.Helper()
	src := formatFixtureDir()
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
		t.Fatalf("复制示例树失败: %v", err)
	}
	return dst
}

// fixtureSHA256 返回示例树内相对文件名的 sha256 十六进制（preset sha 对账用）。
func fixtureSHA256(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(formatFixtureDir(), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("读取示例资产 %s 失败: %v", rel, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestFormatV1AssetFiles(t *testing.T) {
	t.Run("examples-assets-present", func(t *testing.T) {
		for _, name := range []string{
			"design-midi-audition.yaml",
			"design-audio-audition.yaml",
			"design-answer-track.yaml",
			"design-blank.yaml",
		} {
			d, r := Parse(readFormatFixture(t, name))
			if d == nil || r.HasErrors() {
				t.Fatalf("%s 须先通过校验:\n%s", name, r.String())
			}
			if ar := ValidateAssetFiles(d, formatFixtureDir()); ar.HasErrors() {
				t.Fatalf("%s 资产存在性检查须 0 E:\n%s", name, ar.String())
			}
		}
	})

	t.Run("missing-preset", func(t *testing.T) {
		dir := copyFormatFixtureTree(t)
		if err := os.Remove(filepath.Join(dir, "assets", "presets", "soft-keys.fxp")); err != nil {
			t.Fatalf("remove preset: %v", err)
		}
		d, r := Parse(readFormatFixture(t, "design-midi-audition.yaml"))
		if d == nil || r.HasErrors() {
			t.Fatalf("解析失败: %s", r.String())
		}
		ar := ValidateAssetFiles(d, dir)
		dg := assertDiag(t, ar, SeverityError, RuleMat, "instruments[0].preset_file")
		if !strings.Contains(dg.Message, "MAT-FILE") {
			t.Fatalf("preset 缺失诊断须带 MAT-FILE，got: %s", dg.Message)
		}
	})

	t.Run("missing-material-file", func(t *testing.T) {
		dir := copyFormatFixtureTree(t)
		if err := os.Remove(filepath.Join(dir, "assets", "midi", "motif.mid")); err != nil {
			t.Fatalf("remove material: %v", err)
		}
		d, _ := Parse(readFormatFixture(t, "design-midi-audition.yaml"))
		ar := ValidateAssetFiles(d, dir)
		dg := assertDiag(t, ar, SeverityError, RuleMat, "materials[0].file")
		if !strings.Contains(dg.Message, "MAT-FILE") {
			t.Fatalf("材料缺失诊断须带 MAT-FILE，got: %s", dg.Message)
		}
	})

	t.Run("preset-sha-match", func(t *testing.T) {
		sha := fixtureSHA256(t, "assets/presets/soft-keys.fxp")
		src := mutate(t, string(readFormatFixture(t, "design-midi-audition.yaml")),
			"    preset_file: assets/presets/soft-keys.fxp\n",
			"    preset_file: assets/presets/soft-keys.fxp\n    preset_sha256: "+sha+"\n")
		d, r := Parse([]byte(src))
		if d == nil || r.HasErrors() {
			t.Fatalf("preset_sha256 合法形态应通过校验:\n%s", r.String())
		}
		if ar := ValidateAssetFiles(d, formatFixtureDir()); ar.HasErrors() {
			t.Fatalf("sha 对账一致应 0 E:\n%s", ar.String())
		}
	})

	t.Run("preset-sha-mismatch", func(t *testing.T) {
		src := mutate(t, string(readFormatFixture(t, "design-midi-audition.yaml")),
			"    preset_file: assets/presets/soft-keys.fxp\n",
			"    preset_file: assets/presets/soft-keys.fxp\n    preset_sha256: "+strings.Repeat("a", 64)+"\n")
		d, r := Parse([]byte(src))
		if d == nil || r.HasErrors() {
			t.Fatalf("preset_sha256 合法形态应通过校验:\n%s", r.String())
		}
		ar := ValidateAssetFiles(d, formatFixtureDir())
		dg := assertDiag(t, ar, SeverityError, RuleMat, "instruments[0].preset_file")
		if !strings.Contains(dg.Message, "preset_sha256 不符") {
			t.Fatalf("sha 不符诊断须说明，got: %s", dg.Message)
		}
	})

	t.Run("missing-persona-source", func(t *testing.T) {
		src := mutate(t, string(readFormatFixture(t, "design-midi-audition.yaml")),
			"persona:\n  name: 和弦老师\n", "persona:\n  name: 和弦老师\n  source: assets/persona/teacher.md\n")
		d, r := Parse([]byte(src))
		if d == nil || r.HasErrors() {
			t.Fatalf("persona.source 合法路径应通过校验:\n%s", r.String())
		}
		ar := ValidateAssetFiles(d, copyFormatFixtureTree(t))
		assertDiag(t, ar, SeverityError, RuleMat, "persona.source")
	})
}

// ============================================================================
// lead 裁定 B 的格式侧钉死：runtime_operations 命令闭集
// ============================================================================

// TestFormatV1RuntimeOperationCommandSet 防把 LLM 写边界/transport 控制混进 runtime 段：
// v0 闭集只含装配/换 FX 的确定性写命令 + 609-B v2 的速度/拍号命令（只属于 set_timing）；
// 只读+transport 控制命令归 CAP-BRIDGE 闭包表。
func TestFormatV1RuntimeOperationCommandSet(t *testing.T) {
	want := []string{"add_track", "rename_track", "import_midi_to_track", "import_media_to_track", "instantiate_plugin", "rack_add_node", "delete_plugin", "set_plugin_param", "set_tempo", "set_time_signature", "set_time_signature_table"}
	if got := RuntimeOperationCommands; len(got) != len(want) {
		t.Fatalf("v0 runtime_operations 命令闭集=%v，期望 %v", got, want)
	}
	for i := range want {
		if RuntimeOperationCommands[i] != want[i] {
			t.Fatalf("v0 runtime_operations 命令闭集[%d]=%q, want %q", i, RuntimeOperationCommands[i], want[i])
		}
	}
	for _, forbidden := range []string{"play", "stop", "seek", "transport_set_loop", "get_project_state", "list_tracks", "get_midi_clip_notes"} {
		for _, got := range RuntimeOperationCommands {
			if got == forbidden {
				t.Fatalf("transport/只读命令 %q 不应进 runtime_operations 写闭集（走 CAP-BRIDGE 闭包表）", forbidden)
			}
		}
	}
}
