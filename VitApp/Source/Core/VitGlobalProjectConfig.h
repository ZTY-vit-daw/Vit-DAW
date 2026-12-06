#pragma once

#include <JuceHeader.h>

namespace vit
{

/** Persists cross-session data (recent .vit paths) under the OS user application data folder. */
class VitGlobalProjectConfig final
{
public:
    VitGlobalProjectConfig();

    [[nodiscard]] juce::String buildGetRecentProjectsReply() const;
    void prependRecentProject (const juce::File& projectFile);

    /** REC-ISOLATION-CONFIGDIR-1: resolves the user-config directory that
        holds global_project_config.json (recents). When a device launcher
        injects VIT_DAW_USER_CONFIG_DIR the per-run directory is returned so
        device runs never touch the shared user recents; when the env var is
        unset or blank the shared userApplicationDataDirectory/Vit-DAW folder
        is returned -- byte-for-byte the legacy fail-open behaviour. Static so
        device tests can pin both states; production callers keep going
        through getConfigFile(). */
    [[nodiscard]] static juce::File resolveConfigDirectory();

private:
    static constexpr int maxRecentEntries = 10;

    [[nodiscard]] juce::File getConfigFile() const;
    [[nodiscard]] juce::StringArray loadRecentPathsFromDisk() const;
    bool writeRecentPathsToDisk (const juce::StringArray& paths) const;
    static void normaliseAndDedupe (juce::StringArray& paths, const juce::String& insertFirst);

    juce::File configFile;
};

} // namespace vit
