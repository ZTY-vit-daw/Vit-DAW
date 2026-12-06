#include "TimeSignatureService.h"

#include <algorithm>
#include <cmath>

namespace vit
{

TimeSignatureService::TimeSignatureService (EditGetter editGetter, AutoPersist autoPersistAction)
    : getEdit (std::move (editGetter)),
      autoPersist (std::move (autoPersistAction))
{
}

namespace
{

// Strict unsigned-integer part for the "N/D" wire form: digits only, no
// sign/space/decimal tolerance (juce::String::getIntValue silently returns 0
// on junk — that must never become a persisted numerator/denominator).
bool parseStrictPositiveInt (const juce::String& text, int& valueOut)
{
    if (text.isEmpty() || text.length() > 9)
        return false;

    for (int i = 0; i < text.length(); ++i)
    {
        const auto c = text[i];
        if (c < '0' || c > '9')
            return false;
    }

    const int value = text.getIntValue();
    if (value < TimeSignatureService::kMinTimeSigValue || value > TimeSignatureService::kMaxTimeSigValue)
        return false;

    valueOut = value;
    return true;
}

juce::String rangeHint()
{
    return juce::String (TimeSignatureService::kMinTimeSigValue) + ".."
         + juce::String (TimeSignatureService::kMaxTimeSigValue);
}

} // namespace

juce::String TimeSignatureService::handleSetTimeSignature (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    // Discrete ints only: a JSON 2.5 or "2" is a caller error, not something
    // to round or coerce (fail-closed, same discipline as set_project_key's
    // scale whitelist; unlike set_tempo's bpm which is continuous).
    const auto numeratorVar = object.getProperty ("numerator");
    const auto denominatorVar = object.getProperty ("denominator");

    if (! numeratorVar.isInt() && ! numeratorVar.isInt64())
        return makeErrorReply ("set_time_signature requires an integer numerator field");

    if (! denominatorVar.isInt() && ! denominatorVar.isInt64())
        return makeErrorReply ("set_time_signature requires an integer denominator field");

    const auto numerator = static_cast<int> (numeratorVar);
    const auto denominator = static_cast<int> (denominatorVar);

    juce::String error;
    if (! applyToEdit (*edit, numerator, denominator, error))
        return makeErrorReply (error);

    if (! autoPersist())
        return makeErrorReply ("Time signature updated in memory but failed to save project");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Time signature updated");
    response->setProperty ("time_signature", juce::String (numerator) + "/" + juce::String (denominator));
    response->setProperty ("numerator", numerator);
    response->setProperty ("denominator", denominator);
    return juce::JSON::toString (juce::var (response.release()));
}

bool TimeSignatureService::parseTimeSignatureString (const juce::String& text, int& numerator, int& denominator, juce::String& error)
{
    // W01 contract wire form (docs/LEGAME_DESIGN_CONTRACT_V0.md §4.6): a
    // single "N/D" with N,D positive integers. Everything else — missing or
    // extra '/', empty parts, signs, decimals, whitespace, out-of-range — is
    // rejected with a specific error so callers can fail closed.
    const auto trimmed = text.trim();

    if (! trimmed.containsChar ('/') || trimmed.indexOf ("/") != trimmed.lastIndexOf ("/"))
    {
        error = "time_signature must be in the form N/D";
        return false;
    }

    const auto numeratorText = trimmed.upToFirstOccurrenceOf ("/", false, false);
    const auto denominatorText = trimmed.fromLastOccurrenceOf ("/", false, false);

    int parsedNumerator = 0;
    int parsedDenominator = 0;

    if (! parseStrictPositiveInt (numeratorText, parsedNumerator))
    {
        error = "time_signature numerator '" + numeratorText + "' must be an integer in " + rangeHint();
        return false;
    }

    if (! parseStrictPositiveInt (denominatorText, parsedDenominator))
    {
        error = "time_signature denominator '" + denominatorText + "' must be an integer in " + rangeHint();
        return false;
    }

    numerator = parsedNumerator;
    denominator = parsedDenominator;
    return true;
}

bool TimeSignatureService::applyToEdit (te::Edit& edit, int numerator, int denominator, juce::String& error)
{
    if (numerator < kMinTimeSigValue || numerator > kMaxTimeSigValue
        || denominator < kMinTimeSigValue || denominator > kMaxTimeSigValue)
    {
        error = "time signature values must be integers in " + rangeHint();
        return false;
    }

    auto* timeSig = edit.tempoSequence.getTimeSig (0);

    if (timeSig == nullptr)
    {
        error = "Unable to access master time signature";
        return false;
    }

    timeSig->numerator = numerator;
    timeSig->denominator = denominator;

    // Same latent save hole as set_tempo / set_project_key: the CachedValue
    // write does not synchronously mark the edit changed, so an
    // open_project'd edit would silently skip the disk write while the
    // persist funnel reports success. Register the change explicitly.
    edit.markAsChanged();

    error = {};
    return true;
}

juce::String TimeSignatureService::makeErrorReply (const juce::String& message)
{
    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "error");
    response->setProperty ("message", message);
    return juce::JSON::toString (juce::var (response.release()));
}

