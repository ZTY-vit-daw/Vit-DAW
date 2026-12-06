# 513 LESSON-RENDER-MATERIALS-1（课程线 D-1）：19 条材料的听核渲染装置与执行（真栈）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——用户 2026-11-25 晚窗答复「可以渲染一次听核」。P1 材料门（未听核材料不进题库）的执行前置。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 装置零栈约 1 小时 + 真栈渲染腿约 0.5 小时 / 依赖无（材料 MIDI 已备：482 五条 + 488 十四条 `_v2`）。
- 目标，分两段：
  1. **装置腿（零栈，子代理）**：新脚本 `scripts/lesson_render_materials.py` + `scripts/run_lesson_render_materials.ps1`（或挂 dev_agent_smoke.ps1 开关，二选一按 472/473 装置先例自定并在回执写明）。装置做：对每条材料 MIDI——内核 new_project（run 目录工程）→ import_midi_to_track（材料带拍号表/弱起 marker，导入后核对 music_context 拍号与材料一致）→ 挂中性旋律音色（沿 templates 的 Surge 血统 state；**音色中性可辨即可，听核判的是音高节奏不是音色**）→ start_render → wav 落 `coord/runs/LESSON-RENDER-MATERIALS-1/LISTENING/<材料名>.wav` + 清单 `LISTENING-SHEET.md`（每条：材料名、教材页、拍号/弱起、速度〔取 MIDI 自带演示速度〕、留白列「可用／要改／备注」给用户听核填写）。哈希清单（MIDI 与 wav 都记）。472 纪律逐字复用：lease 门（-LeaseOwner/-LeaseCard）、351 隔离、recents 快照强还原、teardown 全零、失败分类分记、同型两败止损。
  2. **渲染腿（主管亲跑）**：起栈渲染 19 条 → wav 齐全非静音（每条至少 RMS 抽查）→ 交用户听核。听核结论（可用/要改/装饰音处理/速度定版）回填材料目录与 catalog 是**后续小卡**（听核完成后发）。
- 文件域：`scripts/lesson_render_materials.py`（新）、`scripts/run_lesson_render_materials.ps1`（新）或 dev_agent_smoke.ps1（只加开关与调用段）、`coord/runs/LESSON-RENDER-MATERIALS-1/`。不改生产代码。
- 停止条件：发现某材料 import 后拍号/弱起与读数不符（材料链缺陷）→ 停下报告该条，其余照渲（清单标注该条待修）；渲染管线缺陷（静音/崩溃）→ 按装置失败分类记录，两败止损。
- 领取：flash 子代理 `lessonrender513` 2026-11-25 晚派发（装置腿）；渲染腿=主管亲跑。worktree `D:/Vit_DAW_wt_pc513` / 分支 `pc513-lessonrender`。
- 回执：装置腿 stackdev 线（lessonrender513）PASS 合入 c1859615；渲染腿 lead 三段：run1 全卡 instantiate_plugin 空 track_id（装置修：带 track_id）+tally 掩盖缺陷（缺陷行未回写 results，修）→run2 18/19 NON-SILENT、huainian 卡**内核跳段拍号缺陷**（探针实锤转 515，修复合入 8639528f）→内核重建+补渲 run_20261125_200607 **19/19 全 NON-SILENT**。听核页与重建听核表交用户（-Materials 单材料模式覆写 SHEET 为单行=装置缺陷第四处，表由两份 run report 合并重建）。
- 验收：**渲染腿 PASS（19/19 NON-SILENT）**，听核候用户（2026-11-25 晚窗）。lead 亲跑；lease 释放、teardown 全零、recents 24ce0281 零漂移。听核结论回填材料目录=后续小卡。
