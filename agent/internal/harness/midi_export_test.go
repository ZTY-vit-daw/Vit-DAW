// midi_export_test.go — EXPORT-MULTITRACK-MIDI-1 (card 480) harness-level
// tests for the export_midi / midi.export tool face.
//
// Read-back verification uses the repo's existing MIDI parse faces
// (tutorsim.ParseMidi — the material_score face — plus genctx.ParseSMF for
// the time-signature meta). Kernel is a fakeKernelClient with scripted
// read-only replies (zero real-stack occupancy); all runtime state goes to
// t.TempDir().

package harness

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"vit-daw-agent/internal/genctx"
	"vit-daw-agent/internal/tutorsim"
	"vit-daw-agent/internal/tools"
)

func exportMidiSpecFor(t *testing.T) tools.CommandSpec {
	t.Helper()
	spec, ok := tools.DefaultCatalog().LookupCommand("export_midi")
	if !ok {
		t.Fatal("export_midi is not registered in the default catalog")
	}
	return spec
}

// TestExportMidiRegisteredWithStartRenderPrecedent pins the catalog face:
// risk + confirmation align with start_render (catalog.go, file-to-path
// precedent); MutatesProject stays false — the export is never a project
// mutation (card 480 requirement).
func TestExportMidiRegisteredWithStartRenderPrecedent(t *testing.T) {
	spec := exportMidiSpecFor(t)
	if spec.ToolName != "midi.export" {
		t.Fatalf("tool name = %q, want midi.export", spec.ToolName)
	}
	if spec.Category != "midi" {
		t.Fatalf("category = %q, want midi", spec.Category)
	}
	if spec.RiskLevel != tools.RiskConfirm {
		t.Fatalf("risk = %q, want RiskConfirm (start_render file-to-path precedent)", spec.RiskLevel)
	}
	if !spec.RequiresConfirmation {
		t.Fatal("RequiresConfirmation = false, want true (start_render precedent)")
	}
	if spec.MutatesProject {
		t.Fatal("MutatesProject = true, want false (export is not a project mutation)")
	}
	if spec.SupportsUndo {
		t.Fatal("SupportsUndo = true, want false")
	}
	if spec.RefreshAfter {
		t.Fatal("RefreshAfter = true, want false (nothing in the project changed)")
	}
}

// exportMidiThreeTrackFixture scripts the read-only kernel replies for a
// three-track project: T1 (midi clip C1, 2 notes), T2 (midi clip C2 at
// 2 s = 4 beats @120 BPM, 1 note), T3 (audio clip only — never selected).
func exportMidiThreeTrackFixture() []map[string]any {
	return []map[string]any{
		{
			"status": "ok",
			"music_context": map[string]any{
				"tempo_bpm": 120.0, "tempo_setting_count": 1,
				"time_signature_numerator": 3, "time_signature_denominator": 4,
			},
			"tracks": []any{
				map[string]any{
					"track_id": "T1", "track_name": "Melody",
					"clips": []any{map[string]any{"id": "C1", "clip_type": "midi", "start_seconds": 0.0}},
				},
				map[string]any{
					"track_id": "T2", "track_name": "Bass",
					"clips": []any{map[string]any{"id": "C2", "clip_type": "midi", "start_seconds": 2.0}},
				},
				map[string]any{
					"track_id": "T3", "track_name": "AudioOnly",
					"clips": []any{map[string]any{"id": "CA", "clip_type": "wave", "start_seconds": 0.0}},
				},
			},
		},
		{
			"status": "ok",
			"notes": []any{
				map[string]any{"id": "n1", "pitch": 60, "start": 0.0, "length": 1.0, "velocity": 100},
				map[string]any{"id": "n2", "pitch": 64, "start": 1.0, "length": 0.5, "velocity": 90},
			},
		},
		{
			"status": "ok",
			"notes": []any{
				map[string]any{"id": "n3", "pitch": 67, "start": 0.5, "length": 1.5, "velocity": 110},
			},
		},
	}
}

func assertExportReadBack(t *testing.T, data []byte, wantNtrks int) {
	t.Helper()
	if string(data[0:4]) != "MThd" {
		t.Fatalf("header id = %q, want MThd", data[0:4])
	}
	if format := binary.BigEndian.Uint16(data[8:10]); format != 1 {
		t.Fatalf("format = %d, want 1", format)
	}
	if ntrks := binary.BigEndian.Uint16(data[10:12]); int(ntrks) != wantNtrks {
		t.Fatalf("ntrks = %d, want %d", ntrks, wantNtrks)
	}
	if division := binary.BigEndian.Uint16(data[12:14]); division != 480 {
		t.Fatalf("division = %d, want default 480", division)
	}
}

