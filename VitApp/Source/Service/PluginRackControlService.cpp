#include "PluginRackControlService.h"

#include "PluginListHygiene.h"
#include "TiledSpectrogramBaker.h"
#include "VitPluginParamPersist.h"
#include "Vst3ProgramList.h"

#include "../Core/VitAIGCJobRuntime.h"
#include "../Core/VitClipRouteRegistry.h"
#include "../Core/VitConnectorPluginSpec.h"
#include "../Core/VitDagChecker.h"
#include "../Core/VitGraphTrace.h"
#include "../Core/VitGraphValidator.h"
#include "../Core/VitMacroNode.h"
#include "../Core/VitParallelMergePlanner.h"
#include "../Core/VitNodeRegistry.h"
#include "../Core/VitPaths.h"
#include "../Core/VitControlShell.h"
#include "../Core/VitMediaPoolManager.h"
#include "../Core/VitParamBinding.h"
#include "../Core/VitParamLinkGraph.h"
#include "../Core/VitGraphSwapCoordinator.h"
#include "../Core/VitPluginGrabber.h"
#include "../Core/VitKernelUtils.h"
#include "../Core/VitParamSurface.h"
#include "../Core/VitPluginTemplateRegistry.h"
#include "../Core/VitProjectHealthCheck.h"
#include "../Core/VitTakeHistoryStack.h"
#include "../Core/VitZoneBufferAdapter.h"

#include <cctype>
#include <cmath>
#include <cstdlib>
#include <limits>
#include <optional>
#include <unordered_map>
#include <unordered_set>
#include <utility>
#include <vector>

