package pluginstate

// 613-C INSTRUMENT-WIRING-1 黄金测试：对拍 613 lead 真栈工件
// （coord/runs/613-INSTRUMENT-PLUGIN-SELECTION-1/lead-renders/*.crafted.*.xml）的
// 插件 state 属性。
//
// 口径（卡「零栈黄金测试」节）：
//   - 解码 → 原样重编码逐字符相同；
//   - 补丁后仅 soundFont/path 与两个长度字段（fxBank byteSize / content.data.size）
//     变化，VstW/CcnK/JUCEPrivateData 尾逐字节保留；
//   - 任一已补丁状态把路径改回空串再改成原路径 = 原串；
//   - 乱码 / 非 JUCE base64 / 布局不符 → 错误且不含状态块内容。
//
// 本文件只读仓库工件；任何落盘一律 t.TempDir()（§10 纪律）。

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// referenceRenders 是 613 lead 真栈参考工件目录（仓库内只读）。
const referenceRenders = "../../../coord/runs/613-INSTRUMENT-PLUGIN-SELECTION-1/lead-renders"

// craftedReference 是 lead 用内核真实状态补丁后保存的明文工程。
type craftedReference struct {
	Name string
}

// craftedReferences 覆盖卡面点名的 doremi 与 drums-rock 两份 crafted 工程
// （lead 报告确认同批 8 份 state 属性一致，另加一份 dongfang 作交叉对拍）。
var craftedReferences = []craftedReference{
	{Name: "probe_full.crafted.doremi.xml"},
	{Name: "probe_full_drums.crafted.drums-rock.xml"},
	{Name: "probe_full.crafted.dongfang.xml"},
}

var stateAttrPattern = regexp.MustCompile(`\bstate="([^"]*)"`)

// readCraftedStateAttr 从 lead 工件里取出插件 state 属性原串。
func readCraftedStateAttr(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(referenceRenders, name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 613 参考工件 %s 失败（黄金测试不得 skip）: %v", path, err)
	}
	match := stateAttrPattern.FindSubmatch(data)
	if match == nil {
		t.Fatalf("参考工件 %s 没有插件 state 属性", name)
	}
	return string(match[1])
}

// TestCraftedStateJUCEBase64RoundTrip：解码 → 原样重编码逐字符相同。
func TestCraftedStateJUCEBase64RoundTrip(t *testing.T) {
	for _, ref := range craftedReferences {
		t.Run(ref.Name, func(t *testing.T) {
			attr := readCraftedStateAttr(t, ref.Name)
			if attr == "" {
				t.Fatalf("state 属性为空")
			}
			decoded, err := DecodeJUCEBase64(attr)
			if err != nil {
				t.Fatalf("解码真实 state 失败: %v", err)
			}
			if len(decoded) == 0 {
				t.Fatalf("解码结果为空")
			}
			if got := EncodeJUCEBase64(decoded); got != attr {
				t.Fatalf("解码→重编码与原 state 不一致（decoded=%d bytes）", len(decoded))
			}
		})
	}
}

// TestCraftedStateLayout：SplitEngineState 认出 613 报告 §3 的四层布局与两个
// fxBank 长度字段，并能读出 soundFont/path。
func TestCraftedStateLayout(t *testing.T) {
	for _, ref := range craftedReferences {
		t.Run(ref.Name, func(t *testing.T) {
			attr := readCraftedStateAttr(t, ref.Name)
			state, err := SplitEngineState(attr)
			if err != nil {
				t.Fatalf("SplitEngineState: %v", err)
			}
			if string(state.OuterMagic[:]) != "VC2!" {
				t.Fatalf("外层 copyXmlToBinary 魔数=%q（期望 VC2!）", state.OuterMagic)
			}
			payload := state.Payload
			if string(payload[:4]) != "VstW" || string(payload[16:20]) != "CcnK" {
				t.Fatalf("VST2 兼容包装器头不符: %q", payload[:20])
			}
			chunk := payload[chunkOffset:]
			if state.ContentDataSize != uint32(len(chunk)) {
				t.Fatalf("content.data.size=%d，期望 chunk 长度 %d", state.ContentDataSize, len(chunk))
			}
			wantByteSize := uint32(chunkOffset - byteSizeFieldOffset - 4 + len(chunk))
			if state.ByteSizeField != wantByteSize {
				t.Fatalf("fxBank byteSize=%d，期望 %d", state.ByteSizeField, wantByteSize)
			}
			inner := string(state.InnerXML)
			if !strings.Contains(inner, "<MYPLUGINSETTINGS>") {
				t.Fatalf("插件 XML 缺 MYPLUGINSETTINGS 根")
			}
			if !strings.Contains(string(state.Trailer), "JUCEPrivateData") {
				t.Fatalf("chunk 尾缺 JUCEPrivateData")
			}
			path, err := SoundFontPath(attr)
			if err != nil {
				t.Fatalf("SoundFontPath: %v", err)
			}
			if !strings.Contains(inner, `path="`+path+`"`) {
				t.Fatalf("读出的 soundFont/path=%q 未出现在插件 XML", path)
			}
		})
	}
}