func TestExportMidiThreeTracksTwoClips(t *testing.T) {
	h := NewWithSender(nil, nil, nil)
	kernel := &fakeKernelClient{replies: exportMidiThreeTrackFixture()}
	h.kernel = kernel

	outPath := filepath.Join(t.TempDir(), "export.mid")
	result, handled := h.invokeLocal(t.Context(), exportMidiSpecFor(t), map[string]any{
		"cmd": "export_midi", "file_path": outPath,
	}, nil, "test")
	if !handled {
		t.Fatal("export_midi was not dispatched agent-locally")
	}
	if result["status"] != "ok" {
		t.Fatalf("result = %+v, want ok", result)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("exported file missing: %v", err)
	}
	if got := result["byte_count"].(int); got != len(data) {
		t.Fatalf("byte_count = %d, file size = %d", got, len(data))
	}

	// 三轨夹具只导出两根 MIDI 轨（T3 audio-only 不导出）→ conductor + 2。
	assertExportReadBack(t, data, 3)

	doc, err := tutorsim.ParseMidi(data)
	if err != nil {
		t.Fatalf("tutorsim.ParseMidi() error = %v", err)
	}
	if doc.Summary.Division != 480 {
		t.Fatalf("read-back division = %d, want 480", doc.Summary.Division)
	}
	if diff := doc.Summary.TempoBPM - 120; diff < -1e-6 || diff > 1e-6 {
		t.Fatalf("read-back tempo = %v, want 120", doc.Summary.TempoBPM)
	}
	want := []tutorsim.MidiNote{
		{Pitch: 60, Start: 0, Length: 1, Velocity: 100},
		{Pitch: 64, Start: 1, Length: 0.5, Velocity: 90},
		{Pitch: 67, Start: 4.5, Length: 1.5, Velocity: 110}, // 2 s @120 BPM = beat 4 + 0.5
	}
	if len(doc.Notes) != len(want) {
		t.Fatalf("read-back note count = %d, want %d", len(doc.Notes), len(want))
	}
	for i, note := range doc.Notes {
		if note != want[i] {
			t.Fatalf("read-back notes[%d] = %+v, want %+v", i, note, want[i])
		}
	}

	smf, err := genctx.ParseSMF(data)
	if err != nil {
		t.Fatalf("genctx.ParseSMF() error = %v", err)
	}
	if smf.TimeSignature != "3/4" {
		t.Fatalf("read-back time signature = %q, want 3/4", smf.TimeSignature)
	}
	if smf.TicksPerQuarter != 480 {
		t.Fatalf("read-back ticks per quarter = %d, want 480", smf.TicksPerQuarter)
	}

	// Receipt faces.
	if result["track_count"].(int) != 2 {
		t.Fatalf("track_count = %v, want 2", result["track_count"])
	}
	if result["tempo_bpm"].(float64) != 120 {
		t.Fatalf("tempo_bpm = %v, want 120", result["tempo_bpm"])
	}
	if result["tempo_source"] != "music_context.tempo_bpm" {
		t.Fatalf("tempo_source = %v", result["tempo_source"])
	}
	if result["time_signature"] != "3/4" {
		t.Fatalf("time_signature = %v, want 3/4", result["time_signature"])
	}
	if result["time_signature_source"] != "music_context.time_signature_numerator/denominator" {
		t.Fatalf("time_signature_source = %v", result["time_signature_source"])
	}
	if result["mutates_project"] != false {
		t.Fatalf("mutates_project = %v, want false", result["mutates_project"])
	}
	trackRows, _ := result["tracks"].([]map[string]any)
	if len(trackRows) != 2 {
		t.Fatalf("receipt tracks = %+v, want 2 rows", result["tracks"])
	}
	if trackRows[0]["track_id"] != "T1" || trackRows[0]["note_count"] != 2 || trackRows[0]["clip_count"] != 1 {
		t.Fatalf("receipt track row 0 = %+v", trackRows[0])
	}
	if trackRows[1]["track_id"] != "T2" || trackRows[1]["note_count"] != 1 || trackRows[1]["clip_count"] != 1 {
		t.Fatalf("receipt track row 1 = %+v", trackRows[1])
	}

	// Kernel traffic: exactly the two read-only command kinds, with the
	// clip→track binding passed through.
	if len(kernel.commands) != 3 {
		t.Fatalf("kernel commands = %+v, want 3 read-only calls", kernel.commands)
	}
	if kernel.commands[0]["cmd"] != "get_project_state" {
		t.Fatalf("first command = %+v, want get_project_state", kernel.commands[0])
	}
	if kernel.commands[1]["cmd"] != "get_midi_clip_notes" || kernel.commands[1]["clip_id"] != "C1" || kernel.commands[1]["track_id"] != "T1" {
		t.Fatalf("second command = %+v", kernel.commands[1])
	}
	if kernel.commands[2]["cmd"] != "get_midi_clip_notes" || kernel.commands[2]["clip_id"] != "C2" || kernel.commands[2]["track_id"] != "T2" {
		t.Fatalf("third command = %+v", kernel.commands[2])
	}
}

