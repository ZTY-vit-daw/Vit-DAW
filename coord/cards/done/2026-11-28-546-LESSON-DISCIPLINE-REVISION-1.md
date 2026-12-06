# 546 LESSON-DISCIPLINE-REVISION-1：乐局轮话术清理与纪律段修订（演示前）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：A 节（代码）可直接领取；**B 节措辞用户 2026-11-29 晚窗过目通过**（「没问题，可以修改」），C 节随 B。
- 验收负责人：lead；真栈复验走 [550](2026-11-28-550-LESSON-LLM-LOOP-REVERIFY-1.md)（2026-11-29 首轮 3/3 通过：无脚注、无「讲稿」用词、卡片作答引导与先调用后开口均生效）。
- 优先级 / 依赖：P0（展前必做）/ 依赖 main `7f5b13dda`（545 已合入）。

## 背景

535 复验轮 4 的对话原文（`coord/runs/535-REALSTACK-5/run_20261128_214241/llm_leg/run_*/turn_*.json`）暴露的观感与行为问题：

1. 每条回复末尾带「本次是只读观察，未生成待执行候选，也没有修改工程。」——混音场景的脚注（只读终答后处理，`agent/internal/agentloop/read_only_observation_guard.go` 的 `messageLoopReadOnlyFinalReply` 一带）。
2. 模型对学生说「讲稿里…」——纪律段用词被照搬。
3. 出题后让学生「把选项告诉我，我这边交给引擎复算」——与产品里在题目卡片上点选作答的形态不一致。
4. 回复 4 段偏长（纪律段要求 ≤3 段）；另有「口头宣布测验开始却不调工具」（run 2）与「答错后把要提示的请求当成工程操作请求」（run 1，另见 [547](2026-11-28-547-LESSON-CONTINUATION-TURN-1.md)）。

## 范围

**A. 代码（可直接领取）**：活跃乐局会话轮不附加只读观察脚注及其它混音话术后处理。条件 = `lesson_context` 在场；非乐局轮逐字节不变。测试先红后绿：乐局轮终答无脚注；非乐局轮终答逐字节同基线。

**B. 纪律段文本（ruleset `shared.discipline.lesson_loop`）修订——措辞先交用户过目**：
- 对学生不提「讲稿」，说「这节课 / 教材」；
- 宣布测验开始之前必须已调用 `lesson.enter_quiz`，未调用成功不要说测验开始；
- 出题后引导学生在题目卡片上作答，不要让学生把答案发到对话里；
- 学生答完后直接按注入的作答回执回应，不要问确认、不要当成工程操作请求；
- 回复不超过 3 段。

**C.** 该段 applies_to 两族（chat / neutral_family）：文本变更会改两族字节面——须同步更新字节锁定与 parity 基线并在回执列出 diff，不得绕过。

## 文件域

脚注实际产生处（`agent/internal/agentloop`）、ruleset 段文本与其测试。越域先停卡上报。

## 自动门

`go build ./...`；`go vet ./internal/agentloop`；`go test ./internal/agentloop ./internal/chat -count=1`；ruleset 相关包的既有 parity 测试按 C 同步更新后全绿。

- 领取（2026-11-28 22:0x，lead 代登记）：**仅 A 节（代码）**——owner=`lessonwire540`（续用 540–545 执行线；免费车道）；worktree `D:/Vit_DAW_wt_lessonwire2`；分支 `pc-lesson-chat-wire-2`。**B 节（纪律段措辞）与 C 节候用户过目后另行领取，本轮不动。**

- 回执（执行侧 lessonwire540，2026-11-28，仅 A 节，零栈完成；未经决策验收）：
  - worktree/分支同 540–547；起点 547 之后（f3db31d6e）。提交：见分支最新 commit（546 A）。改动 2 文件：`agent/internal/agentloop/message_loop.go`（messageLoopMixObservationFinalReply 顶部乐局轮豁免）+ 新增 `agent/internal/agentloop/lesson_final_reply_clean_test.go`。B/C 节未动。
  - 话术后处理点清单（逐一核对，前两处被本卡豁免，后三处核对后保留）：
    1. 【豁免】`messageLoopReadOnlyFinalReply`（read_only_observation_guard.go）——只读脚注「本次是只读观察，未生成待执行候选，也没有修改工程。」唯一产生处 + 执行问句剥离 + pending markup 剥离 + observePresentation 组装。
    2. 【豁免】`messageLoopMixObservationFinalReply` 内 natural-mix/低频泥/pan followup 分支的 PendingMixTreatment/PendingMixTick 改写（messageLoopPendingMixTreatmentReply / Conservative…Reply——回复改写成混音候选话术）与 deep-incomplete 问句剥离。
    3. 【保留】message_loop.go:7351 观察摘要回退附「注：本轮最终模型回复生成未完成…」——诚实失败披露非混音话术。
    4. 【保留】message_loop.go:3411 mix tick proposal→pending treatment 改写——工具调用路径，乐局轮到不了。
    5. 【保留】EQ 分支的 messageLoopStripExecutionQuestion/StripMixTreatmentPendingMarkup——纯剥离无附加话术，乐局轮语义无损。
  - 实现：分发口顶部 `messageLoopLessonSessionActive(state) ⇒ 保留 messageLoopApplyReadOnlyMutationBarrier（屏障内存清理=状态卫生）后原样返回 reply`；非乐局轮路径零改动。
  - 披露测试红→绿（`coord/runs/546-LESSON-DISCIPLINE-REVISION-1/red_footnote.log` EXIT=1）：`TestLessonTurnFinalReplySkipsReadOnlyFootnote` 红=乐局轮终答被附真轨脚注原文 → 绿=逐字直通零话术；`TestNonLessonFinalReplyKeepsReadOnlyFootnote` 两侧绿=非乐局脚注逐字节基线；`TestLessonTurnBarrierCleanupStillApplies` 两侧绿=屏障 pending 清理保留。
  - 自动门（`agent/` 下全 EXIT=0）：`go build ./...`；`go vet ./internal/chat ./internal/agentloop`；`go test ./internal/chat ./internal/agentloop -count=1`（chat 161.6s / agentloop 6.5s，`gate_full_test.log`，含 540–547 既有披露测试全绿）。
  - 未做边界：B 节纪律段措辞、C 节两族字节基线同步（候用户过目另派）；ruleset 文本零变化；引擎/判分/catalog/前端未碰；真栈未跑，复验走 550。
  - 工件目录：`coord/runs/546-LESSON-DISCIPLINE-REVISION-1/`（PROGRESS.md、red_footnote.log、gate_full_test.log）。

