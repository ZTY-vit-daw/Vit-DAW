package srcpreset

import (
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// TranscriptParam is one named parameter from the preset's <parameters>
// section. Type mirrors Surge's stream type attribute (0 = int-like state,
// 2 = continuous); Value is parsed leniently so a torn value surfaces as a
// warning instead of a hard error.
type TranscriptParam struct {
	Name  string  `json:"name"`
	Type  int     `json:"type"`
	Value float64 `json:"value"`
}

// TranscriptMeta is the preset's <meta> identity.
type TranscriptMeta struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Author   string `json:"author"`
}

// PresetTranscript is the typed, read-only content model of one vendor .fxp
// preset. It carries everything the transcription loading path needs (named
// parameters with typed values) plus honest markers for the parts that
// cannot travel through the parameter surface (wavetable blobs).
type PresetTranscript struct {
	SourcePath       string           `json:"source_path"`
	FileSize         int64            `json:"file_size"`
	HeaderOK         bool             `json:"header_ok"`
	Meta             TranscriptMeta   `json:"meta"`
	Params           []TranscriptParam `json:"params"`
	HasStepSequences bool             `json:"has_step_sequences"`
	// StepSequenceEntries counts child elements inside <stepsequences>.
	// Non-zero means the preset carries step-sequencer modulation that does
	// NOT travel through the parameter surface (honest capture gap — the
	// device must register it, the probe may still adopt the preset only
	// with the gap declared).
	StepSequenceEntries int  `json:"step_sequence_entries"`
	CustomController    int  `json:"custom_controller_entries"`
	WavetableRisk       bool `json:"wavetable_risk"`
	Warnings            []string `json:"warnings"`
}

// ParamIndex builds a name→param lookup for the bridge.
func (t *PresetTranscript) ParamIndex() map[string]TranscriptParam {
	out := make(map[string]TranscriptParam, len(t.Params))
	for _, p := range t.Params {
		out[p.Name] = p
	}
	return out
}

var wavetableNameRe = regexp.MustCompile(`(?i)wavetable|_wt_|osc[0-9]+_frame|wt_frame`)

// ParsePresetFile reads and parses one .fxp preset file.
func ParsePresetFile(path string) (*PresetTranscript, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read preset %q: %w", path, err)
	}
	t, err := ParsePresetBytes(path, data)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// ParsePresetBytes parses .fxp content (kept exported for tests and the CLI).
//
// Layout verified against the factory library (459 STATE-DECODE-FINDINGS §4
// and 384 leg-E §3): "CcnK" at 0, "FPCh" at 8, VST fxID "cjs3" at 12, then a
// "sub3" chunk whose first four bytes are the tag and the next four the XML
// size; the patch XML follows after the sub3 header, wavetable data after the
// XML.
func ParsePresetBytes(path string, data []byte) (*PresetTranscript, error) {
	t := &PresetTranscript{SourcePath: path, FileSize: int64(len(data))}

	if len(data) < 12 || string(data[0:4]) != "CcnK" || string(data[8:12]) != "FPCh" {
		return nil, fmt.Errorf("preset %q: missing CcnK/FPCh chunk preset header", path)
	}
	t.HeaderOK = true

	sub3 := strings.Index(string(data[:min(len(data), 4096)]), "sub3")
	if sub3 < 0 {
		return nil, fmt.Errorf("preset %q: sub3 chunk tag not found in preset head", path)
	}
	if sub3+8 > len(data) {
		return nil, fmt.Errorf("preset %q: sub3 chunk header truncated", path)
	}
	xmlSize := int(binary.LittleEndian.Uint32(data[sub3+4 : sub3+8]))
	if xmlSize <= 0 || xmlSize > len(data) {
		return nil, fmt.Errorf("preset %q: implausible xml size %d (file %d bytes)", path, xmlSize, len(data))
	}
	xmlStart := strings.Index(string(data[sub3:min(sub3+256, len(data))]), "<?xml")
	if xmlStart < 0 {
		return nil, fmt.Errorf("preset %q: XML declaration not found after sub3 header", path)
	}
	xmlStart += sub3
	xmlEnd := xmlStart + xmlSize
	if xmlEnd > len(data) {
		xmlEnd = len(data)
		t.Warnings = append(t.Warnings, "xml_size_clamped_to_file")
	}

	if err := parsePatchXML(t, data[xmlStart:xmlEnd]); err != nil {
		return nil, fmt.Errorf("preset %q: patch XML parse: %w", path, err)
	}

	if len(t.Params) == 0 {
		return nil, fmt.Errorf("preset %q: zero <parameters> entries — not a usable patch transcript", path)
	}

	// Wavetable honesty: anything that names wavetable storage in the XML
	// means part of the sound lives outside the parameter surface.
	for _, p := range t.Params {
		if wavetableNameRe.MatchString(p.Name) {
			t.WavetableRisk = true
			break
		}
	}
	if t.WavetableRisk {
		t.Warnings = append(t.Warnings, "wavetable_risk: preset references wavetable storage; wt blob does not travel through the parameter surface")
	}
	return t, nil
}

