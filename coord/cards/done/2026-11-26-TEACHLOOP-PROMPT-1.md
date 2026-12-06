# TEACHLOOP-PROMPT-1：教学环 prompt 规则段

- 发卡：lead 主管决策流 / 2026-11-26 晚（用户裁定：讲解后留 LLM 讨论与征询，判分仍程序复算）
- 领取基线：`aa9481d68`（main）
- worktree / 分支：`D:/Vit_DAW_wt_teachprompt1` / `pc-teachprompt-1`
- 文件域（只准动这些）：`agent/rules/ruleset/**`（resources 下新增段 + 版本递增 + parity 测试）
- **禁动**：`agent/internal/**`、`agent/webui/**`、内容 YAML、其他 worktree

## 目标

新增一段「课程教学环」system prompt 段（ruleset 资源 + 版本递增 v4→v5，遵循 ruleset.go
现有分段/渲染/parity 机制），内容要求：

1. **角色**：在模拟课（乐局）中，你负责讲解与引导，不负责判分；判分由程序复算（引擎回执为准）。
2. **可用信息**：当前知识点（step_id/标题）、讲稿要点、听点、常见错误、材料/试听引用由系统注入
   （段内只写“如何使用注入的课程上下文”，不硬编码具体知识点）。
3. **教学环**：
   - 讲解后允许学生自由提问/讨论，先回应问题再推进；
   - 判断讲到位后**征询**「要不要做一道小测验？」；学生同意才调用 `lesson.enter_quiz`；
   - 测验回执（程序判分）决定下一步：通过→祝贺并询问是否进入下一知识点；未过→按回执提示/高亮/
     等价题引导，不重复讲同一段空话；
   - 任何时刻学生可继续提问，不被教学环打断。
4. **红线**：不替学生作答；不修改/猜测判分；不伪造讲解来源（只引用注入的讲稿与材料）；
  不承诺未接入的能力；不把缺材料说成已就绪。
5. **长度与口吻**：课堂口语、短句；一次不超过 3 段；不输出 Markdown 表格。

## 验收

- `cd agent && go test ./rules/... ./internal/agentloop -run 'Ruleset|Parity' -count=1`（或规则包现有测试）全绿。
- ruleset 版本递增且 parity 测试按现有约定更新（不得弱化既有断言）。
- 新段只依赖注入上下文，不含具体知识点/题号/答案。

## 停止条件

- 若 parity 机制要求改 `agent/internal/agentloop`（文件域外）才能通过 → 停，回报所需最小改动。
- 不启动任何进程/LLM/真栈。

## 回执（≤12 行）

基线/分支、新增段文件与字数、ruleset 版本变化、测试命令与退出码、与注入上下文的接口约定（字段名）。

## 执行回执（teachprompt1 / 2026-11-26）

1. 基线/分支：实际领取 HEAD `05ed03f6a`（worktree `D:/Vit_DAW_wt_teachprompt1` / 分支 `pc-teachprompt-1`；卡面 6 行写的 `aa9481d68` 与实际 HEAD 不一致，按实际记录）；代码 commit `1783d7a63`。
2. 新增段：`agent/rules/ruleset/resources/sections/shared.discipline.lesson_loop.txt`，**975 字**（2324 bytes，CRLF 与兄弟段一致）；段 ID `shared.discipline.lesson_loop` / version 1 / purpose `discipline` / applies_to `chat`+`neutral_family`（真实乐局轮走 free-state 中性族路径，故跨族）。
3. 版本：`ruleset.v4` → **`ruleset.v5`**（manifest.json；`schema_version` 保持 ruleset.v1）；段 ID 已进 `ruleset.go` 的 `postMigrationSectionIDs`，既有 parity 断言零弱化。
4. 测试（真实执行退出码）：`go build ./...`=**0**；`go test ./rules/...`=**0**（11 测试，含新增 `TestLessonLoopSectionRendersInBothFamilies`）；`go test ./rules/... ./internal/agentloop -run 'Ruleset|Parity' -count=1`=**0**（注：该过滤下 ruleset 包为 no tests to run，故另跑整包）；`go test ./internal/agentloop ./internal/chat -run 'Ruleset|Parity|PostMigration' -count=1`=**0**（embed 字节对拍 + fallback parity 两条都在内）；`./internal/contextruntime/carriers`=**0**、`./internal/contextruntime -run Lesson`=**0**、`./internal/promptruntime`=**0**；`go vet ./rules/...`=**0**。
5. 注入上下文接口约定（段内只引用、不硬编码）：`lesson_context`（schema `vit.edu_jam.lesson_context.v1`）→ `card{id,title}` / `node{id=step_id,title,goal}` / `assets[{id,kind}]` / `selected_clip{clip_id,track_id}` / `allowed[]` / `truncated`；讲稿侧写为“若随上下文给出”的 `teach.{points,text,listening_focus,common_mistakes,audition,check_question}`。段内无具体知识点、题号、答案或题库 id（测试用正则 `知识点\s*\d`、`第\s*\d+\s*(步|题)`、`s\d{1,2}-(main|equiv)` 守卫）。
6. 首次失败一处：新段 EOF 多一个换行，渲染时段间 join 使 chat 生产 system 比 embed 多/少一个 `\n`（`TestChatSystemMatchesRulesetEmbedByteForByte` 红一次）；去尾换行后全绿——非弱化断言，是段文件字节口径对齐。
7. 边界：只动 `agent/rules/ruleset/**`，未动 `agent/internal/**`；未启动任何进程/LLM/真栈。`gofmt -l` 仍列 `ruleset.go`/`ruleset_test.go` 为仓库既有 CRLF（`core.autocrlf=true`）所致，非本卡引入，未改换行风格。

## 主管验收（2026-11-26 晚）

- 验收通过：文件域未越界、主管独立复跑构建与测试全绿、diff 与回执一致。
- 分支已合入 main（merge commit 见 git log）；本卡移入 done。
