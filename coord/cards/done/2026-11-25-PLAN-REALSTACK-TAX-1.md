# 501 PLAN-REALSTACK-TAX-1：作曲计划的真栈腿与量化税单（真栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（11-24 晚窗会话，零点后）/ 2026-11-25
- 派发确认：已确认——同 494（作曲线由用户 2026-11-23 授权；T2 = a、T8 = a）。本卡是原 C4 的真栈部分（拆分依据见[作曲计划裁定 §四](../../decisions/2026-11-24-composition-plan-rulings.md)第 5 条）。**开跑要用户在场并放行真栈窗**：它占用真实栈，A 腿之外还有真实 LLM 轮。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P2 / 真栈约 2 小时（含装置编写） / **依赖 495（已合入）与 498（生命周期集成 PASS 合入）**；与 M-5（拍号表真栈烟测）可以排在同一个真栈窗里，共用一次内核与 agent 的重建。
- 规格：契约 [COMPOSITION-PLAN-CONTRACT-1](../../runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md) §8 的 R11 与 §10「量化税单口径」。
- 目标：
  1. **装置**：照 `-TimesigSmoke` 的模式给 `scripts/dev_agent_smoke.ps1` 加一个开关 `-CompositionPlanSmoke` 与一段调用，断言体放在新文件 `scripts/composition_plan_smoke.py`（对真实的内核与 agent 跑，工件写进本次运行的工件目录，不覆盖旧 run）。
  2. **A 腿（零 LLM，确定性）**，全部经真实栈：
     - 建工程、建一条轨；经 agent 的工具调用面存一份谱面草稿并显式上轨；`save_composition_plan` 存一份带两类 hook 的计划（一个按草稿寻址，一个按上轨后的片段寻址）。
     - `check_composition_plan`：按片段寻址的结论与按草稿寻址的一致（R11）。
     - 片段陈旧：删掉这个片段再建一个同位置的 → 核对时重新解析；解析不到就给 `unverifiable` 并带原因，**不得给出 `broken`**（T5 = a）。
     - 单速度与单拍号的守门照常工作：多段速度的工程里，按小节寻址的 hook 是 `unverifiable` 并带原因。
     - 保存工程 → 关闭 → 重开：`load_composition_plan` 读得到，快照三态全部 `present`。
     - 反例：hooks 有实质变化却不带 `revision_note` 的保存被拒绝，文件字节不变。
  3. **B 腿（真实 LLM，税单）**：跑一轮真实对话，让 agent 给这个工程写一份计划并自检。产出 `composition_plan_tax.json`（契约 §10：`{run_id, head, plan_revisions_touched, steps[], totals}`，每个步骤记工具调用的入参与回执字节数、LLM 轮数、输入与输出 token；归属口径固定写 `attribution: "per-turn-approx"`；`get_midi_clip_notes` 的回执字节数单独计列）。数据来自 agent 的遥测（`agent_llm_telemetry.jsonl`、`agent_prompt_render.jsonl`）与轨迹事件；运行时用环境变量把这三个日志引到本次运行的工件目录。
  4. **运行约定**（AGENTS §8，执行前写进自述，不得事后改）：B 腿跑 3 轮；成功条件 = 3 轮里至少 2 轮满足「存了计划且至少修订过一次、调用过核对、至少一份草稿上了轨」；失败分类 = 没有候选 / 能力被挡 / 断言失败 / 崩溃 / 环境中断，分开记；止损线 = 同一代码版本在同一个确定性断点连续失败 2 次就停，不原样重跑。
