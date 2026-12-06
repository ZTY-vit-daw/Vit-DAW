package lessondoc

// 服务用例（LESSON-DOC-LOAD-1 目标 2/3）：status / load / create 三面的 Go 实现。
// HTTP 端点只做参数解码与错误码→状态码映射（internal/chat/server.go），本文件
// 保持零 HTTP、零内核直连：建工程经 ProjectCreator 缝注入（生产=内核
// new_project + save_as_project 命令面；未注入=seam_not_configured 如实披露）。

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"vit-daw-agent/internal/legamedesign"
)

// 缺省新乐局工程目录（create 未给 project_path 时的落点）：env
// VIT_LESSON_PROJECTS_DIR 覆盖；缺省 ~/.vit/projects（与乐局卡 ~/.vit/levels
// 同一用户目录约定）。
const projectsDirEnv = "VIT_LESSON_PROJECTS_DIR"

// ProjectCreateRequest 是建工程缝入参（name 可为空；target 是 .vit 保存路径）。
type ProjectCreateRequest struct {
	ProjectName string
	TargetPath  string
}

// ProjectCreateResult 是建工程缝回执（工程身份由内核/宿主实测给出）。
type ProjectCreateResult struct {
	ProjectPath string
	ProjectUUID string
}

// ProjectCreator 是建工程缝（生产=内核 new_project + save_as_project；零栈测试
// 注入 fake）。失败原样上抛，不重试伪装。
type ProjectCreator interface {
	CreateProject(ctx context.Context, req ProjectCreateRequest) (ProjectCreateResult, error)
}

// Service 是乐局文档服务（每个 server 一个即可；Creator 可为 nil——create 会
// 以 seam_not_configured 诚实披露）。
type Service struct {
	// Now 是时钟注入（绑定时间/回执；nil=UTC now）。
	Now func() time.Time
	// Creator 是建工程缝（nil=create 不可用，status/load 不受影响）。
	Creator ProjectCreator
}

// NewService 构造服务。
func NewService(o Options) *Service {
	svc := &Service{Now: o.Now, Creator: o.Creator}
	return svc
}

// Options 是 Service 构造入参。
type Options struct {
	Now     func() time.Time
	Creator ProjectCreator
}

func (s *Service) clock() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// StatusReceipt 是 GET /agent/lesson/document/status 回执。未绑定=
// Bound=false（正常态，不是错误）；绑定存在但文档读不到/内容变了=
// HashMatch=false + Problem 披露（面板按 bound && hash_match 挂载）。
type StatusReceipt struct {
	OK             bool   `json:"ok"`
	Bound          bool   `json:"bound"`
	LessonID       string `json:"lesson_id"`
	HashMatch      bool   `json:"hash_match"`
	DocumentSHA256 string `json:"document_sha256"`
	SchemaVersion  string `json:"schema_version"`
	DocumentPath   string `json:"document_path,omitempty"`
	DocumentID     string `json:"document_id,omitempty"`
	Source         string `json:"source,omitempty"`
	BoundAt        string `json:"bound_at,omitempty"`
	// SourceKind 是绑定来源种类（design|document；旧绑定缺省=legacy 披露值）。
	SourceKind string `json:"source_kind,omitempty"`
	// DesignSHA256 是设计源绑定字节 sha256（design 时在卷；document/legacy 缺省）。
	DesignSHA256 string `json:"design_sha256,omitempty"`
	// LegacyBindingNeedsRebind（609-F，**advisory**）：旧绑定（缺 source_kind）与显式
	// document 绑定建议显式重绑到设计源；**不挡 gate**（document_sha256 匹配即
	// bound+hash_match+面板可用——532 装置 A0b 与 Edu 1.0 旧包兼容硬要求）。
	LegacyBindingNeedsRebind bool `json:"legacy_binding_needs_rebind,omitempty"`
	// LegacyBindingAdvisory 是 advisory 的 UI 文案（「旧格式，建议重绑设计源」；
	// gate 可用时 problem 为空，本字段只作提示）。
	LegacyBindingAdvisory string `json:"legacy_binding_advisory,omitempty"`
	// Problem 是绑定存在但不可信/不可开 gate 时的机器可读原因
	// （design_source_unreadable / design_hash_mismatch / document_unreadable /
	// document_hash_mismatch / legacy_binding_needs_rebind）；未绑定为空。
	Problem        string `json:"problem,omitempty"`
	ProblemMessage string `json:"problem_message,omitempty"`
}