func TestExportMidiSingleTrackSelection(t *testing.T) {
	h := NewWithSender(nil, nil, nil)
	kernel := &fakeKernelClient{replies: exportMidiThreeTrackFixture()}
	h.kernel = kernel

	outPath := filepath.Join(t.TempDir(), "single.mid")
	result, _ := h.invokeLocal(t.Context(), exportMidiSpecFor(t), map[string]any{
		"cmd": "export_midi", "file_path": outPath, "track_ids": []any{"T1"},
	}, nil, "test")
	if result["status"] != "ok" {
		t.Fatalf("result = %+v, want ok", result)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("exported file missing: %v", err)
	}
	// 单轨退化：conductor + 1 track。
	assertExportReadBack(t, data, 2)
	doc, err := tutorsim.ParseMidi(data)
	if err != nil {
		t.Fatalf("tutorsim.ParseMidi() error = %v", err)
	}
	if len(doc.Notes) != 2 || doc.Notes[0].Pitch != 60 || doc.Notes[1].Pitch != 64 {
		t.Fatalf("read-back notes = %+v", doc.Notes)
	}
	if len(kernel.commands) != 2 {
		t.Fatalf("kernel commands = %+v, want 2 (no C2 fetch)", kernel.commands)
	}
}

func TestExportMidiDeterministicBytes(t *testing.T) {
	runOnce := func(t *testing.T, path string) []byte {
		t.Helper()
		h := NewWithSender(nil, nil, nil)
		h.kernel = &fakeKernelClient{replies: exportMidiThreeTrackFixture()}
		result, _ := h.invokeLocal(t.Context(), exportMidiSpecFor(t), map[string]any{
			"cmd": "export_midi", "file_path": path,
		}, nil, "test")
		if result["status"] != "ok" {
			t.Fatalf("result = %+v, want ok", result)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("exported file missing: %v", err)
		}
		return data
	}
	dir := t.TempDir()
	first := runOnce(t, filepath.Join(dir, "first.mid"))
	second := runOnce(t, filepath.Join(dir, "second.mid"))
	if len(first) == 0 || !bytes.Equal(first, second) {
		t.Fatal("two exports of the same input differ (determinism violated)")
	}
}