## 验收（lead，2026-11-28 晚窗）

- **A 节（代码）PASS，合入 main `45d90f9a9`**：活跃乐局会话轮跳过只读观察脚注与混音话术后处理，保留变异屏障内存清理；非乐局轮逐字节不变。主管复跑全绿（`04b5c7fb8`）；抽审：入口处一条条件早返回。
- **B 节（纪律段措辞）与 C 节（两族字节基线）未动，候用户过目后另派**；真栈复验待 550。卡回 todo。

## B/C 节领取（2026-11-29 晚窗，lead 代登记）

- owner=`lessonwire540`（续 540–547 产线；免费车道 freeflash；PC；ZCode 主管会话派发）。worktree `D:/Vit_DAW_wt_lessonwire3`（新起，原 `wt_lessonwire2` 留存不动）；分支 `pc-lesson-chat-wire-3`；基线 main `a27b5454e`（领取时工作树干净）。
- 范围：**只做 B + C 节**，改 `agent/rules/ruleset/resources/sections/shared.discipline.lesson_loop.txt` 并同步字节锁定与 parity 基线。A 节代码不动。

### 用户过目通过的措辞（2026-11-29；只改下列五处，其余字句不动）

1. 「可用注入信息」条末尾新增：`teach、讲稿是给你的内部材料名；对学生说「这节课」「教材」，不要对学生提「讲稿」。`
2. 「教学环」条「不要替学生按下它。」之后新增：`先调用、后开口：工具回执确认题目已出，才说「测验开始了」；调用没成功就不要宣布，照实告诉学生题目暂时没调出来。`
3. 「教学环」条之后新增一条：
   `- 作答方式：学生在题目卡片上作答（点选项、点谱面、在练习里写），不要让学生把答案发到对话里，也不要说你会替他交给程序核对。学生作答后，下一轮的上下文会带上作答回执（latest_result）：直接按回执回应，不追问「确定吗」，不把它当成新的工程操作请求；学生说「提示一下」「再讲讲」，是在请你引导，按回执里的提示项继续。`
4. 「红线」条：`讲稿和材料里没有的内容不要讲成「教材里说」` → `教材和材料里没有的内容不要讲成「教材里说」`。
5. 「长度与口吻」条：`一次回复不超过 3 段；不用 Markdown 表格。` → `一次回复不超过 3 段；出题和判分前后更要短，一两句就够；不用 Markdown 表格。`

## B/C 节回执（执行侧 lessonwire540 续任，2026-11-29，零栈完成）

- commit `8868c8e4e`（分支 `pc-lesson-chat-wire-3`，起点 `a27b5454e`）。9 文件：段文本（5 增 4 删行）；`manifest.json`（lesson_loop 段 Version 1→2、`ruleset_version` v5→v6——`ruleset.go:11` 约定：段文本变更必须递增，否则 PrefixService 记 CacheAnomaly）；`ruleset.go`（注释）；`ruleset_test.go`（+29：五处 marker、旧句缺席、段 Version ≥ 2 守卫）；`lesson_loop_prompt_test.go`（+61：披露测试 `TestLessonLoopDisciplineCarriesRevisedWording`）；`PROGRESS-b.md` 与红 / 绿 / 门禁日志。
- **C 节实况**：该段是 ruleset embed 同源渲染，没有独立的字节基线可改——chat / agentloop 两份 `ruleset_parity_test.go` 把 lesson_loop 排除在 `postMigrationSectionIDs` 之外，wire2 测试用锚点断言，全仓无含段文本的 golden / testdata。新增的披露测试即字节钉。
- 披露测试先红后绿：红 EXIT=1（段缺第一处新句）→ 绿 EXIT=0；乐局轮 system 提示五处新句逐字在场、旧句形态缺席、非乐局轮不含该段与任一新句。
- 自动门（执行侧）：build 0；vet 0；test（agentloop / chat / contextruntime / rules）0；`contextruntime/carriers`（RulesetVersion 的消费方）0。
- 核对项：`message_loop.go` 4288–4370 与 `internal/chat/lesson_teaching.go` 无依赖旧句原文的字符串匹配；「作答方式」引用的 `latest_result` 已在投影中实现。

## B/C 节验收（lead，2026-11-29 晚窗）

- **PASS，合入 main `dd3b9135c`**。主管审 diff：段文本改动 = 用户通过的五处逐字，其余字句未动；版本递增符合仓库约定。主管在分支复跑：build 0 / vet 0 / test（agentloop、chat、contextruntime、carriers、ruleset）0（`coord/runs/2026-11-29-gate/546B_branch_gate.log`）。
- **整卡收口**：A 节 `45d90f9a9` + B/C 节 `dd3b9135c` 均已合入；**真栈复验走 550**（对话质量由用户裁定）。卡归档 done。