// LoadReceipt 是 POST /agent/lesson/document/load / create 的摘要回执（steps 数、
// teach 块数、绑定身份）。
type LoadReceipt struct {
	OK             bool   `json:"ok"`
	LessonID       string `json:"lesson_id"`
	DocumentID     string `json:"document_id"`
	DocumentPath   string `json:"document_path"`
	DocumentSHA256 string `json:"document_sha256"`
	SchemaVersion  string `json:"schema_version"`
	Source         string `json:"source"`
	BoundAt        string `json:"bound_at"`
	ProjectPath    string `json:"project_path"`
	ProjectUUID    string `json:"project_uuid"`
	Steps          int    `json:"steps"`
	TeachBlocks    int    `json:"teach_blocks"`
	TeachPoints    int    `json:"teach_points"`
	QuestionRefs   int    `json:"question_refs"`
	BankQuestions  int    `json:"bank_questions"`
	MaterialFiles  int    `json:"material_files"`
	// Created 只在 create 回执为 true（load=false 零值）。
	Created bool `json:"created,omitempty"`
	// SourceKind 是本次绑定的来源种类（design=设计源主产物；document=旧格式）。
	SourceKind string `json:"source_kind,omitempty"`
	// DesignSHA256 是设计源绑定字节 sha256（design 来源在卷）。
	DesignSHA256 string `json:"design_sha256,omitempty"`
	// Legacy 标记本次加载/新建用的是旧格式文档（vit.lesson_document.v0）：
	// 可加载可用（Edu 1.0 旧包路径），但不是新绑定主产物，面板 gate 需重绑设计源。
	Legacy bool `json:"legacy,omitempty"`
	// ReboundFromLegacy / PreviousSourceKind / PreviousDocumentSHA256：显式重绑
	// （design 覆盖旧 document 绑定）时披露写前旧值（回执留痕，不静默改写）。
	ReboundFromLegacy      bool   `json:"rebound_from_legacy,omitempty"`
	PreviousSourceKind     string `json:"previous_source_kind,omitempty"`
	PreviousDocumentSHA256 string `json:"previous_document_sha256,omitempty"`
}

// CreateRequest 是 POST /agent/lesson/document/create 入参（project_path 与
// project_name 都可选：给了 path 用 path；否则按 name/文档 id 落到缺省目录）。
type CreateRequest struct {
	DocumentPath string
	ProjectPath  string
	ProjectName  string
}

