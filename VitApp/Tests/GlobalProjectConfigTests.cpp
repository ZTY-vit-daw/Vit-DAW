// REC-ISOLATION-CONFIGDIR-1 acceptance tests: device-run user-config
// isolation via the VIT_DAW_USER_CONFIG_DIR environment variable.
//
// Production face (VitApp/Source/Core/VitGlobalProjectConfig.cpp):
//   resolveConfigDirectory() -- static, env-aware directory resolver:
//     T1  fail-open: env unset      -> legacy shared
//         userApplicationDataDirectory/Vit-DAW folder (byte-for-byte legacy
//         behaviour; old launchers / normal user journeys unchanged).
//     T4  fail-open: env blank/whitespace -> same as unset (trim).
//     T2  env set to a fresh per-run directory -> exactly that directory;
//         construction creates it on demand; recents round-trip
//         (prependRecentProject -> buildGetRecentProjectsReply) lands in
//         <dir>/global_project_config.json.
//     T3  zero-drift attestation: with the env override active, prepend +
//         reply never create or modify the user's real
//         %APPDATA%/Vit-DAW/global_project_config.json (byte-level content
//         and existence before == after; the SHA256 attestation face is the
//         device-script teardown). Read-only against the real file.
//
// Runtime state: the per-run isolation directory lives under the OS temp
// folder (unique per stamp+random) and is removed at the end; the real user
// config file is only read, never written (AGENTS.md section 10 hygiene).
//
// Platform note: env mutation uses SetEnvironmentVariableW directly (this
// JUCE tree exposes no SystemStats::setEnvironmentVariable), matching the
// GetEnvironmentVariableW read used by juce::SystemStats::getEnvironmentVariable.

#include "VitGlobalProjectConfig.h"

#include <cstdio>
#include <windows.h>

