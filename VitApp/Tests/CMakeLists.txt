cmake_minimum_required(VERSION 3.22)
project(VitAuditionPreviewTests VERSION 1.0.0 LANGUAGES C CXX)

enable_testing()

add_executable(VitAuditionPreviewStateTests
    AuditionPreviewStateTests.cpp
    ../Source/Service/AuditionPreviewState.cpp)

target_compile_features(VitAuditionPreviewStateTests PRIVATE cxx_std_20)
target_include_directories(VitAuditionPreviewStateTests PRIVATE ../Source/Service)

# B15: true manual-save semantics — the auto-persist gate that keeps
# agent-governed VSP mutations out of the on-disk working copy.
add_executable(VitWorkingCopyPersistPolicyTests
    WorkingCopyPersistPolicyTests.cpp
    ../Source/Service/VitWorkingCopyPersistPolicy.h)
target_compile_features(VitWorkingCopyPersistPolicyTests PRIVATE cxx_std_20)
target_include_directories(VitWorkingCopyPersistPolicyTests PRIVATE ../Source/Service)

# PORT-A1: publisher-side shm segment interface — platform name policy and
# create/write/unmap/release lifecycle (Win32 mapping semantics / POSIX
# shm_open+ftruncate+mmap). Pure std, no juce/tracktion linkage.
add_executable(VitSharedMemorySegmentTests
    SharedMemorySegmentTests.cpp
    ../Source/Service/SharedMemorySegmentWindows.cpp
    ../Source/Service/SharedMemorySegmentPosix.cpp)
target_compile_features(VitSharedMemorySegmentTests PRIVATE cxx_std_20)
target_include_directories(VitSharedMemorySegmentTests PRIVATE ../Source/Service)

# TIM-KERNEL-DISCLOSE-1: pure disclosure classifiers (plugin load state +
# block-size gate) — header-only, std-only, no juce/tracktion linkage.
add_executable(VitProjectStateDisclosureTests
    ProjectStateDisclosureTests.cpp
    ../Source/Service/PluginLoadState.h)
target_compile_features(VitProjectStateDisclosureTests PRIVATE cxx_std_20)
target_include_directories(VitProjectStateDisclosureTests PRIVATE ../Source/Service)

set(_g4_default_tracktion_engine "${CMAKE_CURRENT_SOURCE_DIR}/../../tracktion_engine")
if(NOT EXISTS "${_g4_default_tracktion_engine}/CMakeLists.txt"
   AND EXISTS "D:/Vit_DAW/tracktion_engine/CMakeLists.txt")
    set(_g4_default_tracktion_engine "D:/Vit_DAW/tracktion_engine")
endif()
set(VIT_TRACKTION_ENGINE_DIR "${_g4_default_tracktion_engine}" CACHE PATH
    "Path to the Tracktion Engine source tree for real audio-plane tests")
