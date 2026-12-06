package legamedesign

// 613-C INSTRUMENT-WIRING-1：格式字段 instruments[].soundfont 测试（零栈）。
//
// 口径（613-C 卡）：
//   - 新增可选字段 soundfont（包内采样器音色库相对路径；MAT-PATH 同口径；
//     扩展名 .sf2/.sf3；存在性归 ValidateAssetFiles）；
//   - 缺省 = 不动插件状态（旧设计源行为不变；13 份旧文档诊断不变）；
//   - 编译侧车 vit.legame_audition_plan.v0 的 instruments[] 携带 soundfont 与
//     数值型 params（运行时 bank/音色号取值来源）；
//   - 示例 testdata/format-v2/design-v2-soundfont.yaml：0 E。
//
// `10 纪律：只读 testdata 夹具；需要写盘的用例写 t.TempDir()。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFormatV2SoundFontExample：新示例 0 E，字段解析与资产存在性通过。
func TestFormatV2SoundFontExample(t *testing.T) {
	d, r := Parse(readFormatV2Fixture(t, "design-v2-soundfont.yaml"))
	if d == nil || r.HasErrors() {
		t.Fatalf("含 soundfont 的 v2 示例须 0 E（report:\n%s）", r.String())
	}
	if got := len(r.Warnings()); got != 0 {
		t.Fatalf("含 soundfont 的 v2 示例 W 须 0，got %d:\n%s", got, r.String())
	}
	if len(d.Instruments) != 1 {
		t.Fatalf("instruments=%+v", d.Instruments)
	}
	inst := d.Instruments[0]
	if inst.SoundFont == nil || *inst.SoundFont != "assets/soundfonts/GeneralUser_GS.sf2" {
		t.Fatalf("instruments[0].soundfont 解析不符: %+v", inst.SoundFont)
	}
	params := inst.ParamValues()
	if got := params["3016252"]; got.IsText || got.Number != 0 {
		t.Fatalf("bank 参数解析不符: %+v", got)
	}
	if got := params["1167385311"]; got.IsText || got.Number != 2 {
		t.Fatalf("preset 参数解析不符: %+v", got)
	}
	if ar := ValidateAssetFiles(d, filepath.Join("testdata", "format-v2")); ar.HasErrors() {
		t.Fatalf("含 soundfont 的 v2 示例资产存在性须 0 E:\n%s", ar.String())
	}
}

// TestFormatV2SoundFontDeclarationValidation：soundfont 形态校验（MAT-PATH +
// 扩展名闭集；缺省 nil 不产生诊断）。
func TestFormatV2SoundFontDeclarationValidation(t *testing.T) {
	base := readFormatV2Fixture(t, "design-v2-soundfont.yaml")
	src := string(base)
	parse := func(t *testing.T, source string) *Report {
		t.Helper()
		_, report := Parse([]byte(source))
		return report
	}
	t.Run("default-absent-is-quiet", func(t *testing.T) {
		without := mutate(t, src, "    soundfont: assets/soundfonts/GeneralUser_GS.sf2\n", "")
		if report := parse(t, without); report.HasErrors() {
			t.Fatalf("缺省 soundfont 不应产生 E:\n%s", report.String())
		}
	})
	t.Run("absolute-path", func(t *testing.T) {
		report := parse(t, mutate(t, src, "soundfont: assets/soundfonts/GeneralUser_GS.sf2", "soundfont: C:/sf2/GeneralUser_GS.sf2"))
		assertDiag(t, report, SeverityError, RuleMat, "instruments[0].soundfont")
	})
	t.Run("parent-escape", func(t *testing.T) {
		report := parse(t, mutate(t, src, "soundfont: assets/soundfonts/GeneralUser_GS.sf2", "soundfont: ../GeneralUser_GS.sf2"))
		assertDiag(t, report, SeverityError, RuleMat, "instruments[0].soundfont")
	})
	t.Run("backslash", func(t *testing.T) {
		report := parse(t, mutate(t, src, "soundfont: assets/soundfonts/GeneralUser_GS.sf2", `soundfont: assets\soundfonts\GeneralUser_GS.sf2`))
		assertDiag(t, report, SeverityError, RuleMat, "instruments[0].soundfont")
	})
	t.Run("wrong-extension", func(t *testing.T) {
		report := parse(t, mutate(t, src, "soundfont: assets/soundfonts/GeneralUser_GS.sf2", "soundfont: assets/soundfonts/GeneralUser_GS.wav"))
		dg := assertDiag(t, report, SeverityError, RuleMat, "instruments[0].soundfont")
		if !strings.Contains(dg.Message, "扩展名") {
			t.Fatalf("扩展名违例诊断消息不符: %s", dg.Message)
		}
	})
	t.Run("empty-string", func(t *testing.T) {
		report := parse(t, mutate(t, src, "soundfont: assets/soundfonts/GeneralUser_GS.sf2", `soundfont: ""`))
		assertDiag(t, report, SeverityError, RuleMat, "instruments[0].soundfont")
	})
	t.Run("sf3-accepted", func(t *testing.T) {
		source := mutate(t, src, "soundfont: assets/soundfonts/GeneralUser_GS.sf2", "soundfont: assets/soundfonts/GeneralUser_GS.sf3")
		// 扩展名合法；存在性不在 Parse 校验（ValidateAssetFiles 才查）。
		if report := parse(t, source); report.HasErrors() {
			t.Fatalf("sf3 扩展名应被接受:\n%s", report.String())
		}
	})
}

