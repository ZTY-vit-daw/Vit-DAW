package srcpreset

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// The 384 leg-E outer state encoding (re-verified by the 459 decode
// experiment): "<size>.<JUCE MemoryBlock custom base64>", alphabet '.'=0,
// MSB-first 6-bit groups. This is the ONLY encoding that may enter the
// template asset states directory, so ingest verifies the full decode +
// re-encode roundtrip before a kernel-captured blob is accepted.
const juceBase64Alphabet = ".ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+"

// DecodeStateAttr splits and decodes a state attribute string.
func DecodeStateAttr(text string) (declared int, decoded []byte, err error) {
	text = strings.TrimSpace(text)
	dot := strings.Index(text, ".")
	if dot <= 0 {
		return 0, nil, fmt.Errorf("state attr: missing <size>. prefix")
	}
	declared, err = parseInt(text[:dot])
	if err != nil {
		return 0, nil, fmt.Errorf("state attr: bad size prefix %q: %w", text[:dot], err)
	}
	body := text[dot+1:]
	acc, bits := 0, 0
	out := make([]byte, 0, declared)
	for i := 0; i < len(body); i++ {
		v := strings.IndexRune(juceBase64Alphabet, rune(body[i]))
		if v < 0 {
			return 0, nil, fmt.Errorf("state attr: invalid base64 char %q at %d", body[i], i)
		}
		acc = acc<<6 | v
		bits += 6
		if bits >= 8 {
			bits -= 8
			out = append(out, byte(acc>>bits))
		}
	}
	if len(out) != declared {
		return 0, nil, fmt.Errorf("state attr: declared %d bytes, decoded %d", declared, len(out))
	}
	return declared, out, nil
}

// EncodeStateAttr re-encodes decoded state bytes into the attribute form.
// Roundtrip identity (EncodeStateAttr(DecodeStateAttr(x)) == x) is the ingest
// gate.
func EncodeStateAttr(decoded []byte) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%d.", len(decoded)))
	acc, bits := 0, 0
	for _, x := range decoded {
		acc = acc<<8 | int(x)
		bits += 8
		for bits >= 6 {
			bits -= 6
			b.WriteByte(juceBase64Alphabet[(acc>>bits)&0x3F])
		}
	}
	if bits > 0 {
		b.WriteByte(juceBase64Alphabet[(acc<<(6-bits))&0x3F])
	}
	return b.String()
}

// IngestReport is the typed result of the state ingest gate.
type IngestReport struct {
	SourceFile    string `json:"source_file"`
	DeclaredBytes int    `json:"declared_bytes"`
	SHA256        string `json:"sha256"`
	RoundTripOK   bool   `json:"roundtrip_ok"`
	Acceptable    bool   `json:"acceptable"`
	Detail        string `json:"detail,omitempty"`
}

// IngestStateAttr verifies one kernel-captured state attribute string for
// template ingestion: decode must succeed with the exact declared size and
// the re-encode must be byte-identical. A blob that fails any check is
// unacceptable (the device must not write it into the template states
// directory — fail-honest, no repair attempts).
func IngestStateAttr(sourceFile, stateAttr string) IngestReport {
	declared, decoded, err := DecodeStateAttr(stateAttr)
	if err != nil {
		return IngestReport{SourceFile: sourceFile, Acceptable: false, Detail: err.Error()}
	}
	re := EncodeStateAttr(decoded)
	if re != strings.TrimSpace(stateAttr) {
		return IngestReport{
			SourceFile:    sourceFile,
			DeclaredBytes: declared,
			RoundTripOK:   false,
			Acceptable:    false,
			Detail:        "re-encode differs from source attr",
		}
	}
	sum := sha256.Sum256(decoded)
	return IngestReport{
		SourceFile:    sourceFile,
		DeclaredBytes: declared,
		SHA256:        hex.EncodeToString(sum[:]),
		RoundTripOK:   true,
		Acceptable:    true,
	}
}

// StateProvenance is the manifest provenance note the device must write next
// to an ingested state (384 manifest state_provenance discipline: capture
// path + identity anchors, no silent swaps).
func StateProvenance(candidate Candidate, report IngestReport, captureRun string) string {
	return fmt.Sprintf(
		"459 真栈转写采集（kernel save→sidecar 提取）：候选=%s/%s family=%s fxp=%s；state sha256=%s（%d 字节，JUCE 外层回环亲证）；采集 run=%s；探针出声证活后固化",
		candidate.Category, candidate.Name, candidate.Family, candidate.Path,
		report.SHA256, report.DeclaredBytes, captureRun,
	)
}

func parseInt(s string) (int, error) {
	n := 0
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("non-digit %q", c)
		}
		n = n*10 + int(c-'0')
		if n > 1<<30 {
			return 0, fmt.Errorf("size overflow")
		}
	}
	return n, nil
}
