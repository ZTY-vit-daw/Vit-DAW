package tutorsim

// TUTOR-SIM-4（池序 438）：教学材料 .mid 的最小只读解析。
//
// 仓库既有 Go MIDI 解析面（legamedesign/compile_midi.go、genctx/validate.go）
// 要么不导出音符时值，要么不导出音符列表；本文件按同一既证语法面（SMF
// format 0/1、metrical division、delta VLQ + running status、note on/off
// 配对、时间签名 meta 0x58）做 tutorsim 包内最小解析，坐标域=clip 内
// beats（四分音符=1 beat，beats=ticks/division）。解析是确定性纯语法映射，
// 不做音乐推断；不支持 SMPTE division / format 2 / 未闭合音符 /
// 拍号冲突（fail-closed，不乱补）。

import (
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// MidiNote is one parsed note in the beats domain (quarter note = 1 beat).
type MidiNote struct {
	Pitch    int
	Start    float64
	Length   float64
	Velocity int
}

// MidiSummary is the deterministic summary the UI material card shows.
type MidiSummary struct {
	NoteCount     int
	DurationBeats float64
	TempoBPM      float64
	Division      int
}

// MidiTimeSig is one time signature row in the beats domain: Start counts
// beats from the beginning of the score (tick ÷ division); rows ascend and
// the first row always sits at beat 0.
type MidiTimeSig struct {
	Start       float64
	Numerator   int
	Denominator int
}

// midiTimeSigEvent is a raw 0x58 meta event in the tick domain (pre-merge).
type midiTimeSigEvent struct {
	tick        int64
	numerator   int
	denominator int
}

// midiMarkerEvent is a raw 0x06 marker meta event in the tick domain
// (pre-merge). SMF marker texts are free-form; only the
// pickupMarkerPrefix face is semantically relevant to this parser.
type midiMarkerEvent struct {
	tick int64
	text string
}

// pickupMarkerPrefix is the exact marker-text prefix the lesson materials
// use to declare a pickup (弱起) bar: one marker meta 0x06 at tick 0 whose
// text is `VIT_PICKUP_BEATS=<n>` (491 MATERIAL-PICKUP-GO-1 supervisor
// convention; no marker means no pickup).
const pickupMarkerPrefix = "VIT_PICKUP_BEATS="

// MidiDocument is a parsed .mid: note list plus summary and the ascending
// time signature table (0x58 events; single default {0,4,4} when the file
// declares none). PickupBeats is the VIT_PICKUP_BEATS= marker value (0 when
// the file declares no pickup).
type MidiDocument struct {
	Summary        MidiSummary
	Notes          []MidiNote
	TimeSignatures []MidiTimeSig
	PickupBeats    float64
}

// SummarizeMidi parses data and returns only the summary face.
func SummarizeMidi(data []byte) (MidiSummary, error) {
	doc, err := ParseMidi(data)
	if err != nil {
		return MidiSummary{}, err
	}
	return doc.Summary, nil
}

// ParseMidi parses a minimal SMF (format 0/1, metrical division) into notes
// sorted by (start, pitch), the deterministic summary, and the ascending
// time signature table.
func ParseMidi(data []byte) (*MidiDocument, error) {
	if len(data) < 14 || string(data[0:4]) != "MThd" {
		return nil, fmt.Errorf("SMF: 缺 MThd 头")
	}
	headerLen := int(binary.BigEndian.Uint32(data[4:8]))
	if headerLen < 6 || 8+headerLen > len(data) {
		return nil, fmt.Errorf("SMF: header 长度非法（%d）", headerLen)
	}
	format := binary.BigEndian.Uint16(data[8:10])
	division := int(binary.BigEndian.Uint16(data[12:14]))
	if format > 1 {
		return nil, fmt.Errorf("SMF: 不支持 format %d（只认 0/1）", format)
	}
	if division == 0 {
		return nil, fmt.Errorf("SMF: division=0")
	}
	if division&0x8000 != 0 {
		return nil, fmt.Errorf("SMF: 不支持 SMPTE division（0x%04x）", division)
	}

	pos := 8 + headerLen
	var notes []MidiNote
	tempoUSPerQN := int64(0)
	tracks := 0
	var trackTimeSigs [][]midiTimeSigEvent
	var trackMarkers [][]midiMarkerEvent
	for pos < len(data) {
		if pos+8 > len(data) {
			return nil, fmt.Errorf("SMF: chunk 头截断")
		}
		chunkType := string(data[pos : pos+4])
		chunkLen := int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
		pos += 8
		if chunkLen < 0 || pos+chunkLen > len(data) {
			return nil, fmt.Errorf("SMF: chunk %q 长度越界（%d）", chunkType, chunkLen)
		}
		body := data[pos : pos+chunkLen]
		pos += chunkLen
		if chunkType != "MTrk" {
			continue // 未知 chunk 跳过（SMF 规范允许）
		}
		tracks++
		trackNotes, trackTempo, trackSigs, trackPickupMarkers, err := parseMidiTrack(body, division)
		if err != nil {
			return nil, fmt.Errorf("SMF: 轨道 %d 解析失败: %w", tracks, err)
		}
		notes = append(notes, trackNotes...)
		trackTimeSigs = append(trackTimeSigs, trackSigs)
		trackMarkers = append(trackMarkers, trackPickupMarkers)
		if tempoUSPerQN == 0 && trackTempo != 0 {
			tempoUSPerQN = trackTempo
		}
	}
	if tracks == 0 {
		return nil, fmt.Errorf("SMF: 无 MTrk 轨道")
	}
	sort.SliceStable(notes, func(i, j int) bool {
		if notes[i].Start != notes[j].Start {
			return notes[i].Start < notes[j].Start
		}
		return notes[i].Pitch < notes[j].Pitch
	})
	duration := 0.0
	for _, note := range notes {
		if end := note.Start + note.Length; end > duration {
			duration = end
		}
	}
	tempoBPM := 120.0 // SMF 缺省（500000 µs/qn）直到 tempo meta 声明
	if tempoUSPerQN > 0 {
		tempoBPM = float64(60_000_000) / float64(tempoUSPerQN)
	}
	timeSignatures, err := mergeTrackTimeSignatures(trackTimeSigs, division)
	if err != nil {
		return nil, err
	}
	pickupBeats, err := mergeTrackPickupMarkers(trackMarkers)
	if err != nil {
		return nil, err
	}
	return &MidiDocument{
		Summary: MidiSummary{
			NoteCount:     len(notes),
			DurationBeats: duration,
			TempoBPM:      tempoBPM,
			Division:      division,
		},
		Notes:          notes,
		TimeSignatures: timeSignatures,
		PickupBeats:    pickupBeats,
	}, nil
}

// mergeTrackTimeSignatures merges per-track 0x58 event lists into the
// document time signature table. Each declaring track's sequence goes
// through mergeTimeSigEvents (same-position same-value repeats collapse;
// the first event not at beat 0 gets a 4/4 row prepended); format 1 tracks
// that both declare sequences must agree — any mismatch is fail-closed.
// Tracks without 0x58 events don't participate (conductor-track convention);
// a file with no 0x58 at all gets the single default {0,4,4}.
func mergeTrackTimeSignatures(trackEvents [][]midiTimeSigEvent, division int) ([]MidiTimeSig, error) {
	var reference []MidiTimeSig
	for i, events := range trackEvents {
		if len(events) == 0 {
			continue
		}
		merged, err := mergeTimeSigEvents(events, division)
		if err != nil {
			return nil, err
		}
		if reference == nil {
			reference = merged
			continue
		}
		if !timeSigSequencesEqual(reference, merged) {
			return nil, fmt.Errorf("SMF: format 1 多轨拍号序列不一致（%s，fail-closed）", timeSigMismatchText(reference, merged, i+1))
		}
	}
	if reference == nil {
		return []MidiTimeSig{{Start: 0, Numerator: 4, Denominator: 4}}, nil
	}
	return reference, nil
}

// mergeTimeSigEvents folds one track's in-order 0x58 events into the
// beats-domain table: numerator/denominator must fall in 1..64 (fail-closed
// otherwise), same-position same-value repeats merge into one row, and a
// same-position different value is an error naming the position and both
// values.
func mergeTimeSigEvents(events []midiTimeSigEvent, division int) ([]MidiTimeSig, error) {
	var out []MidiTimeSig
	for _, event := range events {
		if event.numerator < 1 || event.numerator > 64 {
			return nil, fmt.Errorf("SMF: tick %d 拍号分子越界（%d，只认 1..64，fail-closed）", event.tick, event.numerator)
		}
		if event.denominator < 1 || event.denominator > 64 {
			return nil, fmt.Errorf("SMF: tick %d 拍号分母越界（%d，只认 1..64，fail-closed）", event.tick, event.denominator)
		}
		start := float64(event.tick) / float64(division)
		if n := len(out); n > 0 && out[n-1].Start == start {
			if out[n-1].Numerator == event.numerator && out[n-1].Denominator == event.denominator {
				continue // 同位置同值：合并为一项
			}
			return nil, fmt.Errorf("SMF: tick %d（beat %g）同一位置出现两个不同拍号（%d/%d vs %d/%d，fail-closed）",
				event.tick, start, out[n-1].Numerator, out[n-1].Denominator, event.numerator, event.denominator)
		}
		out = append(out, MidiTimeSig{Start: start, Numerator: event.numerator, Denominator: event.denominator})
	}
	if len(out) == 0 || out[0].Start != 0 {
		out = append([]MidiTimeSig{{Start: 0, Numerator: 4, Denominator: 4}}, out...)
	}
	return out, nil
}

// timeSigSequencesEqual reports whether two beats-domain tables are identical.
func timeSigSequencesEqual(a, b []MidiTimeSig) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// timeSigMismatchText locates the first differing row between two disagreeing
// track sequences and renders the position plus both values.
func timeSigMismatchText(reference, other []MidiTimeSig, otherTrack int) string {
	for i := 0; i < len(reference) && i < len(other); i++ {
		if reference[i] != other[i] {
			return fmt.Sprintf("beat %g：track 1 = %d/%d，track %d = %d/%d",
				reference[i].Start, reference[i].Numerator, reference[i].Denominator,
				otherTrack, other[i].Numerator, other[i].Denominator)
		}
	}
	return fmt.Sprintf("track 1 = %d 项，track %d = %d 项", len(reference), otherTrack, len(other))
}

// mergeTrackPickupMarkers folds the per-track 0x06 marker lists into the
// document pickup beats (0 when the file carries no VIT_PICKUP_BEATS=
// marker). Fail-closed (card 491): a prefixed marker outside tick 0, a
// value that is not a finite non-negative number, or two prefixed markers
// disagreeing on the value are all errors naming position and raw text;
// same-value repeats collapse (same-position same-value convention as the
// 0x58 table) and marker texts without the prefix are ignored.
func mergeTrackPickupMarkers(trackEvents [][]midiMarkerEvent) (float64, error) {
	pickup := 0.0
	seen := false
	for _, events := range trackEvents {
		for _, event := range events {
			text, ok := strings.CutPrefix(event.text, pickupMarkerPrefix)
			if !ok {
				continue // 与弱起前缀无关的 marker 文本原样忽略
			}
			if event.tick != 0 {
				return 0, fmt.Errorf("SMF: 弱起 marker 出现在 tick %d（只认 tick 0，fail-closed）：%q", event.tick, event.text)
			}
			value, err := parsePickupBeatsValue(text)
			if err != nil {
				return 0, fmt.Errorf("SMF: tick 0 弱起 marker 非法（%q，fail-closed）：%v", event.text, err)
			}
			if seen && value != pickup {
				return 0, fmt.Errorf("SMF: tick 0 弱起 marker 值不一致（%g vs %g，fail-closed）", pickup, value)
			}
			pickup, seen = value, true
		}
	}
	return pickup, nil
}

// parsePickupBeatsValue parses the text after the VIT_PICKUP_BEATS= prefix:
// it must denote a finite non-negative number of beats.
func parsePickupBeatsValue(text string) (float64, error) {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("数值 %q 不是有限非负数: %w", text, err)
	}
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return 0, fmt.Errorf("数值 %q 不是有限非负数", text)
	}
	return value, nil
}

