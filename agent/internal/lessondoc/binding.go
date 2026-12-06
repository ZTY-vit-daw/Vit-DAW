package lessondoc

// 工程绑定（LESSON-DOC-LOAD-1 目标 2）：`.vit_agent/<project_uuid>/lesson/
// binding.json` = 文档身份 + 加载时实测 hash + 来源 + 绑定时间。agent 存储根
// 由 projectstore.Resolve 派生（与 lessonrun/store.go 同一布局与隔离键）；
// 写入=同目录临时文件 + rename 原子替换，失败如实上抛（binding_failed）。

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"vit-daw-agent/internal/projectstore"
)

// 布局常量（与 lessonrun 的 lesson 目录同构；binding.json 与 session.json 并列）。
const (
	LessonDirName   = "lesson"
	BindingFileName = "binding.json"
)

// 绑定来源种类闭集（609-F）：binding.json 的 source_kind 取值；旧记录缺省 =
// 迁移前旧绑定（只有 document_sha256），按 legacy 处理（fail-closed 到重绑提示）。
const (
	BindingSourceKindDesign   = SourceKindDesign
	BindingSourceKindDocument = SourceKindDocument
)

// BindingSchemaKindLegacy 是旧绑定（缺 source_kind）的披露值（status source_kind 面）。
const BindingSchemaKindLegacy = "legacy"

// Binding 是工程→乐局文档的绑定记录（JSON 往返即持久化）。
type Binding struct {
	// LessonID 是课程绑定键（文档 lesson_id）。
	LessonID string `json:"lesson_id"`
	// DocumentSHA256 是加载时实测文档 sha256（status 的 hash_match 依据）。
	DocumentSHA256 string `json:"document_sha256"`
	// SchemaVersion 是文档 schema_version（面板 gate 的版本披露面）。
	SchemaVersion string `json:"schema_version"`
	// Source 是绑定来源闭集：created | loaded。
	Source string `json:"source"`
	// BoundAt 是绑定时间（RFC3339，注入时钟）。
	BoundAt string `json:"bound_at"`
	// DocumentPath 是加载时的文档绝对路径（hash_match 复算依据；卡面字段表
	// 之外的 additive 字段——没有它无法在 status 时重算 hash）。
	DocumentPath string `json:"document_path"`
	// DocumentID 是文档 id（additive 披露面）。
	DocumentID string `json:"document_id,omitempty"`
	// SourceKind 是课程来源种类闭集 {design, document}（609-F additive；旧记录
	// 缺省 = 迁移前旧绑定，只按 document_sha256 语义读取，gate 关闭要求显式重绑）。
	SourceKind string `json:"source_kind,omitempty"`
	// DesignSHA256 是设计源字节 sha256（source_kind=design 时必填；旧绑定缺省）。
	DesignSHA256 string `json:"design_sha256,omitempty"`
}

// LegacyNeedsRebind 报告该绑定是否必须显式重绑到设计源才能开 gate：
// 旧绑定（缺 source_kind）与显式 document 绑定都属 legacy（旧文档不再是新绑定
// 主产物；显式重绑=Load 设计源覆盖写入，不静默改写）。
func (b Binding) LegacyNeedsRebind() bool { return b.SourceKind != BindingSourceKindDesign }

// EffectiveSourceKind 返回 status 披露的来源种类（旧绑定缺省=legacy）。
func (b Binding) EffectiveSourceKind() string {
	if strings.TrimSpace(b.SourceKind) == "" {
		return BindingSchemaKindLegacy
	}
	return b.SourceKind
}

// SourceSHA256 返回参与 gate 校验的字节哈希（design→design_sha256；其余→document_sha256）。
func (b Binding) SourceSHA256() string {
	if b.SourceKind == BindingSourceKindDesign {
		return b.DesignSHA256
	}
	return b.DocumentSHA256
}

