package contextruntime

// 537 LEGAME-PERSONA-1 返工 R2：lesson_persona 快照投影测试。
// 旧状态缺省语义（卡 §11 兼容义务）：旧快照 JSON 无 lesson_persona 字段 →
// omitempty 往返逐字节不变；请求上下文缺键/形状不符 → 快照无该字段（=无画像）。
// 有键 → 有界投影（快照边界重申截断，truncated 如实）。

import (
	"encoding/json"
	"strings"
	"testing"
)

// 旧快照 JSON（537 返工前的形状：只有 lesson_context，无 lesson_persona）。
const lessonPersonaLegacySnapshotJSON = `{
  "schema_version": "vit.context.snapshot.v5",
  "created_at": "2026-11-28T10:00:00Z",
  "conversation_id": "conv-old",
  "conversation_summary": {},
  "current_selection": {},
  "daw_state_summary": {},
  "lesson_context": {"schema_version": "vit.edu_jam.lesson_context.v1", "truncated": false},
  "warnings": []
}`

// 旧记录往返：无 lesson_persona 字段的旧快照反序列化再序列化 → 逐字节一致。
func TestLessonPersonaSnapshotLegacyRoundTrip(t *testing.T) {
	var snapshot Snapshot
	if err := json.Unmarshal([]byte(lessonPersonaLegacySnapshotJSON), &snapshot); err != nil {
		t.Fatalf("旧快照反序列化失败: %v", err)
	}
	if snapshot.LessonPersonaContext != nil {
		t.Fatalf("旧记录缺字段应保持 nil（缺省语义=无画像）: %+v", snapshot.LessonPersonaContext)
	}
	reencoded, err := json.Marshal(&snapshot)
	if err != nil {
		t.Fatalf("旧快照再序列化失败: %v", err)
	}
	// 键集不变：再序列化结果不得引入 lesson_persona 键（omitempty 义务）。
	if strings.Contains(string(reencoded), "lesson_persona") {
		t.Fatalf("旧记录往返引入了 lesson_persona 键: %s", reencoded)
	}
	var round map[string]any
	if err := json.Unmarshal([]byte(lessonPersonaLegacySnapshotJSON), &round); err != nil {
		t.Fatalf("基线解析失败: %v", err)
	}
	if _, exists := round["lesson_persona"]; exists {
		t.Fatal("基线夹具不应含 lesson_persona 键")
	}
}

func lessonPersonaBuildInput(persona map[string]any) Input {
	context := map[string]any{}
	if persona != nil {
		context[LessonPersonaContextKey] = persona
	}
	return Input{
		ConversationID: "conv-persona",
		UserText:       "这一步讲的是什么？",
		Context:        context,
		State:          map[string]any{"initialized": true},
	}
}

// Build：请求上下文缺键/空键/形状不符 → 快照无 lesson_persona 字段（=无画像）。
func TestLessonPersonaBuildAbsentKeysStayAbsent(t *testing.T) {
	wrongShape := Input{
		ConversationID: "conv-persona",
		UserText:       "这一步讲的是什么？",
		Context:        map[string]any{LessonPersonaContextKey: "not-a-map"},
		State:          map[string]any{"initialized": true},
	}
	for name, input := range map[string]Input{
		"no_key":      lessonPersonaBuildInput(nil),
		"empty_map":   lessonPersonaBuildInput(map[string]any{}),
		"wrong_shape": wrongShape,
		"contentless": lessonPersonaBuildInput(map[string]any{"schema_version": LessonPersonaSchemaVersion}),
	} {
		snapshot := Build(input, Options{})
		if snapshot.LessonPersonaContext != nil {
			t.Fatalf("%s: 快照不得投影画像: %+v", name, snapshot.LessonPersonaContext)
		}
		if strings.Contains(snapshot.JSON(), "lesson_persona") {
			t.Fatalf("%s: 快照 JSON 不得出现 lesson_persona 键: %s", name, snapshot.JSON())
		}
	}
}

// Build：有键 → 有界投影（双方称呼 + 人设 + truncated 如实）。
func TestLessonPersonaBuildProjectsBoundedPersona(t *testing.T) {
	snapshot := Build(lessonPersonaBuildInput(map[string]any{
		"schema_version": "vit.lesson_persona.v1",
		"user_address":   "小林",
		"vit_address":    "阿维",
		"persona_text":   "像乐队里说话很直的朋友",
		"render_note":    "画像只影响称呼、语气、措辞",
	}), Options{})
	persona := snapshot.LessonPersonaContext
	if persona == nil {
		t.Fatal("有画像键时应投影出 lesson_persona")
	}
	if persona["schema_version"] != LessonPersonaSchemaVersion {
		t.Fatalf("schema_version = %v", persona["schema_version"])
	}
	if persona["user_address"] != "小林" || persona["vit_address"] != "阿维" {
		t.Fatalf("称呼投影丢失: %+v", persona)
	}
	if persona["persona_text"] != "像乐队里说话很直的朋友" {
		t.Fatalf("人设投影丢失: %+v", persona)
	}
	if persona["truncated"] != false {
		t.Fatalf("未截断不得记 truncated: %+v", persona)
	}
	// render_note 是 chat 侧措辞说明，不进快照。
	if _, exists := persona["render_note"]; exists {
		t.Fatalf("render_note 不应进快照: %+v", persona)
	}
	// 快照 JSON 含画像字段（模型请求上下文块的到达面）。
	if !strings.Contains(snapshot.JSON(), "像乐队里说话很直的朋友") {
		t.Fatalf("快照 JSON 未携带人设原文: %s", snapshot.JSON())
	}
}

// Build：越界输入在快照边界截断并记 truncated（防手改 persona.json 越界）。
func TestLessonPersonaBuildBoundsOversizedFields(t *testing.T) {
	snapshot := Build(lessonPersonaBuildInput(map[string]any{
		"schema_version": LessonPersonaSchemaVersion,
		"user_address":   strings.Repeat("林", LessonPersonaAddressMaxRunes+6),
		"vit_address":    strings.Repeat("维", LessonPersonaAddressMaxRunes+6),
		"persona_text":   strings.Repeat("直", LessonPersonaTextMaxRunes+30),
	}), Options{})
	persona := snapshot.LessonPersonaContext
	if persona == nil {
		t.Fatal("越界画像应仍投影（截断而非丢弃）")
	}
	if runes := len([]rune(persona["user_address"].(string))); runes > LessonPersonaAddressMaxRunes {
		t.Fatalf("user_address 未截断: %d", runes)
	}
	if runes := len([]rune(persona["vit_address"].(string))); runes > LessonPersonaAddressMaxRunes {
		t.Fatalf("vit_address 未截断: %d", runes)
	}
	if runes := len([]rune(persona["persona_text"].(string))); runes > LessonPersonaTextMaxRunes {
		t.Fatalf("persona_text 未截断: %d", runes)
	}
	if persona["truncated"] != true {
		t.Fatalf("截断应记 truncated: %+v", persona)
	}
}
