// KERNEL-MATERIAL-AUDITION-1: single-candidate material audition command face
// acceptance tests.
//
// Six groups:
//  A. play/stop happy path — audition.play_material starts the exclusive
//     preview output for one pre-rendered wav without any project mutation
//     face, disclosure shape (status / playback_range / audition_preview_plane
//     / output_channel), stop lands the session in "stopped", events publish
//     on the audition_material topic, and the preview ref stays a Kernel
//     buffer identity (never the source file name).
//  B. playback range — exact in-file range, out-of-file clip-and-disclose
//     (high clip and negative start), full-file default, and fail-closed
//     negatives (range past the file end, zero/negative/non-finite fields).
//  C. bad-file negatives — missing file and non-audio bytes fail closed with
//     the plane's reason codes and register no session.
//  D. project state zero-change — with a real Engine and Edit, the whole
//     edit-state snapshot (state XML, transport playing/position, track
//     count) is byte-equal before play and after stop; the material face
//     structurally receives no Edit at all.
//  E. shared-plane coexistence — a material session and an A/B audition
//     session coexist on the same AuditionPreviewAudioPlane; the audible
//     output is exclusive (single active slot), the last activation wins, the
//     play reply discloses the interrupted session, and neither face ever
//     mutates the other's session state.
//  F. payload validation negatives + the untouched two-candidate prepare
//     contract (an A/B session still requires exactly two audio candidates).
//
// Reply-parsing discipline (matches the existing AuditionPreviewAudioPlaneTests):
// every parsed reply var is held in a local first — getDynamicObject() on the
// JSON::parse temporary would hand back a pointer into an already-destroyed
// reference-counted object.

#include <JuceHeader.h>
#include <tracktion_engine/tracktion_engine.h>
#include <tracktion_engine/utilities/tracktion_TestUtilities.h>

#include "../Source/Service/MaterialAuditionService.h"

#include <cmath>
#include <cstdio>
#include <limits>
#include <memory>
#include <string>

namespace te = tracktion;
using namespace tracktion::engine;

