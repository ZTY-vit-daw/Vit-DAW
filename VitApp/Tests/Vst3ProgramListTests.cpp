// VST3-PROGRAM-LIST-1 contract tests for Vst3ProgramList (pure logic face).
//
// T1 honest-empty default semantics: no IUnitInfo and no wrapper program face
//    => empty program list, source "none", unit_info_status "no_interface",
//    and a complete JSON wire contract (empty arrays, not missing keys).
// T2 fake IUnitInfo enumeration: root unit program lists enumerate with
//    name/index/program_list_id; multiple lists stay distinct.
// T3 wrapper program face fallback: AudioProcessor programs (kIsProgramChange
//    derived) surface when IUnitInfo is absent; source "wrapper_program_face".
// T4 queryInterface helper: FUnknown-based interface query resolves the fake
//    implementation and honestly fails (nullptr) for unsupported interfaces.
// T5 program selection, wrapper face: setCurrentProgram + getCurrentProgram
//    readback confirmation; out-of-range index = honest failure.
// T6 program selection, program list data face: IProgramListData get->set with
//    byte-equal readback; explicit unknown program_list_id rejected honestly.
// T7 program selection, no channels at all: honest failure, never fabricated.
// T8 Vst3BufferStream: append-write / sequential-read / seek / tell semantics.
// T9 legacy-state discipline: the data-face selection never touches the
//    parameter face (no setCurrentProgram call) so no parameter override
//    state is introduced for pre-existing projects.

#include "../Source/Service/Vst3ProgramList.h"

#include <atomic>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <map>
#include <vector>

