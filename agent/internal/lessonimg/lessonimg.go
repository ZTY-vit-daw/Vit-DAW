package lessonimg

// 讲稿教材图解析（LESSON-TEACH-IMAGE-1）：文档 teach.images[] 的登记面就是
// 白名单——请求的 file 必须清洗后仍落在文档目录内、且与登记项逐字一致；扩展名
// 只允许 png/jpg/jpeg/webp，Content-Type 按扩展名判定。零内核、零 HTTP：本包只
// 做解析/守卫/读字节，端点与状态码映射在 internal/chat。
//
// 错误纪律：错误码与 lessondoc/lessonrun 同族（invalid_input/not_bound/...）；
// 所有 Message 都不带绝对路径（fail-honest 但不泄漏宿主目录）。
//
// 来源分支（609-F / 617）：binding.source_kind=design 时没有 lesson-document 的
// teach.images 登记面，教材页图白名单改由设计源 flow.nodes[].figures[].material →
// materials[kind=image].file 派生；包根 = 设计源 YAML 所在目录。旧 document 绑定
// （含缺 source_kind 的 legacy 记录）仍走 teach.images 登记面，行为不变。

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"vit-daw-agent/internal/legamedesign"
	"vit-daw-agent/internal/lessondoc"
)

// 错误码（GET /agent/lesson/document/image 的 4xx/5xx 分派依据）。
const (
	// ErrCodeInvalidInput 入参缺失/形状不合法（400）。
	ErrCodeInvalidInput = "invalid_input"
	// ErrCodeNotBound 工程未绑定乐局文档（404）。
	ErrCodeNotBound = "not_bound"
	// ErrCodeBindingUnreadable 绑定记录损坏/不可访问（500）。
	ErrCodeBindingUnreadable = "binding_unreadable"
	// ErrCodeDocumentUnavailable 绑定指向的文档不可读或结构不合法（404）。
	ErrCodeDocumentUnavailable = "document_unavailable"
	// ErrCodePathOutsideDocument 请求路径越出文档目录或不是相对路径（400）。
	ErrCodePathOutsideDocument = "image_path_outside_document"
	// ErrCodeNotRegistered file 未在文档 teach.images 登记（404）。
	ErrCodeNotRegistered = "image_not_registered"
	// ErrCodeMissing 登记过但磁盘文件不存在/不可读（404）。
	ErrCodeMissing = "image_missing"
	// ErrCodeUnsupportedType 扩展名不在图片闭集（415）。
	ErrCodeUnsupportedType = "unsupported_image_type"
)

// Error 是 lessonimg 的错误（Code 给端点映射 HTTP，Message 已去路径）。
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func errf(code, message string) *Error { return &Error{Code: code, Message: message} }

// imageMIMEs 是唯一允许的图片扩展名闭集（小写）。
var imageMIMEs = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".webp": "image/webp",
}

// MIMEByExtension 按扩展名判定图片 MIME（不在闭集=不支持）。
func MIMEByExtension(ext string) (string, bool) {
	mime, ok := imageMIMEs[strings.ToLower(strings.TrimSpace(ext))]
	return mime, ok
}

// Image 是解析结果（Path 只在服务端内部使用，绝不回给客户端）。
type Image struct {
	// File 是清洗后的文档登记相对路径（斜杠分隔）。
	File string
	// MIME 是按扩展名判定的 Content-Type。
	MIME string
	// Data 是文件字节（存在且可读才返回；与 200 同一份读取，避免二次漂移）。
	Data []byte
}