namespace
{

int gFailures = 0;

void logLine (const std::string& text)
{
    std::fputs (text.c_str(), stdout);
    std::fputc ('\n', stdout);
    std::fflush (stdout);
}

void checkFailed (const char* what)
{
    logLine (std::string ("CHECK_FAILED: ") + what);
    ++gFailures;
}

#define VIT_CHECK(expression) \
    ((expression) ? void() : checkFailed (#expression))

juce::File writeConstantWave (const juce::File& directory, const juce::String& name, float value)
{
    constexpr double sampleRate = 44100.0;
    constexpr int numSamples = 44100;
    auto file = directory.getChildFile (name);
    file.deleteFile();

    juce::AudioBuffer<float> buffer (1, numSamples);
    for (int sample = 0; sample < numSamples; ++sample)
        buffer.setSample (0, sample, value);

    auto stream = std::unique_ptr<juce::OutputStream> (file.createOutputStream());
    VIT_CHECK (stream != nullptr);
    auto writer = std::unique_ptr<juce::AudioFormatWriter> (
        juce::WavAudioFormat().createWriterFor (stream.release(), sampleRate, 1, 16, {}, 0));
    VIT_CHECK (writer != nullptr);
    VIT_CHECK (writer->writeFromAudioSampleBuffer (buffer, 0, numSamples));
    return file;
}

// Linear -1..+1 ramp so a trimmed range's first sample identifies the trim
// position by value (time-mapped, so resampling to any device rate keeps it).
juce::File writeRampWave (const juce::File& directory, const juce::String& name)
{
    constexpr double sampleRate = 44100.0;
    constexpr int numSamples = 44100; // exactly one second
    auto file = directory.getChildFile (name);
    file.deleteFile();

    juce::AudioBuffer<float> buffer (1, numSamples);
    for (int sample = 0; sample < numSamples; ++sample)
        buffer.setSample (0, sample, -1.0f + 2.0f * static_cast<float> (sample) / static_cast<float> (numSamples - 1));

    auto stream = std::unique_ptr<juce::OutputStream> (file.createOutputStream());
    VIT_CHECK (stream != nullptr);
    auto writer = std::unique_ptr<juce::AudioFormatWriter> (
        juce::WavAudioFormat().createWriterFor (stream.release(), sampleRate, 1, 16, {}, 0));
    VIT_CHECK (writer != nullptr);
    VIT_CHECK (writer->writeFromAudioSampleBuffer (buffer, 0, numSamples));
    return file;
}

juce::File writeTextFile (const juce::File& directory, const juce::String& name, const char* content)
{
    auto file = directory.getChildFile (name);
    file.deleteFile();
    VIT_CHECK (file.replaceWithText (content));
    return file;
}

// --- reply helpers (var held in a local before any pointer extraction) ---------

juce::String replyStatus (const juce::String& reply)
{
    const auto parsed = juce::JSON::parse (reply);
    if (auto* object = parsed.getDynamicObject())
        return object->getProperty ("status").toString();
    return {};
}

juce::String replyField (const juce::String& reply, const char* key)
{
    const auto parsed = juce::JSON::parse (reply);
    if (auto* object = parsed.getDynamicObject())
        return object->getProperty (key).toString();
    return {};
}

// The "session" member as an owned var (refcount keeps the object alive).
juce::var replySession (const juce::String& reply)
{
    const auto parsed = juce::JSON::parse (reply);
    if (auto* object = parsed.getDynamicObject())
        return object->getProperty ("session");
    return {};
}

juce::String sessionStatus (const juce::var& session)
{
    auto* object = session.getDynamicObject();
    return object != nullptr ? object->getProperty ("status").toString() : juce::String();
}

juce::String sessionField (const juce::var& session, const char* key)
{
    auto* object = session.getDynamicObject();
    return object != nullptr ? object->getProperty (key).toString() : juce::String();
}

juce::String playMaterial (vit::MaterialAuditionService& service, const char* sessionId,
                           const juce::File& file, const double* startSeconds = nullptr,
                           const double* durationSeconds = nullptr)
{
    juce::DynamicObject request;
    request.setProperty ("session_id", sessionId);
    request.setProperty ("audio_file_path", file.getFullPathName());
    if (startSeconds != nullptr)
        request.setProperty ("start_seconds", *startSeconds);
    if (durationSeconds != nullptr)
        request.setProperty ("duration_seconds", *durationSeconds);
    return service.handlePlayMaterial (request, {});
}

juce::String stopMaterial (vit::MaterialAuditionService& service, const char* sessionId)
{
    juce::DynamicObject request;
    request.setProperty ("session_id", sessionId);
    return service.handleStopMaterial (request, {});
}

juce::String statusMaterial (vit::MaterialAuditionService& service, const char* sessionId)
{
    juce::DynamicObject request;
    request.setProperty ("session_id", sessionId);
    return service.handleStatusMaterial (request, {});
}

vit::audition::Session makeABSession (const juce::File& a, const juce::File& b, const char* id)
{
    vit::audition::Session session;
    session.id = id;
    session.scope = "target";
    session.activeProjectRef = "project:active";
    session.activeProjectRevision = "project-r17";
    session.transport.timelineRevision = "timeline-r17";
    vit::audition::Candidate ca;
    ca.id = "candidate-a"; ca.label = "A"; ca.sourceKind = "audio_file";
    ca.sourceRef = a.getFullPathName().toStdString(); ca.checkpointRef = "checkpoint:a";
    ca.branchRef = "branch:a"; ca.projectRevision = "project-r17";
    ca.renderRevision = "direct-audio-file"; ca.scope = "target";
    vit::audition::Candidate cb;
    cb.id = "candidate-b"; cb.label = "B"; cb.sourceKind = "audio_file";
    cb.sourceRef = b.getFullPathName().toStdString(); cb.commitId = "commit:b";
    cb.worktreeRef = "worktree:b"; cb.projectRevision = "project-r17";
    cb.renderRevision = "direct-audio-file"; cb.scope = "target";
    session.candidates = { ca, cb };
    return session;
}

// --- A. play/stop happy path ---------------------------------------------------

void runPlayStopTests (const juce::File& material)
{
    logLine ("[A] play/stop happy path");

    vit::AuditionPreviewAudioPlane plane (nullptr);
    juce::Array<juce::String> events;
    vit::MaterialAuditionService service (plane, [&events] (const juce::String& e) { events.add (e); });

    const auto playReply = playMaterial (service, "a-play", material);
    VIT_CHECK (replyStatus (playReply) == "ok");
    const auto playSession = replySession (playReply);
    VIT_CHECK (playSession.getDynamicObject() != nullptr);
    VIT_CHECK (sessionStatus (playSession) == "playing");
    VIT_CHECK (sessionField (playSession, "command_face") == "material");
    VIT_CHECK (sessionField (playSession, "material_id") == "material");
    VIT_CHECK (std::abs (static_cast<double> (playSession.getDynamicObject()->getProperty ("duration_seconds")) - 1.0) < 0.001);

    const auto playRange = playSession.getDynamicObject()->getProperty ("playback_range");
    VIT_CHECK (playRange.getDynamicObject() != nullptr);
    VIT_CHECK (std::abs (static_cast<double> (playRange.getDynamicObject()->getProperty ("file_duration_seconds")) - 1.0) < 0.001);
    VIT_CHECK (! static_cast<bool> (playRange.getDynamicObject()->getProperty ("clipped")));

    const auto previewPlane = playSession.getDynamicObject()->getProperty ("audition_preview_plane");
    VIT_CHECK (previewPlane.getDynamicObject() != nullptr);
    VIT_CHECK (static_cast<bool> (previewPlane.getDynamicObject()->getProperty ("audio_source_prepared")));
    VIT_CHECK (static_cast<bool> (previewPlane.getDynamicObject()->getProperty ("audio_is_playing")));
    VIT_CHECK (previewPlane.getDynamicObject()->getProperty ("audio_candidate_id").toString() == "material");

    const auto outputChannel = playSession.getDynamicObject()->getProperty ("output_channel");
    VIT_CHECK (outputChannel.getDynamicObject() != nullptr);
    VIT_CHECK (static_cast<bool> (outputChannel.getDynamicObject()->getProperty ("exclusive")));
    VIT_CHECK (outputChannel.getDynamicObject()->getProperty ("active_session_id").toString() == "a-play");

    // Blind-telemetry consistency with the A/B face: the preview ref names the
    // Kernel buffer, never the source file.
    const auto previewRef = sessionField (playSession, "preview_ref");
    VIT_CHECK (previewRef.startsWith ("audio-buffer://"));
    VIT_CHECK (! previewRef.contains (".wav"));

    const auto snapshot = plane.snapshot ("a-play");
    VIT_CHECK (snapshot.prepared && snapshot.previewActive && snapshot.isPlaying);
    VIT_CHECK (snapshot.candidateId == "material");

    const auto block = plane.renderTestBlock ("a-play", "material", 0.0, 256);
    VIT_CHECK (block.previewActive);
    VIT_CHECK (block.startPositionSamples == 0 && block.endPositionSamples == 256);
    VIT_CHECK (block.rms > 0.18 && block.rms < 0.32);

    const auto statusWhilePlaying = statusMaterial (service, "a-play");
    VIT_CHECK (replyStatus (statusWhilePlaying) == "ok");
    VIT_CHECK (sessionStatus (replySession (statusWhilePlaying)) == "playing");

    const auto stopReply = stopMaterial (service, "a-play");
    VIT_CHECK (replyStatus (stopReply) == "ok");
    VIT_CHECK (sessionStatus (replySession (stopReply)) == "stopped");

    const auto stopped = plane.snapshot ("a-play");
    VIT_CHECK (! stopped.previewActive && ! stopped.isPlaying);

    const auto statusAfterStop = statusMaterial (service, "a-play");
    VIT_CHECK (sessionStatus (replySession (statusAfterStop)) == "stopped");

    bool sawPlayingEvent = false;
    bool sawStoppedEvent = false;
    for (const auto& event : events)
    {
        const auto value = juce::JSON::parse (event);
        auto* object = value.getDynamicObject();
        if (object == nullptr)
            continue;
        const auto type = object->getProperty ("type").toString();
        if (type == "audition_material.playing")
            sawPlayingEvent = true;
        if (type == "audition_material.stopped")
            sawStoppedEvent = true;
    }
    VIT_CHECK (sawPlayingEvent && sawStoppedEvent);
}

// --- B. playback range ---------------------------------------------------------

void runRangeTests (const juce::File& ramp)
{
    logLine ("[B] playback range");

    vit::AuditionPreviewAudioPlane plane (nullptr);
    vit::MaterialAuditionService service (plane);

    // Exact range [0.5s, 0.75s) inside the 1s ramp file.
    constexpr double halfSecond = 0.5;
    constexpr double quarterSecond = 0.25;
    const auto exactReply = playMaterial (service, "b-exact", ramp, &halfSecond, &quarterSecond);
    VIT_CHECK (replyStatus (exactReply) == "ok");
    const auto exactRange = replySession (exactReply).getDynamicObject()->getProperty ("playback_range");
    VIT_CHECK (exactRange.getDynamicObject() != nullptr);
    VIT_CHECK (std::abs (static_cast<double> (exactRange.getDynamicObject()->getProperty ("requested_start_seconds")) - 0.5) < 1e-9);
    VIT_CHECK (std::abs (static_cast<double> (exactRange.getDynamicObject()->getProperty ("requested_duration_seconds")) - 0.25) < 1e-9);
    VIT_CHECK (std::abs (static_cast<double> (exactRange.getDynamicObject()->getProperty ("effective_start_seconds")) - 0.5) < 1e-9);
    VIT_CHECK (std::abs (static_cast<double> (exactRange.getDynamicObject()->getProperty ("effective_duration_seconds")) - 0.25) < 1e-9);
    VIT_CHECK (! static_cast<bool> (exactRange.getDynamicObject()->getProperty ("clipped")));
    // The trimmed buffer's first sample is the source ramp at t=0.5s ~= 0.0;
    // rendering the whole trimmed range (0.25s) gives a 0..~0.5 ramp whose
    // RMS is ~0.289 (a short block near t=0.5s would be legitimately quiet).
    const auto exactBlock = plane.renderTestBlock ("b-exact", "material", 0.0, 11025);
    VIT_CHECK (exactBlock.startPositionSamples == 0);
    VIT_CHECK (exactBlock.firstSample > -0.02f && exactBlock.firstSample < 0.02f);
    VIT_CHECK (exactBlock.rms > 0.2 && exactBlock.rms < 0.35);

    // Range reaching past the file end clips to the actual file and discloses.
    constexpr double twoSeconds = 2.0;
    const auto clipReply = playMaterial (service, "b-clip-high", ramp, &halfSecond, &twoSeconds);
    VIT_CHECK (replyStatus (clipReply) == "ok");
    const auto clipRange = replySession (clipReply).getDynamicObject()->getProperty ("playback_range");
    VIT_CHECK (clipRange.getDynamicObject() != nullptr);
    VIT_CHECK (static_cast<bool> (clipRange.getDynamicObject()->getProperty ("clipped")));
    VIT_CHECK (std::abs (static_cast<double> (clipRange.getDynamicObject()->getProperty ("requested_duration_seconds")) - 2.0) < 1e-9);
    VIT_CHECK (std::abs (static_cast<double> (clipRange.getDynamicObject()->getProperty ("effective_duration_seconds")) - 0.5) < 1e-9);

    // Negative start clips to the file start and discloses.
    constexpr double minusQuarter = -0.25;
    const auto negativeReply = playMaterial (service, "b-neg", ramp, &minusQuarter, &quarterSecond);
    VIT_CHECK (replyStatus (negativeReply) == "ok");
    const auto negativeRange = replySession (negativeReply).getDynamicObject()->getProperty ("playback_range");
    VIT_CHECK (negativeRange.getDynamicObject() != nullptr);
    VIT_CHECK (static_cast<bool> (negativeRange.getDynamicObject()->getProperty ("clipped")));
    VIT_CHECK (std::abs (static_cast<double> (negativeRange.getDynamicObject()->getProperty ("effective_start_seconds"))) < 1e-9);
    VIT_CHECK (std::abs (static_cast<double> (negativeRange.getDynamicObject()->getProperty ("effective_duration_seconds")) - 0.25) < 1e-9);

    // No range fields: the whole file is the range.
    const auto fullReply = playMaterial (service, "b-full", ramp);
    VIT_CHECK (replyStatus (fullReply) == "ok");
    const auto fullRange = replySession (fullReply).getDynamicObject()->getProperty ("playback_range");
    VIT_CHECK (fullRange.getDynamicObject() != nullptr);
    VIT_CHECK (std::abs (static_cast<double> (fullRange.getDynamicObject()->getProperty ("effective_duration_seconds")) - 1.0) < 1e-9);
    VIT_CHECK (! static_cast<bool> (fullRange.getDynamicObject()->getProperty ("clipped")));

    // Range starting past the file end clips to nothing: fail closed, no session.
    const auto beyondReply = playMaterial (service, "b-beyond", ramp, &twoSeconds, &quarterSecond);
    VIT_CHECK (replyStatus (beyondReply) == "error");
    VIT_CHECK (replyField (beyondReply, "code") == "material_range_out_of_bounds");
    VIT_CHECK (replyStatus (statusMaterial (service, "b-beyond")) == "error");

    // Zero / negative durations are invalid, not clip-worthy.
    constexpr double zeroSeconds = 0.0;
    const auto zeroReply = playMaterial (service, "b-zero", ramp, &halfSecond, &zeroSeconds);
    VIT_CHECK (replyStatus (zeroReply) == "error");
    VIT_CHECK (replyField (zeroReply, "code") == "validation_error");

    constexpr double minusOne = -1.0;
    const auto negativeDurationReply = playMaterial (service, "b-negdur", ramp, &halfSecond, &minusOne);
    VIT_CHECK (replyStatus (negativeDurationReply) == "error");

    // Non-finite start fails closed as invalid.
    juce::DynamicObject nanRequest;
    nanRequest.setProperty ("session_id", "b-nan");
    nanRequest.setProperty ("audio_file_path", ramp.getFullPathName());
    nanRequest.setProperty ("start_seconds", std::numeric_limits<double>::quiet_NaN());
    const auto nanReply = service.handlePlayMaterial (nanRequest, {});
    VIT_CHECK (replyStatus (nanReply) == "error");
    VIT_CHECK (replyField (nanReply, "code") == "validation_error");
}

// --- C. bad-file negatives -----------------------------------------------------

void runBadFileTests (const juce::File& directory, const juce::File& notAudio)
{
    logLine ("[C] bad-file negatives");

    vit::AuditionPreviewAudioPlane plane (nullptr);
    vit::MaterialAuditionService service (plane);

    const auto missing = directory.getChildFile ("does-not-exist.wav");
    const auto missingReply = playMaterial (service, "c-missing", missing);
    VIT_CHECK (replyStatus (missingReply) == "error");
    VIT_CHECK (replyField (missingReply, "code") == "candidate_audio_missing");
    VIT_CHECK (replyField (missingReply, "message").contains ("does-not-exist.wav"));
    VIT_CHECK (replyStatus (statusMaterial (service, "c-missing")) == "error");

    const auto unreadableReply = playMaterial (service, "c-text", notAudio);
    VIT_CHECK (replyStatus (unreadableReply) == "error");
    VIT_CHECK (replyField (unreadableReply, "code") == "candidate_audio_unreadable");
    VIT_CHECK (replyStatus (statusMaterial (service, "c-text")) == "error");
    VIT_CHECK (! plane.snapshot ("c-text").prepared);
}

// --- D. project state zero-change ----------------------------------------------

int countTrackChildren (const juce::ValueTree& state)
{
    int count = 0;
    for (int i = 0; i < state.getNumChildren(); ++i)
        if (state.getChild (i).getType().toString() == "TRACK")
            ++count;
    return count;
}

void runProjectZeroChangeTests (te::Engine& engine, const juce::File& material)
{
    logLine ("[D] project state zero-change");

    auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
    VIT_CHECK (edit != nullptr);

    vit::AuditionPreviewAudioPlane plane (&engine, [&edit] { return edit.get(); });
    vit::MaterialAuditionService service (plane);

    const auto playingBefore = edit->getTransport().isPlaying();
    const auto positionBefore = edit->getTransport().getPosition().inSeconds();
    const auto stateBefore = edit->state.toXmlString();
    const auto tracksBefore = countTrackChildren (edit->state);

    const auto playReply = playMaterial (service, "d-zero", material);
    VIT_CHECK (replyStatus (playReply) == "ok");
    // Material playback must not drag the project transport along.
    VIT_CHECK (! edit->getTransport().isPlaying());

    const auto block = plane.renderTestBlock ("d-zero", "material", 0.0, 256);
    VIT_CHECK (block.previewActive && block.rms > 0.0);

    VIT_CHECK (replyStatus (stopMaterial (service, "d-zero")) == "ok");

    // Full snapshot equality after play + render + stop.
    VIT_CHECK (edit->getTransport().isPlaying() == playingBefore);
    VIT_CHECK (edit->getTransport().getPosition().inSeconds() == positionBefore);
    VIT_CHECK (countTrackChildren (edit->state) == tracksBefore);
    VIT_CHECK (edit->state.toXmlString() == stateBefore);
}

// --- E. shared-plane coexistence with an A/B audition session ------------------

void runCoexistenceTests (const juce::File& candidateA, const juce::File& candidateB,
                          const juce::File& material)
{
    logLine ("[E] shared-plane coexistence");

    vit::AuditionPreviewAudioPlane plane (nullptr);
    const auto prepared = plane.prepare (makeABSession (candidateA, candidateB, "ab-session"));
    VIT_CHECK (prepared.ok);
    VIT_CHECK (plane.select ("ab-session", "candidate-a", 0.0, true));
    VIT_CHECK (plane.activeSessionId() == "ab-session");

    vit::MaterialAuditionService service (plane);
    const auto playReply = playMaterial (service, "m-shared", material);
    VIT_CHECK (replyStatus (playReply) == "ok");
    const auto playSession = replySession (playReply);
    VIT_CHECK (playSession.getDynamicObject() != nullptr);
    // The material activation discloses the audible handover...
    VIT_CHECK (sessionField (playSession, "interrupted_session_id") == "ab-session");
    const auto outputChannel = playSession.getDynamicObject()->getProperty ("output_channel");
    VIT_CHECK (outputChannel.getDynamicObject() != nullptr);
    VIT_CHECK (outputChannel.getDynamicObject()->getProperty ("active_session_id").toString() == "m-shared");
    VIT_CHECK (plane.activeSessionId() == "m-shared");

    // ...but never mutated the A/B session's own state (coexistence).
    const auto abDuringMaterial = plane.snapshot ("ab-session");
    VIT_CHECK (abDuringMaterial.isPlaying && abDuringMaterial.candidateId == "candidate-a");

    // Re-activating the A/B session hands the exclusive output back.
    VIT_CHECK (plane.select ("ab-session", "candidate-b", 256.0 / 44100.0, true));
    VIT_CHECK (plane.activeSessionId() == "ab-session");
    const auto abAfter = plane.snapshot ("ab-session");
    VIT_CHECK (abAfter.isPlaying && abAfter.candidateId == "candidate-b");
    // The material session gate is untouched by the A/B select; the exclusive
    // output slot is the disclosure of what is actually audible.
    VIT_CHECK (plane.snapshot ("m-shared").isPlaying);
    const auto abBlock = plane.renderTestBlock ("ab-session", "candidate-b", 256.0 / 44100.0, 512);
    VIT_CHECK (abBlock.rms > 0.40);

    // The test-only forcing render must not steal the active output slot.
    plane.renderTestBlock ("m-shared", "material", 0.0, 256);
    VIT_CHECK (plane.activeSessionId() == "ab-session");

    // Stopping the material session touches no other session.
    VIT_CHECK (replyStatus (stopMaterial (service, "m-shared")) == "ok");
    VIT_CHECK (plane.activeSessionId() == "ab-session");
    VIT_CHECK (! plane.snapshot ("m-shared").isPlaying);
}

// --- F. payload validation negatives + untouched A/B contract ------------------

void runValidationTests (const juce::File& material)
{
    logLine ("[F] validation negatives + A/B contract pin");

    vit::AuditionPreviewAudioPlane plane (nullptr);
    vit::MaterialAuditionService service (plane);

    juce::DynamicObject noSessionId;
    noSessionId.setProperty ("audio_file_path", material.getFullPathName());
    const auto noSessionReply = service.handlePlayMaterial (noSessionId, {});
    VIT_CHECK (replyStatus (noSessionReply) == "error");
    VIT_CHECK (replyField (noSessionReply, "message").contains ("session_id"));

    juce::DynamicObject noFile;
    noFile.setProperty ("session_id", "f-nofile");
    const auto noFileReply = service.handlePlayMaterial (noFile, {});
    VIT_CHECK (replyStatus (noFileReply) == "error");
    VIT_CHECK (replyField (noFileReply, "message").contains ("audio_file_path"));

    juce::DynamicObject stopRequest;
    stopRequest.setProperty ("session_id", "f-unknown");
    VIT_CHECK (replyStatus (service.handleStopMaterial (stopRequest, {})) == "error");
    VIT_CHECK (replyField (service.handleStopMaterial (stopRequest, {}), "code") == "session_not_found");
    VIT_CHECK (replyStatus (statusMaterial (service, "f-unknown")) == "error");

    juce::DynamicObject emptyStop;
    const auto emptyStopReply = service.handleStopMaterial (emptyStop, {});
    VIT_CHECK (replyStatus (emptyStopReply) == "error");
    VIT_CHECK (replyField (emptyStopReply, "message").contains ("session_id"));

    // Non-numeric range field fails closed.
    juce::DynamicObject textRange;
    textRange.setProperty ("session_id", "f-text");
    textRange.setProperty ("audio_file_path", material.getFullPathName());
    textRange.setProperty ("start_seconds", juce::var ("abc"));
    VIT_CHECK (replyStatus (service.handlePlayMaterial (textRange, {})) == "error");

    // Untouched A/B contract: the two-candidate prepare still requires exactly
    // two audio candidates, and a single-candidate A/B session is rejected.
    auto single = makeABSession (material, material, "f-single");
    single.candidates.erase (single.candidates.begin() + 1);
    const auto singlePrepared = plane.prepare (single);
    VIT_CHECK (! singlePrepared.ok);
    VIT_CHECK (singlePrepared.code == "validation_error");
}

} // namespace

int main()
{
    logLine ("VitMaterialAuditionTests start");

    const auto directory = juce::File::getSpecialLocation (juce::File::tempDirectory)
        .getNonexistentChildFile ("vit-material-audition", {}, true);
    VIT_CHECK (directory.createDirectory());
    const auto material = writeConstantWave (directory, "material.wav", 0.25f);
    const auto ramp = writeRampWave (directory, "ramp.wav");
    const auto candidateA = writeConstantWave (directory, "candidate-a.wav", 0.20f);
    const auto candidateB = writeConstantWave (directory, "candidate-b.wav", -0.60f);
    const auto notAudio = writeTextFile (directory, "not-audio.txt", "this is not an audio file");

    runPlayStopTests (material);
    runRangeTests (ramp);
    runBadFileTests (directory, notAudio);
    runCoexistenceTests (candidateA, candidateB, material);
    runValidationTests (material);
    {
        te::Engine engine { "VitMaterialAuditionTests" };
        runProjectZeroChangeTests (engine, material);
    }

    directory.deleteRecursively();

    char verdict[96];
    std::snprintf (verdict, sizeof (verdict), "VERDICT %s (failures=%d)",
                   gFailures == 0 ? "PASS" : "FAIL", gFailures);
    logLine (verdict);
    return gFailures == 0 ? 0 : 1;
}
