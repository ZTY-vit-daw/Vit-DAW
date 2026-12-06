package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"vit-daw-agent/internal/kernel"
)

// LESSON-AUDITION-WIDGET-1（518 / 503-W-4）：材料试听只读桥。
//
// 形态裁定（卡面目标 1）：照 443 material_score 只读端点形态——课程面板直连
// HTTP 端点，非 /agent/invoke 工具面、非 chat 白名单（LLM 面）。三端点直连
// 510 KERNEL-MATERIAL-AUDITION-1 内核命令：
//
//	POST /agent/lesson/audition/play_material   → audition.play_material
//	POST /agent/lesson/audition/stop_material   → audition.stop_material
//	POST /agent/lesson/audition/status_material → audition.status_material
//
// 只读性：510 材料面借用既有 Audition Preview Plane 的读/混音面，不持
// EditGetter、零工程写路径（KERNEL-MATERIAL-AUDITION-1 组 D 断言）；本桥只做
// 转发与回执透传，不更新会话快照、不发 chat 事件（audition_material.* 事件
// 不带 "audition." 前缀，天然不进 ingestAuditionTelemetry）。
//
// fail-honest：内核回执原样透传（status/command/message/session 或
// status/command/code/message），原因码不翻译不吞——
// material_range_out_of_bounds / candidate_audio_unreadable 等按 409 显形。
// 客户端（webui MaterialAudition 控件）按 code 直显。

// materialAuditionKernelClient is the 510 material audition command face.
// Declared separately from auditionCommandClient so the A/B face contract and
// its test fakes stay untouched; the production kernel.Client implements both.
type materialAuditionKernelClient interface {
	AuditionPlayMaterial(context.Context, kernel.AuditionMaterialRequest) (*kernel.VSPCommandResult, error)
	AuditionStopMaterial(context.Context, string) (*kernel.VSPCommandResult, error)
	AuditionStatusMaterial(context.Context, string) (*kernel.VSPCommandResult, error)
}

type materialAuditionRequest struct {
	SessionID       string   `json:"session_id"`
	AudioFilePath   string   `json:"audio_file_path"`
	MaterialID      string   `json:"material_id,omitempty"`
	StartSeconds    *float64 `json:"start_seconds,omitempty"`
	DurationSeconds *float64 `json:"duration_seconds,omitempty"`
}

// materialAuditionSession extracts the session object from the 510 reply the
// same way auditionReplySession does (legacy_reply first, then payload/response
// fallbacks), without the A/B-face conversation plumbing.
func materialAuditionReply(result *kernel.VSPCommandResult) map[string]any {
	if result == nil {
		return nil
	}
	return result.LegacyLikeReply()
}

func (s *Server) materialAuditionKernel() materialAuditionKernelClient {
	if s == nil || s.auditionKernel == nil {
		return nil
	}
	client, _ := s.auditionKernel.(materialAuditionKernelClient)
	return client
}

func (s *Server) handleMaterialAuditionPlay(w http.ResponseWriter, r *http.Request) {
	s.handleMaterialAuditionCommand(w, r, materialAuditionActionPlay)
}

func (s *Server) handleMaterialAuditionStop(w http.ResponseWriter, r *http.Request) {
	s.handleMaterialAuditionCommand(w, r, materialAuditionActionStop)
}

func (s *Server) handleMaterialAuditionStatus(w http.ResponseWriter, r *http.Request) {
	s.handleMaterialAuditionCommand(w, r, materialAuditionActionStatus)
}

type materialAuditionAction string

const (
	materialAuditionActionPlay   materialAuditionAction = "play"
	materialAuditionActionStop   materialAuditionAction = "stop"
	materialAuditionActionStatus materialAuditionAction = "status"
)

func (s *Server) handleMaterialAuditionCommand(w http.ResponseWriter, r *http.Request, action materialAuditionAction) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "code": "method_not_allowed", "message": "POST required"})
		return
	}
	var request materialAuditionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "code": "validation_error", "message": err.Error()})
		return
	}
	if strings.TrimSpace(request.SessionID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "code": "validation_error", "message": "session_id is required"})
		return
	}
	client := s.materialAuditionKernel()
	if client == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "error", "code": "kernel_unavailable", "message": "kernel unavailable"})
		return
	}
	var result *kernel.VSPCommandResult
	var err error
	switch action {
	case materialAuditionActionPlay:
		if strings.TrimSpace(request.AudioFilePath) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "code": "validation_error", "message": "audio_file_path is required"})
			return
		}
		result, err = client.AuditionPlayMaterial(r.Context(), kernel.AuditionMaterialRequest{
			SessionID:       request.SessionID,
			AudioFilePath:   request.AudioFilePath,
			MaterialID:      request.MaterialID,
			StartSeconds:    request.StartSeconds,
			DurationSeconds: request.DurationSeconds,
		})
	case materialAuditionActionStop:
		result, err = client.AuditionStopMaterial(r.Context(), request.SessionID)
	case materialAuditionActionStatus:
		result, err = client.AuditionStatusMaterial(r.Context(), request.SessionID)
	}
	reply := materialAuditionReply(result)
	if err != nil {
		// Transport-level failure (VSP session/timeout): keep the code face.
		writeJSON(w, http.StatusConflict, map[string]any{"status": "error", "code": "kernel_command_failed", "message": err.Error()})
		return
	}
	if reply == nil {
		writeJSON(w, http.StatusConflict, map[string]any{"status": "error", "code": "kernel_command_empty", "message": "material audition command returned no result"})
		return
	}
	if strings.EqualFold(firstStringFromMap(reply, "status"), "error") {
		// Kernel reason codes pass through verbatim (fail-honest, 510 face).
		failure := map[string]any{"status": "error", "command": reply["command"]}
		if code := firstStringFromMap(reply, "code"); code != "" {
			failure["code"] = code
		} else {
			failure["code"] = "kernel_command_error"
		}
		if message := firstStringFromMap(reply, "message"); message != "" {
			failure["message"] = message
		}
		writeJSON(w, http.StatusConflict, failure)
		return
	}
	writeJSON(w, http.StatusOK, reply)
}
