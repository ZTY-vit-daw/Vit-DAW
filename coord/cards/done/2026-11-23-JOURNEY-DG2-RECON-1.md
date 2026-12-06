# 474 JOURNEY-DG2-RECON-1：DG2 乐局全旅程装置锚点图与分段建设方案（零栈只读勘察）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-23 晚窗会话）/ 2026-11-23
- 派发确认：已确认——用户 2026-11-23 晚窗指令「继续执行任务…作为今天的决策流…派出子代理…多使用 flash 车道」；JOURNEY-1 为 2026-11-22 gate「明日首排」第 1 项。口径裁定：按现行契约 `docs/STACKGATE_DG1_DG3_V1.md` §4 DG2（乐局全旅程 J1–J10；装置锚=`scripts/vitshell_full_smoke.ps1` 主腿序列后追加乐局段 + `scripts/vitshell_full_smoke_cdp.mjs` 新增 `journey-*` phase）。2026-11-22 brief 所写「工程打开→权限→实验→装载→A/B，沿 445/446 mock E2E」与契约不符（445/446 是 mock agent 装置，满足不了「真实三件套」），以契约为准；主管已于 2026-11-23 向用户声明，用户未提异议。
- 验收负责人：GLM-5.4 PC 主管决策流
- 优先级 / 预估 / 依赖：P0 / 零栈只读约 1 小时 / 无依赖
- 目标：交付一份**锚点报告**，把 DG2 的 J1–J10 逐项映射到现有装置与产品面，并给出在契约指定装置上追加乐局段的分段建设方案，供主管据此拆发建设卡（≤3 张）。本卡不写任何装置代码。
- 文件域：全仓只读（含仓外 Godot 前端 `D:/Godot/project/vit-daw-frontend` 的 VitShell 节点，只读）；**唯一可写** = `coord/runs/JOURNEY-DG2-RECON-1/`。
- 并行与资源：不启栈、不跑任何烟测、零 LLM；与 475/476/477 文件域不相交。
- 验收标准：`coord/runs/JOURNEY-DG2-RECON-1/REPORT.md` 必含五节——
  1. **J1–J10 映射表**：每行 = 现有装置腿 / 脚本函数或 phase 名 / `file:line` 锚点 / 覆盖判定（已覆盖、部分、缺失）/ 缺口描述。已知可查的独立腿：`scripts/run_legame_bind_smoke.ps1`（425，S0–S7）、`scripts/legame_intro_smoke.py`、`scripts/edu_jam_smoke.py`、`coord/runs/W02-A2-FEEDBACK-CHECKER-DESIGN*`（433 A2a 装置）、TUTOR-SIM 系列真栈腿（435–438、441、443、444、471）。
  2. **装置结构**：`vitshell_full_smoke.ps1` 的腿序列（L0–L6 / F1–F3 / S10 / boot-draft：函数名、行号、退出码语义）；`vitshell_full_smoke_cdp.mjs` 的 phase 机制（新增 phase 的挂点、`data-*` 锚点约定、no-reload 哨兵）。
  3. **乐局产品面入口清单**：设计 YAML 导入/装配/绑定、进课开场、导师步骤卡、谱面「写好了」提交、成曲请求、报表、恢复、隔离——每项的 UI 锚点（`agent/webui/src` 与 VitShell 文件）与 agent 接口锚点（`agent/internal/tools/catalog.go` 行号）。
  4. **分段建设方案**：≤3 张建设卡；每张列文件域（互不相交，或注明须串行）、新增 phase 名、断言清单、是否需真实 LLM 及预算上界、Rounds 口径（契约 `-Rounds 3`）、失败分类。
  5. **风险清单**：含「旅程腿遇 DG1 未过面」的已知未过项（如 433 真回合从未跑过）。
  锚点必须真实、可点开核对；未核实项显式写 `unverified`。聊天回执 ≤15 行。
- 停止条件：只读卡——不运行烟测、不启栈、不改任何文件（报告目录除外）；契约与代码冲突只记录不裁决；需要越出只读才能回答的问题，停下上报。
- 领取：2026-11-23 晚窗 / 领取时本地 main `a5dae8db`（origin 未同步：main 领先 188，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `journeyrecon474` / 无分支（主检出只读）/ 无 worktree
- 回执：flash-worker `journeyrecon474`，2026-11-23 18:53；只读勘察，零栈零 LLM，主检出零触碰。报告 `coord/runs/JOURNEY-DG2-RECON-1/REPORT.md`（195 行）：J1–J10 映射表、装置结构（ps1 1346 行 / cdp.mjs 806 行 phase 机制）、产品面入口清单、三卡串行建设方案 A→B→C、风险 R1–R8、未核实 7 项。覆盖判定：J1/J2/J3/J4/J5/J8/J9/J10 部分，J6/J7 缺失。子代理用量：约 242 万 token / 69 次工具调用 / 731 秒。
- 验收：**PASS（勘察交付）**，GLM-5.4 主管 2026-11-23。抽查对上：`ProjectSurface.tsx:959`（`workflow === "tutor_sim"` 门）、`:1508-1509`（tutor 块挂载）、`edu_jam_chat.go:97-103`（检查词形）；`agent/webui/src` 零 `edu_jam` 命中、6 文件含 `tutor_sim`；「报表/答题/作业/成绩」在 agent 与 webui 仅 legamedesign 设计源词汇命中。**结论转裁定**：R1（契约×产品结构冲突）与 R4（J7 报表面不存在）上交用户，见 `coord/PENDING-DECISIONS.md` 2026-11-23 条；建设卡 A/B/C 待 R1 裁定后发。
