package chat

// FIX-AUDITION-EXCLUSIVE-1：全局单一活动试听（最后激活者赢）回归测试。
//
// 复现的用户现象：第二个试听播放时，第一个试听的 clip 仍在叠加播放。
// 根因不止 course↔legacy 交叉：legacy 材料状态按 target.Key 隔离，两条不同材料
// 的 legacy 试听也各自起播、互不停；且停 transport 不会让旧 clip 轨消失——下一个
// 试听从 0 秒重新 seek+play 时旧轨仍与新材料同播。
//
// 本文件用 fake kernel（记录命令序 + 轨表静音真值）+ httptest 驱动生产端点，断言：
//   - A 在响请求 B → 先停（stop + transport_clear_loop）再播 B；A 状态 stopped；
//   - 覆盖 course→course / course→legacy / legacy→course / legacy→legacy（任意 key）；
//   - 起播时其它材料试听轨静音、当前轨取消静音（轨级互斥，不是只停 transport）；
//   - stop_ref / legacy stop 后全局静音：所有课程/材料状态 stopped + 材料轨恢复可闻。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"vit-daw-agent/internal/lessonbank"
)

// auditionExclusiveTrack 是 fake kernel 的工程轨真值（add_track/rename_track/set_mute）。
type auditionExclusiveTrack struct {
	id    string
	name  string
	muted bool
}

// auditionExclusiveKernel 是全局试听互斥测试的内核命令面：
// 每次 add_track 返回递增 track_id（复现「每次试听一条新轨」的真实形状），
// get_project_state 回执当前轨表（name/mute 真值），set_mute 改轨表。
type auditionExclusiveKernel struct {
	mu               sync.Mutex
	commands         []map[string]any
	tracks           []*auditionExclusiveTrack
	clips            []any
	trackCounter     int
	clipCounter      int
	pluginCounter    int
	getProjectCalls  int
	setPluginParamNo int
}

func (k *auditionExclusiveKernel) trackByIDLocked(trackID string) *auditionExclusiveTrack {
	for _, track := range k.tracks {
		if track.id == trackID {
			return track
		}
	}
	return nil
}

func (k *auditionExclusiveKernel) send(_ context.Context, cmd map[string]any) (map[string]any, error) {
	name, _ := cmd["cmd"].(string)
	k.mu.Lock()
	defer k.mu.Unlock()
	k.commands = append(k.commands, cmd)
	switch name {
	case "add_track":
		k.trackCounter++
		id := fmt.Sprintf("trk-%d", k.trackCounter)
		k.tracks = append(k.tracks, &auditionExclusiveTrack{id: id, name: id})
		return map[string]any{"status": "ok", "track_id": id}, nil
	case "rename_track":
		trackID, _ := cmd["track_id"].(string)
		if track := k.trackByIDLocked(trackID); track != nil {
			if displayName, ok := cmd["name"].(string); ok && strings.TrimSpace(displayName) != "" {
				track.name = displayName
			}
		}
		return map[string]any{"status": "ok", "track_id": trackID}, nil
	case "import_media_to_track":
		k.clipCounter++
		clipID := fmt.Sprintf("clip-%d", k.clipCounter)
		k.clips = append(k.clips, map[string]any{
			"id": clipID, "track_id": cmd["track_id"], "clip_type": "audio",
			"start_beat": 0.0, "length_beats": 8.0,
		})
		return map[string]any{"status": "ok", "clip_id": clipID, "length": 4.0}, nil
	case "import_midi_to_track":
		k.clipCounter++
		clipID := fmt.Sprintf("clip-%d", k.clipCounter)
		k.clips = append(k.clips, map[string]any{
			"id": clipID, "track_id": cmd["track_id"], "clip_type": "midi",
			"start_beat": 0.0, "length_beats": 8.0,
		})
		return map[string]any{"status": "ok", "clip_id": clipID, "length_seconds": 3.0}, nil
	case "rack_add_node":
		k.pluginCounter++
		id := fmt.Sprintf("plugin-%d", k.pluginCounter)
		return map[string]any{"status": "ok", "plugin_id": id, "node_id": id}, nil
	case "get_project_state":
		k.getProjectCalls++
		tracks := make([]any, 0, len(k.tracks))
		for _, track := range k.tracks {
			tracks = append(tracks, map[string]any{
				"track_id": track.id, "name": track.name, "track_type": "hybrid",
				"mute": track.muted, "muted": track.muted,
			})
		}
		return map[string]any{"status": "ok", "state": map[string]any{
			"music_context": map[string]any{"tempo_bpm": 80.0},
			"tracks":        tracks,
			"clips":         append([]any(nil), k.clips...),
		}}, nil
	case "set_mute":
		trackID, _ := cmd["track_id"].(string)
		if track := k.trackByIDLocked(trackID); track != nil {
			if muted, ok := cmd["mute"].(bool); ok {
				track.muted = muted
			}
		}
		return map[string]any{"status": "ok", "track_id": trackID}, nil
	case "set_plugin_param":
		k.setPluginParamNo++
		value, _ := cmd["value"].(float64)
		return map[string]any{"status": "ok", "actual_normalized_value": value}, nil
	case "play":
		return map[string]any{"status": "ok", "is_playing": true, "position_seconds": 0.0}, nil
	case "stop":
		return map[string]any{"status": "ok", "is_playing": false}, nil
	default:
		return map[string]any{"status": "ok"}, nil
	}
}

