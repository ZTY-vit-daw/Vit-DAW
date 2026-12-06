// KERNEL-TIMESIG-1: project time-signature command face acceptance tests.
//
// Four groups:
//  A. command face — set_time_signature 2/4 happy path (reply + engine state
//     + music_context parity), fail-closed rejections (missing / non-int /
//     out-of-range fields leave the edit untouched), no-edit error, and the
//     auto-persist failure reply.
//  B. W01 contract string parse — the "N/D" wire form accepted by the
//     new_project creation payload (docs/LEGAME_DESIGN_CONTRACT_V0.md §4.6
//     workspace.timing.time_signature): valid meters parse, every malformed
//     variant is rejected with an error and untouched outputs.
//  C. persistence round-trip (AGENTS §11 hard requirement) — set 2/4, save to
//     a real file via EditFileOperations::saveAs, destroy the edit, reload
//     with loadEditFromFile, meter reads back 2/4; set-back to 4/4 round-trips
//     as well.
//  D. old-project compatibility (AGENTS §11) — a project file whose TIMESIG
//     node carries no numerator/denominator properties (the pre-timesig
//     legacy shape) loads as 4/4 through the engine's CachedValue defaults:
//     zero behavioural change for existing projects; the music_context
//     disclosure keys derive from the same values.
//  E. whole-table face (KERNEL-TIMESIG-TABLE-1) — set_time_signature_table
//     replaces the project's whole time-signature table with bar numbers
//     resolved against the NEW table's own grid (entry k's start beat = sum
//     of the preceding entries' bar lengths): per-point read-back plus an
//     engine bar-grid cross-check, save→reopen persistence, idempotence,
//     replacement in both directions, fail-closed rejections (empty table,
//     first start_bar != 1, non-increasing start_bar, out-of-range and
//     non-integer fields — project untouched), legacy single-4/4 default
//     disclosure, and the on_bar_line=false disclosure branch for stray
//     non-command legacy points (deleted by a table without their beat), and
//     whole-beat fail-closed (fractional derived start beats reject the
//     table; 6/8 stays on whole beats).

#include <JuceHeader.h>
#include <tracktion_engine/tracktion_engine.h>
#include <tracktion_engine/utilities/tracktion_TestUtilities.h>

#include "../Source/Service/TimeSignatureService.h"

#include <cmath>
#include <cstdio>
#include <initializer_list>
#include <memory>
#include <string>
#include <vector>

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

// --- payload / reply helpers --------------------------------------------------

using Payload = std::unique_ptr<juce::DynamicObject>;

Payload payload()
{
    return std::make_unique<juce::DynamicObject>();
}

juce::String replyString (const juce::String& reply, const char* key)
{
    auto parsed = juce::JSON::parse (reply);

    if (auto* object = parsed.getDynamicObject())
        return object->getProperty (key).toString();

    return {};
}

int replyInt (const juce::String& reply, const char* key)
{
    auto parsed = juce::JSON::parse (reply);

    if (auto* object = parsed.getDynamicObject())
        return (int) object->getProperty (key);

    return -1;
}

bool replyOk (const juce::String& reply)
{
    return replyString (reply, "status") == "ok";
}

// --- time-sig helpers ----------------------------------------------------------

int editNumerator (te::Edit& edit)
{
    auto* timeSig = edit.tempoSequence.getTimeSig (0);
    return timeSig != nullptr ? (int) timeSig->numerator.get() : -1;
}

int editDenominator (te::Edit& edit)
{
    auto* timeSig = edit.tempoSequence.getTimeSig (0);
    return timeSig != nullptr ? (int) timeSig->denominator.get() : -1;
}

juce::String editTimeSigString (te::Edit& edit)
{
    auto* timeSig = edit.tempoSequence.getTimeSig (0);
    return timeSig != nullptr ? timeSig->getStringTimeSig() : juce::String();
}

vit::TimeSignatureService makeService (te::Edit* edit)
{
    return vit::TimeSignatureService { [edit] { return edit; }, [] { return true; } };
}

// A fresh save target per round trip (never overwrite another run's artefacts).
juce::File tempProjectFile (const char* tag)
{
    static int counter = 0;
    ++counter;
    return juce::File::getSpecialLocation (juce::File::tempDirectory)
        .getChildFile ("VitTimeSigTests_" + juce::String (tag) + "_" + juce::String (counter) + ".vit");
}

// The TIMESIG ValueTree inside a saved file — used to shape the legacy fixture.
juce::ValueTree timeSigTreeInState (const juce::ValueTree& editState)
{
    auto tempoSequence = editState.getChildWithName (te::IDs::TEMPOSEQUENCE);
    return tempoSequence.getChildWithName (te::IDs::TIMESIG);
}

// --- group E helpers (KERNEL-TIMESIG-TABLE-1) ---------------------------------

struct TableRow
{
    int bar;
    int num;
    int den;
};

Payload tablePayload (std::initializer_list<TableRow> rows)
{
    auto p = payload();
    juce::Array<juce::var> entries;

    for (const auto& r : rows)
    {
        auto entry = std::make_unique<juce::DynamicObject>();
        entry->setProperty ("start_bar", r.bar);
        entry->setProperty ("numerator", r.num);
        entry->setProperty ("denominator", r.den);
        entries.add (juce::var (entry.release()));
    }

    p->setProperty ("entries", juce::var (entries));
    return p;
}

