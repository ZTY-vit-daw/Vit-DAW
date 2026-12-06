package chat

// FIX-LESSON-RESUME-A1-1：`/agent/lesson/start` 恢复路径先 A1 再 A2 的端到端测试。
//
// 620 真栈：工程被覆盖后只剩答题三/鼓，`lesson/start resumed` 仍按「四条都在」返回
// A2 成功，下游编辑器/answer_clip/answer 互斥/seed 全断。本测试用「轨名真值」假内核
// 驱动真实 lessonpreset A1/A2：
//   - resumed + 缺答题一/二 → A1 补建（回执 answer_area.tracks_added）→ A2 成功；
//   - 再次 resumed → A1 幂等（tracks_skipped=4、tracks_added 空）；
//   - A1 声称成功但轨面仍缺（异常内核）→ A2 中文 fail-closed（preset_failed/500）；
//   - 闭集外轨（主旋律）零触碰。
//
// 测试卫生：零进程、零 LLM；会话落 t.TempDir()。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"vit-daw-agent/internal/lessonpreset"
	"vit-daw-agent/internal/lessonrun"
)

// resumeA1Track 是假内核的一条轨（id 稳定，名字可改）。
type resumeA1Track struct {
	id   string
	name string
}

// resumeA1Kernel 是「轨名真值」假内核：add_track/rename_track/set_mute 改轨表，
// silentAdd=true 时建轨命令返回 ok 但不改轨表（模拟异常内核）。
type resumeA1Kernel struct {
	mu        sync.Mutex
	tracks    []resumeA1Track
	nextID    int
	commands  []map[string]any
	silentAdd bool
}

func (k *resumeA1Kernel) addTrack(name string) string {
	k.nextID++
	id := fmt.Sprintf("t%d", k.nextID)
	k.tracks = append(k.tracks, resumeA1Track{id: id, name: name})
	return id
}

func (k *resumeA1Kernel) removeTracks(names ...string) {
	drop := map[string]bool{}
	for _, name := range names {
		drop[name] = true
	}
	kept := make([]resumeA1Track, 0, len(k.tracks))
	for _, track := range k.tracks {
		if !drop[track.name] {
			kept = append(kept, track)
		}
	}
	k.tracks = kept
}

func (k *resumeA1Kernel) names() []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	out := make([]string, 0, len(k.tracks))
	for _, track := range k.tracks {
		out = append(out, track.name)
	}
	return out
}

func (k *resumeA1Kernel) trackByName(name string) (resumeA1Track, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, track := range k.tracks {
		if track.name == name {
			return track, true
		}
	}
	return resumeA1Track{}, false
}

func (k *resumeA1Kernel) send(_ context.Context, cmd map[string]any) (map[string]any, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.commands = append(k.commands, cmd)
	name, _ := cmd["cmd"].(string)
	switch name {
	case "get_project_state":
		rows := make([]any, 0, len(k.tracks))
		for _, track := range k.tracks {
			rows = append(rows, map[string]any{
				"track_id": track.id, "track_name": track.name, "mute": false, "clips": []any{},
			})
		}
		return map[string]any{"status": "ok", "state": map[string]any{"tracks": rows}}, nil
	case "add_track":
		if k.silentAdd {
			k.nextID++
			return map[string]any{"status": "ok", "track_id": fmt.Sprintf("t%d", k.nextID)}, nil
		}
		return map[string]any{"status": "ok", "track_id": k.addTrack(fmt.Sprintf("Track %d", k.nextID+1))}, nil
	case "rename_track":
		trackID, _ := cmd["track_id"].(string)
		newName, _ := cmd["name"].(string)
		if !k.silentAdd {
			for i := range k.tracks {
				if k.tracks[i].id == trackID {
					k.tracks[i].name = newName
				}
			}
		}
		return map[string]any{"status": "ok", "track_id": trackID}, nil
	default:
		// set_mute/set_click/set_time_signature/save_project 等：回 ok（本卡只关心轨面）。
		return map[string]any{"status": "ok"}, nil
	}
}