// sequence 返回命令名序列（含此次全部请求）。
func (k *auditionExclusiveKernel) sequence() []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	out := make([]string, 0, len(k.commands))
	for _, cmd := range k.commands {
		name, _ := cmd["cmd"].(string)
		out = append(out, name)
	}
	return out
}

// lastIndex 返回命令 name 最后一次出现的位置（-1=未出现）。
func (k *auditionExclusiveKernel) lastIndex(name string) int {
	sequence := k.sequence()
	for index := len(sequence) - 1; index >= 0; index-- {
		if sequence[index] == name {
			return index
		}
	}
	return -1
}

// indexBefore 返回在 before 之前最后一次出现 name 的位置（-1=未出现）。
func (k *auditionExclusiveKernel) indexBefore(name string, before int) int {
	sequence := k.sequence()
	for index := before - 1; index >= 0; index-- {
		if sequence[index] == name {
			return index
		}
	}
	return -1
}

// seedMutedTrack 预置一条工程轨（fake 轨表真值；用于课程/用户轨静音边界）。
func (k *auditionExclusiveKernel) seedMutedTrack(trackID, name string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.tracks = append(k.tracks, &auditionExclusiveTrack{id: trackID, name: name, muted: true})
}

// trackMute 返回轨静音真值（found=false 表示 fake 轨表里没有该轨）。
func (k *auditionExclusiveKernel) trackMute(trackID string) (muted bool, found bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	track := k.trackByIDLocked(trackID)
	if track == nil {
		return false, false
	}
	return track.muted, true
}