// Resolve 由工程身份 + 文档登记的相对路径解析出可服务的图片字节。
func Resolve(projectPath, projectUUID, requested string) (Image, error) {
	projectPath = strings.TrimSpace(projectPath)
	projectUUID = strings.TrimSpace(projectUUID)
	if projectPath == "" || projectUUID == "" {
		return Image{}, errf(ErrCodeInvalidInput, "需要 project_path 与 project_uuid")
	}
	requested = strings.TrimSpace(requested)
	if requested == "" {
		return Image{}, errf(ErrCodeInvalidInput, "需要 file（文档 teach.images 登记的相对路径）")
	}
	agentRoot, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		return Image{}, errf(ErrCodeInvalidInput, "工程身份无法解析（project_path/project_uuid 不合法）")
	}
	binding, bound, err := lessondoc.LoadBinding(agentRoot)
	if err != nil {
		// 绑定损坏是服务端完整性故障；不回传原始错误（含宿主路径）。
		return Image{}, errf(ErrCodeBindingUnreadable, "工程绑定记录不可读（binding.json 损坏或不可访问）")
	}
	if !bound {
		return Image{}, errf(ErrCodeNotBound, "当前工程未绑定乐局文档（先加载文档再取教材图）")
	}
	// 609-F：设计源绑定没有 lesson-document 登记面，改按设计源 figures[] 解析。
	if binding.SourceKind == lessondoc.BindingSourceKindDesign {
		return resolveDesignImage(binding, requested)
	}
	documentPath := strings.TrimSpace(binding.DocumentPath)
	if documentPath == "" {
		return Image{}, errf(ErrCodeNotBound, "绑定记录缺文档路径（请重新加载文档）")
	}
	documentPath = filepath.Clean(documentPath)
	doc, _, readErr := lessondoc.ReadDocument(documentPath)
	if readErr != nil {
		return Image{}, errf(ErrCodeDocumentUnavailable, "绑定的乐局文档不可读或结构不合法（请重新加载文档）")
	}

	clean, err := cleanRelative(requested)
	if err != nil {
		return Image{}, err
	}
	documentDir := filepath.Dir(documentPath)
	absPath := filepath.Join(documentDir, filepath.FromSlash(clean))
	if !withinDir(documentDir, absPath) {
		return Image{}, errf(ErrCodePathOutsideDocument, "图片路径越界（只允许文档目录内的相对路径）")
	}
	if !registered(doc, clean) {
		return Image{}, errf(ErrCodeNotRegistered, "图片未在文档 teach.images 登记")
	}
	mime, ok := MIMEByExtension(path.Ext(clean))
	if !ok {
		return Image{}, errf(ErrCodeUnsupportedType, "不支持的图片类型（仅允许 png/jpg/jpeg/webp）")
	}
	info, statErr := os.Stat(absPath)
	if statErr != nil || info.IsDir() {
		return Image{}, errf(ErrCodeMissing, "图片文件不存在")
	}
	data, dataErr := os.ReadFile(absPath)
	if dataErr != nil {
		return Image{}, errf(ErrCodeMissing, "图片文件不可读")
	}
	return Image{File: clean, MIME: mime, Data: data}, nil
}

// resolveDesignImage 解析 source_kind=design 绑定下的教材页图：白名单 = 设计源
// flow.nodes[].figures[].material 所引 kind=image 材料的 file（逐字清零后比较）；
// 包根 = 设计源 YAML 所在目录。设计源不可读/结构不合法 = document_unavailable，
// 未进 figures 白名单 = image_not_registered（不允许任意读盘）。
func resolveDesignImage(binding lessondoc.Binding, requested string) (Image, error) {
	designPath := strings.TrimSpace(binding.DocumentPath)
	if designPath == "" {
		return Image{}, errf(ErrCodeNotBound, "绑定记录缺设计源路径（请重新加载乐局）")
	}
	designPath = filepath.Clean(designPath)
	designData, readErr := os.ReadFile(designPath)
	if readErr != nil {
		return Image{}, errf(ErrCodeDocumentUnavailable, "绑定的设计源不可读（请重新加载乐局）")
	}
	design, report := legamedesign.Parse(designData)
	if design == nil || report.HasErrors() {
		return Image{}, errf(ErrCodeDocumentUnavailable, "绑定的设计源结构不合法（请重新加载乐局）")
	}

	clean, err := cleanRelative(requested)
	if err != nil {
		return Image{}, err
	}
	designDir := filepath.Dir(designPath)
	absPath := filepath.Join(designDir, filepath.FromSlash(clean))
	if !withinDir(designDir, absPath) {
		return Image{}, errf(ErrCodePathOutsideDocument, "图片路径越界（只允许课例包内的相对路径）")
	}
	if !registeredFigureImage(design, clean) {
		return Image{}, errf(ErrCodeNotRegistered, "图片未在设计源 figures 登记")
	}
	mime, ok := MIMEByExtension(path.Ext(clean))
	if !ok {
		return Image{}, errf(ErrCodeUnsupportedType, "不支持的图片类型（仅允许 png/jpg/jpeg/webp）")
	}
	info, statErr := os.Stat(absPath)
	if statErr != nil || info.IsDir() {
		return Image{}, errf(ErrCodeMissing, "图片文件不存在")
	}
	imageData, dataErr := os.ReadFile(absPath)
	if dataErr != nil {
		return Image{}, errf(ErrCodeMissing, "图片文件不可读")
	}
	return Image{File: clean, MIME: mime, Data: imageData}, nil
}