// --- KERNEL-TIMESIG-TABLE-1: whole-table command face -------------------------

namespace
{

// Strict JSON integer extraction shared by the table face: a JSON 2.5, "2" or
// true is a caller error, never coerced (same discipline as
// handleSetTimeSignature's numerator/denominator checks).
bool strictIntProperty (const juce::var& value, int& valueOut)
{
    if (! value.isInt() && ! value.isInt64())
        return false;

    valueOut = static_cast<int> (value);
    return true;
}

// Bar-line coincidence tolerance in beats: both sides are small-integer
// arithmetic (numerator * 4 / denominator sums), so anything within noise is
// a coincidence and anything looser is a genuinely different point.
constexpr double kBeatEpsilon = 1e-6;

bool beatsCoincide (double a, double b)
{
    return std::abs (a - b) <= kBeatEpsilon;
}

} // namespace

juce::String TimeSignatureService::handleSetTimeSignatureTable (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    std::vector<TimeSigTableEntry> entries;
    juce::String error;

    // Fail-closed gate: parseTablePayload validates every constraint before
    // any state is touched, so a rejected payload leaves the project exactly
    // as it was.
    if (! parseTablePayload (object, entries, error))
        return makeErrorReply (error);

    if (! applyTableToEdit (*edit, entries, error))
        return makeErrorReply (error);

    if (! autoPersist())
        return makeErrorReply ("Time signature table updated in memory but failed to save project");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Time signature table updated");
    response->setProperty ("time_signature", juce::String (entries[0].numerator) + "/" + juce::String (entries[0].denominator));
    response->setProperty ("time_sig_setting_count", (int) entries.size());
    response->setProperty ("time_signatures", juce::var (describeTimeSignatures (edit->tempoSequence)));
    return juce::JSON::toString (juce::var (response.release()));
}