namespace vit
{
namespace
{

juce::String pluginItemIdString (const te::Plugin& plugin);
juce::String parseZoneIdOrDefault (const juce::DynamicObject& object, te::Plugin* plugin = nullptr);
juce::String parseClipScopeOrDefault (const juce::DynamicObject& object);
juce::Result validateRequestedZoneId (const juce::DynamicObject& object);
juce::Result validateRequestedClipScope (te::Track& track, const juce::DynamicObject& object);
te::RackInstance* findRackInstanceOnTrack (te::Track& track, const juce::String& rackItemId = {});
te::RackInstance* findUsableRackInstanceOnTrack (te::Track& track, const juce::String& rackItemId = {});
int fallbackRackInsertionIndex (te::Track& track);
te::RackInstance* ensureRackInstanceOnTrack (te::Track& track);

juce::Array<juce::var> stringArrayToVarArray (const juce::StringArray& values)
{
    juce::Array<juce::var> out;
    for (const auto& value : values)
        out.add (value);
    return out;
}

juce::ValueTree findRackPluginInstanceState (te::RackType& rackType, te::EditItemID pluginItemId);
juce::Result resolveExternalPluginDescription (te::Edit& edit,
                                               const juce::String& pluginPath,
                                               const juce::String& pluginIdentifier,
                                               juce::PluginDescription& outDesc);
te::Plugin* findPluginInEdit (te::Edit& edit, const juce::String& pluginIdStr);
juce::String describeExternalPluginLoadState (te::Edit& edit, te::ExternalPlugin& plugin);
bool ensureExternalPluginInstanceReady (te::Edit& edit,
                                        te::ExternalPlugin& plugin,
                                        const juce::String& context,
                                        int timeoutMs);
juce::String inferPluginFormatNameFromPath (const juce::String& pluginPath);
juce::var pluginDescriptionToJson (const juce::PluginDescription& desc);
bool pluginDescriptionMatchesQuery (const juce::PluginDescription& desc, const juce::String& query);
void normaliseAndRegisterExternalPluginDescription (te::Edit& edit,
                                                    juce::PluginDescription& desc,
                                                    const juce::String& fallbackPath,
                                                    const juce::String& context);
juce::var createControlGraphState (te::Edit& edit);
void appendGraphRevisionProperties (juce::DynamicObject& object, te::Edit& edit);
void appendGraphRevisionProperties (juce::DynamicObject& object, const VitGraphRevisionSnapshot& snapshot);
juce::File getEffectiveProjectFile (const PluginRackControlService::CurrentProjectPathGetter& getter);
/** When RackType::addPlugin skips auto-connect (non-empty rack), chain new plugin after the unique tail feeding rack outputs. */
bool vitTryChainNewRackPluginSerial (te::RackType& rackType, te::Plugin& newPlugin);

constexpr int kPluginRackInsertReadyTimeoutMs = 0;
constexpr int kPluginOpenUiReadyTimeoutMs = 0;
constexpr auto kVitParamAliasesProperty = "vit_param_aliases";

/** Empty string or "RACK_INPUT" selects te::RackType bus input (invalid source EditItemID). */
bool isRackBusInputSourceToken (const juce::String& trimmedSourceId)
{
    if (trimmedSourceId.isEmpty())
        return true;

    return trimmedSourceId.equalsIgnoreCase ("RACK_INPUT");
}

/** Empty string or "RACK_OUTPUT" selects te::RackType bus output (invalid dest EditItemID). */
bool isRackBusOutputDestToken (const juce::String& trimmedDestId)
{
    if (trimmedDestId.isEmpty())
        return true;

    return trimmedDestId.equalsIgnoreCase ("RACK_OUTPUT");
}

juce::String rackEndpointLabel (te::EditItemID id, bool isSource)
{
	return id.isValid() ? id.toString()
	                    : juce::String (isSource ? "RACK_INPUT" : "RACK_OUTPUT");
}

juce::String describeRackConnections (te::RackType& rackType)
{
	juce::StringArray parts;

	for (auto* connection : rackType.getConnections())
	{
		if (connection == nullptr)
			continue;

		parts.add (rackEndpointLabel (connection->sourceID.get(), true)
		           + ":" + juce::String (connection->sourcePin.get())
		           + "->"
		           + rackEndpointLabel (connection->destID.get(), false)
		           + ":" + juce::String (connection->destPin.get()));
	}

	return "[" + parts.joinIntoString (", ") + "]";
}

void logRackConnections (const juce::String& label, te::RackType& rackType)
{
	juce::Logger::writeToLog ("PluginRackControlService: " + label
	                          + " connections=" + describeRackConnections (rackType));
}

bool rackConnectionExists (te::RackType& rackType,
                           te::EditItemID sourceId,
                           int sourcePin,
                           te::EditItemID destId,
                           int destPin)
{
	for (auto* connection : rackType.getConnections())
	{
		if (connection == nullptr)
			continue;

		if (connection->sourceID.get() == sourceId
		    && connection->destID.get() == destId
		    && connection->sourcePin.get() == sourcePin
		    && connection->destPin.get() == destPin)
			return true;
	}

	return false;
}

int addLogicalStereoAudioConnections (te::RackType& rackType,
                                      te::EditItemID sourceId,
                                      te::EditItemID destId)
{
	int accepted = 0;

	if (rackConnectionExists (rackType, sourceId, 0, destId, 0))
		return 1;

	if (rackType.isConnectionLegal (sourceId, 0, destId, 0)
	    && rackType.addConnection (sourceId, 0, destId, 0))
		return 1;

	for (int pin = 1; pin <= 2; ++pin)
	{
		if (rackConnectionExists (rackType, sourceId, pin, destId, pin))
		{
			++accepted;
			continue;
		}

		if (rackType.isConnectionLegal (sourceId, pin, destId, pin)
		    && rackType.addConnection (sourceId, pin, destId, pin))
			++accepted;
	}

	return accepted;
}

int removeLogicalAudioConnections (te::RackType& rackType,
                                   te::EditItemID sourceId,
                                   te::EditItemID destId)
{
	struct PinPair
	{
		int sourcePin = 0;
		int destPin = 0;
	};

	std::vector<PinPair> toRemove;

	for (auto* connection : rackType.getConnections())
	{
		if (connection == nullptr)
			continue;

		if (connection->sourceID.get() == sourceId
		    && connection->destID.get() == destId
		    && connection->sourcePin.get() >= 0
		    && connection->destPin.get() >= 0)
		{
			toRemove.push_back ({ connection->sourcePin.get(), connection->destPin.get() });
		}
	}

	int removed = 0;

	for (const auto& pins : toRemove)
		if (rackType.removeConnection (sourceId, pins.sourcePin, destId, pins.destPin))
			++removed;

	return removed;
}

std::unordered_set<std::string> collectAudioReachableRackNodeIds (te::RackType& rackType)
{
	std::unordered_map<std::string, std::vector<te::EditItemID>> adjacency;
	std::vector<te::EditItemID> queue;
	std::unordered_set<std::string> reachable;

	for (auto* connection : rackType.getConnections())
	{
		if (connection == nullptr)
			continue;

		const auto sourceId = connection->sourceID.get();
		const auto destId = connection->destID.get();

		if (connection->sourcePin.get() < 0 || connection->destPin.get() < 0)
			continue;

		if (! destId.isValid())
			continue;

		if (! sourceId.isValid())
		{
			const auto key = destId.toString().toStdString();

			if (reachable.insert (key).second)
				queue.push_back (destId);

			continue;
		}

		adjacency[sourceId.toString().toStdString()].push_back (destId);
	}

	for (size_t i = 0; i < queue.size(); ++i)
	{
		const auto sourceId = queue[i];
		const auto found = adjacency.find (sourceId.toString().toStdString());

		if (found == adjacency.end())
			continue;

		for (const auto& destId : found->second)
		{
			const auto key = destId.toString().toStdString();

			if (reachable.insert (key).second)
				queue.push_back (destId);
		}
	}

	return reachable;
}

std::unordered_map<std::string, juce::String> readPluginParamAliases (const te::Plugin& plugin)
{
    std::unordered_map<std::string, juce::String> aliases;
    const auto raw = plugin.state.getProperty (kVitParamAliasesProperty).toString().trim();

    if (raw.isEmpty())
        return aliases;

    const auto parsed = juce::JSON::parse (raw);
    auto* object = parsed.getDynamicObject();
    if (object == nullptr)
        return aliases;

    const auto& properties = object->getProperties();

    for (int i = 0; i < properties.size(); ++i)
    {
        const auto key = properties.getName (i).toString().trim();
        const auto value = properties.getValueAt (i).toString().trim();

        if (key.isNotEmpty() && value.isNotEmpty())
            aliases[key.toStdString()] = value;
    }

    return aliases;
}

juce::var createAliasMapVar (const std::unordered_map<std::string, juce::String>& aliases)
{
    auto object = std::make_unique<juce::DynamicObject>();

    for (const auto& [key, value] : aliases)
        object->setProperty (juce::Identifier (key), value);

    return juce::var (object.release());
}

juce::String serialisePluginParamAliases (const std::unordered_map<std::string, juce::String>& aliases)
{
    if (aliases.empty())
        return {};

    return juce::JSON::toString (createAliasMapVar (aliases));
}

std::unordered_map<std::string, juce::String> extractPluginParamAliasUpdates (const juce::DynamicObject& object)
{
    std::unordered_map<std::string, juce::String> updates;

    auto readAliasObject = [&updates] (const juce::var& value)
    {
        auto* aliasObject = value.getDynamicObject();
        if (aliasObject == nullptr)
            return;

        const auto& properties = aliasObject->getProperties();

        for (int i = 0; i < properties.size(); ++i)
        {
            const auto key = properties.getName (i).toString().trim();
            if (key.isEmpty())
                continue;

            updates[key.toStdString()] = properties.getValueAt (i).toString().trim();
        }
    };

    readAliasObject (object.getProperty ("aliases"));
    readAliasObject (object.getProperty ("param_aliases"));

    const auto singleParamId = object.getProperty ("param_id").toString().trim();
    if (singleParamId.isNotEmpty())
        updates[singleParamId.toStdString()] = object.getProperty ("alias").toString().trim();

    return updates;
}

void applyAliasesToParameterDescriptors (juce::Array<juce::var>& parameterDescriptors,
                                         const std::unordered_map<std::string, juce::String>& aliases)
{
    for (auto& parameter : parameterDescriptors)
    {
        auto* object = parameter.getDynamicObject();
        if (object == nullptr)
            continue;

        const auto rawParamId = object->getProperty ("raw_param_id").toString();
        const auto normalizedRole = object->getProperty ("normalized_role").toString();
        const auto rawParamName = object->getProperty ("raw_param_name").toString();

        auto alias = rawParamName;
        auto aliasSource = juce::String ("raw_param_name");

        if (const auto rawAliasIt = aliases.find (rawParamId.toStdString()); rawAliasIt != aliases.end() && rawAliasIt->second.isNotEmpty())
        {
            alias = rawAliasIt->second;
            aliasSource = "param_id";
        }
        else if (const auto roleAliasIt = aliases.find (normalizedRole.toStdString()); roleAliasIt != aliases.end() && roleAliasIt->second.isNotEmpty())
        {
            alias = roleAliasIt->second;
            aliasSource = "normalized_role";
        }

        object->setProperty ("alias", alias);
        object->setProperty ("alias_source", aliasSource);
    }
}

te::AutomatableParameter::Ptr resolvePluginParameterByID (te::Plugin& plugin, const juce::String& paramIdRaw)
{
    te::AutomatableParameter::Ptr param = plugin.getAutomatableParameterByID (paramIdRaw);

    if (param == nullptr && paramIdRaw.equalsIgnoreCase ("volume"))
        param = plugin.getAutomatableParameterByID ("master volume");

    if (param == nullptr && paramIdRaw.equalsIgnoreCase ("pan"))
        param = plugin.getAutomatableParameterByID ("master pan");

    return param;
}

void flushPluginOrOwnerState (te::Plugin& plugin)
{
    if (auto* owner = plugin.getOwnerTrack())
        owner->flushStateToValueTree();
    else
        plugin.flushPluginStateToValueTree();
}

double mapControlValueThroughBinding (double sourceValue,
                                      const juce::ValueTree& sourceNodeState,
                                      const juce::ValueTree& bindingState)
{
    const auto sourceMin = static_cast<double> (sourceNodeState.getProperty ("min"));
    const auto sourceMax = static_cast<double> (sourceNodeState.getProperty ("max"));
    const auto bindingMin = static_cast<double> (bindingState.getProperty ("range_min"));
    const auto bindingMax = static_cast<double> (bindingState.getProperty ("range_max"));
    const auto curve = bindingState.getProperty ("curve").toString().trim().toLowerCase();

    double normalized = 0.0;
    if (sourceMax > sourceMin)
        normalized = juce::jlimit (0.0, 1.0, (sourceValue - sourceMin) / (sourceMax - sourceMin));

    if (curve == "invert")
        normalized = 1.0 - normalized;
    else if (curve == "ease_in")
        normalized = normalized * normalized;
    else if (curve == "ease_out")
        normalized = std::sqrt (normalized);

    return bindingMin + (bindingMax - bindingMin) * normalized;
}

void appendBindingApplyRecord (juce::Array<juce::var>& appliedBindings,
                               const juce::String& bindingId,
                               const juce::String& targetKind,
                               const juce::String& targetPluginId,
                               const juce::String& targetParamId,
                               const juce::String& targetNodeId,
                               const juce::String& targetInput,
                               double appliedValue)
{
    auto row = std::make_unique<juce::DynamicObject>();
    row->setProperty ("binding_id", bindingId);
    row->setProperty ("target_kind", targetKind);
    row->setProperty ("target_plugin_id", targetPluginId);
    row->setProperty ("target_param_id", targetParamId);
    row->setProperty ("target_node_id", targetNodeId);
    row->setProperty ("target_input", targetInput);
    row->setProperty ("applied_value", appliedValue);
    appliedBindings.add (juce::var (row.release()));
}

void applyControlBindingsFromOutput (te::Edit& edit,
                                     const juce::String& sourceNodeId,
                                     const juce::String& sourceOutput,
                                     juce::UndoManager* undoManager,
                                     juce::Array<juce::var>& appliedBindings,
                                     std::unordered_set<std::string>& visitedOutputs)
{
    const auto visitKey = (sourceNodeId + "::" + (sourceOutput.trim().isNotEmpty() ? sourceOutput.trim() : "value")).toStdString();
    if (visitedOutputs.contains (visitKey))
        return;

    visitedOutputs.insert (visitKey);

    auto sourceNodeState = VitParamLinkGraph::findControlNode (edit, sourceNodeId);
    if (! sourceNodeState.isValid())
        return;

    const auto normalizedSourceOutput = sourceOutput.trim().isNotEmpty() ? sourceOutput.trim() : "value";
    const auto sourceValue = VitParamLinkGraph::getNodeOutputValue (sourceNodeState, normalizedSourceOutput);
    const auto bindings = VitParamLinkGraph::getBindingsForSource (edit, sourceNodeId, normalizedSourceOutput);

    for (const auto& bindingState : bindings)
    {
        if (! static_cast<bool> (bindingState.getProperty ("enabled")))
            continue;

        const auto targetKind = bindingState.getProperty ("target_kind").toString();
        const auto bindingId = bindingState.getProperty ("binding_id").toString();
        const auto appliedValue = mapControlValueThroughBinding (sourceValue, sourceNodeState, bindingState);

        if (targetKind == "plugin_param")
        {
            const auto targetPluginId = bindingState.getProperty ("target_plugin_id").toString();
            const auto targetParamId = bindingState.getProperty ("target_param_id").toString();
            auto* targetPlugin = findPluginInEdit (edit, targetPluginId);
            if (targetPlugin == nullptr)
                continue;

            auto targetParam = resolvePluginParameterByID (*targetPlugin, targetParamId);
            if (targetParam == nullptr)
                continue;

            const auto vr = targetParam->getValueRange();
            const auto clampedValue = juce::jlimit (static_cast<double> (vr.getStart()),
                                                    static_cast<double> (vr.getEnd()),
                                                    appliedValue);
            targetParam->setParameter (static_cast<float> (clampedValue), juce::sendNotification);
            flushPluginOrOwnerState (*targetPlugin);
            appendBindingApplyRecord (appliedBindings,
                                      bindingId,
                                      targetKind,
                                      targetPluginId,
                                      targetParamId,
                                      {},
                                      {},
                                      clampedValue);
        }
        else if (targetKind == "control_port")
        {
            const auto targetNodeId = bindingState.getProperty ("target_node_id").toString();
            const auto targetInput = bindingState.getProperty ("target_input").toString();
            auto targetNodeState = VitParamLinkGraph::findControlNode (edit, targetNodeId);
            if (! targetNodeState.isValid())
                continue;

            VitParamLinkGraph::setNodeOutputValue (targetNodeState, targetInput, appliedValue, undoManager);
            appendBindingApplyRecord (appliedBindings,
                                      bindingId,
                                      targetKind,
                                      {},
                                      {},
                                      targetNodeId,
                                      targetInput,
                                      appliedValue);
            applyControlBindingsFromOutput (edit,
                                            targetNodeId,
                                            targetInput,
                                            undoManager,
                                            appliedBindings,
                                            visitedOutputs);
        }
    }
}

juce::var createResolvedPluginParamInfo (te::Plugin& plugin, const juce::String& paramIdRaw)
{
    auto targetParam = resolvePluginParameterByID (plugin, paramIdRaw);
    auto object = std::make_unique<juce::DynamicObject>();
    object->setProperty ("plugin_id", pluginItemIdString (plugin));
    object->setProperty ("plugin_name", plugin.getName());
    object->setProperty ("plugin_type", plugin.getPluginType());
    object->setProperty ("template_role", plugin.state.getProperty ("vit_template_role").toString());
    object->setProperty ("param_id", paramIdRaw);

    if (targetParam != nullptr)
    {
        object->setProperty ("resolved", true);
        object->setProperty ("param_name", targetParam->getParameterName());
        object->setProperty ("current_value", targetParam->getCurrentValue());
        const auto range = targetParam->getValueRange();
        object->setProperty ("min", range.getStart());
        object->setProperty ("max", range.getEnd());
    }
    else
    {
        object->setProperty ("resolved", false);
        object->setProperty ("param_name", {});
    }

    return juce::var (object.release());
}

juce::var createResolvedBindingTargetInfo (te::Edit& edit, const juce::ValueTree& bindingState)
{
    const auto targetKind = bindingState.getProperty ("target_kind").toString();
    auto object = std::make_unique<juce::DynamicObject>();
    object->setProperty ("target_kind", targetKind);

    if (targetKind == "plugin_param")
    {
        const auto targetPluginId = bindingState.getProperty ("target_plugin_id").toString();
        const auto targetParamId = bindingState.getProperty ("target_param_id").toString();
        if (auto* targetPlugin = findPluginInEdit (edit, targetPluginId))
            return createResolvedPluginParamInfo (*targetPlugin, targetParamId);

        object->setProperty ("resolved", false);
        object->setProperty ("plugin_id", targetPluginId);
        object->setProperty ("param_id", targetParamId);
    }
    else if (targetKind == "control_port")
    {
        const auto targetNodeId = bindingState.getProperty ("target_node_id").toString();
        const auto targetInput = bindingState.getProperty ("target_input").toString();
        auto targetNodeState = VitParamLinkGraph::findControlNode (edit, targetNodeId);
        object->setProperty ("resolved", targetNodeState.isValid());
        object->setProperty ("target_node_id", targetNodeId);
        object->setProperty ("target_input", targetInput);

        if (targetNodeState.isValid())
        {
            object->setProperty ("target_node_name", targetNodeState.getProperty ("name").toString());
            object->setProperty ("target_node_kind", targetNodeState.getProperty ("kind").toString());
        }
    }
    else
    {
        object->setProperty ("resolved", false);
    }

    return juce::var (object.release());
}

juce::var createBindingSnapshot (te::Edit& edit, const juce::ValueTree& bindingState)
{
    auto base = VitParamBinding::createSnapshot (bindingState);
    if (auto* object = base.getDynamicObject())
    {
        const auto resolvedInfo = createResolvedBindingTargetInfo (edit, bindingState);
        object->setProperty ("resolved_target_info", resolvedInfo);

        if (bindingState.getProperty ("target_kind").toString() == "plugin_param")
            object->setProperty ("resolved_param_info", resolvedInfo);
    }
    return base;
}

juce::Array<juce::var> createControlBindingsSnapshot (te::Edit& edit)
{
    juce::Array<juce::var> bindings;
    for (const auto& bindingState : VitParamLinkGraph::getAllBindings (edit))
        bindings.add (createBindingSnapshot (edit, bindingState));
    return bindings;
}

void appendBindingTargetPropertiesToParameterDescriptors (juce::Array<juce::var>& parameterDescriptors,
                                                          te::Plugin& plugin)
{
    const auto pluginId = pluginItemIdString (plugin);
    const auto templateRole = plugin.state.getProperty ("vit_template_role").toString();

    for (const auto& parameter : parameterDescriptors)
    {
        auto* object = parameter.getDynamicObject();
        if (object == nullptr)
            continue;

        auto target = std::make_unique<juce::DynamicObject>();
        target->setProperty ("target_kind", "plugin_param");
        target->setProperty ("plugin_id", pluginId);
        target->setProperty ("plugin_name", plugin.getName());
        target->setProperty ("plugin_type", plugin.getPluginType());
        target->setProperty ("template_role", templateRole);
        target->setProperty ("param_id", object->getProperty ("raw_param_id"));
        target->setProperty ("param_name", object->getProperty ("raw_param_name"));
        target->setProperty ("normalized_role", object->getProperty ("normalized_role"));
        target->setProperty ("alias", object->getProperty ("alias"));
        object->setProperty ("binding_target", juce::var (target.release()));
    }
}

void appendEnvelopePointCountsToParameterDescriptors (juce::Array<juce::var>& parameterDescriptors,
                                                      te::Plugin& plugin)
{
    for (const auto& parameter : parameterDescriptors)
    {
        auto* object = parameter.getDynamicObject();
        if (object == nullptr)
            continue;

        auto pointCount = 0;
        if (auto param = resolvePluginParameterByID (plugin, object->getProperty ("raw_param_id").toString()))
            pointCount = param->getCurve().getNumPoints();

        object->setProperty ("envelope_point_count", pointCount);
    }
}

juce::var buildTrackLevelParameterDisplayProbe (te::AutomatableParameter& parameter)
{
    // Same read-only value_to_string sampling as the external-plugin display
    // probe in VitPluginGrabber; kept local because that helper is private to
    // the grabber translation unit. Volume/pan are continuous parameters, so
    // no discrete-label branch is needed here.
    juce::Array<juce::var> samples;
    juce::Array<juce::var> capabilities;
    juce::Array<juce::var> issues;

    auto probe = std::make_unique<juce::DynamicObject>();
    probe->setProperty ("mode", "read_only_value_to_string");
    probe->setProperty ("current_text", parameter.getCurrentValueAsString());
    probe->setProperty ("label", parameter.getLabel());

    for (const auto normalisedValue : { 0.0f, 0.25f, 0.5f, 0.75f, 1.0f })
    {
        const auto clippedNormalised = juce::jlimit (0.0f, 1.0f, normalisedValue);
        const auto mappedValue = parameter.valueRange.convertFrom0to1 (clippedNormalised);

        auto sample = std::make_unique<juce::DynamicObject>();
        sample->setProperty ("normalized_value", clippedNormalised);
        sample->setProperty ("value", mappedValue);
        sample->setProperty ("text", parameter.valueToString (mappedValue));
        samples.add (juce::var (sample.release()));
    }

    capabilities.add ("current_value_text");
    capabilities.add ("value_to_string_samples");

    if (parameter.getLabel().isNotEmpty())
        capabilities.add ("unit_label");
    else
        issues.add ("empty_label");

    if (parameter.getCurrentValueAsString().isEmpty())
        issues.add ("empty_current_text");

    probe->setProperty ("samples", juce::var (samples));
    probe->setProperty ("capabilities", juce::var (capabilities));
    probe->setProperty ("issues", juce::var (issues));
    return juce::var (probe.release());
}

juce::Array<juce::var> buildTrackLevelParameterDescriptors (te::Plugin& plugin, const juce::String& templateRole)
{
    // Track-level built-in descriptor face (M3-TRACK-PARAM-DESCRIPTOR-1).
    // Row shape mirrors VitPluginGrabber::buildParameterDescriptors field for
    // field; membership mirrors the resolve-addressable face probed by
    // M3-ENVELOPE-TRACK-SOURCE-1 — exactly volume and pan resolve on the
    // Volume & Pan plugin, so nothing else may be listed.
    juce::Array<juce::var> parameters;

    for (const auto& canonicalId : { juce::String ("volume"), juce::String ("pan") })
    {
        auto param = resolvePluginParameterByID (plugin, canonicalId);
        if (param == nullptr)
            continue;

        const auto rawParamId = param->paramID;
        const auto rawName = param->paramName.isNotEmpty() ? param->paramName : rawParamId;
        const auto normalizedRole = VitPluginTemplateRegistry::inferNormalizedRole (rawName, templateRole);
        const auto displayGroup = VitPluginTemplateRegistry::inferDisplayGroup (normalizedRole, templateRole);
        const auto controlRelevance = VitPluginTemplateRegistry::inferControlRelevance (rawName, normalizedRole);
        const auto valueRange = param->getValueRange();

        auto row = std::make_unique<juce::DynamicObject>();
        row->setProperty ("id", rawParamId);
        row->setProperty ("param_id", rawParamId);
        row->setProperty ("raw_param_id", rawParamId);
        row->setProperty ("raw_param_name", rawName);
        row->setProperty ("name", rawName);
        row->setProperty ("value", param->getCurrentValue());
        row->setProperty ("normalized_value", param->getCurrentNormalisedValue());
        row->setProperty ("value_text", param->getCurrentValueAsString());
        row->setProperty ("min", valueRange.getStart());
        row->setProperty ("max", valueRange.getEnd());
        row->setProperty ("is_discrete", param->isDiscrete());
        row->setProperty ("num_steps", param->isDiscrete() ? param->getNumberOfStates() : 0);
        row->setProperty ("is_boolean", param->isBoolean());
        row->setProperty ("normalized_role", normalizedRole);
        row->setProperty ("display_group", displayGroup);
        row->setProperty ("host_controllable", true);
        row->setProperty ("control_relevance", controlRelevance);
        row->setProperty ("control_priority", VitPluginTemplateRegistry::controlPriorityForRelevance (controlRelevance));
        row->setProperty ("alias", rawName);
        row->setProperty ("supports_automation", true);
        row->setProperty ("source", "builtin_plugin_parameter");
        row->setProperty ("display_probe", buildTrackLevelParameterDisplayProbe (*param));
        parameters.add (juce::var (row.release()));
    }

    return parameters;
}


te::AudioTrack* findAudioTrackByIndex (te::Edit& edit, int trackIndex)
{
    if (trackIndex <= 0)
        return nullptr;

    int currentIndex = 0;

    for (auto* track : te::getAllTracks (edit))
    {
        auto* audioTrack = dynamic_cast<te::AudioTrack*> (track);

        if (audioTrack == nullptr)
            continue;

        ++currentIndex;

        if (currentIndex == trackIndex)
            return audioTrack;
    }

    return nullptr;
}

te::Track* findTrackByID (te::Edit& edit, const juce::String& trackID)
{
    for (auto* track : te::getAllTracks (edit))
        if (track != nullptr && track->itemID.toString() == trackID)
            return track;

    return nullptr;
}

bool readNumericVarLoose (const juce::var& value, double& out)
{
    if (value.isDouble() || value.isInt() || value.isInt64())
    {
        out = static_cast<double> (value);
        return true;
    }

    if (value.isString())
    {
        const auto text = value.toString().trim();
        if (text.isEmpty())
            return false;

        const auto* raw = text.toRawUTF8();
        char* end = nullptr;
        const auto parsed = std::strtod (raw, &end);
        if (end != raw && std::isfinite (parsed))
        {
            out = parsed;
            return true;
        }
    }

    return false;
}

bool readNumericProperty (const juce::DynamicObject& object, const juce::StringArray& keys, double& out)
{
    for (const auto& k : keys)
    {
        const auto v = object.getProperty (k);

        if (readNumericVarLoose (v, out))
            return true;
    }

    return false;
}

bool readNumericPropertyWithKey (const juce::DynamicObject& object,
                                 const juce::StringArray& keys,
                                 double& out,
                                 juce::String& matchedKey)
{
    for (const auto& k : keys)
    {
        const auto v = object.getProperty (k);

        if (readNumericVarLoose (v, out))
        {
            matchedKey = k;
            return true;
        }
    }

    return false;
}

juce::StringArray stringArrayFromVarArray (const juce::var& value)
{
    juce::StringArray out;
    if (auto* array = value.getArray())
        for (const auto& item : *array)
            if (const auto text = item.toString().trim(); text.isNotEmpty())
                out.addIfNotAlreadyThere (text);

    return out;
}

juce::String normalisedResolverToken (juce::String text)
{
    text = text.trim().toLowerCase();
    return text.retainCharacters ("abcdefghijklmnopqrstuvwxyz0123456789");
}

juce::String firstNonEmptyProperty (const juce::DynamicObject& object, std::initializer_list<const char*> keys)
{
    for (const auto* key : keys)
    {
        const auto value = object.getProperty (key).toString().trim();
        if (value.isNotEmpty())
            return value;
    }

    return {};
}

juce::String parameterSurfaceSignature (const juce::Array<juce::var>& parameters)
{
    juce::StringArray ids;
    for (const auto& parameter : parameters)
        if (auto* object = parameter.getDynamicObject())
            if (const auto id = object->getProperty ("id").toString().trim(); id.isNotEmpty())
                ids.add (id);

    ids.sort (true);
    constexpr unsigned long long offset = 14695981039346656037ull;
    constexpr unsigned long long prime = 1099511628211ull;
    auto hash = offset;
    const auto joined = ids.joinIntoString ("|");
    for (const auto* byte = reinterpret_cast<const unsigned char*> (joined.toRawUTF8()); *byte != 0; ++byte)
    {
        hash ^= static_cast<unsigned long long> (*byte);
        hash *= prime;
    }
    return "probe_" + juce::String::toHexString (static_cast<juce::int64> (hash));
}

juce::String pluginItemIdString (const te::Plugin& plugin)
{
    const auto id = plugin.itemID.toString().trim();
    jassert (id.isNotEmpty());
    return id;
}

juce::String parseZoneIdOrDefault (const juce::DynamicObject& object, te::Plugin* plugin)
{
    auto zone = VitGraphValidator::normaliseZoneId (object.getProperty ("zone_id").toString());

    if (VitGraphValidator::isZoneIdAllowedForNodeCreation (zone))
        return zone;

    if (plugin != nullptr && plugin->isSynth())
        return "Z2";

    return "Z3";
}

juce::String parseClipScopeOrDefault (const juce::DynamicObject& object)
{
    return VitClipRouteRegistry::normaliseClipScope (object.getProperty ("clip_scope").toString());
}

juce::Result validateRequestedZoneId (const juce::DynamicObject& object)
{
    const auto zoneId = VitGraphValidator::normaliseZoneId (object.getProperty ("zone_id").toString());

    if (zoneId.isEmpty())
        return juce::Result::ok();

    if (zoneId == "TOP")
        return juce::Result::fail ("Top is mapping-only and cannot host rack nodes");

    if (! VitGraphValidator::isZoneIdAllowedForNodeCreation (zoneId))
        return juce::Result::fail ("zone_id must be one of Z1, Z2, or Z3");

    return juce::Result::ok();
}

juce::Result validateRequestedClipScope (te::Track& track, const juce::DynamicObject& object)
{
    const auto clipScope = VitClipRouteRegistry::normaliseClipScope (object.getProperty ("clip_scope").toString());

    if (clipScope == "debug_global")
        return juce::Result::fail ("clip_scope for a node must be track or clip:<clip_id>");

    return VitClipRouteRegistry::validateClipScope (track, clipScope);
}

te::Plugin* findPluginByID (te::Track& track, const juce::String& pluginID)
{
    const auto parsedId = te::EditItemID::fromString (pluginID.trim());

    if (! parsedId.isValid())
        return nullptr;

    for (auto* plugin : track.pluginList.getPlugins())
        if (plugin != nullptr && plugin->itemID == parsedId)
            return plugin;

    return nullptr;
}

/** True if plugin lives on targetTrack's linear pluginList or inside a RackInstance on that track. */
bool pluginBelongsToTrackGraph (te::Track& targetTrack, te::Plugin& plugin)
{
    const auto pid = plugin.itemID;

    for (auto* slot : targetTrack.pluginList.getPlugins())
    {
        if (slot == nullptr)
            continue;

        if (slot == &plugin)
            return true;

        if (auto* rack = dynamic_cast<te::RackInstance*> (slot))
            if (rack->type != nullptr && rack->type->getPluginForID (pid) == &plugin)
                return true;
    }

    return false;
}

bool vitTryChainNewRackPluginSerial (te::RackType& rackType, te::Plugin& newPlugin)
{
    const auto newId = newPlugin.itemID;
    std::unordered_set<std::string> tailSourceKeys;
    juce::Array<te::EditItemID> tailSources;

    for (auto* rc : rackType.getConnections())
    {
        if (rc == nullptr)
            continue;

        if (rc->destID.get().isValid())
            continue;

        const auto srcId = rc->sourceID.get();

        if (! srcId.isValid())
            continue;

        if (srcId == newId)
            continue;

        const auto key = srcId.toString().toStdString();

        if (tailSourceKeys.insert (key).second)
            tailSources.add (srcId);
    }

    if (tailSources.size() != 1)
        return false;

    const auto tailId = tailSources.getFirst();

    struct TailOutPinPair
    {
        int sourcePin = 0;
        int rackOutPin = 0;
    };

    juce::Array<TailOutPinPair> edges;

    for (auto* rc : rackType.getConnections())
    {
        if (rc == nullptr)
            continue;

        if (rc->destID.get().isValid())
            continue;

        if (rc->sourceID.get() != tailId)
            continue;

        edges.add ({ rc->sourcePin.get(), rc->destPin.get() });
    }

    if (edges.isEmpty())
        return false;

    const te::EditItemID rackBus {};

    // Tracktion uses pin 0 for MIDI and pins 1..N for audio. If any tail->rack pin cannot reach the new
    // plugin (e.g. MIDI pin while the new FX has no MIDI input), aborting the whole chain left audio
    // disconnected too; only chain pins that are legal end-to-end.
    juce::Array<TailOutPinPair> legalEdges;

    for (const auto& e : edges)
        if (rackType.isConnectionLegal (tailId, e.sourcePin, newId, e.sourcePin)
            && rackType.isConnectionLegal (newId, e.sourcePin, rackBus, e.rackOutPin))
            legalEdges.add (e);

    if (legalEdges.isEmpty())
    {
        juce::Logger::writeToLog ("PluginRackControlService: rack serial chain no legal pins tail="
                                  + tailId.toString()
                                  + " -> "
                                  + newPlugin.getName()
                                  + " (total tail鈫抮ack pins="
                                  + juce::String (edges.size())
                                  + ")");
        return false;
    }

    if (legalEdges.size() < edges.size())
        juce::Logger::writeToLog ("PluginRackControlService: rack serial chain partial pins tail="
                                  + tailId.toString()
                                  + " -> "
                                  + newPlugin.getName()
                                  + " chaining "
                                  + juce::String (legalEdges.size())
                                  + " of "
                                  + juce::String (edges.size())
                                  + " tail鈫抮ack pins");

    for (const auto& e : legalEdges)
        if (! rackType.removeConnection (tailId, e.sourcePin, rackBus, e.rackOutPin))
            return false;

    for (const auto& e : legalEdges)
    {
        if (! rackType.addConnection (tailId, e.sourcePin, newId, e.sourcePin))
            return false;

        if (! rackType.addConnection (newId, e.sourcePin, rackBus, e.rackOutPin))
            return false;
    }

    return true;
}

te::RackInstance* findRackInstanceOnTrack (te::Track& track, const juce::String& rackItemId)
{
    const auto trimmed = rackItemId.trim();
    te::EditItemID parsedId;

    if (trimmed.isNotEmpty())
        parsedId = te::EditItemID::fromString (trimmed);

    for (auto* plugin : track.pluginList.getPlugins())
        if (auto* rack = dynamic_cast<te::RackInstance*> (plugin))
            if (! parsedId.isValid() || rack->itemID == parsedId)
                return rack;

    return nullptr;
}

te::RackInstance* findUsableRackInstanceOnTrack (te::Track& track, const juce::String& rackItemId)
{
    const auto trimmed = rackItemId.trim();
    te::EditItemID parsedId;

    if (trimmed.isNotEmpty())
        parsedId = te::EditItemID::fromString (trimmed);

    for (auto* plugin : track.pluginList.getPlugins())
        if (auto* rack = dynamic_cast<te::RackInstance*> (plugin))
            if ((! parsedId.isValid() || rack->itemID == parsedId) && rack->type != nullptr)
                return rack;

    return nullptr;
}

int fallbackRackInsertionIndex (te::Track& track)
{
    int index = 0;

    for (auto* plugin : track.pluginList.getPlugins())
    {
        if (plugin == nullptr)
            continue;

        if (dynamic_cast<te::VolumeAndPanPlugin*> (plugin) != nullptr
            || dynamic_cast<te::LevelMeterPlugin*> (plugin) != nullptr)
            return index;

        ++index;
    }

    return -1;
}

te::RackInstance* ensureRackInstanceOnTrack (te::Track& track)
{
    auto& edit = track.pluginList.getEdit();

    auto settleRack = [&]() -> te::RackInstance*
    {
        edit.dispatchPendingUpdatesSynchronously();
        edit.getTransport().ensureContextAllocated (true);
        return findUsableRackInstanceOnTrack (track, {});
    };

    if (auto* existingRack = findUsableRackInstanceOnTrack (track, {}))
        return existingRack;

    for (auto* plugin : track.pluginList.getPlugins())
    {
        auto* rack = dynamic_cast<te::RackInstance*> (plugin);
        if (rack == nullptr || rack->type != nullptr)
            continue;

        rack->removeFromParent();
        juce::Logger::writeToLog ("PluginRackControlService: removed broken rack instance without rack type on track "
                                  + track.itemID.toString());
    }

    if (auto* settledRack = settleRack())
        return settledRack;

    if (auto* audioTrack = dynamic_cast<te::AudioTrack*> (&track))
    {
        if (ensureSingleRackForTrack (*audioTrack))
            if (auto* settledRack = settleRack())
                return settledRack;

        if (auto rackType = edit.getRackList().addNewRack())
        {
            if (audioTrack->pluginList.insertPlugin (te::RackInstance::create (*rackType),
                                                     fallbackRackInsertionIndex (*audioTrack)))
            {
                audioTrack->flushStateToValueTree();
                juce::Logger::writeToLog ("PluginRackControlService: fallback inserted rack instance on track "
                                          + track.itemID.toString() + " rack=" + rackType->itemID.toString());
                return settleRack();
            }

            juce::Logger::writeToLog ("PluginRackControlService: fallback failed to insert rack plugin on track "
                                      + track.itemID.toString());
        }
        else
        {
            juce::Logger::writeToLog ("PluginRackControlService: fallback failed to create rack type for track "
                                      + track.itemID.toString());
        }
    }

    return nullptr;
}

juce::ValueTree findRackPluginInstanceState (te::RackType& rackType, te::EditItemID pluginItemId)
{
    if (! pluginItemId.isValid())
        return {};

    for (auto child : rackType.state)
        if (child.hasType (te::IDs::PLUGININSTANCE))
            if (auto pluginState = child.getChildWithName (te::IDs::PLUGIN); pluginState.isValid())
                if (te::EditItemID::fromID (pluginState) == pluginItemId)
                    return child;

    return {};
}

juce::Result resolveExternalPluginDescription (te::Edit& edit,
                                               const juce::String& pluginPath,
                                               const juce::String& pluginIdentifier,
                                               juce::PluginDescription& outDesc)
{
    auto& pluginManager = edit.engine.getPluginManager();
    auto& knownPluginList = pluginManager.knownPluginList;
    const auto requestedIdentifier = pluginIdentifier.trim();

    if (requestedIdentifier.isNotEmpty())
    {
        for (const auto& desc : knownPluginList.getTypes())
        {
            if (desc.createIdentifierString() != requestedIdentifier)
                continue;

            outDesc = desc;
            // Tracktion refreshes a non-shell description from the instantiated
            // processor.  Waves exposes many members through one WaveShell, so
            // preserve the selected member description across that refresh.
            if (outDesc.fileOrIdentifier.isNotEmpty())
            {
                for (const auto& sibling : knownPluginList.getTypes())
                {
                    if (sibling.createIdentifierString() == requestedIdentifier)
                        continue;

                    if (sibling.fileOrIdentifier.equalsIgnoreCase (outDesc.fileOrIdentifier))
                    {
                        outDesc.hasSharedContainer = true;
                        break;
                    }
                }
            }
            const auto resolvedPath = desc.fileOrIdentifier.isNotEmpty() ? desc.fileOrIdentifier : pluginPath;
            normaliseAndRegisterExternalPluginDescription (edit,
                                                           outDesc,
                                                           resolvedPath,
                                                           "resolveExternalPluginDescription/identifier");
            return juce::Result::ok();
        }

        return juce::Result::fail ("plugin_identifier not found in known plugin list: " + requestedIdentifier);
    }

    if (pluginPath.isEmpty())
        return juce::Result::fail ("plugin_path or plugin_identifier is required");

    juce::File pluginFile (pluginPath);

    if (! pluginFile.exists())
        return juce::Result::fail ("plugin_path does not exist: " + pluginPath);

    const auto targetCanon = pluginFile.getFullPathName();
    juce::Array<juce::PluginDescription> pathMatches;

    for (const auto& desc : knownPluginList.getTypes())
    {
        if (desc.fileOrIdentifier.equalsIgnoreCase (targetCanon))
        {
            pathMatches.add (desc);
            continue;
        }

        juce::File descFile (desc.fileOrIdentifier);

        if (descFile.getFullPathName().equalsIgnoreCase (targetCanon))
            pathMatches.add (desc);
    }

    if (pathMatches.size() > 1)
        return juce::Result::fail ("plugin_path is ambiguous; plugin_identifier is required for shell plugins: " + pluginPath);

    if (pathMatches.size() == 1)
    {
        outDesc = pathMatches.getReference (0);
        normaliseAndRegisterExternalPluginDescription (edit, outDesc, targetCanon, "resolveExternalPluginDescription/cache-path");
        return juce::Result::ok();
    }

    juce::AudioPluginFormat* vst3Format = nullptr;

    for (int i = 0; i < pluginManager.pluginFormatManager.getNumFormats(); ++i)
    {
        auto* f = pluginManager.pluginFormatManager.getFormat (i);

        if (f != nullptr && f->getName() == "VST3")
        {
            vst3Format = f;
            break;
        }
    }

    if (vst3Format == nullptr)
        return juce::Result::fail ("VST3 format not available");

    juce::OwnedArray<juce::PluginDescription> discovered;
    vst3Format->findAllTypesForFile (discovered, pluginFile.getFullPathName());

    if (discovered.isEmpty())
        return juce::Result::fail ("Plugin not in cache and VST3 introspection failed (check path). CLAP is not implemented in rack_add_node yet.");

    if (discovered.size() > 1)
        return juce::Result::fail ("plugin_path resolved to multiple plugins; scan it first and provide plugin_identifier: " + pluginPath);

    if (auto* first = discovered.getFirst())
    {
        outDesc = *first;
        normaliseAndRegisterExternalPluginDescription (edit, outDesc, targetCanon, "resolveExternalPluginDescription/introspection");
        return juce::Result::ok();
    }

    return juce::Result::fail ("Failed to resolve plugin description");
}

juce::String inferPluginFormatNameFromPath (const juce::String& pluginPath)
{
    const auto lower = pluginPath.toLowerCase();

    if (lower.endsWith (".vst3"))
        return "VST3";

    if (lower.endsWith (".vst") || lower.endsWith (".dll"))
        return "VST";

    if (lower.startsWith ("audiounit:"))
        return "AudioUnit";

    return {};
}

juce::var pluginDescriptionToJson (const juce::PluginDescription& desc)
{
    auto entry = std::make_unique<juce::DynamicObject>();
    const auto identifier = desc.createIdentifierString();
    const auto fileOrIdentifier = desc.fileOrIdentifier.isNotEmpty() ? desc.fileOrIdentifier : identifier;

    entry->setProperty ("name", desc.name);
    entry->setProperty ("descriptive_name", desc.descriptiveName);
    entry->setProperty ("manufacturer", desc.manufacturerName);
    entry->setProperty ("format", desc.pluginFormatName);
    entry->setProperty ("category", desc.category);
    entry->setProperty ("identifier", identifier);
    entry->setProperty ("file_or_identifier", fileOrIdentifier);
    entry->setProperty ("plugin_path", fileOrIdentifier);
    entry->setProperty ("path", fileOrIdentifier);
    entry->setProperty ("uid", juce::String (desc.uniqueId));
    entry->setProperty ("deprecated_uid", juce::String (desc.deprecatedUid));
    entry->setProperty ("is_instrument", desc.isInstrument);
    return juce::var (entry.release());
}

bool pluginDescriptionMatchesQuery (const juce::PluginDescription& desc, const juce::String& query)
{
    const auto q = query.trim().toLowerCase();

    if (q.isEmpty())
        return true;

    const auto haystack = (desc.name + " "
                           + desc.descriptiveName + " "
                           + desc.manufacturerName + " "
                           + desc.category + " "
                           + desc.pluginFormatName + " "
                           + desc.fileOrIdentifier + " "
                           + desc.createIdentifierString()).toLowerCase();

    juce::StringArray tokens;
    tokens.addTokens (q, " \t\r\n", "");

    for (const auto& token : tokens)
        if (token.trim().isNotEmpty() && ! haystack.contains (token.trim()))
            return false;

    return true;
}

void normaliseAndRegisterExternalPluginDescription (te::Edit& edit,
                                                    juce::PluginDescription& desc,
                                                    const juce::String& fallbackPath,
                                                    const juce::String& context)
{
    if (desc.fileOrIdentifier.isEmpty())
        desc.fileOrIdentifier = fallbackPath;

    if (desc.pluginFormatName.isEmpty())
        desc.pluginFormatName = inferPluginFormatNameFromPath (desc.fileOrIdentifier);

    auto& knownPluginList = edit.engine.getPluginManager().knownPluginList;
    const auto beforeCount = knownPluginList.getNumTypes();
    const auto added = knownPluginList.addType (desc);
    const auto identifier = te::createIdentifierString (desc);

    juce::Logger::writeToLog ("PluginRackControlService: " + context
                              + " plugin desc name=" + desc.name
                              + " format=" + desc.pluginFormatName
                              + " path=" + desc.fileOrIdentifier
                              + " uniqueId=" + juce::String (desc.uniqueId)
                              + " uid=" + juce::String (desc.deprecatedUid)
                              + " identifier=" + identifier
                              + " known_before=" + juce::String (beforeCount)
                              + " known_after=" + juce::String (knownPluginList.getNumTypes())
                              + " added=" + juce::String (added ? "true" : "false"));
}

// RACK-PARAM-PERSIST-FIX-1: returns the rack hosting this plugin, or nullptr
// for plugins living on a track (or clip/master) list. Rack members are not
// contained by any Track::pluginList (Track::containsPlugin only checks the
// track's own list), which is exactly why track-level flush misses them.
static te::RackType* findRackTypeContainingPlugin (te::Edit& edit, te::Plugin& plugin)
{
    for (auto* rackType : edit.getRackList().getTypes())
        if (rackType != nullptr && rackType->getPlugins().contains (&plugin))
            return rackType;

    return nullptr;
}

te::Plugin* findPluginInEdit (te::Edit& edit, const juce::String& pluginIdStr)
{
    const auto trimmed = pluginIdStr.trim();
    const auto parsedId = te::EditItemID::fromString (trimmed);

    if (! parsedId.isValid())
        return nullptr;

    if (auto ptr = edit.getPluginCache().getPluginFor (parsedId))
        return ptr.get();

    for (auto* track : te::getAllTracks (edit))
        if (track != nullptr)
            if (auto* found = findPluginByID (*track, trimmed))
                return found;

    return nullptr;
}

juce::String describeExternalPluginLoadState (te::Edit& edit, te::ExternalPlugin& plugin)
{
    const auto& desc = plugin.desc;
    const auto state = externalPluginLoadStateFields (plugin);
    auto loadError = juce::String (state.loadError);
    if (loadError.isEmpty() && plugin.isInitialisingAsync())
        loadError = "async initialisation pending";

    return "name=" + plugin.getName()
           + " id=" + pluginItemIdString (plugin)
           + " format=" + desc.pluginFormatName
           + " path=" + desc.fileOrIdentifier
           + " enabled=" + juce::String (plugin.isEnabled() ? "true" : "false")
           + " processing=" + juce::String (plugin.isProcessingEnabled() ? "true" : "false")
           + " edit_should_load_plugins=" + juce::String (edit.shouldLoadPlugins() ? "true" : "false")
           + " async=" + juce::String (plugin.isInitialisingAsync() ? "true" : "false")
           + " load_error=" + loadError;
}

bool ensureExternalPluginInstanceReady (te::Edit& edit,
                                        te::ExternalPlugin& plugin,
                                        const juce::String& context,
                                        int timeoutMs)
{
    juce::ignoreUnused (timeoutMs);

    if (plugin.getAudioPluginInstance() != nullptr)
        return true;

    juce::Logger::writeToLog ("PluginRackControlService: " + context + " ensure instance begin "
                              + describeExternalPluginLoadState (edit, plugin));

    plugin.setProcessingEnabled (true);
    plugin.initialiseFully();
    edit.dispatchPendingUpdatesSynchronously();
    edit.getTransport().ensureContextAllocated (true);

    const bool ready = plugin.getAudioPluginInstance() != nullptr;
    juce::Logger::writeToLog ("PluginRackControlService: " + context
                              + (ready ? " ensure instance ready " : " ensure instance failed ")
                              + describeExternalPluginLoadState (edit, plugin));
    return ready;
}

juce::var createControlGraphState (te::Edit& edit)
{
    auto snapshot = VitParamLinkGraph::createSnapshot (edit);
    if (auto* object = snapshot.getDynamicObject())
        object->setProperty ("bindings", juce::var (createControlBindingsSnapshot (edit)));
    return snapshot;
}

void appendGraphRevisionProperties (juce::DynamicObject& object, te::Edit& edit)
{
    appendGraphRevisionProperties (object, VitGraphSwapCoordinator::getSnapshot (edit));
}

void appendGraphRevisionProperties (juce::DynamicObject& object, const VitGraphRevisionSnapshot& snapshot)
{
    object.setProperty ("graph_revision", snapshot.revision);
    object.setProperty ("graph_active_revision", snapshot.activeRevision);
    object.setProperty ("graph_pending_revision", snapshot.pendingRevision);
    object.setProperty ("graph_last_retired_revision", snapshot.lastRetiredRevision);
    object.setProperty ("graph_retired_snapshot_count", snapshot.retiredSnapshotCount);
    object.setProperty ("graph_last_diff_kind", snapshot.lastKind);
    object.setProperty ("graph_last_diff_summary", snapshot.lastSummary);
    object.setProperty ("graph_publish_mode", snapshot.publishMode);
    object.setProperty ("graph_lifecycle_state", snapshot.lifecycleState);
    object.setProperty ("graph_recent_changes", juce::var (snapshot.recentChanges));
}

juce::File getEffectiveProjectFile (const PluginRackControlService::CurrentProjectPathGetter& getter)
{
    if (getter != nullptr)
    {
        const auto currentPath = getter();
        if (currentPath.isNotEmpty())
            return juce::File (currentPath);
    }

    return paths::ensureDefaultProjectXmlFileExists();
}

bool ensureMonitoringPlugins (te::AudioTrack& track)
{
    auto& edit = track.pluginList.getEdit();
    bool changed = false;

    if (track.getVolumePlugin() == nullptr)
    {
        auto plugin = edit.getPluginCache().createNewPlugin (te::VolumeAndPanPlugin::xmlTypeName, {});

        if (plugin != nullptr)
        {
            track.pluginList.insertPlugin (plugin, -1, nullptr);
            changed = true;
        }
    }

    if (track.getLevelMeterPlugin() == nullptr)
    {
        auto plugin = edit.getPluginCache().createNewPlugin (te::LevelMeterPlugin::xmlTypeName, {});

        if (plugin != nullptr)
        {
            track.pluginList.insertPlugin (plugin, -1, nullptr);
            changed = true;
        }
    }

    if (changed)
    {
        track.flushStateToValueTree();
        edit.getTransport().ensureContextAllocated (true);
        edit.dispatchPendingUpdatesSynchronously();
    }

    return changed;
}

float convertRequestedDbToPluginDb (double requestedDb)
{
    constexpr float minimumVolumeDb = -100.0f;
    const auto gain = juce::Decibels::decibelsToGain (static_cast<float> (requestedDb), minimumVolumeDb);
    return juce::Decibels::gainToDecibels (gain, minimumVolumeDb);
}

juce::String expandPluginScanPathEnvironment (juce::String path)
{
    static constexpr std::array<const char*, 4> variableNames {
        "ProgramFiles", "ProgramFiles(x86)", "CommonProgramFiles", "LOCALAPPDATA"
    };

    for (const auto* variableName : variableNames)
    {
        const auto value = juce::SystemStats::getEnvironmentVariable (variableName, {}).trim();
        if (value.isNotEmpty())
            path = path.replace ("%" + juce::String (variableName) + "%", value, true);
    }

    return path.trim().unquoted();
}


} // namespace

ExternalPluginLoadState externalPluginLoadStateFields (te::ExternalPlugin& plugin)
{
    const auto loadError = plugin.getLoadError();
    auto state = classifyExternalPluginLoadState (! loadError.isEmpty(), plugin.isInitialisingAsync());
    state.loadError = loadError.toStdString();
    return state;
}

class PluginScanCoordinator final : private juce::Thread
{
public:
    PluginScanCoordinator()
        : juce::Thread ("Vit plugin scanner")
    {
    }

