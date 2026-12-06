# 620 LESSON-DEVICE-AUDITION-PROBE-1：教学 E2 装置增「课程试听探针」腿（play_ref/status_ref/stop_ref + 音色诊断）

- 发卡：lead（DSH 决策会话）/ 2026-12-04 晚窗
- 派发确认：**候排期**（依赖 613-D 合入）。用途：① 612 三条弱起谱例（东方之珠/早晨的问候/海港之夜）的真栈复验；② 613-D 课程默认音色的真栈听核（钢琴 / Marimba）。
- 验收负责人：lead（真栈跑 + 用户耳听）。
- 优先级 / 预估 / 依赖：P1 / 中 / 依赖 613-D 合入；装置线 `lessondev609a`（`scripts/lesson_e2_stackwindow.py` + `run_lesson_e2_stackwindow.ps1`）产线续用。
- 目标：给现有教学 E2 真栈装置加一条**可选**的课程试听腿——在装置走到目标步（或 start 之后）时，对 `-AuditionRefs` 列出的每个 ref 调 `POST /agent/lesson/audition/play_ref`，断言回执与出声，再 `status_ref` / `stop_ref`；默认不开，行为零变化。

## 现状缺口（已核）

- `run_audition_course_wiring_smoke.ps1` + `audition_course_wiring_smoke.py` 能验 play_ref/status_ref/stop_ref，但**要求外部已启栈且课程已 start**；它自己不启栈、不启动课程。
- `lesson_e2_stackwindow.py` 自己启栈、start 课程、走 21 步，但**不调用 play_ref**（612 卡已登记该盲点）。
- 613-C 的 `run_plugin_state_wiring_smoke.ps1` 是 kernel+agent 的独立烟测（legame 材料路径），不覆盖课程 `play_ref` 路径。

## 口径（lead 定）

1. 装置新增参数 `-AuditionRefs "ref1,ref2"`（ps1 与 python 同名），默认空=不跑该腿（既有 21 步行为逐项不变）。
2. 腿的时机：装置走到 `-StopAfter`/目标步之后、A6 teardown 之前（或 start 完成后立即，由执行侧选一个稳定点并在回执说明）；用当前 lesson session_id。
3. 每条 ref 断言（成功=全部满足）：
   - `play_ref` 200、`session.status=playing`、`source_kind∈{midi,audio}`、`audition_node_mode=daw_track`、`track_id` 非空、`produces_audio_asset=false`、有效窗口>0；
   - **613-D 新增诊断**：`soundfont_loaded=true`、`program_name_sample` 非 `Preset N`；钢琴腿应为 Electric Grand Piano 一类真实名，节奏腿（`rhythm-*`）应为 Marimba 一类真实名（断言「非 Preset N + 与 ref 类别匹配」，不硬编码具体 GM 名以免随音色库变）；
   - 内核 RTLEVEL 非静音（沿用装置已有 tap；`VIT309_RTLEVEL=1`）；
   - `status_ref` 可查；`stop_ref` → stopped；**零** `play_material`/`start_render` 请求（沿用 608 探针口径）。
4. 失败 = 装置 exit 非 0，原始日志/回执落 run 目录；不得把「回执 200」当出声（RTLEVEL 是出声证据）。
5. 不改生产代码；只改装置脚本与自测桩；真栈腿由 lead 亲跑。

## 文件域

- 改：`scripts/lesson_e2_stackwindow.py`、`scripts/run_lesson_e2_stackwindow.ps1`、其自测桩/断言清单（如有）。
- 新增：`coord/runs/620-LESSON-DEVICE-AUDITION-PROBE-1/`（说明书 + 自测日志 + 用法样例）。
- 仅填两节：本卡「领取」「回执」。越域 = 停下上报。

## 验收

- 零栈：python 自测（新增腿的参数解析/断言构造/负例）全绿；ps1 `-?` 用法 exit 3；`-DryRun` exit 0 并打印新腿计划；默认不带参时既有自测/干跑输出逐项不变。
- 真栈（lead）：`run_lesson_e2_stackwindow.ps1 -StopAfter s14 -AuditionRefs "...";` 装置 exit 0；每条 ref 回执 + RTLEVEL 证据落 run 目录。
- 612 用法：`-AuditionRefs pitch-large-leap-v2,contour-smooth-v2,contour-wave-v2`，三条全过 = 612 的「重出包前在 main 验三条弱起谱例」完成。
- 613-D 用法：`-AuditionRefs pitch-repeat-v2,rhythm-even`，钢琴与 Marimba 两条都出声且程序名非 `Preset N`。

## 停止条件

- 课程 `play_ref` 端点需要未启动的课程状态/额外绑定才能调用 → 停，带最小复现交 lead。
- 装置既有 21 步行为在默认参数下有任何变化 → 停（本卡必须 additive）。

## 领取

