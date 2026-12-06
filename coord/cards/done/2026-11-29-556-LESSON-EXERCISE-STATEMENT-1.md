# 556 LESSON-EXERCISE-STATEMENT-1：实践步题面（文档字段 + 引擎透传 + 卡片组件）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗
- 派发确认：同 [553](../doing/2026-11-29-553-SCORE-ANSWER-CANVAS-1.md)（题面五部分：任务说明、范围、参照示例、作答区、判定说明）。
- 验收负责人：lead；题面措辞由用户在下一手测里程碑过目。
- 优先级 / 依赖：P0（展前必须）/ 无（与谱面编辑器线文件域不相交）。

## 背景（基线手测 2026-11-29）

用户指出实践步没有题目：学生只看到标题「实践一·自由曲线（第 1–2 小节）」、一句通用说明和硬条件，不知道要在谱上写出什么。

## 目标

1. **文档**：实践步（`practice1_form` ×4、`practice2_technique`、`practice3_reference`）各加 `exercise:` 块，**插在该步 `answer_track:` 之后**（远离 D3 分支改动的 `teach` 块，避免合并冲突）。字段：`task`（任务说明）、`scope`（范围：拍号与小节数）、`reference`（参照示例）、`criteria`（通过标准，数组）。模板 = s13：
   - `task`：在下面两小节里写一条「自由曲线」的旋律：先把所有音放在同一个音高上写节奏，再拖动改音高，让旋律有升有降。
   - `scope`：4/4 拍，第 1–2 小节（共 8 拍）
   - `reference`：教材第 29 页编创实践一第一行；本步试听
   - `criteria`：填满 8 拍 / 每个音的起点落在八分音符的格子上 / 至少 4 个音 / 既有上行也有下行
   其余各步的 `criteria` 必须与程序硬条件逐条对应（`internal/lessonjudge`：实践一节奏三条件 + 四种形态的音高条件；实践三「填满 16 拍、起点在十六分网格；音高无硬条件」；实践二按其判定），不列软条件；`task` 用课堂口吻，说清「写什么、写在哪、怎么算完」，不改任何事实（出处：`coord/lesson-designs/music-creation-unit2/LESSON-V2-DRAFT.md` 定稿与 `lessonjudge` 代码）。拿不准的措辞列入回执的存疑清单，不自行编事实。
2. **Go**：`lessondoc` 的 Step 增可选 `Exercise`（解析仍 fail-closed 拒绝未知字段；有值时 `task` 与 `criteria` 非空、单字段限长）；文档 → 引擎步配置 → `StepView` 增可选 `exercise`（`omitempty`）。旧文档 / 旧会话无此字段 = 缺席，行为不变。补三类测试：无字段的文档可解析且视图无该键、有字段往返一致、非法形状被拒；同步仓库文档校验测试。
3. **webui**：`lesson/types.ts` 的 `StepView` 增可选 `exercise`；新增展示组件 `lesson/ExerciseStatement.tsx`（任务说明 + 范围徽标 + 参照 + 通过标准；`data-lesson-exercise` 及各子块锚点）与单测；样式只向 `lesson.css` 追加新类名。**不改 `lesson/steps.tsx`**（挂载由谱面编辑器线做）。

## 文件域

`coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml`（仅上述各实践步的 `exercise` 块）、`agent/internal/lessondoc/**`、`agent/internal/lessonrun/**`，以及把文档转成引擎配置的既有代码（越域先报）、`agent/webui/src/lesson/types.ts`、`agent/webui/src/lesson/ExerciseStatement.tsx` 与测试、`agent/webui/src/lesson/lesson.css`（只追加）。不碰 `scoreworkbench/**`、`lesson/steps.tsx`、`LessonPanel`、`LessonConversation`。

## 自动门

- `go build ./...`；`go vet` 相关包；`go test ./internal/lessondoc ./internal/lessonbank ./internal/lessonrun ./internal/lessonrender ./internal/chat ./internal/agentloop -count=1`（全 0）。
- `agent/webui`：`npm run test`；`npm run build`（全 0）。

## 停止条件

需要改判分引擎；题面措辞与定稿事实冲突无法自行判定；D3 分支合并因此受阻。

## 备注

文档变更会改变绑定哈希，已绑定的手测工程需重新加载文档（预期行为）。

## 领取（2026-11-29 晚窗，lead 代登记）

- owner=`exercise556`（新线；免费车道 freeflash；PC；ZCode 主管会话派发）。worktree `D:/Vit_DAW_wt_exercise556`；分支 `pc-556-lesson-exercise-statement`；基线 main `51ce6bd01`（领取时工作树干净）。**零栈**：无启栈权。

## 回执（执行侧 exercise556，2026-11-29）

- commits `b5b34dcbf` + 主管审后的措辞小修 `c358989cd`。14 文件：YAML 六步 `exercise` 块（各插在该步 `answer_track:` 之后）；Go：`lessondoc`（`Exercise` 类型、非空与限长校验、`ExerciseBodies()`）、`lessonrun`（`ExerciseSpec`、`WithExerciseBodies` / `SetExerciseBodies`、`StepView.Exercise`）、`chat/server.go`（抽出 `lessonDocumentParsed()`，新增 `lessonDocumentExerciseBodies()`，启动时注入；越域已先报备）；webui：`types.ts`、新 `ExerciseStatement.tsx` 与测试、`lesson.css` 追加。
- 执行侧门：build、vet、六包 go test、vitest 1289、build 全 0；仓库文档校验测试过。
- 存疑与裁定：① s17 的通过标准按手法分支无法做成单列 → 维持「共同前提一条 + 三种已启用手法各一条」；② s15 / s16 的「四度以上」有歧义（判定含四度本身）→ 改「四度及以上」；③ s13 题干统一为「在第 1–2 小节里写」。`teach` 块里仍有 5 处「四度以上」，属 D3 分支的改动域，未动，知会 D3 审稿。

## 验收（lead，2026-11-29 晚窗）

- **零栈腿 PASS，合入 main `9c61487c8`**（[裁定](../../rulings/2026-11-29-556-LESSON-EXERCISE-STATEMENT-1-pass.md)）。主管审两轮后通过；主管复跑 go build 0、vet 0、六包测试 0，vitest 1289 与 build 0。
- 六步题面原文：`coord/runs/556-LESSON-EXERCISE-STATEMENT-1/EXERCISES.md`，**措辞待用户在手测里程碑过目**。
- 不稳定登记（AGENTS §11）：主管首次全量 vitest 出现 1 条卸载后未捕获异常（`scoreworkbench/ScoreWorkbenchPanel.test.tsx`：`window is not defined`，React 调度任务在 jsdom 拆除后触发）；556 的 diff 不含 `scoreworkbench`；隔离复跑 0、整包复跑 0；原始输出 `coord/runs/2026-11-29-gate/556_vitest.log`。清理并入谱面编辑器线（555）。
- **未做**：组件未挂载（由谱面编辑器线在 `PracticeStep` 挂载）；文档哈希已变，旧手测工程需重新加载文档；D3 分支与当前 main 仍可无冲突合并（`git merge-tree` 核对）。卡归档 done。
