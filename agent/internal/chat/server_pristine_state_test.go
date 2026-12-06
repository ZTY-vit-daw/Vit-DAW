package chat

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"vit-daw-agent/internal/shadow"
)

// BOOT-DRAFT-PRISTINE-EXEMPT-1: /agent/state current_project gains the
// additive pristine_draft bool for the host launcher governance exemption.
// path/uuid keep their LAUNCHER-CHAT-BE-1 same-source semantics; the new key
// must be present in every reply shape (fail-closed false when the shadow is
// empty or the project carries content).
func TestAgentStateCurrentProjectPristineDraft(t *testing.T) {
	decodeCurrentProject := func(t *testing.T, body string) (string, string, bool) {
		t.Helper()
		var payload struct {
			CurrentProject struct {
				Path          string `json:"path"`
				UUID          string `json:"uuid"`
				PristineDraft *bool  `json:"pristine_draft"`
			} `json:"current_project"`
		}
		if err := json.Unmarshal([]byte(body), &payload); err != nil {
			t.Fatal(err)
		}
		if payload.CurrentProject.PristineDraft == nil {
			t.Fatalf("current_project.pristine_draft key missing (additive contract) in %s", body)
		}
		return payload.CurrentProject.Path, payload.CurrentProject.UUID, *payload.CurrentProject.PristineDraft
	}

	t.Run("pristine boot draft via hint-bound path", func(t *testing.T) {
		project := shadow.New(nil)
		project.Initialize(map[string]any{
			"status":        "ok",
			"project_path":  "",
			"project_uuid":  "vitproj_pristine_boot",
			"project_id":    "vitproj_pristine_boot",
			"music_context": map[string]any{"tempo_setting_count": 1, "time_sig_setting_count": 1, "style_note": "", "key_signature": nil},
			"tracks":        []any{},
		})
		s := newLauncherTestServer(&launcherFakeKernel{}, project)
		// The host consumes pristine_draft only when current_project.path is
		// non-empty; the hint-bound draft path is that exact state (kernel
		// path stays empty until the first save).
		s.harness.SetProjectPathHint("D:/a/Unsaved.vit", "vitproj_pristine_boot")
		rec := httptest.NewRecorder()
		s.handleState(rec, httptest.NewRequest(http.MethodGet, "/agent/state", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("state status=%d", rec.Code)
		}
		path, uuid, pristine := decodeCurrentProject(t, rec.Body.String())
		if path != "D:/a/Unsaved.vit" || uuid != "vitproj_pristine_boot" {
			t.Fatalf("current_project identity drifted: path=%q uuid=%q", path, uuid)
		}
		if !pristine {
			t.Fatal("pristine boot draft must report pristine_draft=true")
		}
	})

	t.Run("populated project and saved project stay false", func(t *testing.T) {
		// Saved project: kernel path bound.
		project := shadow.New(nil)
		project.Initialize(map[string]any{
			"status":       "ok",
			"project_path": "D:/a/在开工程.vit",
			"project_uuid": "vitproj_state",
		})
		s := newLauncherTestServer(&launcherFakeKernel{}, project)
		rec := httptest.NewRecorder()
		s.handleState(rec, httptest.NewRequest(http.MethodGet, "/agent/state", nil))
		_, _, pristine := decodeCurrentProject(t, rec.Body.String())
		if pristine {
			t.Fatal("saved project must report pristine_draft=false")
		}

		// Populated draft: kernel path empty but a user track exists.
		draft := shadow.New(nil)
		draft.Initialize(map[string]any{
			"status":        "ok",
			"project_path":  "",
			"project_uuid":  "vitproj_populated_draft",
			"music_context": map[string]any{"tempo_setting_count": 1, "time_sig_setting_count": 1, "style_note": "", "key_signature": nil},
			"tracks": []any{
				map[string]any{"track_id": "1007", "track_name": "bass", "track_type": "hybrid", "is_audio_track": true,
					"clips": []any{map[string]any{"name": "bass"}}},
			},
		})
		s2 := newLauncherTestServer(&launcherFakeKernel{}, draft)
		s2.harness.SetProjectPathHint("D:/a/Unsaved.vit", "vitproj_populated_draft")
		rec2 := httptest.NewRecorder()
		s2.handleState(rec2, httptest.NewRequest(http.MethodGet, "/agent/state", nil))
		_, _, pristine2 := decodeCurrentProject(t, rec2.Body.String())
		if pristine2 {
			t.Fatal("populated draft must report pristine_draft=false")
		}
	})

	t.Run("no shadow is fail-closed false with key present", func(t *testing.T) {
		s := newLauncherTestServer(&launcherFakeKernel{}, nil)
		rec := httptest.NewRecorder()
		s.handleState(rec, httptest.NewRequest(http.MethodGet, "/agent/state", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("state status=%d", rec.Code)
		}
		_, _, pristine := decodeCurrentProject(t, rec.Body.String())
		if pristine {
			t.Fatal("no shadow must report pristine_draft=false")
		}
	})
}
