package lessonrun

import (
	"testing"

	"vit-daw-agent/internal/lessonbank"
)

// TestTeachPayloadMergesDocumentBody（532 P3b）：乐局文档讲稿块经 E2 瘦身载荷下发；
// 试听条目按材料音频映射解析 audio_file_path；无讲稿无材料=nil（既有行为不变）。
func TestTeachPayloadMergesDocumentBody(t *testing.T) {
	engine := NewEngine(Options{Course: defaultCourseForTest()})
	engine.loaded = &lessonbank.LoadedBank{WavAudio: map[string]string{"pitch-repeat-v2": "D:/assets/pitch-repeat-v2.wav"}}
	engine.SetTeachBodies(map[string]TeachBody{
		"s0_opening": {
			Points:         []string{"要点一", "要点二"},
			Text:           "开场讲解正文",
			Score:          &TeachScoreRef{Ref: "pitch-repeat-v2", Bars: [2]int{1, 4}},
			Audition:       []TeachAudition{{Ref: "pitch-repeat-v2", Bars: [2]int{1, 4}, ListenFor: "听音高"}},
			ListeningFocus: "听开头",
			CommonMistakes: []string{"误听"},
			CheckQuestion:  "要不要小测一下？",
			Images:         []TeachImage{{File: "source/pages/pdf-023_book-018.png", Caption: "教材第 18 页"}},
		},
	})
	cs, ok := defaultCourseForTest().Step("s0_opening")
	if !ok {
		t.Fatal("s0_opening missing from course")
	}
	payload := engine.teachPayloadFor(cs)
	if payload == nil {
		t.Fatal("teach payload must be present when document body exists")
	}
	if payload.Text != "开场讲解正文" || len(payload.Points) != 2 {
		t.Fatalf("document body not merged: %+v", payload)
	}
	if payload.Score == nil || payload.Score.Ref != "pitch-repeat-v2" {
		t.Fatalf("score ref lost: %+v", payload.Score)
	}
	if len(payload.Images) != 1 || payload.Images[0].File != "source/pages/pdf-023_book-018.png" {
		t.Fatalf("teach images lost: %+v", payload.Images)
	}
	if len(payload.Audition) != 1 || payload.Audition[0].AudioFilePath != "D:/assets/pitch-repeat-v2.wav" {
		t.Fatalf("audition audio path not resolved: %+v", payload.Audition)
	}
}

// TestTeachPayloadAbsentKeepsLegacyShape：未注入讲稿且步无材料 → nil（530 行为不变）。
func TestTeachPayloadAbsentKeepsLegacyShape(t *testing.T) {
	engine := NewEngine(Options{Course: defaultCourseForTest()})
	cs, _ := defaultCourseForTest().Step("s0_opening")
	if payload := engine.teachPayloadFor(cs); payload != nil {
		t.Fatalf("no body + no materials must return nil, got %+v", payload)
	}
}