// parseMidiTrack 解析单个 MTrk body；返回 notes（beats 域）、首个 tempo
// meta（µs/qn，无则 0）、按顺序记录的 0x58 时间签名事件（tick 域，未合并）
// 与按顺序记录的 0x06 marker 事件（tick 域，文本未过滤）。
func parseMidiTrack(body []byte, division int) ([]MidiNote, int64, []midiTimeSigEvent, []midiMarkerEvent, error) {
	pos := 0
	tick := int64(0)
	var runningStatus byte
	tempoUSPerQN := int64(0)
	var timeSigs []midiTimeSigEvent
	var markers []midiMarkerEvent
	type openNote struct {
		startTick int64
		velocity  int
	}
	open := map[[2]int]openNote{} // (channel, pitch) -> open note
	notes := make([]MidiNote, 0, 32)

	readVLQ := func() (int64, error) {
		var value int64
		for i := 0; i < 4; i++ {
			if pos >= len(body) {
				return 0, fmt.Errorf("VLQ 截断")
			}
			b := body[pos]
			pos++
			value = (value << 7) | int64(b&0x7F)
			if b&0x80 == 0 {
				return value, nil
			}
		}
		return 0, fmt.Errorf("VLQ 超过 4 字节")
	}

	closeNote := func(channel, pitch int, endTick int64, velocity int) {
		key := [2]int{channel, pitch}
		if opened, ok := open[key]; ok {
			lengthTicks := endTick - opened.startTick
			if lengthTicks < 0 {
				lengthTicks = 0
			}
			notes = append(notes, MidiNote{
				Pitch:    pitch,
				Start:    float64(opened.startTick) / float64(division),
				Length:   float64(lengthTicks) / float64(division),
				Velocity: opened.velocity,
			})
			delete(open, key)
		}
	}

	for pos < len(body) {
		delta, err := readVLQ()
		if err != nil {
			return nil, 0, nil, nil, err
		}
		tick += delta
		if pos >= len(body) {
			return nil, 0, nil, nil, fmt.Errorf("事件状态字节截断")
		}
		statusByte := body[pos]
		if statusByte&0x80 != 0 {
			runningStatus = statusByte
			pos++
		} else if runningStatus == 0 {
			return nil, 0, nil, nil, fmt.Errorf("running status 前缺状态字节")
		}
		status := runningStatus
		switch {
		case status == 0xFF: // meta：type byte + VLQ length + data
			if pos >= len(body) {
				return nil, 0, nil, nil, fmt.Errorf("meta 事件截断")
			}
			metaType := body[pos]
			pos++
			metaLen, err := readVLQ()
			if err != nil {
				return nil, 0, nil, nil, err
			}
			if metaLen < 0 || pos+int(metaLen) > len(body) {
				return nil, 0, nil, nil, fmt.Errorf("meta 数据越界（type 0x%02x）", metaType)
			}
			if metaType == 0x51 && metaLen == 3 {
				tempoUSPerQN = int64(body[pos])<<16 | int64(body[pos+1])<<8 | int64(body[pos+2])
			}
			if metaType == 0x58 && metaLen == 4 {
				timeSigs = append(timeSigs, midiTimeSigEvent{
					tick:        tick,
					numerator:   int(body[pos]),
					denominator: 1 << uint(body[pos+1]),
				})
			}
			if metaType == 0x06 {
				markers = append(markers, midiMarkerEvent{tick: tick, text: string(body[pos : pos+int(metaLen)])})
			}
			pos += int(metaLen)
		case status == 0xF0 || status == 0xF7: // SysEx：VLQ length + data，跳过
			length, err := readVLQ()
			if err != nil {
				return nil, 0, nil, nil, err
			}
			if length < 0 || pos+int(length) > len(body) {
				return nil, 0, nil, nil, fmt.Errorf("SysEx 数据越界")
			}
			pos += int(length)
		case status&0xF0 == 0x90: // note on
			if pos+2 > len(body) {
				return nil, 0, nil, nil, fmt.Errorf("note on 数据截断")
			}
			pitch := int(body[pos])
			velocity := int(body[pos+1])
			pos += 2
			channel := int(status & 0x0F)
			if velocity == 0 {
				closeNote(channel, pitch, tick, velocity)
			} else if _, dup := open[[2]int{channel, pitch}]; dup {
				return nil, 0, nil, nil, fmt.Errorf("同一音符重复开启（channel %d pitch %d）", channel, pitch)
			} else {
				open[[2]int{channel, pitch}] = openNote{startTick: tick, velocity: velocity}
			}
		case status&0xF0 == 0x80: // note off
			if pos+2 > len(body) {
				return nil, 0, nil, nil, fmt.Errorf("note off 数据截断")
			}
			pitch := int(body[pos])
			pos += 2
			closeNote(int(status&0x0F), pitch, tick, 0)
		case status&0xF0 == 0xA0 || status&0xF0 == 0xB0 || status&0xF0 == 0xE0: // 2 数据字节
			if pos+2 > len(body) {
				return nil, 0, nil, nil, fmt.Errorf("通道事件数据截断（status 0x%02x）", status)
			}
			pos += 2
		case status&0xF0 == 0xC0 || status&0xF0 == 0xD0: // 1 数据字节
			if pos+1 > len(body) {
				return nil, 0, nil, nil, fmt.Errorf("通道事件数据截断（status 0x%02x）", status)
			}
			pos++
		default:
			return nil, 0, nil, nil, fmt.Errorf("不支持的状态字节 0x%02x", status)
		}
	}
	if len(open) > 0 {
		return nil, 0, nil, nil, fmt.Errorf("%d 个音符未闭合（fail-closed）", len(open))
	}
	return notes, tempoUSPerQN, timeSigs, markers, nil
}
