// KERNEL-CLICK-DISCLOSE-1: get_project_state music_context click disclosure
// acceptance tests (zero-stack face).
//
// The music_context disclosure block (GEN-CTX-DISCLOSE-1) is assembled by
// appendMusicContextDisclosure inside CommandDispatcher.cpp and surfaced only
// through the public handleGetProjectState reply, so these tests exercise the
// real dispatcher face end-to-end (real Engine + real test Edit + real JSON
// reply parse). Assertions:
//   1. the reply carries a music_context object whose tempo_bpm neighbour key
//      is present (pins the block identity — an empty/absent object cannot
//      pass);
//   2. click_track_enabled is disclosed in music_context and reads false on a
//      fresh edit (the engine's click-track default);
//   3. after flipping edit.clickTrackEnabled through the same engine surface
//      TransportAudioService's set_click writes (the same CachedValue bool the
//      click replies disclose at TransportAudioService), the next
//      get_project_state reply discloses true — i.e. the read-only key tracks
//      engine truth in both states and never fabricates its own default.
//
// The dispatcher is constructed with no-op lifecycle callbacks and a
// temp-directory project path so the reply assembly never touches the real
// workspace default project; runtime state stays in the OS temp directory.

#include <JuceHeader.h>
#include <tracktion_engine/tracktion_engine.h>
#include <tracktion_engine/utilities/tracktion_TestUtilities.h>

#include "../Source/Service/CommandDispatcher.h"

#include <cstdio>
#include <memory>
#include <string>

namespace te = tracktion;

using namespace tracktion;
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

juce::var musicContextFromStateReply (const vit::CommandDispatcher& dispatcher)
{
    // handleGetProjectState is private; the reply is reached through the
    // public dispatch face exactly like the wire does ("cmd" field).
    auto command = std::make_unique<juce::DynamicObject>();
    command->setProperty ("cmd", "get_project_state");
    auto parsed = juce::JSON::parse (dispatcher.dispatch (juce::var (command.release()), {}));

    if (auto* reply = parsed.getDynamicObject())
    {
        VIT_CHECK (reply->getProperty ("status").toString() == "ok");
        return reply->getProperty ("music_context");
    }

    VIT_CHECK (false && "get_project_state reply was not a JSON object");
    return {};
}

} // namespace

int main()
{
    logLine ("VitMusicContextDisclosureTests start");

    tracktion::engine::Engine engine { "VitMusicContextDisclosureTests" };
    auto edit = tracktion::engine::test_utilities::createTestEdit (engine);

    // The reply assembly resolves an effective project file from the current
    // project path; point it at a test-owned temp path so nothing reads or
    // writes the real workspace default project (AGENTS §10 discipline).
    const auto projectFile = juce::File::getSpecialLocation (juce::File::tempDirectory)
                                 .getChildFile ("VitMusicContextDisclosureTests_project.vit");

    vit::CommandDispatcher dispatcher (
        [&edit] { return edit.get(); },
        [] { return true; },
        [] { return true; },
        [] (const juce::String&) {},
        [] { return juce::String(); },
        [] (const juce::DynamicObject&) { return juce::String(); },
        [] (const juce::DynamicObject&, const juce::File&) { return juce::String(); },
        [] (const juce::DynamicObject&) { return juce::String(); },
        [] (const juce::DynamicObject&, const juce::File&) { return juce::String(); },
        [] (const juce::DynamicObject&, const juce::File&) { return juce::String(); },
        [projectFile] { return projectFile.getFullPathName(); });

    // State 1 — fresh edit: the disclosure block is real (tempo neighbour
    // present) and click_track_enabled reads the engine default (false).
    {
        auto musicContext = musicContextFromStateReply (dispatcher);
        auto* musicObjectContext = musicContext.getDynamicObject();
        VIT_CHECK (musicObjectContext != nullptr);

        const auto tempoBpm = musicObjectContext->getProperty ("tempo_bpm");
        VIT_CHECK (! tempoBpm.isVoid());
        VIT_CHECK ((double) tempoBpm > 0.0);

        const auto clickEnabled = musicObjectContext->getProperty ("click_track_enabled");
        VIT_CHECK (! clickEnabled.isVoid());
        VIT_CHECK (clickEnabled.isBool());
        VIT_CHECK ((bool) clickEnabled == false);
        VIT_CHECK (static_cast<bool> (edit->clickTrackEnabled.get()) == false);
    }

    // State 2 — flip the click track through the same engine surface the
    // click command face writes; the next reply must disclose true.
    {
        edit->clickTrackEnabled = true;

        auto musicContext = musicContextFromStateReply (dispatcher);
        auto* musicObjectContext = musicContext.getDynamicObject();
        VIT_CHECK (musicObjectContext != nullptr);

        const auto clickEnabled = musicObjectContext->getProperty ("click_track_enabled");
        VIT_CHECK (! clickEnabled.isVoid());
        VIT_CHECK (clickEnabled.isBool());
        VIT_CHECK ((bool) clickEnabled == true);
        VIT_CHECK (static_cast<bool> (edit->clickTrackEnabled.get()) == true);
    }

    char verdict[96];
    std::snprintf (verdict, sizeof (verdict), "VERDICT %s (failures=%d)", gFailures == 0 ? "PASS" : "FAIL", gFailures);
    logLine (verdict);
    return gFailures == 0 ? 0 : 1;
}
