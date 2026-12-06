# 518 LESSON-AUDITION-WIDGET-1（课程线 W-4）：材料试听控件（webui，走 K-1 命令）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——510 内核命令已合入（audition.play_material/stop_material/status_material）；503 拆卡 W-4。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P2 / 零栈约 2.5 小时 / 依赖 510（已合入；agent 侧工具面未接——见目标 1）。
- 目标：
  1. **agent 侧桥**：catalog/工具面注册材料试听只读包装（audition.play_material → wav 路径/区间参数；照 443 material_score 只读端点或 /agent/invoke 工具面先例，选形态并回执写明）；不进 chat 白名单（课程面板直连端点，非 LLM 面）。
  2. **webui 控件**：`webui/src/lesson/`（W-1 前置占位目录）或 `audioPlayer/` 新组件 MaterialAudition：播放/停止/区间显示（playback_range 披露直显，含 clipped/effective）；**注册进 playbackMutex 三面互斥**（456 先例——材料面出声时浏览器/transport/audition 互斥）；文件面播放器（FileAudioPlayer）在本控件在场时不并行出声（A4 红线的 webui 侧）。
  3. **fail-honest**：坏文件/越界按回执原因码直显（material_range_out_of_bounds/candidate_audio_unreadable…），不静默。
  4. 测试：vitest 组件测试（三态互斥注册、区间披露、错误直显）+ e2e 一例（mock 端点形状，沿 445/446 装置）。真栈出声归 E-2。
- 文件域：`agent/internal/`（桥的所在包自选+catalog 注册行）、`agent/webui/src/`（控件与测试）、`agent/webui/e2e/`（一场景）、`coord/runs/LESSON-AUDITION-WIDGET-1/`。App.tsx 不动。
- 验收标准：`go build ./...` + 相关包测试；`npm run test`/`build`/`test:e2e` 全 exit 0；回执 ≤15 行。
- 停止条件：510 命令在 agent 工具面无法只读包装（需内核改动）→ 停下报告；playbackMutex 扩第四面会破坏既有三面语义 → 停下报告方案。
- 领取：flash 子代理 `matlisten518`；worktree `D:/Vit_DAW_wt_pc518` / 分支 `pc518-matlisten`。基线 = main 最新 HEAD `c43f1dcc744c29ad80dc907cb11399e0947d3126`（领取时干净）。
- 回执：执行完成（零栈、不 push 不合入、App.tsx 未动）。①形态裁定 = **443 material_score 只读端点形态**：chat server mux 新增 POST `/agent/lesson/audition/{play,stop,status}_material` 直连 510 命令，回执透传（LegacyLikeReply 原样）；**不进 catalog/invoke 工具面、不进 chat 白名单**。②webui：`audioPlayer/MaterialAudition.tsx` 控件（lesson/ 目录留给 520）+ `lessonMaterialAudition.ts` 状态模块：playbackMutex 三面互斥按 456 先例接入（audition 会话提供者 + stopAudition 端口 `material-audition-` 前缀分发，**未扩第四面**；材料出声→停 browser 面，browser 切入→停材料会话，transport↔材料归内核 plane）；区间披露直显（requested/effective/clipped/file_duration + interrupted_session_id）；510 原因码+message fail-honest 直显；500ms status 轮询收敛自动停；卸载 fire-and-forget 停（A4）。③测试：Go 8 例新增 + webui vitest 20 例新增；e2e 新场景 material-audition-journey（mock 510 回执形状，七点断言）。④验收全 exit 0：`go build ./...`、`go test ./internal/kernel ./internal/chat -count=1`、webui `npm run test`（100 文件 1136 例）/ `build` / `test:e2e`（7 场景 7/7 PASS）。⑤证据与已知边界：`coord/runs/LESSON-AUDITION-WIDGET-1/PROGRESS.md`（基线/中途修复含 Windows 大小写解析冲突更名/验收命令表）。工作树 diff 未提交，待主管复核序列化。
- 验收：**PASS，合入 main `5fdff300`**（2026-11-25 晚窗）。主管复跑四门全 0（Go 两包+vitest 1136+e2e 7/7）；只读端点形态与互斥不扩面两裁定采纳；真栈出声归 E-2。
- 补记（2026-11-25 深夜）：520② 验收时发现本卡 e2e 场景在 main 上红——依赖的 gallery 装置页（data-material-audition-sample 宿主）从未落库（当时靠 worktree 未提交装置页通过）；且 api.ts 七个导出漏提交致 main tsc 红（520 已顺修）。装置页补齐转卡 523。执行侧回执未报此两处，验收补记在案。