// Status 计算工程绑定态（未绑定是正常态；绑定损坏/来源不可读如实披露）。
// 609-F：design 绑定比对 design_sha256；旧绑定（缺 source_kind）与 document 绑定
// 一律 legacy_binding_needs_rebind（gate 关闭，UI 给显式重绑动作——不静默重绑）。
func (s *Service) Status(projectPath, projectUUID string) (StatusReceipt, error) {
	projectPath = strings.TrimSpace(projectPath)
	projectUUID = strings.TrimSpace(projectUUID)
	if projectPath == "" || projectUUID == "" {
		return StatusReceipt{}, errf(ErrCodeInvalidInput, "status 需要 project_path 与 project_uuid（got path=%q uuid=%q）", projectPath, projectUUID)
	}
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		return StatusReceipt{}, err
	}
	binding, bound, err := LoadBinding(agentRoot)
	if err != nil {
		return StatusReceipt{}, err
	}
	receipt := StatusReceipt{OK: true, Bound: bound, HashMatch: false}
	if !bound {
		return receipt, nil
	}
	receipt.LessonID = binding.LessonID
	receipt.DocumentSHA256 = binding.DocumentSHA256
	receipt.SchemaVersion = binding.SchemaVersion
	receipt.DocumentPath = binding.DocumentPath
	receipt.DocumentID = binding.DocumentID
	receipt.Source = binding.Source
	receipt.BoundAt = binding.BoundAt
	receipt.SourceKind = binding.EffectiveSourceKind()
	receipt.DesignSHA256 = binding.DesignSHA256

	hashMatch := false
	if data, readErr := os.ReadFile(binding.DocumentPath); readErr != nil {
		if binding.SourceKind == BindingSourceKindDesign {
			receipt.Problem = "design_source_unreadable"
			receipt.ProblemMessage = "绑定指向的设计源不可读: " + binding.DocumentPath + ": " + readErr.Error()
		} else {
			receipt.Problem = "document_unreadable"
			receipt.ProblemMessage = "绑定指向的乐局文档不可读: " + binding.DocumentPath + ": " + readErr.Error()
		}
	} else {
		actual := DocumentSHA256(data)
		switch binding.SourceKind {
		case BindingSourceKindDesign:
			if actual != binding.DesignSHA256 {
				receipt.Problem = "design_hash_mismatch"
				receipt.ProblemMessage = "设计源内容已变化（绑定 sha256 " + binding.DesignSHA256 + " != 实测 " + actual + "）——请重新加载设计源"
			} else {
				hashMatch = true
			}
		default:
			if actual != binding.DocumentSHA256 {
				receipt.Problem = "document_hash_mismatch"
				receipt.ProblemMessage = "乐局文档内容已变化（绑定 sha256 " + binding.DocumentSHA256 + " != 实测 " + actual + "）——请重新加载文档"
			} else {
				hashMatch = true
			}
		}
	}
	receipt.HashMatch = hashMatch
	// 旧绑定/旧格式绑定：document_sha256 匹配即 bound+hash_match+gate 开（609-F 修订
	// 口径：advisory 不挡面板；532 装置 A0b 与 Edu 1.0 旧包兼容硬要求）。Problem 只
	// 保留真正的阻断原因（不可读/哈希失配）；advisory 文案单独披露，重绑仍只由显式
	// 动作触发（不自动重绑）。
	if binding.LegacyNeedsRebind() {
		receipt.LegacyBindingNeedsRebind = true
		receipt.LegacyBindingAdvisory = "旧格式绑定（" + binding.EffectiveSourceKind() + "，document_sha256）：面板可用；建议显式重绑到设计源（design.v2.yaml）以启用设计源主产物（不会自动重绑）。"
	} else {
		receipt.LegacyBindingNeedsRebind = false
		receipt.LegacyBindingAdvisory = ""
	}
	return receipt, nil
}

// Load 校验来源（设计源/旧文档）并写入工程绑定（校验失败=零写入，fail-closed）。
// 609-F：design 来源 → 新绑定 source_kind=design + design_sha256（主产物）；
// document 来源 → 旧格式绑定（source_kind=document，gate 仍要求重绑设计源）。
// 显式重绑（design 覆盖旧 document 绑定）在回执披露写前旧值，不静默改写。
func (s *Service) Load(projectPath, projectUUID, documentPath string) (LoadReceipt, error) {
	projectPath = strings.TrimSpace(projectPath)
	projectUUID = strings.TrimSpace(projectUUID)
	documentPath = strings.TrimSpace(documentPath)
	if projectPath == "" || projectUUID == "" {
		return LoadReceipt{}, errf(ErrCodeInvalidInput, "load 需要 project_path 与 project_uuid（got path=%q uuid=%q）", projectPath, projectUUID)
	}
	if documentPath == "" {
		return LoadReceipt{}, errf(ErrCodeInvalidInput, "load 需要 document_path")
	}
	agentRoot, err := ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		return LoadReceipt{}, err
	}
	absDoc, err := filepath.Abs(documentPath)
	if err != nil {
		return LoadReceipt{}, errf(ErrCodeInvalidInput, "document_path 无法解析: %v", err)
	}
	source, err := loadSourceLesson(absDoc)
	if err != nil {
		return LoadReceipt{}, err
	}
	// 写前读旧绑定（损坏绑定不静默覆盖：如实报错；旧值进回执供重绑披露）。
	previous, hadPrevious, err := LoadBinding(agentRoot)
	if err != nil {
		return LoadReceipt{}, err
	}
	binding := bindingForSource(source, absDoc, BindingSourceLoaded, s.clock())
	if err := SaveBinding(agentRoot, binding); err != nil {
		return LoadReceipt{}, err
	}
	receipt := loadReceipt(binding, source, projectPath, projectUUID, false)
	if hadPrevious && previous.LegacyNeedsRebind() && binding.SourceKind == BindingSourceKindDesign {
		receipt.ReboundFromLegacy = true
		receipt.PreviousSourceKind = previous.EffectiveSourceKind()
		receipt.PreviousDocumentSHA256 = previous.DocumentSHA256
	}
	return receipt, nil
}