bool nearBeat (double a, double b)
{
    return std::fabs (a - b) <= 1e-6;
}

struct SigPoint
{
    double beat;
    int num;
    int den;
};

bool operator== (const SigPoint& a, const SigPoint& b)
{
    return nearBeat (a.beat, b.beat) && a.num == b.num && a.den == b.den;
}

std::vector<SigPoint> editSigPoints (te::Edit& edit)
{
    std::vector<SigPoint> points;
    auto& sequence = edit.tempoSequence;

    for (int i = 0; i < sequence.getNumTimeSigs(); ++i)
        if (auto* setting = sequence.getTimeSig (i))
            points.push_back ({ setting->startBeatNumber.get().inBeats(),
                                (int) setting->numerator.get(),
                                (int) setting->denominator.get() });

    return points;
}

struct DisclosedSig
{
    int startBar;
    int num;
    int den;
    bool onBarLine;
};

std::vector<DisclosedSig> parseDisclosed (const juce::var& tableVar)
{
    std::vector<DisclosedSig> out;

    if (auto* array = tableVar.getArray())
        for (const auto& v : *array)
            if (auto* o = v.getDynamicObject())
                out.push_back ({ (int) o->getProperty ("start_bar"),
                                 (int) o->getProperty ("numerator"),
                                 (int) o->getProperty ("denominator"),
                                 (bool) o->getProperty ("on_bar_line") });

    return out;
}

std::vector<DisclosedSig> disclosedTable (te::Edit& edit)
{
    return parseDisclosed (juce::var (vit::TimeSignatureService::describeTimeSignatures (edit.tempoSequence)));
}

std::vector<DisclosedSig> replyTable (const juce::String& reply)
{
    auto parsed = juce::JSON::parse (reply);

    if (auto* object = parsed.getDynamicObject())
        return parseDisclosed (object->getProperty ("time_signatures"));

    return {};
}

} // namespace

// =============================================================================
// Group A — command face
// =============================================================================

static void runCommandFaceTests (te::Engine& engine)
{
    logLine ("== group A: command face ==");

    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());

        // A1 — happy path: 2/4 (the lesson meter, §13).
        auto p = payload();
        p->setProperty ("numerator", 2);
        p->setProperty ("denominator", 4);
        auto reply = service.handleSetTimeSignature (*p, {});
        VIT_CHECK (replyOk (reply));
        VIT_CHECK (replyString (reply, "time_signature") == "2/4");
        VIT_CHECK (replyInt (reply, "numerator") == 2);
        VIT_CHECK (replyInt (reply, "denominator") == 4);
        VIT_CHECK (editNumerator (*edit) == 2);
        VIT_CHECK (editDenominator (*edit) == 4);
        VIT_CHECK (editTimeSigString (*edit) == "2/4");

        // A2 — the markAsChanged half of the set_tempo precedent: the edit
        // must be flagged dirty so the persist funnel actually writes.
        VIT_CHECK (edit->hasChangedSinceSaved());

        // A3 — music_context parity: the disclosure keys read exactly the
        // engine values the command wrote (numerator / denominator /
        // "N/D" string form).
        auto* timeSig = edit->tempoSequence.getTimeSig (0);
        VIT_CHECK (timeSig != nullptr);
        VIT_CHECK (timeSig->getStringTimeSig() == "2/4");

        // A4 — set back to 4/4 (idempotent re-write of the default meter).
        auto p4 = payload();
        p4->setProperty ("numerator", 4);
        p4->setProperty ("denominator", 4);
        VIT_CHECK (replyOk (service.handleSetTimeSignature (*p4, {})));
        VIT_CHECK (editNumerator (*edit) == 4 && editDenominator (*edit) == 4);
    }

    // A5 — fail-closed rejections: every invalid payload is an error reply and
    // leaves the engine meter untouched (state pinned at 2/4 first).
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());

        auto seed = payload();
        seed->setProperty ("numerator", 2);
        seed->setProperty ("denominator", 4);
        VIT_CHECK (replyOk (service.handleSetTimeSignature (*seed, {})));

        struct Case
        {
            const char* name;
            std::function<void (juce::DynamicObject&)> mutate;
        };

        // Helper lambdas below set one field to an invalid value while the
        // other stays valid, or remove a required field outright.
        const Case cases[] = {
            { "missing numerator", [] (juce::DynamicObject& o) { o.removeProperty ("numerator"); } },
            { "missing denominator", [] (juce::DynamicObject& o) { o.removeProperty ("denominator"); } },
            { "double numerator", [] (juce::DynamicObject& o) { o.setProperty ("numerator", 2.5); } },
            { "double denominator", [] (juce::DynamicObject& o) { o.setProperty ("denominator", 4.5); } },
            { "string numerator", [] (juce::DynamicObject& o) { o.setProperty ("numerator", "2"); } },
            { "bool denominator", [] (juce::DynamicObject& o) { o.setProperty ("denominator", true); } },
            { "zero numerator", [] (juce::DynamicObject& o) { o.setProperty ("numerator", 0); } },
            { "negative denominator", [] (juce::DynamicObject& o) { o.setProperty ("denominator", -4); } },
            { "numerator above 64", [] (juce::DynamicObject& o) { o.setProperty ("numerator", 65); } },
            { "denominator above 64", [] (juce::DynamicObject& o) { o.setProperty ("denominator", 128); } },
        };

        for (const auto& c : cases)
        {
            auto p = payload();
            p->setProperty ("numerator", 3);
            p->setProperty ("denominator", 4);
            c.mutate (*p);
            const auto reply = service.handleSetTimeSignature (*p, {});
            VIT_CHECK (! replyOk (reply));
            VIT_CHECK (replyString (reply, "status") == "error");
            // State untouched: still the seeded 2/4.
            VIT_CHECK (editNumerator (*edit) == 2);
            VIT_CHECK (editDenominator (*edit) == 4);
            logLine (std::string ("A5 reject ok: ") + c.name);
        }
    }

    // A6 — no active edit.
    {
        auto service = makeService (nullptr);
        auto p = payload();
        p->setProperty ("numerator", 2);
        p->setProperty ("denominator", 4);
        const auto reply = service.handleSetTimeSignature (*p, {});
        VIT_CHECK (! replyOk (reply));
        VIT_CHECK (replyString (reply, "message") == "No active edit loaded");
    }

    // A7 — persist funnel failure surfaces as an error (set_tempo wording
    // parity), state itself was applied in memory.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = vit::TimeSignatureService { [edit = edit.get()] { return edit; },
                                                   [] { return false; } };
        auto p = payload();
        p->setProperty ("numerator", 6);
        p->setProperty ("denominator", 8);
        const auto reply = service.handleSetTimeSignature (*p, {});
        VIT_CHECK (! replyOk (reply));
        VIT_CHECK (replyString (reply, "message").contains ("failed to save project"));
        VIT_CHECK (editNumerator (*edit) == 6 && editDenominator (*edit) == 8);
    }

    logLine ("group A complete");
}

