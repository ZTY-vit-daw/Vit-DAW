# 604 LEGAME-AUDITION-AUDIO-RETURN-1：音频材料 + 答题轨返听（584 补充勘察）

- 发卡：lead（2026-12-02 21:4x，按用户更正）
- 依据：[584 勘察](../runs/584-LEGAME-AUDITION-MIDI-1/REPORT.md)；用户 2026-12-02 21:3x：「材料不止是 MIDI，也可以是音频，比如原曲音频；用户按自己的设计需求使用。现在明显没有提供使用 MIDI 的途径，也没有按我说的实践后把用户输入的 MIDI 返送回来。」
- 派发确认：已确认（用户明确指令）。
- 验收负责人：lead。
- 优先级：**P0 架构主线补充** / 只读勘察 / 无运行时依赖。
- owner：`audition584`（584 原线续任；主检出只读，不建 worktree）。

## 目标

在 584（MIDI 轨 + FX 链）基础上，补齐两条被用户点名的路径：

1. **音频材料也是正式材料**：`kind: audio`（如原曲音频）→ 装进 DAW 音频轨 + FX 链 + transport 播放；不是 Audition Preview Plane 播文件。盘点内核/agent 现有命令（audio track/clip 导入、FX 链、transport、回读）、缺口、最小改法；与 MIDI 材料路径的差异。
2. **答题轨返听（实践后听自己写的 MIDI）**：`audition.source = answer_track`（或工程轨/片段）→ 直接播工程内学生答题轨的 MIDI clip + 乐器 + FX 链 + transport；**不渲染 wav、不等成曲两版**；盘点如何从 lesson 的答题轨/窗口定位 clip（`answer_track`/`answer_window`），如何与 MIDI 轨/乐器/FX 装配复用；真栈最小切片。
3. **格式/侧车**：`audition.source_kind ∈ {material_midi, material_audio, answer_track, track}`；`instrument` 仅 MIDI 有意义，`fx_chain` 两者可选；返听不产生 wav 资产。回填 S1/S2/S3。
4. **最小可验证切片**：
   - 音频：导入音频到轨 → 挂一个 FX → transport 播放 → 切换 FX 再播 → 出声断言（非静音）；
   - 返听：实践步写入 answer clip → `audition.source=answer_track` → 挂乐器/FX → transport 播放 → 改一个音再播，声音跟着变；不调用 `start_render`/`audition.play_material`。
5. **迁移/风险**：音频导入命令是否现成；wav 捷径淘汰后原曲音频如何进包；返听与 final_versions 的关系（成曲两版可改为同轨切链）；延迟/插件加载/音频轨静音/路由；与 583/584 的接口。

## 文件域

- 只读全仓；唯一写入 `coord/runs/604-LEGAME-AUDITION-AUDIO-RETURN-1/REPORT.md`（≤250 行）+ 能力表 CSV。
- 不改产品代码、不构建、不启栈、不 commit。

## 验收

- 两条路径各有 `文件:行` 锚点、现有/缺口/最小改法、最小切片、风险；明确回答「MIDI 材料怎么用」「音频材料怎么用」「实践后怎么返听自己的 MIDI」；未查清写「未查清+已排除」。
- lead 抽查 ≥5 锚点；结果回填 S1/S2/S3。

## 领取

- 2026-12-02 21:4x / 基线 main `a58f45085` / owner=`audition584`（584 线续任，只读）。

## 回执 / 验收

- 待执行侧回填；lead 复核后填写。
