package lessonrun

// E14 material_score 测试（520 契约 §8-G1）：注入缝回执形状 + 语料查表实现
// （复用 505 已三验在卷的 lessonbank testdata 语料，只读不写）+ fail-closed
// 错误路径。测试卫生：零工程写入、零进程；语料 fixture 只读（AGENTS §10）。

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonbank"
)

func materialTestEngine(t *testing.T, options Options) *Engine {
	t.Helper()
	engine := NewEngine(options)
	return engine
}

func TestMaterialScoreSeamReceiptShape(t *testing.T) {
	seam := func(ref string, firstBar, lastBar int) ([]SnapNote, float64, []MaterialTimeSig, error) {
		if ref != "mat-x" || firstBar != 2 || lastBar != 3 {
			t.Fatalf("seam args = %s [%d,%d], want mat-x [2,3]", ref, firstBar, lastBar)
		}
		notes := []SnapNote{
			{Start: 4, Duration: 1, Pitch: 60},
			{Start: 5, Duration: 0.5, Pitch: 64},
			{Start: 5.5, Duration: 0.5, Pitch: 67},
		}
		return notes, 4, []MaterialTimeSig{{StartBeat: 0, Numerator: 4, Denominator: 4}}, nil
	}
	engine := materialTestEngine(t, Options{MaterialNotes: MaterialNotesFunc(seam)})
	receipt, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "mat-x", 2, 3)
	if err != nil {
		t.Fatalf("MaterialScore: %v", err)
	}
	if !receipt.OK {
		t.Fatal("receipt not ok")
	}
	if receipt.OrdinalBase != 1 {
		t.Fatalf("ordinal_base = %d, want 1（复算 ordinal 同源）", receipt.OrdinalBase)
	}
	if len(receipt.Notes) != 3 || receipt.Notes[0].Pitch != 60 {
		t.Fatalf("notes passthrough broken: %+v", receipt.Notes)
	}
	if receipt.WindowStartBeats != 4 {
		t.Fatalf("window_start_beats = %v, want 4", receipt.WindowStartBeats)
	}
	if receipt.TimeSignature == nil || receipt.TimeSignature.Numerator != 4 || receipt.TimeSignature.StartBeat != 0 {
		t.Fatalf("single meter table wrong: %+v", receipt.TimeSignature)
	}
	if receipt.TimeSignatures != nil {
		t.Fatalf("uniform meter must not emit table: %+v", receipt.TimeSignatures)
	}
	if receipt.Ref != "mat-x" || receipt.Bars != [2]int{2, 3} {
		t.Fatalf("ref/bars echo wrong: %+v", receipt)
	}
}

func TestMaterialScoreSeamMeterTable(t *testing.T) {
	seam := func(ref string, firstBar, lastBar int) ([]SnapNote, float64, []MaterialTimeSig, error) {
		return []SnapNote{{Start: 0, Duration: 1, Pitch: 60}}, 0, []MaterialTimeSig{
			{StartBeat: 0, Numerator: 2, Denominator: 4},
			{StartBeat: 2, Numerator: 3, Denominator: 4},
		}, nil
	}
	engine := materialTestEngine(t, Options{MaterialNotes: MaterialNotesFunc(seam)})
	receipt, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "mat-x", 1, 2)
	if err != nil {
		t.Fatalf("MaterialScore: %v", err)
	}
	if receipt.TimeSignature != nil {
		t.Fatalf("meter table must suppress single field: %+v", receipt.TimeSignature)
	}
	if len(receipt.TimeSignatures) != 2 || receipt.TimeSignatures[1].Numerator != 3 {
		t.Fatalf("meter table wrong: %+v", receipt.TimeSignatures)
	}
}