// =============================================================================
// Group B — W01 contract string parse (creation-time payload form)
// =============================================================================

static void runStringParseTests()
{
    logLine ("== group B: W01 string parse ==");

    struct ValidCase
    {
        const char* text;
        int numerator;
        int denominator;
    };

    const ValidCase valid[] = {
        { "2/4", 2, 4 },  // lesson meter (§13: 工程拍号 2/4)
        { "4/4", 4, 4 },
        { "3/4", 3, 4 },
        { "6/8", 6, 8 },
        { " 2/4 ", 2, 4 }, // outer whitespace tolerated (YAML edge)
    };

    for (const auto& c : valid)
    {
        int numerator = -1, denominator = -1;
        juce::String error;
        VIT_CHECK (vit::TimeSignatureService::parseTimeSignatureString (c.text, numerator, denominator, error));
        VIT_CHECK (numerator == c.numerator && denominator == c.denominator);
    }

    const char* invalid[] = {
        "",      "2",     "/4",     "2/",     "2/4/8",  "a/b",    "2.5/4",
        "-2/4",  "+2/4",  "0/4",    "2/0",    "2/65",   "65/4",   "2 / 4",
        "2/-4",  "2/x",   "99999/4", "12.0/8",
    };

    for (const auto* text : invalid)
    {
        int numerator = 111, denominator = 111;
        juce::String error;
        const bool ok = vit::TimeSignatureService::parseTimeSignatureString (text, numerator, denominator, error);
        VIT_CHECK (! ok);
        VIT_CHECK (error.isNotEmpty());
        // Outputs untouched on rejection.
        VIT_CHECK (numerator == 111 && denominator == 111);
        logLine (std::string ("B reject ok: '") + text + "'");
    }

    logLine ("group B complete");
}

// =============================================================================
// Group C — persistence round-trip (set 2/4 → save → reopen → read back 2/4)
// =============================================================================

static void runRoundTripTests (te::Engine& engine)
{
    logLine ("== group C: persistence round-trip ==");

    // C1 — set 2/4, save to a real file, destroy, reload: meter reads 2/4.
    {
        auto file = tempProjectFile ("roundtrip24");
        juce::ValueTree savedState;

        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            auto service = makeService (edit.get());
            auto p = payload();
            p->setProperty ("numerator", 2);
            p->setProperty ("denominator", 4);
            VIT_CHECK (replyOk (service.handleSetTimeSignature (*p, {})));
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
            savedState = edit->state.createCopy();
        }

        // The saved XML carries the meter as engine-native TIMESIG properties.
        VIT_CHECK (timeSigTreeInState (savedState).hasProperty (te::IDs::numerator));

        {
            auto reloaded = te::loadEditFromFile (engine, file);
            VIT_CHECK (reloaded != nullptr);
            VIT_CHECK (editNumerator (*reloaded) == 2);
            VIT_CHECK (editDenominator (*reloaded) == 4);
            VIT_CHECK (editTimeSigString (*reloaded) == "2/4");
        }
        file.deleteFile();
    }

    // C2 — set back to 4/4 and round-trip again (re-defaulting persists too).
    {
        auto file = tempProjectFile ("roundtrip44");
        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            auto service = makeService (edit.get());
            auto seed = payload();
            seed->setProperty ("numerator", 2);
            seed->setProperty ("denominator", 4);
            VIT_CHECK (replyOk (service.handleSetTimeSignature (*seed, {})));
            auto back = payload();
            back->setProperty ("numerator", 4);
            back->setProperty ("denominator", 4);
            VIT_CHECK (replyOk (service.handleSetTimeSignature (*back, {})));
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
        }
        {
            auto reloaded = te::loadEditFromFile (engine, file);
            VIT_CHECK (reloaded != nullptr);
            VIT_CHECK (editNumerator (*reloaded) == 4 && editDenominator (*reloaded) == 4);
        }
        file.deleteFile();
    }

    logLine ("group C complete");
}

