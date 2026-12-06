package chat

// 527 LESSON-FINALVERSION-1 第二步：S19 成曲两版端点（契约 §4 端点形状；
// 443 material_score / 511 lesson mux 形态——面板直连 HTTP，非 /agent/invoke
// 工具面、非 chat 白名单 LLM 面）。两行 mux + 装配行在 server.go（本卡文件域）。

import (
	"encoding/json"
	"net/http"
)

// handleLessonVersionsStatus 实现 GET /agent/lesson/versions/status（只读；
// A13 exists=false 空视图；ready=T10 呈现侧解禁信号——引擎不改 E8 面）。
func (s *Server) handleLessonVersionsStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "GET required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	receipt, err := engine.VersionsStatus(r.URL.Query().Get("project_path"), r.URL.Query().Get("project_uuid"))
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

// handleLessonVersionsPrepare 实现 POST /agent/lesson/versions/prepare（S19 单版
// YuE2 生成；FIX-S19-YUE2-SINGLE-1）。同步执行（两段生成，长时延），生成中
// 可用 POST /agent/lesson/versions/cancel 取消（或客户端断连取消）。
func (s *Server) handleLessonVersionsPrepare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	var req lessonProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := engine.VersionsPrepare(r.Context(), req.ProjectPath, req.ProjectUUID)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

// handleLessonVersionsCancel 实现 POST /agent/lesson/versions/cancel（FIX-S19-
// YUE2-SINGLE-1）：取消该工程在飞的 YuE2 生成（幂等；无在飞=cancelled=false）。
// 在飞的 prepare 随后以 versions_cancelled 失败并把失败游标落 status.last_error。
func (s *Server) handleLessonVersionsCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	var req lessonProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return
	}
	cancelled, err := engine.VersionsCancel(req.ProjectPath, req.ProjectUUID)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": cancelled})
}
