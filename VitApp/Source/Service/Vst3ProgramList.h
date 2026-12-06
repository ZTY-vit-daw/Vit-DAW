//------------------------------------------------------------------------
// Vst3ProgramList — VST3-PROGRAM-LIST-1（池序 470）
//
// VST3 官方预设通道的内核侧纯逻辑层：
//   · IUnitInfo program list 枚举（units → program lists → program names），
//     供 plugin_list_programs 命令输出「名称/索引/program list id」清单。
//   · 程序切换：①JUCE 封装面（AudioProcessor::setCurrentProgram，仅当插件
//     暴露 kIsProgramChange 参数——headless 封装 syncProgramNames 的产物）；
//     ②IProgramListData get→set 数据路（无参数化 program list 插件的规范
//     正路）；③IUnitInfo::setUnitProgramData 兜底。全部带回读确认。
//   · fail-honest：无 IUnitInfo / 无程序面 = 诚实空清单与诚实失败，不编造。
//
// 勘察定性（2026-11-22，零栈）：headless 封装（juce_VST3PluginFormatImpl.h）
// 持有 IUnitInfo/IProgramListData 指针并在初始化时消费（syncProgramNames），
// 但公共面仅暴露 getIComponentPtr/getPreset/setPreset 与 AudioProcessor
// programs 面；且封装 programs 面只在存在 kIsProgramChange 参数时填充——
// 对「无该参数但 IUnitInfo 完整」的插件（FabFilter/Waves 形态）封装面为空。
// 因此 VitApp 侧经 getPlatformSpecificData()→queryInterface(IUnitInfo) 主动
// 查询（GenerationShellService 先例，INLINE_UID_OF 免 coreiids.cpp 链接）。
// engine 子模块零改动。
//------------------------------------------------------------------------
#pragma once

#include <JuceHeader.h>

// VST3 接口头（header-only 使用；iid 经 INLINE_UID_OF 取 constexpr TUID，
// 不引入 coreiids.cpp 链接依赖——JUCE 模块内已编译副本不跨模块导出复用）
#include "pluginterfaces/base/funknown.h"
#include "pluginterfaces/base/ibstream.h"
#include "pluginterfaces/vst/ivstcomponent.h"
#include "pluginterfaces/vst/ivsteditcontroller.h"
#include "pluginterfaces/vst/ivstunits.h"

#include <cstdint>

namespace vit
{

//==============================================================================
// Snapshot（plugin_list_programs 的数据面）

struct Vst3ProgramEntry
{
    int index = 0;                                        // 清单内程序索引
    juce::String name;                                    // IUnitInfo::getProgramName
    Steinberg::Vst::ProgramListID programListId = Steinberg::Vst::kNoProgramListId;
};

struct Vst3ProgramListEntry
{
    Steinberg::Vst::ProgramListID id = Steinberg::Vst::kNoProgramListId;
    juce::String name;                                    // ProgramListInfo::name
    int programCount = 0;
};

struct Vst3ProgramListSnapshot
{
    // IUnitInfo 查询结果（诚实标注，不把 no_interface 升级成空成功以外的语义）
    bool unitInfoAvailable = false;
    juce::String unitInfoStatus;   // "iunitinfo" | "no_interface" | "no_platform_data"

    // JUCE 封装面（kIsProgramChange 参数派生；无该参数的插件=0——诚实值）
    int wrapperProgramCount = 0;

    // 综合来源："iunitinfo" | "wrapper_program_face" | "none"
    juce::String source;

    juce::Array<Vst3ProgramListEntry> programLists;
    juce::Array<Vst3ProgramEntry> programs;   // 跨清单展平（带 program_list_id）

    Vst3ProgramListSnapshot() : source ("none") {}

    // 稳定 wire 契约（新增字段只增不改；缺省语义=空清单/source "none"）
    juce::var toJson() const;
};

// 枚举 IUnitInfo（可为 nullptr=诚实空）+ 封装面程序数（processor 可为 nullptr；
// JUCE programs 面 API 非 const，故参数为非 const 指针）。
Vst3ProgramListSnapshot buildVst3ProgramListSnapshot (Steinberg::Vst::IUnitInfo* unitInfo,
                                                      juce::AudioProcessor* processor);

//==============================================================================
// 程序切换（plugin_set_program 的数据面）

struct Vst3ProgramApplyOutcome
{
    bool applied = false;
    juce::String method;   // "wrapper_program_face" | "program_list_data"
    juce::String error;    // 非空 = 诚实失败原因（applied=false）

