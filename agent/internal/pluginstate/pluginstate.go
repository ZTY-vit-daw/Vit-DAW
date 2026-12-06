// Package pluginstate 处理内核外挂插件状态块（engine plugin node 的 `state`
// 属性）的 JUCE MemoryBlock base64 编解码与 Juicy SF 音色库路径补丁。
//
// 边界（纯函数、零 IO）：
//   - 不启动/连接内核、不读文件、不写文件：输入是 get_plugin_state 返回的
//     state_base64 原串与目标音色库绝对路径，输出是新 state_base64；
//   - 只认知 613 lead 真栈对拍过的布局（juce::MemoryBlock base64 → JUCE
//     copyXmlToBinary 外壳 → <VST3PluginState><IComponent> → JUCE VST2 兼容
//     包装器 VstW | fxBank CcnK | 处理器 chunk → Juicy SF 插件 XML
//     <MYPLUGINSETTINGS>…<soundFont path="…"/>…）；布局对不上返回明确错误，不猜；
//   - 补丁只改插件 XML 的 soundFont/path，并把 FX ZBank 的两个长度字段
//     （byteSize 与 content.data.size）同步到新 chunk 长度，其余字节保留。
//
// 依据：613 REPORT §3 与参考工件
// coord/runs/613-INSTRUMENT-PLUGIN-SELECTION-1/lead-renders/（ref.craft_project.py
// 的 juce_b64_encode/decode、real_state_layers、patched_inner_xml 口径）。
package pluginstate

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// 闭集错误哨兵（错误消息只描述布局/编码问题，不回显状态块内容）。
var (
	// ErrEncoding 表示输入不是 JUCE MemoryBlock::toBase64Encoding() 格式。
	ErrEncoding = errors.New("pluginstate: 状态串不是 JUCE MemoryBlock base64")
	// ErrLayout 表示解码后的字节布局不是已对拍的 Juicy SF VST2 兼容包装器。
	ErrLayout = errors.New("pluginstate: 状态布局不是已知的 Juicy SF VST2 兼容包装器")
	// ErrSoundFontPath 表示插件 XML 里找不到唯一的 soundFont/path 属性。
	ErrSoundFontPath = errors.New("pluginstate: 插件 XML 缺少唯一的 soundFont/path")
)

// JUCE MemoryBlock base64 字母表（".A-Za-z0-9+"；6 bit LSB 先行；不是 RFC 4648）。
const juceB64Alphabet = ".ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+"

const (
	// maxStateBytes 与内核 set_plugin_state 的 16 MiB 上限同口径（解码侧先拒）。
	maxStateBytes = 16 << 20
	// outerMagicLen 是 copyXmlToBinary 的 4 字节魔数长度。
	outerMagicLen = 4
	// vst2HeaderBytes 是 JUCE VST2 兼容包装器头（VstW + JUCE 版本/内部字段）。
	vst2HeaderBytes = 16
	// fxBankBlockBytes 是 fxBank（CcnK）块长度。
	fxBankBlockBytes = 160
	// chunkOffset 是处理器 chunk 在 payload 内的起点（16+160=176）。
	chunkOffset = vst2HeaderBytes + fxBankBlockBytes
	// contentSizeFieldOffset 是 content.data.size（BE32 chunk 长度）在 payload 内的位置。
	contentSizeFieldOffset = chunkOffset - 4 // 172
	// chunkLenFieldOffset 是 chunk 内插件 XML 长度的 LE32 位置。
	chunkLenFieldOffset = chunkOffset + 4 // 180
	// innerXMLOffset 是插件 XML 在 payload 内的起点。
	innerXMLOffset = chunkOffset + 8 // 184
	// byteSizeFieldOffset 是 fxBank byteSize（BE32，自身之后到 chunk 末的字节数）位置。
	byteSizeFieldOffset = 20
)

// outerMagicBytes 是 JUCE copyXmlToBinary 写出的外层魔数（内核写出的真实工程实测）。
var outerMagicBytes = [4]byte{'V', 'C', '2', '!'}