// auditionExclusiveTestServer 建课程 ref + legacy 材料两套端点的同进程 httptest 服务。
func auditionExclusiveTestServer(t *testing.T) (*httptest.Server, *auditionExclusiveKernel) {
	t.Helper()
	kernel := &auditionExclusiveKernel{}
	server := &Server{
		lessonKernelSendOverride: kernel.send,
		courseAuditionResolver: &fakeCourseAuditionResolver{sources: map[string]lessonbank.CourseAuditionSource{
			"audio-ref":   {Ref: "audio-ref", Kind: lessonbank.CourseAuditionSourceAudio, FilePath: "D:/design/assets/wav/audio-ref.wav"},
			"audio-ref-2": {Ref: "audio-ref-2", Kind: lessonbank.CourseAuditionSourceAudio, FilePath: "D:/design/assets/wav/audio-ref-2.wav"},
			"midi-ref":    {Ref: "midi-ref", Kind: lessonbank.CourseAuditionSourceMIDI, FilePath: "D:/design/assets/midi/midi-ref.mid"},
		}},
	}
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/lesson/audition/play_ref":
			server.handleCourseAuditionPlay(w, r)
		case "/agent/lesson/audition/stop_ref":
			server.handleCourseAuditionStop(w, r)
		case "/agent/lesson/audition/status_ref":
			server.handleCourseAuditionStatus(w, r)
		case "/agent/legame/audition/material":
			server.handleLegameAuditionMaterial(w, r)
		case "/agent/legame/audition/material/stop":
			server.handleLegameAuditionMaterialStop(w, r)
		case "/agent/legame/audition/material/status":
			server.handleLegameAuditionMaterialStatus(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	return stub, kernel
}

// assertStopBeforePlay 断言「最后激活者赢」：最后一次 play 之前出现过 stop 与
// transport_clear_loop，且 stop 在 play 之后（即先停旧、再起新）。
func assertStopBeforePlay(t *testing.T, kernel *auditionExclusiveKernel, label string) {
	t.Helper()
	sequence := kernel.sequence()
	lastPlay := kernel.lastIndex("play")
	if lastPlay < 0 {
		t.Fatalf("%s: 没有 play 命令（序列=%v）", label, sequence)
	}
	stopIndex := kernel.indexBefore("stop", lastPlay)
	clearIndex := kernel.indexBefore("transport_clear_loop", lastPlay)
	t.Logf("%s: 命令序=%v", label, sequence)
	if stopIndex < 0 || clearIndex < 0 {
		t.Fatalf("%s: 新起播前没有先停旧试听（stop=%d clear_loop=%d，序列=%v）",
			label, stopIndex, clearIndex, sequence)
	}
	if stopIndex > clearIndex {
		t.Fatalf("%s: 停旧序列应为 stop→transport_clear_loop，got stop@%d clear@%d（序列=%v）",
			label, stopIndex, clearIndex, sequence)
	}
}

// TestAuditionExclusiveCourseThenLegacy：课程 ref 在响 → legacy 材料起播：先停课程，再播材料。
func TestAuditionExclusiveCourseThenLegacy(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := auditionExclusiveTestServer(t)
	status, courseReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ex-1", "ref": "audio-ref"})
	if status != http.StatusOK {
		t.Fatalf("课程 ref 起播应 200，got %d %v", status, courseReceipt)
	}
	courseSession := courseAuditionSessionOf(t, courseReceipt)
	courseTrackID, _ := courseSession["track_id"].(string)
	status, materialReceipt := materialPost(t, stub, "/agent/legame/audition/material",
		materialBody(fixture.PlanPath, "n-audio"))
	if status != http.StatusOK || materialReceipt["ok"] != true {
		t.Fatalf("legacy 材料起播应 200/ok，got %d %v", status, materialReceipt)
	}
	assertStopBeforePlay(t, kernel, "course→legacy")
	status, statusReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/status_ref",
		map[string]any{"session_id": "material-audition-ex-1"})
	if status != http.StatusOK || courseAuditionSessionOf(t, statusReceipt)["status"] != "stopped" {
		t.Fatalf("被接管的课程会话应 stopped: %d %v", status, statusReceipt)
	}
	if muted, found := kernel.trackMute(courseTrackID); !found || !muted {
		t.Fatalf("课程试听轨应被静音（轨级互斥）：track=%s muted=%v found=%v", courseTrackID, muted, found)
	}
	materialTrackID, _ := materialReceipt["track_id"].(string)
	if muted, found := kernel.trackMute(materialTrackID); !found || muted {
		t.Fatalf("新材料轨应可闻（unmuted）：track=%s muted=%v found=%v", materialTrackID, muted, found)
	}
}

