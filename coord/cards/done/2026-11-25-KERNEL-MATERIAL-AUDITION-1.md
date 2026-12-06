# 510 KERNEL-MATERIAL-AUDITION-1（课程线 K-1）：单候选材料试听命令面（内核，零栈段）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——K-1 路径裁定=路径 1（内核新试听命令族；`coord/PENDING-DECISIONS.md` 2026-11-25 晚窗节）。依据 503 报告 §5.1（audition 面仅收恰好 2 个 audio_file 候选、MIDI 不可解码）与清单 A3/A4 断言（试听前后工程状态一致、关窗声音不变——只有不动工程的命令面能干净成立）。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 2–3 小时（含冷构建测试目标） / 依赖无。S19 已裁定重渲双音色，材料预渲 wav 由 D-1 装置产出（另卡），本卡只做命令面。
- 目标（零栈段；真实内核行为归 E-2 真栈集中腿）：
  1. **新命令族**（命名照既有 audition.* 先例，建议 `audition.play_material` / `audition.stop_material` / 状态查询按既有披露面）：**单候选**会话——参数 audio 文件路径 + 可选区间（起点/时长，秒）；**不建轨、不写工程、不动 transport 主状态**（与既有 A/B 两候选 audition 会话互斥或共存的设计论证写清楚）；复用 AuditionPreviewAudioPlane 的读取与混音面（MIDI 仍不可解码——材料是预渲 wav）。fail-closed：文件不可读回执写明原因；区间越界按实际文件裁剪并在回执披露。
  2. **既有 audition 回归面不动**（AUDITION-PLAY-1 链）；既有命令一个不改、全部保持通过。
  3. **单测**（VitApp/Tests 新组）：播放启动/停止/区间/坏文件负例/工程状态零变化断言（状态快照全等）。
  4. **持久化**：本命令族零持久化（不进工程文件）；论证写在自述。
- 文件域：`VitApp/Source/Service/`（audition 相关服务与 CommandDispatcher 挂线）、`VitApp/Tests/`（新测试组与 CMakeLists 仅当必须）。`agent/` 不动（工具面归 W-4 消费卡）。工件 `coord/runs/KERNEL-MATERIAL-AUDITION-1/`。引擎源码用主检出路径（沿 485 先例 `-DVIT_TRACKTION_ENGINE_DIR=D:/Vit_DAW/tracktion_engine`），构建目录 `VitApp/Tests/build-510` 不提交。
- 验收标准：configure / build 测试目标 / ctest 定向新组 / ctest 全量四条 exit 0（全量数目以实际为准，既有不回退）；主程序构建 exit 0；回执 ≤15 行（命令清单与回执形状、diff 清单、五命令退出码、边界声明「零栈；真实内核行为未验归 E-2」）。
- 停止条件：单候选会话与既有两候选会话在引擎层互斥不可调和 → 停下报告两方案；必须改 agent 或 Godot 才能完成 → 停下报告；引擎层预听通道被独占且无法并存 → 停下报告取证。
- 领取：flash 子代理 `kernaudition510` 2026-11-25 晚派发；worktree `D:/Vit_DAW_wt_pc510` / 分支 `pc510-kernaudition`。
- 回执：执行侧（worktree pc510，自提交 c0d5bfab）：三命令族+会话共存互斥+组 A–F 测试；五命令全 0（configure/测试目标/定向 1/1/全量 19/19/主程序）；既有 audition.* 与 18 组既有测试零改动；五处新增代码缺陷自修（悬垂指针等，取证 build_test_target_log1–8）。
- 验收：**PASS，合入 main `df151479`**（2026-11-25 晚窗）。主管复跑定向与全量 ctest 一致。合入事故与修复记录在合并提交（首版误卷 build-510 构建目录 2817 文件，reset --keep 退回未推送本地合并后重做干净提交，零权威改动丢失）。candidate_audio_empty 分支未测（writer 限制）登记为边界；真实内核行为归 E-2。
