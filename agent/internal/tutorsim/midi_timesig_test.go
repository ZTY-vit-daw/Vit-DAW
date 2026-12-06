package tutorsim

// 487 TUTORSIM-TIMESIG-1：ParseMidi 的 0x58 时间签名面（拍号表）。
// 覆盖卡面场景：三段拍号、无 0x58 缺省 4/4、首事件不在 0 前置 4/4、
// 同值重复合并、同位置不同值 fail-closed、format 1 多轨不一致 fail-closed、
// 分子越界 fail-closed；外加 format 1 双轨同表成功的正路径。
// SMF 字节沿用 tutorsim_test.go 的 buildTestSMF 手工构造写法。

import (
	"encoding/binary"
	"strings"
	"testing"
)

// timesigMeta renders one 0x58 meta event: delta VLQ bytes + type 0x58 +
// length 4 + numerator nn + denominator 2^dd + standard cc=24 bb=8.
func timesigMeta(delta []byte, numerator, dd int) []byte {
	out := []byte{}
	out = append(out, delta...)
	out = append(out, 0xFF, 0x58, 0x04, byte(numerator), byte(dd), 24, 8)
	return out
}

var (
	timesigDeltaTick0    = []byte{0x00}
	timesigDeltaTick960  = []byte{0x87, 0x40} // 960 ticks = beat 2（division 480）
	timesigDeltaTick1440 = []byte{0x8B, 0x20} // 1440 ticks = beat 3（division 480）
)

var timesigTrackEnd = []byte{0x00, 0xFF, 0x2F, 0x00}

func assertTimeSigs(t *testing.T, doc *MidiDocument, want []MidiTimeSig) {
	t.Helper()
	if len(doc.TimeSignatures) != len(want) {
		t.Fatalf("TimeSignatures = %+v, want %v", doc.TimeSignatures, want)
	}
	for i, row := range want {
		if doc.TimeSignatures[i] != row {
			t.Fatalf("TimeSignatures[%d] = %+v, want %+v（all: %+v）", i, doc.TimeSignatures[i], row, doc.TimeSignatures)
		}
	}
}

func TestParseMidiTimeSignatureTable(t *testing.T) {
	// 卡面场景：2/4@tick 0、3/4@tick 960、2/4@tick 2400（PPQ 480）
	// → [{0,2,4},{2,3,4},{5,2,4}]。
	body := []byte{}
	body = append(body, timesigMeta(timesigDeltaTick0, 2, 2)...)
	body = append(body, timesigMeta(timesigDeltaTick960, 3, 2)...)  // tick 960
	body = append(body, timesigMeta(timesigDeltaTick1440, 2, 2)...) // tick 2400
	body = append(body, timesigTrackEnd...)
	doc, err := ParseMidi(buildTestSMF(t, body))
	if err != nil {
		t.Fatalf("ParseMidi() error = %v", err)
	}
	assertTimeSigs(t, doc, []MidiTimeSig{
		{Start: 0, Numerator: 2, Denominator: 4},
		{Start: 2, Numerator: 3, Denominator: 4},
		{Start: 5, Numerator: 2, Denominator: 4},
	})
}

func TestParseMidiWithoutTimeSignatureDefaultsTo44(t *testing.T) {
	// 旧材料缺省语义（AGENTS §11）：没有 0x58 → 稳定单项 {0,4,4}，
	// 不是空表也不缺字段。
	doc, err := ParseMidi(buildTestSMF(t, []byte{
		0x00, 0x90, 60, 90,
		0x40, 0x80, 60, 64,
		0x00, 0xFF, 0x2F, 0x00,
	}))
	if err != nil {
		t.Fatalf("ParseMidi() error = %v", err)
	}
	assertTimeSigs(t, doc, []MidiTimeSig{{Start: 0, Numerator: 4, Denominator: 4}})
}

func TestParseMidiTimeSignaturePrependsDefault44(t *testing.T) {
	// 首个 0x58 不在 tick 0 → 前面按 4/4 补一项。
	body := append(timesigMeta(timesigDeltaTick960, 3, 2), timesigTrackEnd...)
	doc, err := ParseMidi(buildTestSMF(t, body))
	if err != nil {
		t.Fatalf("ParseMidi() error = %v", err)
	}
	assertTimeSigs(t, doc, []MidiTimeSig{
		{Start: 0, Numerator: 4, Denominator: 4},
		{Start: 2, Numerator: 3, Denominator: 4},
	})
}

