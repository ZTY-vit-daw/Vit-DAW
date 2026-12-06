// Package lessondoc：乐局文档（vit.lesson_document.v0）的模型/加载/校验/绑定
// 链（LESSON-DOC-LOAD-1）。
//
// 职责边界（卡面）：本包只做「文档是权威 → 工程绑定」这一层——
//   - 解析 + fail-closed 校验（schema_version / id / 21 步 / step_id 唯一 /
//     kind 闭集 / 题目引用经 lessonbank 三验可解析 / materials+bank 引用文件
//     存在），错误逐项披露（Problems），不吞、不猜测修补；
//   - 工程绑定 `.vit_agent/<uuid>/lesson/binding.json`（原子写、JSON 往返）；
//   - status / load / create 三个用例的纯 Go 服务面（HTTP 端点装配在
//     internal/chat/server.go，本包零 HTTP、零进程、零内核直连——建工程经
//     注入的 ProjectCreator 缝）。
//
// 零栈红线：本包不启动内核/agent/Godot、不调 LLM。课程引擎（lessonrun）只作为
// kind 闭集与 lesson id 的只读常量来源，本包不改其行为。
package lessondoc

import (
	"fmt"
	"strings"
)

// 错误码闭集（HTTP 映射在 chat/server.go 的 lessonDocumentErrorStatus）。
const (
	// ErrCodeInvalidInput 入参缺失/形状不合法（400）。
	ErrCodeInvalidInput = "invalid_input"
	// ErrCodeDocumentMissing 文档文件不存在或不可读（404）。
	ErrCodeDocumentMissing = "document_missing"
	// ErrCodeSchemaUnsupported 文档 schema_version 不受支持（422）。
	ErrCodeSchemaUnsupported = "schema_unsupported"
	// ErrCodeInvalidDocument 文档结构性校验失败（422；Problems 逐项披露）。
	ErrCodeInvalidDocument = "invalid_document"
	// ErrCodeBankIntegrity 题库加载三验或题目引用不可解析（422）。
	ErrCodeBankIntegrity = "bank_integrity"
	// ErrCodeBindingFailed 绑定读写失败（500）。
	ErrCodeBindingFailed = "binding_failed"
	// ErrCodeProjectCreateFailed 建工程缝失败（500/502）。
	ErrCodeProjectCreateFailed = "project_create_failed"
	// ErrCodeProjectExists create 目标工程文件已存在（409，fail-closed 不覆盖）。
	ErrCodeProjectExists = "project_exists"
	// ErrCodeSeamNotConfigured 建工程缝未注入（503，诚实披露）。
	ErrCodeSeamNotConfigured = "seam_not_configured"
)

// Error 是乐局文档链的统一错误（Code 闭集 + Message + Problems 逐项披露）。
type Error struct {
	Code     string   `json:"code"`
	Message  string   `json:"message"`
	Problems []string `json:"problems,omitempty"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if len(e.Problems) == 0 {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s [%s]", e.Code, e.Message, strings.Join(e.Problems, "；"))
}

func errf(code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// errorWithProblems 把逐项问题聚合进 Message（同一错误只披露一次原因列表）。
func errorWithProblems(code, headline string, problems []string) *Error {
	copied := append([]string(nil), problems...)
	return &Error{
		Code:     code,
		Message:  fmt.Sprintf("%s %d 项: %s", headline, len(copied), strings.Join(copied, "；")),
		Problems: copied,
	}
}