// registeredFigureImage 报告清洗后的路径是否 = 某个被 flow.nodes[].figures[]
// 引用的 kind=image 材料的 file（材料 file 也走同一清洗；越界/空 file 不可能命中）。
func registeredFigureImage(design *legamedesign.Design, clean string) bool {
	if design == nil || design.Flow == nil {
		return false
	}
	figureFiles := map[string]bool{}
	for i := range design.Materials {
		material := &design.Materials[i]
		if material.Kind != "image" || material.File == nil {
			continue
		}
		entry, err := cleanRelative(*material.File)
		if err != nil {
			continue
		}
		figureFiles[material.ID] = entry == clean
	}
	for i := range design.Flow.Nodes {
		for _, figure := range design.Flow.Nodes[i].Figures {
			if figureFiles[figure.Material] {
				return true
			}
		}
	}
	return false
}

// cleanRelative 把请求路径清洗成文档目录内的斜杠相对路径；绝对路径、盘符、
// 任一 ".." 段一律拒绝（不靠 Clean 的折叠结果猜测意图）。
func cleanRelative(raw string) (string, error) {
	normalized := strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
	if normalized == "" || !utf8.ValidString(normalized) {
		return "", errf(ErrCodeInvalidInput, "file 不能为空")
	}
	if strings.HasPrefix(normalized, "/") || filepath.IsAbs(raw) || hasWindowsDrive(normalized) {
		return "", errf(ErrCodePathOutsideDocument, "图片路径必须是文档目录内的相对路径")
	}
	for _, segment := range strings.Split(normalized, "/") {
		if segment == ".." {
			return "", errf(ErrCodePathOutsideDocument, "图片路径越界（不允许 .. 段）")
		}
	}
	clean := path.Clean(normalized)
	if clean == "." || clean == "" || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errf(ErrCodePathOutsideDocument, "图片路径必须是文档目录内的相对路径")
	}
	return clean, nil
}

// hasWindowsDrive 报告是否形如 C:/...（Windows 绝对路径跨平台同判）。
func hasWindowsDrive(normalized string) bool {
	return len(normalized) >= 2 && normalized[1] == ':'
}

// withinDir 报告 abs 是否仍在 dir 下（词法 containment，含目录本身不算）。
func withinDir(dir, abs string) bool {
	rel, err := filepath.Rel(dir, abs)
	if err != nil {
		return false
	}
	if rel == "." || filepath.IsAbs(rel) {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// registered 报告清洗后的路径是否与文档 teach.images[].file 的登记项一致
// （登记项也走同一清洗；越界/空登记项不可能命中）。
func registered(doc *lessondoc.Document, clean string) bool {
	if doc == nil {
		return false
	}
	for _, step := range doc.Course.Steps {
		if step.Teach == nil {
			continue
		}
		for _, image := range step.Teach.Images {
			entry, err := cleanRelative(image.File)
			if err != nil {
				continue
			}
			if entry == clean {
				return true
			}
		}
	}
	return false
}