    int wrapperReadbackProgram = -1;      // AudioProcessor::getCurrentProgram 回读
    bool wrapperReadbackConfirmed = false;
    bool dataReadbackAvailable = false;   // 数据面回读是否可执行
    bool dataReadbackMatched = false;     // 回读 blob 与写入 blob 字节一致

    juce::var toJson() const;
};

// 选择规则（fail-honest，逐级尝试并如实回执）：
//   1. programListId 显式有效（>=0）→ 数据面：IProgramListData get→set（回读字节比对）；
//      无 IProgramListData（或 getProgramData 失败）= 诚实失败（setUnitProgramData 的
//      数据源规范上仍取自 IProgramListData，无从构造即不可用）。
//   2. programListId 缺省（kNoProgramListId）→ 封装面可用（getNumPrograms()>0）先走
//      setCurrentProgram+getCurrentProgram 回读；否则取第一个非空 IUnitInfo 清单走数据面。
Vst3ProgramApplyOutcome applyVst3ProgramSelection (int programIndex,
                                                   Steinberg::Vst::ProgramListID programListId,
                                                   juce::AudioProcessor* processor,
                                                   Steinberg::Vst::IProgramListData* programListData,
                                                   Steinberg::Vst::IUnitInfo* unitInfo);

//==============================================================================
// COM 查询助手（GenerationShellService::probeShell 的 INLINE_UID_OF 模式）。
// iid 必须由调用点经 INLINE_UID_OF(完整类型名) 提供（## token 粘贴不能在
// 模板参数上展开）。返回 nullptr = 对象未实现该接口（查询失败时已 release）。
// 成功时调用方持有引用，用毕须 release。
inline void* queryVst3InterfaceRaw (Steinberg::FUnknown* object, const Steinberg::TUID iid)
{
    if (object == nullptr)
        return nullptr;

    void* ptr = nullptr;
    if (object->queryInterface (iid, &ptr) != Steinberg::kResultOk || ptr == nullptr)
        return nullptr;

    return ptr;
}

template <typename T>
T* queryVst3Interface (Steinberg::FUnknown* object, const Steinberg::TUID iid)
{
    return static_cast<T*> (queryVst3InterfaceRaw (object, iid));
}

//==============================================================================
// 最小 IBStream（自有内存缓冲；避免链接 SDK memorystream.cpp）。
// 支持只追加写（getProgramData 输出）与顺序读（setProgramData 输入）+ seek/tell。
class Vst3BufferStream final : public Steinberg::IBStream
{
public:
    Vst3BufferStream() = default;
    explicit Vst3BufferStream (juce::MemoryBlock data) : buffer (std::move (data)) {}

    Steinberg::tresult PLUGIN_API read (void* dst, Steinberg::int32 numBytes, Steinberg::int32* bytesRead) override;
    Steinberg::tresult PLUGIN_API write (void* src, Steinberg::int32 numBytes, Steinberg::int32* bytesWritten) override;
    Steinberg::tresult PLUGIN_API seek (Steinberg::int64 pos, Steinberg::int32 mode, Steinberg::int64* result) override;
    Steinberg::tresult PLUGIN_API tell (Steinberg::int64* result) override;

    Steinberg::uint32 PLUGIN_API addRef() override   { return ++refCount; }
    Steinberg::uint32 PLUGIN_API release() override  { const auto r = --refCount; if (r == 0) delete this; return r; }
    Steinberg::tresult PLUGIN_API queryInterface (const Steinberg::TUID iid, void** obj) override;

    const juce::MemoryBlock& getBuffer() const { return buffer; }

private:
    std::atomic<Steinberg::uint32> refCount { 1 };
    juce::MemoryBlock buffer;
    std::atomic<Steinberg::int64> position { 0 };
};

// String128 (char16_t[128]) → juce::String（juce_VST3Common.h 同款转换语义）
juce::String vst3StringToJuce (const Steinberg::Vst::TChar* text);

} // namespace vit