- 文件域：`scripts/dev_agent_smoke.ps1`（只加开关与调用段）、`scripts/composition_plan_smoke.py`（新）、`coord/runs/PLAN-REALSTACK-TAX-1/`。不改 agent 与内核的生产代码——腿里发现缺陷就停下报告，写明失败断言与代码锚点。
- 真栈纪律：
  - 开跑前在 `coord/resources/PC-RUNTIME-STACK.md` 登记为唯一 owner；跑完注销。
  - 被测二进制必须包含待测改动：重建内核与 `agent/bin/VitAgent.exe`（产品入口的二进制仍是 11-23 的构建），或用 `-SkipBuild` 时在回执里记下二进制的时间与哈希。
  - 内核启动前快照 `%APPDATA%\Vit-DAW\global_project_config.json`，跑完强制还原并做哈希一致核对（AGENTS §10）；还原失败按环境中断计，非零退出。
  - 回执按 AGENTS §9：完整命令、退出码、run ID、测试时的 HEAD 与工作树状态、`d1_smoke_report.json`、agent 原始日志、关键开关。
- 验收标准（主管复跑或亲临）：
  1. `-CompositionPlanSmoke` 的 A 腿：脚本退出码 0。
  2. B 腿 3 轮的税单工件齐全，成功比例与失败分类如实记录；没有达到成功条件就如实写，不补跑凑数。
  3. recents 快照还原的哈希核对通过；栈上没有残留进程。
  4. 回执不超过 15 行：完整命令与退出码；run ID 与工件目录；A 腿各断言的结果；B 腿每轮的结果与分类；税单的合计（LLM 轮数、token、`get_midi_clip_notes` 回执字节）；自行决定的地方；未验的边界。
- 停止条件：需要改 agent 或内核的生产代码 → 停下报告；栈被别的会话占用 → 不抢，停下报告；环境中断（端口、CPU、残留进程）→ 按环境中断记录后由主管决定是否重跑；B 腿触发止损线 → 停。
- 领取：装置腿 = flash 子代理 `stackdev501`（worktree `D:/Vit_DAW_wt_pc501dev` / 分支 `pc501-devices`，基线 = main `76b4b12c`；与 504 装置同 worktree 两提交；2026-11-25 晚派发）；真栈 A/B 腿 = 主管亲跑（用户已放行今晚真栈窗，与 504 共用重建）。
- 回执：装置腿 PASS 合入 `f7354909`（干跑全 0，四自决点裁可接受）。真栈五轮（lead 亲跑，lease 已释放）：A 腿三轮——run1 `1920` FAIL=装置 A3 键路径（save 回执嵌 `draft` 键，lead 修装置）；run2 `1933` FAIL=**452 遗留生产缺陷**（promote 的 insert_midi_clip 漏传 time_unit，内核对缺席一律按秒——探针三对照实锤，修复 `d755adbb`）；run3 `2006` FAIL=装置 A5 fixture（promoted.recorded_at_revision>=1）+A8 顺序（与 A7 换序，门检查要用活 clip）；**run4 `2016` A1–A10 全绿 VERDICT PASS 退出码 0**（R11 一致、多段拍号门 unverifiable 带原因、陈旧片段不判 broken、重开三态 present、无修订说明拒绝且 plan.json 字节不变）。B 腿 `2024_legB`：**FAIL 诚实止损**——两轮 no_candidate（各 2 turn、唯一工具调用 mix.observe）、同断点两连败停跑第三轮未花；税单在卷（4 turn、输入 55,020 / 输出 2,070 token、tool_calls=2）。根因=作曲计划族不在任何 chat 白名单（「缺行即遮蔽」），goal 文本明示工具名但收窄轮看不见——**非模型能力、非装置、非内核**，转卡 509。recents `24ce0281…` 全程零漂移，teardown 三口全空。
- 验收：**A 腿 PASS；B 腿按 §8 诚实执行 FAIL（分类在卷），产品缺口转 509；B 腿重跑=509 合入后的续任**（2026-11-25 晚窗）。附带交付：内核重建（含 485，grep 亲证）+ 产品入口 `agent/bin/VitAgent.exe` 刷新到 `d755adbb`；452 遗留缺陷修复（time_unit=beats）；装置三修（A3 解包 / A5 recorded_at_revision / A8-A7 换序）。主管复核：A 腿断言逐条读 console、B 腿税单与遥测亲读（模型唯一调用 mix.observe 的证据在 tax steps）。