// TestAuditionExclusiveLegacyThenCourse：legacy 材料在响 → 课程 ref 起播：先停材料，再播课程。
func TestAuditionExclusiveLegacyThenCourse(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := auditionExclusiveTestServer(t)
	status, materialReceipt := materialPost(t, stub, "/agent/legame/audition/material",
		materialBody(fixture.PlanPath, "n-audio"))
	if status != http.StatusOK || materialReceipt["ok"] != true {
		t.Fatalf("legacy 材料起播应 200/ok，got %d %v", status, materialReceipt)
	}
	status, courseReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ex-2", "ref": "audio-ref-2"})
	if status != http.StatusOK {
		t.Fatalf("课程 ref 起播应 200，got %d %v", status, courseReceipt)
	}
	assertStopBeforePlay(t, kernel, "legacy→course")
	status, materialStatus := materialPost(t, stub, "/agent/legame/audition/material/status",
		materialBody(fixture.PlanPath, "n-audio"))
	if status != http.StatusOK || materialStatus["is_playing"] != false {
		t.Fatalf("被接管的 legacy 材料应 is_playing=false: %d %v", status, materialStatus)
	}
	courseSession := courseAuditionSessionOf(t, courseReceipt)
	courseTrackID, _ := courseSession["track_id"].(string)
	if muted, found := kernel.trackMute(courseTrackID); !found || muted {
		t.Fatalf("新课程轨应可闻（unmuted）：track=%s muted=%v found=%v", courseTrackID, muted, found)
	}
	materialTrackID, _ := materialReceipt["track_id"].(string)
	if muted, found := kernel.trackMute(materialTrackID); !found || !muted {
		t.Fatalf("旧材料轨应被静音：track=%s muted=%v found=%v", materialTrackID, muted, found)
	}
}

// TestAuditionExclusiveLegacyThenLegacy：两条不同材料 key 的 legacy 试听也必须互停
// （lead 2026-12-05 取证点：key 隔离导致两条各自起播、互不停）。
func TestAuditionExclusiveLegacyThenLegacy(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := auditionExclusiveTestServer(t)
	status, first := materialPost(t, stub, "/agent/legame/audition/material",
		materialBody(fixture.PlanPath, "n-audio"))
	if status != http.StatusOK || first["ok"] != true {
		t.Fatalf("第一条 legacy 材料起播应 200/ok，got %d %v", status, first)
	}
	status, second := materialPost(t, stub, "/agent/legame/audition/material",
		materialBody(fixture.PlanPath, "n-midi"))
	if status != http.StatusOK || second["ok"] != true {
		t.Fatalf("第二条 legacy 材料起播应 200/ok，got %d %v", status, second)
	}
	assertStopBeforePlay(t, kernel, "legacy→legacy")
	status, firstStatus := materialPost(t, stub, "/agent/legame/audition/material/status",
		materialBody(fixture.PlanPath, "n-audio"))
	if status != http.StatusOK || firstStatus["is_playing"] != false {
		t.Fatalf("第一条 legacy 材料应被第二条接管（is_playing=false）: %d %v", status, firstStatus)
	}
	firstTrackID, _ := first["track_id"].(string)
	secondTrackID, _ := second["track_id"].(string)
	if muted, found := kernel.trackMute(firstTrackID); !found || !muted {
		t.Fatalf("第一条材料轨应被静音：track=%s muted=%v found=%v", firstTrackID, muted, found)
	}
	if muted, found := kernel.trackMute(secondTrackID); !found || muted {
		t.Fatalf("第二条材料轨应可闻：track=%s muted=%v found=%v", secondTrackID, muted, found)
	}
}

