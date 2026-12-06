package srcpreset

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/instruments"
)

const testPatchXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes" ?>` +
	`<patch revision="9">` +
	`<meta name="Test EP" category="Keyboard" author="Tester" />` +
	`<parameters>` +
	`<volume type="2" value="0.000000" />` +
	`<a_filter1_cutoff type="2" value="-37.837524" />` +
	`<a_osc1_type type="0" value="1" />` +
	`<a_wt_frame type="2" value="0.500000" />` +
	`</parameters>` +
	`<stepsequences />` +
	`<customcontroller><entry i="0" v="0.0" /><entry i="1" v="0.0" /></customcontroller>` +
	`</patch>`

// makeFakeFxp builds a synthetic .fxp: CcnK/FPCh header, sub3 chunk with the
// given XML, and a trailing wavetable blob. Layout mirrors the verified
// factory layout (sub3 tag, LE32 xml size, XML declaration right after).
func makeFakeFxp(t *testing.T, xml string, withWT bool) string {
	t.Helper()
	head := []byte("CcnK\x00\x00\x00\x00FPCh\x00\x00\x00\x01cjs3\x00\x00\x00\x01\x00\x00\x00\x01Test\x00\x00")
	for len(head) < 60 {
		head = append(head, 0)
	}
	xmlBytes := []byte(xml)
	chunk := make([]byte, 0, 8+len(xmlBytes)+16)
	chunk = append(chunk, []byte("sub3")...)
	chunk = binary.LittleEndian.AppendUint32(chunk, uint32(len(xmlBytes)))
	chunk = append(chunk, xmlBytes...)
	if withWT {
		chunk = append(chunk, []byte("WTDATATDATATDATA")...)
	}
	out := filepath.Join(t.TempDir(), "test_preset.fxp")
	if err := os.WriteFile(out, append(head, chunk...), 0o644); err != nil {
		t.Fatalf("write fxp: %v", err)
	}
	return out
}

func TestParsePresetBytesHappyPath(t *testing.T) {
	path := makeFakeFxp(t, testPatchXML, true)
	tr, err := ParsePresetFile(path)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !tr.HeaderOK {
		t.Fatalf("header must be ok")
	}
	if tr.Meta.Name != "Test EP" || tr.Meta.Category != "Keyboard" || tr.Meta.Author != "Tester" {
		t.Fatalf("meta mismatch: %+v", tr.Meta)
	}
	if len(tr.Params) != 4 {
		t.Fatalf("params=%d want 4", len(tr.Params))
	}
	idx := tr.ParamIndex()
	if got := idx["a_filter1_cutoff"]; got.Value != -37.837524 || got.Type != 2 {
		t.Fatalf("cutoff param mismatch: %+v", got)
	}
	if got := idx["a_osc1_type"]; got.Value != 1 || got.Type != 0 {
		t.Fatalf("osc type mismatch: %+v", got)
	}
	if !tr.HasStepSequences {
		t.Fatalf("stepsequences flag lost")
	}
	if tr.StepSequenceEntries != 0 {
		t.Fatalf("self-closed stepsequences must count 0 entries, got %d", tr.StepSequenceEntries)
	}
	if tr.CustomController != 1 {
		t.Fatalf("customcontroller entries=%d want 1 (entry children are nested, container counted once)", tr.CustomController)
	}
	if !tr.WavetableRisk {
		t.Fatalf("wt risk must be flagged for a_wt_frame param")
	}
}

func TestParsePresetBytesNoWavetable(t *testing.T) {
	xml := strings.Replace(testPatchXML, `<a_wt_frame type="2" value="0.500000" />`, "", 1)
	path := makeFakeFxp(t, xml, false)
	tr, err := ParsePresetFile(path)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if tr.WavetableRisk {
		t.Fatalf("no wt markers in xml, risk must be false")
	}
	if len(tr.Params) != 3 {
		t.Fatalf("params=%d want 3", len(tr.Params))
	}
}

func TestParsePresetBytesErrors(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name   string
		data   []byte
		substr string
	}{
		{"bad header", []byte("garbage file bytes"), "CcnK/FPCh"},
		{"no sub3", []byte("CcnK\x00\x00\x00\x00FPCh\x00\x00\x00\x01no chunk here at all"), "sub3"},
		{"bad xml size", append([]byte("CcnK\x00\x00\x00\x00FPCh\x00\x00\x00\x01sub3"), make([]byte, 4)...), "xml size"},
	}
	for _, tc := range cases {
		p := filepath.Join(dir, tc.name+".fxp")
		if err := os.WriteFile(p, tc.data, 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
		_, err := ParsePresetFile(p)
		if err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
		if !strings.Contains(err.Error(), tc.substr) {
			t.Fatalf("%s: error %q must mention %q", tc.name, err.Error(), tc.substr)
		}
	}
}

func TestParsePresetBytesZeroParamsFails(t *testing.T) {
	xml := `<?xml version="1.0"?><patch><meta name="Empty" category="K" author="A" /><parameters></parameters></patch>`
	path := makeFakeFxp(t, xml, false)
	_, err := ParsePresetFile(path)
	if err == nil || !strings.Contains(err.Error(), "zero <parameters>") {
		t.Fatalf("zero-param preset must fail-honest, got %v", err)
	}
}

// Non-empty step sequences are an honest capture gap (step-sequencer
// modulation does not travel through the parameter surface).
func TestParsePresetBytesStepSequenceEntries(t *testing.T) {
	xml := strings.Replace(testPatchXML, "<stepsequences />",
		"<stepsequences><seq row=\"0\" a=\"1.0\" b=\"0.0\" /><seq row=\"1\" a=\"0.5\" b=\"0.5\" /></stepsequences>", 1)
	path := makeFakeFxp(t, xml, false)
	tr, err := ParsePresetFile(path)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if tr.StepSequenceEntries != 2 {
		t.Fatalf("stepsequence entries=%d want 2", tr.StepSequenceEntries)
	}
}

// TestRealFactoryTranscriptSmoke is the opt-in real-disk diagnostic (459
// zero-stack evidence): parses real Surge factory presets when
// VIT_SRCPRESET_REAL_SMOKE=1.
func TestRealFactoryTranscriptSmoke(t *testing.T) {
	if os.Getenv("VIT_SRCPRESET_REAL_SMOKE") != "1" {
		t.Skip("set VIT_SRCPRESET_REAL_SMOKE=1 to run the real factory diagnostic")
	}
	root := instruments.DefaultFactoryRoot()
	if root == "" {
		t.Skip("no default Surge factory root on this machine")
	}
	for _, rel := range []string{
		"Keys/EP 1.fxp",
		"Keys/Church.fxp",
		"Plucks/Kioto.fxp",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Logf("skip missing %s", rel)
			continue
		}
		tr, err := ParsePresetFile(path)
		if err != nil {
			t.Errorf("parse %s: %v", rel, err)
			continue
		}
		t.Logf("%s: params=%d wt_risk=%v meta=%+v warnings=%v", rel, len(tr.Params), tr.WavetableRisk, tr.Meta, tr.Warnings)
	}
}
