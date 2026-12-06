# 584 LEGAME-AUDITION-MIDI-1：返听/试听 = DAW MIDI 轨 + 可切换效果器链（替代音频试听）

- 发卡：lead（2026-12-02，按用户明确更正重写）
- 原卡：2026-12-01-584-LEGAME-NODE-PLAYBACK-1（“音频播放节点”版作废，保留历史）
- 派发确认：用户 2026-12-02：「原本试听应该是 DAW MIDI 轨道且能够切换加载各种效果器，现在用音频糊弄事」；Edu 包只是展演保险备案，按展后阶段开发。
- 验收负责人：lead；用户手测/耳朵最终确认。
- 优先级：**P0（架构主线，与 583 并行）**；依赖：583 的目标文档结构（本卡先做勘察/设计，不阻塞 583）。
- owner：`audition584`（只读勘察/设计；主检出只读，不建 worktree）。

## 目标（一句话）

把“试听/返听”从“预渲染 wav 片段播放”改为**通用 DAW 试听节点**：来源是工程里的 MIDI 轨/片段/窗口，挂乐器与效果器链，经 DAW transport 播放；用户/乐局文档可以切换或加载不同效果器；本节课只是引用该节点的实例，不做课程专用特例。

## 现状（lead 读码，待审计核实）

- 材料试听走 wav：`lessonbank/payload.go` 的 `WavAudio`/`audio_file_path`、`material-wav-manifest.json`、`/agent/lesson/audition/*` → 内核 `audition.play_material`；`reference_melody_audio_path` 也是 wav。
- 成曲两版用内核合成器渲染（A 中性键盘 / B EP1+三轨），但只服务 s19，不是通用试听；实践一/二写完没有可听的 DAW 轨。
- 通用设计源契约 `docs/LEGAME_DESIGN_CONTRACT_V0.md` 已有 `materials.kind ∈ {midi, midi_or_audio, symbolic_reference, ...}`、`workspace.tracks[].initial_material`、`capability_requests`——原设计本来就允许 MIDI 轨/素材；lesson 线没有建在它上面，改用 wav 捷径。

## 本卡第一段（只读勘察/设计，必须先做）

1. **现状清单**：wav 试听链完整路径（生成、manifest、载荷、端点、内核命令、前端组件），逐处 `文件:行`；标出课程专用/可泛化/重复。
2. **DAW 能力盘点**：内核/agent/VSP 现有命令能否创建 MIDI 轨、写入/加载 MIDI 片段、挂乐器（Surge/中性键盘）、建 FX 链（内置/第三方插件）、track→FX→master 路由、transport 播放/停止、运行中切换 FX/preset、回读；列出命令名、参数、现役证据（527/588/526/516 等）与缺口。
3. **目标节点 schema**：设计源里如何声明试听节点（source track/window/clip、material kind、instrument、fx_chain、可切换项、transport 范围、是否循环）；编译成什么运行时卡/能力；前端如何呈现“切换效果器”；课程文档如何引用它；不新增课程专用环节类型。
4. **最小可验证切片**：最小 end-to-end（加载 MIDI 素材到轨 → 挂乐器 → 挂一个效果器 → 播放 → 切换效果器再播），列出要改的文件/API/测试/真栈探针需求。
5. **迁移**：wav 试听如何淘汰/保留边界（非试听资产是否仍可 wav）、分阶段顺序、风险（延迟/时序/插件加载/非 Surge 插件/素材格式/渲染缓存）。
6. **与 583 的接口**：目标文档结构、素材进包、命名 `legame.*` 与迁移顺序如何衔接。

## 文件域

- 只读全仓；唯一写入 `coord/runs/584-LEGAME-AUDITION-MIDI-1/REPORT.md`（≤300 行）+ 能力表 CSV。
- 不改产品代码、不构建、不启栈、不 commit。

## 验收（本段）

- 报告覆盖 6 项，结论带 `文件:行`；能力表按“现有/缺口/最小改法”三列；最小切片能直接转成一张实现卡；未查清写“未查清+已排除什么”。
- lead 抽查 ≥5 个锚点；随后决定实现切片顺序。

## 领取

- 2026-12-02 21:3x / 基线 main `a40bd5e74` / owner=`audition584`（DSH 只读勘察子代理，PC；主检出只读）。

## 回执 / 验收

- 待执行侧回填；lead 复核后填写。