// TestAuditionExclusiveCourseThenCourse：课程 ref A 在响 → 课程 ref B：A 停（状态+轨静音），B 播。
func TestAuditionExclusiveCourseThenCourse(t *testing.T) {
	stub, kernel := auditionExclusiveTestServer(t)
	status, first := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ex-3a", "ref": "audio-ref"})
	if status != http.StatusOK {
		t.Fatalf("课程 ref A 起播应 200，got %d %v", status, first)
	}
	status, second := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ex-3b", "ref": "audio-ref-2"})
	if status != http.StatusOK {
		t.Fatalf("课程 ref B 起播应 200，got %d %v", status, second)
	}
	assertStopBeforePlay(t, kernel, "course→course")
	status, firstStatus := courseAuditionPost(t, stub, "/agent/lesson/audition/status_ref",
		map[string]any{"session_id": "material-audition-ex-3a"})
	if status != http.StatusOK || courseAuditionSessionOf(t, firstStatus)["status"] != "stopped" {
		t.Fatalf("课程 ref A 应被 B 接管（stopped）: %d %v", status, firstStatus)
	}
	firstSession := courseAuditionSessionOf(t, first)
	firstTrackID, _ := firstSession["track_id"].(string)
	secondTrackID, _ := courseAuditionSessionOf(t, second)["track_id"].(string)
	if muted, found := kernel.trackMute(firstTrackID); !found || !muted {
		t.Fatalf("A 轨应被静音：track=%s muted=%v found=%v", firstTrackID, muted, found)
	}
	if muted, found := kernel.trackMute(secondTrackID); !found || muted {
		t.Fatalf("B 轨应可闻：track=%s muted=%v found=%v", secondTrackID, muted, found)
	}
}

// TestAuditionExclusiveStopSilencesAll：stop_ref 后全局静音（所有课程/材料会话 stopped、
// 材料轨恢复可闻），而不是只翻被点的那个会话。
func TestAuditionExclusiveStopSilencesAll(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := auditionExclusiveTestServer(t)
	status, courseReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ex-4", "ref": "audio-ref"})
	if status != http.StatusOK {
		t.Fatalf("课程 ref 起播应 200，got %d %v", status, courseReceipt)
	}
	if status, receipt := materialPost(t, stub, "/agent/legame/audition/material",
		materialBody(fixture.PlanPath, "n-audio")); status != http.StatusOK {
		t.Fatalf("legacy 材料起播应 200，got %d %v", status, receipt)
	}
	status, stopReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/stop_ref",
		map[string]any{"session_id": "material-audition-ex-4"})
	if status != http.StatusOK || stopReceipt["command"] != "audition.stop_ref" {
		t.Fatalf("stop_ref 应 200: %d %v", status, stopReceipt)
	}
	if courseAuditionSessionOf(t, stopReceipt)["status"] != "stopped" {
		t.Fatalf("stop_ref 回执应 stopped: %v", stopReceipt)
	}
	status, materialStatus := materialPost(t, stub, "/agent/legame/audition/material/status",
		materialBody(fixture.PlanPath, "n-audio"))
	if status != http.StatusOK || materialStatus["is_playing"] != false {
		t.Fatalf("stop_ref 后 legacy 材料也应停（全局静音）: %d %v", status, materialStatus)
	}
	if muted, found := kernel.trackMute(courseAuditionSessionOf(t, courseReceipt)["track_id"].(string)); !found || muted {
		t.Fatalf("stop 后材料试听轨应恢复可闻：track muted=%v found=%v", muted, found)
	}
	if lastStop := kernel.lastIndex("stop"); lastStop < 0 {
		t.Fatalf("stop_ref 未下发内核 stop 命令（序列=%v）", kernel.sequence())
	}
}

