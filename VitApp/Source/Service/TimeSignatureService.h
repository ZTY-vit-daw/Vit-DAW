#pragma once

#include <functional>
#include <vector>

#include <JuceHeader.h>
#include <tracktion_engine/tracktion_engine.h>

namespace vit
{

namespace te = tracktion;

// KERNEL-TIMESIG-1: the project time-signature command face.
//
// Meter lives in the engine's tempo sequence (TimeSigSetting index 0) — the
// same store the music_context disclosure already reads — so persistence and
// old-project semantics come from the engine's own ValueTree:
//   * TimeSigSetting wires numerator/denominator as CachedValues with default
//     4 — a project file saved before any non-4/4 meter (i.e. every existing
//     Vit project) loads as 4/4 with zero behavioural change (AGENTS §11).
//   * Unknown out-of-range values are rejected on the command face before any
//     state is touched (fail-closed); persisted ints are engine-native.
//
// The write path follows the set_tempo precedent (CommandDispatcher
// handleSetTempo): assign the value, then Edit::markAsChanged() — the raw
// ValueTree/CachedValue write does not synchronously reach the undo change
// machinery, and without the explicit mark an open_project'd edit would skip
// the disk write while runAutoPersist still reports success — then the
// governance-aware auto-persist funnel saves the working copy.
//
// Creation-time application (new_project payload time_signature "N/D", the
// W01 contract string format from docs/LEGAME_DESIGN_CONTRACT_V0.md §4.6
// workspace.timing.time_signature — bridging note for the 373 coursetemplate
// assembly: this kernel accepts exactly that field's value) shares the same
// parse/validate/apply helpers so both faces enforce one validation domain.
//
// KERNEL-TIMESIG-TABLE-1 adds the whole-table face (set_time_signature_table)
// and the per-point disclosure (music_context.time_signatures). One payload
// entry of that table:
struct TimeSigTableEntry
{
    int startBar = 0;
    int numerator = 0;
    int denominator = 0;
    double startBeat = 0.0; // derived: sum of the preceding entries' bar lengths
};

// 小节号按新表自身换算 (bar numbers resolve against the NEW table itself, not
// the project's existing bar grid): entry k's start beat is the sum of the
// previous entries' bar lengths in beats, each numerator * 4 / denominator
// (quarter note = 1 beat). Entry 1 always lands on beat 0, so setting the
// same table twice is a state no-op (idempotence). The engine can never
// delete time sig 0 (removeTimeSig no-ops on index 0), so entry 1 rewrites
// that setting in place — the exact path set_time_signature uses.
class TimeSignatureService final
{
public:
    using EditGetter = std::function<te::Edit*()>;
    using AutoPersist = std::function<bool()>;

    TimeSignatureService (EditGetter editGetter, AutoPersist autoPersistAction);

    // Command face: set_time_signature { numerator: int, denominator: int }.
    // Fail-closed: any invalid input is rejected without touching the edit.
    juce::String handleSetTimeSignature (const juce::DynamicObject&, const juce::String&) const;

    // Command face (KERNEL-TIMESIG-TABLE-1): set_time_signature_table
    // { entries: [ { start_bar, numerator, denominator }, ... ] } — replaces
    // the project's whole time-signature table. Fail-closed: any invalid
    // entry (empty array, first start_bar != 1, non-increasing start_bar,
    // out-of-range or non-integer fields) is rejected with a specific reason
    // and the edit is left untouched.
    juce::String handleSetTimeSignatureTable (const juce::DynamicObject&, const juce::String&) const;

    // Parse the W01 contract string form "N/D" (positive integers, each in
    // [kMinTimeSigValue, kMaxTimeSigValue], no extra characters). Returns
    // false with a specific error and leaves the outputs untouched.
    static bool parseTimeSignatureString (const juce::String& text, int& numerator, int& denominator, juce::String& error);

    // Validate (int bounds) and apply numerator/denominator to time sig 0 of
    // the edit's tempo sequence, then mark the edit changed. Returns false
    // with a specific error and leaves the edit untouched on rejection.
    static bool applyToEdit (te::Edit& edit, int numerator, int denominator, juce::String& error);

    // Parse and validate the set_time_signature_table payload (fail-closed).
    // Constraints: entries non-empty array of objects; start_bar from 1,
    // strictly increasing, first entry exactly 1; numerator/denominator
    // strict JSON integers in [kMinTimeSigValue, kMaxTimeSigValue]; and every
    // derived start beat must land on a whole beat — the engine positions
    // time-sig points on whole beats (insertTimeSig rounds to the nearest
    // beat internally), so a fractional accumulated beat (e.g. after a 7/8
    // bar = 3.5) can never be applied faithfully and rejects the whole table.
    // Derives each entry's start beat (cumulative sum of the previous
    // entries' numerator * 4 / denominator). Returns false with a specific
    // error and leaves entriesOut untouched on rejection.
    static bool parseTablePayload (const juce::DynamicObject& object,
                                   std::vector<TimeSigTableEntry>& entriesOut,
                                   juce::String& error);

    // Replace the edit's whole time-signature table with the (pre-validated)
    // entries. Entry 1 rewrites time sig 0 in place (set_time_signature's
    // path); existing points whose start beat coincides with a new-table
    // start are rewritten in place, remaining legacy points are removed and
    // missing points inserted at the table's own beats; then the edit is
    // marked changed. Returns false with a specific error if the engine
    // surface is unavailable.
    static bool applyTableToEdit (te::Edit& edit,
                                  const std::vector<TimeSigTableEntry>& entries,
                                  juce::String& error);

    // KERNEL-TIMESIG-TABLE-1 disclosure: one {start_bar, numerator,
    // denominator, on_bar_line} object per time-sig point, ordered by start
    // beat, start_bar from 1. Bar numbers resolve against the bar grid the
    // table itself defines (entry k's bar = 1 + number of grid bar lines at
    // beats before it, grid periods = each point's numerator * 4 /
    // denominator). A point that starts no grid bar line (non-command legacy
    // state) reports its containing bar with on_bar_line = false. Existing
    // music_context keys (time_signature / time_sig_setting_count, reading
    // time sig 0) are unchanged.
    static juce::Array<juce::var> describeTimeSignatures (const te::TempoSequence& sequence);

    static constexpr int kMinTimeSigValue = 1;
    static constexpr int kMaxTimeSigValue = 64;

private:
    static juce::String makeErrorReply (const juce::String& message);

    EditGetter getEdit;
    AutoPersist autoPersist;
};

} // namespace vit