// 语料查表（缺省实现）：复用 505 已三验的 unit2 语料——pitch-repeat-v2 开头
// 四音同高（点选复算 8 处）；本测断言读数读回的音符序非空且窗口起点披露，
// 并与题库复算点选集合同源（序数域一致）。
func TestMaterialScoreCorpusDefault(t *testing.T) {
	corpusPath := filepath.Join("..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")
	engine := materialTestEngine(t, Options{CorpusPaths: []string{corpusPath}})
	receipt, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "pitch-repeat-v2", 1, 4)
	if err != nil {
		t.Fatalf("MaterialScore: %v", err)
	}
	if receipt.OrdinalBase != 1 || receipt.Ref != "pitch-repeat-v2" || receipt.Bars != [2]int{1, 4} {
		t.Fatalf("receipt identity wrong: %+v", receipt)
	}
	if len(receipt.Notes) == 0 {
		t.Fatal("corpus segment returned no notes (fail-closed expected to fire earlier)")
	}
	if receipt.WindowStartBeats < 0 {
		t.Fatalf("window_start_beats negative: %v", receipt.WindowStartBeats)
	}
	if receipt.TimeSignature == nil && len(receipt.TimeSignatures) == 0 {
		t.Fatal("no meter disclosure (expected single sig or table)")
	}
	// 同源锚点：同一段的复算点选集合数 ≤ 片段音符总数（ordinals 是音符序的子集）。
	bankPath := filepath.Join("testdata", "unit2-engine-bank.yaml")
	corpus, err := lessonbank.LoadCorpus(corpusPath)
	if err != nil {
		t.Fatalf("corpus load: %v", err)
	}
	loaded, err := lessonbank.LoadBankFile(bankPath, corpus)
	if err != nil {
		t.Fatalf("bank load: %v", err)
	}
	payload, err := lessonbank.BuildPayload(loaded, "k-eq")
	if err != nil {
		t.Fatalf("payload build: %v", err)
	}
	if len(payload.ClickOrdinals) > len(receipt.Notes) {
		t.Fatalf("click ordinals %d exceed segment notes %d (序数域不一致)", len(payload.ClickOrdinals), len(receipt.Notes))
	}
}

// 585 LESSON-MATERIAL-SCORE-BARS-1：讲稿谱例窗来自课程文档，是 0 基闭区间
// （弱起小节 index=0，如 lesson-document.v0.yaml 的 bars: [0,4]）——守卫必须
// 接受 first_bar=0，且回执 Bars 原样回声；1 基窗（既有 (1,4)/(2,3) 用例）继续可用。
func TestMaterialScoreAcceptZeroBasedWindow(t *testing.T) {
	seam := func(ref string, firstBar, lastBar int) ([]SnapNote, float64, []MaterialTimeSig, error) {
		if ref != "mat-zero" || firstBar != 0 || lastBar != 4 {
			t.Fatalf("seam args = %s [%d,%d], want mat-zero [0,4]", ref, firstBar, lastBar)
		}
		return []SnapNote{
			{Start: -0.5, Duration: 0.5, Pitch: 62},
			{Start: 0, Duration: 1, Pitch: 65},
		}, -0.5, nil, nil
	}
	engine := materialTestEngine(t, Options{MaterialNotes: MaterialNotesFunc(seam)})
	receipt, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "mat-zero", 0, 4)
	if err != nil {
		t.Fatalf("0 基窗 (0,4) 应通过守卫: %v", err)
	}
	if len(receipt.Notes) == 0 {
		t.Fatal("0 基窗回执 notes 为空")
	}
	if receipt.Bars != [2]int{0, 4} {
		t.Fatalf("bars echo = %v, want [0 4]（0 基原样回声）", receipt.Bars)
	}
}

// 越界窗仍 fail-closed：负 first_bar 与倒序窗都必须 invalid_input，错误文案同步
// 新合法域 0<=first_bar<=last_bar 并保留 ref/bars 诊断。
func TestMaterialScoreRejectsBarsOutsideZeroBaseDomain(t *testing.T) {
	seam := func(ref string, firstBar, lastBar int) ([]SnapNote, float64, []MaterialTimeSig, error) {
		t.Fatalf("seam must not be reached for invalid bars: %s [%d,%d]", ref, firstBar, lastBar)
		return nil, 0, nil, nil
	}
	engine := materialTestEngine(t, Options{MaterialNotes: MaterialNotesFunc(seam)})
	for _, tc := range []struct {
		name              string
		firstBar, lastBar int
	}{
		{"negative first bar", -1, 4},
		{"reversed window", 4, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "mat-x", tc.firstBar, tc.lastBar)
			if !isInvalidInput(err) {
				t.Fatalf("bars [%d,%d]: want invalid_input, got %v", tc.firstBar, tc.lastBar, err)
			}
			msg := err.Error()
			if !strings.Contains(msg, "0<=first_bar<=last_bar") {
				t.Fatalf("错误文案未同步 0 基合法域: %v", err)
			}
			if !strings.Contains(msg, "bars=[") {
				t.Fatalf("错误文案丢了 bars 诊断: %v", err)
			}
		})
	}
}