// Create 校验来源（设计源/旧文档）→ 建工程（注入缝）→ 绑定 → 返回工程身份与摘要。
// 校验先于任何写盘/命令下发（来源不合法时零副作用）。609-F：design 来源为新
// 建乐局主产物；document 来源保留旧格式路径（回执 legacy 标记，不假装是设计源）。
func (s *Service) Create(ctx context.Context, req CreateRequest) (LoadReceipt, error) {
	documentPath := strings.TrimSpace(req.DocumentPath)
	if documentPath == "" {
		return LoadReceipt{}, errf(ErrCodeInvalidInput, "create 需要 document_path")
	}
	absDoc, err := filepath.Abs(documentPath)
	if err != nil {
		return LoadReceipt{}, errf(ErrCodeInvalidInput, "document_path 无法解析: %v", err)
	}
	source, err := loadSourceLesson(absDoc)
	if err != nil {
		return LoadReceipt{}, err
	}

	targetPath, err := resolveCreateTarget(req, source.DocumentID)
	if err != nil {
		return LoadReceipt{}, err
	}
	if _, statErr := os.Stat(targetPath); statErr == nil {
		return LoadReceipt{}, &Error{
			Code:    ErrCodeProjectExists,
			Message: "目标工程文件已存在（create 不覆盖已有工程）: " + targetPath,
		}
	}
	if s == nil || s.Creator == nil {
		return LoadReceipt{}, errf(ErrCodeSeamNotConfigured,
			"建工程缝未注入（create 需要内核 new_project/save_as_project 命令面）——拒绝假装建好工程")
	}
	if mkErr := os.MkdirAll(filepath.Dir(targetPath), 0o755); mkErr != nil {
		return LoadReceipt{}, &Error{Code: ErrCodeProjectCreateFailed, Message: "工程目录不可创建: " + mkErr.Error()}
	}
	created, err := s.Creator.CreateProject(ctx, ProjectCreateRequest{
		ProjectName: strings.TrimSpace(req.ProjectName),
		TargetPath:  targetPath,
	})
	if err != nil {
		return LoadReceipt{}, &Error{Code: ErrCodeProjectCreateFailed, Message: "建工程失败: " + err.Error()}
	}
	if strings.TrimSpace(created.ProjectPath) == "" || strings.TrimSpace(created.ProjectUUID) == "" {
		return LoadReceipt{}, &Error{
			Code:    ErrCodeProjectCreateFailed,
			Message: "建工程回执缺 project_path/project_uuid（无法绑定；拒绝猜路径）",
		}
	}
	agentRoot, err := ResolveAgentRoot(created.ProjectPath, created.ProjectUUID)
	if err != nil {
		return LoadReceipt{}, err
	}
	binding := bindingForSource(source, absDoc, BindingSourceCreated, s.clock())
	if err := SaveBinding(agentRoot, binding); err != nil {
		return LoadReceipt{}, err
	}
	return loadReceipt(binding, source, created.ProjectPath, created.ProjectUUID, true), nil
}

// sourceLesson 是一份已识别并校验的课程来源（609-F 入口统一面）。
type sourceLesson struct {
	Kind          string
	SchemaVersion string
	LessonID      string
	DocumentID    string
	Data          []byte
	Document      *ValidatedDocument   // document 来源（旧格式）
	Design        *legamedesign.Design // design 来源（v3 设计源）
}

