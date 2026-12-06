// KERNEL-NEWPROJ-NAME-1: creation-time project name acceptance tests.
//
// Groups:
//  A. new_project payload parse (ProjectNamePayload.h) - absent field =
//     success with empty name (zero behaviour change for existing callers,
//     AGENTS 11 old-state default semantics); valid names accepted (trim
//     applied); empty-after-trim / over-length / control-character values
//     rejected fail-closed (KERNEL-TIMESIG-1 precedent: an invalid value
//     rejects the whole command instead of creating a degraded project).
//  B. persistence round-trip (AGENTS 11 hard requirement) - a name stamped
//     on the edit state (the property the new_project face writes) survives
//     saveAs -> destroy -> reload; a JSON-null payload field parses as absent.
//  C. legacy compatibility (AGENTS 11) - an edit saved without the property
//     reloads with the property absent (no fabricated defaults); the absent
//     property is exactly what keeps unnamed/boot-draft replies on their
//     legacy shape (state face sets the key only when present).
//
// Encoding note: deliberately pure ASCII. The build machines run codepage
// 936 (GBK) and UTF-8-no-BOM sources with CJK comment bytes can swallow line
// endings there (C4819/C4716 class failures observed on the first build of
// this file: a UTF-8 CJK comment byte pair ate the newline, commenting out
// the return statement below it and firing C4716).

#include <JuceHeader.h>
#include <tracktion_engine/tracktion_engine.h>
#include <tracktion_engine/utilities/tracktion_TestUtilities.h>

#include "../Source/Service/ProjectNamePayload.h"

#include <cstdio>

namespace te = tracktion::engine;

using namespace tracktion;
using namespace tracktion::engine;
using vit::ProjectNaming::maxLength;
using vit::ProjectNaming::parseNewProjectName;
using vit::ProjectNaming::payloadKey;
using vit::ProjectNaming::statePropertyID;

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

// A fresh save target per round trip (never overwrite another run's artefacts).
juce::File tempProjectFile (const char* tag)
{
    static int counter = 0;
    ++counter;
    return juce::File::getSpecialLocation (juce::File::tempDirectory)
        .getChildFile ("VitProjectNameTests_" + juce::String (tag) + "_" + juce::String (counter) + ".vit");
}

juce::String editProjectName (te::Edit& edit)
{
    return edit.state.getProperty (statePropertyID).toString();
}

// n copies of one CJK-width character (length cap fixtures). Built from an
// explicit UTF-8 escape so this source file stays pure ASCII while the
// fixture itself is still multi-byte (length counts juce::String characters).
juce::String filledName (int n)
{
    return juce::String::repeatedString (juce::String (juce::CharPointer_UTF8 ("\xE5\x90\x8D")), n);
}

} // namespace

// =============================================================================
// Group A - new_project payload parse
// =============================================================================

static void runPayloadParseTests()
{
    logLine ("== group A: payload parse ==");

    juce::String out;
    juce::String error;

    // A1 - absent field (void var): success, empty name (legacy callers).
    out = "sentinel";
    VIT_CHECK (parseNewProjectName (juce::var(), out, error));
    VIT_CHECK (out.isEmpty());
    VIT_CHECK (error.isEmpty());

    // A2 - JSON null parses to the same absent shape.
    {
        const auto parsed = juce::JSON::parse ("{\"project_name\":null}");
        if (auto* object = parsed.getDynamicObject())
        {
            VIT_CHECK (parseNewProjectName (object->getProperty (payloadKey), out, error));
            VIT_CHECK (out.isEmpty());
        }
        else
        {
            VIT_CHECK (false); // fixture shape broken
        }
    }

    // A3 - a plain name is accepted verbatim (post-trim).
    VIT_CHECK (parseNewProjectName (juce::var ("SHELL4NP_R1"), out, error));
    VIT_CHECK (out == "SHELL4NP_R1");

    // A4 - surrounding whitespace is trimmed; multi-byte names pass through.
    {
        const auto cjkName = juce::String (juce::CharPointer_UTF8 ("\xE6\x96\xB0\xE5\xB7\xA5\xE7\xA8\x8B_1121_0900")); // xin-gong-cheng_1121_0900
        juce::String padded;
        padded << "  " << cjkName << "  ";
        VIT_CHECK (parseNewProjectName (juce::var (padded), out, error));
        VIT_CHECK (out == cjkName);
    }

    // A5 - empty-after-trim is rejected (fail-closed, not silent draft).
    VIT_CHECK (! parseNewProjectName (juce::var ("   "), out, error));
    VIT_CHECK (error.isNotEmpty());

    // A6 - over-length is rejected (max + 1 CJK-width chars).
    {
        const auto tooLong = filledName (maxLength + 1);
        VIT_CHECK (tooLong.length() == maxLength + 1);
        VIT_CHECK (! parseNewProjectName (juce::var (tooLong), out, error));
    }

    // A7 - exactly maxLength is accepted.
    {
        const auto atLimit = filledName (maxLength);
        VIT_CHECK (parseNewProjectName (juce::var (atLimit), out, error));
        VIT_CHECK (out == atLimit);
    }

    // A8 - C0 control characters are rejected.
    VIT_CHECK (! parseNewProjectName (juce::var ("bad\nname"), out, error));
    VIT_CHECK (! parseNewProjectName (juce::var ("bad\tname"), out, error));

    // A9 - on rejection the out param is left untouched (caller keeps its
    // previous value; the command face reports the error instead).
    out = "keepme";
    error.clear();
    VIT_CHECK (! parseNewProjectName (juce::var ("bad\nname"), out, error));
    VIT_CHECK (out == "keepme");

    logLine ("group A complete");
}

