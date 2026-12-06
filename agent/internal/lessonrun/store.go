package lessonrun

// 会话持久化（契约 §0/§1.4/§5）：.vit_agent/<projectUUID>/lesson/session.json
// 单文件 JSON 往返即持久化；写入=同目录临时文件+rename 原子替换（照搬
// scoredrafts writeFileAtomic 模式）；restore fail-closed（schema/绑定）+
// RestoreReport 计数。路径一律由本包从 agent store root 派生，调用方不给路径。

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// LessonDirName / SessionFileName 是布局常量（契约 §0）。
const (
	LessonDirName   = "lesson"
	SessionFileName = "session.json"
)

// SessionPath 返回会话文件绝对路径（agentRoot = .vit_agent/<projectUUID>）。
func SessionPath(agentRoot string) string {
	return filepath.Join(agentRoot, LessonDirName, SessionFileName)
}

// SaveSession 原子写穿会话状态（schema_version 写前强制置位）。
func SaveSession(agentRoot string, st *SessionState) error {
	if st == nil {
		return fmt.Errorf("lessonrun: save: nil session")
	}
	st.SchemaVersion = StateSchemaVersion
	if st.Events == nil {
		st.Events = []LessonEvent{}
	}
	if st.Records == nil {
		st.Records = []QuestionRecord{}
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("lessonrun: session marshal: %w", err)
	}
	data = append(data, '\n')
	return writeFileAtomic(SessionPath(agentRoot), data, 0o600)
}

// ErrNoSessionOnDisk 是读路径的「工程没有课数据」（A13：调用方按空视图处理，
// 不得因此创建任何文件）。
var ErrNoSessionOnDisk = errors.New("lessonrun: no lesson session on disk")

// LoadSession 读取并 fail-closed 校验会话（契约 §1.4/§5）：
//   - 文件缺失 → ErrNoSessionOnDisk（惰性：不建目录不迁移）；
//   - schema_version 非 vit.lessonrun_state.v0 → ErrSchemaUnsupported；
//   - project_uuid 与当前工程不符 / lesson_id 与课程配置不符 → 绑定 fail-closed
//     （A13 隔离键）；
//   - step_id 不在 roster、state 值不在枚举 → 丢弃并计数（never execute）；
//   - 未知事件种类保留原文并计数（审计完整，不驱动迁移）；
//   - 不变式校验：全部 done 或恰一个 active；违反=状态损坏 fail-closed。
func LoadSession(agentRoot string, projectUUID string, cfg *CourseConfig) (*SessionState, RestoreReport, error) {
	var report RestoreReport
	data, err := os.ReadFile(SessionPath(agentRoot))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, report, ErrNoSessionOnDisk
		}
		return nil, report, fmt.Errorf("lessonrun: session read: %w", err)
	}
	var st SessionState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, report, fmt.Errorf("lessonrun: session unmarshal: %w", err)
	}
	if st.SchemaVersion != StateSchemaVersion {
		return nil, report, &Error{Code: ErrCodeSchemaUnsupported, Message: fmt.Sprintf("session schema_version %q != %q (拒绝执行未知版本状态)", st.SchemaVersion, StateSchemaVersion)}
	}
	if st.ProjectUUID != projectUUID {
		return nil, report, fmt.Errorf("%w: session %q != store %q", ErrProjectMismatch, st.ProjectUUID, projectUUID)
	}
	if cfg != nil && st.LessonID != cfg.LessonID {
		return nil, report, fmt.Errorf("%w: lesson binding %q != course %q", ErrProjectMismatch, st.LessonID, cfg.LessonID)
	}
	known := map[string]bool{}
	for i := range cfg.Steps {
		known[cfg.Steps[i].StepID] = true
	}
	clean := make([]StepState, 0, len(st.Steps))
	for _, s := range st.Steps {
		if cfg != nil && !known[s.StepID] {
			report.DroppedUnknownSteps++
			continue
		}
		if !stepStates[s.State] {
			report.DroppedUnknownStates++
			continue
		}
		if s.Attempt < 0 {
			s.Attempt = 0
		}
		clean = append(clean, s)
	}
	st.Steps = clean
	if st.Events == nil {
		st.Events = []LessonEvent{}
	}
	for _, e := range st.Events {
		if !eventKinds[e.Kind] {
			report.KeptUnknownEvents++
		}
	}
	activeCount := 0
	for _, s := range st.Steps {
		if s.State == StepActive {
			activeCount++
		}
	}
	if activeCount > 1 || (activeCount == 0 && !st.AllStepsDone()) {
		return nil, report, errf(ErrCodeInvalidInput, "inconsistent session: active=%d done=%d total=%d (恰一个 active 或全 done)", activeCount, countDone(&st), len(st.Steps))
	}
	return &st, report, nil
}

func countDone(st *SessionState) int {
	n := 0
	for i := range st.Steps {
		if st.Steps[i].State == StepDone {
			n++
		}
	}
	return n
}

// writeFileAtomic 同目录临时文件+rename（scoredrafts 同款，防半写）。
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