    ~PluginScanCoordinator() override
    {
        cancel();
        if (! stopThread (15000))
            juce::Logger::writeToLog ("PluginScanCoordinator: scanner thread required forced shutdown");
    }

    juce::var start (te::PluginManager& managerToUse,
                     juce::AudioPluginFormat& formatToUse,
                     const juce::FileSearchPath& searchPathToUse,
                     const juce::StringArray& scannedPathsToUse,
                     const juce::StringArray& invalidPathsToUse)
    {
        {
            const juce::ScopedLock lock (stateLock);
            if (state == "scanning" || state == "cancelling")
            {
                coalescedRequest = true;
                return createSnapshotUnlocked();
            }
        }

        // finish() publishes the terminal state just before run() returns. A
        // scan requested in that small window must wait for the old Thread to
        // finish or JUCE will keep the old thread and never launch the new job.
        if (isThreadRunning() && ! waitForThreadToExit (5000))
        {
            const juce::ScopedLock lock (stateLock);
            state = "failed";
            error = "Previous plugin scanner worker thread did not exit";
            finishedAt = juce::Time::getCurrentTime().toISO8601 (true);
            return createSnapshotUnlocked();
        }

        {
            const juce::ScopedLock lock (stateLock);
            if (state == "scanning" || state == "cancelling")
            {
                coalescedRequest = true;
                return createSnapshotUnlocked();
            }
            pluginManager = &managerToUse;
            format = &formatToUse;
            searchPath = searchPathToUse;
            scannedPaths = scannedPathsToUse;
            invalidPaths = invalidPathsToUse;
            failedFiles.clear();
            scanID = juce::Uuid().toString();
            state = "scanning";
            error.clear();
            currentFile.clear();
            progress = 0.0;
            totalFiles = 0;
            completedFiles = 0;
            cachedCountBefore = countVst3Plugins (managerToUse.knownPluginList);
            pluginCount = cachedCountBefore;
            startedAt = juce::Time::getCurrentTime().toISO8601 (true);
            finishedAt.clear();
            coalescedRequest = false;
        }

        if (! startThread (juce::Thread::Priority::normal))
        {
            const juce::ScopedLock lock (stateLock);
            state = "failed";
            error = "Could not start plugin scanner worker thread";
            finishedAt = juce::Time::getCurrentTime().toISO8601 (true);
        }

        return snapshot();
    }

    juce::var snapshot() const
    {
        const juce::ScopedLock lock (stateLock);
        return createSnapshotUnlocked();
    }

    juce::var cancel()
    {
        te::PluginManager* manager = nullptr;
        {
            const juce::ScopedLock lock (stateLock);
            if (state != "scanning" && state != "cancelling")
                return createSnapshotUnlocked();

            state = "cancelling";
            manager = pluginManager;
        }

        signalThreadShouldExit();
        if (manager != nullptr && manager->abortCurrentPluginScan != nullptr)
            manager->abortCurrentPluginScan();
        return snapshot();
    }

private:
    static int countVst3Plugins (const juce::KnownPluginList& list)
    {
        int count = 0;
        for (const auto& desc : list.getTypes())
            if (desc.pluginFormatName == "VST3")
                ++count;
        return count;
    }

    static juce::StringArray collectFailedFiles (const juce::PluginDirectoryScanner& scanner,
                                                  const juce::KnownPluginList& list,
                                                  const juce::StringArray& filesInScan)
    {
        auto failures = scanner.getFailedFiles();
        for (const auto& blacklisted : list.getBlacklistedFiles())
            if (filesInScan.contains (blacklisted))
                failures.addIfNotAlreadyThere (blacklisted);
        return failures;
    }