// loadSourceLesson 读文件 → IdentifySource → 按来源校验（失败=零写入/fail-closed）：
//   - design：legamedesign.Parse（Parse 含 Validate，E 级阻断）；
//   - document：ParseDocument + ValidateDocument（旧格式路径；行为维旧）。
func loadSourceLesson(absPath string) (*sourceLesson, error) {
	data, err := os.ReadFile(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &Error{Code: ErrCodeDocumentMissing, Message: fmt.Sprintf("乐局来源不存在: %s", absPath)}
		}
		return nil, &Error{Code: ErrCodeDocumentMissing, Message: fmt.Sprintf("乐局来源不可读: %s: %v", absPath, err)}
	}
	identified, err := IdentifySource(data)
	if err != nil {
		return nil, err
	}
	source := &sourceLesson{
		Kind:          identified.Kind,
		SchemaVersion: identified.SchemaVersion,
		Data:          data,
	}
	switch identified.Kind {
	case SourceKindDesign:
		design, report := legamedesign.Parse(data)
		if design == nil || report.HasErrors() {
			return nil, &Error{Code: ErrCodeInvalidDocument, Message: "设计源校验失败: " + report.String()}
		}
		source.Design = design
		source.LessonID = design.ID
		source.DocumentID = design.ID
	case SourceKindDocument:
		doc, parseErr := ParseDocument(data)
		if parseErr != nil {
			return nil, parseErr
		}
		validated, validateErr := ValidateDocument(doc, filepath.Dir(absPath))
		if validateErr != nil {
			return nil, validateErr
		}
		source.Document = validated
		source.LessonID = validated.Document.LessonID
		source.DocumentID = validated.Document.ID
	default:
		return nil, &Error{Code: ErrCodeInvalidDocument, Message: "入口来源种类未知: " + identified.Kind}
	}
	return source, nil
}

// bindingForSource 由已校验来源构造绑定记录：design 绑设计源字节 sha256（主产物），
// document 绑旧文档 sha256（legacy；gate 仍要求重绑设计源）。
func bindingForSource(source *sourceLesson, absPath, bindingSource string, now time.Time) Binding {
	binding := Binding{
		LessonID:      source.LessonID,
		SchemaVersion: source.SchemaVersion,
		Source:        bindingSource,
		BoundAt:       now.UTC().Format(time.RFC3339),
		DocumentPath:  absPath,
		DocumentID:    source.DocumentID,
		SourceKind:    source.Kind,
	}
	if source.Kind == SourceKindDesign {
		binding.DesignSHA256 = DocumentSHA256(source.Data)
	} else {
		binding.DocumentSHA256 = DocumentSHA256(source.Data)
	}
	return binding
}

// maxDefaultTargetNameAttempts 是缺省工程名的撞名避让上限：<name>.vit 已存在时
// 依次尝试 <name>_2.vit … <name>_99.vit（共 99 个候选）。显式 project_path 不参与
// 避让——用户点名要的路径已存在仍由 Create fail-closed 报 project_exists。
const maxDefaultTargetNameAttempts = 99

// resolveCreateTarget 决定新工程的保存路径：显式 project_path 优先；否则按
// project_name（缺省=文档 id）落到缺省乐局工程目录，扩展名固定 .vit。
// 缺省名撞名时自动避让：<name>.vit → <name>_2.vit … <name>_99.vit，取第一个
// 不存在的路径；99 个候选都被占用则如实报 project_create_failed（不覆盖）。
func resolveCreateTarget(req CreateRequest, lessonID string) (string, error) {
	if raw := strings.TrimSpace(req.ProjectPath); raw != "" {
		abs, err := filepath.Abs(raw)
		if err != nil {
			return "", errf(ErrCodeInvalidInput, "project_path 无法解析: %v", err)
		}
		if !strings.EqualFold(filepath.Ext(abs), ".vit") {
			return "", errf(ErrCodeInvalidInput, "project_path 必须以 .vit 结尾（内核工程容器格式）: %s", raw)
		}
		return abs, nil
	}
	dir := strings.TrimSpace(os.Getenv(projectsDirEnv))
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil || strings.TrimSpace(home) == "" {
			return "", errf(ErrCodeInvalidInput, "无法解析缺省乐局工程目录（请显式给 project_path）")
		}
		dir = filepath.Join(home, ".vit", "projects")
	}
	name := strings.TrimSpace(req.ProjectName)
	if name == "" {
		name = strings.TrimSpace(lessonID)
	}
	name = safeFileName(name)
	if name == "" {
		return "", errf(ErrCodeInvalidInput, "project_name 与文档 id 均为空，无法生成工程文件名")
	}
	for attempt := 1; attempt <= maxDefaultTargetNameAttempts; attempt++ {
		candidate := defaultTargetPath(dir, name, attempt)
		if _, statErr := os.Stat(candidate); os.IsNotExist(statErr) {
			return candidate, nil
		}
	}
	return "", errf(ErrCodeProjectCreateFailed,
		"缺省工程名 %s.vit 已存在，且 %s_2.vit…%s_99.vit 均被占用（请显式给 project_path）",
		name, name, name)
}