// =============================================================================
// Group D — old-project compatibility (AGENTS §11)
// =============================================================================

static void runLegacyCompatTests (te::Engine& engine)
{
    logLine ("== group D: legacy compatibility ==");

    // D1 — a project saved before any non-4/4 meter: TIMESIG present with
    // explicit 4/4 (every existing Vit project shape) reloads as 4/4 and a
    // later 2/4 write still works on it.
    {
        auto file = tempProjectFile ("legacy44");
        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            VIT_CHECK (editNumerator (*edit) == 4 && editDenominator (*edit) == 4);
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
        }
        {
            auto reloaded = te::loadEditFromFile (engine, file);
            VIT_CHECK (reloaded != nullptr);
            VIT_CHECK (editNumerator (*reloaded) == 4 && editDenominator (*reloaded) == 4);
            // Old project + new command interop: set 2/4 on the legacy file.
            auto service = makeService (reloaded.get());
            auto p = payload();
            p->setProperty ("numerator", 2);
            p->setProperty ("denominator", 4);
            VIT_CHECK (replyOk (service.handleSetTimeSignature (*p, {})));
            VIT_CHECK (editNumerator (*reloaded) == 2 && editDenominator (*reloaded) == 4);
            // Save-as round trip on the same legacy file.
            VIT_CHECK (te::EditFileOperations (*reloaded).saveAs (file, true));
        }
        {
            auto reopened = te::loadEditFromFile (engine, file);
            VIT_CHECK (reopened != nullptr);
            VIT_CHECK (editNumerator (*reopened) == 2 && editDenominator (*reopened) == 4);
        }
        file.deleteFile();
    }

    // D2 — the strictly-older shape: TIMESIG node with numerator/denominator
    // properties absent entirely. The engine's CachedValue defaults (4/4) own
    // the semantics — zero change, no fabricated properties, no migration.
    {
        auto file = tempProjectFile ("legacybare");

        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            // Strip the meter properties to simulate the pre-timesig shape.
            auto timeSig = edit->tempoSequence.getTimeSig (0);
            VIT_CHECK (timeSig != nullptr);
            timeSig->state.removeProperty (te::IDs::numerator, nullptr);
            timeSig->state.removeProperty (te::IDs::denominator, nullptr);
            VIT_CHECK (! timeSig->state.hasProperty (te::IDs::numerator));
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
        }

        // The saved file itself must not carry the removed properties.
        {
            auto parsedState = te::loadEditFromFile (engine, file); // loads via engine path
            VIT_CHECK (parsedState != nullptr);
            VIT_CHECK (! timeSigTreeInState (parsedState->state).hasProperty (te::IDs::numerator));

            // Loaded values resolve through the CachedValue defaults: 4/4.
            VIT_CHECK (editNumerator (*parsedState) == 4);
            VIT_CHECK (editDenominator (*parsedState) == 4);
            VIT_CHECK (editTimeSigString (*parsedState) == "4/4");
        }
        file.deleteFile();
    }

    // D3 — unknown persisted values: the command face stays fail-closed; an
    // engine state holding an out-of-range meter (hand-edited file) is not
    // laundered by the command — re-setting a valid meter is explicit.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto* timeSig = edit->tempoSequence.getTimeSig (0);
        VIT_CHECK (timeSig != nullptr);
        // Hand-corrupted persisted meter (outside the command domain).
        timeSig->state.setProperty (te::IDs::numerator, 99, nullptr);
        timeSig->state.setProperty (te::IDs::denominator, 4, nullptr);
        VIT_CHECK (editNumerator (*edit) == 99); // engine reads what the file says

        auto service = makeService (edit.get());
        auto bad = payload();
        bad->setProperty ("numerator", 100); // still rejected on the face
        bad->setProperty ("denominator", 4);
        VIT_CHECK (! replyOk (service.handleSetTimeSignature (*bad, {})));
        VIT_CHECK (editNumerator (*edit) == 99); // untouched by the rejection

        auto repair = payload();
        repair->setProperty ("numerator", 2);
        repair->setProperty ("denominator", 4);
        VIT_CHECK (replyOk (service.handleSetTimeSignature (*repair, {})));
        VIT_CHECK (editNumerator (*edit) == 2);
    }

    logLine ("group D complete");
}

// =============================================================================
// Group E — whole-table face (KERNEL-TIMESIG-TABLE-1: set_time_signature_table)
// =============================================================================