    static int watchdogTimeoutMs()
    {
        constexpr int defaultTimeoutMs = 10 * 60 * 1000;
        const auto configured = juce::SystemStats::getEnvironmentVariable ("TRACKTION_PLUGIN_SCAN_TIMEOUT_MS", {})
                                    .trim()
                                    .getIntValue();
        return configured > 0 ? juce::jlimit (1000, 60 * 60 * 1000, configured) : defaultTimeoutMs;
    }

    juce::var createSnapshotUnlocked() const
    {
        auto response = std::make_unique<juce::DynamicObject>();
        response->setProperty ("status", state);
        response->setProperty ("scan_id", scanID);
        response->setProperty ("progress", progress);
        response->setProperty ("current_file", currentFile);
        response->setProperty ("total_files", totalFiles);
        response->setProperty ("completed_files", completedFiles);
        response->setProperty ("cached_count_before", cachedCountBefore);
        response->setProperty ("plugin_count", pluginCount);
        response->setProperty ("discovered_count", juce::jmax (0, pluginCount - cachedCountBefore));
        response->setProperty ("scanned_paths", juce::var (stringArrayToVarArray (scannedPaths)));
        response->setProperty ("invalid_paths", juce::var (stringArrayToVarArray (invalidPaths)));
        response->setProperty ("failed_files", juce::var (stringArrayToVarArray (failedFiles)));
        response->setProperty ("started_at", startedAt);
        response->setProperty ("finished_at", finishedAt);
        response->setProperty ("error", error);
        response->setProperty ("coalesced", coalescedRequest);
        response->setProperty ("out_of_process", pluginManager != nullptr && pluginManager->usesSeparateProcessForScanning());
        response->setProperty ("watchdog_timeout_ms", watchdogTimeoutMs());
        return juce::var (response.release());
    }

    void updateProgress (double nextProgress,
                         int nextCompletedFiles,
                         const juce::String& nextCurrentFile,
                         const juce::StringArray& nextFailedFiles)
    {
        const juce::ScopedLock lock (stateLock);
        progress = juce::jlimit (0.0, 1.0, nextProgress);
        completedFiles = nextCompletedFiles;
        currentFile = nextCurrentFile;
        failedFiles = nextFailedFiles;
        if (pluginManager != nullptr)
            pluginCount = countVst3Plugins (pluginManager->knownPluginList);
    }

    void finish (const juce::String& finalState, const juce::String& finalError = {})
    {
        const juce::ScopedLock lock (stateLock);
        state = finalState;
        error = finalError;
        if (finalState == "completed")
            progress = 1.0;
        if (pluginManager != nullptr)
            pluginCount = countVst3Plugins (pluginManager->knownPluginList);
        finishedAt = juce::Time::getCurrentTime().toISO8601 (true);
    }

    void run() override
    {
        te::PluginManager* manager = nullptr;
        juce::AudioPluginFormat* formatToScan = nullptr;
        juce::FileSearchPath pathsToScan;
        juce::String activeScanID;
        {
            const juce::ScopedLock lock (stateLock);
            manager = pluginManager;
            formatToScan = format;
            pathsToScan = searchPath;
            activeScanID = scanID;
        }

        if (manager == nullptr || formatToScan == nullptr)
        {
            finish ("failed", "Plugin scanner was started without a plugin manager or format");
            return;
        }

        juce::Logger::writeToLog ("PluginScanCoordinator: scan " + activeScanID
                                  + " started paths=" + pathsToScan.toString());

        try
        {
            const auto files = formatToScan->searchPathsForPlugins (pathsToScan, true, false);
            {
                const juce::ScopedLock lock (stateLock);
                totalFiles = files.size();
            }

            if (files.isEmpty())
            {
                finish ("completed");
                juce::Logger::writeToLog ("PluginScanCoordinator: scan " + activeScanID + " completed; no VST3 files found");
                return;
            }

            const auto deadMansPedal = paths::getSettingsDirectory().getChildFile ("plugin_scan_dead_mans_pedal.txt");
            juce::StringArray blacklistAtScannerStart;
            {
                juce::PluginDirectoryScanner scanner (manager->knownPluginList,
                                                       *formatToScan,
                                                       juce::FileSearchPath(),
                                                       true,
                                                       deadMansPedal,
                                                       false);
                scanner.setFilesOrIdentifiersToScan (files);
                // Snapshot AFTER the scanner consumed any pre-existing crash
                // pedal: those blacklistings are crash defence and must
                // survive a later user cancel.
                blacklistAtScannerStart = manager->knownPluginList.getBlacklistedFiles();

                bool moreFiles = true;
                int completed = 0;
                while (moreFiles && ! threadShouldExit())
                {
                    const auto fileIndex = files.size() - completed - 1;
                    const auto file = juce::isPositiveAndBelow (fileIndex, files.size()) ? files[fileIndex]
                                                                                         : juce::String();
                    updateProgress (scanner.getProgress(), completed, file,
                                    collectFailedFiles (scanner, manager->knownPluginList, files));
                    juce::Logger::writeToLog ("PluginScanCoordinator: scan " + activeScanID
                                              + " probing " + file);

                    juce::String pluginName;
                    moreFiles = scanner.scanNextFile (true, pluginName);
                    ++completed;
                    updateProgress (scanner.getProgress(), completed, file,
                                    collectFailedFiles (scanner, manager->knownPluginList, files));
                }

                updateProgress (scanner.getProgress(), completed, {},
                                collectFailedFiles (scanner, manager->knownPluginList, files));
            }

            if (threadShouldExit())
            {
                // User-initiated cancel only: threadShouldExit() is set by
                // cancel(), the coordinator-level dichotomy decision. A real
                // crash never reaches this epilogue, so its pedal residue
                // keeps blacklisting the crashed file on the next scan.
                const auto rolledBack = applyUserCancelledScanCleanup (manager->knownPluginList,
                                                                       blacklistAtScannerStart,
                                                                       deadMansPedal);
                juce::Logger::writeToLog ("PluginScanCoordinator: scan " + activeScanID + " cancelled"
                                          + (rolledBack.isEmpty()
                                                 ? juce::String()
                                                 : "; blacklist rolled back: " + rolledBack.joinIntoString (", "))
                                          + "; dead-man's pedal cleared");
                finish ("cancelled", "Plugin scan was cancelled");
                return;
            }

            finish ("completed");
            juce::Logger::writeToLog ("PluginScanCoordinator: scan " + activeScanID
                                      + " completed plugins=" + juce::String (countVst3Plugins (manager->knownPluginList)));
        }
        catch (const std::exception& exception)
        {
            finish ("failed", "Plugin scan exception: " + juce::String (exception.what()));
        }
        catch (...)
        {
            finish ("failed", "Plugin scan failed with an unknown exception");
        }
    }