// TestPatchSoundFontPathGolden：补丁只改 soundFont/path，两个长度字段同步，
// VstW/CcnK/JUCEPrivateData 尾与其它字节保留。
func TestPatchSoundFontPathGolden(t *testing.T) {
	attr := readCraftedStateAttr(t, "probe_full.crafted.doremi.xml")
	before, err := SplitEngineState(attr)
	if err != nil {
		t.Fatalf("SplitEngineState(before): %v", err)
	}
	originalPath, err := SoundFontPath(attr)
	if err != nil {
		t.Fatalf("SoundFontPath(before): %v", err)
	}
	if originalPath == "" {
		t.Fatalf("参考工件的 soundFont/path 不应为空（补丁对拍需要已知原路径）")
	}
	newPath := `D:/demo dir/音色库 & test"quote/GeneralUser-GS.sf2`
	patched, err := PatchSoundFontPath(attr, newPath)
	if err != nil {
		t.Fatalf("PatchSoundFontPath: %v", err)
	}
	if patched == attr {
		t.Fatalf("补丁未改变 state")
	}
	// 落盘只允许 t.TempDir()（§10）。
	if err := os.WriteFile(filepath.Join(t.TempDir(), "patched_state.txt"), []byte(patched), 0o600); err != nil {
		t.Fatalf("写临时补丁状态: %v", err)
	}
	after, err := SplitEngineState(patched)
	if err != nil {
		t.Fatalf("SplitEngineState(after): %v", err)
	}
	if got, err := SoundFontPath(patched); err != nil || got != newPath {
		t.Fatalf("SoundFontPath(after)=%q err=%v（期望 %q）", got, err, newPath)
	}
	escaped := `D:/demo dir/音色库 &amp; test&quot;quote/GeneralUser-GS.sf2`
	if !bytes.Contains(after.InnerXML, []byte(`path="`+escaped+`"`)) {
		t.Fatalf("插件 XML 未带 XML 转义后的新路径: %s", snippet(after.InnerXML))
	}
	// 插件 XML：仅 path 属性变化。
	stripPath := regexp.MustCompile(`path="[^"]*"`)
	if got, want := stripPath.ReplaceAll(after.InnerXML, []byte(`path=""`)), stripPath.ReplaceAll(before.InnerXML, []byte(`path=""`)); !bytes.Equal(got, want) {
		t.Fatalf("补丁改动了 soundFont/path 之外的插件 XML")
	}
	// payload：VstW 头 + CcnK 段内非长度字节 + chunk 魔数逐字节保留。
	if !bytes.Equal(after.Payload[:byteSizeFieldOffset], before.Payload[:byteSizeFieldOffset]) {
		t.Fatalf("VstW 头/JUCE 版本字段被改动")
	}
	if !bytes.Equal(after.Payload[byteSizeFieldOffset+4:contentSizeFieldOffset], before.Payload[byteSizeFieldOffset+4:contentSizeFieldOffset]) {
		t.Fatalf("fxBank 段内除两个长度字段外的字节被改动")
	}
	if !bytes.Equal(after.Payload[contentSizeFieldOffset+4:chunkOffset], before.Payload[contentSizeFieldOffset+4:chunkOffset]) {
		t.Fatalf("content.data.size 与 chunk 之间的字节被改动")
	}
	if !bytes.Equal(after.Payload[chunkOffset:chunkOffset+4], before.Payload[chunkOffset:chunkOffset+4]) {
		t.Fatalf("处理器 chunk 魔数被改动")
	}
	if !bytes.Equal(after.Trailer, before.Trailer) {
		t.Fatalf("JUCEPrivateData 尾被改动")
	}
	// 两个长度字段 = 新 chunk 长度（路径变短 → chunk 变化）。
	newChunkLen := len(after.Payload) - chunkOffset
	if after.ContentDataSize != uint32(newChunkLen) {
		t.Fatalf("content.data.size=%d，期望新 chunk 长度 %d", after.ContentDataSize, newChunkLen)
	}
	if want := uint32(chunkOffset - byteSizeFieldOffset - 4 + newChunkLen); after.ByteSizeField != want {
		t.Fatalf("fxBank byteSize=%d，期望 %d", after.ByteSizeField, want)
	}
	if after.ContentDataSize == before.ContentDataSize {
		t.Fatalf("测试自身断言错误：路径长度变了但 content.data.size 未变")
	}
	// 外壳：主机 XML 中 IComponent 之外的字节与 tail 保留。
	if !bytes.Equal(after.OuterXML[:after.ComponentStart], before.OuterXML[:before.ComponentStart]) {
		t.Fatalf("IComponent 之前的外壳 XML 被改动")
	}
	if !bytes.Equal(after.OuterXML[after.ComponentEnd:], before.OuterXML[before.ComponentEnd:]) {
		t.Fatalf("IComponent 之后的外壳 XML 被改动")
	}
	if !bytes.Equal(after.OuterTail, before.OuterTail) {
		t.Fatalf("外层 tail 被改动")
	}
}