// EngineState 是 SplitEngineState 返回的分层视图（只读诊断用；字段为解码缓冲
// 的切片，调用方不得修改）。字节偏移含义见 613 REPORT §3。
type EngineState struct {
	// StateBase64 是输入原串（引擎 state 属性，未重编码）。
	StateBase64 string
	// OuterMagic 是外层 copyXmlToBinary 魔数（VC2!）。
	OuterMagic [4]byte
	// OuterXML 是外层块里的主机 XML（<VST3PluginState><IComponent>…）。
	OuterXML []byte
	// OuterXMLDeclaredLen 是外层块 LE32 声明的 OuterXML 长度。
	OuterXMLDeclaredLen int
	// OuterTail 是 OuterXML 之后的外层块剩余字节。
	OuterTail []byte
	// ComponentStart/ComponentEnd 是 IComponent 文本（内层 JUCE base64）在 OuterXML 内的范围。
	ComponentStart int
	ComponentEnd   int
	// Payload 是 IComponent 文本解码后的 VST2 兼容块（VstW | CcnK | chunk）。
	Payload []byte
	// InnerXML 是处理器 chunk 里的插件 XML（Juicy SF：<MYPLUGINSETTINGS>…）。
	InnerXML []byte
	// Trailer 是插件 XML 之后、chunk 之内的尾部（Juicy SF：JUCEPrivateData …）。
	Trailer []byte
	// ByteSizeField 是 fxBank byteSize 字段的现值（BE32）。
	ByteSizeField uint32
	// ContentDataSize 是 content.data.size 字段的现值（BE32，=chunk 长度）。
	ContentDataSize uint32
}

// engineState 是内部可变工作态（补丁路径用）。
type engineState struct {
	outerMagic     []byte
	hostXML        []byte
	componentStart int
	componentEnd   int
	payload        []byte
	outerTail      []byte
	innerXML       []byte
	trailer        []byte
	soundFontStart int
	soundFontEnd   int
	byteSize       uint32
	contentSize    uint32
}

// EncodeJUCEBase64 按 juce::MemoryBlock::toBase64Encoding() 编码：
// 十进制长度 + '.' + 每 6 bit 一个字母表字符（LSB 先行，尾部不足 6 bit 补 0）。
func EncodeJUCEBase64(data []byte) string {
	var b strings.Builder
	b.Grow(len(strconv.Itoa(len(data))) + 1 + (len(data)*8+5)/6)
	b.WriteString(strconv.Itoa(len(data)))
	b.WriteByte('.')
	totalBits := len(data) * 8
	for bit := 0; bit < totalBits; bit += 6 {
		var value byte
		for k := 0; k < 6; k++ {
			index := bit + k
			if index >= totalBits {
				break
			}
			if data[index>>3]&(1<<uint(index&7)) != 0 {
				value |= 1 << uint(k)
			}
		}
		b.WriteByte(juceB64Alphabet[value])
	}
	return b.String()
}

// DecodeJUCEBase64 解码 JUCE MemoryBlock base64；非该格式/非规范编码返回 ErrEncoding
// （拒绝：缺 "<size>." 前缀、尺寸前缀非十进制/超 16 MiB、正文字母表外、正文字符数
// 与尺寸不符、尾部填充位非零）。
func DecodeJUCEBase64(encoded string) ([]byte, error) {
	dot := strings.IndexByte(encoded, '.')
	if dot <= 0 {
		return nil, fmt.Errorf("%w: 缺少 \"<size>.\" 前缀（RFC 4648 串不被接受）", ErrEncoding)
	}
	sizeText := encoded[:dot]
	for i := 0; i < len(sizeText); i++ {
		if sizeText[i] < '0' || sizeText[i] > '9' {
			return nil, fmt.Errorf("%w: 尺寸前缀不是十进制数", ErrEncoding)
		}
	}
	size64, err := strconv.ParseUint(sizeText, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%w: 尺寸前缀不可解析", ErrEncoding)
	}
	if strconv.FormatUint(size64, 10) != sizeText {
		return nil, fmt.Errorf("%w: 尺寸前缀非规范（前导零）", ErrEncoding)
	}
	if size64 > maxStateBytes {
		return nil, fmt.Errorf("%w: 声明尺寸 %d 超过上限 %d", ErrEncoding, size64, maxStateBytes)
	}
	size := int(size64)
	body := encoded[dot+1:]
	wantChars := (size*8 + 5) / 6
	if len(body) != wantChars {
		return nil, fmt.Errorf("%w: 正文字符数 %d 与声明尺寸 %d 不一致", ErrEncoding, len(body), size)
	}
	out := make([]byte, size)
	for i := 0; i < len(body); i++ {
		value := strings.IndexByte(juceB64Alphabet, body[i])
		if value < 0 {
			return nil, fmt.Errorf("%w: 字符不在 JUCE 字母表", ErrEncoding)
		}
		for k := 0; k < 6; k++ {
			bitIndex := i*6 + k
			if bitIndex >= size*8 {
				break
			}
			if value&(1<<uint(k)) != 0 {
				out[bitIndex>>3] |= 1 << uint(bitIndex&7)
			}
		}
	}
	// 规范编码校验：尾部填充位必须为 0，且重编码必须逐字符一致。
	if EncodeJUCEBase64(out) != encoded {
		return nil, fmt.Errorf("%w: 非规范编码（尾部填充位或长度不符）", ErrEncoding)
	}
	return out, nil
}