static void runTableTests (te::Engine& engine)
{
    logLine ("== group E: time signature table ==");

    // E1 — happy path: {1=2/4, 2=3/4, 3=2/4} replaces the default single
    // point. Bar numbers resolve against the NEW table's own grid: bar 2
    // starts at beat 2, bar 3 at beat 5 and the table's four bars span 9
    // beats (2+3+2) — cross-checked with the engine's own bar arithmetic,
    // not just our disclosure walk.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());

        auto reply = service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4}, {3, 2, 4} }), {});
        VIT_CHECK (replyOk (reply));

        const auto points = editSigPoints (*edit);
        VIT_CHECK (points.size() == 3);

        if (points.size() == 3)
        {
            VIT_CHECK ((points[0] == SigPoint { 0.0, 2, 4 }));
            VIT_CHECK ((points[1] == SigPoint { 2.0, 3, 4 }));
            VIT_CHECK ((points[2] == SigPoint { 5.0, 2, 4 }));
        }

        // Engine bar grid (0-based bar index): bar index 1 at beat 2, index 2
        // at beat 5, index 4 at beat 9 — 四小节共 9 拍.
        VIT_CHECK ((nearBeat (edit->tempoSequence.toBeats (te::tempo::BarsAndBeats { 1, {}, 4 }).inBeats(), 2.0)));
        VIT_CHECK ((nearBeat (edit->tempoSequence.toBeats (te::tempo::BarsAndBeats { 2, {}, 4 }).inBeats(), 5.0)));
        VIT_CHECK ((nearBeat (edit->tempoSequence.toBeats (te::tempo::BarsAndBeats { 4, {}, 4 }).inBeats(), 9.0)));

        // Disclosure: start_bar 1/2/3, every command-set point on a bar line.
        const auto disclosed = disclosedTable (*edit);
        VIT_CHECK (disclosed.size() == 3);

        if (disclosed.size() == 3)
        {
            VIT_CHECK (disclosed[0].startBar == 1 && disclosed[0].num == 2 && disclosed[0].den == 4 && disclosed[0].onBarLine);
            VIT_CHECK (disclosed[1].startBar == 2 && disclosed[1].num == 3 && disclosed[1].den == 4 && disclosed[1].onBarLine);
            VIT_CHECK (disclosed[2].startBar == 3 && disclosed[2].num == 2 && disclosed[2].den == 4 && disclosed[2].onBarLine);
        }

        // Reply echoes the applied table; existing keys still read time sig 0.
        VIT_CHECK (replyInt (reply, "time_sig_setting_count") == 3);
        VIT_CHECK (replyString (reply, "time_signature") == "2/4");

        const auto echoed = replyTable (reply);
        VIT_CHECK (echoed.size() == 3);

        if (echoed.size() == 3)
            VIT_CHECK (echoed[1].startBar == 2 && echoed[1].num == 3 && echoed[1].den == 4 && echoed[1].onBarLine);

        VIT_CHECK (editTimeSigString (*edit) == "2/4");
    }

    // E2 — save → reopen: the table persists (AGENTS §11 round trip).
    {
        auto file = tempProjectFile ("table485roundtrip");
        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            auto service = makeService (edit.get());
            VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4}, {3, 2, 4} }), {}))));
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
        }
        {
            auto reloaded = te::loadEditFromFile (engine, file);
            VIT_CHECK (reloaded != nullptr);

            const auto points = editSigPoints (*reloaded);
            VIT_CHECK (points.size() == 3);

            if (points.size() == 3)
            {
                VIT_CHECK ((points[0] == SigPoint { 0.0, 2, 4 }));
                VIT_CHECK ((points[1] == SigPoint { 2.0, 3, 4 }));
                VIT_CHECK ((points[2] == SigPoint { 5.0, 2, 4 }));
            }

            const auto disclosed = disclosedTable (*reloaded);
            VIT_CHECK (disclosed.size() == 3);

            if (disclosed.size() == 3)
            {
                VIT_CHECK (disclosed[0].startBar == 1 && disclosed[0].onBarLine);
                VIT_CHECK (disclosed[1].startBar == 2 && disclosed[1].onBarLine);
                VIT_CHECK (disclosed[2].startBar == 3 && disclosed[2].onBarLine);
            }
        }
        file.deleteFile();
    }

    // E3 — idempotence: setting the same table twice leaves the point count
    // and every point's beat/values unchanged.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());

        VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4}, {3, 6, 8} }), {}))));
        const auto first = editSigPoints (*edit);
        VIT_CHECK (first.size() == 3);

        VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4}, {3, 6, 8} }), {}))));
        VIT_CHECK (editSigPoints (*edit) == first);
    }

    // E4 — replacement in both directions: a three-section table over a
    // single legacy point, then a single-entry table removing the extra
    // points again.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());
        VIT_CHECK (editSigPoints (*edit).size() == 1); // legacy default: one 4/4 point

        VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4}, {3, 2, 4} }), {}))));
        VIT_CHECK (editSigPoints (*edit).size() == 3);

        VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 4, 4} }), {}))));
        const auto points = editSigPoints (*edit);
        VIT_CHECK (points.size() == 1);

        if (points.size() == 1)
            VIT_CHECK ((points[0] == SigPoint { 0.0, 4, 4 }));
    }

    // E5 — fail-closed: every invalid payload is an error and the project is
    // untouched (state pinned at a two-point table first).
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());
        VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4} }), {}))));

        const auto pinned = editSigPoints (*edit);
        VIT_CHECK (pinned.size() == 2);

        // Single-entry payload cases (the six mandated rejections plus
        // neighbours).
        struct Case
        {
            const char* name;
            std::function<Payload()> build;
        };

        // Mutates the first entry's fields after building a valid one-entry
        // payload (for the type/shape rejections).
        auto entryPayloadWith = [] (std::function<void (juce::DynamicObject&)> mutate) -> Payload
        {
            auto p = payload();
            juce::Array<juce::var> entries;
            auto entry = std::make_unique<juce::DynamicObject>();
            entry->setProperty ("start_bar", 1);
            entry->setProperty ("numerator", 2);
            entry->setProperty ("denominator", 4);
            mutate (*entry);
            entries.add (juce::var (entry.release()));
            p->setProperty ("entries", juce::var (entries));
            return p;
        };

        const Case cases[] = {
            { "empty entries", [] { return tablePayload ({}); } },
            { "first start_bar not 1", [] { return tablePayload ({ {2, 3, 4} }); } },
            { "start_bar not increasing", [] { return tablePayload ({ {1, 2, 4}, {1, 3, 4} }); } },
            { "start_bar decreasing", [] { return tablePayload ({ {1, 2, 4}, {3, 3, 4}, {2, 4, 4} }); } },
            { "numerator 0", [] { return tablePayload ({ {1, 0, 4} }); } },
            { "denominator 65", [] { return tablePayload ({ {1, 2, 65} }); } },
            { "non-integer numerator", [=] { return entryPayloadWith ([] (juce::DynamicObject& o) { o.setProperty ("numerator", "2"); }); } },
            { "non-integer denominator", [=] { return entryPayloadWith ([] (juce::DynamicObject& o) { o.setProperty ("denominator", 4.5); }); } },
            { "non-integer start_bar", [=] { return entryPayloadWith ([] (juce::DynamicObject& o) { o.setProperty ("start_bar", 1.5); }); } },
            { "start_bar below 1", [=] { return entryPayloadWith ([] (juce::DynamicObject& o) { o.setProperty ("start_bar", 0); }); } },
            { "missing denominator", [=] { return entryPayloadWith ([] (juce::DynamicObject& o) { o.removeProperty ("denominator"); }); } },
            { "entries not an array", [] { auto p = payload(); p->setProperty ("entries", 5); return p; } },
            { "entries field missing", [] { auto p = payload(); return p; } },
            { "entry not an object", [] {
                 auto p = payload();
                 juce::Array<juce::var> entries;
                 entries.add (juce::var (7));
                 p->setProperty ("entries", juce::var (entries));
                 return p;
             } },
        };

        for (const auto& c : cases)
        {
            auto p = c.build();
            const auto reply = service.handleSetTimeSignatureTable (*p, {});
            VIT_CHECK (! replyOk (reply));
            VIT_CHECK (replyString (reply, "status") == "error");
            // Project untouched by the rejection.
            VIT_CHECK (editSigPoints (*edit) == pinned);
            logLine (std::string ("E5 reject ok: ") + c.name);
        }
    }

    // E6 — legacy default: a fresh project (and the strictly-older bare
    // TIMESIG shape) discloses a single 4/4 entry on the bar line.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        const auto disclosed = disclosedTable (*edit);
        VIT_CHECK (disclosed.size() == 1);

        if (disclosed.size() == 1)
            VIT_CHECK (disclosed[0].startBar == 1 && disclosed[0].num == 4 && disclosed[0].den == 4 && disclosed[0].onBarLine);
    }
    {
        auto file = tempProjectFile ("table485legacybare");
        {
            auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
            auto* timeSig = edit->tempoSequence.getTimeSig (0);
            VIT_CHECK (timeSig != nullptr);
            timeSig->state.removeProperty (te::IDs::numerator, nullptr);
            timeSig->state.removeProperty (te::IDs::denominator, nullptr);
            VIT_CHECK (te::EditFileOperations (*edit).saveAs (file, true));
        }
        {
            auto reloaded = te::loadEditFromFile (engine, file);
            VIT_CHECK (reloaded != nullptr);
            const auto disclosed = disclosedTable (*reloaded);
            VIT_CHECK (disclosed.size() == 1);

            if (disclosed.size() == 1)
                VIT_CHECK (disclosed[0].startBar == 1 && disclosed[0].num == 4 && disclosed[0].den == 4 && disclosed[0].onBarLine);
        }
        file.deleteFile();
    }

    // E7 — off-bar-line legacy point (non-command state): disclosed at its
    // containing bar with on_bar_line=false, and deleted by a table set that
    // has no entry at its beat (coinciding points are rewritten, others
    // removed).
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);

        // Hand-built legacy state: a stray 3/4 point at beat 3 — no command
        // places a point there (the default grid is 4/4 from beat 0).
        auto stray = edit->tempoSequence.insertTimeSig (te::BeatPosition::fromBeats (3.0));
        VIT_CHECK (stray != nullptr);

        if (stray != nullptr)
        {
            stray->numerator = 3;
            stray->denominator = 4;
        }

        const auto disclosed = disclosedTable (*edit);
        VIT_CHECK (disclosed.size() == 2);

        if (disclosed.size() == 2)
        {
            VIT_CHECK (disclosed[0].startBar == 1 && disclosed[0].num == 4 && disclosed[0].den == 4 && disclosed[0].onBarLine);
            // Beat 3 sits inside bar 1 (4/4 spans beats 0..4) and starts no
            // bar line → containing bar 1, on_bar_line false.
            VIT_CHECK (disclosed[1].startBar == 1 && disclosed[1].num == 3 && disclosed[1].den == 4 && ! disclosed[1].onBarLine);
        }

        auto service = makeService (edit.get());
        VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4} }), {}))));

        const auto points = editSigPoints (*edit);
        VIT_CHECK (points.size() == 2);

        if (points.size() == 2)
        {
            VIT_CHECK ((points[0] == SigPoint { 0.0, 2, 4 }));
            VIT_CHECK ((points[1] == SigPoint { 2.0, 3, 4 }));
        }
    }

    // E8 — whole-beat fail-closed (485 R2): the engine positions time-sig
    // points on whole beats (insertTimeSig rounds to the nearest beat
    // internally), so a table whose derived start beat is fractional is
    // rejected with the offending entry and beat value, project untouched;
    // denominators that divide 4 keep every entry on a whole beat.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());
        VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4} }), {}))));
        const auto pinned = editSigPoints (*edit);
        VIT_CHECK (pinned.size() == 2);

        // Negative: entry 2 would start at beat 3.5 (one 7/8 bar = 3.5 beats).
        auto reply = service.handleSetTimeSignatureTable (*tablePayload ({ {1, 7, 8}, {2, 4, 4} }), {});
        VIT_CHECK (! replyOk (reply));
        VIT_CHECK (replyString (reply, "status") == "error");
        // The rejection names the entry and the computed beat position.
        VIT_CHECK (replyString (reply, "message").contains ("entry 2"));
        VIT_CHECK (replyString (reply, "message").contains ("3.5"));
        // Project untouched by the rejection.
        VIT_CHECK (editSigPoints (*edit) == pinned);

        // Positive: entry 2 starts at beat 3 (one 6/8 bar = 3 whole beats).
        auto ok = service.handleSetTimeSignatureTable (*tablePayload ({ {1, 6, 8}, {2, 4, 4} }), {});
        VIT_CHECK (replyOk (ok));

        const auto points = editSigPoints (*edit);
        VIT_CHECK (points.size() == 2);

        if (points.size() == 2)
        {
            VIT_CHECK ((points[0] == SigPoint { 0.0, 6, 8 }));
            VIT_CHECK ((points[1] == SigPoint { 3.0, 4, 4 }));
        }
    }

    logLine ("group E complete");
}

