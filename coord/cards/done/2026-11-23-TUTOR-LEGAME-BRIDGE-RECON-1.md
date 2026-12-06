# 478 TUTOR-LEGAME-BRIDGE-RECON-1：把导师面板接到真实教学乐局——现状事实、桥接方案与工作量（零栈只读勘察）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-23 晚窗会话）/ 2026-11-23
- 派发确认：已确认——用户 2026-11-23 晚窗澄清：导师面板的定位是「对话流内 agent 提供给学生的教学控件集合」，属于教学乐局的一部分，不是独立产物；教师侧若需要「作业本」，应是学生完成、工程保存后过滤提取的派生摘要，不是另一条对话流。474 勘察（`coord/runs/JOURNEY-DG2-RECON-1/REPORT.md` R1）证实导师面板（tutor_sim）与真实乐局运行时（edu_jam + 判定核）在界面上无交汇。本卡只读摸底，供用户裁定桥接方案。
- 验收负责人：GLM-5.4 PC 主管决策流
- **前提更正（用户 2026-11-23 晚二次澄清，发卡后约一刻钟）**：导师面板这条线就是展演最终要上的课（模拟课）；它与课的内容是迭代关系，不存在「真课 / 模拟课」两极。卡标题与下文「真实教学乐局」的措辞按此理解读：报告改按「把当前这节课补成完整模拟课还缺什么」来写；edu_jam 实现只作可复用部件的来源。更正已通过消息送达执行子代理。
- 优先级 / 预估 / 依赖：P0（展演线） / 零栈只读约 1–1.5 小时 / 无依赖
- 目标：产出一份报告，回答「让导师面板由真实教学乐局驱动、并按学生真实作品判定每一步，需要做什么、做多少」。
- 文件域：全仓只读（含仓外 Godot 前端，只读）；**唯一可写** = `coord/runs/TUTOR-LEGAME-BRIDGE-RECON-1/`。
- 并行与资源：不启栈、不跑烟测、零 LLM；与 479/480/481、476 文件域不相交。
- 验收标准：`coord/runs/TUTOR-LEGAME-BRIDGE-RECON-1/REPORT.md` 五节——
  1. **现状事实表**（带 `file:line` 锚点）。导师面板一侧：步骤模型（`.vit_agent/tutor_sim.yaml`，schema `vit.tutor_sim.v0/v1`：persona / steps / ask / expect / brief / materials）、会话与状态机（`agent/internal/tutorsim`、`agent/internal/chat/tutor_sim.go`）、UI（TutorProgressCard / TutorStepCard / MidiMaterialCard / 谱面卡 / BeatPad 的挂载条件）。真实乐局一侧：关卡与节点（`coord/levels/first-run-twinkle/` 的 level.yaml、节点与 done_when）、编译产物（`agent/internal/legamedesign`）、绑定（`agent/internal/projectpackage/legame.go`）、判定核（`agent/internal/edu/judge*.go`：有哪些判定、输入是什么、如何取学生的真实作品）、每轮上下文（`agent/internal/chat/edu_jam_lesson_context.go`）。并写明 438 v1 停卡的两个前提现在的状态（音频资产是否存在；生产 done_when 非文本）。
  2. **桥接方案 2–3 个，各带取舍**。至少包含这样一个方案：导师步骤由已绑定的关卡卡生成（节点的 brief / materials / done_when）；生产节点的完成 = 学生点「我做好了」→ 服务端调用判定核读真实作品（零 LLM）→ 结果回界面；知识节点保留问答；人设与话术仍由 LLM 生成。并说明它与现有 `tutor_sim.yaml` 的关系（无绑定时回退，还是替换）。
  3. **工作量**：拆不超过 4 张实施卡；每张列文件域（互不相交，或注明须串行）、验收命令、是否需要真实 LLM、真栈腿。
  4. **成曲、收尾与作业报表**：关卡收尾节点与成曲入口（现无界面入口）的最小接法；「作业报表」作为**派生摘要**的最小形态——从保存后的工程与课局记录过滤提取、只读、不新建对话流。
  5. **风险与未核实项**：显式列出；锚点必须亲自核对。
  聊天回执不超过 15 行。
- 停止条件：只读卡——不改任何文件（报告目录除外）；不替用户做产品裁定；需要越出只读才能回答的问题，停下上报。
- 领取：2026-11-23 晚窗 / 领取时本地 main `c5cec297`（origin 未同步：main 领先约 195，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `bridge478` / 无分支（主检出只读）/ 无 worktree
- 回执：flash-worker `bridge478`，2026-11-23 晚窗；只读；报告 `coord/runs/TUTOR-LEGAME-BRIDGE-RECON-1/REPORT.md`（六节：事实表 / 三方案 / 四张实施卡 / 成曲收尾报表 / 学生视角缺项清单 / 风险）。要点：当前迭代有「步骤问答 + 材料装载 + 进度控件」的壳，缺课的正文六环节（开局导入 / 听辨改错 / 定速度 / 选方向 / 共同完成 / 命名导出）与非文字完成条件的判定；判定核现成（闭集 3 判定器、纯函数、零 LLM，经 `get_project_state` → `get_midi_clip_notes` → `ParseClipNotes` 取真实作品，`edu_jam_chat.go:856-940`），未接入导师循环；步骤判定 = expect trim 精确匹配（`tutorsim.go:96`）。438 v1 两前提：音频资产仍缺（v2 已改道 MIDI，非阻塞）；生产 done_when 仍全非文字。三方案均零 LLM 判定、人设话术需真实 LLM。建议四张实施卡：桥-1 服务端判定核入循环；桥-2 UI 提交型步骤 + 结果卡（串行于 1）；桥-3 内容派生器 + tutor-sim-3 装置；桥-4 控件动作节点 + 恢复 + 真栈验收腿（与 1 串行）。风险：双状态机步序与节点错位；轨槽按用户轨序号寻址脆弱；零 LLM 环境下开场失败导致导师块不出现。未核实 6 条。子代理用量：约 408 万 token / 56 次工具调用 / 665 秒。
- 验收：**PASS（勘察交付）**，GLM-5.4 主管 2026-11-23；抽查 `tutorsim.go:96`、`edu_jam_chat.go:856/915-923` 对上。后续：主管据此重写 DG2 验收清单并拆实施卡，交用户确认后发。