if(EXISTS "${VIT_TRACKTION_ENGINE_DIR}/CMakeLists.txt")
    set(TE_ADD_EXAMPLES OFF CACHE BOOL "" FORCE)
    add_subdirectory("${VIT_TRACKTION_ENGINE_DIR}" "${CMAKE_CURRENT_BINARY_DIR}/tracktion_engine")

    juce_add_console_app(VitAuditionPreviewAudioPlaneTests PRODUCT_NAME "VitAuditionPreviewAudioPlaneTests")
    juce_generate_juce_header(VitAuditionPreviewAudioPlaneTests)
    target_sources(VitAuditionPreviewAudioPlaneTests PRIVATE
        AuditionPreviewAudioPlaneTests.cpp
        ../Source/Service/AuditionPreviewAudioPlane.cpp
        ../Source/Service/AuditionPreviewAudioPlane.h
        ../Source/Service/AuditionPreviewService.cpp
        ../Source/Service/AuditionPreviewService.h
        ../Source/Service/AuditionPreviewState.cpp
        ../Source/Service/AuditionPreviewState.h)
    target_compile_features(VitAuditionPreviewAudioPlaneTests PRIVATE cxx_std_20)
    target_include_directories(VitAuditionPreviewAudioPlaneTests PRIVATE ../Source)
    target_compile_definitions(VitAuditionPreviewAudioPlaneTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitAuditionPreviewAudioPlaneTests PRIVATE
        tracktion::tracktion_core
        tracktion::tracktion_engine
        tracktion::tracktion_graph
        juce::juce_audio_utils
        juce::juce_recommended_config_flags)
    add_test(NAME VitAuditionPreviewAudioPlaneTests COMMAND VitAuditionPreviewAudioPlaneTests)

    # KERNEL-RENDER-1: render watchdog tests run the real VitProductionCoordinator
    # (plus its CompressorDualTapEvidence dependency), so they need the same
    # tracktion/juce/libsodium linkage as the kernel target. The sodium bundle
    # mirrors the extraction in the top-level VitApp CMakeLists.
    set(VIT_RENDER_WATCHDOG_SODIUM_ARCHIVE "${CMAKE_CURRENT_SOURCE_DIR}/../third_party/libsodium-1.0.20.tar.gz")
    if(NOT EXISTS "${VIT_RENDER_WATCHDOG_SODIUM_ARCHIVE}")
        message(FATAL_ERROR
            "RenderWatchdogTests: missing libsodium archive. Place libsodium-1.0.20.tar.gz at:\n  ${VIT_RENDER_WATCHDOG_SODIUM_ARCHIVE}")
    endif()
    set(VIT_RENDER_WATCHDOG_SODIUM_EXTRACT_DIR "${CMAKE_CURRENT_BINARY_DIR}/_deps/libsodium_upstream-src")
    set(VIT_RENDER_WATCHDOG_SODIUM_TREE "${VIT_RENDER_WATCHDOG_SODIUM_EXTRACT_DIR}/libsodium-1.0.20")
    if(NOT EXISTS "${VIT_RENDER_WATCHDOG_SODIUM_TREE}/src/libsodium/include/sodium.h")
        file(MAKE_DIRECTORY "${VIT_RENDER_WATCHDOG_SODIUM_EXTRACT_DIR}")
        execute_process(
            COMMAND ${CMAKE_COMMAND} -E tar xzf "${VIT_RENDER_WATCHDOG_SODIUM_ARCHIVE}"
            WORKING_DIRECTORY "${VIT_RENDER_WATCHDOG_SODIUM_EXTRACT_DIR}"
            RESULT_VARIABLE VIT_RENDER_WATCHDOG_SODIUM_RC)
        if(NOT VIT_RENDER_WATCHDOG_SODIUM_RC EQUAL 0)
            message(FATAL_ERROR
                "RenderWatchdogTests: failed to extract libsodium archive (cmake -E tar), code ${VIT_RENDER_WATCHDOG_SODIUM_RC}")
        endif()
    endif()
    set(VIT_LIBSODIUM_ROOT "${VIT_RENDER_WATCHDOG_SODIUM_TREE}" CACHE INTERNAL "")
    add_subdirectory("${CMAKE_CURRENT_SOURCE_DIR}/../cmake/libsodium_bundle"
        "${CMAKE_CURRENT_BINARY_DIR}/libsodium_bundle")

    juce_add_console_app(VitRenderWatchdogTests PRODUCT_NAME "VitRenderWatchdogTests")
    juce_generate_juce_header(VitRenderWatchdogTests)
    target_sources(VitRenderWatchdogTests PRIVATE
        RenderWatchdogTests.cpp
        ../Source/Service/VitProductionCoordinator.cpp
        ../Source/Service/VitProductionCoordinator.h
        ../Source/Service/CompressorDualTapEvidence.cpp
        ../Source/Service/CompressorDualTapEvidence.h
        ../Source/Service/TimefxDualTapEvidence.cpp
        ../Source/Service/TimefxDualTapEvidence.h
        ../Source/Service/RefSchema.cpp
        ../Source/Service/RefSchema.h)
    target_compile_features(VitRenderWatchdogTests PRIVATE cxx_std_20)
    target_include_directories(VitRenderWatchdogTests PRIVATE ../Source)
    target_compile_definitions(VitRenderWatchdogTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitRenderWatchdogTests PRIVATE
        tracktion::tracktion_core
        tracktion::tracktion_engine
        tracktion::tracktion_graph
        juce::juce_audio_utils
        sodium
        juce::juce_recommended_config_flags)
    add_test(NAME VitRenderWatchdogTests COMMAND VitRenderWatchdogTests)

    # FIX-KERNEL-PLUGINLIST-HYGIENE-1: plugin-list hygiene acceptance tests
    # (startup lazy cleanup / user-cancel epilogue / crash-contrast defence).
    # JUCE-only: KnownPluginList + PluginDirectoryScanner, no tracktion linkage.
    juce_add_console_app(VitPluginListHygieneTests PRODUCT_NAME "VitPluginListHygieneTests")
    juce_generate_juce_header(VitPluginListHygieneTests)
    target_sources(VitPluginListHygieneTests PRIVATE
        PluginListHygieneTests.cpp
        ../Source/Service/PluginListHygiene.cpp
        ../Source/Service/PluginListHygiene.h)
    target_compile_features(VitPluginListHygieneTests PRIVATE cxx_std_20)
    target_include_directories(VitPluginListHygieneTests PRIVATE ../Source)
    target_compile_definitions(VitPluginListHygieneTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0 JUCE_PLUGINHOST_VST3=1)
    target_link_libraries(VitPluginListHygieneTests PRIVATE
        juce::juce_audio_processors
        juce::juce_recommended_config_flags)
    add_test(NAME VitPluginListHygieneTests COMMAND VitPluginListHygieneTests)

    # M3-TRACK-PLUGIN-DISCLOSE-1: compact-face track-level plugin disclosure —
    # minimal id/name/type compaction, §11 legacy schema stability (missing
    # plugins => empty array) and JSON wire round trip. JUCE-only: var/JSON,
    # no tracktion linkage.
    juce_add_console_app(VitTrackPluginDisclosureTests PRODUCT_NAME "VitTrackPluginDisclosureTests")
    juce_generate_juce_header(VitTrackPluginDisclosureTests)
    target_sources(VitTrackPluginDisclosureTests PRIVATE
        TrackPluginDisclosureTests.cpp
        ../Source/Service/TrackPluginDisclosure.h)
    target_compile_features(VitTrackPluginDisclosureTests PRIVATE cxx_std_20)
    target_include_directories(VitTrackPluginDisclosureTests PRIVATE ../Source)
    target_compile_definitions(VitTrackPluginDisclosureTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitTrackPluginDisclosureTests PRIVATE
        juce::juce_core
        juce::juce_recommended_config_flags)
    add_test(NAME VitTrackPluginDisclosureTests COMMAND VitTrackPluginDisclosureTests)

    # RACK-PARAM-PERSIST-FIX-1: explicit-parameter override channel — engine
    # wire-format compatibility (writeString/writeFloat pair), upsert
    # replace-or-append semantics, torn-tail tolerance. JUCE-only: no
    # tracktion linkage; engine side pinned via reference streams.
    juce_add_console_app(VitRackParamPersistOverrideTests PRODUCT_NAME "VitRackParamPersistOverrideTests")
    juce_generate_juce_header(VitRackParamPersistOverrideTests)
    target_sources(VitRackParamPersistOverrideTests PRIVATE
        RackParamPersistOverrideTests.cpp
        ../Source/Service/VitPluginParamPersist.h)
    target_compile_features(VitRackParamPersistOverrideTests PRIVATE cxx_std_20)
    target_include_directories(VitRackParamPersistOverrideTests PRIVATE ../Source)
    target_compile_definitions(VitRackParamPersistOverrideTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitRackParamPersistOverrideTests PRIVATE
        juce::juce_core
        juce::juce_data_structures
        juce::juce_recommended_config_flags)
    add_test(NAME VitRackParamPersistOverrideTests COMMAND VitRackParamPersistOverrideTests)

    # L2-2-SEG-1: segmentation primitives v1 — deterministic replay, structural
    # onset/novelty contents, and explicit not_evaluable states. JUCE-only
    # linkage (L3AcousticAnalyzer + AudioFeatureTypes), no tracktion.
    juce_add_console_app(VitSegmentationPrimitivesTests PRODUCT_NAME "VitSegmentationPrimitivesTests")
    juce_generate_juce_header(VitSegmentationPrimitivesTests)
    target_sources(VitSegmentationPrimitivesTests PRIVATE
        SegmentationPrimitivesTests.cpp
        ../Source/Service/L3AcousticAnalyzer.cpp
        ../Source/Service/L3AcousticAnalyzer.h
        ../Source/Service/AudioFeatureTypes.cpp
        ../Source/Service/AudioFeatureTypes.h
        ../Source/Service/RefSchema.cpp
        ../Source/Service/RefSchema.h)
    target_compile_features(VitSegmentationPrimitivesTests PRIVATE cxx_std_20)
    target_include_directories(VitSegmentationPrimitivesTests PRIVATE ../Source)
    target_compile_definitions(VitSegmentationPrimitivesTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitSegmentationPrimitivesTests PRIVATE
        juce::juce_dsp
        juce::juce_audio_utils
        juce::juce_recommended_config_flags)
    add_test(NAME VitSegmentationPrimitivesTests COMMAND VitSegmentationPrimitivesTests)

    # TIM-KERNEL-HYGIENE-1 (Item 2): L3 evidence DC-offset disclosure — signed
    # mean passthrough keys in the feature snapshot and quality evidence block,
    # plus the all_zero interaction. Same JUCE-only linkage as the SEG tests.
    juce_add_console_app(VitL3EvidenceTests PRODUCT_NAME "VitL3EvidenceTests")
    juce_generate_juce_header(VitL3EvidenceTests)
    target_sources(VitL3EvidenceTests PRIVATE
        L3EvidenceTests.cpp
        ../Source/Service/L3AcousticAnalyzer.cpp
        ../Source/Service/L3AcousticAnalyzer.h
        ../Source/Service/AudioFeatureTypes.cpp
        ../Source/Service/AudioFeatureTypes.h
        ../Source/Service/RefSchema.cpp
        ../Source/Service/RefSchema.h)
    target_compile_features(VitL3EvidenceTests PRIVATE cxx_std_20)
    target_include_directories(VitL3EvidenceTests PRIVATE ../Source)
    target_compile_definitions(VitL3EvidenceTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitL3EvidenceTests PRIVATE
        juce::juce_dsp
        juce::juce_audio_utils
        juce::juce_recommended_config_flags)
    add_test(NAME VitL3EvidenceTests COMMAND VitL3EvidenceTests)

    # REFSCHEMA-D1: kernel-side L0 evidence-ref grammar mirror — golden
    # samples against the agent FormatRef semantics, escaping/window units,
    # legacy lock for the suspended D2 sites, and integration through the
    # real L3 analyzer (D3/D4/D5 generation points). Same JUCE-only linkage
    # as the L3 evidence tests.
    juce_add_console_app(VitRefSchemaTests PRODUCT_NAME "VitRefSchemaTests")
    juce_generate_juce_header(VitRefSchemaTests)
    target_sources(VitRefSchemaTests PRIVATE
        RefSchemaTests.cpp
        ../Source/Service/RefSchema.cpp
        ../Source/Service/RefSchema.h
        ../Source/Service/L3AcousticAnalyzer.cpp
        ../Source/Service/L3AcousticAnalyzer.h
        ../Source/Service/AudioFeatureTypes.cpp
        ../Source/Service/AudioFeatureTypes.h)
    target_compile_features(VitRefSchemaTests PRIVATE cxx_std_20)
    target_include_directories(VitRefSchemaTests PRIVATE ../Source)
    target_compile_definitions(VitRefSchemaTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitRefSchemaTests PRIVATE
        juce::juce_dsp
        juce::juce_audio_utils
        juce::juce_recommended_config_flags)
    add_test(NAME VitRefSchemaTests COMMAND VitRefSchemaTests)

    # KERNEL-TIMESIG-1: project time-signature command face — set 2/4 happy
    # path + fail-closed rejections, W01 "N/D" contract-string parse
    # (new_project creation payload), persistence round-trip
    # (set -> saveAs -> reload), and AGENTS §11 legacy compatibility (TIMESIG
    # without meter properties loads 4/4 via engine CachedValue defaults).
    # Tracktion-linked like the SendRoute tests.
    juce_add_console_app(VitTimeSignatureTests PRODUCT_NAME "VitTimeSignatureTests")
    juce_generate_juce_header(VitTimeSignatureTests)
    target_sources(VitTimeSignatureTests PRIVATE
        TimeSignatureTests.cpp
        ../Source/Service/TimeSignatureService.cpp
        ../Source/Service/TimeSignatureService.h)
    target_compile_features(VitTimeSignatureTests PRIVATE cxx_std_20)
    target_include_directories(VitTimeSignatureTests PRIVATE ../Source)
    target_compile_definitions(VitTimeSignatureTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitTimeSignatureTests PRIVATE
        tracktion::tracktion_core
        tracktion::tracktion_engine
        tracktion::tracktion_graph
        juce::juce_audio_utils
        juce::juce_recommended_config_flags)
    add_test(NAME VitTimeSignatureTests COMMAND VitTimeSignatureTests)

    # KERNEL-MATERIAL-AUDITION-1: single-candidate material audition command
    # face — play/stop/status with an optional playback range, bad-file
    # fail-closed negatives, range clip-and-disclose, project-state zero-change
    # (real Edit snapshot equality before/after), and the shared-plane
    # coexistence/mutual-exclusion proof with an A/B audition session.
    juce_add_console_app(VitMaterialAuditionTests PRODUCT_NAME "VitMaterialAuditionTests")
    juce_generate_juce_header(VitMaterialAuditionTests)
    target_sources(VitMaterialAuditionTests PRIVATE
        MaterialAuditionTests.cpp
        ../Source/Service/MaterialAuditionService.cpp
        ../Source/Service/MaterialAuditionService.h
        ../Source/Service/AuditionPreviewAudioPlane.cpp
        ../Source/Service/AuditionPreviewAudioPlane.h
        ../Source/Service/AuditionPreviewState.cpp
        ../Source/Service/AuditionPreviewState.h)
    target_compile_features(VitMaterialAuditionTests PRIVATE cxx_std_20)
    target_include_directories(VitMaterialAuditionTests PRIVATE ../Source)
    target_compile_definitions(VitMaterialAuditionTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitMaterialAuditionTests PRIVATE
        tracktion::tracktion_core
        tracktion::tracktion_engine
        tracktion::tracktion_graph
        juce::juce_audio_utils
        juce::juce_recommended_config_flags)
    add_test(NAME VitMaterialAuditionTests COMMAND VitMaterialAuditionTests)

    # KERNEL-NEWPROJ-NAME-1: creation-time project name — new_project payload
    # parse (absent = legacy behaviour, fail-closed invalid values),
    # persistence round-trip (edit-state property -> saveAs -> reload), and
    # AGENTS §11 legacy compatibility (unnamed projects carry no property).
    # Tracktion-linked like the TimeSignature tests.
    juce_add_console_app(VitProjectNameTests PRODUCT_NAME "VitProjectNameTests")
    juce_generate_juce_header(VitProjectNameTests)
    target_sources(VitProjectNameTests PRIVATE
        ProjectNameTests.cpp
        ../Source/Service/ProjectNamePayload.h)
    target_compile_features(VitProjectNameTests PRIVATE cxx_std_20)
    target_include_directories(VitProjectNameTests PRIVATE ../Source)
    target_compile_definitions(VitProjectNameTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitProjectNameTests PRIVATE
        tracktion::tracktion_core
        tracktion::tracktion_engine
        tracktion::tracktion_graph
        juce::juce_audio_utils
        juce::juce_recommended_config_flags)
    add_test(NAME VitProjectNameTests COMMAND VitProjectNameTests)

    # KERNEL-SENDROUTE-IMPL-1: send/return inter-track routing — command face
    # (5 commands, bus allocator, anti-loop gates, auto-create transaction,
    # fail-open compatibility) plus the five audio legs inherited from the
    # AuxMultiReturnProbe evidence. Tracktion-linked like the watchdog tests.
    juce_add_console_app(VitSendRouteTests PRODUCT_NAME "VitSendRouteTests")
    juce_generate_juce_header(VitSendRouteTests)
    target_sources(VitSendRouteTests PRIVATE
        SendRouteTests.cpp
        ../Source/Service/SendRouteService.cpp
        ../Source/Service/SendRouteService.h)
    target_compile_features(VitSendRouteTests PRIVATE cxx_std_20)
    target_include_directories(VitSendRouteTests PRIVATE ../Source)
    target_compile_definitions(VitSendRouteTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitSendRouteTests PRIVATE
        tracktion::tracktion_core
        tracktion::tracktion_engine
        tracktion::tracktion_graph
        juce::juce_audio_utils
        juce::juce_recommended_config_flags)
    add_test(NAME VitSendRouteTests COMMAND VitSendRouteTests)

    # FIX-MASTERVOL-CALIBRATION-1: project templates must carry the -3.0 dB
    # master volume *fader position* (0.6376281516), not the legacy 1.0 (+6.0 dB)
    # value. JUCE-core-only linkage: the test parses the embedded templates, the
    # on-disk startup project and the committed existing project, and checks the
    # fader-position -> dB mapping pinned by KERNEL-RENDERGAIN-1(132).
    juce_add_console_app(VitMasterVolumeCalibrationTests PRODUCT_NAME "VitMasterVolumeCalibrationTests")
    juce_generate_juce_header(VitMasterVolumeCalibrationTests)
    target_sources(VitMasterVolumeCalibrationTests PRIVATE
        MasterVolumeCalibrationTests.cpp)
    target_compile_features(VitMasterVolumeCalibrationTests PRIVATE cxx_std_20)
    target_include_directories(VitMasterVolumeCalibrationTests PRIVATE ../Source/Core)
    target_compile_definitions(VitMasterVolumeCalibrationTests PRIVATE
        JUCE_USE_CURL=0
        JUCE_WEB_BROWSER=0
        VIT_TEST_VITAPP_SOURCE_DIR="${CMAKE_CURRENT_SOURCE_DIR}/.."
        VIT_TEST_REPO_ROOT="${CMAKE_CURRENT_SOURCE_DIR}/../..")
    target_link_libraries(VitMasterVolumeCalibrationTests PRIVATE
        juce::juce_core
        juce::juce_recommended_config_flags)
    add_test(NAME VitMasterVolumeCalibrationTests COMMAND VitMasterVolumeCalibrationTests)

    # REC-ISOLATION-CONFIGDIR-1: device-run user-config isolation —
    # resolveConfigDirectory() env two-state contract (VIT_DAW_USER_CONFIG_DIR
    # set -> exact per-run directory with on-demand creation + recents
    # round-trip; unset/blank -> byte-for-byte legacy fail-open
    # %APPDATA%/Vit-DAW) plus the user-file zero-drift attestation. JUCE-core
    # -only linkage; runtime state confined to an OS temp directory, the real
    # user config file is only hashed.
    juce_add_console_app(VitGlobalProjectConfigTests PRODUCT_NAME "VitGlobalProjectConfigTests")
    juce_generate_juce_header(VitGlobalProjectConfigTests)
    target_sources(VitGlobalProjectConfigTests PRIVATE
        GlobalProjectConfigTests.cpp
        ../Source/Core/VitGlobalProjectConfig.cpp
        ../Source/Core/VitGlobalProjectConfig.h)
    target_compile_features(VitGlobalProjectConfigTests PRIVATE cxx_std_20)
    target_include_directories(VitGlobalProjectConfigTests PRIVATE ../Source/Core)
    target_compile_definitions(VitGlobalProjectConfigTests PRIVATE
        JUCE_USE_CURL=0
        JUCE_WEB_BROWSER=0)
    target_link_libraries(VitGlobalProjectConfigTests PRIVATE
        juce::juce_core
        juce::juce_recommended_config_flags)
    add_test(NAME VitGlobalProjectConfigTests COMMAND VitGlobalProjectConfigTests)

    # VST3-PROGRAM-LIST-1: VST3 official preset channel — IUnitInfo program
    # list enumeration + program selection contract tests (honest-empty default
    # semantics, wrapper-face fallback, program-list-data selection with
    # readback, legacy parameter-face discipline). JUCE-only linkage like the
    # hygiene tests; VST3 SDK pluginterfaces used header-only (INLINE_UID_OF
    # constexpr TUIDs, no coreiids.cpp).
    set(VIT_TESTS_VST3_SDK_DIR "${VIT_TRACKTION_ENGINE_DIR}/modules/juce/modules/juce_audio_processors_headless/format_types/VST3_SDK")
    juce_add_console_app(VitVst3ProgramListTests PRODUCT_NAME "VitVst3ProgramListTests")
    juce_generate_juce_header(VitVst3ProgramListTests)
    target_sources(VitVst3ProgramListTests PRIVATE
        Vst3ProgramListTests.cpp
        ../Source/Service/Vst3ProgramList.cpp
        ../Source/Service/Vst3ProgramList.h)
    target_compile_features(VitVst3ProgramListTests PRIVATE cxx_std_20)
    target_include_directories(VitVst3ProgramListTests PRIVATE
        ../Source/Service
        "${VIT_TESTS_VST3_SDK_DIR}")
    target_compile_definitions(VitVst3ProgramListTests PRIVATE JUCE_USE_CURL=0 JUCE_WEB_BROWSER=0)
    target_link_libraries(VitVst3ProgramListTests PRIVATE
        juce::juce_audio_processors
        juce::juce_recommended_config_flags)
    add_test(NAME VitVst3ProgramListTests COMMAND VitVst3ProgramListTests)

    # KERNEL-CLICK-DISCLOSE-1: get_project_state music_context disclosure —
    # click_track_enabled two-state acceptance through the real dispatcher
    # face (real Engine + real test Edit + real JSON reply parse). The
    # music_context block lives inside the dispatcher's anonymous namespace,
    # so the test drives the public handleGetProjectState entry and therefore
    # links the dispatcher's closure (VitApp service/core sources minus the
    # headless host layer: Main / VitHeadlessService / ZmqGateway / ZmqLogger
    # are not referenced from CommandDispatcher.cpp). sodium is required by
    # TransportAudioService / the dual-tap evidence TUs; the VST3 SDK include
    # and juce_audio_processors are required by GenerationShellService's
    # host-side probe headers.
    juce_add_console_app(VitMusicContextDisclosureTests PRODUCT_NAME "VitMusicContextDisclosureTests")
    juce_generate_juce_header(VitMusicContextDisclosureTests)
    set(VIT_MUSICCONTEXT_TESTS_CLOSURE_SOURCES
        MusicContextDisclosureTests.cpp
        ../Source/Service/CommandDispatcher.cpp
        ../Source/Service/AuditionPreviewService.cpp
        ../Source/Service/AuditionPreviewAudioPlane.cpp
        ../Source/Service/AuditionPreviewState.cpp
        ../Source/Service/ClipService.cpp
        ../Source/Service/MaterialAuditionService.cpp
        ../Source/Service/GeneratedAssetService.cpp
        ../Source/Service/GenerationShellService.cpp
        ../Source/Service/ImportService.cpp
        ../Source/Service/JobEventService.cpp
        ../Source/Service/MidiService.cpp
        ../Source/Service/ProjectAudioSettingsService.cpp
        ../Source/Service/ProjectMarkerService.cpp
        ../Source/Service/ProjectService.cpp
        ../Source/Service/PluginRackControlService.cpp
        ../Source/Service/PluginListHygiene.cpp
        ../Source/Service/SendRouteService.cpp
        ../Source/Service/TimeSignatureService.cpp
        ../Source/Service/TrackGroupService.cpp
        ../Source/Service/TrackService.cpp
        ../Source/Service/TransportAudioService.cpp
        ../Source/Service/VitProductionCoordinator.cpp
        ../Source/Service/CompressorDualTapEvidence.cpp
        ../Source/Service/TimefxDualTapEvidence.cpp
        ../Source/Service/RefSchema.cpp
        ../Source/Service/VspKernelReference.cpp
        ../Source/Service/TiledSpectrogramBaker.cpp
        ../Source/Service/WaveformEnvelopeBaker.cpp
        ../Source/Service/AudioFeatureService.cpp
        ../Source/Service/AudioFeatureTypes.cpp
        ../Source/Service/L3AcousticAnalyzer.cpp
        ../Source/Service/Vst3ProgramList.cpp
        ../Source/Service/SharedMemorySegmentWindows.cpp
        ../Source/Core/VitAsyncGhostPolicy.cpp
        ../Source/Core/VitAIGCJobRuntime.cpp
        ../Source/Core/VitAudioInjectorNode.cpp
        ../Source/Core/VitBridgeNode.cpp
        ../Source/Core/VitWarpBridgeNode.cpp
        ../Source/Core/VitProbeNode.cpp
        ../Source/Core/VitMacroNode.cpp
        ../Source/Core/VitEngineDevice.cpp
        ../Source/Core/VitEngineBehaviour.cpp
        ../Source/Core/VitClipRouteRegistry.cpp
        ../Source/Core/VitDagChecker.cpp
        ../Source/Core/VitGraphValidator.cpp
        ../Source/Core/VitGraphTrace.cpp
        ../Source/Core/VitParallelMergePlanner.cpp
        ../Source/Core/VitNodeRegistry.cpp
        ../Source/Core/VitNodeCapabilityManifest.cpp
        ../Source/Core/VitNodeProfiler.cpp
        ../Source/Core/VitControlShell.cpp
        ../Source/Core/VitMediaPoolManager.cpp
        ../Source/Core/VitParamBinding.cpp
        ../Source/Core/VitParamLinkGraph.cpp
        ../Source/Core/VitGraphSwapCoordinator.cpp
        ../Source/Core/VitGraphRevisionLedger.cpp
        ../Source/Core/VitDeltaProbe.cpp
        ../Source/Core/VitEncryptionCore.cpp
        ../Source/Core/VitProjectFile.cpp
        ../Source/Core/VitPortablePropertyStorage.cpp
        ../Source/Core/VitPluginUIBehaviour.cpp
        ../Source/Core/VitPluginGrabber.cpp
        ../Source/Core/VitPluginTemplateRegistry.cpp
        ../Source/Core/VitProjectHealthCheck.cpp
        ../Source/Core/VitTakeHistoryStack.cpp
        ../Source/Core/VitZoneBufferAdapter.cpp
        ../Source/Core/VitConnectorPluginSpec.cpp
        ../Source/Core/VitKernelUtils.cpp
        ../Source/Core/VitParamSurface.cpp
        ../Source/Core/VitGlobalProjectConfig.cpp)
    target_sources(VitMusicContextDisclosureTests PRIVATE ${VIT_MUSICCONTEXT_TESTS_CLOSURE_SOURCES})
    target_compile_features(VitMusicContextDisclosureTests PRIVATE cxx_std_20)
    target_include_directories(VitMusicContextDisclosureTests PRIVATE
        ../Source
        "${VIT_TESTS_VST3_SDK_DIR}")
    target_compile_definitions(VitMusicContextDisclosureTests PRIVATE
        JUCE_USE_CURL=0
        JUCE_WEB_BROWSER=0
        JUCE_PLUGINHOST_VST3=1
        JUCE_MODAL_LOOPS_PERMITTED=1
        JUCE_STRICT_REFCOUNTEDPOINTER=1
        SODIUM_STATIC)
    target_link_libraries(VitMusicContextDisclosureTests PRIVATE
        tracktion::tracktion_core
        tracktion::tracktion_engine
        tracktion::tracktion_graph
        juce::juce_audio_utils
        juce::juce_audio_processors
        juce::juce_dsp
        sodium
        juce::juce_recommended_config_flags)
    add_test(NAME VitMusicContextDisclosureTests COMMAND VitMusicContextDisclosureTests)
