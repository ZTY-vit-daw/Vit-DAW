#include "MaterialAuditionService.h"

#include <cmath>
#include <utility>

namespace vit
{

namespace
{

constexpr const char* statusReady   = "ready";
constexpr const char* statusPlaying = "playing";
constexpr const char* statusStopped = "stopped";

} // namespace

MaterialAuditionService::MaterialAuditionService (AuditionPreviewAudioPlane& sharedPlane,
                                                  PublishAction publishAction)
    : plane (sharedPlane),
      publish (std::move (publishAction))
{
}

juce::String MaterialAuditionService::requiredString (const juce::DynamicObject& object,
                                                      const char* property,
                                                      const char* command,
                                                      juce::String& error)
{
    const auto value = object.getProperty (property).toString().trim();
    if (value.isEmpty())
        error = juce::String (command) + " requires " + property;
    else
        error.clear();
    return value;
}

bool MaterialAuditionService::readFiniteDouble (const juce::var& value, double& result)
{
    if (! value.isDouble() && ! value.isInt() && ! value.isInt64())
        return false;

    result = static_cast<double> (value);
    return std::isfinite (result);
}

juce::String MaterialAuditionService::handlePlayMaterial (const juce::DynamicObject& object,
                                                          const juce::String& rawPayload)
{
    juce::ignoreUnused (rawPayload);

    AuditionPreviewAudioPlane::MaterialPrepareRequest request;
    juce::String error;
    request.sessionId = requiredString (object, "session_id", "audition.play_material", error).toStdString();
    if (error.isNotEmpty())
        return errorReply ("audition.play_material", "validation_error", error);

    request.sourceRef = requiredString (object, "audio_file_path", "audition.play_material", error).toStdString();
    if (error.isNotEmpty())
        return errorReply ("audition.play_material", "validation_error", error);

    request.materialId = object.getProperty ("material_id").toString().trim().toStdString();
    if (request.materialId.empty())
        request.materialId = "material";

    if (object.hasProperty ("start_seconds"))
    {
        double startSeconds = 0.0;
        if (! readFiniteDouble (object.getProperty ("start_seconds"), startSeconds))
            return errorReply ("audition.play_material", "validation_error",
                               "start_seconds must be a finite number of seconds");
        request.hasRange = true;
        request.startSeconds = startSeconds;
    }

    if (object.hasProperty ("duration_seconds"))
    {
        double durationSeconds = 0.0;
        if (! readFiniteDouble (object.getProperty ("duration_seconds"), durationSeconds)
            || durationSeconds <= 0.0)
            return errorReply ("audition.play_material", "validation_error",
                               "duration_seconds must be a positive finite number of seconds");
        request.hasRange = true;
        request.durationSeconds = durationSeconds;
    }

    // Fail-closed: an unreadable/missing/empty file or an empty clipped range
    // returns the plane's error code and message verbatim; nothing is played
    // and no session state is registered.
    const auto prepared = plane.prepareMaterial (request);
    if (! prepared.ok)
        return errorReply ("audition.play_material",
                           juce::String (prepared.code.c_str()),
                           juce::String (prepared.message.c_str()));

    // Exclusive audible output: whoever was audible before this activation is
    // disclosed as interrupted. Re-playing the same material session id is a
    // re-arm of this face, not a handover, so no interruption is disclosed.
    const auto previousActiveSessionId = plane.activeSessionId();
    const juce::String interruptedSessionId (previousActiveSessionId == request.sessionId
                                                 ? std::string {}
                                                 : previousActiveSessionId);

    MaterialSession session;
    session.id = request.sessionId;
    session.materialId = request.materialId;
    session.sourceRef = request.sourceRef;
    session.status = statusPlaying;
    session.requestedStartSeconds = prepared.requestedStartSeconds;
    session.requestedDurationSeconds = prepared.requestedDurationSeconds;
    session.effectiveStartSeconds = prepared.effectiveStartSeconds;
    session.effectiveDurationSeconds = prepared.effectiveDurationSeconds;
    session.fileDurationSeconds = prepared.fileDurationSeconds;
    session.rangeClipped = prepared.rangeClipped;
    session.sampleRate = prepared.sampleRate;
    session.channelCount = prepared.channelCount;
    session.numSamples = prepared.numSamples;
    session.previewRef = prepared.previewRef;
    session.previewRevision = prepared.previewRevision;

    {
        std::lock_guard lock (sessionsMutex);
        sessions[session.id] = session;
    }

    // Playback starts at position 0 of the trimmed buffer, i.e. the effective
    // range start within the source file. The same select path as the A/B face
    // flips the plane's single active slot to this session.
    if (! plane.select (session.id, session.materialId, 0.0, true))
    {
        plane.invalidate (session.id);
        std::lock_guard lock (sessionsMutex);
        sessions.erase (session.id);
        return errorReply ("audition.play_material", "audio_source_switch_failed",
                           "Kernel could not activate the prepared material audio");
    }

    publishStateEvent (session, "audition_material.playing");
    return sessionReply ("audition.play_material", session, interruptedSessionId);
}

juce::String MaterialAuditionService::handleStopMaterial (const juce::DynamicObject& object,
                                                          const juce::String& rawPayload)
{
    juce::ignoreUnused (rawPayload);
    juce::String error;
    const auto sessionId = requiredString (object, "session_id", "audition.stop_material", error);
    if (error.isNotEmpty())
        return errorReply ("audition.stop_material", "validation_error", error);

    std::shared_ptr<MaterialSession> stored;
    {
        std::lock_guard lock (sessionsMutex);
        const auto found = sessions.find (sessionId.toStdString());
        if (found == sessions.end())
            return errorReply ("audition.stop_material", "session_not_found",
                               "No material audition session with this session_id");
        stored = std::make_shared<MaterialSession> (found->second);
        stored->status = statusStopped;
        found->second = *stored;
    }

    plane.stop (sessionId.toStdString());
    publishStateEvent (*stored, "audition_material.stopped");
    return sessionReply ("audition.stop_material", *stored);
}

juce::String MaterialAuditionService::handleStatusMaterial (const juce::DynamicObject& object,
                                                            const juce::String& rawPayload)
{
    juce::ignoreUnused (rawPayload);
    juce::String error;
    const auto sessionId = requiredString (object, "session_id", "audition.status_material", error);
    if (error.isNotEmpty())
        return errorReply ("audition.status_material", "validation_error", error);

    const auto session = materialSessionFromPlane (sessionId.toStdString());
    if (session.id.empty())
        return errorReply ("audition.status_material", "session_not_found",
                           "No material audition session with this session_id");

    return sessionReply ("audition.status_material", session);
}

MaterialAuditionService::MaterialSession
MaterialAuditionService::materialSessionFromPlane (const std::string& sessionId) const
{
    std::lock_guard lock (sessionsMutex);
    const auto found = sessions.find (sessionId);
    if (found == sessions.end())
        return {};

    auto session = found->second;
    // The plane owns playback truth (it auto-stops when the trimmed buffer
    // runs out), so the stored status is reconciled against its snapshot.
    const auto playback = plane.snapshot (session.id);
    if (playback.isPlaying)
        session.status = statusPlaying;
    else if (session.status == statusPlaying)
        session.status = statusStopped;
    return session;
}

juce::var MaterialAuditionService::materialSessionToVar (const MaterialSession& session,
                                                         const juce::String& interruptedSessionId) const
{
    auto output = std::make_unique<juce::DynamicObject>();
    output->setProperty ("session_id", juce::String (session.id.c_str()));
    output->setProperty ("command_face", "material");
    output->setProperty ("status", juce::String (session.status.c_str()));
    output->setProperty ("material_id", juce::String (session.materialId.c_str()));
    output->setProperty ("source_ref", juce::String (session.sourceRef.c_str()));

    auto range = std::make_unique<juce::DynamicObject>();
    range->setProperty ("requested_start_seconds", session.requestedStartSeconds);
    range->setProperty ("requested_duration_seconds", session.requestedDurationSeconds);
    range->setProperty ("effective_start_seconds", session.effectiveStartSeconds);
    range->setProperty ("effective_duration_seconds", session.effectiveDurationSeconds);
    range->setProperty ("file_duration_seconds", session.fileDurationSeconds);
    range->setProperty ("clipped", session.rangeClipped);
    output->setProperty ("playback_range", juce::var (range.release()));

    const auto playback = plane.snapshot (session.id);
    auto previewPlane = std::make_unique<juce::DynamicObject>();
    previewPlane->setProperty ("plane", "audition_preview");
    previewPlane->setProperty ("session_id", juce::String (session.id.c_str()));
    previewPlane->setProperty ("status", juce::String (session.status.c_str()));
    previewPlane->setProperty ("audio_source_prepared", playback.prepared);
    previewPlane->setProperty ("audio_source_active", playback.previewActive);
    previewPlane->setProperty ("audio_candidate_id", juce::String (playback.candidateId.c_str()));
    previewPlane->setProperty ("audio_position_seconds", playback.positionSeconds);
    previewPlane->setProperty ("audio_is_playing", playback.isPlaying);
    output->setProperty ("audition_preview_plane", juce::var (previewPlane.release()));

    auto outputChannel = std::make_unique<juce::DynamicObject>();
    outputChannel->setProperty ("plane", "audition_preview_plane");
    outputChannel->setProperty ("exclusive", true);
    outputChannel->setProperty ("active_session_id", juce::String (plane.activeSessionId().c_str()));
    output->setProperty ("output_channel", juce::var (outputChannel.release()));

    output->setProperty ("preview_ref", juce::String (session.previewRef.c_str()));
    output->setProperty ("preview_revision", juce::String (session.previewRevision.c_str()));
    output->setProperty ("sample_rate", session.sampleRate);
    output->setProperty ("channel_count", session.channelCount);
    output->setProperty ("duration_seconds", session.effectiveDurationSeconds);
    if (interruptedSessionId.isNotEmpty())
        output->setProperty ("interrupted_session_id", interruptedSessionId);

    return juce::var (output.release());
}

juce::String MaterialAuditionService::sessionReply (const char* command, const MaterialSession& session,
                                                    const juce::String& interruptedSessionId) const
{
    auto output = std::make_unique<juce::DynamicObject>();
    output->setProperty ("status", "ok");
    output->setProperty ("command", command);
    output->setProperty ("message", juce::String (session.status == statusPlaying
                                                      ? "material audition updated"
                                                      : "material audition stopped"));
    output->setProperty ("session", materialSessionToVar (session, interruptedSessionId));
    return juce::JSON::toString (juce::var (output.release()));
}

juce::String MaterialAuditionService::errorReply (const char* command, const juce::String& code,
                                                  const juce::String& message) const
{
    auto output = std::make_unique<juce::DynamicObject>();
    output->setProperty ("status", "error");
    output->setProperty ("command", command);
    output->setProperty ("code", code);
    output->setProperty ("message", message);
    return juce::JSON::toString (juce::var (output.release()));
}

void MaterialAuditionService::publishStateEvent (const MaterialSession& session, const char* type) const
{
    if (! publish)
        return;

    auto event = std::make_unique<juce::DynamicObject>();
    event->setProperty ("topic", "audition_material");
    event->setProperty ("subtopic", juce::String (type));
    event->setProperty ("type", juce::String (type));
    event->setProperty ("session", materialSessionToVar (session, {}));
    publish (juce::JSON::toString (juce::var (event.release())));
}

} // namespace vit