// xmlParam captures one flat <parameters> child element with its attributes.
type xmlParam struct {
	Name  string
	Type  string
	Value string
}

// metaShell maps the <meta> element attributes.
type metaShell struct {
	Name     string `xml:"name,attr"`
	Category string `xml:"category,attr"`
	Author   string `xml:"author,attr"`
}

func parsePatchXML(t *PresetTranscript, doc []byte) error {
	decoder := xml.NewDecoder(strings.NewReader(string(doc)))
	decoder.Strict = false
	// The patch XML is self-contained vendor-generated UTF-8 with no external
	// entities.

	inParameters := false
	inStepSeq := false
	seenMeta := false
	var meta metaShell
	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch tv := tok.(type) {
		case xml.StartElement:
			switch {
			case tv.Name.Local == "meta":
				if err := decoder.DecodeElement(&meta, &tv); err != nil {
					return fmt.Errorf("meta decode: %w", err)
				}
				seenMeta = true
			case tv.Name.Local == "parameters":
				inParameters = true
			case tv.Name.Local == "stepsequences":
				t.HasStepSequences = true
				inStepSeq = true
			case tv.Name.Local == "customcontroller":
				t.CustomController++
			case inParameters:
				pending := xmlParam{Name: tv.Name.Local}
				for _, attr := range tv.Attr {
					switch attr.Name.Local {
					case "type":
						pending.Type = attr.Value
					case "value":
						pending.Value = attr.Value
					}
				}
				// Self-closing or not: consume the element fully so the
				// parser stays aligned.
				shim := struct{}{}
				if err := decoder.DecodeElement(&shim, &tv); err != nil {
					return fmt.Errorf("param decode %q: %w", pending.Name, err)
				}
				tp := TranscriptParam{Name: pending.Name}
				if pending.Type != "" {
					n, convErr := strconv.Atoi(pending.Type)
					if convErr != nil {
						t.Warnings = append(t.Warnings, "param "+pending.Name+": non-numeric type attr "+pending.Type)
					}
					tp.Type = n
				}
				if pending.Value != "" {
					v, convErr := strconv.ParseFloat(pending.Value, 64)
					if convErr != nil {
						t.Warnings = append(t.Warnings, "param "+pending.Name+": non-numeric value "+pending.Value)
					}
					tp.Value = v
				}
				t.Params = append(t.Params, tp)
			case inStepSeq:
				t.StepSequenceEntries++
			}
		case xml.EndElement:
			switch tv.Name.Local {
			case "parameters":
				inParameters = false
			case "stepsequences":
				inStepSeq = false
			}
		}
	}
	if seenMeta {
		t.Meta = TranscriptMeta(meta)
	}
	return nil
}