// =============================================================================
// Group B - persistence round-trip (name on edit state -> save -> reload)
// =============================================================================

static void runRoundTripTests (te::Engine& engine)
{
    logLine ("== group B: persistence round-trip ==");

    // B1 - the property the new_project face stamps survives a save/reload.
    {
        auto file = tempProjectFile ("roundtrip_name");
        const auto stampedName = juce::String ("KERNEL363_ROUNDTRIP");

        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            edit->state.setProperty (statePropertyID, stampedName, nullptr);
            VIT_CHECK (editProjectName (*edit) == stampedName);
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
        }

        {
            auto reloaded = te::loadEditFromFile (engine, file);
            VIT_CHECK (reloaded != nullptr);
            VIT_CHECK (editProjectName (*reloaded) == stampedName);
        }
        file.deleteFile();
    }

    // B2 - re-save of a reloaded named project keeps the name stable.
    {
        auto file = tempProjectFile ("roundtrip_stable");
        const auto stampedName = juce::String ("KERNEL363_STABLE");

        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            edit->state.setProperty (statePropertyID, stampedName, nullptr);
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
        }

        {
            auto reloaded = te::loadEditFromFile (engine, file);
            VIT_CHECK (reloaded != nullptr);
            VIT_CHECK (te::EditFileOperations (*reloaded).saveAs (file, true));
        }

        {
            auto reopened = te::loadEditFromFile (engine, file);
            VIT_CHECK (reopened != nullptr);
            VIT_CHECK (editProjectName (*reopened) == stampedName);
        }
        file.deleteFile();
    }

    logLine ("group B complete");
}

// =============================================================================
// Group C - legacy compatibility (AGENTS 11)
// =============================================================================

static void runLegacyCompatTests (te::Engine& engine)
{
    logLine ("== group C: legacy compatibility ==");

    // C1 - a project saved before the field existed carries no name property
    // on reload: no fabricated defaults, no migration, and the absent
    // property is exactly what keeps unnamed/boot-draft disclosure replies on
    // their legacy shape.
    {
        auto file = tempProjectFile ("legacy_unnamed");
        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            VIT_CHECK (editProjectName (*edit).isEmpty());
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
        }
        {
            auto reloaded = te::loadEditFromFile (engine, file);
            VIT_CHECK (reloaded != nullptr);
            VIT_CHECK (! reloaded->state.hasProperty (statePropertyID));
            VIT_CHECK (editProjectName (*reloaded).isEmpty());
        }
        file.deleteFile();
    }

    // C2 - a legacy (unnamed) project file and the new command face interop:
    // stamping a name on the loaded edit persists through a save_as to a new
    // target (the kernel's save shape). Note: EditFileOperations::saveAs
    // skips the write for a loaded edit it considers unmodified, so the
    // re-save must target a NEW file (the kernel's own save flows serialize
    // edit->state directly and do not consult dirtiness).
    {
        auto file = tempProjectFile ("legacy_then_named");
        auto file2 = tempProjectFile ("legacy_then_named2");
        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
        }
        {
            auto reloaded = te::loadEditFromFile (engine, file);
            VIT_CHECK (reloaded != nullptr);
            VIT_CHECK (! reloaded->state.hasProperty (statePropertyID));
            reloaded->state.setProperty (statePropertyID, juce::String ("KERNEL363_LATE"), nullptr);
            VIT_CHECK (te::EditFileOperations (*reloaded).saveAs (file2, true));
        }
        {
            auto reopened = te::loadEditFromFile (engine, file2);
            VIT_CHECK (reopened != nullptr);
            VIT_CHECK (editProjectName (*reopened) == "KERNEL363_LATE");
        }
        file.deleteFile();
        file2.deleteFile();
    }

    logLine ("group C complete");
}

// =============================================================================
// main
// =============================================================================

int main()
{
    logLine ("VitProjectNameTests start");

    runPayloadParseTests();

    tracktion::engine::Engine engine { "VitProjectNameTests" };

    runRoundTripTests (engine);
    runLegacyCompatTests (engine);

    char verdict[96];
    std::snprintf (verdict, sizeof (verdict), "VERDICT %s (failures=%d)", gFailures == 0 ? "PASS" : "FAIL", gFailures);
    logLine (verdict);
    return gFailures == 0 ? 0 : 1;
}