// commandsFor 返回作用在某 track_id 上的命令名（非只读命令）。
func (k *resumeA1Kernel) commandsFor(trackID string) []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	out := make([]string, 0, 4)
	for _, cmd := range k.commands {
		if cmd["track_id"] == trackID {
			out = append(out, fmt.Sprint(cmd["cmd"]))
		}
	}
	return out
}

// lessonResumeCourse 以 practice1（p1，答题一）为当前步的最小课。
func lessonResumeCourse() *lessonrun.CourseConfig {
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "p1", Kind: lessonrun.KindPractice1Form, Title: "实践一", Form: "free_curve",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "s20_closing", Kind: lessonrun.KindClosing, Title: "收局"},
	}}
}

// lessonResumeTestServer 建 `/agent/lesson/start` 端点（真 lessonpreset A1/A2）。
func lessonResumeTestServer(t *testing.T, kernel *resumeA1Kernel) (*httptest.Server, string, string) {
	t.Helper()
	engine := lessonrun.NewEngine(lessonrun.Options{
		Course:      lessonResumeCourse(),
		BankPath:    filepath.Join(lessonPkgDir(t), "..", "lessonrun", "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(lessonPkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     lessonpreset.NewRunPresetRunner(kernel.send),
		Notes:       &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}},
		Saver:       &lessonFakeSaver{},
	})
	server := &Server{lessonRun: engine}
	stub := httptest.NewServer(http.HandlerFunc(server.handleLessonStart))
	t.Cleanup(stub.Close)
	return stub, filepath.Join(t.TempDir(), "proj.vit"), "uuid-resume-a1-chat"
}

func lessonStartPost(t *testing.T, stub *httptest.Server, body map[string]any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	resp, err := http.Post(stub.URL, "application/json", strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("POST /agent/lesson/start: %v", err)
	}
	defer resp.Body.Close()
	var decoded map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode start: %v", err)
	}
	return resp.StatusCode, decoded
}

func startBody(projectPath, uuid string) map[string]any {
	return map[string]any{"project_path": projectPath, "project_uuid": uuid, "conversation_id": "c"}
}

// TestLessonStartResumeRunsA1AndRestoresAnswerTracks resumed + 缺答题一/二：
// A1 补建（answer_area.tracks_added）→ A2 成功；再次 resumed=A1 幂等。
func TestLessonStartResumeRunsA1AndRestoresAnswerTracks(t *testing.T) {
	kernel := &resumeA1Kernel{}
	stub, path, uuid := lessonResumeTestServer(t, kernel)
	status, fresh := lessonStartPost(t, stub, startBody(path, uuid))
	if status != http.StatusOK || fresh["resumed"] != false {
		t.Fatalf("fresh start 应 200/resumed=false，got %d %v", status, fresh)
	}
	if area, _ := fresh["answer_area"].(map[string]any); area == nil || len(area["tracks_added"].([]any)) != 4 {
		t.Fatalf("fresh start 应含 A1 四条 tracks_added：%v", fresh["answer_area"])
	}
	if names := kernel.names(); len(names) != 4 {
		t.Fatalf("fresh start 后应有四条答题轨：%v", names)
	}

	// 模拟 620：答题一/二丢失（只剩答题三/鼓）。
	kernel.removeTracks("答题一", "答题二")
	if names := kernel.names(); len(names) != 2 {
		t.Fatalf("缺轨模拟失败：%v", names)
	}
	status, resumed := lessonStartPost(t, stub, startBody(path, uuid))
	if status != http.StatusOK || resumed["resumed"] != true {
		t.Fatalf("resume 应 200/resumed=true，got %d %v", status, resumed)
	}
	area, _ := resumed["answer_area"].(map[string]any)
	if area == nil {
		t.Fatalf("resumed 回执缺 answer_area（A1 结果）：%v", resumed)
	}
	added, _ := area["tracks_added"].([]any)
	if len(added) != 2 || added[0] != "答题一" || added[1] != "答题二" {
		t.Fatalf("A1 应在 resumed 补建答题一/二，got %v", area["tracks_added"])
	}
	if names := kernel.names(); len(names) != 4 {
		t.Fatalf("resumed A1 后应恢复四条答题轨：%v", names)
	}
	preset, _ := resumed["preset"].(map[string]any)
	if preset == nil || preset["unmuted_track"] != "答题一" {
		t.Fatalf("resumed A2 回执应 unmuted 答题一：%v", resumed["preset"])
	}

	// 第三次 resumed：A1 幂等（tracks_added 空、tracks_skipped=4），A2 仍成功。
	status, again := lessonStartPost(t, stub, startBody(path, uuid))
	if status != http.StatusOK {
		t.Fatalf("第二次 resume 应 200，got %d %v", status, again)
	}
	againArea, _ := again["answer_area"].(map[string]any)
	if againArea == nil {
		t.Fatalf("第二次 resume 缺 answer_area：%v", again)
	}
	if added, _ := againArea["tracks_added"].([]any); len(added) != 0 {
		t.Fatalf("幂等 resume 不得再补建轨，got %v", againArea["tracks_added"])
	}
	if skipped, _ := againArea["tracks_skipped"].([]any); len(skipped) != 4 {
		t.Fatalf("幂等 resume 应披露 tracks_skipped=4，got %v", againArea["tracks_skipped"])
	}
}