// TestFormatV2SoundFontAssetExists：ValidateAssetFiles 查 soundfont 存在性
// （缺失 → E-MAT MAT-FILE，路径指向 instruments[].soundfont）。
func TestFormatV2SoundFontAssetExists(t *testing.T) {
	dir := copyFormatV2Tree(t)
	d, r := Parse(readFormatV2Fixture(t, "design-v2-soundfont.yaml"))
	if d == nil || r.HasErrors() {
		t.Fatalf("示例须先 0 E:\n%s", r.String())
	}
	sf2 := filepath.Join(dir, "assets", "soundfonts", "GeneralUser_GS.sf2")
	if err := os.Remove(sf2); err != nil {
		t.Fatalf("remove soundfont: %v", err)
	}
	ar := ValidateAssetFiles(d, dir)
	dg := assertDiag(t, ar, SeverityError, RuleMat, "instruments[0].soundfont")
	if !strings.Contains(dg.Message, "MAT-FILE") {
		t.Fatalf("soundfont 缺失诊断须带 MAT-FILE，got: %s", dg.Message)
	}
}

// TestFormatV2SoundFontCompilesIntoAuditionPlan：编译侧车携带 soundfont 与数值参数
// （运行时 bank/音色号取值来源）；文本型 params 不进侧车。
func TestFormatV2SoundFontCompilesIntoAuditionPlan(t *testing.T) {
	pkgRoot := copyFormatV2Tree(t)
	// catalog 是 plan-only 构建的准入输入（材料不被准入也不影响乐器字段断言）。
	writeTestPackageFile(t, pkgRoot, "assets/catalog.yaml", `schema_version: vit.lesson_material_catalog.v0
items:
  - id: dongfang
    file: assets/midi/dongfang.mid
    status: generated_symbolic_checked
    sound_check: not_performed
`)
	input := CompileInput{
		DesignPath:  filepath.Join("testdata", "format-v2", "design-v2-soundfont.yaml"),
		PackageRoot: pkgRoot,
		OutputDir:   filepath.Join(pkgRoot, "out"),
	}
	plan, raw, rep := BuildAuditionPlan(input)
	if rep.HasErrors() || plan == nil {
		t.Fatalf("BuildAuditionPlan 须 0 E:\n%s", rep.String())
	}
	if len(plan.Instruments) != 1 {
		t.Fatalf("侧车 instruments=%+v", plan.Instruments)
	}
	inst := plan.Instruments[0]
	if inst.SoundFont != "assets/soundfonts/GeneralUser_GS.sf2" {
		t.Fatalf("侧车 instruments[0].soundfont=%q", inst.SoundFont)
	}
	if got := inst.Params["3016252"]; got != 0 {
		t.Fatalf("侧车 bank 参数=%v", inst.Params)
	}
	if got := inst.Params["1167385311"]; got != 2 {
		t.Fatalf("侧车 preset 参数=%v", inst.Params)
	}
	if !strings.Contains(string(raw), `"soundfont": "assets/soundfonts/GeneralUser_GS.sf2"`) {
		t.Fatalf("侧车 JSON 未携带 soundfont:\n%s", raw)
	}
}

// TestFormatV2SoundFontOldDesignsUnchanged：旧设计源（format-v1 示例）没有
// soundfont 字段 → 诊断与侧车字节不受新增字段影响（旧行为不变）。
func TestFormatV2SoundFontOldDesignsUnchanged(t *testing.T) {
	pkgRoot := copyFormatV2Tree(t)
	input := CompileInput{
		DesignPath:  filepath.Join("testdata", "format-v1", "design-blank.yaml"),
		PackageRoot: pkgRoot,
		OutputDir:   filepath.Join(pkgRoot, "out-old"),
	}
	plan, raw, rep := BuildAuditionPlan(input)
	if rep.HasErrors() || plan == nil {
		t.Fatalf("旧设计源 BuildAuditionPlan 须 0 E:\n%s", rep.String())
	}
	if strings.Contains(string(raw), "soundfont") {
		t.Fatalf("旧设计源侧车不应出现 soundfont 字段:\n%s", raw)
	}
	for _, inst := range plan.Instruments {
		if inst.SoundFont != "" || inst.Params != nil {
			t.Fatalf("旧设计源侧车乐器不应携带 soundfont/params: %+v", inst)
		}
	}
}