func TestParseMidiTimeSignatureMergesSameValueRepeats(t *testing.T) {
	// 同一位置重复出现相同值 → 合并为一项；不同位置的值照常各占一项。
	body := []byte{}
	body = append(body, timesigMeta(timesigDeltaTick0, 3, 2)...)
	body = append(body, timesigMeta(timesigDeltaTick0, 3, 2)...) // 同 tick 同值
	body = append(body, timesigMeta([]byte{0x40}, 4, 2)...)      // tick 64
	body = append(body, timesigTrackEnd...)
	doc, err := ParseMidi(buildTestSMF(t, body))
	if err != nil {
		t.Fatalf("ParseMidi() error = %v", err)
	}
	assertTimeSigs(t, doc, []MidiTimeSig{
		{Start: 0, Numerator: 3, Denominator: 4},
		{Start: 64.0 / 480.0, Numerator: 4, Denominator: 4},
	})
}

func TestParseMidiTimeSignatureConflictAtSameTickFailsClosed(t *testing.T) {
	// 同一位置两个不同值 → 错误，写明位置与两边的值。
	body := []byte{}
	body = append(body, timesigMeta(timesigDeltaTick0, 3, 2)...)
	body = append(body, timesigMeta(timesigDeltaTick0, 4, 2)...)
	body = append(body, timesigTrackEnd...)
	_, err := ParseMidi(buildTestSMF(t, body))
	if err == nil {
		t.Fatal("ParseMidi() succeeded, want fail-closed error")
	}
	for _, want := range []string{"tick 0", "3/4", "4/4"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error = %v, want substring %q", err, want)
		}
	}
}

// buildTestSMFFormat1 构造 format 1 多轨 SMF（division 480）。
func buildTestSMFFormat1(t *testing.T, trackBodies [][]byte) []byte {
	t.Helper()
	out := []byte{'M', 'T', 'h', 'd'}
	out = append(out, 0, 0, 0, 6)
	out = binary.BigEndian.AppendUint16(out, 1) // format 1
	out = binary.BigEndian.AppendUint16(out, uint16(len(trackBodies)))
	out = binary.BigEndian.AppendUint16(out, 480)
	for _, trackBody := range trackBodies {
		out = append(out, 'M', 'T', 'r', 'k')
		out = binary.BigEndian.AppendUint32(out, uint32(len(trackBody)))
		out = append(out, trackBody...)
	}
	return out
}

func TestParseMidiFormat1TimeSignatureMismatchFailsClosed(t *testing.T) {
	// format 1 多轨拍号序列不一致 → 错误，写明位置与两边的值。
	data := buildTestSMFFormat1(t, [][]byte{
		append(timesigMeta(timesigDeltaTick0, 3, 2), timesigTrackEnd...),
		append(timesigMeta(timesigDeltaTick0, 4, 2), timesigTrackEnd...),
	})
	_, err := ParseMidi(data)
	if err == nil {
		t.Fatal("ParseMidi() succeeded, want fail-closed error")
	}
	for _, want := range []string{"拍号序列不一致", "beat 0", "3/4", "4/4"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error = %v, want substring %q", err, want)
		}
	}
}

func TestParseMidiFormat1IdenticalTimeSignaturesSucceed(t *testing.T) {
	// 正路径：多轨声明的拍号序列完全一致 → 解析成功。
	track := append(timesigMeta(timesigDeltaTick0, 3, 2), timesigTrackEnd...)
	doc, err := ParseMidi(buildTestSMFFormat1(t, [][]byte{track, track}))
	if err != nil {
		t.Fatalf("ParseMidi() error = %v", err)
	}
	assertTimeSigs(t, doc, []MidiTimeSig{{Start: 0, Numerator: 3, Denominator: 4}})
}

func TestParseMidiTimeSignatureNumeratorZeroFailsClosed(t *testing.T) {
	// 分子不在 1..64（此处 0）→ 错误。
	body := append(timesigMeta(timesigDeltaTick0, 0, 2), timesigTrackEnd...)
	_, err := ParseMidi(buildTestSMF(t, body))
	if err == nil {
		t.Fatal("ParseMidi() succeeded, want fail-closed error")
	}
	if !strings.Contains(err.Error(), "分子") || !strings.Contains(err.Error(), "tick 0") {
		t.Fatalf("error = %v, want 分子越界 + 位置", err)
	}
}
