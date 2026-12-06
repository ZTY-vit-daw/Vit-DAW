# 612 LESSON-DONGFANG-REMOTE-FAILURE-1：《东方之珠》谱例在异地新装机上调用失败（候远程证据）

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**未确认**。用户 2026-12-03 手测反馈第 3 条；用户裁定「修补完成后再解决」。`[等待用户: 异地机证据三件，见下]`
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0（异机可复现即展演风险）/ 未知（取决于证据）/ 关联 611。
- 目标：定谳异地机上《东方之珠》一步失败的直接原因并修复；修复后同一异地机复测通过。

## 已排除（lead 2026-12-03，静态 + 包内实物）

- **不是 585 的旧 bug 原样复发**：585 修的是 0 基小节窗被 1 基守卫拒绝（`material_score requires … 1<=first_bar`）。包内 `agent/bin/VitAgent.exe`（`_pkg/VitDAW-Edu-App-1.0-20261201-7c5061d85/`）含新守卫串 `0<=first_bar<=last_bar`、旧串 0 处；`35c2afb92` 是冻结提交 `7c5061d85` 的祖先。
- **不是包内缺件**：`Vit_DAW_Edu_1.0_20261201_7c5061d85.zip` 含三卷读数（`coord\runs\LESSON-READINGS-1\readings.yaml` 41,740 B + 两卷补充）、`bank.yaml`、`catalog.yaml`、`lesson-document.v0.yaml`、`material-wav-manifest.json`、`pitch-large-leap*_v2.mid/.wav`。
- **不是「主读数卷缺失」**：该卷若没加载，题库三验会先让整节课起不来（`engine.go:198-205`），与「其余步骤能走」矛盾。

## 已知事实（定位用）

- 课程文档 s3 谱例 `score: { ref: pitch-large-leap, bars: [0, 4] }`（`lesson-document.v0.yaml:126`），`pitch-large-leap` 只在主读数卷；哆来咪用的 `pitch-step-up-v2` 在补充卷。两者同一个端点 `/agent/lesson/material_score`，服务端路径相同。
- 页面上的失败面文案是「谱面读数失败（如实披露）：<原因>」（`agent/webui/src/lesson/questions.tsx:189,382`）；原因串可直接区分：`material notes not configured (corpus paths empty)`（入口没带课例根，见 611）/ `unknown material ref` / `readings corpus load failed` / `material score read failed` / `material segment empty`。
- 安装器的桌面/开始菜单图标不带课例根（611）；只有 `一键安装并启动.cmd` 带。

## 需要用户从异地机带回

1. 失败处的**截图或原文**（整句「谱面读数失败…」/ 或工具调用失败卡片全文），以及发生在哪一步、哪个相位（讲稿 / 出题 / 试听）。
2. `<安装目录>\logs\launcher.log` 里的 `lesson-root=… bank=… corpus=N seed=… wav=…` 一行（N 应为 3）。
3. 启动入口：`一键安装并启动.cmd` / 桌面图标 / `启动VitDAW.cmd`；以及异地机解压路径与 Windows 用户名是否含中文或空格。

## 后续（拿到证据后由 lead 定）

- 证据指向入口/环境 → 按 611 修；指向代码 → 用 Edu 包在本机复现（同 590 验收流程：`Start-VitDAW.ps1 -LessonRoot <工程包>` → 页面走到 s3 → 截图 + agent 日志），定根因后开修复卡。
- 无论何因：在安装布局下把课例三处弱起谱例（东方之珠 / 早晨的问候 / 海港之夜）纳入出包验收清单（590 只验了绑定，没验这三处）。

## 2026-12-03 晚补充（用户：「找不到报错 log；这个问题昨天在我们这边也有过，后来修了」）

- 异地机装的是 12-01 22:17 冻结的 Edu 包；冻结之后 main 上动过课程试听路径的只有两处——608（S4：课程试听从 wav 改 DAW 轨实时播放）与 601（小节号显示）。**结论：Edu 包早于修复，异地机失败属预期，不再需要用户找日志。**
- 缺口：S4 的真栈验收只覆盖 `pitch-repeat-v2` / `rhythm-even`，未覆盖弱起谱例（东方之珠 / 早晨的问候 / 海港之夜）。
- 处置（并入「重出 Edu 包」）：① main 上用 `run_audition_course_wiring_smoke.ps1 -Refs pitch-large-leap-v2,contour-smooth-v2,contour-wave-v2 -Context teach` 验三条（lead 占栈）；② 定稿后重出 Edu 包（含 611）；③ 异地机复装复测。
- `[等待用户: 可选——一句话说明 12-02 本机看到的症状（点试听失败 / 谱面读数失败 / 其它）；若不是试听失败则重新取证]`
- **lead 零栈探查（2026-12-03 晚，main `a1f8a4ce3`，临时探针已删、未入库）**：按生产同款路径加载题库（32 题 / MIDI 表 43 / 速度表 43），`ResolveCourseAuditionSource` 对三条弱起 ref 全部解析成功——`pitch-large-leap-v2` → `pitch-large-leap_excerpt_D_72bpm_v2.mid`（72）、`contour-smooth-v2` → `contour-smooth_morning-first4_C_72bpm_v2.mid`（72）、`contour-wave-v2` → `contour-wave_seaport-first4_Bb_60bpm_v2.mid`（60）。**只证明 agent 侧源解析**：这三条 ref 不是任何题目的材料（题库载荷不覆盖），谱面读数与内核实际播放未验。另记：609-A 的真栈走查装置不调用 `play_ref`，其 ALL GREEN 不覆盖试听面。真栈探针仍留重出包时做（处置 ① 不变）。

## 2026-12-04 晚：0.95 包为**非交付 devcheck**（已隔离；不作为 612 的复装前置）

- 为验证 611 的单安装器机制，曾用 0.95 版本号打过一包（`verify_bundle` PASS 11,227 件）；**用户 19:4x 指出 S5/S6 未完成时重出安装器属越序** → 产物已移到 `D:/Vit_DAW_handtest/_pkg/_devcheck-0.95-20261204/` 隔离，**不是交付包、不再用于异地复装**。**S5/S6 完成并通过验收前不再重出。**
- 仍待做：处置 ① 三条弱起谱例真栈复验（由 [620](2026-12-04-620-LESSON-DEVICE-AUDITION-PROBE-1.md) 在 S5/S6 之后或与最终包一起跑）；处置 ③ 异地机复装复测在最终包之后。

## 2026-12-05 13:0x：处置 ① 完成（lead 真栈，620/612 腿）

- `run_lesson_e2_stackwindow.ps1 -StopAfter s14_form_flat_line -AuditionRefs "pitch-large-leap-v2,contour-smooth-v2,contour-wave-v2,pitch-repeat-v2,rhythm-even"`（run `run_20261205_130042`）：**5/5 PASS**——三条弱起 `pitch-large-leap-v2` / `contour-smooth-v2` / `contour-wave-v2` 均 bank 0/preset 2、RTLEVEL 非静音（10/30/38 行）、零 wav 面；同轮 `rhythm-even` 128/16、`pitch-repeat-v2` 0/2。
- 仍待：② 定稿后重出 Edu 包（含 S5/S6 + 613-D + 本轮修复）；③ 异地机复装复测。本条不再需要用户提供日志。

## 停止条件

- 证据未到 → 不动代码、不占栈。

## 领取 / 回执 / 验收

-（待填）
