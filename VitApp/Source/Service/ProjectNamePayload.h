/*
    ProjectNamePayload.h - KERNEL-NEWPROJ-NAME-1

    Creation-time project name for the new_project command face (SHELL-4
    legacy boundary 1: a "new project <X>" chat intent landed as draft
    Unsaved.vit because the kernel command surface accepted no name).

    Contract:
    - `project_name` is an OPTIONAL new_project payload field (same shape as
      the KERNEL-TIMESIG-1 `time_signature` field): absent = current behaviour
      (unnamed draft), zero change for every existing caller.
    - Present: trimmed; empty-after-trim, >maxLength, or containing C0 control
      characters is a fail-closed rejection of the whole command (the
      time_signature precedent - an invalid value never silently creates a
      degraded project).
    - Accepted names are stored on the edit state under statePropertyID so the
      name survives persistence (AGENTS 11 round-trip) and rides the standard
      state disclosure into the observation chain.
    - The default-project XML (boot draft) is by definition the UNNAMED draft:
      reloadProjectFromDefaultXml strips any name residue left behind by
      auto-saves of named projects, so the boot draft identity never displays
      a stale project name.

    Encoding note: this file is deliberately pure ASCII. The build machines
    run codepage 936 (GBK) and UTF-8-no-BOM sources with CJK comment bytes
    can swallow line endings there (C4819/C4716 class failures).
*/

#pragma once

#include <juce_core/juce_core.h>

namespace vit::ProjectNaming
{

/** Edit-state property that carries the creation-time project name. */
constexpr auto* statePropertyID = "vit_project_name";

/** new_project payload / reply / state-disclosure key. */
constexpr auto* payloadKey = "project_name";

/** Hard length cap for a creation-time project name (chars, post-trim). */
constexpr int maxLength = 128;

/**
    Parse the optional new_project `project_name` payload field.

    @param payload  Value of the payload field (juce::var; void = absent).
    @param out      Receives the trimmed, validated name on success.
    @param error    Receives a human-readable reason on failure.

    @returns true when the field is absent OR a valid name; false = the whole
    command must be rejected (fail-closed), `out` left untouched.
*/
inline bool parseNewProjectName (const juce::var& payload, juce::String& out, juce::String& error)
{
    if (payload.isVoid())
    {
        out.clear();
        return true;
    }

    const auto name = payload.toString().trim();

    if (name.isEmpty())
    {
        error = "project_name is empty";
        return false;
    }

    if (name.length() > maxLength)
    {
        error = "project_name too long (max " + juce::String (maxLength) + " chars)";
        return false;
    }

    for (int i = 0; i < name.length(); ++i)
    {
        if (name[i] < ' ')
        {
            error = "project_name contains control characters";
            return false;
        }
    }

    out = name;
    return true;
}

} // namespace vit::ProjectNaming