// SplitEngineState 校验 Juicy SF 状态布局并返回分层视图（外层/内层）。
// 布局不符（外层魔数、VstW、CcnK、MYPLUGINSETTINGS、soundFont/path 或两个
// fxBank 长度字段对不上）返回 ErrLayout / ErrSoundFontPath，不猜。
func SplitEngineState(stateBase64 string) (*EngineState, error) {
	state, err := parseEngineState(stateBase64)
	if err != nil {
		return nil, err
	}
	var magic [4]byte
	copy(magic[:], state.outerMagic)
	return &EngineState{
		StateBase64:         stateBase64,
		OuterMagic:          magic,
		OuterXML:            state.hostXML,
		OuterXMLDeclaredLen: len(state.hostXML),
		OuterTail:           state.outerTail,
		ComponentStart:      state.componentStart,
		ComponentEnd:        state.componentEnd,
		Payload:             state.payload,
		InnerXML:            state.innerXML,
		Trailer:             state.trailer,
		ByteSizeField:       state.byteSize,
		ContentDataSize:     state.contentSize,
	}, nil
}

// SoundFontPath 返回插件 XML 里 soundFont/path 属性的逻辑值（已还原 XML 实体；
// 空串=未加载音色库）。
func SoundFontPath(stateBase64 string) (string, error) {
	state, err := parseEngineState(stateBase64)
	if err != nil {
		return "", err
	}
	return xmlUnescapeAttribute(string(state.innerXML[state.soundFontStart:state.soundFontEnd])), nil
}

// PatchSoundFontPath 返回新的引擎 state 值：只改插件 XML 的 soundFont/path，
// 两个 fxBank 长度字段同步到新 chunk 长度，其余字节逐字节保留。空路径=清空。
// 输入不是已知布局 → 错误（不猜、不回显状态块内容）。
func PatchSoundFontPath(stateBase64, absPath string) (string, error) {
	if strings.ContainsAny(absPath, "\x00\n\r\t") {
		return "", fmt.Errorf("pluginstate: 音色库路径含非法控制字符（NUL/换行/回车/制表符）")
	}
	state, err := parseEngineState(stateBase64)
	if err != nil {
		return "", err
	}
	escaped := xmlEscapeAttribute(absPath)
	newInner := make([]byte, 0, len(state.innerXML)-(state.soundFontEnd-state.soundFontStart)+len(escaped))
	newInner = append(newInner, state.innerXML[:state.soundFontStart]...)
	newInner = append(newInner, escaped...)
	newInner = append(newInner, state.innerXML[state.soundFontEnd:]...)
	if err := state.setInnerXML(newInner); err != nil {
		return "", err
	}
	patched, err := state.repack()
	if err != nil {
		return "", err
	}
	// 补丁自检：重解析后 soundFont/path 必须恰为目标（转义后）文本。
	check, err := parseEngineState(patched)
	if err != nil {
		return "", fmt.Errorf("pluginstate: 补丁自检失败: %w", err)
	}
	if got := string(check.innerXML[check.soundFontStart:check.soundFontEnd]); got != escaped {
		return "", errors.New("pluginstate: 补丁自检失败：重解析后的 soundFont/path 与目标不一致")
	}
	return patched, nil
}