    mutable juce::CriticalSection stateLock;
    te::PluginManager* pluginManager = nullptr;
    juce::AudioPluginFormat* format = nullptr;
    juce::FileSearchPath searchPath;
    juce::StringArray scannedPaths;
    juce::StringArray invalidPaths;
    juce::StringArray failedFiles;
    juce::String scanID;
    juce::String state { "idle" };
    juce::String error;
    juce::String currentFile;
    juce::String startedAt;
    juce::String finishedAt;
    double progress = 0.0;
    int totalFiles = 0;
    int completedFiles = 0;
    int cachedCountBefore = 0;
    int pluginCount = 0;
    bool coalescedRequest = false;
};

PluginRackControlService::PluginRackControlService (EditGetter editGetter,
                                                    SaveProjectAction saveProjectAction,
                                                    CurrentProjectPathGetter currentProjectPathGetter,
                                                    te::Engine* engineForStartupHygiene)
    : getEdit (std::move (editGetter)),
      saveProject (std::move (saveProjectAction)),
      getCurrentProjectPath (std::move (currentProjectPathGetter)),
      pluginScanCoordinator (std::make_unique<PluginScanCoordinator>())
{
    // Lazy startup cleanup of the loaded knownPluginList64: the dispatcher is
    // constructed once the engine (and PluginManager::initialise's Settings.xml
    // load) is up. Idempotent, identical on both platforms, removes only
    // entries whose file path no longer exists. The report is kept for the
    // get_project_state hygiene disclosure (TIM-KERNEL-HYGIENE-1 Item 5).
    if (engineForStartupHygiene != nullptr)
    {
        lastPluginListHygieneReport =
            cleanStalePluginListEntries (engineForStartupHygiene->getPluginManager().knownPluginList);
        pluginListHygieneRan = true;
    }
}

PluginRackControlService::~PluginRackControlService() = default;

const PluginListHygieneReport& PluginRackControlService::getLastPluginListHygieneReport() const
{
    return lastPluginListHygieneReport;
}

bool PluginRackControlService::hasPluginListHygieneReport() const
{
    return pluginListHygieneRan;
}
juce::String PluginRackControlService::handleSetPluginParam (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto pluginIdStr = object.getProperty ("plugin_id").toString().trim();
    const auto paramIdRaw  = object.getProperty ("param_id").toString().trim();
    const auto valueVar    = object.getProperty ("value");
    const auto normalisedValueVar = object.hasProperty ("normalized_value") ? object.getProperty ("normalized_value")
                                      : object.hasProperty ("normalised_value") ? object.getProperty ("normalised_value")
                                      : juce::var();
    const auto valueText   = [&]
    {
        for (const auto& key : { "value_text", "display_value_text", "target_text", "text" })
        {
            const auto text = object.getProperty (key).toString().trim();
            if (text.isNotEmpty())
                return text;
        }
        return juce::String();
    }();
    const auto unit        = object.getProperty ("unit").toString().trim().toLowerCase();
    const auto hasNumericValue = valueVar.isDouble() || valueVar.isInt() || valueVar.isInt64();
    const auto hasNormalisedValue = normalisedValueVar.isDouble() || normalisedValueVar.isInt() || normalisedValueVar.isInt64();

    if (pluginIdStr.isEmpty())
        return makeErrorReply ("set_plugin_param requires a non-empty plugin_id");

    if (paramIdRaw.isEmpty())
        return makeErrorReply ("set_plugin_param requires a non-empty param_id");

    if (! hasNumericValue && ! hasNormalisedValue && valueText.isEmpty())
        return makeErrorReply ("set_plugin_param requires a numeric value, normalized_value, or value_text");

    auto* plugin = findPluginInEdit (*edit, pluginIdStr);

    if (plugin == nullptr)
        return makeErrorReply ("Plugin not found for plugin_id: " + pluginIdStr);

    te::AutomatableParameter::Ptr param = plugin->getAutomatableParameterByID (paramIdRaw);

    if (param == nullptr && paramIdRaw.equalsIgnoreCase ("volume"))
        param = plugin->getAutomatableParameterByID ("master volume");

    if (param == nullptr && paramIdRaw.equalsIgnoreCase ("pan"))
        param = plugin->getAutomatableParameterByID ("master pan");

    if (param == nullptr)
        return makeErrorReply ("Parameter not found for param_id: " + paramIdRaw);

    auto valueInterpretation = juce::String ("raw");
    float valueToApply = hasNumericValue ? static_cast<float> (static_cast<double> (valueVar))
                                         : param->getCurrentValue();
    const auto vr = param->getValueRange();

    if (hasNormalisedValue)
    {
        valueToApply = juce::jlimit (0.0f, 1.0f, static_cast<float> (static_cast<double> (normalisedValueVar)));
        valueInterpretation = "normalised";
    }
    else if (valueText.isNotEmpty())
    {
        const auto converted = param->stringToValue (valueText);
        if (! std::isfinite (converted) || converted < vr.getStart() || converted > vr.getEnd())
            return makeErrorReply ("set_plugin_param could not convert value_text for param_id: " + paramIdRaw);

        valueToApply = converted;
        valueInterpretation = "plugin_display_text";
    }

    const bool volumeAsDb = unit == "db"
                            && (paramIdRaw.equalsIgnoreCase ("volume")
                                || paramIdRaw.equalsIgnoreCase ("master volume"))
                            && valueText.isEmpty();

    if (volumeAsDb)
    {
        const auto db = convertRequestedDbToPluginDb (static_cast<double> (valueToApply));
        valueToApply = te::decibelsToVolumeFaderPosition (db);
    }

    // Godot / IPC sends pan as 0..1 normalised for Tracktion Volume+Pan [-1,+1].
    const bool panAsNormalisedUi = (! volumeAsDb)
                                   && (paramIdRaw.equalsIgnoreCase ("pan")
                                       || paramIdRaw.equalsIgnoreCase ("master pan"));

    if (hasNormalisedValue)
    {
        param->setNormalisedParameter (valueToApply, juce::sendNotification);
    }
    else if (panAsNormalisedUi)
    {
        const float clampedNorm = juce::jlimit (0.0f, 1.0f, valueToApply);
        param->setNormalisedParameter (clampedNorm, juce::sendNotification);
    }
    else
    {
        valueToApply = juce::jlimit (vr.getStart(), vr.getEnd(), valueToApply);
        param->setParameter (valueToApply, juce::sendNotification);
    }

    if (auto* owner = plugin->getOwnerTrack())
        owner->flushStateToValueTree();
    else
        plugin->flushPluginStateToValueTree();

    // RACK-PARAM-PERSIST-FIX-1: rack-internal plugins hang off the RackType's
    // own plugin list, so neither the owner-track flush above (they have no
    // owner track) nor any Edit-wide track-tree walk ever reaches them. Flush
    // the hosting rack as well -- same pattern the rack_add_node / rack
    // control handlers already use (rack->type->flushStateToValueTree()).
    if (auto* rackType = findRackTypeContainingPlugin (*edit, *plugin))
        rackType->flushStateToValueTree();

    // RACK-PARAM-PERSIST-FIX-1: the explicit-parameter override property on
    // the plugin state is replayed after the chunk on reload and therefore
    // survives plugin-dependent VST3 chunk staleness; persist the applied
    // value for external plugins (built-in plugins already persist through
    // their own track-level state). Keyed by the resolved parameter id (the
    // volume/pan aliases above may map a request id onto a different
    // AutomatableParameter::paramID, which is what replay looks up).
    if (dynamic_cast<te::ExternalPlugin*> (plugin) != nullptr)
        vit::upsertExplicitParamOverride (plugin->state, param->paramID,
                                          param->getCurrentValue());

    edit->dispatchPendingUpdatesSynchronously();
    edit->getTransport().ensureContextAllocated (true);

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("plugin_id", pluginIdStr);
    response->setProperty ("param_id", paramIdRaw);
    response->setProperty ("new_value", param->getCurrentValue());
    response->setProperty ("new_normalised_value", param->getCurrentNormalisedValue());
    response->setProperty ("actual_normalized_value", param->getCurrentNormalisedValue());
    response->setProperty ("new_value_text", param->getCurrentValueAsString());
    response->setProperty ("display_text", param->getCurrentValueAsString());
    response->setProperty ("value_interpretation", valueInterpretation);
    return juce::JSON::toString (juce::var (response.release()));
}

bool PluginRackControlService::isFiniteNumericVar (const juce::var& value)
{
    if (! (value.isDouble() || value.isInt() || value.isInt64()))
        return false;

    return std::isfinite (static_cast<double> (value));
}

juce::String PluginRackControlService::automationTimeBaseToString (te::AutomationCurve::TimeBase timeBase)
{
    return timeBase == te::AutomationCurve::TimeBase::beats ? "beats" : "time";
}

juce::String PluginRackControlService::parseAutomationRegionSeconds (const juce::DynamicObject& object,
                                                                     bool regionRequired,
                                                                     bool& hasRegionOut,
                                                                     double& startOut,
                                                                     double& endOut)
{
    hasRegionOut = false;
    startOut = 0.0;
    endOut = 0.0;

    if (! object.hasProperty ("region"))
    {
        if (regionRequired)
            return "requires a region object with numeric start and end (seconds)";

        return {};
    }

    auto* region = object.getProperty ("region").getDynamicObject();
    if (region == nullptr)
        return "region must be an object with numeric start and end (seconds)";

    const auto startVar = region->getProperty ("start");
    const auto endVar = region->getProperty ("end");

    if (! isFiniteNumericVar (startVar) || ! isFiniteNumericVar (endVar))
        return "region requires numeric start and end (seconds)";

    startOut = static_cast<double> (startVar);
    endOut = static_cast<double> (endVar);

    if (startOut < 0.0)
        return "region start must be >= 0 seconds";

    if (endOut <= startOut)
        return "region end must be greater than region start";

    hasRegionOut = true;
    return {};
}

PluginRackControlService::AutomationCurveTarget PluginRackControlService::resolveAutomationCurveTarget (const juce::DynamicObject& object,
                                                                                                       te::Edit& edit) const
{
    AutomationCurveTarget target;

    const auto pluginIdStr = object.getProperty ("plugin_id").toString().trim();
    const auto paramIdRaw  = object.getProperty ("param_id").toString().trim();

    if (pluginIdStr.isEmpty())
    {
        target.error = makeErrorReply ("automation command requires a non-empty plugin_id");
        return target;
    }

    if (paramIdRaw.isEmpty())
    {
        target.error = makeErrorReply ("automation command requires a non-empty param_id");
        return target;
    }

    target.plugin = findPluginInEdit (edit, pluginIdStr);

    if (target.plugin == nullptr)
    {
        target.error = makeErrorReply ("Plugin not found for plugin_id: " + pluginIdStr);
        return target;
    }

    target.param = resolvePluginParameterByID (*target.plugin, paramIdRaw);

    if (target.param == nullptr)
    {
        target.error = makeErrorReply ("Parameter not found for param_id: " + paramIdRaw);
        return target;
    }

    return target;
}

juce::String PluginRackControlService::handleAutomationGetCurve (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    auto target = resolveAutomationCurveTarget (object, *edit);
    if (target.error.isNotEmpty())
        return target.error;

    auto& curve = target.param->getCurve();

    juce::Array<juce::var> points;
    const auto numPoints = curve.getNumPoints();
    for (int i = 0; i < numPoints; ++i)
    {
        const auto point = curve.getPoint (i);
        auto pointObject = std::make_unique<juce::DynamicObject>();
        pointObject->setProperty ("t", te::toTime (point.time, edit->tempoSequence).inSeconds());
        pointObject->setProperty ("v", point.value);
        pointObject->setProperty ("c", point.curve);
        points.add (juce::var (pointObject.release()));
    }

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("plugin_id", object.getProperty ("plugin_id").toString().trim());
    response->setProperty ("param_id", object.getProperty ("param_id").toString().trim());
    response->setProperty ("time_base", automationTimeBaseToString (curve.timeBase));
    response->setProperty ("bypass", static_cast<bool> (curve.bypass.get()));
    response->setProperty ("point_count", numPoints);
    response->setProperty ("points", juce::var (points));
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleAutomationSetPoints (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    auto target = resolveAutomationCurveTarget (object, *edit);
    if (target.error.isNotEmpty())
        return target.error;

    auto* pointsArray = object.getProperty ("points").getArray();
    if (pointsArray == nullptr || pointsArray->isEmpty())
        return makeErrorReply ("automation.set_points requires a non-empty points array "
                               "(use automation.clear_region to remove points)");

    auto& curve = target.param->getCurve();
    if (curve.timeBase == te::AutomationCurve::TimeBase::beats)
        return makeErrorReply ("automation.set_points only supports time-based curves "
                               "(this curve is beats-based; time_base is disclosed by automation.get_curve)");

    bool hasRegion = false;
    double regionStart = 0.0;
    double regionEnd = 0.0;
    const auto regionError = parseAutomationRegionSeconds (object, false, hasRegion, regionStart, regionEnd);
    if (regionError.isNotEmpty())
        return makeErrorReply ("automation.set_points " + regionError);

    const auto valueRange = target.param->getValueRange();

    // Validate the whole batch before mutating anything: a single out-of-domain
    // point rejects the command without touching the curve (fail-closed).
    std::vector<AutomationValidatedPoint> validated;
    validated.reserve (static_cast<size_t> (pointsArray->size()));

    for (int i = 0; i < pointsArray->size(); ++i)
    {
        auto* pointObject = (*pointsArray)[i].getDynamicObject();
        if (pointObject == nullptr)
            return makeErrorReply (juce::String ("automation.set_points point #")
                                   + juce::String (i) + " must be an object with numeric t and v");

        const auto tVar = pointObject->getProperty ("t");
        const auto vVar = pointObject->getProperty ("v");
        const auto cVar = pointObject->getProperty ("c");

        if (! isFiniteNumericVar (tVar) || ! isFiniteNumericVar (vVar))
            return makeErrorReply (juce::String ("automation.set_points point #")
                                   + juce::String (i) + " requires numeric t and v");

        AutomationValidatedPoint validatedPoint;
        validatedPoint.t = static_cast<double> (tVar);
        validatedPoint.v = static_cast<float> (static_cast<double> (vVar));
        validatedPoint.c = cVar.isVoid() ? 0.0f : static_cast<float> (static_cast<double> (cVar));

        if (! cVar.isVoid() && ! isFiniteNumericVar (cVar))
            return makeErrorReply (juce::String ("automation.set_points point #")
                                   + juce::String (i) + " has a non-numeric curve value c");

        if (validatedPoint.t < 0.0)
            return makeErrorReply (juce::String ("automation.set_points point #")
                                   + juce::String (i) + " has t < 0 seconds");

        if (std::abs (validatedPoint.c) > 1.0f)
            return makeErrorReply (juce::String ("automation.set_points point #")
                                   + juce::String (i) + " has curve c outside [-1, 1]");

        if (validatedPoint.v < valueRange.getStart() || validatedPoint.v > valueRange.getEnd())
            return makeErrorReply (juce::String ("automation.set_points point #")
                                   + juce::String (i) + " has v outside the parameter value range ["
                                   + juce::String (valueRange.getStart()) + ", "
                                   + juce::String (valueRange.getEnd()) + "]");

        if (hasRegion && (validatedPoint.t < regionStart || validatedPoint.t > regionEnd))
            return makeErrorReply (juce::String ("automation.set_points point #")
                                   + juce::String (i) + " lies outside the declared replacement region");

        validated.push_back (validatedPoint);
    }

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("automation.set_points");

    if (hasRegion)
        curve.removePoints (te::EditTimeRange (te::TimePosition::fromSeconds (regionStart),
                                               te::TimePosition::fromSeconds (regionEnd)),
                            &undo);
    else
        curve.clear (&undo);

    for (const auto& validatedPoint : validated)
        curve.addPoint (te::TimePosition::fromSeconds (validatedPoint.t),
                        validatedPoint.v,
                        validatedPoint.c,
                        &undo);

    flushPluginOrOwnerState (*target.plugin);
    edit->dispatchPendingUpdatesSynchronously();

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("plugin_id", object.getProperty ("plugin_id").toString().trim());
    response->setProperty ("param_id", object.getProperty ("param_id").toString().trim());
    response->setProperty ("mode", hasRegion ? "region" : "full");
    if (hasRegion)
    {
        auto regionObject = std::make_unique<juce::DynamicObject>();
        regionObject->setProperty ("start", regionStart);
        regionObject->setProperty ("end", regionEnd);
        response->setProperty ("region", juce::var (regionObject.release()));
    }
    response->setProperty ("written", static_cast<int> (validated.size()));
    response->setProperty ("point_count", curve.getNumPoints());
    response->setProperty ("time_base", automationTimeBaseToString (curve.timeBase));
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleAutomationClearRegion (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    auto target = resolveAutomationCurveTarget (object, *edit);
    if (target.error.isNotEmpty())
        return target.error;

    auto& curve = target.param->getCurve();
    if (curve.timeBase == te::AutomationCurve::TimeBase::beats)
        return makeErrorReply ("automation.clear_region only supports time-based curves "
                               "(this curve is beats-based; time_base is disclosed by automation.get_curve)");

    bool hasRegion = false;
    double regionStart = 0.0;
    double regionEnd = 0.0;
    const auto regionError = parseAutomationRegionSeconds (object, true, hasRegion, regionStart, regionEnd);
    if (regionError.isNotEmpty())
        return makeErrorReply ("automation.clear_region " + regionError);

    const auto pointsBefore = curve.getNumPoints();

    // M3-KERNEL-1: pure region removal. The engine's removePointsAndCloseGap
    // re-anchors boundary values after the cut (AutomationCurve.cpp:630-635
    // adds compensation points when the curve moves across the region), so a
    // "clear" that covers the whole curve would still leave points behind
    // (smoke run 20261012_220826: 3 in, 1 out). removePoints is the plain
    // "region points gone" semantic this command promises.
    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("automation.clear_region");
    curve.removePoints (te::EditTimeRange (te::TimePosition::fromSeconds (regionStart),
                                           te::TimePosition::fromSeconds (regionEnd)),
                        &undo);

    flushPluginOrOwnerState (*target.plugin);
    edit->dispatchPendingUpdatesSynchronously();

    const auto pointsAfter = curve.getNumPoints();

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("plugin_id", object.getProperty ("plugin_id").toString().trim());
    response->setProperty ("param_id", object.getProperty ("param_id").toString().trim());
    auto regionObject = std::make_unique<juce::DynamicObject>();
    regionObject->setProperty ("start", regionStart);
    regionObject->setProperty ("end", regionEnd);
    response->setProperty ("region", juce::var (regionObject.release()));
    response->setProperty ("removed_points", pointsBefore - pointsAfter);
    response->setProperty ("point_count", pointsAfter);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleSetPluginParamAliases (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto pluginIdStr = object.getProperty ("plugin_id").toString().trim();
    if (pluginIdStr.isEmpty())
        return makeErrorReply ("set_plugin_param_aliases requires a non-empty plugin_id");

    auto updates = extractPluginParamAliasUpdates (object);
    if (updates.empty())
        return makeErrorReply ("set_plugin_param_aliases requires aliases object or param_id + alias");

    auto* plugin = findPluginInEdit (*edit, pluginIdStr);
    if (plugin == nullptr)
        return makeErrorReply ("Plugin not found for plugin_id: " + pluginIdStr);

    auto aliases = readPluginParamAliases (*plugin);

    for (const auto& [key, value] : updates)
    {
        if (value.isEmpty())
            aliases.erase (key);
        else
            aliases[key] = value;
    }

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Set plugin param aliases");

    const auto serialisedAliases = serialisePluginParamAliases (aliases);
    if (serialisedAliases.isEmpty())
        plugin->state.removeProperty (kVitParamAliasesProperty, &undo);
    else
        plugin->state.setProperty (kVitParamAliasesProperty, serialisedAliases, &undo);

    if (auto* owner = plugin->getOwnerTrack())
        owner->flushStateToValueTree();
    else
        plugin->flushPluginStateToValueTree();

    if (saveProject && ! saveProject())
        return makeErrorReply ("Plugin aliases updated but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("plugin_id", pluginIdStr);
    response->setProperty ("param_aliases", createAliasMapVar (aliases));
    response->setProperty ("alias_count", static_cast<int> (aliases.size()));
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleControlAddNode (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto kind = VitParamSurface::normaliseControlKind (object.getProperty ("kind").toString());
    const auto name = object.getProperty ("name").toString().trim();
    const auto xVar = object.getProperty ("x");
    const auto yVar = object.getProperty ("y");

    if ((! xVar.isDouble() && ! xVar.isInt() && ! xVar.isInt64())
        || (! yVar.isDouble() && ! yVar.isInt() && ! yVar.isInt64()))
        return makeErrorReply ("control_add_node requires numeric x and y");

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Control add node");
    const auto nodeState = VitParamLinkGraph::addControlNode (*edit,
                                                             kind,
                                                             name,
                                                             static_cast<float> (xVar),
                                                             static_cast<float> (yVar),
                                                             &undo);

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "control_node_add",
                                                                              "Added control node " + nodeState.getProperty ("node_id").toString(),
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Control node added but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Control node added");
    response->setProperty ("node", VitParamSurface::createNodeSnapshot (nodeState));
    response->setProperty ("control_graph", createControlGraphState (*edit));
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleControlAddMacro (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto name = object.getProperty ("name").toString().trim();
    const auto xVar = object.getProperty ("x");
    const auto yVar = object.getProperty ("y");
    const auto macroCountVar = object.getProperty ("macro_count");

    if ((! xVar.isDouble() && ! xVar.isInt() && ! xVar.isInt64())
        || (! yVar.isDouble() && ! yVar.isInt() && ! yVar.isInt64()))
        return makeErrorReply ("control_add_macro requires numeric x and y");

    const auto macroCount = macroCountVar.isInt() || macroCountVar.isInt64() || macroCountVar.isDouble()
                                ? static_cast<int> (macroCountVar)
                                : 8;

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Control add macro");
    const auto nodeState = VitParamLinkGraph::addMacroNode (*edit,
                                                           name,
                                                           static_cast<float> (xVar),
                                                           static_cast<float> (yVar),
                                                           macroCount,
                                                           &undo);

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "macro_node_add",
                                                                              "Added macro node " + nodeState.getProperty ("node_id").toString(),
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Macro node added but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Macro node added");
    response->setProperty ("node", VitMacroNode::createSnapshot (nodeState));
    response->setProperty ("control_graph", createControlGraphState (*edit));
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleControlAddBinding (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto sourceNodeId = object.getProperty ("source_node_id").toString().trim();
    const auto sourceOutput = object.getProperty ("source_output").toString().trim();
    const auto targetKind = object.getProperty ("target_kind").toString().trim().toLowerCase();
    const auto targetPluginId = object.getProperty ("target_plugin_id").toString().trim();
    const auto targetParamId = object.getProperty ("target_param_id").toString().trim();
    const auto targetNodeId = object.getProperty ("target_node_id").toString().trim();
    const auto targetInput = object.getProperty ("target_input").toString().trim();

    if (sourceNodeId.isEmpty())
        return makeErrorReply ("control_add_binding requires source_node_id");

    if (! VitParamLinkGraph::hasControlNode (*edit, sourceNodeId))
        return makeErrorReply ("control_add_binding source_node_id not found");

    if (targetKind.isEmpty())
        return makeErrorReply ("control_add_binding requires target_kind");

    if (targetKind == "plugin_param")
    {
        if (targetPluginId.isEmpty() || targetParamId.isEmpty())
            return makeErrorReply ("control_add_binding plugin_param target requires target_plugin_id + target_param_id");

        if (findPluginInEdit (*edit, targetPluginId) == nullptr)
            return makeErrorReply ("control_add_binding target_plugin_id not found");
    }
    else if (targetKind == "control_port")
    {
        if (targetNodeId.isEmpty())
            return makeErrorReply ("control_add_binding control_port target requires target_node_id");

        if (! VitParamLinkGraph::hasControlNode (*edit, targetNodeId))
            return makeErrorReply ("control_add_binding target_node_id not found");
    }
    else
    {
        return makeErrorReply ("control_add_binding target_kind must be plugin_param or control_port");
    }

    double minValue = 0.0;
    double maxValue = 1.0;
    readNumericProperty (object, { "min", "range_min" }, minValue);
    readNumericProperty (object, { "max", "range_max" }, maxValue);
    const auto curve = object.getProperty ("curve").toString().trim().toLowerCase();

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Control add binding");
    const auto bindingState = VitParamLinkGraph::addBinding (*edit,
                                                            sourceNodeId,
                                                            sourceOutput,
                                                            targetKind,
                                                            targetPluginId,
                                                            targetParamId,
                                                            targetNodeId,
                                                            targetInput,
                                                            minValue,
                                                            maxValue,
                                                            curve,
                                                            &undo);

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "control_binding_add",
                                                                              "Added control binding " + bindingState.getProperty ("binding_id").toString(),
                                                                              {},
                                                                              {},
                                                                              targetPluginId,
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Control binding added but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Control binding added");
    response->setProperty ("binding", createBindingSnapshot (*edit, bindingState));
    response->setProperty ("control_graph", createControlGraphState (*edit));
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleControlUpdateNode (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto nodeId = object.getProperty ("node_id").toString().trim();
    if (nodeId.isEmpty())
        return makeErrorReply ("control_update_node requires node_id");

    auto nodeState = VitParamLinkGraph::findControlNode (*edit, nodeId);
    if (! nodeState.isValid())
        return makeErrorReply ("control_update_node node_id not found");

    juce::NamedValueSet updates;

    const auto name = object.getProperty ("name").toString().trim();
    if (name.isNotEmpty())
        updates.set ("name", name);

    const auto xVar = object.getProperty ("x");
    if (xVar.isDouble() || xVar.isInt() || xVar.isInt64())
        updates.set ("x", static_cast<float> (xVar));

    const auto yVar = object.getProperty ("y");
    if (yVar.isDouble() || yVar.isInt() || yVar.isInt64())
        updates.set ("y", static_cast<float> (yVar));

    const auto minVar = object.getProperty ("min");
    if (minVar.isDouble() || minVar.isInt() || minVar.isInt64())
        updates.set ("min", static_cast<double> (minVar));

    const auto maxVar = object.getProperty ("max");
    if (maxVar.isDouble() || maxVar.isInt() || maxVar.isInt64())
        updates.set ("max", static_cast<double> (maxVar));

    const auto defaultValueVar = object.getProperty ("default_value");
    if (defaultValueVar.isDouble() || defaultValueVar.isInt() || defaultValueVar.isInt64())
        updates.set ("default_value", static_cast<double> (defaultValueVar));

    const auto enabledVar = object.getProperty ("enabled");
    if (enabledVar.isBool())
        updates.set ("enabled", static_cast<bool> (enabledVar));

    if (updates.size() == 0)
        return makeErrorReply ("control_update_node requires at least one mutable field");

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Control update node");
    VitParamLinkGraph::updateNodeLayoutAndRange (nodeState, updates, &undo);

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "control_node_update",
                                                                              "Updated control node " + nodeId,
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Control node updated but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Control node updated");
    response->setProperty ("node", VitParamSurface::createNodeSnapshot (nodeState));
    response->setProperty ("control_graph", createControlGraphState (*edit));
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleControlSetNodeValue (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto nodeId = object.getProperty ("node_id").toString().trim();
    const auto outputName = object.getProperty ("output").toString().trim();
    const auto valueVar = object.getProperty ("value");

    if (nodeId.isEmpty())
        return makeErrorReply ("control_set_node_value requires node_id");

    if (! valueVar.isDouble() && ! valueVar.isInt() && ! valueVar.isInt64())
        return makeErrorReply ("control_set_node_value requires numeric value");

    auto nodeState = VitParamLinkGraph::findControlNode (*edit, nodeId);
    if (! nodeState.isValid())
        return makeErrorReply ("control_set_node_value node_id not found");

    const auto normalizedOutput = outputName.isNotEmpty() ? outputName : "value";
    const auto minValue = static_cast<double> (nodeState.getProperty ("min"));
    const auto maxValue = static_cast<double> (nodeState.getProperty ("max"));
    const auto incomingValue = static_cast<double> (valueVar);
    const auto clampedValue = juce::jlimit (minValue, maxValue, incomingValue);

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Control set node value");
    VitParamLinkGraph::setNodeOutputValue (nodeState, normalizedOutput, clampedValue, &undo);

    juce::Array<juce::var> appliedBindings;
    std::unordered_set<std::string> visitedOutputs;
    applyControlBindingsFromOutput (*edit,
                                    nodeId,
                                    normalizedOutput,
                                    &undo,
                                    appliedBindings,
                                    visitedOutputs);

    edit->dispatchPendingUpdatesSynchronously();
    edit->getTransport().ensureContextAllocated (true);

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "control_value_set",
                                                                              "Set control output " + nodeId + ":" + normalizedOutput,
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Control node value set but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Control node value set");
    response->setProperty ("node_id", nodeId);
    response->setProperty ("output", normalizedOutput);
    response->setProperty ("value", clampedValue);
    response->setProperty ("node", VitParamSurface::createNodeSnapshot (nodeState));
    response->setProperty ("applied_bindings", juce::var (appliedBindings));
    response->setProperty ("control_graph", createControlGraphState (*edit));
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleControlUpdateBinding (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto bindingId = object.getProperty ("binding_id").toString().trim();
    if (bindingId.isEmpty())
        return makeErrorReply ("control_update_binding requires binding_id");

    auto bindingState = VitParamLinkGraph::findBinding (*edit, bindingId);
    if (! bindingState.isValid())
        return makeErrorReply ("control_update_binding binding_id not found");

    juce::NamedValueSet updates;

    const auto enabledVar = object.getProperty ("enabled");
    if (enabledVar.isBool())
        updates.set ("enabled", static_cast<bool> (enabledVar));

    const auto curve = object.getProperty ("curve").toString().trim().toLowerCase();
    if (curve.isNotEmpty())
        updates.set ("curve", curve);

    const auto minVar = object.getProperty ("min");
    if (minVar.isDouble() || minVar.isInt() || minVar.isInt64())
        updates.set ("range_min", static_cast<double> (minVar));

    const auto maxVar = object.getProperty ("max");
    if (maxVar.isDouble() || maxVar.isInt() || maxVar.isInt64())
        updates.set ("range_max", static_cast<double> (maxVar));

    const auto targetInput = object.getProperty ("target_input").toString().trim();
    if (targetInput.isNotEmpty())
        updates.set ("target_input", targetInput);

    if (updates.size() == 0)
        return makeErrorReply ("control_update_binding requires mutable fields");

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Control update binding");
    VitParamLinkGraph::updateBinding (bindingState, updates, &undo);

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "control_binding_update",
                                                                              "Updated control binding " + bindingId,
                                                                              {},
                                                                              {},
                                                                              bindingState.getProperty ("target_plugin_id").toString(),
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Control binding updated but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Control binding updated");
    response->setProperty ("binding", createBindingSnapshot (*edit, bindingState));
    response->setProperty ("control_graph", createControlGraphState (*edit));
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleControlRemoveBinding (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto bindingId = object.getProperty ("binding_id").toString().trim();
    if (bindingId.isEmpty())
        return makeErrorReply ("control_remove_binding requires binding_id");

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Control remove binding");
    if (! VitParamLinkGraph::removeBinding (*edit, bindingId, &undo))
        return makeErrorReply ("control_remove_binding binding_id not found");

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "control_binding_remove",
                                                                              "Removed control binding " + bindingId,
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Control binding removed but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Control binding removed");
    response->setProperty ("binding_id", bindingId);
    response->setProperty ("control_graph", createControlGraphState (*edit));
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleControlRemoveNode (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto nodeId = object.getProperty ("node_id").toString().trim();
    if (nodeId.isEmpty())
        return makeErrorReply ("control_remove_node requires node_id");

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Control remove node");
    const auto removedCount = VitParamLinkGraph::removeControlNodeAndBindings (*edit, nodeId, &undo);
    if (removedCount == 0)
        return makeErrorReply ("control_remove_node node_id not found");

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "control_node_remove",
                                                                              "Removed control node " + nodeId,
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Control node removed but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Control node removed");
    response->setProperty ("node_id", nodeId);
    response->setProperty ("removed_item_count", removedCount);
    response->setProperty ("control_graph", createControlGraphState (*edit));
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleControlSetMacroValues (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto nodeId = object.getProperty ("node_id").toString().trim();
    if (nodeId.isEmpty())
        return makeErrorReply ("control_set_macro_values requires node_id");

    auto nodeState = VitParamLinkGraph::findControlNode (*edit, nodeId);
    if (! nodeState.isValid())
        return makeErrorReply ("control_set_macro_values node_id not found");

    if (nodeState.getProperty ("kind").toString() != "macropanel")
        return makeErrorReply ("control_set_macro_values requires macropanel node");

    auto updates = object.getProperty ("values");
    auto* updateObject = updates.getDynamicObject();
    if (updateObject == nullptr)
        return makeErrorReply ("control_set_macro_values requires values object");

    const auto minValue = static_cast<double> (nodeState.getProperty ("min"));
    const auto maxValue = static_cast<double> (nodeState.getProperty ("max"));
    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Control set macro values");

    juce::Array<juce::var> appliedBindings;
    std::unordered_set<std::string> visitedOutputs;
    const auto& properties = updateObject->getProperties();

    for (int i = 0; i < properties.size(); ++i)
    {
        const auto outputName = properties.getName (i).toString().trim();
        const auto valueVar = properties.getValueAt (i);
        if (outputName.isEmpty() || (! valueVar.isDouble() && ! valueVar.isInt() && ! valueVar.isInt64()))
            continue;

        const auto clampedValue = juce::jlimit (minValue, maxValue, static_cast<double> (valueVar));
        VitParamLinkGraph::setNodeOutputValue (nodeState, outputName, clampedValue, &undo);
        applyControlBindingsFromOutput (*edit, nodeId, outputName, &undo, appliedBindings, visitedOutputs);
    }

    edit->dispatchPendingUpdatesSynchronously();
    edit->getTransport().ensureContextAllocated (true);

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "macro_values_set",
                                                                              "Set macro outputs for " + nodeId,
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Macro values updated but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Macro values updated");
    response->setProperty ("node", VitParamSurface::createNodeSnapshot (nodeState));
    response->setProperty ("applied_bindings", juce::var (appliedBindings));
    response->setProperty ("control_graph", createControlGraphState (*edit));
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleConnectorUpsertProfile (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;
    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto projectFile = getEffectiveProjectFile (getCurrentProjectPath);
    juce::var profile;
    if (const auto result = VitConnectorPluginSpec::upsertProfile (projectFile, object, profile); result.failed())
        return makeErrorReply (result.getErrorMessage());

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Connector profile upserted");
    response->setProperty ("profile", profile);
    response->setProperty ("connector_profiles", juce::var (VitConnectorPluginSpec::snapshotProfiles (projectFile)));
    response->setProperty ("node_registry", VitNodeRegistry::createSnapshot (projectFile));
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleConnectorRemoveProfile (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;
    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto profileId = object.getProperty ("profile_id").toString().trim();
    if (profileId.isEmpty())
        return makeErrorReply ("connector_remove_profile requires profile_id");

    const auto projectFile = getEffectiveProjectFile (getCurrentProjectPath);
    bool removed = false;
    if (const auto result = VitConnectorPluginSpec::removeProfile (projectFile, profileId, removed); result.failed())
        return makeErrorReply (result.getErrorMessage());

    if (! removed)
        return makeErrorReply ("connector_remove_profile profile_id not found");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Connector profile removed");
    response->setProperty ("profile_id", profileId);
    response->setProperty ("connector_profiles", juce::var (VitConnectorPluginSpec::snapshotProfiles (projectFile)));
    response->setProperty ("node_registry", VitNodeRegistry::createSnapshot (projectFile));
    return juce::JSON::toString (juce::var (response.release()));
}



juce::String PluginRackControlService::handleScanPlugins (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto pathsVar = object.getProperty ("paths");

    if (! pathsVar.isArray())
        return makeErrorReply ("scan_plugins requires paths array");

    auto* arr = pathsVar.getArray();

    if (arr == nullptr)
        return makeErrorReply ("scan_plugins requires paths array");

    juce::FileSearchPath searchPath;
    juce::StringArray scannedPaths;
    juce::StringArray invalidPaths;

    for (const auto& item : *arr)
    {
        const auto rawPath = item.toString().trim();
        const auto path = expandPluginScanPathEnvironment (rawPath);

        if (path.isEmpty())
            continue;

        const juce::File directory (path);
        if (directory.isDirectory())
        {
            searchPath.add (directory);
            scannedPaths.addIfNotAlreadyThere (directory.getFullPathName());
        }
        else
        {
            invalidPaths.addIfNotAlreadyThere (rawPath == path ? path : rawPath + " -> " + path);
        }
    }

    searchPath.removeRedundantPaths();

    auto& pluginManager = edit->engine.getPluginManager();
    auto& formatManager = pluginManager.pluginFormatManager;
    if (searchPath.getNumPaths() == 0)
    {
        auto response = std::make_unique<juce::DynamicObject>();
        response->setProperty ("status", "error");
        response->setProperty ("message", "scan_plugins requires at least one existing VST3 directory");
        response->setProperty ("invalid_paths", juce::var (stringArrayToVarArray (invalidPaths)));
        return juce::JSON::toString (juce::var (response.release()));
    }

    juce::AudioPluginFormat* vst3Format = nullptr;

    for (int i = 0; i < formatManager.getNumFormats(); ++i)
    {
        auto* f = formatManager.getFormat (i);

        if (f != nullptr && f->getName() == "VST3")
        {
            vst3Format = f;
            break;
        }
    }

    if (vst3Format == nullptr)
        return makeErrorReply ("VST3 plugin format is not available in this build");

    if (pluginScanCoordinator == nullptr)
        return makeErrorReply ("Plugin scan coordinator is unavailable");

    return juce::JSON::toString (pluginScanCoordinator->start (pluginManager,
                                                               *vst3Format,
                                                               searchPath,
                                                               scannedPaths,
                                                               invalidPaths));
}

juce::String PluginRackControlService::handlePluginScanStatus (const juce::DynamicObject& object,
                                                               const juce::String&) const
{
    if (pluginScanCoordinator == nullptr)
        return makeErrorReply ("Plugin scan coordinator is unavailable");

    const auto status = pluginScanCoordinator->snapshot();
    const auto requestedScanID = object.getProperty ("scan_id").toString().trim();
    if (requestedScanID.isNotEmpty())
        if (auto* statusObject = status.getDynamicObject())
            if (statusObject->getProperty ("scan_id").toString() != requestedScanID)
                return makeErrorReply ("Unknown plugin scan_id: " + requestedScanID);

    return juce::JSON::toString (status);
}

juce::String PluginRackControlService::handleCancelPluginScan (const juce::DynamicObject& object,
                                                               const juce::String&) const
{
    if (pluginScanCoordinator == nullptr)
        return makeErrorReply ("Plugin scan coordinator is unavailable");

    const auto status = pluginScanCoordinator->snapshot();
    const auto requestedScanID = object.getProperty ("scan_id").toString().trim();
    if (requestedScanID.isNotEmpty())
        if (auto* statusObject = status.getDynamicObject())
            if (statusObject->getProperty ("scan_id").toString() != requestedScanID)
                return makeErrorReply ("Unknown plugin scan_id: " + requestedScanID);

    return juce::JSON::toString (pluginScanCoordinator->cancel());
}

juce::String PluginRackControlService::handleListPlugins (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;
    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto limit = juce::jmax (0, object.getProperty ("limit").toString().getIntValue());
    auto& knownPluginList = edit->engine.getPluginManager().knownPluginList;
    juce::Array<juce::var> pluginsJson;

    for (const auto& desc : knownPluginList.getTypes())
    {
        if (desc.pluginFormatName != "VST3")
            continue;
        pluginsJson.add (pluginDescriptionToJson (desc));
        if (limit > 0 && pluginsJson.size() >= limit)
            break;
    }

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("source", "knownPluginList");
    response->setProperty ("plugin_count", pluginsJson.size());
    response->setProperty ("plugins", juce::var (pluginsJson));
    response->setProperty ("entries", juce::var (pluginsJson));
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleSearchPlugins (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;
    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto query = object.getProperty ("query").toString().trim();
    const auto limit = juce::jmax (1, object.getProperty ("limit").toString().getIntValue());
    auto& knownPluginList = edit->engine.getPluginManager().knownPluginList;
    juce::Array<juce::var> pluginsJson;

    for (const auto& desc : knownPluginList.getTypes())
    {
        if (desc.pluginFormatName != "VST3")
            continue;
        if (! pluginDescriptionMatchesQuery (desc, query))
            continue;

        pluginsJson.add (pluginDescriptionToJson (desc));
        if (pluginsJson.size() >= limit)
            break;
    }

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("source", "knownPluginList");
    response->setProperty ("query", query);
    response->setProperty ("plugin_count", pluginsJson.size());
    response->setProperty ("plugins", juce::var (pluginsJson));
    response->setProperty ("entries", juce::var (pluginsJson));
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleInstantiatePlugin (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    auto trackID = object.getProperty ("track_id").toString().trim();
    if (trackID.isEmpty())
    {
        const auto trackIndexVar = object.getProperty ("track_index");
        if (trackIndexVar.isInt() || trackIndexVar.isInt64())
        {
            const auto trackIndex = static_cast<int> (trackIndexVar);
            if (auto* legacyTrack = findAudioTrackByIndex (*edit, trackIndex))
                trackID = legacyTrack->itemID.toString();
        }
    }
    if (trackID.isEmpty())
        return makeErrorReply ("instantiate_plugin requires non-empty track_id (or legacy track_index)");

    const auto pluginPath = object.getProperty ("plugin_path").toString().trim();
    const auto pluginIdentifier = object.getProperty ("plugin_identifier").toString().trim();

    if (pluginPath.isEmpty() && pluginIdentifier.isEmpty())
        return makeErrorReply ("instantiate_plugin requires plugin_path or plugin_identifier");

    auto* targetTrack = findTrackByID (*edit, trackID);
    if (targetTrack == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    if (auto* audioTrack = dynamic_cast<te::AudioTrack*> (targetTrack))
        ensureMonitoringPlugins (*audioTrack);

    juce::PluginDescription chosenDesc;
    if (const auto result = resolveExternalPluginDescription (*edit, pluginPath, pluginIdentifier, chosenDesc); result.failed())
        return makeErrorReply (result.getErrorMessage());

    auto plugin = edit->getPluginCache().createNewPlugin (te::ExternalPlugin::xmlTypeName, chosenDesc);

    if (plugin == nullptr)
        return makeErrorReply ("Failed to create plugin instance");

    const auto templateRole = VitPluginTemplateRegistry::inferTemplateRole (*plugin);
    plugin->state.setProperty ("vit_template_role", templateRole, nullptr);

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Instantiate plugin");
    targetTrack->pluginList.insertPlugin (plugin, 0, nullptr);
    targetTrack->flushStateToValueTree();
    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "node_add",
                                                                              "Inserted track plugin " + plugin->getName(),
                                                                              trackID,
                                                                              {},
                                                                              pluginItemIdString (*plugin),
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Plugin inserted but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Plugin instantiated");
    response->setProperty ("track_id", trackID);
    response->setProperty ("plugin_id", pluginItemIdString (*plugin));
    response->setProperty ("plugin_item_id", pluginItemIdString (*plugin));
    response->setProperty ("plugin_name", plugin->getName());
    response->setProperty ("plugin_identifier", chosenDesc.createIdentifierString());
    response->setProperty ("template_role", templateRole);
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleOpenPluginUI (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    auto trackID = object.getProperty ("track_id").toString().trim();
    auto pluginID = object.getProperty ("plugin_id").toString().trim();
    const auto pluginPath = object.getProperty ("plugin_path").toString().trim();
    if (trackID.isEmpty())
    {
        const auto trackIndexVar = object.getProperty ("track_index");
        if (trackIndexVar.isInt() || trackIndexVar.isInt64())
        {
            const auto trackIndex = static_cast<int> (trackIndexVar);
            if (auto* legacyTrack = findAudioTrackByIndex (*edit, trackIndex))
                trackID = legacyTrack->itemID.toString();
        }
    }
    if (trackID.isEmpty() || (pluginID.isEmpty() && pluginPath.isEmpty()))
        return makeErrorReply ("open_plugin_ui requires track_id + plugin_id (legacy: track_index/track_id + plugin_path)");

    auto* targetTrack = findTrackByID (*edit, trackID);
    if (targetTrack == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    te::Plugin* plugin = nullptr;
    if (pluginID.isNotEmpty())
    {
        plugin = findPluginInEdit (*edit, pluginID);

        if (plugin != nullptr && ! pluginBelongsToTrackGraph (*targetTrack, *plugin))
            return makeErrorReply ("Plugin is not on the specified track");
    }
    else
        for (auto* cand : targetTrack->pluginList.getPlugins())
            if (auto* extCand = dynamic_cast<te::ExternalPlugin*> (cand))
                if (extCand->desc.fileOrIdentifier.equalsIgnoreCase (pluginPath)
                    || juce::File (extCand->desc.fileOrIdentifier).getFullPathName().equalsIgnoreCase (juce::File (pluginPath).getFullPathName()))
                {
                    plugin = extCand;
                    pluginID = pluginItemIdString (*extCand);
                    break;
                }
    if (plugin == nullptr)
        return makeErrorReply ("Plugin not found for plugin_id: " + pluginID);

    auto* ext = dynamic_cast<te::ExternalPlugin*> (plugin);
    if (ext == nullptr)
        return makeErrorReply ("Plugin is not an external VST/AU plugin");
    if (! ensureExternalPluginInstanceReady (*edit, *ext, "open_plugin_ui", kPluginOpenUiReadyTimeoutMs))
        return makeErrorReply ("Plugin instance is not ready yet: "
                               + describeExternalPluginLoadState (*edit, *ext));
    if (! ext->getAudioPluginInstance()->hasEditor())
        return makeErrorReply ("Plugin has no editor");

    ext->showWindowExplicitly();

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Plugin UI opened");
    response->setProperty ("track_id", trackID);
    response->setProperty ("plugin_id", pluginID);
    response->setProperty ("plugin_item_id", pluginID);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleGetPluginParameters (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;
    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto trackID = object.getProperty ("track_id").toString().trim();
    const auto pluginID = object.getProperty ("plugin_id").toString().trim();
    if (trackID.isEmpty() || pluginID.isEmpty())
        return makeErrorReply ("get_plugin_parameters requires non-empty track_id and plugin_id");

    auto* targetTrack = findTrackByID (*edit, trackID);
    if (targetTrack == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    auto* plugin = findPluginInEdit (*edit, pluginID);
    if (plugin == nullptr)
        return makeErrorReply ("Plugin not found for plugin_id: " + pluginID);

    if (! pluginBelongsToTrackGraph (*targetTrack, *plugin))
        return makeErrorReply ("Plugin is not on the specified track");

    auto* ext = dynamic_cast<te::ExternalPlugin*> (plugin);
    if (ext == nullptr)
    {
        // Track-level built-in descriptor face (M3-TRACK-PARAM-DESCRIPTOR-1,
        // B-case ruling 2026-10-27): the Volume & Pan plugin (type=volume,
        // mounted on every track per the M3-ENVELOPE-TRACK-SOURCE-1 probe)
        // discloses its resolve-addressable parameters — exactly volume/pan —
        // with the same row schema as external plugin rows. Other built-ins
        // keep the external-only boundary (their params are not on the
        // descriptor face).
        if (plugin->getPluginType() != "volume")
            return makeErrorReply ("Plugin parameters are only available for external plugins");

        const auto storedTrackTemplateRole = plugin->state.getProperty ("vit_template_role").toString().trim().toLowerCase();
        const auto trackTemplateRole = storedTrackTemplateRole.isNotEmpty() ? storedTrackTemplateRole
                                                                           : VitPluginTemplateRegistry::inferTemplateRole (*plugin);
        auto parametersArray = buildTrackLevelParameterDescriptors (*plugin, trackTemplateRole);
        appendBindingTargetPropertiesToParameterDescriptors (parametersArray, *plugin);
        const auto trackSignatureHash = parameterSurfaceSignature (parametersArray);
        appendEnvelopePointCountsToParameterDescriptors (parametersArray, *plugin);
        const auto trackRecommendedGroups = VitPluginGrabber::buildRecommendedGroups (parametersArray);
        const auto trackQuickControls = VitPluginGrabber::buildQuickControls (parametersArray, trackTemplateRole);

        juce::Array<juce::var> bindingTargets;
        for (const auto& parameter : parametersArray)
            if (auto* parameterObject = parameter.getDynamicObject())
                bindingTargets.add (parameterObject->getProperty ("binding_target"));

        juce::Array<juce::var> capabilityTags;
        capabilityTags.add ("get_param");
        if (! trackQuickControls.isEmpty())
            capabilityTags.add ("quick_controls");

        auto trackResponse = std::make_unique<juce::DynamicObject>();
        trackResponse->setProperty ("status", "ok");
        trackResponse->setProperty ("track_id", trackID);
        trackResponse->setProperty ("plugin_id", pluginID);
        trackResponse->setProperty ("plugin_item_id", pluginID);
        trackResponse->setProperty ("template_role", trackTemplateRole);
        trackResponse->setProperty ("supports_param_grabber", true);
        trackResponse->setProperty ("current_param_signature_hash", trackSignatureHash);
        trackResponse->setProperty ("binding_targets", juce::var (bindingTargets));
        trackResponse->setProperty ("recommended_groups", juce::var (trackRecommendedGroups));
        trackResponse->setProperty ("quick_controls", juce::var (trackQuickControls));
        trackResponse->setProperty ("capability_manifest", juce::var (capabilityTags));
        trackResponse->setProperty ("parameters", juce::var (parametersArray));
        return juce::JSON::toString (juce::var (trackResponse.release()));
    }

    if (! ensureExternalPluginInstanceReady (*edit, *ext, "get_plugin_parameters", kPluginOpenUiReadyTimeoutMs))
        return makeErrorReply ("Plugin parameters are only available for instantiated external plugins: "
                               + describeExternalPluginLoadState (*edit, *ext));

    const auto storedTemplateRole = plugin->state.getProperty ("vit_template_role").toString().trim().toLowerCase();
    const auto templateRole = storedTemplateRole.isNotEmpty() ? storedTemplateRole
                                                              : VitPluginTemplateRegistry::inferTemplateRole (*plugin);
    auto parametersArray = VitPluginGrabber::buildParameterDescriptors (*ext, templateRole);
    appendBindingTargetPropertiesToParameterDescriptors (parametersArray, *plugin);
    const auto currentSignatureHash = parameterSurfaceSignature (parametersArray);
    appendEnvelopePointCountsToParameterDescriptors (parametersArray, *plugin);
    const auto recommendedGroups = VitPluginGrabber::buildRecommendedGroups (parametersArray);
    const auto quickControls = VitPluginGrabber::buildQuickControls (parametersArray, templateRole);
    juce::Array<juce::var> bindingTargets;
    for (const auto& parameter : parametersArray)
        if (auto* parameterObject = parameter.getDynamicObject())
            bindingTargets.add (parameterObject->getProperty ("binding_target"));

    juce::Array<juce::var> capabilityTags;
    capabilityTags.add ("open_ui");
    capabilityTags.add ("get_param");
    capabilityTags.add ("template_shell");
    capabilityTags.add ("quick_controls");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("track_id", trackID);
    response->setProperty ("plugin_id", pluginID);
    response->setProperty ("plugin_item_id", pluginID);
    response->setProperty ("template_role", templateRole);
    response->setProperty ("supports_param_grabber", true);
    response->setProperty ("current_param_signature_hash", currentSignatureHash);
    response->setProperty ("binding_targets", juce::var (bindingTargets));
    response->setProperty ("recommended_groups", juce::var (recommendedGroups));
    response->setProperty ("quick_controls", juce::var (quickControls));
    response->setProperty ("control_shell", VitControlShell::buildShellDescriptor (templateRole, recommendedGroups));
    response->setProperty ("capability_manifest", juce::var (capabilityTags));
    response->setProperty ("parameters", juce::var (parametersArray));
    return juce::JSON::toString (juce::var (response.release()));
}

//==============================================================================
// 613-B KERNEL-PLUGIN-STATE-1: get_plugin_state / set_plugin_state - read and
// write the external plugin's state block (not its automatable parameters).
//
// Wire format (lead-verified 2026-12-03 against kernel-written projects): the
// engine plugin node's `state` property is juce::MemoryBlock::toBase64Encoding()
// of the chunk getStateInformation() produces - "<size>." + one char per 6 bits
// LSB-first, alphabet ".A-Za-z0-9+". NOT RFC 4648; fromBase64Encoding without
// the '.' prefix returns false, so the raw engine string is returned and
// expected verbatim with no re-encoding in between.

juce::String PluginRackControlService::handleGetPluginState (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;
    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    // Positioning mirrors get_plugin_parameters (linear plugin list or inside
    // a RackInstance on the track).
    const auto trackID = object.getProperty ("track_id").toString().trim();
    const auto pluginID = object.getProperty ("plugin_id").toString().trim();
    if (trackID.isEmpty() || pluginID.isEmpty())
        return makeErrorReply ("get_plugin_state requires non-empty track_id and plugin_id");

    auto* targetTrack = findTrackByID (*edit, trackID);
    if (targetTrack == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    auto* plugin = findPluginInEdit (*edit, pluginID);
    if (plugin == nullptr)
        return makeErrorReply ("Plugin not found for plugin_id: " + pluginID);

    if (! pluginBelongsToTrackGraph (*targetTrack, *plugin))
        return makeErrorReply ("Plugin is not on the specified track");

    auto* ext = dynamic_cast<te::ExternalPlugin*> (plugin);
    if (ext == nullptr)
        return makeErrorReply ("Plugin state is only available for external plugins");

    if (! ensureExternalPluginInstanceReady (*edit, *ext, "get_plugin_state", kPluginOpenUiReadyTimeoutMs))
        return makeErrorReply ("Plugin state is only available for instantiated external plugins: "
                               + describeExternalPluginLoadState (*edit, *ext));

    // Flush first so the returned block is the same one a project save would
    // write (flushPluginStateToValueTree brackets getStateInformation with
    // suspendProcessing on its own; commands run on the message thread).
    ext->flushPluginStateToValueTree();

    const auto stateBase64 = ext->state.getProperty (te::IDs::state).toString();
    juce::MemoryBlock decoded;
    decoded.fromBase64Encoding (stateBase64);

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("track_id", trackID);
    response->setProperty ("plugin_id", pluginID);
    response->setProperty ("plugin_item_id", pluginID);
    response->setProperty ("state_encoding", "juce-memoryblock-base64");
    response->setProperty ("size_bytes", static_cast<juce::int64> (decoded.getSize()));
    response->setProperty ("state_base64", stateBase64);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleSetPluginState (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;
    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto trackID = object.getProperty ("track_id").toString().trim();
    const auto pluginID = object.getProperty ("plugin_id").toString().trim();
    if (trackID.isEmpty() || pluginID.isEmpty())
        return makeErrorReply ("set_plugin_state requires non-empty track_id and plugin_id");

    auto* targetTrack = findTrackByID (*edit, trackID);
    if (targetTrack == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    auto* plugin = findPluginInEdit (*edit, pluginID);
    if (plugin == nullptr)
        return makeErrorReply ("Plugin not found for plugin_id: " + pluginID);

    if (! pluginBelongsToTrackGraph (*targetTrack, *plugin))
        return makeErrorReply ("Plugin is not on the specified track");

    auto* ext = dynamic_cast<te::ExternalPlugin*> (plugin);
    if (ext == nullptr)
        return makeErrorReply ("Plugin state is only available for external plugins");

    if (! ensureExternalPluginInstanceReady (*edit, *ext, "set_plugin_state", kPluginOpenUiReadyTimeoutMs))
        return makeErrorReply ("Plugin state is only available for instantiated external plugins: "
                               + describeExternalPluginLoadState (*edit, *ext));

    const auto stateBase64 = object.getProperty ("state_base64").toString();
    if (stateBase64.isEmpty())
        return makeErrorReply ("set_plugin_state requires a non-empty state_base64");

    juce::MemoryBlock chunk;
    if (! chunk.fromBase64Encoding (stateBase64) || chunk.getSize() == 0)
        return makeErrorReply ("set_plugin_state state_base64 is not a valid JUCE MemoryBlock base64 "
                               "encoding (expected the engine state property format \"<size>.\" + "
                               "alphabet .A-Za-z0-9+, not RFC 4648)");

    constexpr juce::uint64 maxStateBytes = 16ull * 1024ull * 1024ull; // 16 MiB ceiling
    if (chunk.getSize() > maxStateBytes)
        return makeErrorReply ("set_plugin_state state block exceeds the 16 MiB limit: "
                               + juce::String (static_cast<juce::int64> (chunk.getSize())) + " bytes");

    auto* pi = ext->getAudioPluginInstance();
    if (pi == nullptr)
        return makeErrorReply ("Plugin instance vanished before the state could be applied");

    // Commands run on the JUCE message thread; the suspendProcessing bracket
    // mirrors the engine's own flush/restore paths (the kernel does NOT validate
    // the plugin-internal format - plugins may silently refuse a block).
    pi->suspendProcessing (true);
    pi->setStateInformation (chunk.getData(), static_cast<int> (chunk.getSize()));
    pi->suspendProcessing (false);

    ext->flushPluginStateToValueTree();
    edit->markAsChanged();

    juce::Logger::writeToLog ("VIT_PLUGIN_STATE_SET plugin=" + pluginID
                              + " bytes=" + juce::String (static_cast<juce::int64> (chunk.getSize())));

    // Fail-honest readback: re-fetch exactly like get_plugin_state so callers
    // can detect a plugin that refused the block (size stays the old one).
    ext->flushPluginStateToValueTree();
    juce::MemoryBlock readback;
    readback.fromBase64Encoding (ext->state.getProperty (te::IDs::state).toString());

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("plugin_id", pluginID);
    response->setProperty ("plugin_item_id", pluginID);
    response->setProperty ("bytes_applied", static_cast<juce::int64> (chunk.getSize()));
    response->setProperty ("readback_size_bytes", static_cast<juce::int64> (readback.getSize()));
    return juce::JSON::toString (juce::var (response.release()));
}

//==============================================================================
// VST3-PROGRAM-LIST-1: plugin_list_programs / plugin_set_program — VST3 official
// preset channel (IUnitInfo/IProgramListData), fail-honest.

namespace
{

// Resolve the live VST3 platform component from an ExternalPlugin's wrapped
// AudioPluginInstance. Returns null unless the plugin is a VST3-format external
// with a live instance — non-VST3 platform pointers (AEffect* etc.) must never
// be reinterpreted as Steinberg interfaces.
Steinberg::FUnknown* resolveVst3PlatformComponent (te::ExternalPlugin& ext)
{
    if (! ext.desc.pluginFormatName.equalsIgnoreCase ("VST3"))
        return nullptr;

    auto* instance = ext.getAudioPluginInstance();

    if (instance == nullptr)
        return nullptr;

    JUCE_BEGIN_IGNORE_WARNINGS_GCC_LIKE ("-Wdeprecated-declarations")
    return static_cast<Steinberg::Vst::IComponent*> (instance->getPlatformSpecificData());
    JUCE_END_IGNORE_WARNINGS_GCC_LIKE
}

// 472 run_20261122_200122 观察：六件目标合成器在 IComponent 上对 IUnitInfo 一律
// no_interface——JUCE 封装内部从 component 与 editController 双路查询（Impl
// 3439-3460）。宿主侧镜像该回退：IComponent→IEditController→目标接口。
template <typename T>
T* queryVst3ViaEditController (Steinberg::FUnknown* component, const Steinberg::TUID iid)
{
    if (component == nullptr)
        return nullptr;

    auto* editController = queryVst3Interface<Steinberg::Vst::IEditController> (
        component, INLINE_UID_OF (Steinberg::Vst::IEditController));

    if (editController == nullptr)
        return nullptr;

    auto* result = queryVst3Interface<T> (editController, iid);
    editController->release();
    return result;
}

} // namespace

juce::String PluginRackControlService::handleListPluginPrograms (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto pluginIdStr = object.getProperty ("plugin_id").toString().trim();

    if (pluginIdStr.isEmpty())
        return makeErrorReply ("plugin_list_programs requires a non-empty plugin_id");

    // 472 真栈锚点（run_20261122_191813/192319/192949 楔点定位）：零日志区段逐步入账。
    juce::Logger::writeToLog ("Vst3ProgramList: list begin plugin_id=" + pluginIdStr);
    auto* plugin = findPluginInEdit (*edit, pluginIdStr);

    if (plugin == nullptr)
        return makeErrorReply ("Plugin not found for plugin_id: " + pluginIdStr);

    auto* ext = dynamic_cast<te::ExternalPlugin*> (plugin);

    if (ext == nullptr)
        return makeErrorReply ("Plugin programs are only available for external plugins");

    if (! ext->desc.pluginFormatName.equalsIgnoreCase ("VST3"))
        return makeErrorReply ("plugin_list_programs is only supported for VST3 plugins (format="
                               + ext->desc.pluginFormatName + ")");

    juce::Logger::writeToLog ("Vst3ProgramList: plugin resolved, entering ensure");
    if (! ensureExternalPluginInstanceReady (*edit, *ext, "plugin_list_programs", kPluginOpenUiReadyTimeoutMs))
        return makeErrorReply ("Plugin instance is not ready yet: "
                               + describeExternalPluginLoadState (*edit, *ext));

    juce::Logger::writeToLog ("Vst3ProgramList: ensure passed, resolving platform component");
    auto* component = resolveVst3PlatformComponent (*ext);
    juce::Logger::writeToLog ("Vst3ProgramList: component="
                              + juce::String::toHexString ((juce::int64) (intptr_t) (void*) component)
                              + " querying IUnitInfo");
    auto* unitInfo = queryVst3Interface<Steinberg::Vst::IUnitInfo> (component, INLINE_UID_OF (Steinberg::Vst::IUnitInfo));

    if (unitInfo == nullptr && component != nullptr)
    {
        juce::Logger::writeToLog ("Vst3ProgramList: IUnitInfo no_interface on component, trying edit controller");
        unitInfo = queryVst3ViaEditController<Steinberg::Vst::IUnitInfo> (component, INLINE_UID_OF (Steinberg::Vst::IUnitInfo));
    }

    juce::Logger::writeToLog ("Vst3ProgramList: queryInterface returned, unitInfo="
                              + juce::String::toHexString ((juce::int64) (intptr_t) (void*) unitInfo)
                              + " building snapshot");
    auto snapshot = buildVst3ProgramListSnapshot (unitInfo, ext->getAudioPluginInstance());
    juce::Logger::writeToLog ("Vst3ProgramList: snapshot built, source=" + snapshot.source);

    if (snapshot.unitInfoStatus == "no_interface" && component == nullptr)
        snapshot.unitInfoStatus = "no_platform_data";

    if (unitInfo != nullptr)
        unitInfo->release();

    // UAF fix（472 run 1-4 楔死根因）：toJson() 按值返回的 var 临时对象在分号处析构，
    // 直接取 getDynamicObject() 裸指针=悬垂；必须让 var 存活到序列化完成（沿既有
    // handler 的 release() 安全模式语义）。
    auto responseVar = snapshot.toJson();
    if (auto* response = responseVar.getDynamicObject())
    {
        response->setProperty ("status", "ok");
        response->setProperty ("plugin_id", pluginIdStr);
        response->setProperty ("plugin_item_id", pluginIdStr);
    }
    return juce::JSON::toString (responseVar);
}

juce::String PluginRackControlService::handleSetPluginProgram (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto pluginIdStr = object.getProperty ("plugin_id").toString().trim();
    const auto programIndexVar = object.getProperty ("program_index");
    const auto programListIdVar = object.getProperty ("program_list_id");

    if (pluginIdStr.isEmpty())
        return makeErrorReply ("plugin_set_program requires a non-empty plugin_id");

    if (! (programIndexVar.isInt() || programIndexVar.isInt64()))
        return makeErrorReply ("plugin_set_program requires an integer program_index");

    if (! programListIdVar.isVoid() && ! programListIdVar.isUndefined()
        && ! (programListIdVar.isInt() || programListIdVar.isInt64()))
        return makeErrorReply ("plugin_set_program program_list_id must be an integer when present");

    const auto programIndex = (int) programIndexVar;
    const auto requestedListId = programListIdVar.isVoid() || programListIdVar.isUndefined()
                                     ? Steinberg::Vst::kNoProgramListId
                                     : (Steinberg::Vst::ProgramListID) (int) programListIdVar;

    auto* plugin = findPluginInEdit (*edit, pluginIdStr);

    if (plugin == nullptr)
        return makeErrorReply ("Plugin not found for plugin_id: " + pluginIdStr);

    auto* ext = dynamic_cast<te::ExternalPlugin*> (plugin);

    if (ext == nullptr)
        return makeErrorReply ("Plugin programs are only available for external plugins");

    if (! ext->desc.pluginFormatName.equalsIgnoreCase ("VST3"))
        return makeErrorReply ("plugin_set_program is only supported for VST3 plugins (format="
                               + ext->desc.pluginFormatName + ")");

    if (! ensureExternalPluginInstanceReady (*edit, *ext, "plugin_set_program", kPluginOpenUiReadyTimeoutMs))
        return makeErrorReply ("Plugin instance is not ready yet: "
                               + describeExternalPluginLoadState (*edit, *ext));

    auto* component = resolveVst3PlatformComponent (*ext);
    auto* unitInfo = queryVst3Interface<Steinberg::Vst::IUnitInfo> (component, INLINE_UID_OF (Steinberg::Vst::IUnitInfo));
    auto* programListData = queryVst3Interface<Steinberg::Vst::IProgramListData> (component, INLINE_UID_OF (Steinberg::Vst::IProgramListData));

    // 同 list 面：component 直查失败时经 editController 回退（472 观察的对症路径）。
    if (unitInfo == nullptr && component != nullptr)
        unitInfo = queryVst3ViaEditController<Steinberg::Vst::IUnitInfo> (component, INLINE_UID_OF (Steinberg::Vst::IUnitInfo));
    if (programListData == nullptr && component != nullptr)
        programListData = queryVst3ViaEditController<Steinberg::Vst::IProgramListData> (component, INLINE_UID_OF (Steinberg::Vst::IProgramListData));

    // 显式清单 id 必须真实存在（fail-honest：不静默改写请求的清单）
    if (requestedListId != Steinberg::Vst::kNoProgramListId)
    {
        const auto snapshot = buildVst3ProgramListSnapshot (unitInfo, ext->getAudioPluginInstance());
        bool listExists = false;

        for (const auto& list : snapshot.programLists)
            if (list.id == requestedListId)
            {
                listExists = true;
                break;
            }

        if (! listExists)
        {
            if (unitInfo != nullptr)
                unitInfo->release();
            if (programListData != nullptr)
                programListData->release();

            return makeErrorReply ("program_list_id not found for plugin_id: " + pluginIdStr
                                   + " (program_list_id=" + juce::String ((int) requestedListId) + ")");
        }
    }

    const auto outcome = applyVst3ProgramSelection (programIndex, requestedListId,
                                                    ext->getAudioPluginInstance(),
                                                    programListData, unitInfo);

    if (programListData != nullptr)
        programListData->release();
    if (unitInfo != nullptr)
        unitInfo->release();

    if (! outcome.applied)
        return makeErrorReply ("plugin_set_program failed for plugin_id: " + pluginIdStr
                               + " (" + outcome.error + ")");

    // 程序切换改变了插件状态——与 set_plugin_param 同径 flush，保证工程持久化
    // 与 rack 内嵌场景（RACK-PARAM-PERSIST-FIX-1）都能落盘。
    if (auto* owner = plugin->getOwnerTrack())
        owner->flushStateToValueTree();
    else
        plugin->flushPluginStateToValueTree();

    if (auto* rackType = findRackTypeContainingPlugin (*edit, *plugin))
        rackType->flushStateToValueTree();

    edit->dispatchPendingUpdatesSynchronously();
    edit->getTransport().ensureContextAllocated (true);

    // UAF fix（同上，set 面同型悬垂模式）：var 持活到序列化完成。
    auto responseVar = outcome.toJson();
    if (auto* response = responseVar.getDynamicObject())
    {
        response->setProperty ("status", "ok");
        response->setProperty ("plugin_id", pluginIdStr);
        response->setProperty ("program_index", programIndex);
        response->setProperty ("requested_program_list_id", (int) requestedListId);
    }
    return juce::JSON::toString (responseVar);
}

juce::String PluginRackControlService::handleDeletePlugin (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto trackID = object.getProperty ("track_id").toString().trim();
    const auto pluginItemIdStr = object.getProperty ("plugin_item_id").toString().trim();

    if (trackID.isEmpty())
        return makeErrorReply ("delete_plugin requires track_id");

    if (pluginItemIdStr.isEmpty())
        return makeErrorReply ("delete_plugin requires plugin_item_id");

    auto* track = findTrackByID (*edit, trackID);

    if (track == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    auto* plugin = findPluginInEdit (*edit, pluginItemIdStr);

    if (plugin == nullptr)
        return makeErrorReply ("Plugin not found for plugin_item_id: " + pluginItemIdStr);

    if (! pluginBelongsToTrackGraph (*track, *plugin))
        return makeErrorReply ("Plugin is not on the specified track");

    if (dynamic_cast<te::VolumeAndPanPlugin*> (plugin) != nullptr)
        return makeErrorReply ("Cannot delete built-in volume/pan plugin");

    if (dynamic_cast<te::LevelMeterPlugin*> (plugin) != nullptr)
        return makeErrorReply ("Cannot delete built-in level meter plugin");

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Delete plugin");
    plugin->removeFromParent();
    track->flushStateToValueTree();
    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "node_remove",
                                                                              "Removed track plugin " + pluginItemIdStr,
                                                                              trackID,
                                                                              {},
                                                                              pluginItemIdStr,
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Plugin removed but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Plugin deleted");
    response->setProperty ("track_id", trackID);
    response->setProperty ("plugin_item_id", pluginItemIdStr);
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleMovePlugin (const juce::DynamicObject& object, const juce::String&) const
{
    const auto trackID = object.getProperty ("track_id").toString().trim();
    const auto pluginItemIdStr = object.getProperty ("plugin_item_id").toString().trim();
    const auto newIndexVar = object.getProperty ("new_index");

    if (trackID.isEmpty())
        return makeErrorReply ("move_plugin requires track_id");

    if (pluginItemIdStr.isEmpty())
        return makeErrorReply ("move_plugin requires plugin_item_id");

    if (! newIndexVar.isInt() && ! newIndexVar.isInt64())
        return makeErrorReply ("move_plugin requires integer new_index");

    const int newIndex = static_cast<int> (newIndexVar);
    juce::Logger::writeToLog ("PluginRackControlService: rejected deprecated move_plugin track="
                              + trackID + " plugin=" + pluginItemIdStr + " new_index=" + juce::String (newIndex));
    return makeErrorReply ("move_plugin deprecated in DAG rack mode");
}

juce::String PluginRackControlService::handleRackAddNode (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    if (ensureTrackRackGraphForEdit (*edit))
    {
        edit->dispatchPendingUpdatesSynchronously();
        edit->getTransport().ensureContextAllocated (true);
    }

    const auto trackID = object.getProperty ("track_id").toString().trim();
    const auto rackItemId = object.getProperty ("rack_item_id").toString().trim();
    const auto pluginPath = object.getProperty ("plugin_path").toString().trim();
    const auto pluginIdentifier = object.getProperty ("plugin_identifier").toString().trim();
    const auto xVar = object.getProperty ("x");
    const auto yVar = object.getProperty ("y");
    const auto autoConnectVar = object.getProperty ("auto_connect");

    if (trackID.isEmpty())
        return makeErrorReply ("rack_add_node requires track_id");

    if (pluginPath.isEmpty() && pluginIdentifier.isEmpty())
        return makeErrorReply ("rack_add_node requires plugin_path or plugin_identifier");

    if ((! xVar.isDouble() && ! xVar.isInt() && ! xVar.isInt64())
        || (! yVar.isDouble() && ! yVar.isInt() && ! yVar.isInt64()))
        return makeErrorReply ("rack_add_node requires numeric x and y");

    if (const auto zoneValidation = validateRequestedZoneId (object); zoneValidation.failed())
        return makeErrorReply (zoneValidation.getErrorMessage());

    auto* track = findTrackByID (*edit, trackID);
    if (track == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    if (const auto clipScopeValidation = validateRequestedClipScope (*track, object); clipScopeValidation.failed())
        return makeErrorReply (clipScopeValidation.getErrorMessage());

    auto* rack = findRackInstanceOnTrack (*track, rackItemId);
    if (rack == nullptr || rack->type == nullptr)
        rack = ensureRackInstanceOnTrack (*track);

    if (rack == nullptr || rack->type == nullptr)
        return makeErrorReply ("No rack instance found on the specified track");

    juce::PluginDescription chosenDesc;
    if (const auto result = resolveExternalPluginDescription (*edit, pluginPath, pluginIdentifier, chosenDesc); result.failed())
        return makeErrorReply (result.getErrorMessage());

    auto plugin = edit->getPluginCache().createNewPlugin (te::ExternalPlugin::xmlTypeName, chosenDesc);
    if (plugin == nullptr)
        return makeErrorReply ("Failed to create plugin instance");

    plugin->setProcessingEnabled (true);

    const auto x = static_cast<float> (xVar);
    const auto y = static_cast<float> (yVar);
    const bool autoConnect = autoConnectVar.isBool() ? static_cast<bool> (autoConnectVar) : true;
    const auto zoneId = parseZoneIdOrDefault (object, plugin.get());
    const auto clipScope = parseClipScopeOrDefault (object);
    const auto templateRole = VitPluginTemplateRegistry::inferTemplateRole (*plugin);

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Rack add node");

    if (! rack->type->addPlugin (plugin, { x, y }, autoConnect))
        return makeErrorReply ("Rack rejected plugin insertion");

    bool pluginInstanceReady = false;
    juce::String pluginLoadState;

    if (auto* ext = dynamic_cast<te::ExternalPlugin*> (plugin.get()))
    {
        pluginInstanceReady = ensureExternalPluginInstanceReady (*edit,
                                                                 *ext,
                                                                 "rack_add_node",
                                                                 kPluginRackInsertReadyTimeoutMs);
        pluginLoadState = describeExternalPluginLoadState (*edit, *ext);
    }

	logRackConnections ("rack_add_node after addPlugin auto_connect="
	                    + juce::String (autoConnect ? "true" : "false")
	                    + " plugin=" + plugin->getName(),
	                    *rack->type);

    if (auto pluginInstanceState = findRackPluginInstanceState (*rack->type, plugin->itemID); pluginInstanceState.isValid())
    {
        pluginInstanceState.setProperty ("plugin_identifier", chosenDesc.createIdentifierString(), &undo);
        pluginInstanceState.setProperty ("vit_zone_id", zoneId, &undo);
        pluginInstanceState.setProperty ("vit_clip_scope", clipScope, &undo);
        pluginInstanceState.setProperty ("vit_template_role", templateRole, &undo);
    }

    if (autoConnect && rack->type->getPlugins().size() > 1)
    {
        if (! vitTryChainNewRackPluginSerial (*rack->type, *plugin))
            juce::Logger::writeToLog ("PluginRackControlService: rack_add_node serial auto-chain skipped for "
                                      + plugin->getName()
                                      + " (parallel rack tail, illegal pins, or ambiguous graph)");
		logRackConnections ("rack_add_node after serial-chain plugin=" + plugin->getName(), *rack->type);
    }

    rack->type->flushStateToValueTree();
    track->flushStateToValueTree();
    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "node_add",
                                                                              "Added rack node " + plugin->getName(),
                                                                              trackID,
                                                                              rack->itemID.toString(),
                                                                              pluginItemIdString (*plugin),
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Rack node inserted but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Rack node added");
    response->setProperty ("track_id", trackID);
    response->setProperty ("rack_item_id", rack->itemID.toString());
    response->setProperty ("plugin_id", pluginItemIdString (*plugin));
    response->setProperty ("plugin_item_id", pluginItemIdString (*plugin));
    response->setProperty ("plugin_name", plugin->getName());
    response->setProperty ("plugin_identifier", chosenDesc.createIdentifierString());
    response->setProperty ("zone_id", zoneId);
    response->setProperty ("clip_scope", clipScope);
    response->setProperty ("template_role", templateRole);
    response->setProperty ("plugin_instance_ready", pluginInstanceReady);
    response->setProperty ("plugin_load_state", pluginLoadState);
    response->setProperty ("x", x);
    response->setProperty ("y", y);
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleRackConnectPins (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto trackID = object.getProperty ("track_id").toString().trim();
    const auto rackItemId = object.getProperty ("rack_item_id").toString().trim();
    const auto sourceIdStr = object.getProperty ("source_id").toString().trim();
    const auto destIdStr = object.getProperty ("dest_id").toString().trim();
    const auto sourcePinVar = object.getProperty ("source_pin");
    const auto destPinVar = object.getProperty ("dest_pin");

    if (trackID.isEmpty())
        return makeErrorReply ("rack_connect_pins requires track_id");

    const bool sourceIsRackBusInput = isRackBusInputSourceToken (sourceIdStr);
    const bool destIsRackBusOutput = isRackBusOutputDestToken (destIdStr);

    if (! destIsRackBusOutput && destIdStr.isEmpty())
        return makeErrorReply ("rack_connect_pins requires non-empty dest_id");

    if (sourceIsRackBusInput && destIsRackBusOutput)
        return makeErrorReply ("Cannot connect rack input directly to rack output");

    if ((! sourcePinVar.isInt() && ! sourcePinVar.isInt64())
        || (! destPinVar.isInt() && ! destPinVar.isInt64()))
        return makeErrorReply ("rack_connect_pins requires integer source_pin and dest_pin");

    auto* track = findTrackByID (*edit, trackID);
    if (track == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    auto* rack = findRackInstanceOnTrack (*track, rackItemId);
    if (rack == nullptr || rack->type == nullptr)
        return makeErrorReply ("No rack instance found on the specified track");

    te::EditItemID destId;
    te::Plugin* destPlugin = nullptr;

    if (destIsRackBusOutput)
    {
        destId = {};
    }
    else
    {
        destId = te::EditItemID::fromString (destIdStr);

        if (! destId.isValid())
            return makeErrorReply ("dest_id must be a valid EditItemID string");

        destPlugin = rack->type->getPluginForID (destId);

        if (destPlugin == nullptr)
            return makeErrorReply ("dest_id is not present in the specified rack");
    }

    te::EditItemID sourceId;

    if (sourceIsRackBusInput)
        sourceId = {};
    else
        sourceId = te::EditItemID::fromString (sourceIdStr);

    if (! sourceIsRackBusInput && ! sourceId.isValid())
        return makeErrorReply ("source_id must be a valid EditItemID string, empty, or RACK_INPUT");

    auto* sourcePlugin = sourceIsRackBusInput ? nullptr : rack->type->getPluginForID (sourceId);

    if (! sourceIsRackBusInput && sourcePlugin == nullptr)
        return makeErrorReply ("source_id is not present in the specified rack");

    const int sourcePin = static_cast<int> (sourcePinVar);
    const int destPin = static_cast<int> (destPinVar);
    const bool audioPinGroup = static_cast<bool> (object.getProperty ("audio_pin_group"))
                               && sourcePin >= 1
                               && destPin >= 1;

    VitGraphValidationResult structuralValidation;

    if (sourceIsRackBusInput && ! destIsRackBusOutput)
    {
        structuralValidation.allowed = true;
        structuralValidation.sourceZoneId = "RACK_INPUT";
        structuralValidation.destZoneId = VitGraphValidator::getZoneIdForNode (*rack->type, destId, destPlugin);

        if (structuralValidation.destZoneId == "TOP")
            return makeErrorReply ("Top is mapping-only and cannot participate in rack execution edges");
    }
    else if (! sourceIsRackBusInput && destIsRackBusOutput)
    {
        structuralValidation.allowed = true;
        structuralValidation.sourceZoneId = VitGraphValidator::getZoneIdForNode (*rack->type, sourceId, sourcePlugin);
        structuralValidation.destZoneId = "RACK_OUTPUT";

        if (structuralValidation.sourceZoneId == "TOP")
            return makeErrorReply ("Top is mapping-only and cannot participate in rack execution edges");
    }
    else if (! sourceIsRackBusInput && ! destIsRackBusOutput)
    {
        structuralValidation = VitGraphValidator::validateConnection (*rack->type, sourceId, destId);
    }
    else
    {
        return makeErrorReply ("Invalid rack connection endpoints");
    }

    if (! structuralValidation.allowed)
        return makeErrorReply (structuralValidation.errorMessage);

    if (! sourceIsRackBusInput && ! destIsRackBusOutput)
    {
        if (VitDagChecker::wouldCreateCycle (*rack->type, sourceId, destId))
            return makeErrorReply ("Connection would create a cycle in the rack DAG");
    }

    if (! audioPinGroup && ! rack->type->isConnectionLegal (sourceId, sourcePin, destId, destPin))
        return makeErrorReply ("Rack connection rejected as illegal (likely loop or incompatible pins)");

    const auto adapterAdvice = VitZoneBufferAdapter::describeConnection (sourcePlugin,
                                                                         destPlugin,
                                                                         structuralValidation.sourceZoneId,
                                                                         structuralValidation.destZoneId);
    const auto mergeAdvice = destIsRackBusOutput
                                 ? VitParallelMergeAdvice{}
                                 : VitParallelMergePlanner::analyseDestination (*rack->type, destId, destPlugin, sourceId);

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Rack connect pins");
	const auto effectiveSourceLabel = sourceIsRackBusInput ? juce::String ("RACK_INPUT") : sourceIdStr;
	const auto effectiveDestLabel = destIsRackBusOutput ? juce::String ("RACK_OUTPUT") : destIdStr;
	logRackConnections ("rack_connect_pins before", *rack->type);

    int connectionsChanged = 0;

    if (audioPinGroup)
    {
        connectionsChanged = addLogicalStereoAudioConnections (*rack->type, sourceId, destId);

        if (connectionsChanged <= 0)
            return makeErrorReply ("Failed to add any logical audio rack connections");
    }
    else
    {
        if (! rack->type->addConnection (sourceId, sourcePin, destId, destPin))
            return makeErrorReply ("Failed to add rack connection");

        connectionsChanged = 1;
    }

	logRackConnections ("rack_connect_pins after "
	                    + effectiveSourceLabel + ":" + juce::String (sourcePin)
	                    + "->" + effectiveDestLabel + ":" + juce::String (destPin),
	                    *rack->type);

    rack->type->flushStateToValueTree();
    track->flushStateToValueTree();

    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "edge_add",
                                                                              "Connected rack edge " + effectiveSourceLabel + " -> " + effectiveDestLabel,
                                                                              trackID,
                                                                              rack->itemID.toString(),
                                                                              {},
                                                                              effectiveSourceLabel,
                                                                              effectiveDestLabel });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Rack connection created but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Rack connection added");
    response->setProperty ("track_id", trackID);
    response->setProperty ("rack_item_id", rack->itemID.toString());
    response->setProperty ("source_id", effectiveSourceLabel);
    response->setProperty ("source_pin", sourcePin);
    response->setProperty ("dest_id", effectiveDestLabel);
    response->setProperty ("dest_pin", destPin);
    response->setProperty ("audio_pin_group", audioPinGroup);
    response->setProperty ("connections_changed", connectionsChanged);
    response->setProperty ("source_zone_id", structuralValidation.sourceZoneId);
    response->setProperty ("dest_zone_id", structuralValidation.destZoneId);
    response->setProperty ("buffer_adapter_mode", adapterAdvice.mode);
    response->setProperty ("requires_dummy_audio_padding", adapterAdvice.requiresDummyAudioPadding);
    response->setProperty ("passthrough_midi", adapterAdvice.passthroughMidi);
    response->setProperty ("passthrough_audio", adapterAdvice.passthroughAudio);
    response->setProperty ("incoming_branch_count", mergeAdvice.incomingBranchCount);

    if (adapterAdvice.note.isNotEmpty())
        response->setProperty ("buffer_adapter_note", adapterAdvice.note);

    if (mergeAdvice.requiresAttention)
        response->setProperty ("merge_warning", mergeAdvice.summary);
    appendGraphRevisionProperties (*response, graphSnapshot);

    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleRackRemoveConnection (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto trackID = object.getProperty ("track_id").toString().trim();
    const auto rackItemId = object.getProperty ("rack_item_id").toString().trim();
    const auto sourceIdStr = object.getProperty ("source_id").toString().trim();
    const auto destIdStr = object.getProperty ("dest_id").toString().trim();
    const auto sourcePinVar = object.getProperty ("source_pin");
    const auto destPinVar = object.getProperty ("dest_pin");

    if (trackID.isEmpty())
        return makeErrorReply ("rack_remove_connection requires track_id");

    const bool sourceIsRackBusInput = isRackBusInputSourceToken (sourceIdStr);
    const bool destIsRackBusOutput = isRackBusOutputDestToken (destIdStr);

    if (! destIsRackBusOutput && destIdStr.isEmpty())
        return makeErrorReply ("rack_remove_connection requires non-empty dest_id");

    if ((! sourcePinVar.isInt() && ! sourcePinVar.isInt64())
        || (! destPinVar.isInt() && ! destPinVar.isInt64()))
        return makeErrorReply ("rack_remove_connection requires integer source_pin and dest_pin");

    auto* track = findTrackByID (*edit, trackID);
    if (track == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    auto* rack = findRackInstanceOnTrack (*track, rackItemId);
    if (rack == nullptr || rack->type == nullptr)
        return makeErrorReply ("No rack instance found on the specified track");

    te::EditItemID destId;

    if (destIsRackBusOutput)
        destId = {};
    else
    {
        destId = te::EditItemID::fromString (destIdStr);

        if (! destId.isValid())
            return makeErrorReply ("dest_id must be a valid EditItemID string");

        if (rack->type->getPluginForID (destId) == nullptr)
            return makeErrorReply ("dest_id is not present in the specified rack");
    }

    te::EditItemID sourceId;

    if (sourceIsRackBusInput)
        sourceId = {};
    else
        sourceId = te::EditItemID::fromString (sourceIdStr);

    if (! sourceIsRackBusInput && ! sourceId.isValid())
        return makeErrorReply ("source_id must be a valid EditItemID string, empty, or RACK_INPUT");

    if (! sourceIsRackBusInput && rack->type->getPluginForID (sourceId) == nullptr)
        return makeErrorReply ("source_id is not present in the specified rack");

    const int sourcePin = static_cast<int> (sourcePinVar);
    const int destPin = static_cast<int> (destPinVar);
    const bool audioPinGroup = static_cast<bool> (object.getProperty ("audio_pin_group"))
                               && sourcePin >= 1
                               && destPin >= 1;

    const auto effectiveSourceLabel = sourceIsRackBusInput ? juce::String ("RACK_INPUT") : sourceIdStr;
    const auto effectiveDestLabel = destIsRackBusOutput ? juce::String ("RACK_OUTPUT") : destIdStr;

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Rack remove connection");
	logRackConnections ("rack_remove_connection before", *rack->type);

    int connectionsChanged = 0;

    if (audioPinGroup)
    {
        connectionsChanged = removeLogicalAudioConnections (*rack->type, sourceId, destId);

        if (connectionsChanged <= 0)
            return makeErrorReply ("Rack connection not found");
    }
    else
    {
        if (! rack->type->removeConnection (sourceId, sourcePin, destId, destPin))
            return makeErrorReply ("Rack connection not found");

        connectionsChanged = 1;
    }

	logRackConnections ("rack_remove_connection after "
	                    + effectiveSourceLabel + ":" + juce::String (sourcePin)
	                    + "->" + effectiveDestLabel + ":" + juce::String (destPin),
	                    *rack->type);

    rack->type->flushStateToValueTree();
    track->flushStateToValueTree();
    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "edge_remove",
                                                                              "Removed rack edge " + effectiveSourceLabel + " -> " + effectiveDestLabel,
                                                                              trackID,
                                                                              rack->itemID.toString(),
                                                                              {},
                                                                              effectiveSourceLabel,
                                                                              effectiveDestLabel });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Rack connection removed but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Rack connection removed");
    response->setProperty ("track_id", trackID);
    response->setProperty ("rack_item_id", rack->itemID.toString());
    response->setProperty ("source_id", effectiveSourceLabel);
    response->setProperty ("source_pin", sourcePin);
    response->setProperty ("dest_id", effectiveDestLabel);
    response->setProperty ("dest_pin", destPin);
    response->setProperty ("audio_pin_group", audioPinGroup);
    response->setProperty ("connections_changed", connectionsChanged);
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::handleRackSetNodeClipScope (const juce::DynamicObject& object, const juce::String&) const
{
    auto* edit = getEdit != nullptr ? getEdit() : nullptr;

    if (edit == nullptr)
        return makeErrorReply ("No active edit loaded");

    const auto trackID = object.getProperty ("track_id").toString().trim();
    const auto rackItemId = object.getProperty ("rack_item_id").toString().trim();
    const auto pluginItemIdStr = object.getProperty ("plugin_item_id").toString().trim();

    if (trackID.isEmpty())
        return makeErrorReply ("rack_set_node_clip_scope requires track_id");

    if (pluginItemIdStr.isEmpty())
        return makeErrorReply ("rack_set_node_clip_scope requires plugin_item_id");

    auto* track = findTrackByID (*edit, trackID);
    if (track == nullptr)
        return makeErrorReply ("Track not found for track_id: " + trackID);

    const auto clipScope = VitClipRouteRegistry::normaliseClipScope (object.getProperty ("clip_scope").toString());

    if (clipScope == "debug_global")
        return makeErrorReply ("clip_scope for a node must be track or clip:<clip_id>");

    if (const auto clipValidation = VitClipRouteRegistry::validateClipScope (*track, clipScope); clipValidation.failed())
        return makeErrorReply (clipValidation.getErrorMessage());

    auto* rack = findRackInstanceOnTrack (*track, rackItemId);
    if (rack == nullptr || rack->type == nullptr)
        return makeErrorReply ("No rack instance found on the specified track");

    const auto pluginItemId = te::EditItemID::fromString (pluginItemIdStr);

    if (! pluginItemId.isValid())
        return makeErrorReply ("plugin_item_id must be a valid EditItemID string");

    if (rack->type->getPluginForID (pluginItemId) == nullptr)
        return makeErrorReply ("plugin_item_id is not present in the specified rack");

    auto pluginInstanceState = findRackPluginInstanceState (*rack->type, pluginItemId);

    if (! pluginInstanceState.isValid())
        return makeErrorReply ("Rack plugin instance state not found");

    auto& undo = edit->getUndoManager();
    undo.beginNewTransaction ("Rack set node clip scope");
    pluginInstanceState.setProperty ("vit_clip_scope", clipScope, &undo);

    rack->type->flushStateToValueTree();
    track->flushStateToValueTree();
    const auto graphSnapshot = VitGraphSwapCoordinator::publishGraphChange (*edit,
                                                                            { "rack_clip_scope",
                                                                              "Set rack node clip scope",
                                                                              trackID,
                                                                              rack->itemID.toString(),
                                                                              pluginItemIdStr,
                                                                              {},
                                                                              {} });

    if (saveProject && ! saveProject())
        return makeErrorReply ("Clip scope updated but project save failed");

    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", "ok");
    response->setProperty ("message", "Rack node clip scope updated");
    response->setProperty ("track_id", trackID);
    response->setProperty ("rack_item_id", rack->itemID.toString());
    response->setProperty ("plugin_item_id", pluginItemIdStr);
    response->setProperty ("clip_scope", clipScope);
    appendGraphRevisionProperties (*response, graphSnapshot);
    return juce::JSON::toString (juce::var (response.release()));
}


juce::String PluginRackControlService::makeStatusReply (const juce::String& status, const juce::String& message)
{
    auto response = std::make_unique<juce::DynamicObject>();
    response->setProperty ("status", status);
    response->setProperty ("message", message);
    return juce::JSON::toString (juce::var (response.release()));
}

juce::String PluginRackControlService::makeErrorReply (const juce::String& message)
{
    return makeStatusReply ("error", message);
}

} // namespace vit
