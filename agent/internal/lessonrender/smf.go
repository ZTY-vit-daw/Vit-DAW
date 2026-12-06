package lessonrender

// render_src.mid SMF 构造（契约 §2.2：答题轨实读副本 → import_midi_to_track
// 的渲染源取证件）。format 0 / PPQ 480 / 纯音符事件（无 tempo/拍号 meta——
// 工程的拍号与速度归 A2 预置面与 TempoReader 权威，渲染源不得携带会改变
// 工程 music_context 的元事件；时长由 clip 音符跨度决定）。
//
// 速度语义：音符已在拍域，tick=beats×PPQ；velocity 固定 100（mf）——快照
// 形态无 velocity 域，固定值是显式配方常数（384/513 同为固定配方思路）。

import (
	"encoding/binary"
	"fmt"
	"sort"

	"vit-daw-agent/internal/lessonrun"
)

// SMFPPQ 是渲染源 SMF 的 tick 分辨率。
const SMFPPQ = 480

// SMFVelocity 是渲染源音符的固定力度。
const SMFVelocity = 100

type smfEvent struct {
	tick  int64
	bytes []byte // 不含 delta 的 MIDI 事件字节（0x9n/0x8n）
	order int    // 同 tick 稳定序（note off 先于 note on——避免相邻音粘连）
}

// buildSMF 把拍域音符编成 format 0 SMF 字节流。
func buildSMF(notes []lessonrun.SnapNote) ([]byte, error) {
	if len(notes) == 0 {
		return nil, fmt.Errorf("smf: no notes to encode")
	}
	events := make([]smfEvent, 0, len(notes)*2)
	for _, n := range notes {
		if n.Duration <= 0 {
			return nil, fmt.Errorf("smf: note at beat %g has non-positive duration %g", n.Start, n.Duration)
		}
		if n.Pitch < 0 || n.Pitch > 127 {
			return nil, fmt.Errorf("smf: pitch %d out of MIDI range", n.Pitch)
		}
		startTick := int64(n.Start*SMFPPQ + 0.5)
		endTick := int64((n.Start+n.Duration)*SMFPPQ + 0.5)
		if endTick <= startTick {
			endTick = startTick + 1
		}
		status := byte(0x90 | (n.Pitch & 0x0F)) // channel 0
		events = append(events, smfEvent{tick: endTick, bytes: []byte{status & 0x8F, byte(n.Pitch), 0x40}, order: 0})
		events = append(events, smfEvent{tick: startTick, bytes: []byte{status, byte(n.Pitch), SMFVelocity}, order: 1})
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].tick != events[j].tick {
			return events[i].tick < events[j].tick
		}
		return events[i].order < events[j].order
	})

	track := make([]byte, 0, 64)
	var last int64
	for _, ev := range events {
		track = appendVarint(track, uint32(ev.tick-last))
		last = ev.tick
		track = append(track, ev.bytes...)
	}
	track = append(track, 0x00, 0xFF, 0x2F, 0x00) // end of track

	header := make([]byte, 0, 14)
	header = append(header, 'M', 'T', 'h', 'd')
	header = binary.BigEndian.AppendUint32(header, 6)
	header = binary.BigEndian.AppendUint16(header, 0) // format 0
	header = binary.BigEndian.AppendUint16(header, 1) // one track
	header = binary.BigEndian.AppendUint16(header, SMFPPQ)

	out := make([]byte, 0, len(header)+8+len(track))
	out = append(out, header...)
	out = append(out, 'M', 'T', 'r', 'k')
	out = binary.BigEndian.AppendUint32(out, uint32(len(track)))
	out = append(out, track...)
	return out, nil
}

func appendVarint(b []byte, v uint32) []byte {
	if v < 0x80 {
		return append(b, byte(v))
	}
	var buf [4]byte
	n := len(buf)
	for {
		n--
		buf[n] = byte(v & 0x7F)
		v >>= 7
		if v == 0 {
			break
		}
	}
	for i := n; i < len(buf); i++ {
		if i < len(buf)-1 {
			buf[i] |= 0x80
		}
		b = append(b, buf[i])
	}
	return b
}

