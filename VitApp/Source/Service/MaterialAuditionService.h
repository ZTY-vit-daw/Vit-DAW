#pragma once

#include <map>
#include <memory>
#include <mutex>
#include <string>

#include <JuceHeader.h>

#include "AuditionPreviewAudioPlane.h"

namespace vit
{

/**
    KERNEL-MATERIAL-AUDITION-1: single-candidate material audition command face
    (audition.play_material / audition.stop_material / audition.status_material).

    Lesson materials are pre-rendered wav files auditioned without touching the
    Active Project Plane: no track is created, no clip is written, and the
    project transport is neither read nor driven. The face borrows the read and
    mix surface of the existing Audition Preview Plane — the very same
    AuditionPreviewAudioPlane instance owned by AuditionPreviewService, so the
    DeviceManager global output processor (an exclusive engine-level channel)
    keeps a single owner.

    Coexistence design (vs the A/B two-candidate audition face): material
    sessions and A/B sessions are independent entries of the shared plane's
    session map and never mutate each other's state. The audible output is
    exclusive by construction — the plane has exactly one activeSession slot
    feeding the one global output processor, and the last activation
    (audition.select / audition.position / audition.play_material) wins.
    play_material therefore interrupts whatever was audible before it, and the
    reply discloses the interrupted session id so callers can see the handover.

    Persistence: none. The face writes no project state; session state lives
    in process memory only and dies with the kernel process.

    Range semantics: start_seconds/duration_seconds are seconds within the
    material file. Out-of-file bounds clip to the actual file and the reply
    discloses requested vs effective values plus a clipped flag; a range that
    starts at or past the file end fails closed (material_range_out_of_bounds).
*/
class MaterialAuditionService final
{
public:
    using PublishAction = std::function<void (const juce::String&)>;

    MaterialAuditionService (AuditionPreviewAudioPlane& sharedPlane, PublishAction publishAction = {});

    juce::String handlePlayMaterial (const juce::DynamicObject& object, const juce::String& rawPayload);
    juce::String handleStopMaterial (const juce::DynamicObject& object, const juce::String& rawPayload);
    juce::String handleStatusMaterial (const juce::DynamicObject& object, const juce::String& rawPayload);

private:
    struct MaterialSession
    {
        std::string id;
        std::string materialId;
        std::string sourceRef;
        std::string status; // "ready" | "playing" | "stopped"
        double requestedStartSeconds = 0.0;
        double requestedDurationSeconds = 0.0;
        double effectiveStartSeconds = 0.0;
        double effectiveDurationSeconds = 0.0;
        double fileDurationSeconds = 0.0;
        bool rangeClipped = false;
        double sampleRate = 0.0;
        int channelCount = 0;
        std::int64_t numSamples = 0;
        std::string previewRef;
        std::string previewRevision;
    };

    static juce::String requiredString (const juce::DynamicObject& object,
                                        const char* property,
                                        const char* command,
                                        juce::String& error);
    static bool readFiniteDouble (const juce::var& value, double& result);

    MaterialSession materialSessionFromPlane (const std::string& sessionId) const;
    juce::var materialSessionToVar (const MaterialSession& session,
                                    const juce::String& interruptedSessionId) const;
    juce::String sessionReply (const char* command, const MaterialSession& session,
                               const juce::String& interruptedSessionId = {}) const;
    juce::String errorReply (const char* command, const juce::String& code,
                             const juce::String& message) const;
    void publishStateEvent (const MaterialSession& session, const char* type) const;

    AuditionPreviewAudioPlane& plane;
    PublishAction publish;
    mutable std::mutex sessionsMutex;
    std::map<std::string, MaterialSession> sessions;
};

} // namespace vit
