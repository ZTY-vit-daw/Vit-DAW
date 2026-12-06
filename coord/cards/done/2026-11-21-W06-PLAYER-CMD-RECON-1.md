# W06-PLAYER-CMD-RECON-1：播放器/双播放器 A/B 命令面盘点（零栈勘察）

- 池序 447；P3；PC；发卡=lead（2026-11-21 晨会，SIM 线音乐控件 W06/W07 前置）；派发确认=同 446（free 车道授权）；验收负责人=lead。

## 背景

WORK-PACKAGES W06「通用播放器与双播放器 A/B」：验收=文件与两版成曲可播、切换不双响、课堂选择不回滚工程、旧混音合法判断仍可用。379 WIDGET-KIT 已交付 AudioPlayer+ComparePair 控件壳（真栈预览链路留后续卡）。实施前按 W06 units 要求做静态盘点：solo/mute/loop/play-from-to 命令面。

## 目标（纯勘察，零生产代码）

1. **内核命令面**：盘点播放控制相关命令（play/stop/pause/seek/play-from-to/loop/solo/mute/tempo 等）在内核命令表（VitApp 命令注册处、legacy.command 面）的现状：命令名、参数签名、回执形态、锚点 file:line。
2. **agent 暴露面**：上述命令在 agent 侧（harness/executionports/capability 域）的可达性与守卫现状。
3. **双播放器 A/B 缺口**：对照 W06 验收（AB 互斥、位置规则、比较结果与采用分离），列出现有 AudioPlayer+ComparePair 壳与内核面之间的缺口清单（需新增命令/需适配回执/需产品语义裁定各分栏）。
4. **W07 顺带侦察**：Tap/节拍控件（设 tempo/拍点）所需命令面现状一段。
5. 产出：`coord/runs/W06-PLAYER-CMD-RECON-1/REPORT.md` + W06/W07 实施卡草案 1–2 张（草案写入报告附录，不直接入池）。

## 约束与验收

- 只读源码（主仓检出即可，无需 worktree）；唯一可写=`coord/runs/W06-PLAYER-CMD-RECON-1/`。
- 验收：报告含命令面表格（每行带 file:line 锚点）+缺口三栏清单+实施卡草案；主管审阅后决定 W06/W07 正式发卡。
- 停止条件：命令面与预期差异过大（如播放控制根本不在命令表面）→ 如实记录差异即为有效产出，不猜测补全。

## 证据索引

- WORK-PACKAGES：`coord/reports/2026-11-12-demo-execution-audit/WORK-PACKAGES.yaml` W06/W07。
- 控件现状：379 WIDGET-KIT-1（`agent/webui/src/widgets/`，fc85c016）。

## 回执（执行完成待验收，2026-11-21）

- 执行：playerrecon447（主仓只读勘察）。产物：`coord/runs/W06-PLAYER-CMD-RECON-1/REPORT.md`（203 行，64 处 file:line 锚点）。
- 覆盖：内核 transport/track 命令 13 条+audition.* 10 条；agent 侧 13 条可达（catalog spec+policy 兜底+VSP/legacy 双路径）。缺口三栏：A 需新增命令 3（pause/play_from_to/按文件播放）/B 需适配回执 5/C 需裁定 4；W07 Tap 零新增命令需求。
- 最大风险：ComparePair 互斥纯浏览器层（pauseNonce），与工程 transport/audition 无跨面互斥——「切换不双响」关键在 C1 裁定。实施卡草案 2 张在报告附录（W06-PLAYER-AB-1/W07-BEATPAD-1，未入池）。