bool TimeSignatureService::parseTablePayload (const juce::DynamicObject& object,
                                              std::vector<TimeSigTableEntry>& entriesOut,
                                              juce::String& error)
{
    // Parse into a local vector so a rejection anywhere leaves entriesOut
    // exactly as the caller passed it ("untouched on rejection" holds
    // literally, including mid-parse failures).
    std::vector<TimeSigTableEntry> parsed;

    const auto entriesVar = object.getProperty ("entries");

    if (! entriesVar.isArray())
    {
        error = "set_time_signature_table requires an entries array";
        return false;
    }

    const auto count = entriesVar.size();

    if (count <= 0)
    {
        error = "set_time_signature_table entries must not be empty";
        return false;
    }

    for (int i = 0; i < count; ++i)
    {
        const auto& itemVar = entriesVar[i];
        auto* item = itemVar.getDynamicObject();

        if (item == nullptr)
        {
            error = "set_time_signature_table entry " + juce::String (i + 1) + " must be an object";
            return false;
        }

        TimeSigTableEntry entry;

        if (! strictIntProperty (item->getProperty ("start_bar"), entry.startBar))
        {
            error = "set_time_signature_table entry " + juce::String (i + 1) + " requires an integer start_bar field";
            return false;
        }

        if (! strictIntProperty (item->getProperty ("numerator"), entry.numerator))
        {
            error = "set_time_signature_table entry " + juce::String (i + 1) + " requires an integer numerator field";
            return false;
        }

        if (! strictIntProperty (item->getProperty ("denominator"), entry.denominator))
        {
            error = "set_time_signature_table entry " + juce::String (i + 1) + " requires an integer denominator field";
            return false;
        }

        if (entry.startBar < 1)
        {
            error = "set_time_signature_table start_bar values must be 1 or greater (entry " + juce::String (i + 1) + ")";
            return false;
        }

        if (entry.numerator < kMinTimeSigValue || entry.numerator > kMaxTimeSigValue
            || entry.denominator < kMinTimeSigValue || entry.denominator > kMaxTimeSigValue)
        {
            error = "time signature values must be integers in " + rangeHint();
            return false;
        }

        parsed.push_back (entry);
    }

    if (parsed.empty() || parsed[0].startBar != 1)
    {
        error = "set_time_signature_table first entry start_bar must be 1";
        return false;
    }

    for (std::size_t i = 1; i < parsed.size(); ++i)
    {
        if (parsed[i].startBar <= parsed[i - 1].startBar)
        {
            error = "set_time_signature_table start_bar values must be strictly increasing (entry "
                    + juce::String ((int) i + 1) + ")";
            return false;
        }
    }

    // 小节号按新表自身换算: entry k's start beat is bar s_k's position in the
    // NEW table's own grid. Every bar between entry k-1's start_bar and entry
    // k's start_bar is governed by entry k-1's meter, so the advance is
    // (startBar_k - startBar_{k-1}) bars of entry k-1's length
    // (numerator * 4 / denominator beats, quarter note = 1 beat). A contiguous
    // table accumulates exactly as before; a gapped table (e.g. {1=2/4,
    // 2=3/4, 4=2/4}, entry 2 spanning bars 2-3) now lands its later entries on
    // the bar numbers the caller asked for (bar 4 = beat 2 + 2*3 = 8) instead
    // of on the sum of listed bars' lengths (beat 5 = bar 3). Entry 1 lands
    // on beat 0 by construction. KERNEL-TIMESIG-GAPPED-1.
    for (std::size_t i = 0; i < parsed.size(); ++i)
    {
        if (i == 0)
        {
            parsed[0].startBeat = 0.0;
            continue;
        }

        const double barsBetween = static_cast<double> (parsed[i].startBar - parsed[i - 1].startBar);
        const double previousBarLength = parsed[i - 1].numerator * 4.0 / parsed[i - 1].denominator;
        parsed[i].startBeat = parsed[i - 1].startBeat + barsBetween * previousBarLength;
    }

    // Fail-closed on fractional start beats: the engine positions time-sig
    // points on whole beats (insertTimeSig rounds to the nearest beat
    // internally), so a table whose accumulated beat position is fractional
    // (e.g. after a 7/8 bar = 3.5 beats) would land somewhere other than
    // where the caller asked — reject the whole table instead of silently
    // snapping it to a whole beat.
    for (std::size_t i = 0; i < parsed.size(); ++i)
    {
        const double entryBeat = parsed[i].startBeat;
        const double nearestWholeBeat = std::floor (entryBeat + 0.5);

        if (! beatsCoincide (entryBeat, nearestWholeBeat))
        {
            error = "set_time_signature_table entry " + juce::String ((int) i + 1)
                    + " starts at beat " + juce::String (entryBeat, 2)
                    + " (fractional): the engine positions time signature points on whole beats, so every bar-number offset must resolve to whole beats (denominators that divide 4 do)";
            return false;
        }
    }

    entriesOut = std::move (parsed);
    error = {};
    return true;
}

