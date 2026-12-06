package kernel

import (
	"context"
	"fmt"
)

// AuditionCandidate is the protocol shape for one Kernel-owned preview.
type AuditionCandidate struct {
	ID              string  `json:"id"`
	Label           string  `json:"label,omitempty"`
	SourceKind      string  `json:"source_kind,omitempty"`
	SourceRef       string  `json:"source_ref"`
	PreviewRef      string  `json:"preview_ref,omitempty"`
	CheckpointRef   string  `json:"checkpoint_ref,omitempty"`
	CommitID        string  `json:"commit_id,omitempty"`
	BranchRef       string  `json:"branch_ref,omitempty"`
	WorktreeRef     string  `json:"worktree_ref,omitempty"`
	ProjectPath     string  `json:"project_path,omitempty"`
	ProjectUUID     string  `json:"project_uuid,omitempty"`
	ProjectRevision string  `json:"project_revision,omitempty"`
	RenderRevision  string  `json:"render_revision,omitempty"`
	PreviewRevision string  `json:"preview_revision,omitempty"`
	Scope           string  `json:"scope,omitempty"`
	DurationSeconds float64 `json:"duration_seconds,omitempty"`
	SampleRate      float64 `json:"sample_rate,omitempty"`
	ChannelCount    int     `json:"channel_count,omitempty"`
}

// AuditionSessionRequest creates a session spanning the Active Project Plane
// and a separate Audition Preview Plane.
type AuditionSessionRequest struct {
	ConversationID        string              `json:"conversation_id,omitempty"`
	SessionID             string              `json:"session_id"`
	Scope                 string              `json:"scope"`
	ActiveProjectRef      string              `json:"active_project_ref"`
	ActiveProjectRevision string              `json:"active_project_revision"`
	TimelineRevision      string              `json:"timeline_revision"`
	Candidates            []AuditionCandidate `json:"candidates"`
}

func auditionPrepareArgs(request AuditionSessionRequest) (map[string]any, error) {
	if len(request.Candidates) != 2 {
		return nil, fmt.Errorf("audition.prepare requires exactly two candidates")
	}
	return map[string]any{
		"conversation_id":         request.ConversationID,
		"session_id":              request.SessionID,
		"scope":                   request.Scope,
		"active_project_ref":      request.ActiveProjectRef,
		"active_project_revision": request.ActiveProjectRevision,
		"timeline_revision":       request.TimelineRevision,
		"candidate_a":             request.Candidates[0],
		"candidate_b":             request.Candidates[1],
	}, nil
}

func (c *Client) AuditionPrepare(ctx context.Context, request AuditionSessionRequest) (*VSPCommandResult, error) {
	args, err := auditionPrepareArgs(request)
	if err != nil {
		return nil, err
	}
	return c.SendVSPCommand(ctx, "audition.prepare", args)
}
func (c *Client) AuditionStatus(ctx context.Context, sessionID string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.status", map[string]any{"session_id": sessionID})
}

func (c *Client) AuditionReady(ctx context.Context, sessionID, candidateID, previewRef string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.ready", map[string]any{
		"session_id": sessionID, "candidate_id": candidateID, "preview_ref": previewRef,
	})
}

func (c *Client) AuditionSelect(ctx context.Context, sessionID, candidateID string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.select", map[string]any{
		"session_id":   sessionID,
		"candidate_id": candidateID,
	})
}

func (c *Client) AuditionPosition(ctx context.Context, sessionID string, positionSeconds *float64, isPlaying *bool) (*VSPCommandResult, error) {
	args := map[string]any{"session_id": sessionID}
	if positionSeconds != nil {
		args["position_seconds"] = *positionSeconds
	}
	if isPlaying != nil {
		args["is_playing"] = *isPlaying
	}
	return c.SendVSPCommand(ctx, "audition.position", args)
}

func (c *Client) AuditionStop(ctx context.Context, sessionID string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.stop", map[string]any{"session_id": sessionID})
}

func (c *Client) AuditionInspectCandidate(ctx context.Context, sessionID, candidateID string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.inspect_candidate", map[string]any{
		"session_id": sessionID, "candidate_id": candidateID,
	})
}

func (c *Client) AuditionApplyCandidate(ctx context.Context, sessionID, candidateID string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.apply_candidate", map[string]any{
		"session_id": sessionID, "candidate_id": candidateID,
	})
}

// AuditionMaterialRequest is the 510 KERNEL-MATERIAL-AUDITION-1 protocol shape
// for a single-candidate material audition (LESSON-AUDITION-WIDGET-1 bridge).
// Nil StartSeconds/DurationSeconds mean "property absent" so the kernel keeps
// its hasProperty semantics (absent = full-file range).
type AuditionMaterialRequest struct {
	SessionID       string   `json:"session_id"`
	AudioFilePath   string   `json:"audio_file_path"`
	MaterialID      string   `json:"material_id,omitempty"`
	StartSeconds    *float64 `json:"start_seconds,omitempty"`
	DurationSeconds *float64 `json:"duration_seconds,omitempty"`
}

// auditionMaterialArgs mirrors the kernel's hasProperty parsing: range keys are
// only present when the caller supplied them.
func auditionMaterialArgs(request AuditionMaterialRequest) map[string]any {
	args := map[string]any{
		"session_id":      request.SessionID,
		"audio_file_path": request.AudioFilePath,
	}
	if request.MaterialID != "" {
		args["material_id"] = request.MaterialID
	}
	if request.StartSeconds != nil {
		args["start_seconds"] = *request.StartSeconds
	}
	if request.DurationSeconds != nil {
		args["duration_seconds"] = *request.DurationSeconds
	}
	return args
}

// AuditionPlayMaterial forwards audition.play_material (510 face). The kernel
// face writes no project state — it borrows the shared Audition Preview Plane;
// errors come back as legacy replies with the plane's reason codes verbatim
// (candidate_audio_missing / candidate_audio_unreadable / candidate_audio_empty /
// material_range_out_of_bounds / material_range_invalid / validation_error).
func (c *Client) AuditionPlayMaterial(ctx context.Context, request AuditionMaterialRequest) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.play_material", auditionMaterialArgs(request))
}

// AuditionStopMaterial forwards audition.stop_material (510 face).
func (c *Client) AuditionStopMaterial(ctx context.Context, sessionID string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.stop_material", map[string]any{"session_id": sessionID})
}

// AuditionStatusMaterial forwards audition.status_material (510 face).
func (c *Client) AuditionStatusMaterial(ctx context.Context, sessionID string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.status_material", map[string]any{"session_id": sessionID})
}

func (c *Client) AuditionStale(ctx context.Context, sessionID string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.stale", map[string]any{"session_id": sessionID})
}

func (c *Client) AuditionFailed(ctx context.Context, sessionID string) (*VSPCommandResult, error) {
	return c.SendVSPCommand(ctx, "audition.failed", map[string]any{"session_id": sessionID})
}