// defaultTargetPath 返回缺省工程名第 attempt 次尝试的目标路径（attempt=1 为原名）。
func defaultTargetPath(dir, name string, attempt int) string {
	if attempt <= 1 {
		return filepath.Join(dir, name+".vit")
	}
	return filepath.Join(dir, fmt.Sprintf("%s_%d.vit", name, attempt))
}

// safeFileName 把工程名收敛为安全文件名（保留字母/数字/CJK/下划线/连字符）。
func safeFileName(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if runes := []rune(out); len(runes) > 64 {
		out = string(runes[:64])
	}
	return out
}

func loadReceipt(binding Binding, source *sourceLesson, projectPath, projectUUID string, created bool) LoadReceipt {
	receipt := LoadReceipt{
		OK:             true,
		LessonID:       binding.LessonID,
		DocumentID:     binding.DocumentID,
		DocumentPath:   binding.DocumentPath,
		DocumentSHA256: binding.DocumentSHA256,
		SchemaVersion:  binding.SchemaVersion,
		Source:         binding.Source,
		BoundAt:        binding.BoundAt,
		ProjectPath:    projectPath,
		ProjectUUID:    projectUUID,
		Created:        created,
		SourceKind:     binding.SourceKind,
		DesignSHA256:   binding.DesignSHA256,
		Legacy:         source != nil && source.Kind == SourceKindDocument,
	}
	if source == nil {
		return receipt
	}
	switch source.Kind {
	case SourceKindDocument:
		if source.Document != nil {
			report := source.Document.Report
			receipt.Steps = report.Steps
			receipt.TeachBlocks = report.TeachBlocks
			receipt.TeachPoints = report.TeachPoints
			receipt.QuestionRefs = report.QuestionRefs
			receipt.BankQuestions = report.BankQuestions
			receipt.MaterialFiles = report.MaterialFiles
		}
	case SourceKindDesign:
		if source.Design != nil {
			steps, teachBlocks, teachPoints, questionRefs, materialFiles := summarizeDesign(source.Design)
			receipt.Steps = steps
			receipt.TeachBlocks = teachBlocks
			receipt.TeachPoints = teachPoints
			receipt.QuestionRefs = questionRefs
			receipt.MaterialFiles = materialFiles
		}
	}
	return receipt
}

// summarizeDesign 由 v3 设计源计算入口摘要计数（与旧文档 LoadReceipt 面同义：
// 步数/讲稿块数/讲稿要点数/题面引用数/材料文件数；不解释内容、不调引擎）。
func summarizeDesign(design *legamedesign.Design) (steps, teachBlocks, teachPoints, questionRefs, materialFiles int) {
	if design == nil {
		return 0, 0, 0, 0, 0
	}
	if design.Flow != nil {
		steps = len(design.Flow.Nodes)
		for i := range design.Flow.Nodes {
			node := &design.Flow.Nodes[i]
			if node.Guidance != nil {
				teachBlocks++
				teachPoints += len(node.Guidance.TeachingPoints)
			}
			for j := range node.Asks {
				if node.Asks[j].Ref != nil && strings.TrimSpace(*node.Asks[j].Ref) != "" {
					questionRefs++
				}
			}
		}
	}
	for i := range design.Materials {
		if design.Materials[i].File != nil && strings.TrimSpace(*design.Materials[i].File) != "" {
			materialFiles++
		}
	}
	return steps, teachBlocks, teachPoints, questionRefs, materialFiles
}