// parseEngineState 解码并校验完整布局（Split/Patch/SoundFontPath 共用）。
func parseEngineState(stateBase64 string) (*engineState, error) {
	outer, err := DecodeJUCEBase64(stateBase64)
	if err != nil {
		return nil, err
	}
	if len(outer) < outerMagicLen+4 {
		return nil, fmt.Errorf("%w: 外层块过短", ErrLayout)
	}
	state := &engineState{outerMagic: append([]byte(nil), outer[:4]...)}
	if !bytes.Equal(state.outerMagic, outerMagicBytes[:]) {
		return nil, fmt.Errorf("%w: 外层魔数不是 VC2!", ErrLayout)
	}
	declaredLen := int(binary.LittleEndian.Uint32(outer[4:8]))
	if declaredLen <= 0 || outerMagicLen+4+declaredLen > len(outer) {
		return nil, fmt.Errorf("%w: 外层主机 XML 长度越界", ErrLayout)
	}
	state.hostXML = append([]byte(nil), outer[outerMagicLen+4:outerMagicLen+4+declaredLen]...)
	state.outerTail = append([]byte(nil), outer[outerMagicLen+4+declaredLen:]...)

	start, end, err := findComponentSpan(state.hostXML)
	if err != nil {
		return nil, err
	}
	state.componentStart, state.componentEnd = start, end
	payload, decodeErr := DecodeJUCEBase64(string(state.hostXML[start:end]))
	if decodeErr != nil {
		return nil, fmt.Errorf("%w: IComponent 载荷不是 JUCE base64", ErrLayout)
	}
	state.payload = payload
	if len(payload) < innerXMLOffset {
		return nil, fmt.Errorf("%w: 处理器载荷过短", ErrLayout)
	}
	if !bytes.Equal(payload[:4], []byte("VstW")) {
		return nil, fmt.Errorf("%w: 缺少 VstW 头", ErrLayout)
	}
	if !bytes.Equal(payload[vst2HeaderBytes:vst2HeaderBytes+4], []byte("CcnK")) {
		return nil, fmt.Errorf("%w: 缺少 CcnK fxBank 段", ErrLayout)
	}
	state.byteSize = binary.BigEndian.Uint32(payload[byteSizeFieldOffset : byteSizeFieldOffset+4])
	state.contentSize = binary.BigEndian.Uint32(payload[contentSizeFieldOffset:chunkOffset])
	chunkLen := len(payload) - chunkOffset
	if int(state.contentSize) != chunkLen {
		return nil, fmt.Errorf("%w: content.data.size=%d 与 chunk 长度 %d 不符（状态会被内核截断）", ErrLayout, state.contentSize, chunkLen)
	}
	if want := chunkOffset - byteSizeFieldOffset - 4 + chunkLen; int(state.byteSize) != want {
		return nil, fmt.Errorf("%w: fxBank byteSize=%d 与 chunk 长度不符（期望 %d）", ErrLayout, state.byteSize, want)
	}
	xmlLen := int(binary.LittleEndian.Uint32(payload[chunkLenFieldOffset:innerXMLOffset]))
	if xmlLen <= 0 || innerXMLOffset+xmlLen > len(payload) {
		return nil, fmt.Errorf("%w: 插件 XML 长度越界", ErrLayout)
	}
	state.innerXML = append([]byte(nil), payload[innerXMLOffset:innerXMLOffset+xmlLen]...)
	state.trailer = append([]byte(nil), payload[innerXMLOffset+xmlLen:]...)
	if !utf8.Valid(state.innerXML) {
		return nil, fmt.Errorf("%w: 插件 XML 不是合法 UTF-8", ErrLayout)
	}
	if !bytes.Contains(state.innerXML, []byte("<MYPLUGINSETTINGS>")) ||
		!bytes.Contains(state.innerXML, []byte("</MYPLUGINSETTINGS>")) {
		return nil, fmt.Errorf("%w: 插件 XML 缺少 MYPLUGINSETTINGS 根", ErrLayout)
	}
	// 插件 XML 必须以根元素收尾（否则 LE32 XML 长度与真实边界不符，状态会被
	// 内核/插件按错误边界解析）。
	if !bytes.HasSuffix(bytes.TrimRight(state.innerXML, " \t\r\n"), []byte("</MYPLUGINSETTINGS>")) {
		return nil, fmt.Errorf("%w: 插件 XML 未以 MYPLUGINSETTINGS 根收尾（XML 长度字段与边界不符）", ErrLayout)
	}
	if !bytes.Contains(state.trailer, []byte("JUCEPrivateData")) {
		return nil, fmt.Errorf("%w: chunk 尾缺少 JUCEPrivateData", ErrLayout)
	}
	pathStart, pathEnd, err := findSoundFontPathSpan(state.innerXML)
	if err != nil {
		return nil, err
	}
	state.soundFontStart, state.soundFontEnd = pathStart, pathEnd
	return state, nil
}