// =============================================================================
// Group F — gapped-table face (KERNEL-TIMESIG-GAPPED-1)
// =============================================================================

static void runGappedTableTests (te::Engine& engine)
{
    logLine ("== group F: gapped time signature table ==");

    // F1 — the probe case: {1=2/4, 2=3/4, 4=2/4} (entry 2 spans bars 2-3).
    // Bar numbers resolve against the NEW table's own grid, so bar 4 starts
    // after bars 1..3 = 2 + 3 + 3 (bar 3 inherits entry 2's 3/4) = beat 8.
    // 485's contiguous accumulation treated every listed entry as exactly one
    // bar long and landed the third point at beat 5 (= bar 3), which the
    // real-stack probe pinned as disclosure start_bar:3 (should be 4).
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());

        auto reply = service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4}, {4, 2, 4} }), {});
        VIT_CHECK (replyOk (reply));

        // Engine point readback: derived start beats are 0 / 2 / 8 (第 2 项
        // 起点 2 拍、第 3 项起点 8 拍).
        const auto points = editSigPoints (*edit);
        VIT_CHECK (points.size() == 3);

        if (points.size() == 3)
        {
            VIT_CHECK ((points[0] == SigPoint { 0.0, 2, 4 }));
            VIT_CHECK ((points[1] == SigPoint { 2.0, 3, 4 }));
            VIT_CHECK ((points[2] == SigPoint { 8.0, 2, 4 }));
        }

        // Engine bar grid (0-based bar index): bar index 1 at beat 2 (bar 2),
        // index 3 at beat 8 (bar 4) and index 4 at beat 10 (bar 5 is governed
        // by the third entry's 2/4) — cross-checked with the engine's own bar
        // arithmetic, not just our disclosure walk.
        VIT_CHECK ((nearBeat (edit->tempoSequence.toBeats (te::tempo::BarsAndBeats { 1, {}, 4 }).inBeats(), 2.0)));
        VIT_CHECK ((nearBeat (edit->tempoSequence.toBeats (te::tempo::BarsAndBeats { 3, {}, 4 }).inBeats(), 8.0)));
        VIT_CHECK ((nearBeat (edit->tempoSequence.toBeats (te::tempo::BarsAndBeats { 4, {}, 4 }).inBeats(), 10.0)));

        // Disclosure per-item equality with what was set (incl. on_bar_line):
        // the probe's defect showed the third entry at start_bar 3.
        const auto disclosed = disclosedTable (*edit);
        VIT_CHECK (disclosed.size() == 3);

        if (disclosed.size() == 3)
        {
            VIT_CHECK (disclosed[0].startBar == 1 && disclosed[0].num == 2 && disclosed[0].den == 4 && disclosed[0].onBarLine);
            VIT_CHECK (disclosed[1].startBar == 2 && disclosed[1].num == 3 && disclosed[1].den == 4 && disclosed[1].onBarLine);
            VIT_CHECK (disclosed[2].startBar == 4 && disclosed[2].num == 2 && disclosed[2].den == 4 && disclosed[2].onBarLine);
        }

        const auto echoed = replyTable (reply);
        VIT_CHECK (echoed.size() == 3);

        if (echoed.size() == 3)
            VIT_CHECK (echoed[2].startBar == 4 && echoed[2].num == 2 && echoed[2].den == 4 && echoed[2].onBarLine);
    }

    // F2 — a bigger gap: {1=2/4, 2=5/4, 5=3/4} (entry 2 spans bars 2-4).
    // Bar 5 starts after 2 + 5 + 5 + 5 = beat 17.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());

        auto reply = service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 5, 4}, {5, 3, 4} }), {});
        VIT_CHECK (replyOk (reply));

        const auto points = editSigPoints (*edit);
        VIT_CHECK (points.size() == 3);

        if (points.size() == 3)
        {
            VIT_CHECK ((points[0] == SigPoint { 0.0, 2, 4 }));
            VIT_CHECK ((points[1] == SigPoint { 2.0, 5, 4 }));
            VIT_CHECK ((points[2] == SigPoint { 17.0, 3, 4 }));
        }

        // Engine bar grid: bar index 4 (bar 5) at beat 17, bar index 5 at 20.
        VIT_CHECK ((nearBeat (edit->tempoSequence.toBeats (te::tempo::BarsAndBeats { 4, {}, 4 }).inBeats(), 17.0)));
        VIT_CHECK ((nearBeat (edit->tempoSequence.toBeats (te::tempo::BarsAndBeats { 5, {}, 4 }).inBeats(), 20.0)));

        const auto disclosed = disclosedTable (*edit);
        VIT_CHECK (disclosed.size() == 3);

        if (disclosed.size() == 3)
        {
            VIT_CHECK (disclosed[0].startBar == 1 && disclosed[0].num == 2 && disclosed[0].den == 4 && disclosed[0].onBarLine);
            VIT_CHECK (disclosed[1].startBar == 2 && disclosed[1].num == 5 && disclosed[1].den == 4 && disclosed[1].onBarLine);
            VIT_CHECK (disclosed[2].startBar == 5 && disclosed[2].num == 3 && disclosed[2].den == 4 && disclosed[2].onBarLine);
        }
    }

    // F3 — contiguity is untouched by the fixed derivation: the contiguous
    // table's start beats remain 0 / 2 / 5 (485 E1's exact expectations), so
    // the gapped fix changes gapped tables only.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());

        VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4}, {3, 2, 4} }), {}))));

        const auto points = editSigPoints (*edit);
        VIT_CHECK (points.size() == 3);

        if (points.size() == 3)
        {
            VIT_CHECK ((points[0] == SigPoint { 0.0, 2, 4 }));
            VIT_CHECK ((points[1] == SigPoint { 2.0, 3, 4 }));
            VIT_CHECK ((points[2] == SigPoint { 5.0, 2, 4 }));
        }

        const auto disclosed = disclosedTable (*edit);
        VIT_CHECK (disclosed.size() == 3);

        if (disclosed.size() == 3)
        {
            VIT_CHECK (disclosed[0].startBar == 1 && disclosed[0].onBarLine);
            VIT_CHECK (disclosed[1].startBar == 2 && disclosed[1].onBarLine);
            VIT_CHECK (disclosed[2].startBar == 3 && disclosed[2].onBarLine);
        }
    }

    // F4 — whole-beat fail-closed survives the gapped derivation: a gapped
    // table whose derived start beat is fractional (entry 2 at one 7/8 bar =
    // beat 3.5) is rejected naming the entry, project untouched; and a gapped
    // table with whole-beat-denominator meters ({1=6/8, 2=4/4, 4=2/4}: beats
    // 0 / 3 / 11) still applies.
    {
        auto edit = tracktion::engine::test_utilities::createTestEdit (engine);
        auto service = makeService (edit.get());
        VIT_CHECK ((replyOk (service.handleSetTimeSignatureTable (*tablePayload ({ {1, 2, 4}, {2, 3, 4} }), {}))));
        const auto pinned = editSigPoints (*edit);
        VIT_CHECK (pinned.size() == 2);

        auto reply = service.handleSetTimeSignatureTable (*tablePayload ({ {1, 7, 8}, {2, 3, 4}, {5, 2, 4} }), {});
        VIT_CHECK (! replyOk (reply));
        VIT_CHECK (replyString (reply, "status") == "error");
        VIT_CHECK (replyString (reply, "message").contains ("entry 2"));
        VIT_CHECK (replyString (reply, "message").contains ("3.5"));
        VIT_CHECK (editSigPoints (*edit) == pinned);

        auto ok = service.handleSetTimeSignatureTable (*tablePayload ({ {1, 6, 8}, {2, 4, 4}, {4, 2, 4} }), {});
        VIT_CHECK (replyOk (ok));

        const auto points = editSigPoints (*edit);
        VIT_CHECK (points.size() == 3);

        if (points.size() == 3)
        {
            VIT_CHECK ((points[0] == SigPoint { 0.0, 6, 8 }));
            VIT_CHECK ((points[1] == SigPoint { 3.0, 4, 4 }));
            VIT_CHECK ((points[2] == SigPoint { 11.0, 2, 4 }));
        }

        const auto disclosed = disclosedTable (*edit);
        VIT_CHECK (disclosed.size() == 3);

        if (disclosed.size() == 3)
        {
            VIT_CHECK (disclosed[0].startBar == 1 && disclosed[0].onBarLine);
            VIT_CHECK (disclosed[1].startBar == 2 && disclosed[1].onBarLine);
            VIT_CHECK (disclosed[2].startBar == 4 && disclosed[2].onBarLine);
        }
    }

    logLine ("group F complete");
}

// =============================================================================
// main
// =============================================================================

int main()
{
    logLine ("VitTimeSignatureTests start");

    tracktion::engine::Engine engine { "VitTimeSignatureTests" };

    runCommandFaceTests (engine);
    runStringParseTests();
    runRoundTripTests (engine);
    runLegacyCompatTests (engine);
    runTableTests (engine);
    runGappedTableTests (engine);

    char verdict[96];
    std::snprintf (verdict, sizeof (verdict), "VERDICT %s (failures=%d)", gFailures == 0 ? "PASS" : "FAIL", gFailures);
    logLine (verdict);
    return gFailures == 0 ? 0 : 1;
}