#define VIT_CHECK(expression) \
    ((expression) ? void() : vitFailCheck (__FILE__, __LINE__, #expression))

namespace
{

[[noreturn]] void vitFailCheck (const char* file, int line, const char* expression)
{
    std::fprintf (stderr, "%s:%d: check failed: %s\n", file, line, expression);
    std::_Exit (134);
}

juce::File legacyUserConfigFile()
{
    return juce::File::getSpecialLocation (juce::File::userApplicationDataDirectory)
               .getChildFile ("Vit-DAW")
               .getChildFile ("global_project_config.json");
}

// Byte-level snapshot of a file (or empty for absent): existence + content
// are pinned exactly, which is the same contract the device-script teardown
// attests with SHA256.
juce::MemoryBlock fileBytes (const juce::File& file)
{
    juce::MemoryBlock data;
    if (file.existsAsFile())
        file.loadFileAsData (data);
    return data;
}

juce::File makeUniqueTempDir()
{
    const auto stamp = juce::Time::currentTimeMillis();
    const auto salt = juce::Random::getSystemRandom().nextInt (0x7fffffff);
    auto dir = juce::File::getSpecialLocation (juce::File::tempDirectory)
                   .getChildFile ("vit_cfgiso_test_" + juce::String (stamp) + "_" + juce::String (salt));
    dir.deleteRecursively(); // defensive: start fresh even after a prior crash
    dir.createDirectory();
    return dir;
}

void setOverrideEnv (const juce::String& value)
{
    const auto wideName = juce::String ("VIT_DAW_USER_CONFIG_DIR").toWideCharPointer();
    // Empty value clears the variable (SetEnvironmentVariableW semantics),
    // matching the unset/blank fail-open shapes under test.
    SetEnvironmentVariableW (wideName, value.isEmpty() ? nullptr : juce::String (value).toWideCharPointer());
}

// Parses a recents reply/config JSON and reports status + the recent list,
// so assertions survive pretty vs compact formatting and path escaping.
bool parseRecents (const juce::String& json, juce::String& statusOut, juce::StringArray& recentsOut)
{
    const auto parsed = juce::JSON::parse (json);

    if (parsed.isVoid())
        return false;

    auto* root = parsed.getDynamicObject();

    if (root == nullptr)
        return false;

    statusOut = root->getProperty ("status").toString();
    recentsOut.clear();

    if (auto* arr = root->getProperty ("recent_projects").getArray())
        for (const auto& v : *arr)
            recentsOut.add (v.toString());

    return true;
}

} // namespace

int main()
{
    const juce::File legacyDir = juce::File::getSpecialLocation (juce::File::userApplicationDataDirectory)
                                     .getChildFile ("Vit-DAW");

    // T1 -- fail-open: env unset resolves to the legacy shared directory.
    setOverrideEnv ({});
    VIT_CHECK (vit::VitGlobalProjectConfig::resolveConfigDirectory() == legacyDir);

    // T4 -- fail-open: a blank/whitespace value is trimmed to unset.
    setOverrideEnv ("   ");
    VIT_CHECK (vit::VitGlobalProjectConfig::resolveConfigDirectory() == legacyDir);

    // T3 pre-state: byte snapshot (content + existence) of the user's real
    // recents file before any isolated-state work happens below.
    const juce::File realFile = legacyUserConfigFile();
    const juce::MemoryBlock realBytesBefore = fileBytes (realFile);
    const bool realExistedBefore = realFile.existsAsFile();

    // T2 -- env set: exact per-run directory, created on demand, recents
    // round-trip through the isolated config file.
    const juce::File isolatedDir = makeUniqueTempDir();
    setOverrideEnv (isolatedDir.getFullPathName());
    VIT_CHECK (vit::VitGlobalProjectConfig::resolveConfigDirectory() == isolatedDir);

    vit::VitGlobalProjectConfig isolatedConfig;
    VIT_CHECK (isolatedDir.isDirectory()); // construction created the override dir

    const juce::File fixtureProject = isolatedDir.getChildFile ("fixture_project.vit");
    fixtureProject.replaceWithText ("fixture", false, false);
    VIT_CHECK (fixtureProject.existsAsFile());

    isolatedConfig.prependRecentProject (fixtureProject);

    juce::String replyStatus;
    juce::StringArray replyRecents;
    VIT_CHECK (parseRecents (isolatedConfig.buildGetRecentProjectsReply(), replyStatus, replyRecents));
    VIT_CHECK (replyStatus == "ok");
    VIT_CHECK (replyRecents.size() >= 1);
    VIT_CHECK (replyRecents[0] == fixtureProject.getFullPathName());

    const juce::File isolatedConfigFile = isolatedDir.getChildFile ("global_project_config.json");
    VIT_CHECK (isolatedConfigFile.existsAsFile());

    juce::String diskStatus;
    juce::StringArray diskRecents;
    VIT_CHECK (parseRecents (isolatedConfigFile.loadFileAsString(), diskStatus, diskRecents));
    VIT_CHECK (diskStatus.isEmpty()); // on-disk config has no status field
    VIT_CHECK (diskRecents.size() >= 1);
    VIT_CHECK (diskRecents[0] == fixtureProject.getFullPathName());

    // T3 -- zero drift: the real user recents file was neither created nor
    // modified by the isolated run above.
    const juce::MemoryBlock realBytesAfter = fileBytes (realFile);
    VIT_CHECK (realExistedBefore == realFile.existsAsFile());
    if (realExistedBefore)
        VIT_CHECK (realBytesBefore == realBytesAfter); // byte-identical content

    // Restore the environment for any later process-local consumers, then
    // drop the per-run directory.
    setOverrideEnv ({});
    VIT_CHECK (vit::VitGlobalProjectConfig::resolveConfigDirectory() == legacyDir);

    const bool removed = isolatedDir.deleteRecursively();
    if (! removed)
        std::fprintf (stderr, "warning: could not remove temp isolation dir %s\n",
                      isolatedDir.getFullPathName().toRawUTF8());

    return 0;
}