// findComponentSpan 返回 IComponent 文本在主机 XML 内的范围（须恰好一个）。
func findComponentSpan(hostXML []byte) (int, int, error) {
	const (
		vst3Open       = "<VST3PluginState>"
		vst3Close      = "</VST3PluginState>"
		componentOpen  = "<IComponent>"
		componentClose = "</IComponent>"
	)
	if !bytes.Contains(hostXML, []byte(vst3Open)) || !bytes.Contains(hostXML, []byte(vst3Close)) {
		return 0, 0, fmt.Errorf("%w: 主机 XML 缺少 VST3PluginState 包装", ErrLayout)
	}
	if bytes.Count(hostXML, []byte(componentOpen)) != 1 || bytes.Count(hostXML, []byte(componentClose)) != 1 {
		return 0, 0, fmt.Errorf("%w: 主机 XML 的 IComponent 不唯一", ErrLayout)
	}
	start := bytes.Index(hostXML, []byte(componentOpen)) + len(componentOpen)
	relEnd := bytes.Index(hostXML[start:], []byte(componentClose))
	if relEnd <= 0 {
		return 0, 0, fmt.Errorf("%w: 主机 XML 的 IComponent 为空", ErrLayout)
	}
	return start, start + relEnd, nil
}

// findSoundFontPathSpan 返回 soundFont 元素 path 属性值在插件 XML 内的范围
// （须恰好一个 soundFont 元素、恰一个 path 属性）。
func findSoundFontPathSpan(innerXML []byte) (int, int, error) {
	openTag := []byte("<soundFont")
	position := bytes.Index(innerXML, openTag)
	if position < 0 {
		return 0, 0, fmt.Errorf("%w: 未找到 soundFont 元素", ErrSoundFontPath)
	}
	if bytes.Count(innerXML, openTag) != 1 {
		return 0, 0, fmt.Errorf("%w: soundFont 元素不唯一", ErrSoundFontPath)
	}
	afterTag := position + len(openTag)
	if afterTag >= len(innerXML) {
		return 0, 0, fmt.Errorf("%w: soundFont 元素被截断", ErrSoundFontPath)
	}
	switch innerXML[afterTag] {
	case ' ', '\t', '\r', '\n', '>', '/':
	default:
		return 0, 0, fmt.Errorf("%w: soundFont 元素形态非法", ErrSoundFontPath)
	}
	relEnd := bytes.IndexByte(innerXML[position:], '>')
	if relEnd < 0 {
		return 0, 0, fmt.Errorf("%w: soundFont 元素没有结束符", ErrSoundFontPath)
	}
	elementEnd := position + relEnd
	pathAttr := []byte(`path="`)
	relPath := bytes.Index(innerXML[position:elementEnd], pathAttr)
	if relPath < 0 {
		return 0, 0, fmt.Errorf("%w: soundFont 元素没有 path 属性", ErrSoundFontPath)
	}
	if bytes.Count(innerXML[position:elementEnd], pathAttr) != 1 {
		return 0, 0, fmt.Errorf("%w: soundFont 的 path 属性不唯一", ErrSoundFontPath)
	}
	valueStart := position + relPath + len(pathAttr)
	relQuote := bytes.IndexByte(innerXML[valueStart:elementEnd], '"')
	if relQuote < 0 {
		return 0, 0, fmt.Errorf("%w: soundFont 的 path 属性值未闭合", ErrSoundFontPath)
	}
	return valueStart, valueStart + relQuote, nil
}