// isSHA256Hex 报告 64 位小写十六进制形态（design_sha256 形态校验，fail-closed）。
func isSHA256Hex(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// validateBinding 是写入/读取共用的完整性校验（609-F 兼容扩展）：
//   - lesson_id 必填；
//   - source_kind=design → design_sha256 必填且 64 位小写 hex；
//   - source_kind=document 或缺省（旧绑定）→ document_sha256 必填；
//   - source_kind 闭集外 = 拒绝（不静默降级）。
func validateBinding(binding Binding) error {
	if strings.TrimSpace(binding.LessonID) == "" {
		return errf(ErrCodeInvalidInput, "绑定记录缺 lesson_id（拒绝写入/读取不完整绑定）")
	}
	switch binding.SourceKind {
	case BindingSourceKindDesign:
		if !isSHA256Hex(binding.DesignSHA256) {
			return errf(ErrCodeInvalidInput, "绑定记录 source_kind=design 须带 64 位小写十六进制 design_sha256（got %q）", binding.DesignSHA256)
		}
	case BindingSourceKindDocument, "":
		if strings.TrimSpace(binding.DocumentSHA256) == "" {
			return errf(ErrCodeInvalidInput, "绑定记录缺 document_sha256（拒绝写入/读取不完整绑定）")
		}
	default:
		return errf(ErrCodeInvalidInput, "绑定记录 source_kind 枚举外取值 %q（闭集: design|document）", binding.SourceKind)
	}
	return nil
}

// BindingPath 返回绑定文件绝对路径（agentRoot = .vit_agent/<projectUUID>）。
func BindingPath(agentRoot string) string {
	return filepath.Join(agentRoot, LessonDirName, BindingFileName)
}

// SaveBinding 原子写穿绑定（同目录临时文件 + rename；旧文件不被半写破坏）。
func SaveBinding(agentRoot string, binding Binding) error {
	if strings.TrimSpace(agentRoot) == "" {
		return errf(ErrCodeInvalidInput, "绑定写入缺少 agent 存储根")
	}
	if err := validateBinding(binding); err != nil {
		return err
	}
	data, err := json.MarshalIndent(binding, "", "  ")
	if err != nil {
		return &Error{Code: ErrCodeBindingFailed, Message: fmt.Sprintf("绑定序列化失败: %v", err)}
	}
	data = append(data, '\n')
	if err := writeFileAtomic(BindingPath(agentRoot), data, 0o600); err != nil {
		return &Error{Code: ErrCodeBindingFailed, Message: fmt.Sprintf("绑定写入失败 %s: %v", BindingPath(agentRoot), err)}
	}
	return nil
}

// LoadBinding 读取绑定：不存在=(zero,false,nil)（未绑定是正常态，不报错）；
// 损坏/不可解析=错误（fail-honest，不把坏绑定当未绑定吞掉）。
func LoadBinding(agentRoot string) (Binding, bool, error) {
	data, err := os.ReadFile(BindingPath(agentRoot))
	if err != nil {
		if os.IsNotExist(err) {
			return Binding{}, false, nil
		}
		return Binding{}, false, &Error{Code: ErrCodeBindingFailed, Message: fmt.Sprintf("绑定读取失败 %s: %v", BindingPath(agentRoot), err)}
	}
	var binding Binding
	if err := json.Unmarshal(data, &binding); err != nil {
		return Binding{}, false, &Error{Code: ErrCodeBindingFailed, Message: fmt.Sprintf("绑定记录损坏（JSON 解析失败）%s: %v", BindingPath(agentRoot), err)}
	}
	if err := validateBinding(binding); err != nil {
		return Binding{}, false, &Error{Code: ErrCodeBindingFailed, Message: fmt.Sprintf("绑定记录不完整/不兼容 %s: %v", BindingPath(agentRoot), err)}
	}
	return binding, true, nil
}

// ResolveAgentRoot 由工程身份派生 agent 存储根（路径一律由 store 派生，调用方
// 不给路径——与 lessonrun/engine.go agentRoot 同型）。
func ResolveAgentRoot(projectPath, projectUUID string) (string, error) {
	roots, err := projectstore.Resolve(projectPath, projectUUID)
	if err != nil {
		return "", errf(ErrCodeInvalidInput, "%v", err)
	}
	return roots.Agent, nil
}

// writeFileAtomic 同目录临时文件 + rename（lessonrun/store.go 同款，防半写）。
func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(mode); err != nil {
		_ = temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempName, path)
}