// 卡面补充门（585）：真实语料证明 0 基窗可读回非空谱面。卡面点名的
// unit2-core-materials.readings.yaml 是 505 v2 补充卷：不含 pitch-large-leap/
// contour-smooth/contour-wave，且 bar index 从 1 起（无 index=0），故卡面
// fallback「该 fixture 任一 ref 的 (0,4)」不可执行。改用生产缺省主读数卷
// （chat/server.go:726 → coord/runs/LESSON-READINGS-1/readings.yaml）：
// pitch-large-leap 的 index=0 是弱起小节（前导休止 onset=-0.5），正是用户
// 现场 bars=[0,4] 的三条材料之一；断言音符非空、Bars 回声、窗口起点<0。
func TestMaterialScoreCorpusZeroBasedWindow(t *testing.T) {
	corpusPath := lessonProductionReadingsPath(t)
	engine := materialTestEngine(t, Options{CorpusPaths: []string{corpusPath}})
	receipt, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "pitch-large-leap", 0, 4)
	if err != nil {
		t.Fatalf("真数据 pitch-large-leap (0,4): %v", err)
	}
	if receipt.Bars != [2]int{0, 4} {
		t.Fatalf("真数据 bars echo = %v, want [0 4]", receipt.Bars)
	}
	if len(receipt.Notes) == 0 {
		t.Fatal("真数据 (0,4) notes 为空（应非空）")
	}
	if receipt.WindowStartBeats >= 0 {
		t.Fatalf("弱起窗起点 = %v, want <0（前导休止 onset=-0.5）", receipt.WindowStartBeats)
	}
	t.Logf("pitch-large-leap (0,4): notes=%d window_start_beats=%v", len(receipt.Notes), receipt.WindowStartBeats)
}

// lessonProductionReadingsPath 定位生产缺省主读数卷（仓库相对路径；agent 模块
// 单独检出时上溯到根仍缺席则 skip，不伪造通过）。
func lessonProductionReadingsPath(t *testing.T) string {
	t.Helper()
	dir := pkgDir(t)
	for {
		candidate := filepath.Join(dir, "coord", "runs", "LESSON-READINGS-1", "readings.yaml")
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Skip("repo-level coord/runs/LESSON-READINGS-1/readings.yaml 缺席（agent 模块单独检出），真数据门跳过")
	return ""
}

func TestMaterialScoreFailClosed(t *testing.T) {
	engine := materialTestEngine(t, Options{})
	if _, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "mat-x", 1, 2); !isSeamNotConfigured(err) {
		t.Fatalf("empty corpus paths: want seam_not_configured, got %v", err)
	}
	if _, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "", 1, 2); !isInvalidInput(err) {
		t.Fatalf("empty ref: want invalid_input, got %v", err)
	}
	if _, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "mat-x", 3, 2); !isInvalidInput(err) {
		t.Fatalf("reversed bars: want invalid_input, got %v", err)
	}
	corpusPath := filepath.Join("..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")
	engine = materialTestEngine(t, Options{CorpusPaths: []string{corpusPath}})
	if _, err := engine.MaterialScore("D:/proj/demo.vitproj", "uuid-1", "no-such-ref", 1, 2); !isInvalidInput(err) {
		t.Fatalf("unknown ref: want invalid_input, got %v", err)
	}
	if _, err := engine.MaterialScore("", "", "pitch-repeat-v2", 1, 2); err == nil {
		t.Fatal("empty project identity must fail (agentRoot fail-closed)")
	}
}

func isSeamNotConfigured(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == ErrCodeSeamNotConfigured
}

func isInvalidInput(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == ErrCodeInvalidInput
}

// TestMaterialScoreReceiptJSONShape（532 E-2 窗回归）：E14 音符行的 JSON 字段必须是
// 契约 §8-G1 的 start_beats/duration_beats（前端按此渲染谱面）；曾共用 SnapNote 的
// start/duration → 前端读 start_beats=undefined → tick NaN → 「同刻 15 个音符」拒绝。
func TestMaterialScoreReceiptJSONShape(t *testing.T) {
	receipt := &MaterialScoreReceipt{
		Envelope: Envelope{OK: true},
		Ref:      "mat-x",
		Bars:     [2]int{1, 2},
		Notes:    []MaterialScoreNote{{StartBeats: 0, DurationBeats: 1.5, Pitch: 60}},
	}
	data, err := json.Marshal(receipt)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := string(data)
	for _, want := range []string{`"start_beats":0`, `"duration_beats":1.5`, `"pitch":60`} {
		if !strings.Contains(text, want) {
			t.Fatalf("receipt JSON missing %s: %s", want, text)
		}
	}
	if strings.Contains(text, `"start":`) || strings.Contains(text, `"duration":`) {
		t.Fatalf("receipt must not leak snapshot field names: %s", text)
	}
}