#define VIT_CHECK(expression) \
    ((expression) ? void() : vitFailCheck (__FILE__, __LINE__, #expression))

namespace
{

[[noreturn]] void vitFailCheck (const char* file, int line, const char* expression)
{
    std::fprintf (stderr, "%s:%d: check failed: %s\n", file, line, expression);
    std::_Exit (134);
}

void copyToVst3String128 (Steinberg::Vst::String128 destination, const juce::String& source)
{
    auto utf16 = source.toUTF16();
    int index = 0;

    while (index < 127 && *utf16 != 0)
    {
        destination[index] = (Steinberg::Vst::TChar) *utf16;
        ++utf16;
        ++index;
    }

    destination[index] = 0;
}

//==============================================================================
// Fake VST3 objects (minimal FUnknown-correct implementations, no SDK .cpp)

class FakeUnitInfo final : public Steinberg::Vst::IUnitInfo
{
public:
    struct ListData
    {
        Steinberg::Vst::ProgramListID id;
        juce::String name;
        juce::StringArray programNames;
    };

    explicit FakeUnitInfo (juce::Array<ListData> listsIn) : lists (std::move (listsIn)) {}

    //~ FUnknown
    Steinberg::tresult PLUGIN_API queryInterface (const Steinberg::TUID iid, void** obj) override
    {
        if (std::memcmp (iid, INLINE_UID_OF (Steinberg::Vst::IUnitInfo), sizeof (Steinberg::TUID)) == 0)
        {
            addRef();
            *obj = static_cast<Steinberg::Vst::IUnitInfo*> (this);
            return Steinberg::kResultOk;
        }

        *obj = nullptr;
        return Steinberg::kNoInterface;
    }

    Steinberg::uint32 PLUGIN_API addRef() override  { return ++refCount; }
    Steinberg::uint32 PLUGIN_API release() override { const auto r = --refCount; return r; }

    //~ IUnitInfo
    Steinberg::int32 PLUGIN_API getUnitCount() override { return 1; }

    Steinberg::tresult PLUGIN_API getUnitInfo (Steinberg::int32 unitIndex, Steinberg::Vst::UnitInfo& info) override
    {
        if (unitIndex != 0)
            return Steinberg::kResultFalse;

        info.id = Steinberg::Vst::kRootUnitId;
        info.parentUnitId = Steinberg::Vst::kNoParentUnitId;
        info.programListId = Steinberg::Vst::kNoProgramListId;
        copyToVst3String128 (info.name, "Root");
        return Steinberg::kResultOk;
    }

    Steinberg::int32 PLUGIN_API getProgramListCount() override { return (Steinberg::int32) lists.size(); }

    Steinberg::tresult PLUGIN_API getProgramListInfo (Steinberg::int32 listIndex,
                                                      Steinberg::Vst::ProgramListInfo& info) override
    {
        if (listIndex < 0 || listIndex >= (Steinberg::int32) lists.size())
            return Steinberg::kResultFalse;

        const auto& list = lists[(int) listIndex];
        info.id = list.id;
        info.programCount = (Steinberg::int32) list.programNames.size();
        copyToVst3String128 (info.name, list.name);
        return Steinberg::kResultOk;
    }

    Steinberg::tresult PLUGIN_API getProgramName (Steinberg::Vst::ProgramListID listId,
                                                  Steinberg::int32 programIndex,
                                                  Steinberg::Vst::String128 name) override
    {
        for (const auto& list : lists)
        {
            if (list.id != listId)
                continue;

            if (programIndex < 0 || programIndex >= list.programNames.size())
                return Steinberg::kResultFalse;

            copyToVst3String128 (name, list.programNames[(int) programIndex]);
            return Steinberg::kResultOk;
        }

        return Steinberg::kResultFalse;
    }

    Steinberg::tresult PLUGIN_API getProgramInfo (Steinberg::Vst::ProgramListID, Steinberg::int32,
                                                  Steinberg::Vst::CString, Steinberg::Vst::String128) override
    {
        return Steinberg::kNotImplemented;
    }

    Steinberg::tresult PLUGIN_API hasProgramPitchNames (Steinberg::Vst::ProgramListID, Steinberg::int32) override
    {
        return Steinberg::kResultFalse;
    }

    Steinberg::tresult PLUGIN_API getProgramPitchName (Steinberg::Vst::ProgramListID, Steinberg::int32,
                                                       Steinberg::int16, Steinberg::Vst::String128) override
    {
        return Steinberg::kNotImplemented;
    }

    Steinberg::Vst::UnitID PLUGIN_API getSelectedUnit() override { return Steinberg::Vst::kRootUnitId; }

    Steinberg::tresult PLUGIN_API selectUnit (Steinberg::Vst::UnitID) override { return Steinberg::kResultOk; }

    Steinberg::tresult PLUGIN_API getUnitByBus (Steinberg::Vst::MediaType, Steinberg::Vst::BusDirection,
                                                Steinberg::int32, Steinberg::int32,
                                                Steinberg::Vst::UnitID& unitId) override
    {
        unitId = Steinberg::Vst::kRootUnitId;
        return Steinberg::kResultFalse;
    }

    Steinberg::tresult PLUGIN_API setUnitProgramData (Steinberg::int32, Steinberg::int32,
                                                      Steinberg::IBStream*) override
    {
        return Steinberg::kNotImplemented;
    }

private:
    std::atomic<Steinberg::uint32> refCount { 1 };
    juce::Array<ListData> lists;
};

class FakeProgramListData final : public Steinberg::Vst::IProgramListData
{
public:
    explicit FakeProgramListData (std::map<int, juce::MemoryBlock> programsIn)
        : programs (std::move (programsIn)) {}

    int setProgramDataCallCount = 0;
    int lastSetProgramIndex = -1;

    //~ FUnknown
    Steinberg::tresult PLUGIN_API queryInterface (const Steinberg::TUID iid, void** obj) override
    {
        if (std::memcmp (iid, INLINE_UID_OF (Steinberg::Vst::IProgramListData), sizeof (Steinberg::TUID)) == 0)
        {
            addRef();
            *obj = static_cast<Steinberg::Vst::IProgramListData*> (this);
            return Steinberg::kResultOk;
        }

        *obj = nullptr;
        return Steinberg::kNoInterface;
    }

    Steinberg::uint32 PLUGIN_API addRef() override  { return ++refCount; }
    Steinberg::uint32 PLUGIN_API release() override { const auto r = --refCount; return r; }

    //~ IProgramListData
    Steinberg::tresult PLUGIN_API programDataSupported (Steinberg::Vst::ProgramListID) override
    {
        return Steinberg::kResultTrue;
    }

    Steinberg::tresult PLUGIN_API getProgramData (Steinberg::Vst::ProgramListID listId,
                                                  Steinberg::int32 programIndex,
                                                  Steinberg::IBStream* data) override
    {
        if (listId != kFakeListId || data == nullptr)
            return Steinberg::kResultFalse;

        const auto found = programs.find ((int) programIndex);

        if (found == programs.end())
            return Steinberg::kResultFalse;

        Steinberg::int64 seekResult = 0;
        data->seek (0, Steinberg::IBStream::kIBSeekSet, &seekResult);
        Steinberg::int32 written = 0;
        const auto writeResult = data->write (const_cast<void*> (found->second.getData()),
                                              (Steinberg::int32) found->second.getSize(), &written);

        return writeResult == Steinberg::kResultOk && written == (Steinberg::int32) found->second.getSize()
                   ? Steinberg::kResultOk
                   : Steinberg::kResultFalse;
    }

    Steinberg::tresult PLUGIN_API setProgramData (Steinberg::Vst::ProgramListID listId,
                                                  Steinberg::int32 programIndex,
                                                  Steinberg::IBStream* data) override
    {
        if (listId != kFakeListId || data == nullptr)
            return Steinberg::kResultFalse;

        Steinberg::int64 seekResult = 0;
        data->seek (0, Steinberg::IBStream::kIBSeekSet, &seekResult);

        juce::MemoryBlock readback;
        std::vector<char> chunk (256);
        Steinberg::int32 bytesRead = 0;

        while (data->read (chunk.data(), (Steinberg::int32) chunk.size(), &bytesRead) == Steinberg::kResultOk
               && bytesRead > 0)
        {
            readback.append (chunk.data(), (size_t) bytesRead);

            if (bytesRead < (Steinberg::int32) chunk.size())
                break;
        }

        programs[(int) programIndex] = readback;
        ++setProgramDataCallCount;
        lastSetProgramIndex = (int) programIndex;
        return Steinberg::kResultOk;
    }

    static constexpr Steinberg::Vst::ProgramListID kFakeListId = 4242;

private:
    std::atomic<Steinberg::uint32> refCount { 1 };
    std::map<int, juce::MemoryBlock> programs;
};

//==============================================================================
// Fake AudioProcessor exposing the JUCE programs face (what the headless VST3
// wrapper derives from a kIsProgramChange parameter).

class FakeProgramProcessor final : public juce::AudioProcessor
{
public:
    FakeProgramProcessor() : AudioProcessor (BusesProperties()) {}

    const juce::String getName() const override { return "FakeProgramProcessor"; }
    void prepareToPlay (double, int) override {}
    void releaseResources() override {}
    void processBlock (juce::AudioBuffer<float>&, juce::MidiBuffer&) override {}
    using AudioProcessor::processBlock;
    double getTailLengthSeconds() const override { return 0.0; }
    bool acceptsMidi() const override { return false; }
    bool producesMidi() const override { return false; }
    juce::AudioProcessorEditor* createEditor() override { return nullptr; }
    bool hasEditor() const override { return false; }
    int getNumPrograms() override { return numPrograms; }
    int getCurrentProgram() override { return currentProgram; }
    void setCurrentProgram (int index) override
    {
        ++setCurrentProgramCallCount;

        if (index >= 0 && index < numPrograms)
            currentProgram = index;
    }
    const juce::String getProgramName (int index) override { return "wrapper-prog-" + juce::String (index); }
    void changeProgramName (int, const juce::String&) override {}
    void getStateInformation (juce::MemoryBlock&) override {}
    void setStateInformation (const void*, int) override {}

    int numPrograms = 0;
    int currentProgram = 0;
    int setCurrentProgramCallCount = 0;
};

//==============================================================================
juce::Array<FakeUnitInfo::ListData> makeFakeLists()
{
    juce::Array<FakeUnitInfo::ListData> lists;
    FakeUnitInfo::ListData first;
    first.id = 100;
    first.name = "Factory Presets";
    first.programNames.add ("Init");
    first.programNames.add ("Warm Keys");
    first.programNames.add ("Bright Lead");
    lists.add (first);
    FakeUnitInfo::ListData second;
    second.id = 200;
    second.name = "User Bank";
    second.programNames.add ("User A");
    lists.add (second);
    return lists;
}

void runHonestEmptyTest()
{
    const auto snapshot = vit::buildVst3ProgramListSnapshot (nullptr, nullptr);

    VIT_CHECK (! snapshot.unitInfoAvailable);
    VIT_CHECK (snapshot.unitInfoStatus == "no_interface");
    VIT_CHECK (snapshot.wrapperProgramCount == 0);
    VIT_CHECK (snapshot.source == "none");
    VIT_CHECK (snapshot.programs.size() == 0);
    VIT_CHECK (snapshot.programLists.size() == 0);

    const auto json = snapshot.toJson();
    const auto* object = json.getDynamicObject();
    VIT_CHECK (object != nullptr);
    // fail-honest 空清单：字段齐全、数组为空——不是缺键
    VIT_CHECK (object->hasProperty ("program_count") && (int) object->getProperty ("program_count") == 0);
    VIT_CHECK (object->getProperty ("programs").isArray() && object->getProperty ("programs").getArray()->isEmpty());
    VIT_CHECK (object->getProperty ("program_lists").isArray() && object->getProperty ("program_lists").getArray()->isEmpty());
    VIT_CHECK (object->getProperty ("source").toString() == "none");
    VIT_CHECK ((bool) object->getProperty ("unit_info_available") == false);
    VIT_CHECK (object->getProperty ("unit_info_status").toString() == "no_interface");
    VIT_CHECK ((int) object->getProperty ("wrapper_program_count") == 0);

    // wire round trip
    const auto reparsed = juce::JSON::parse (juce::JSON::toString (json));
    VIT_CHECK (! reparsed.isVoid());
    VIT_CHECK ((int) reparsed["program_count"] == 0);
}

void runIUnitInfoEnumerationTest()
{
    FakeUnitInfo unitInfo (makeFakeLists());
    const auto snapshot = vit::buildVst3ProgramListSnapshot (&unitInfo, nullptr);

    VIT_CHECK (snapshot.unitInfoAvailable);
    VIT_CHECK (snapshot.unitInfoStatus == "iunitinfo");
    VIT_CHECK (snapshot.source == "iunitinfo");
    VIT_CHECK (snapshot.programLists.size() == 2);
    VIT_CHECK (snapshot.programLists[0].id == 100);
    VIT_CHECK (snapshot.programLists[0].name == "Factory Presets");
    VIT_CHECK (snapshot.programLists[0].programCount == 3);
    VIT_CHECK (snapshot.programLists[1].id == 200);
    VIT_CHECK (snapshot.programLists[1].programCount == 1);

    VIT_CHECK (snapshot.programs.size() == 4);
    VIT_CHECK (snapshot.programs[0].index == 0);
    VIT_CHECK (snapshot.programs[0].name == "Init");
    VIT_CHECK (snapshot.programs[0].programListId == 100);
    VIT_CHECK (snapshot.programs[1].name == "Warm Keys");
    VIT_CHECK (snapshot.programs[1].programListId == 100);
    VIT_CHECK (snapshot.programs[2].name == "Bright Lead");
    VIT_CHECK (snapshot.programs[3].name == "User A");
    VIT_CHECK (snapshot.programs[3].programListId == 200);

    const auto json = snapshot.toJson();
    VIT_CHECK ((int) json.getProperty ("program_count", 0) == 4);
    const auto* firstProgram = json.getProperty ("programs", juce::var()).getArray()->getFirst().getDynamicObject();
    VIT_CHECK (firstProgram->getProperty ("name").toString() == "Init");
    VIT_CHECK ((int) firstProgram->getProperty ("index") == 0);
    VIT_CHECK ((int) firstProgram->getProperty ("program_list_id") == 100);
}

void runWrapperFaceFallbackTest()
{
    FakeProgramProcessor processor;
    processor.numPrograms = 2;

    const auto snapshot = vit::buildVst3ProgramListSnapshot (nullptr, &processor);

    VIT_CHECK (! snapshot.unitInfoAvailable);
    VIT_CHECK (snapshot.wrapperProgramCount == 2);
    VIT_CHECK (snapshot.source == "wrapper_program_face");
    VIT_CHECK (snapshot.programs.size() == 0);   // 名称面来自 IUnitInfo，封装面只报数量
}

void runQueryInterfaceTest()
{
    FakeUnitInfo unitInfo (makeFakeLists());

    auto* resolved = vit::queryVst3Interface<Steinberg::Vst::IUnitInfo> (&unitInfo, INLINE_UID_OF (Steinberg::Vst::IUnitInfo));
    VIT_CHECK (resolved == &unitInfo);
    resolved->release();

    // IProgramListData 未实现（FakeUnitInfo 只实现 IUnitInfo）→ 诚实 nullptr
    auto* missing = vit::queryVst3Interface<Steinberg::Vst::IProgramListData> (&unitInfo, INLINE_UID_OF (Steinberg::Vst::IProgramListData));
    VIT_CHECK (missing == nullptr);

    VIT_CHECK (vit::queryVst3Interface<Steinberg::Vst::IUnitInfo> (nullptr, INLINE_UID_OF (Steinberg::Vst::IUnitInfo)) == nullptr);
}

void runWrapperSelectionTest()
{
    FakeProgramProcessor processor;
    processor.numPrograms = 3;

    auto outcome = vit::applyVst3ProgramSelection (2, Steinberg::Vst::kNoProgramListId, &processor, nullptr, nullptr);
    VIT_CHECK (outcome.applied);
    VIT_CHECK (outcome.method == "wrapper_program_face");
    VIT_CHECK (outcome.wrapperReadbackProgram == 2);
    VIT_CHECK (outcome.wrapperReadbackConfirmed);
    VIT_CHECK (processor.setCurrentProgramCallCount == 1);

    // 越界 = 诚实失败
    auto outOfRange = vit::applyVst3ProgramSelection (3, Steinberg::Vst::kNoProgramListId, &processor, nullptr, nullptr);
    VIT_CHECK (! outOfRange.applied);
    VIT_CHECK (outOfRange.error.isNotEmpty());
}

void runProgramListDataSelectionTest()
{
    std::map<int, juce::MemoryBlock> programs;
    juce::MemoryBlock blob;
    blob.setSize (64);
    blob.fillWith (0xAB);
    programs[1] = blob;
    FakeProgramListData programListData (programs);
    FakeUnitInfo unitInfo (makeFakeLists());

    // 显式清单路：list 100（FakeProgramListData 的 kFakeListId=4242 是数据面 id，
    // 枚举验证用 100；切换必须命中真实存在的数据面 id）
    juce::Array<FakeUnitInfo::ListData> lists = makeFakeLists();
    lists.getReference (0).id = FakeProgramListData::kFakeListId;
    FakeUnitInfo unitInfoRemapped (lists);

    auto outcome = vit::applyVst3ProgramSelection (1, FakeProgramListData::kFakeListId,
                                                   nullptr, &programListData, &unitInfoRemapped);
    VIT_CHECK (outcome.applied);
    VIT_CHECK (outcome.method == "program_list_data");
    VIT_CHECK (outcome.dataReadbackAvailable);
    VIT_CHECK (outcome.dataReadbackMatched);
    VIT_CHECK (programListData.setProgramDataCallCount == 1);
    VIT_CHECK (programListData.lastSetProgramIndex == 1);

    // 不存在的清单 id：数据面 getProgramData 失败 = 诚实失败
    auto missingList = vit::applyVst3ProgramSelection (0, 999999,
                                                       nullptr, &programListData, &unitInfo);
    VIT_CHECK (! missingList.applied);
    VIT_CHECK (missingList.error.contains ("unavailable"));

    // 无处理器、无数据面、缺省清单 id：IUnitInfo 有程序 → 取第一个非空清单
    auto defaulted = vit::applyVst3ProgramSelection (1, Steinberg::Vst::kNoProgramListId,
                                                     nullptr, &programListData, &unitInfoRemapped);
    VIT_CHECK (defaulted.applied);
    VIT_CHECK (defaulted.method == "program_list_data");
}

void runNoChannelsTest()
{
    // 无 IUnitInfo、无封装面、缺省清单 → 诚实失败（不编造成功）
    auto outcome = vit::applyVst3ProgramSelection (0, Steinberg::Vst::kNoProgramListId, nullptr, nullptr, nullptr);
    VIT_CHECK (! outcome.applied);
    VIT_CHECK (outcome.error.contains ("no program list"));

    // 负 index 拒绝
    auto negative = vit::applyVst3ProgramSelection (-1, Steinberg::Vst::kNoProgramListId, nullptr, nullptr, nullptr);
    VIT_CHECK (! negative.applied);
    VIT_CHECK (negative.error.contains ("non-negative"));
}

void runBufferStreamTest()
{
    vit::Vst3BufferStream stream;
    const char payload[] = "preset-bytes";
    Steinberg::int32 written = 0;
    VIT_CHECK (stream.write (const_cast<char*> (payload), (Steinberg::int32) (sizeof (payload) - 1), &written) == Steinberg::kResultOk);
    VIT_CHECK (written == (Steinberg::int32) (sizeof (payload) - 1));

    Steinberg::int64 position = -1;
    VIT_CHECK (stream.tell (&position) == Steinberg::kResultOk);
    VIT_CHECK (position == (Steinberg::int64) (sizeof (payload) - 1));

    Steinberg::int64 seekResult = -1;
    VIT_CHECK (stream.seek (0, Steinberg::IBStream::kIBSeekSet, &seekResult) == Steinberg::kResultOk);
    VIT_CHECK (seekResult == 0);

    char buffer[32] = {};
    Steinberg::int32 bytesRead = 0;
    VIT_CHECK (stream.read (buffer, sizeof (payload) - 1, &bytesRead) == Steinberg::kResultOk);
    VIT_CHECK (bytesRead == (Steinberg::int32) (sizeof (payload) - 1));
    VIT_CHECK (std::memcmp (buffer, payload, sizeof (payload) - 1) == 0);

    // EOF：读完后再读返回 kResultFalse（无更多数据）
    VIT_CHECK (stream.read (buffer, 1, &bytesRead) == Steinberg::kResultFalse);
}

void runLegacyStateDisciplineTest()
{
    // 数据面切换不经参数面：既有工程（无程序状态）不会被引入参数 override
    std::map<int, juce::MemoryBlock> programs;
    juce::MemoryBlock blob;
    blob.setSize (16);
    blob.fillWith (0x11);
    programs[0] = blob;
    FakeProgramListData programListData (programs);

    juce::Array<FakeUnitInfo::ListData> lists = makeFakeLists();
    lists.getReference (0).id = FakeProgramListData::kFakeListId;
    FakeUnitInfo unitInfo (lists);

    FakeProgramProcessor processor;
    processor.numPrograms = 3;   // 封装面同时可用——显式清单 id 时必须走数据面

    auto outcome = vit::applyVst3ProgramSelection (0, FakeProgramListData::kFakeListId,
                                                   &processor, &programListData, &unitInfo);
    VIT_CHECK (outcome.applied);
    VIT_CHECK (outcome.method == "program_list_data");
    VIT_CHECK (processor.setCurrentProgramCallCount == 0);   // 参数面零触碰
    VIT_CHECK (outcome.wrapperReadbackConfirmed == false);

    // 封装面路也不写数据面
    auto wrapperOutcome = vit::applyVst3ProgramSelection (1, Steinberg::Vst::kNoProgramListId,
                                                          &processor, nullptr, nullptr);
    VIT_CHECK (wrapperOutcome.applied);
    VIT_CHECK (programListData.setProgramDataCallCount == 1);   // 仍是上一轮的那次
}

} // namespace

int main()
{
    runHonestEmptyTest();
    runIUnitInfoEnumerationTest();
    runWrapperFaceFallbackTest();
    runQueryInterfaceTest();
    runWrapperSelectionTest();
    runProgramListDataSelectionTest();
    runNoChannelsTest();
    runBufferStreamTest();
    runLegacyStateDisciplineTest();

    std::printf ("Vst3ProgramListTests: all checks passed\n");
    return 0;
}
