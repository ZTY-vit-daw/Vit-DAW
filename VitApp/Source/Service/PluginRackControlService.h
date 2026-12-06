#pragma once

#include <functional>
#include <memory>

#include <JuceHeader.h>
#include <tracktion_engine/tracktion_engine.h>

#include "PluginListHygiene.h"
#include "PluginLoadState.h"

namespace vit
{

namespace te = tracktion;

class PluginScanCoordinator;

// TIM-KERNEL-DISCLOSE-1 (Item 4): structured per-instance load state for the
// rack-node disclosure (classifyExternalPluginLoadState in PluginLoadState.h
// carries the pure logic; this wraps the live plugin state).
ExternalPluginLoadState externalPluginLoadStateFields (te::ExternalPlugin& plugin);

class PluginRackControlService final
{
public:
    using EditGetter = std::function<te::Edit*()>;
    using SaveProjectAction = std::function<bool()>;
    using CurrentProjectPathGetter = std::function<juce::String()>;

    PluginRackControlService (EditGetter editGetter,
                              SaveProjectAction saveProjectAction,
                              CurrentProjectPathGetter currentProjectPathGetter,
                              te::Engine* engineForStartupHygiene = nullptr);
    ~PluginRackControlService();

    juce::String handleSetPluginParam (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleSetPluginParamAliases (const juce::DynamicObject&, const juce::String&) const;

    // M3-KERNEL-1: automation curve command family. Time (seconds) is the
    // write/read coordinate; get_curve discloses the engine TimeBase as-is.
    juce::String handleAutomationGetCurve (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleAutomationSetPoints (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleAutomationClearRegion (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleControlAddNode (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleControlAddMacro (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleControlAddBinding (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleControlUpdateNode (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleControlSetNodeValue (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleControlUpdateBinding (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleControlRemoveBinding (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleControlRemoveNode (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleControlSetMacroValues (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleConnectorUpsertProfile (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleConnectorRemoveProfile (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleListPlugins (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleSearchPlugins (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleScanPlugins (const juce::DynamicObject&, const juce::String&) const;
    juce::String handlePluginScanStatus (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleCancelPluginScan (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleInstantiatePlugin (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleOpenPluginUI (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleGetPluginParameters (const juce::DynamicObject&, const juce::String&) const;
    // 613-B KERNEL-PLUGIN-STATE-1: external-plugin STATE BLOCK read/write
    // (getStateInformation / setStateInformation), not automatable parameters.
    // get returns the engine `state` property verbatim (JUCE MemoryBlock
    // toBase64Encoding: length-prefixed, NOT RFC 4648); set applies a validated
    // block on the loaded instance and flushes it back like a project save.
    juce::String handleGetPluginState (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleSetPluginState (const juce::DynamicObject&, const juce::String&) const;
    // VST3-PROGRAM-LIST-1: VST3 official preset channel — IUnitInfo program list
    // enumeration + program selection with readback confirmation (fail-honest:
    // no IUnitInfo = honest empty list / honest failure, never fabricated).
    juce::String handleListPluginPrograms (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleSetPluginProgram (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleDeletePlugin (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleMovePlugin (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleRackAddNode (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleRackConnectPins (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleRackRemoveConnection (const juce::DynamicObject&, const juce::String&) const;
    juce::String handleRackSetNodeClipScope (const juce::DynamicObject&, const juce::String&) const;

    // TIM-KERNEL-HYGIENE-1 (Item 5): the startup plugin-list cleanup report,
    // kept so get_project_state can disclose it (read-only; zero-removal runs
    // still count as ran).
    const PluginListHygieneReport& getLastPluginListHygieneReport() const;
    bool hasPluginListHygieneReport() const;

private:
    static juce::String makeStatusReply (const juce::String& status, const juce::String& message);
    static juce::String makeErrorReply (const juce::String& message);

    // M3-KERNEL-1: shared plumbing for the automation.* command family.
    struct AutomationCurveTarget
    {
        juce::String error;   // non-empty = ready-made error reply, plugin/param unset
        te::Plugin* plugin = nullptr;
        te::AutomatableParameter::Ptr param;
    };

    struct AutomationValidatedPoint
    {
        double t = 0.0;
        float v = 0.0f;
        float c = 0.0f;
    };

    static bool isFiniteNumericVar (const juce::var& value);
    static juce::String automationTimeBaseToString (te::AutomationCurve::TimeBase timeBase);
    // Returns an empty string on success; otherwise a plain error message.
    static juce::String parseAutomationRegionSeconds (const juce::DynamicObject& object,
                                                      bool regionRequired,
                                                      bool& hasRegionOut,
                                                      double& startOut,
                                                      double& endOut);
    AutomationCurveTarget resolveAutomationCurveTarget (const juce::DynamicObject& object, te::Edit& edit) const;

    EditGetter getEdit;
    SaveProjectAction saveProject;
    CurrentProjectPathGetter getCurrentProjectPath;
    std::unique_ptr<PluginScanCoordinator> pluginScanCoordinator;
    PluginListHygieneReport lastPluginListHygieneReport;
    bool pluginListHygieneRan = false;
};

} // namespace vit
