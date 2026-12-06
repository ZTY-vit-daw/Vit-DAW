//------------------------------------------------------------------------
// Vst3ProgramList — VST3-PROGRAM-LIST-1 实现体（纯逻辑，零 engine 依赖）
//------------------------------------------------------------------------
#include "Vst3ProgramList.h"

#include <atomic>
#include <cstring>

namespace vit
{

//==============================================================================
juce::String vst3StringToJuce (const Steinberg::Vst::TChar* text)
{
    if (text == nullptr)
        return {};

    return juce::String (juce::CharPointer_UTF16 (reinterpret_cast<const juce::CharPointer_UTF16::CharType*> (text)));
}

//==============================================================================
Vst3ProgramListSnapshot buildVst3ProgramListSnapshot (Steinberg::Vst::IUnitInfo* unitInfo,
                                                      juce::AudioProcessor* processor)
{
    Vst3ProgramListSnapshot snapshot;

    if (processor != nullptr)
        snapshot.wrapperProgramCount = processor->getNumPrograms();

    if (unitInfo != nullptr)
    {
        snapshot.unitInfoAvailable = true;
        snapshot.unitInfoStatus = "iunitinfo";

        const auto listCount = unitInfo->getProgramListCount();
        // 472 真栈锚点：枚举入口与逐清单入账（楔点定位 run_20261122_192949 后补）。
        juce::Logger::writeToLog ("Vst3ProgramList: enumerate begin listCount=" + juce::String (listCount)
                                  + " wrapperProgramCount=" + juce::String (snapshot.wrapperProgramCount));

        for (Steinberg::int32 listIndex = 0; listIndex < listCount; ++listIndex)
        {
            Steinberg::Vst::ProgramListInfo info {};

            if (unitInfo->getProgramListInfo (listIndex, info) != Steinberg::kResultOk)
                continue;

            Vst3ProgramListEntry listRow;
            listRow.id = info.id;
            listRow.name = vst3StringToJuce (info.name);
            listRow.programCount = info.programCount;
            snapshot.programLists.add (listRow);
            juce::Logger::writeToLog ("Vst3ProgramList: list[" + juce::String (listIndex) + "] id="
                                      + juce::String ((int) info.id) + " name=\"" + listRow.name
                                      + "\" programCount=" + juce::String (info.programCount));

            for (Steinberg::int32 programIndex = 0; programIndex < info.programCount; ++programIndex)
            {
                Steinberg::Vst::String128 name {};

                if (unitInfo->getProgramName (info.id, programIndex, name) != Steinberg::kResultOk)
                    continue;

                Vst3ProgramEntry entry;
                entry.index = (int) programIndex;
                entry.name = vst3StringToJuce (name);
                entry.programListId = info.id;
                snapshot.programs.add (entry);
            }
        }
    }
    else
    {
        snapshot.unitInfoStatus = "no_interface";
    }

    // 来源裁定：IUnitInfo 非空程序优先（规范主路），其次封装面，否则诚实 none。
    if (snapshot.programs.size() > 0)
    {
        juce::Logger::writeToLog ("Vst3ProgramList: enumerate done programs=" + juce::String (snapshot.programs.size()));
        snapshot.source = "iunitinfo";
    }
    else if (snapshot.wrapperProgramCount > 0)
        snapshot.source = "wrapper_program_face";
    else
        snapshot.source = "none";

    return snapshot;
}

juce::var Vst3ProgramListSnapshot::toJson() const
{
    auto* object = new juce::DynamicObject();
    object->setProperty ("unit_info_available", unitInfoAvailable);
    object->setProperty ("unit_info_status", unitInfoStatus);
    object->setProperty ("wrapper_program_count", wrapperProgramCount);
    object->setProperty ("source", source);

    juce::Array<juce::var> listsJson;

    for (const auto& list : programLists)
    {
        auto* listObject = new juce::DynamicObject();
        listObject->setProperty ("program_list_id", (int) list.id);
        listObject->setProperty ("name", list.name);
        listObject->setProperty ("program_count", list.programCount);
        listsJson.add (juce::var (listObject));
    }

    object->setProperty ("program_lists", juce::var (listsJson));

    juce::Array<juce::var> programsJson;

    for (const auto& program : programs)
    {
        auto* programObject = new juce::DynamicObject();
        programObject->setProperty ("index", program.index);
        programObject->setProperty ("name", program.name);
        programObject->setProperty ("program_list_id", (int) program.programListId);
        programsJson.add (juce::var (programObject));
    }

    object->setProperty ("program_count", (int) programs.size());
    object->setProperty ("programs", juce::var (programsJson));
    return juce::var (object);
}

//==============================================================================
namespace
{

Steinberg::Vst::ProgramListID firstPopulatedProgramListId (const Vst3ProgramListSnapshot& snapshot)
{
    for (const auto& list : snapshot.programLists)
        if (list.programCount > 0)
            return list.id;

    return Steinberg::Vst::kNoProgramListId;
}

bool readProgramData (Steinberg::Vst::IProgramListData* programListData,
                      Steinberg::Vst::ProgramListID listId,
                      int programIndex,
                      juce::MemoryBlock& dataOut)
{
    if (programListData == nullptr)
        return false;

    Vst3BufferStream stream;
    const auto getResult = programListData->getProgramData (listId, (Steinberg::int32) programIndex, &stream);

    if (getResult != Steinberg::kResultOk)
        return false;

    dataOut = stream.getBuffer();
    return true;
}

} // namespace

Vst3ProgramApplyOutcome applyVst3ProgramSelection (int programIndex,
                                                    Steinberg::Vst::ProgramListID programListId,
                                                    juce::AudioProcessor* processor,
                                                    Steinberg::Vst::IProgramListData* programListData,
                                                    Steinberg::Vst::IUnitInfo* unitInfo)
{
    Vst3ProgramApplyOutcome outcome;

    if (programIndex < 0)
    {
        outcome.error = "program_index must be a non-negative integer";
        return outcome;
    }

    const bool explicitList = programListId != Steinberg::Vst::kNoProgramListId;

    //--------------------------------------------------------------------
    // 路一：数据面（显式清单 id，或封装面不可用时的 IUnitInfo 缺省清单）
    //--------------------------------------------------------------------
    Steinberg::Vst::ProgramListID targetListId = programListId;

    if (! explicitList)
    {
        const auto wrapperAvailable = processor != nullptr && processor->getNumPrograms() > 0;

        if (wrapperAvailable)
        {
            if (programIndex >= processor->getNumPrograms())
            {
                outcome.error = "program_index out of range for wrapper program face (count="
                                + juce::String (processor->getNumPrograms()) + ")";
                return outcome;
            }

            processor->setCurrentProgram (programIndex);
            outcome.wrapperReadbackProgram = processor->getCurrentProgram();
            outcome.wrapperReadbackConfirmed = (outcome.wrapperReadbackProgram == programIndex);
            outcome.applied = outcome.wrapperReadbackConfirmed;
            outcome.method = "wrapper_program_face";

            if (! outcome.applied)
                outcome.error = "wrapper program face readback mismatch (expected "
                                + juce::String (programIndex) + ", read "
                                + juce::String (outcome.wrapperReadbackProgram) + ")";

            return outcome;
        }

        targetListId = firstPopulatedProgramListId (buildVst3ProgramListSnapshot (unitInfo, processor));

        if (targetListId == Steinberg::Vst::kNoProgramListId)
        {
            outcome.error = "plugin exposes no program list (no IUnitInfo programs, no wrapper program face)";
            return outcome;
        }
    }

    //--------------------------------------------------------------------
    // 数据面：IProgramListData get → set，回读字节比对
    //--------------------------------------------------------------------
    juce::MemoryBlock programData;

    if (! readProgramData (programListData, targetListId, programIndex, programData))
    {
        // 兜底：无 IProgramListData（或不支持该清单）时无法构造数据流——
        // setUnitProgramData 需要 host 提供数据，数据源缺失=诚实失败。
        outcome.error = "program data unavailable for program_list_id="
                        + juce::String ((int) targetListId)
                        + " (IProgramListData missing or getProgramData failed)";
        return outcome;
    }

    {
        Vst3BufferStream writeStream (programData);

        // 数据面切换统一走 IProgramListData（get→set）。IUnitInfo::setUnitProgramData
        // 的数据源规范上仍是 host 持有的 program data（经 IProgramListData 获取），
        // 无 IProgramListData 时无从构造数据流，已在 readProgramData 处诚实失败。
        const auto setResult = programListData->setProgramData (targetListId,
                                                                (Steinberg::int32) programIndex,
                                                                &writeStream);

        if (setResult != Steinberg::kResultOk)
        {
            outcome.error = "setProgramData failed (kResult=" + juce::String ((int) setResult) + ")";
            return outcome;
        }

        outcome.method = "program_list_data";
        outcome.applied = true;
    }

    // 回读：重新 get 并与写入数据字节比对（读不出=回读不可用，如实标注）
    juce::MemoryBlock readbackData;

    if (readProgramData (programListData, targetListId, programIndex, readbackData))
    {
        outcome.dataReadbackAvailable = true;
        outcome.dataReadbackMatched = (readbackData == programData);
    }

    return outcome;
}

juce::var Vst3ProgramApplyOutcome::toJson() const
{
    auto* object = new juce::DynamicObject();
    object->setProperty ("applied", applied);
    object->setProperty ("method", method);
    object->setProperty ("error", error);
    object->setProperty ("wrapper_readback_program", wrapperReadbackProgram);
    object->setProperty ("wrapper_readback_confirmed", wrapperReadbackConfirmed);
    object->setProperty ("data_readback_available", dataReadbackAvailable);
    object->setProperty ("data_readback_matched", dataReadbackMatched);
    return juce::var (object);
}

//==============================================================================
Steinberg::tresult PLUGIN_API Vst3BufferStream::read (void* dst, Steinberg::int32 numBytes, Steinberg::int32* bytesRead)
{
    if (dst == nullptr || numBytes < 0)
        return Steinberg::kInvalidArgument;

    const auto pos = position.load (std::memory_order_relaxed);
    const auto available = (Steinberg::int64) buffer.getSize() - pos;

    if (available <= 0)
    {
        if (bytesRead != nullptr)
            *bytesRead = 0;
        return Steinberg::kResultFalse;
    }

    const auto toRead = (Steinberg::int32) juce::jmin<Steinberg::int64> (numBytes, available);
    std::memcpy (dst, static_cast<const char*> (buffer.getData()) + pos, (size_t) toRead);
    position.store (pos + toRead, std::memory_order_relaxed);

    if (bytesRead != nullptr)
        *bytesRead = toRead;

    return Steinberg::kResultOk;
}

Steinberg::tresult PLUGIN_API Vst3BufferStream::write (void* src, Steinberg::int32 numBytes, Steinberg::int32* bytesWritten)
{
    if (src == nullptr || numBytes < 0)
        return Steinberg::kInvalidArgument;

    if (numBytes == 0)
    {
        if (bytesWritten != nullptr)
            *bytesWritten = 0;
        return Steinberg::kResultOk;
    }

    const auto pos = position.load (std::memory_order_relaxed);

    if (pos < (Steinberg::int64) buffer.getSize())
        buffer.removeSection ((size_t) pos, (size_t) ((Steinberg::int64) buffer.getSize() - pos));

    buffer.append (src, (size_t) numBytes);
    position.store (pos + numBytes, std::memory_order_relaxed);

    if (bytesWritten != nullptr)
        *bytesWritten = numBytes;

    return Steinberg::kResultOk;
}

Steinberg::tresult PLUGIN_API Vst3BufferStream::seek (Steinberg::int64 pos, Steinberg::int32 mode, Steinberg::int64* result)
{
    Steinberg::int64 target = pos;

    if (mode == Steinberg::IBStream::kIBSeekCur)
        target = position.load (std::memory_order_relaxed) + pos;
    else if (mode == Steinberg::IBStream::kIBSeekEnd)
        target = (Steinberg::int64) buffer.getSize() + pos;
    // kIBSeekSet: target = pos (已在初值)

    if (target < 0)
        return Steinberg::kInvalidArgument;

    position.store (target, std::memory_order_relaxed);

    if (result != nullptr)
        *result = target;

    return Steinberg::kResultOk;
}

Steinberg::tresult PLUGIN_API Vst3BufferStream::tell (Steinberg::int64* result)
{
    if (result == nullptr)
        return Steinberg::kInvalidArgument;

    *result = position.load (std::memory_order_relaxed);
    return Steinberg::kResultOk;
}

Steinberg::tresult PLUGIN_API Vst3BufferStream::queryInterface (const Steinberg::TUID iid, void** obj)
{
    if (obj == nullptr)
        return Steinberg::kInvalidArgument;

    if (std::memcmp (iid, INLINE_UID_OF (Steinberg::IBStream), sizeof (Steinberg::TUID)) == 0)
    {
        addRef();
        *obj = static_cast<Steinberg::IBStream*> (this);
        return Steinberg::kResultOk;
    }

    if (std::memcmp (iid, INLINE_UID_OF (Steinberg::FUnknown), sizeof (Steinberg::TUID)) == 0)
    {
        addRef();
        *obj = static_cast<Steinberg::FUnknown*> (this);
        return Steinberg::kResultOk;
    }

    *obj = nullptr;
    return Steinberg::kNoInterface;
}

} // namespace vit