else()
    message(FATAL_ERROR
        "Tracktion Engine not found. Set -DVIT_TRACKTION_ENGINE_DIR=<path> to a populated Tracktion Engine checkout.")
endif()

if(MSVC)
    target_compile_options(VitAuditionPreviewStateTests PRIVATE /W4 /permissive-)
    target_compile_options(VitWorkingCopyPersistPolicyTests PRIVATE /W4 /permissive-)
    target_compile_options(VitSharedMemorySegmentTests PRIVATE /W4 /permissive-)
    target_compile_options(VitProjectStateDisclosureTests PRIVATE /W4 /permissive-)
    if(TARGET VitAuditionPreviewAudioPlaneTests)
        target_compile_options(VitAuditionPreviewAudioPlaneTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitRenderWatchdogTests)
        target_compile_options(VitRenderWatchdogTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitPluginListHygieneTests)
        target_compile_options(VitPluginListHygieneTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitSegmentationPrimitivesTests)
        target_compile_options(VitSegmentationPrimitivesTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitL3EvidenceTests)
        target_compile_options(VitL3EvidenceTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitRefSchemaTests)
        target_compile_options(VitRefSchemaTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitSendRouteTests)
        target_compile_options(VitSendRouteTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitTimeSignatureTests)
        target_compile_options(VitTimeSignatureTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitMaterialAuditionTests)
        target_compile_options(VitMaterialAuditionTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitProjectNameTests)
        target_compile_options(VitProjectNameTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitMasterVolumeCalibrationTests)
        target_compile_options(VitMasterVolumeCalibrationTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitGlobalProjectConfigTests)
        target_compile_options(VitGlobalProjectConfigTests PRIVATE /W4 /permissive-)
    endif()
    if(TARGET VitVst3ProgramListTests)
        target_compile_options(VitVst3ProgramListTests PRIVATE /W4 /permissive-)
    endif()