- 2026-12-04 19:32（UTC+8）；owner `lessondev620`（DSH 执行子代理，PC）；worktree `D:/Vit_DAW_wt_lessonaudprobe620`；分支 `pc-620-audition-probe`；基线 HEAD `585748776`（main）；领取时 `git status --short` 空、`git diff --stat` 空（记录见 `coord/runs/620-LESSON-DEVICE-AUDITION-PROBE-1/baseline/`）。任务板 `task-8`（revision 2）。

## 回执

- 执行：2026-12-04 19:44（UTC+8）owner `lessondev620`；**单提交**（消息含 620 与卡 id；未 push；commit=`git rev-parse HEAD`）。改动文件域内：`scripts/lesson_e2_stackwindow.py`、`scripts/run_lesson_e2_stackwindow.ps1`、新增 `scripts/tests/test_lesson_e2_stackwindow_audition.py`、`coord/runs/620-LESSON-DEVICE-AUDITION-PROBE-1/`、本卡领取/回执。
- 实现：py 新参数 `--audition-refs/--audition-kernel-log/--audition-rtlevel-threshold-db/--audition-rtlevel-wait-seconds`（`build_arg_parser()` 抽出，默认语义不变）；ps1 新参数 `-AuditionRefs/-KernelLog/-RTLevelThresholdDb/-RTLevelWaitSeconds`，`-AuditionRefs` 非空才在内核启动时注入 `VIT309_RTLEVEL=1`（沿用既有 env save/restore），按内核二进制树 `<VitApp root>/Workspace/Logs` 解析最新 `VitHeadlessServer*.log` 并传 driver；`-AuditionRefs` 与 `-LlmLeg/-PersonaLeg` 互斥、`-KernelLog` 需配 refs（均用法 error exit 3）。
- 注入点（driver 内，refs 空=no-op）：全旅程完成后、`-StopAfter` 半程停点 `_finish_partial` 落盘后、`-StopBeforeClose` 写报告前，均在 A6 teardown 之前；session_id=当前课程会话 `project_uuid`（与 A3 同源）。
- 断言（卡口径 1–5）：play_ref 200/playing/source_kind/daw_track/track_id/produces_audio_asset=false/有效窗口>0；613-D `soundfont_loaded=true`+`program_name_sample` 非 `Preset N`，`rhythm-*`→Marimba 子串、其余→真实非节奏程序名（不硬编码 GM 名；audio 源按无乐器语义 applicable=false）；每条 ref 本轨 RTLEVEL 非静音（复用 608 正则/读取/阈值 −60 dB，缺失 tap=失败并给原因）；status_ref 可查、stop_ref=stopped；腿请求账零 `{play,stop,status}_material` 且内核日志追加段零 `start_render`/`audition.*_material`；证据 `<run>/audition-refs/<ref>.json`+`summary.json`，失败=Defect（driver exit 4→ps1 exit 1）。
- 自测退出码（零栈；日志 `coord/runs/620-LESSON-DEVICE-AUDITION-PROBE-1/gates/`）：py_compile **0**；新增自测 **0**（51 tests OK；红先 FAILED failures=1/errors=50）；既有 609-A 自测 **0**（24 tests OK）；ps1 ParseFile errors=**0**；无参用法 exit **3**；`-DryRun` 不带/带 `-AuditionRefs` 均 **0**，默认 DryRun 输出与改前**逐字节一致**。`-?` 被 powershell.exe 当 help 拦截（exit 0，既有行为），用法分支 exit 3 由 no-args 用例亲证。
- 用法样例：`run_lesson_e2_stackwindow.ps1 -LeaseOwner "<owner>" -LeaseCard 620 -AgentExe <含 613-D 的 agent> -StopAfter s14 -AuditionRefs "pitch-large-leap-v2,contour-smooth-v2,contour-wave-v2"`；613-D 音色：`... -AuditionRefs "pitch-repeat-v2,rhythm-even"`（dev 需 `VIT_DAW_RESOURCES_ROOT`/`<exe>/resources` 可解析 Juicy SF+GeneralUser GS）。
- 真栈腿：**执行侧未跑**（零栈卡口径，lead 亲跑）→ 真栈 run ID 与每 ref 回执/RTLEVEL 摘要待 lead 跑后补；自动面只证端点/播放态/613-D 诊断/RTLEVEL/零 wav，耳听/音色终验由 lead/用户完成。未改生产 Go/内核/webui/课例内容；未 push。

## 真栈首跑与修复（lead，2026-12-04 19:5x）