func TestExportMidiFailClosedClassified(t *testing.T) {
	projectState := exportMidiThreeTrackFixture()[0]

	cases := []struct {
		name           string
		kernel         *fakeKernelClient
		haveKernel     bool
		args           map[string]any
		classification string
	}{
		{
			name:           "no kernel",
			haveKernel:     false,
			args:           map[string]any{"cmd": "export_midi", "file_path": "ignored.mid"},
			classification: "fetch_failed",
		},
		{
			name:           "missing file_path",
			kernel:         &fakeKernelClient{},
			haveKernel:     true,
			args:           map[string]any{"cmd": "export_midi"},
			classification: "invalid_args",
		},
		{
			name:           "ppq zero",
			kernel:         &fakeKernelClient{},
			haveKernel:     true,
			args:           map[string]any{"cmd": "export_midi", "file_path": "x.mid", "ppq": 0},
			classification: "invalid_args",
		},
		{
			name:           "ppq over range",
			kernel:         &fakeKernelClient{},
			haveKernel:     true,
			args:           map[string]any{"cmd": "export_midi", "file_path": "x.mid", "ppq": 70000},
			classification: "invalid_args",
		},
		{
			name: "state rejected",
			kernel: &fakeKernelClient{replies: []map[string]any{
				{"status": "error", "error": "no edit"},
			}},
			haveKernel:     true,
			args:           map[string]any{"cmd": "export_midi", "file_path": "x.mid"},
			classification: "fetch_failed",
		},
		{
			name: "multi-tempo refuses offset guess",
			kernel: &fakeKernelClient{replies: []map[string]any{
				func() map[string]any {
					state := deepCopyMap(projectState)
					mc := state["music_context"].(map[string]any)
					mc["tempo_setting_count"] = 2
					return state
				}(),
			}},
			haveKernel:     true,
			args:           map[string]any{"cmd": "export_midi", "file_path": "x.mid"},
			classification: "tempo_basis_unavailable",
		},
		{
			name: "no midi clips in scope",
			kernel: &fakeKernelClient{replies: []map[string]any{
				func() map[string]any {
					state := deepCopyMap(projectState)
					state["tracks"] = []any{projectState["tracks"].([]any)[2]} // audio-only track
					return state
				}(),
			}},
			haveKernel:     true,
			args:           map[string]any{"cmd": "export_midi", "file_path": "x.mid"},
			classification: "no_midi_track",
		},
		{
			name: "unknown track id",
			kernel: &fakeKernelClient{replies: []map[string]any{
				deepCopyMap(projectState),
			}},
			haveKernel:     true,
			args:           map[string]any{"cmd": "export_midi", "file_path": "x.mid", "track_ids": []any{"T9"}},
			classification: "no_midi_track",
		},
		{
			name: "notes fetch fails",
			kernel: &fakeKernelClient{replies: []map[string]any{
				deepCopyMap(projectState),
				{"status": "error", "error": "clip not found"},
			}},
			haveKernel:     true,
			args:           map[string]any{"cmd": "export_midi", "file_path": "x.mid"},
			classification: "fetch_failed",
		},
		{
			name: "target directory unwritable",
			kernel: &fakeKernelClient{replies: exportMidiThreeTrackFixture()},
			haveKernel: true,
			args: map[string]any{"cmd": "export_midi", "file_path": filepath.Join(t.TempDir(), "missing-dir", "out.mid")},
			classification: "path_unwritable",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewWithSender(nil, nil, nil)
			if tc.haveKernel {
				h.kernel = tc.kernel
			}
			// 只重定向占位路径；missing-file_path 用例必须保持无 file_path。
			rawPath, hasPath := tc.args["file_path"].(string)
			outPath := rawPath
			if hasPath && (rawPath == "x.mid" || rawPath == "ignored.mid") {
				outPath = filepath.Join(t.TempDir(), "should-not-exist.mid")
				tc.args["file_path"] = outPath
			}
			if outPath == "" {
				outPath = filepath.Join(t.TempDir(), "never-written.mid")
			}
			result, handled := h.invokeLocal(t.Context(), exportMidiSpecFor(t), tc.args, nil, "test")
			if !handled {
				t.Fatal("export_midi was not dispatched agent-locally")
			}
			if result["status"] != "error" {
				t.Fatalf("result = %+v, want classified error", result)
			}
			if got := fmt.Sprint(result["classification"]); got != tc.classification {
				t.Fatalf("classification = %q, want %q (error=%v)", got, tc.classification, result["error"])
			}
			if _, err := os.Stat(outPath); !os.IsNotExist(err) {
				t.Fatalf("fail-closed export left a file at %s (stat err=%v)", outPath, err)
			}
			// 只允许只读命令触碰内核面。
			if tc.kernel != nil {
				for _, cmd := range tc.kernel.commands {
					name := fmt.Sprint(cmd["cmd"])
					switch name {
					case "get_project_state", "get_midi_clip_notes", "get_midi_clip_data":
					default:
						t.Fatalf("non-read-only kernel command issued: %+v", cmd)
					}
				}
			}
		})
	}
}

func TestExportMidiDefaultTimeSignatureDisclosed(t *testing.T) {
	h := NewWithSender(nil, nil, nil)
	state := deepCopyMap(exportMidiThreeTrackFixture()[0])
	delete(state["music_context"].(map[string]any), "time_signature_numerator")
	delete(state["music_context"].(map[string]any), "time_signature_denominator")
	h.kernel = &fakeKernelClient{replies: []map[string]any{
		state,
		exportMidiThreeTrackFixture()[1],
		exportMidiThreeTrackFixture()[2],
	}}

	outPath := filepath.Join(t.TempDir(), "default-timesig.mid")
	result, _ := h.invokeLocal(t.Context(), exportMidiSpecFor(t), map[string]any{
		"cmd": "export_midi", "file_path": outPath,
	}, nil, "test")
	if result["status"] != "ok" {
		t.Fatalf("result = %+v, want ok", result)
	}
	if result["time_signature"] != "4/4" || result["time_signature_source"] != "default_4_4" {
		t.Fatalf("time signature receipt = %v/%v, want 4/4 default_4_4", result["time_signature"], result["time_signature_source"])
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("exported file missing: %v", err)
	}
	smf, err := genctx.ParseSMF(data)
	if err != nil {
		t.Fatalf("genctx.ParseSMF() error = %v", err)
	}
	if smf.TimeSignature != "4/4" {
		t.Fatalf("read-back time signature = %q, want 4/4", smf.TimeSignature)
	}
}

// deepCopyMap 是脚本化夹具的深拷贝（多个用例改写同一 state 时互不串扰）。
func deepCopyMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = deepCopyAny(v)
	}
	return out
}

func deepCopyAny(v any) any {
	switch x := v.(type) {
	case map[string]any:
		return deepCopyMap(x)
	case []any:
		out := make([]any, len(x))
		for i, it := range x {
			out[i] = deepCopyAny(it)
		}
		return out
	default:
		return v
	}
}