// TestLessonStartResumeKeepsNonClosedSetTracks 闭集外轨（主旋律）零触碰：不 rename/不 set_mute。
func TestLessonStartResumeKeepsNonClosedSetTracks(t *testing.T) {
	kernel := &resumeA1Kernel{}
	melodyID := kernel.addTrack("主旋律")
	stub, path, uuid := lessonResumeTestServer(t, kernel)
	if status, receipt := lessonStartPost(t, stub, startBody(path, uuid)); status != http.StatusOK {
		t.Fatalf("fresh start 应 200，got %d %v", status, receipt)
	}
	if status, receipt := lessonStartPost(t, stub, startBody(path, uuid)); status != http.StatusOK {
		t.Fatalf("resume 应 200，got %d %v", status, receipt)
	}
	if track, found := kernel.trackByName("主旋律"); !found || track.id != melodyID {
		t.Fatalf("闭集外轨应原样保留：found=%v track=%+v", found, track)
	}
	if commands := kernel.commandsFor(melodyID); len(commands) != 0 {
		t.Fatalf("闭集外轨不得被预置触碰，got %v", commands)
	}
}

// TestLessonStartResumeA2FailsClosedWhenTracksStillMissing A1 声称成功但轨面仍缺（异常
// 内核）→ A2 中文 fail-closed（preset_failed/500），不假装成功。
func TestLessonStartResumeA2FailsClosedWhenTracksStillMissing(t *testing.T) {
	kernel := &resumeA1Kernel{silentAdd: true}
	stub, path, uuid := lessonResumeTestServer(t, kernel)
	// fresh start 只跑 A1（异常内核下 A1 自报成功、轨表仍空）。
	if status, receipt := lessonStartPost(t, stub, startBody(path, uuid)); status != http.StatusOK {
		t.Fatalf("fresh start 应 200（A1 自报成功），got %d %v", status, receipt)
	}
	if names := kernel.names(); len(names) != 0 {
		t.Fatalf("异常内核轨表应为空：%v", names)
	}
	status, receipt := lessonStartPost(t, stub, startBody(path, uuid))
	if status != http.StatusInternalServerError {
		t.Fatalf("A2 缺轨应 500 preset_failed，got %d %v", status, receipt)
	}
	errEnvelope, _ := receipt["error"].(map[string]any)
	if errEnvelope == nil || errEnvelope["code"] != lessonrun.ErrCodePresetFailed {
		t.Fatalf("失败码应 preset_failed：%v", receipt)
	}
	message, _ := errEnvelope["message"].(string)
	if !strings.Contains(message, "答题轨缺失") || !strings.Contains(message, "fail-closed") {
		t.Fatalf("A2 失败消息应中文点名缺轨/fail-closed，got %q", message)
	}
}
