# 600 LESSON-HINT-RELOAD-1：对话面答错提示在刷新/重进后可复看

- 发卡：lead（2026-12-02，全面修补轮）
- 依据：[591 审计](../runs/591-LESSON-CONFORMANCE-AUDIT-1/REPORT.md) #17；用户 2026-12-02 20:3x 授权「不需要拍板就可以继续修的任务直接新派」。
- 派发确认：已确认（同上授权）。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P2 / 2–3 小时 / 无（webui-only；不改 Go/引擎）。
- owner：`legamepersona537`（对话线续任；worktree `D:/Vit_DAW_wt_d6b2`，新分支 `pc-repair-hint600`）。

## 背景

591 审计 #17：对话面的答错提示只存在提交回执内存（`LessonConversation.tsx` 的 `answerHints` 一带），刷新/重进工程后 `answerHints` 丢失，界面退回通用兜底话「还不对——再听一遍…」。旧面板有 `lessonHint`（`POST /agent/lesson/hint`，attempt≥1 可用，只读）复显路径（`LessonPanel.tsx:155`），对话面没接。引擎 `Engine.Hint` 已在（`lessonrun/engine.go:1071`），无需改 Go。

## 目标

1. 对话面在**刷新/重进工程**后，若当前步 `attempt >= 1` 且本次组件内存没有该步具体 hint，则调用既有只读 `lessonHint(identity)` 恢复具体提示并渲染（与提交回执里的 hint 同样位置/样式）。
2. 不覆盖已有的本次反馈（有 hint 时不请求/不替换）；`available=false`/请求失败 → 保持通用兜底，fail-honest 不造假，不阻塞课程。
3. 不改变判分、提交回执、相位推进；不改引擎/服务端契约。
4. 补测试：单测 mock `lessonHint`（attempt≥1 恢复、attempt=0 不请求、有 hint 不覆盖、失败回退）；e2e 补一条刷新/重进后具体提示可见的断言（不弱化既有断言）。

## 文件域

- `agent/webui/src/lesson/conversation/LessonConversation.tsx`（及同域单测）
- `agent/webui/src/lesson/lessonApi.ts`（只读复用 `lessonHint`，如已导出则不改）
- `agent/webui/e2e/lesson-conversation*.e2e.mjs`（必要的新断言；不改既有场景语义）
- `coord/runs/600-LESSON-HINT-RELOAD-1/`
- **不改 Go/引擎、不改 scoreworkbench**。

## 自动门

- `npm run test`；`npm run build`；五条乐局 e2e（端口段 18810+ 或与在用线错峰，记录端口）。
- 新断言先红后绿（刷新前内存 hint 丢失 → 恢复后具体提示在场；attempt=0 不请求）。

## 停止条件

- 需要改 Go/引擎/服务端；`lessonHint` 在对话面身份不可用；需要持久化历史 hint（超出本卡，另开卡）。

## 端测边界

零栈 webui + mock agent + Chromium 浏览器级 DOM；真栈刷新/重进留 lead 栈窗抽看。不得把 mock 通过写成真栈结论。

## 领取 / 回执 / 验收

- 领取：2026-12-02 20:4x（Asia/Shanghai，lead 任务板 task-10 派发）；基线 main
  `b4c906390df080733b69c2aec9227b35625ac172`；owner=`legamepersona537`（对话线续任；
  worktree `D:/Vit_DAW_wt_d6b2`）；分支 `pc-repair-hint600`；零栈。
  领取时 `git status --short` 无已跟踪改动（仅历史未跟踪 run 工件保留，不删不动）。
- 回执：
  - commit：`9f7bd1c25`（领取登记）；实现/测试/证据 commit 见本条所在提交（消息含 `600`）。
    分支 `pc-repair-hint600`；不合 main、不 push、不 rebase、未 reset/clean。
  - 实现：`LessonConversation.tsx` +32（刷新/重进后当前步 knowledge `attempt>=1` 且内存无
    hint → 既有只读 `lessonHint` 恢复，与提交回执同一呈现位置；有反馈不请求/不覆盖；
    每 `step:attempt` 一次；available=false/失败保持通用兜底；不改判分/回执/相位）。
    同域单测 +4 条（32 测全过）；新增 `e2e/lesson-conversation-hint-reload.e2e.mjs`；
    对话 mock 增补只读 `/agent/lesson/hint` 路由（+19 行，e2e 装置面最小必要延伸，
    既有场景回执零变化；详见 REPORT §五）。
  - 红→绿：单测实现前 **exit 1**（2 failed / 30 passed：`lessonHint` 期望 1 实际 0）→
    实现后 **exit 0**（32/32）；e2e 基线组件 **exit 1**（刷新后仍通用兜底「还不对…」）→
    实现后 **exit 0**（hint 请求 0→1→2、console.error=0）。
  - 门：`npm run test -- --silent` **exit 0**（142 文件 / 1545 测）；plain `npm run test`
    exit 1 = 595 已登记的环境/装置问题（jsdom console 巨量输出触发 vitest worker RPC
    超时；非本次 diff；未把 silent 写成 plain 通过）；`npm run build` **exit 0**；
    五条既有乐局 e2e **全 exit 0**（端口 18812–18816；新 e2e 端口 18817；运行前核对
    18810–18819 / vite 5173–5185 空闲）。`coord/runs/600-LESSON-HINT-RELOAD-1/REPORT.md`。
  - 端测边界：零栈 webui + mock + Chromium；真栈刷新/重进留 lead 栈窗抽看；mock 仅
    s1 主用题种具体提示文案；恢复一次挂载一次只读（瞬时失败不自动重试，重进再试）；
    只覆盖 knowledge 当前步。不改 Go/引擎/scoreworkbench。
- 验收：**PASS**（lead，2026-12-02）。裁定见 [2026-12-02-600-LESSON-HINT-RELOAD-1-pass.md](../../rulings/2026-12-02-600-LESSON-HINT-RELOAD-1-pass.md)。
- lead 独立门禁 `lead-600`：vitest **142 files / 1545 tests** 0；build 0；五条 e2e 0/0/0/0/0（18895–18899）；新 hint e2e 18900 exit 0（`coord/runs/2026-12-02-repair-gate/lead-600-hint.log`）。
- 合入：claim `26d551048` + 实现/测试/e2e `3ff554ec8`（main）。
- 边界：零栈 webui；真栈刷新/重进 hint 呈现留 lead 栈窗；新 e2e 未进 `run-all`（接受）；只覆盖 knowledge 当前步。