// TestAuditionExclusiveLegacyStopSilencesCourse：legacy stop 后课程状态也必须翻 stopped
// （legacy stop 停的是同一条 transport，不能留下「状态说在响、实际无声」的假象）。
func TestAuditionExclusiveLegacyStopSilencesCourse(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := auditionExclusiveTestServer(t)
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ex-5", "ref": "audio-ref"}); status != http.StatusOK {
		t.Fatalf("课程 ref 起播应 200，got %d %v", status, receipt)
	}
	if status, receipt := materialPost(t, stub, "/agent/legame/audition/material",
		materialBody(fixture.PlanPath, "n-audio")); status != http.StatusOK {
		t.Fatalf("legacy 材料起播应 200，got %d %v", status, receipt)
	}
	status, stopReceipt := materialPost(t, stub, "/agent/legame/audition/material/stop",
		materialBody(fixture.PlanPath, "n-audio"))
	if status != http.StatusOK || stopReceipt["ok"] != true || stopReceipt["is_playing"] != false {
		t.Fatalf("legacy stop 应 200/ok/is_playing=false: %d %v", status, stopReceipt)
	}
	status, courseStatus := courseAuditionPost(t, stub, "/agent/lesson/audition/status_ref",
		map[string]any{"session_id": "material-audition-ex-5"})
	if status != http.StatusOK || courseAuditionSessionOf(t, courseStatus)["status"] != "stopped" {
		t.Fatalf("legacy stop 后课程会话应 stopped: %d %v", status, courseStatus)
	}
	if lastStop := kernel.lastIndex("stop"); lastStop < 0 {
		t.Fatalf("legacy stop 未下发内核 stop 命令（序列=%v）", kernel.sequence())
	}
}

// TestAuditionExclusiveKeepsProjectTrackMute：legacy「已有工程轨」来源（track）不改变
// 该工程/课程轨的静音态——轨级互斥只碰试听装配轨，不碰课程自己的轨（A6 台账口径）。
func TestAuditionExclusiveKeepsProjectTrackMute(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := auditionExclusiveTestServer(t)
	kernel.seedMutedTrack("trk-existing-1", "已有参考轨")
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material",
		materialBody(fixture.PlanPath, "n-track"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("已有轨来源起播应 200/ok，got %d %v", status, receipt)
	}
	if muted, found := kernel.trackMute("trk-existing-1"); !found || !muted {
		t.Fatalf("已有工程轨静音态不得被试听改写：muted=%v found=%v", muted, found)
	}
	if lastPlay := kernel.lastIndex("play"); lastPlay < 0 {
		t.Fatalf("已有轨来源应下发 play（序列=%v）", kernel.sequence())
	}
}

// TestAuditionExclusiveLegacyRequestShapes 是复现证据用例：两条 legacy 不同材料的请求形状
// （record 用，断言只在「第二条起播前有 stop」这一条上）。
func TestAuditionExclusiveLegacyRequestShapes(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := auditionExclusiveTestServer(t)
	firstBody := materialBody(fixture.PlanPath, "n-audio")
	secondBody := materialBody(fixture.PlanPath, "n-midi")
	firstRaw, _ := json.Marshal(firstBody)
	secondRaw, _ := json.Marshal(secondBody)
	t.Logf("legacy 请求 1: POST /agent/legame/audition/material %s", firstRaw)
	status, first := materialPost(t, stub, "/agent/legame/audition/material", firstBody)
	if status != http.StatusOK {
		t.Fatalf("第一条 legacy 材料起播应 200，got %d %v", status, first)
	}
	t.Logf("legacy 请求 2: POST /agent/legame/audition/material %s", secondRaw)
	status, second := materialPost(t, stub, "/agent/legame/audition/material", secondBody)
	if status != http.StatusOK {
		t.Fatalf("第二条 legacy 材料起播应 200，got %d %v", status, second)
	}
	t.Logf("legacy 第一条回执 track=%v playing=%v；第二条回执 track=%v playing=%v",
		first["track_id"], first["is_playing"], second["track_id"], second["is_playing"])
	t.Logf("命令序=%v", kernel.sequence())
	assertStopBeforePlay(t, kernel, "legacy→legacy(evidence)")
}