- 首跑 run `run_20261204_195050`：`-StopAfter s14` 无效 step id（lead 使用错误，driver exit 4，未进入试听腿）。
- 二跑 run `run_20261204_195109`（`-StopAfter s14_form_flat_line`，5 refs）：`play_ref[pitch-large-leap-v2]` **PASS**——200 / playing / daw_track / track 1020 / 11.591s / `soundfont_loaded=true` / `program="Grand Piano"`；但 `AUDITION_rtlevel` **FAIL** `rows_observed=0`。
- **判定=装置缺陷**（非产品）：`_audition_ref_leg` 顺序为 `play → status → stop → wait_rtlevel`，stop 在等待前发出，等待期间 transport 已停（内核日志 `handlePlay` 32451 → `handleStop` 32480；tap started→stopped、无电平行）。已退回执行侧修（task-10）：顺序改为 `play → RTLEVEL(while playing) → status → stop`，补调用顺序守卫自测。
- 修后 lead 重跑同一 5 refs（612 三条弱起 + 613-D 钢琴/节奏），通过后才验收。
- **顺序缺陷与修复**（2026-12-04 lead 真栈首跑 `run_20261204_195109`；修复提交=本卡第二提交，消息含 620 与卡 id，未 push）：`play_ref[pitch-large-leap-v2]` PASS（track 1020 / 11.591 s / `soundfont_loaded=true` / `program='Grand Piano'`）但 `AUDITION_rtlevel` FAIL（`rows_observed=0`）——`_audition_ref_leg` 实现顺序为 play→status→stop→wait，`stop_ref` 先停内核 transport，`VIT309_RTLEVEL` tap 随即 stopped（内核日志 `handlePlay` 32451 → `handleStop` 32480 → tap started 32453 随即 stopped）。已改为 **play→wait（播放中）→status→stop**，`stop_ref` 移入 `finally` 保证收尾（play 失败路径也发 status/stop）且不再先于等待；断言口径/artifact/record 字段与顺序不变。补零栈自测：fake recorder 断言顺序 `play→wait→status→stop`、stop 不在 wait 前、play 失败仍 status/stop 收尾（红先 `gates/orderfix-red.log` 旧序 `['play','status','stop','wait']` 断言失败 → 绿 53 tests OK）。本轮门禁：py_compile **0** / 新自测 **0**（53 tests）/ 609-A **0**（24 tests）/ ps1 ParseFile **0 errors**；未跑真栈（lead 同一组 5 refs 重跑）。`program_name_sample` 口径按 lead 指示保持「非 `Preset N` + ref 类别匹配」，不硬编码具体音色名（该字段=程序列表首项，非当前 bank/preset 显示名）。
- **音色断言口径缺陷与修复**（2026-12-04 lead 真栈第二轮 `run_20261204_195454`，main `695d85b8c`；修复提交=本卡第三提交，消息含 620 与卡 id，未 push）：5 条 refs 前 4 条 play_ref+RTLEVEL+status+stop 全 PASS；`rhythm-even` play_ref FAIL——装置按 `program_name_sample='Grand Piano'` 判 rhythm 家族，但该字段是插件**程序列表首项**（非当前 bank/preset 显示名），回执实际已带正确 `instrument_bank=0` / `instrument_preset=12` / `params_verified=2`，**非产品缺陷**。`judge_audition_instrument` 改为按所选音色号判 family：`rhythm-*` → `instrument_preset==12`，其余 MIDI ref → `instrument_preset==2`（613-D 课程默认，bank 0）；保留 `soundfont_loaded==true` 与 `program_name_sample` 非 `Preset N`（仅音源装载 sanity，不判音色名）；record detail 写明 `instrument_bank/instrument_preset/expected_preset`，`program_name_sample` 标为信息项；summary/report 增 bank/expected_preset/preset_match。补自测：rhythm→12 通过、非节奏→2 通过、错 preset / 缺 `instrument_preset` 负例失败、real-receipt 回归（`preset=12`+程序名 Grand Piano 必须通过）；红先 `gates/preset-red.log`（failures=5/errors=3）→ 绿 56 tests OK。本轮门禁：py_compile **0** / 新自测 **0**（56）/ 609-A **0**（24）/ ps1 ParseFile **0 errors**；未跑真栈（lead 重跑同一 5 refs）。

## 验收（lead，2026-12-04 20:0x）

- **合入**：装置实现 `1c6642aae` + 顺序修复 `205aa94ac` + 音色判据修复 `569eedc39`（merge main `6a10b6531`）。零栈：py_compile 0、自测 **56 OK**、609-A 24 OK、ps1 parse 0、默认 DryRun 输出逐字节不变。
- **真栈 5/5 PASS**（`run_20261204_195743`，main `6a10b6531`）：`pitch-large-leap-v2`（东方之珠）/ `contour-smooth-v2`（早晨的问候）/ `contour-wave-v2`（海港之夜）三条弱起 + `pitch-repeat-v2`（钢琴 preset 2）/ `rhythm-even`（Marimba preset 12，bank 0）；每条 play_ref 200/playing/daw_track/track、RTLEVEL 非静音（10/16/30/38/47 行）、status→playing、stop→stopped；`audition_zero_wav_face` PASS（15 请求零 legacy material、零 `start_render`/`play_material`）。
- **两次失败均判为装置缺陷**（play 后先 stop；用程序列表首项当音色名），非产品；产品回执 `instrument_bank/preset/params_verified` 正确。
- **覆盖**：612「重出包前在 main 验三条弱起谱例」**已达成**；613-D 自动面已验，用户耳听仍待手测 §4。
- **端测边界**：断言面=agent HTTP + kernel ZMQ + RTLEVEL；UI 渲染/耳听不在本卡。