// parseSMFNotes 解析 format 0 SMF 的音符（拍域）——渲染保真审计与测试 fake
// 共用（内核回读对账的字节级对照面）。
func parseSMFNotes(data []byte) ([]lessonrun.SnapNote, error) {
	if len(data) < 14 || string(data[0:4]) != "MThd" {
		return nil, fmt.Errorf("smf: bad header")
	}
	ntrks := int(binary.BigEndian.Uint16(data[10:12]))
	ppq := int(binary.BigEndian.Uint16(data[12:14]))
	if ppq <= 0 {
		return nil, fmt.Errorf("smf: bad division %d", ppq)
	}
	pos := 14
	var notes []lessonrun.SnapNote
	var runningStatus byte
	for t := 0; t < ntrks && pos+8 <= len(data); t++ {
		if string(data[pos:pos+4]) != "MTrk" {
			return nil, fmt.Errorf("smf: track %d missing MTrk", t)
		}
		length := int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
		end := pos + 8 + length
		if end > len(data) {
			return nil, fmt.Errorf("smf: track %d truncated", t)
		}
		cur := pos + 8
		var tick int64
		var openNotes map[byte]lessonrun.SnapNote // keyed by pitch+channel byte
		openNotes = map[byte]lessonrun.SnapNote{}
		for cur < end {
			delta, next, err := readVarint(data, cur, end)
			if err != nil {
				return nil, err
			}
			tick += int64(delta)
			cur = next
			if cur >= end {
				break
			}
			status := data[cur]
			if status < 0x80 {
				status = runningStatus
			} else {
				cur++
				if status < 0xF0 {
					runningStatus = status
				}
			}
			switch status & 0xF0 {
			case 0x90:
				if cur+2 > end {
					return nil, fmt.Errorf("smf: truncated note on")
				}
				pitch := data[cur]
				vel := data[cur+1]
				cur += 2
				if vel > 0 {
					openNotes[pitch] = lessonrun.SnapNote{Start: float64(tick) / float64(ppq), Pitch: int(pitch)}
				} else {
					if n, ok := openNotes[pitch]; ok {
						n.Duration = float64(tick)/float64(ppq) - n.Start
						notes = append(notes, n)
						delete(openNotes, pitch)
					}
				}
			case 0x80:
				if cur+2 > end {
					return nil, fmt.Errorf("smf: truncated note off")
				}
				pitch := data[cur]
				cur += 2
				if n, ok := openNotes[pitch]; ok {
					n.Duration = float64(tick)/float64(ppq) - n.Start
					notes = append(notes, n)
					delete(openNotes, pitch)
				}
			case 0xF0:
				// meta/sysex：跳过长度域与载荷。
				if cur >= end {
					return nil, fmt.Errorf("smf: truncated meta")
				}
				if data[cur] == 0xFF {
					cur++
				}
				metaLen, next, err := readVarint(data, cur, end)
				if err != nil {
					return nil, err
				}
				cur = next + int(metaLen)
			default:
				if cur+2 > end {
					return nil, fmt.Errorf("smf: truncated channel event")
				}
				cur += 2
			}
		}
		pos = end
	}
	sort.SliceStable(notes, func(i, j int) bool {
		if notes[i].Start != notes[j].Start {
			return notes[i].Start < notes[j].Start
		}
		return notes[i].Pitch < notes[j].Pitch
	})
	return notes, nil
}

func readVarint(data []byte, cur, end int) (uint32, int, error) {
	var v uint32
	for i := 0; i < 4; i++ {
		if cur >= end {
			return 0, cur, fmt.Errorf("smf: truncated varint")
		}
		b := data[cur]
		cur++
		v = v<<7 | uint32(b&0x7F)
		if b&0x80 == 0 {
			return v, cur, nil
		}
	}
	return 0, cur, fmt.Errorf("smf: varint too long")
}