bool TimeSignatureService::applyTableToEdit (te::Edit& edit,
                                             const std::vector<TimeSigTableEntry>& entries,
                                             juce::String& error)
{
    if (entries.empty())
    {
        error = "set_time_signature_table entries must not be empty";
        return false;
    }

    auto& sequence = edit.tempoSequence;
    const int existingCount = sequence.getNumTimeSigs();

    if (existingCount < 1 || sequence.getTimeSig (0) == nullptr)
    {
        error = "Unable to access master time signature";
        return false;
    }

    // 1) Legacy points whose start beat coincides with no new-table start are
    //    removed; coinciding points are rewritten below. Index 0 is never a
    //    removal candidate (the engine no-ops removeTimeSig on index 0, and
    //    entry 1 owns that setting). Descending order keeps indices valid as
    //    children are removed.
    for (int i = existingCount; --i >= 1;)
    {
        auto* setting = sequence.getTimeSig (i);

        if (setting == nullptr)
            continue;

        const double beat = setting->startBeatNumber.get().inBeats();
        bool coincides = false;

        for (std::size_t k = 1; k < entries.size(); ++k)
        {
            if (beatsCoincide (beat, entries[k].startBeat))
            {
                coincides = true;
                break;
            }
        }

        if (! coincides)
            sequence.removeTimeSig (i);
    }

    // 2) Entry 1 rewrites time sig 0 in place — the same path (and the same
    //    engine store) set_time_signature writes.
    if (auto* first = sequence.getTimeSig (0))
    {
        first->numerator = entries[0].numerator;
        first->denominator = entries[0].denominator;
    }

    // 3) Entries 2..N ascending: the engine returns the existing setting when
    //    one already starts at the requested beat (in-place rewrite) and
    //    inserts a new point otherwise; inserting in ascending beat order
    //    keeps the sequence's children sorted.
    for (std::size_t k = 1; k < entries.size(); ++k)
    {
        auto setting = sequence.insertTimeSig (te::BeatPosition::fromBeats (entries[k].startBeat));

        if (setting == nullptr)
        {
            error = "Unable to insert time signature at bar " + juce::String (entries[k].startBar);
            return false;
        }

        setting->numerator = entries[k].numerator;
        setting->denominator = entries[k].denominator;
    }

    // Same latent save hole as set_tempo / set_time_signature: raw state
    // writes do not synchronously mark the edit changed. Register explicitly
    // so the persist funnel actually writes.
    edit.markAsChanged();

    error = {};
    return true;
}

juce::Array<juce::var> TimeSignatureService::describeTimeSignatures (const te::TempoSequence& sequence)
{
    struct Point
    {
        double beat;
        int numerator;
        int denominator;
    };

    std::vector<Point> points;
    const int count = sequence.getNumTimeSigs();

    for (int i = 0; i < count; ++i)
    {
        if (auto* setting = sequence.getTimeSig (i))
            points.push_back ({ setting->startBeatNumber.get().inBeats(),
                                (int) setting->numerator.get(),
                                (int) setting->denominator.get() });
    }

    std::stable_sort (points.begin(), points.end(),
                      [] (const Point& a, const Point& b) { return a.beat < b.beat; });

    // Bar grid resolved against the table itself: bar 1 starts at beat 0 and
    // the grid advances by the governing point's bar length until the next
    // point takes over. lineBeat tracks the start beat of bar `bar`.
    juce::Array<juce::var> out;
    double lineBeat = 0.0;
    int bar = 1;

    for (std::size_t i = 0; i < points.size(); ++i)
    {
        if (i > 0)
        {
            // Advance the grid through every earlier point's governed span;
            // the last span ends exactly at this point's beat.
            for (std::size_t j = 0; j < i; ++j)
            {
                const double spanEnd = (j == i - 1) ? points[i].beat : points[j + 1].beat;
                const double barLength = points[j].numerator * 4.0 / points[j].denominator;

                while (lineBeat + barLength <= spanEnd + kBeatEpsilon)
                {
                    lineBeat += barLength;
                    ++bar;
                }
            }
        }

        auto* item = new juce::DynamicObject();
        item->setProperty ("start_bar", bar);
        item->setProperty ("numerator", points[i].numerator);
        item->setProperty ("denominator", points[i].denominator);
        item->setProperty ("on_bar_line", beatsCoincide (points[i].beat, lineBeat));
        out.add (juce::var (item));
    }

    return out;
}

} // namespace vit
