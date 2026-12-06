package tutorsim

// 491 MATERIAL-PICKUP-GO-1：ParseMidi 的 0x06 `VIT_PICKUP_BEATS=` marker 面。
// 覆盖卡面场景：tick 0 marker（0.5）→ 0.5；无 marker → 0；文本格式错 /
// 负数 / 非 tick 0 各一例 → 错误（fail-closed，错误信息写明位置与原文）；
// 外加整数文本、与弱起前缀无关的 marker 文本原样忽略、同值重复合并、
// 不同值冲突 fail-closed。
// SMF 字节沿用 midi_timesig_test.go 的 buildTestSMFFormat1 手工构造写法。

import (
	"strings"
	"testing"
)

// pickupNoteBody is one note (pitch 60, velocity 90, length 64 ticks) plus
// the standard track end — the smallest body ParseMidi accepts (non-empty
// note list).
var pickupNoteBody = append([]byte{
	0x00, 0x90, 60, 90, // tick 0 note on
	0x40, 0x80, 60, 64, // +64 note off
}, timesigTrackEnd...)

// pickupMeta renders one 0x06 marker meta event: delta VLQ bytes + type
// 0x06 + length VLQ (single byte, texts here stay < 128 bytes) + raw text.
func pickupMeta(delta []byte, text string) []byte {
	if len(text) > 127 {
		panic("pickupMeta test helper only supports texts < 128 bytes")
	}
	out := append([]byte{}, delta...)
	out = append(out, 0xFF, 0x06, byte(len(text)))
	return append(out, text...)
}

func TestParseMidiPickupMarkerHalfBeat(t *testing.T) {
	// 卡面场景：tick 0 marker `VIT_PICKUP_BEATS=0.5` → PickupBeats = 0.5。
	body := append(pickupMeta([]byte{0x00}, "VIT_PICKUP_BEATS=0.5"), pickupNoteBody...)
	doc, err := ParseMidi(buildTestSMFFormat1(t, [][]byte{body}))
	if err != nil {
		t.Fatalf("ParseMidi: %v", err)
	}
	if doc.PickupBeats != 0.5 {
		t.Fatalf("PickupBeats = %v, want 0.5", doc.PickupBeats)
	}
}

func TestParseMidiPickupMarkerIntegerBeat(t *testing.T) {
	// 整数文本：`VIT_PICKUP_BEATS=1` → 1（四分音符弱起按最短精确写法无小数点）。
	body := append(pickupMeta([]byte{0x00}, "VIT_PICKUP_BEATS=1"), pickupNoteBody...)
	doc, err := ParseMidi(buildTestSMFFormat1(t, [][]byte{body}))
	if err != nil {
		t.Fatalf("ParseMidi: %v", err)
	}
	if doc.PickupBeats != 1 {
		t.Fatalf("PickupBeats = %v, want 1", doc.PickupBeats)
	}
}

func TestParseMidiPickupMarkerAbsent(t *testing.T) {
	// 无 marker → 0；与弱起前缀无关的 marker 文本原样忽略，不算错。
	plain := append([]byte{}, pickupNoteBody...)
	doc, err := ParseMidi(buildTestSMFFormat1(t, [][]byte{plain}))
	if err != nil {
		t.Fatalf("ParseMidi(no marker): %v", err)
	}
	if doc.PickupBeats != 0 {
		t.Fatalf("PickupBeats = %v, want 0（无 marker）", doc.PickupBeats)
	}
	unrelated := append(pickupMeta([]byte{0x00}, "SECTION A"), pickupNoteBody...)
	doc, err = ParseMidi(buildTestSMFFormat1(t, [][]byte{unrelated}))
	if err != nil {
		t.Fatalf("ParseMidi(unrelated marker): %v", err)
	}
	if doc.PickupBeats != 0 {
		t.Fatalf("PickupBeats = %v, want 0（无关 marker 忽略）", doc.PickupBeats)
	}
}

func TestParseMidiPickupMarkerBadTextFailsClosed(t *testing.T) {
	// 文本格式错（非数值 / 空值 / NaN）→ 错误，写明原文。
	for _, text := range []string{"VIT_PICKUP_BEATS=abc", "VIT_PICKUP_BEATS=", "VIT_PICKUP_BEATS=NaN"} {
		body := append(pickupMeta([]byte{0x00}, text), pickupNoteBody...)
		_, err := ParseMidi(buildTestSMFFormat1(t, [][]byte{body}))
		if err == nil {
			t.Fatalf("marker %q parsed without error, want fail-closed", text)
		}
		if !strings.Contains(err.Error(), text) {
			t.Fatalf("error %q does not name the raw marker text %q", err, text)
		}
	}
}

func TestParseMidiPickupMarkerNegativeFailsClosed(t *testing.T) {
	// 负数 → 错误，写明原文。
	body := append(pickupMeta([]byte{0x00}, "VIT_PICKUP_BEATS=-0.5"), pickupNoteBody...)
	_, err := ParseMidi(buildTestSMFFormat1(t, [][]byte{body}))
	if err == nil {
		t.Fatalf("negative pickup marker parsed without error, want fail-closed")
	}
	if !strings.Contains(err.Error(), "VIT_PICKUP_BEATS=-0.5") {
		t.Fatalf("error %q does not name the raw marker text", err)
	}
}

func TestParseMidiPickupMarkerNotAtTickZeroFailsClosed(t *testing.T) {
	// 非 tick 0（tick 960 = beat 2）→ 错误，写明位置与原文。
	body := append(pickupMeta([]byte{0x87, 0x40}, "VIT_PICKUP_BEATS=0.5"), pickupNoteBody...)
	_, err := ParseMidi(buildTestSMFFormat1(t, [][]byte{body}))
	if err == nil {
		t.Fatalf("marker at tick 960 parsed without error, want fail-closed")
	}
	if !strings.Contains(err.Error(), "960") || !strings.Contains(err.Error(), "VIT_PICKUP_BEATS=0.5") {
		t.Fatalf("error %q does not name tick 960 and the raw text", err)
	}
}

func TestParseMidiPickupMarkerDuplicateValues(t *testing.T) {
	// 同位置同值重复 → 合并为一项（沿用 0x58 同位同值约定）；不同值 → fail-closed。
	same := append(pickupMeta([]byte{0x00}, "VIT_PICKUP_BEATS=0.5"),
		pickupMeta([]byte{0x00}, "VIT_PICKUP_BEATS=0.5")...)
	body := append(same, pickupNoteBody...)
	doc, err := ParseMidi(buildTestSMFFormat1(t, [][]byte{body}))
	if err != nil {
		t.Fatalf("ParseMidi(same-value repeats): %v", err)
	}
	if doc.PickupBeats != 0.5 {
		t.Fatalf("PickupBeats = %v, want 0.5（同值重复合并）", doc.PickupBeats)
	}

	conflict := append(pickupMeta([]byte{0x00}, "VIT_PICKUP_BEATS=0.5"),
		pickupMeta([]byte{0x00}, "VIT_PICKUP_BEATS=1")...)
	body = append(conflict, pickupNoteBody...)
	_, err = ParseMidi(buildTestSMFFormat1(t, [][]byte{body}))
	if err == nil {
		t.Fatalf("conflicting pickup markers parsed without error, want fail-closed")
	}
	if !strings.Contains(err.Error(), "0.5") || !strings.Contains(err.Error(), "1") {
		t.Fatalf("error %q does not name both conflicting values", err)
	}
}