else()
    target_compile_options(VitAuditionPreviewStateTests PRIVATE -Wall -Wextra -Wpedantic)
    target_compile_options(VitWorkingCopyPersistPolicyTests PRIVATE -Wall -Wextra -Wpedantic)
    target_compile_options(VitSharedMemorySegmentTests PRIVATE -Wall -Wextra -Wpedantic)
    target_compile_options(VitProjectStateDisclosureTests PRIVATE -Wall -Wextra -Wpedantic)
    if(TARGET VitAuditionPreviewAudioPlaneTests)
        target_compile_options(VitAuditionPreviewAudioPlaneTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitRenderWatchdogTests)
        target_compile_options(VitRenderWatchdogTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitPluginListHygieneTests)
        target_compile_options(VitPluginListHygieneTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitSegmentationPrimitivesTests)
        target_compile_options(VitSegmentationPrimitivesTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitL3EvidenceTests)
        target_compile_options(VitL3EvidenceTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitRefSchemaTests)
        target_compile_options(VitRefSchemaTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitSendRouteTests)
        target_compile_options(VitSendRouteTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitTimeSignatureTests)
        target_compile_options(VitTimeSignatureTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitMaterialAuditionTests)
        target_compile_options(VitMaterialAuditionTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitMasterVolumeCalibrationTests)
        target_compile_options(VitMasterVolumeCalibrationTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitGlobalProjectConfigTests)
        target_compile_options(VitGlobalProjectConfigTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
    if(TARGET VitVst3ProgramListTests)
        target_compile_options(VitVst3ProgramListTests PRIVATE -Wall -Wextra -Wpedantic)
    endif()
endif()

add_test(NAME VitAuditionPreviewStateTests COMMAND VitAuditionPreviewStateTests)
add_test(NAME VitWorkingCopyPersistPolicyTests COMMAND VitWorkingCopyPersistPolicyTests)
add_test(NAME VitSharedMemorySegmentTests COMMAND VitSharedMemorySegmentTests)
add_test(NAME VitProjectStateDisclosureTests COMMAND VitProjectStateDisclosureTests)
