package lessonrender

// 渲染产物（wav）解码与 NON-SILENCE 判定（契约 §2.2；阈值=513 同参：
// lesson_render_materials.py:87-88 NON_SILENCE_THRESHOLD=500 / RMS=20.0，
// int16 满幅域）。24-bit 产物按比例折算到 int16 域后用同一阈值（有符号
// 满幅对齐），保证跨位深判定口径一致。

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
)

// NonSilencePeakThreshold / NonSilenceRMSThreshold 是 NON-SILENCE 判定阈值
// （int16 域；513 同参）。
const (
	NonSilencePeakThreshold = 500.0
	NonSilenceRMSThreshold  = 20.0
)

// WavStats 是渲染产物统计（NON-SILENCE 判定 + 时长披露位）。
type WavStats struct {
	PeakAbs         float64
	RMSAbs          float64
	DurationSeconds float64
	Channels        int
	SampleRate      int
	BitsPerSample   int
}

// decodeWavStats 解析 RIFF/wave PCM 文件并计算统计。仅支持 PCM（格式码 1）；
// 非 PCM/截断/零样本=如实报错（不静默）。
func decodeWavStats(path string) (WavStats, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return WavStats{}, fmt.Errorf("wav read: %w", err)
	}
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return WavStats{}, fmt.Errorf("wav: not a RIFF/WAVE file")
	}
	var (
		fmtFound    bool
		audioFormat uint16
		channels    int
		sampleRate  int
		bits        int
		dataOffset  = -1
		dataLen     int
	)
	pos := 12
	for pos+8 <= len(data) {
		id := string(data[pos : pos+4])
		size := int(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		body := pos + 8
		if body+size > len(data) {
			size = len(data) - body // 截断容错：按实际可读长度取
		}
		switch id {
		case "fmt ":
			if size < 16 {
				return WavStats{}, fmt.Errorf("wav: fmt chunk too small")
			}
			audioFormat = binary.LittleEndian.Uint16(data[body : body+2])
			channels = int(binary.LittleEndian.Uint16(data[body+2 : body+4]))
			sampleRate = int(binary.LittleEndian.Uint32(data[body+4 : body+8]))
			bits = int(binary.LittleEndian.Uint16(data[body+14 : body+16]))
			fmtFound = true
		case "data":
			dataOffset = body
			dataLen = size
		}
		pos = body + size
		if size%2 == 1 {
			pos++ // RIFF 字对齐
		}
	}
	if !fmtFound || dataOffset < 0 {
		return WavStats{}, fmt.Errorf("wav: missing fmt/data chunk")
	}
	if audioFormat != 1 {
		return WavStats{}, fmt.Errorf("wav: unsupported format code %d (PCM only)", audioFormat)
	}
	if channels <= 0 || bits != 16 && bits != 24 || sampleRate <= 0 {
		return WavStats{}, fmt.Errorf("wav: unsupported layout channels=%d bits=%d rate=%d", channels, bits, sampleRate)
	}
	bytesPerSample := bits / 8
	frameBytes := bytesPerSample * channels
	if dataLen <= 0 || dataLen%frameBytes != 0 && dataLen < frameBytes {
		// 允许最后半帧截断（渲染器写盘时序），按整帧数取。
		dataLen = dataLen - dataLen%frameBytes
	}
	if dataLen <= 0 {
		return WavStats{}, fmt.Errorf("wav: no samples")
	}
	scale := 1.0
	if bits == 24 {
		scale = 32768.0 / 8388608.0 // 24→int16 满幅域（阈值口径统一）
	}
	var peak, sumSquares float64
	frames := dataLen / frameBytes
	for f := 0; f < frames; f++ {
		base := dataOffset + f*frameBytes
		for c := 0; c < channels; c++ {
			off := base + c*bytesPerSample
			var sample float64
			if bits == 16 {
				sample = float64(int16(binary.LittleEndian.Uint16(data[off : off+2])))
			} else {
				v := uint32(data[off]) | uint32(data[off+1])<<8 | uint32(data[off+2])<<16
				if v&0x800000 != 0 {
					v |= 0xFF000000
				}
				sample = float64(int32(v)) * scale
			}
			abs := math.Abs(sample)
			if abs > peak {
				peak = abs
			}
			sumSquares += sample * sample
		}
	}
	rms := math.Sqrt(sumSquares / float64(frames*channels))
	return WavStats{
		PeakAbs:         peak,
		RMSAbs:          rms,
		DurationSeconds: float64(frames) / float64(sampleRate),
		Channels:        channels,
		SampleRate:      sampleRate,
		BitsPerSample:   bits,
	}, nil
}

// isSilent 应用 513 同参阈值（NON-SILENCE 判定）。
func isSilent(s WavStats) bool {
	return s.PeakAbs <= NonSilencePeakThreshold || s.RMSAbs <= NonSilenceRMSThreshold
}