// TestPatchSoundFontPathRoundTrip：把路径改回空串再改回原路径 = 原串（长度字段
// 双向重算的黄金口径）。
func TestPatchSoundFontPathRoundTrip(t *testing.T) {
	for _, ref := range craftedReferences {
		t.Run(ref.Name, func(t *testing.T) {
			attr := readCraftedStateAttr(t, ref.Name)
			originalPath, err := SoundFontPath(attr)
			if err != nil {
				t.Fatalf("SoundFontPath: %v", err)
			}
			empty, err := PatchSoundFontPath(attr, "")
			if err != nil {
				t.Fatalf("补丁为空路径: %v", err)
			}
			if got, err := SoundFontPath(empty); err != nil || got != "" {
				t.Fatalf("空路径补丁后 SoundFontPath=%q err=%v", got, err)
			}
			restored, err := PatchSoundFontPath(empty, originalPath)
			if err != nil {
				t.Fatalf("改回原路径: %v", err)
			}
			if restored != attr {
				t.Fatalf("空路径 → 原路径未逐字符还原原 state")
			}
		})
	}
}

// TestPatchSoundFontPathRejectsGarbage：乱码 / 非 JUCE base64 / 截断 → 明确错误，
// 且错误消息不回显状态块内容。
func TestPatchSoundFontPathRejectsGarbage(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"garbage", "not-a-state-block"},
		{"rfc4648-base64", "SGVsbG8sIFdvcmxkIQ=="},
		{"size-prefix-not-number", "abc.ABCDEF"},
		{"size-prefix-negative", "-3.ABC"},
		{"body-missing", "940."},
		{"body-truncated", "940.VM"},
		{"alphabet-violation", "3.AB$"},
		{"padding-bits-nonzero", "1.BA"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := PatchSoundFontPath(tc.input, "D:/x.sf2")
			if err == nil {
				t.Fatalf("非法输入应返回错误")
			}
			assertErrorNoStateContent(t, err, tc.input)
		})
	}
	// 合法编码但解出的字节布局不是 Juicy SF 包装器。
	notJuicy := EncodeJUCEBase64([]byte("hello state block that is not juce layout"))
	if _, err := PatchSoundFontPath(notJuicy, "D:/x.sf2"); err == nil {
		t.Fatalf("布局不符应返回错误")
	} else {
		assertErrorNoStateContent(t, err, notJuicy)
	}
}