// setInnerXML 用新插件 XML 重建处理器 chunk 与 payload，并同步两个 fxBank 长度字段。
func (state *engineState) setInnerXML(innerXML []byte) error {
	if len(state.payload) < chunkOffset {
		return fmt.Errorf("%w: 处理器载荷过短", ErrLayout)
	}
	state.innerXML = innerXML
	chunkMagic := state.payload[chunkOffset:chunkLenFieldOffset]
	chunk := make([]byte, 0, len(chunkMagic)+4+len(innerXML)+len(state.trailer))
	chunk = append(chunk, chunkMagic...)
	var lengthBytes [4]byte
	binary.LittleEndian.PutUint32(lengthBytes[:], uint32(len(innerXML)))
	chunk = append(chunk, lengthBytes[:]...)
	chunk = append(chunk, innerXML...)
	chunk = append(chunk, state.trailer...)

	head := append([]byte(nil), state.payload[:chunkOffset]...)
	state.contentSize = uint32(len(chunk))
	binary.BigEndian.PutUint32(head[contentSizeFieldOffset:chunkOffset], state.contentSize)
	state.byteSize = uint32(chunkOffset - byteSizeFieldOffset - 4 + len(chunk))
	binary.BigEndian.PutUint32(head[byteSizeFieldOffset:byteSizeFieldOffset+4], state.byteSize)
	state.payload = append(head, chunk...)
	return nil
}

// repack 按当前 payload 重建 IComponent 文本、外层主机 XML 与外层块，逐字节保真
// （不改 payload 内部结构；长度字段必须已由 setInnerXML 同步）。
func (state *engineState) repack() (string, error) {
	if state == nil || len(state.payload) == 0 {
		return "", errors.New("pluginstate: 内部状态为空")
	}
	componentText := EncodeJUCEBase64(state.payload)
	newHostXML := make([]byte, 0, len(state.hostXML)-(state.componentEnd-state.componentStart)+len(componentText))
	newHostXML = append(newHostXML, state.hostXML[:state.componentStart]...)
	newHostXML = append(newHostXML, componentText...)
	newHostXML = append(newHostXML, state.hostXML[state.componentEnd:]...)

	outer := make([]byte, 0, len(state.outerMagic)+4+len(newHostXML)+len(state.outerTail))
	outer = append(outer, state.outerMagic...)
	var lengthBytes [4]byte
	binary.LittleEndian.PutUint32(lengthBytes[:], uint32(len(newHostXML)))
	outer = append(outer, lengthBytes[:]...)
	outer = append(outer, newHostXML...)
	outer = append(outer, state.outerTail...)
	return EncodeJUCEBase64(outer), nil
}

// xmlUnescapeAttribute 还原 XML 属性值里的实体（&amp; &lt; &gt; &quot; &apos;）。
func xmlUnescapeAttribute(value string) string {
	if !strings.ContainsRune(value, '&') {
		return value
	}
	var b strings.Builder
	b.Grow(len(value))
	for i := 0; i < len(value); i++ {
		if value[i] != '&' {
			b.WriteByte(value[i])
			continue
		}
		rest := value[i:]
		replaced := false
		for entity, decoded := range map[string]string{
			"&amp;": "&", "&lt;": "<", "&gt;": ">", "&quot;": `"`, "&apos;": "'",
		} {
			if strings.HasPrefix(rest, entity) {
				b.WriteString(decoded)
				i += len(entity) - 1
				replaced = true
				break
			}
		}
		if !replaced {
			b.WriteByte('&')
		}
	}
	return b.String()
}

// xmlEscapeAttribute 按 XML 属性值规则转义（& < > "；路径里其余字节原样）。
func xmlEscapeAttribute(value string) string {
	if !strings.ContainsAny(value, `&<>"`) {
		return value
	}
	var b strings.Builder
	b.Grow(len(value) + 8)
	for _, r := range value {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