// TestLayoutMismatchRejected：布局魔数/根元素/长度字段被破坏 → ErrLayout，且错误
// 消息不含状态块内容。
func TestLayoutMismatchRejected(t *testing.T) {
	attr := readCraftedStateAttr(t, "probe_full.crafted.doremi.xml")
	mutations := map[string]func(*engineState) error{
		"vstw-magic": func(s *engineState) error {
			s.payload[0] = 'X'
			return nil
		},
		"ccnk-magic": func(s *engineState) error {
			s.payload[16] = 'X'
			return nil
		},
		"mypluginsttings-root": func(s *engineState) error {
			replaced := bytes.Replace(s.innerXML, []byte("MYPLUGINSETTINGS"), []byte("XXXXXXXXXXXXXXXX"), 1)
			if len(replaced) != len(s.innerXML) {
				return errors.New("test mutation length changed")
			}
			return s.setInnerXML(replaced)
		},
		"content-size-field": func(s *engineState) error {
			// 破坏 content.data.size（big-endian）使其与 payload 长度不符。
			s.payload[contentSizeFieldOffset+3] ^= 0xFF
			return nil
		},
		"xml-length-field": func(s *engineState) error {
			// 破坏 LE32 插件 XML 长度。
			s.payload[chunkLenFieldOffset] ^= 0xFF
			return nil
		},
		"truncated-payload": func(s *engineState) error {
			s.payload = s.payload[:len(s.payload)-1]
			return nil
		},
		"bytesize-field": func(s *engineState) error {
			// 破坏 fxBank byteSize（big-endian）使其与 chunk 长度不符。
			s.payload[byteSizeFieldOffset+3] ^= 0xFF
			return nil
		},
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			state, err := parseEngineState(attr)
			if err != nil {
				t.Fatalf("parseEngineState: %v", err)
			}
			if err := mutate(state); err != nil {
				t.Fatalf("mutate: %v", err)
			}
			broken, err := state.repack()
			if err != nil {
				t.Fatalf("repack: %v", err)
			}
			_, err = PatchSoundFontPath(broken, "D:/x.sf2")
			if err == nil {
				t.Fatalf("布局不符应返回错误（mutation=%s）", name)
			}
			if !errors.Is(err, ErrLayout) {
				t.Fatalf("期望 ErrLayout，got %v", err)
			}
			assertErrorNoStateContent(t, err, broken)
		})
	}
}

// TestRepackEngineStateIdentity：内部解析后原样 repack 必须逐字符相同（补丁
// 路径复用 repack；先钉住它的字节保真）。
func TestRepackEngineStateIdentity(t *testing.T) {
	for _, ref := range craftedReferences {
		t.Run(ref.Name, func(t *testing.T) {
			attr := readCraftedStateAttr(t, ref.Name)
			state, err := parseEngineState(attr)
			if err != nil {
				t.Fatalf("parseEngineState: %v", err)
			}
			got, err := state.repack()
			if err != nil {
				t.Fatalf("repack: %v", err)
			}
			if got != attr {
				t.Fatalf("repack 未逐字符还原原 state")
			}
		})
	}
}

// TestSplitStateGoldenFields 用显式字节值钉住 613 REPORT §3 的布局常量（防实现
// 常量漂移）：940 字节外壳 / 931 字节主机 XML / 621 字节 payload / 376 字节插件 XML。
func TestSplitStateGoldenFields(t *testing.T) {
	attr := readCraftedStateAttr(t, "probe_full.crafted.doremi.xml")
	state, err := SplitEngineState(attr)
	if err != nil {
		t.Fatalf("SplitEngineState: %v", err)
	}
	if got := len(attr); got != 1258 {
		t.Fatalf("state 属性长度=%d（613 工件为 1258）", got)
	}
	if got := state.OuterXMLDeclaredLen; got != 931 {
		t.Fatalf("外层主机 XML 长度=%d（613 工件为 931）", got)
	}
	if got := len(state.Payload); got != 621 {
		t.Fatalf("payload 长度=%d（613 工件为 621）", got)
	}
	if got := len(state.InnerXML); got != 376 {
		t.Fatalf("插件 XML 长度=%d（613 工件为 376）", got)
	}
	if got := state.ContentDataSize; got != uint32(len(state.Payload)-chunkOffset) {
		t.Fatalf("content.data.size=%d", got)
	}
	if got := binary.LittleEndian.Uint32(state.Payload[chunkLenFieldOffset:]); got != uint32(len(state.InnerXML)) {
		t.Fatalf("chunk 内 LE32 XML 长度=%d", got)
	}
}

// assertErrorNoStateContent 断言错误消息不回显输入状态块内容。
func assertErrorNoStateContent(t *testing.T, err error, input string) {
	t.Helper()
	message := err.Error()
	if len(message) > 600 {
		t.Fatalf("错误消息过长（可能回显状态块）: %d chars", len(message))
	}
	if input != "" && len(input) >= 8 && strings.Contains(message, input[:8]) {
		t.Fatalf("错误消息回显了状态块内容: %s", message)
	}
}

// snippet 截断输出便于失败断言阅读（不把整块状态打进日志）。
func snippet(data []byte) string {
	const limit = 240
	if len(data) <= limit {
		return string(data)
	}
	return string(data[:limit]) + "…"
}
