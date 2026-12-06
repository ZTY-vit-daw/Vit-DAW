# 566 EDITOR-GENERIC-PALETTE-1 A 段验收裁定（B 继续）

- 日期：2026-12-02
- 卡：[566](../cards/doing/2026-11-29-566-EDITOR-GENERIC-PALETTE-1.md)（A 段；B 段同线继续，卡保持 doing）
- 执行：`scoreedit553`；分支 `pc-repair-563-566`；执行 commit `df43e993`
- 合入：main `efba6e93b`（lead cherry-pick）
- 验收：**A PASS / 整卡未完成**（B 未做）

## 一、改动复核（14 文件，+466 行）

- **课程文档**：s13–s16 四个 practice1 步各加 `answer: { grid: eighth }`；新 sha256 `9a255ac40313a07f3bc341625a04e023a3dd1186fa00bdce58947e7ea5c70536`。practice2/3 不声明 → 缺省十六分（与判分现状一致）。
- **越域（已批准）**：`agent/internal/chat/server.go` 仅两处——启动 `SetAnswerBodies` + `lessonDocumentAnswerBodies()`，照 556 `ExerciseBodies` 同型；同批新增 `chat/lesson_answer_wire_test.go`（文档→引擎→StepView 透传）。无其他 chat 改动。
- **lessondoc**：`Answer` 块解析（未知字段 fail-closed）、校验（grid 闭集、durations 符号名闭集/去重/条数/仅实践步）、`AnswerBodies()`。
- **lessonrun**：`AnswerSpec`、`StepConfig.AnswerGrid/AnswerDurations`、`With/SetAnswerBodies`（配置副本 + durations 深拷贝，不污染调用方）、`StepView.answer_grid/answer_durations`（omitempty，summary/enter/state 同源）；`judgePractice` 的网格从 `cs.AnswerGrid` 读（`lessonjudge.ParseGrid`：空=缺省十六分，非法 fail-closed）。
- **lessonjudge**：新增 `Grid` 闭集与 `ParseGrid`；`JudgePractice1Rhythm` / `JudgePractice3Rhythm` 改为接收 `Grid`，删掉 subd 2/4 与「八分/十六分」硬编码。**本课条件 ID 与白话逐字不变**（p1 `starts_on_eighth_grid`、p3 `starts_on_sixteenth_grid`）。
- **webui**：`StepView.answer_grid/answer_durations` 类型；`PracticeStep` 删掉 `kind.startsWith("practice1")` 硬编码，改读数据；`ScoreWorkbenchPanel` 新增 `allowedDurations` 入参 + `parseAnswerDurations`/`defaultDurationChoices`（声明清单权威、保持顺序；缺省=网格全部可用时值）。
- **测试**：lessondoc `TestRepoCourseAnswerGridPins21Steps`（4 个 p1 声明 eighth、其余 17 步无 answer；注入 DefaultCourse 后 21 步网格与 566 前隐式口径一一对应）；lessonrun `TestJudgePracticeRhythmGridFromStepConfig`（缺省十六分 / 声明 eighth / 非法 fail-closed）；lessonjudge 网格参数化正负例；webui 面板 6 测 + steps 4 测；e2e O 断言（s13 声明→时值面板四分/八分）。

## 二、独立门禁（lead）

命令：`gate-webui.sh /d/Vit_DAW_wt_scoreedit lead-566a-r2 18885 --go "./internal/lessondoc ./internal/lessonrun ./internal/lessonjudge ./internal/chat ./internal/lessonrender"`

| 步骤 | 结果 |
|---|---|
| go build | 0 |
| go vet `-unsafeptr=false` | 0 |
| go test 5 包 `-count=1` | 0 |
| vitest | 139 files / 1502 tests，0 |
| webui build | 0 |
| 五条乐局 e2e（conversation/practice/final/closing/journey） | 0 / 0 / 0 / 0 / 0 |

- 首轮 `lead-566a` 的 `GO_VET_EXIT=1` / `GO_TEST_EXIT=1` 是 lead 传参少了 `./`（包名被 Go 当标准库路径），**非代码失败**；未采信，用 `lead-566a-r2` 为准。
- worktree 在门禁期间 `STATUS_LINES=0`（B 已按 lead 要求暂停，未污染）。

## 三、行为与交付边界

- 本课 21 步行为不变：p1=eighth、p3=缺省 sixteenth；条件 ID/白话逐字一致；判分对照测试钉住。
- **文档哈希已变**：任何绑定旧 `4fb24ec8…` 的工程在新代码下会 `hash_match=false`，真栈栈窗必须先重绑；Edu 1.0 包按用户口径只作保底、不重出。
- A 的 durations 闭集已接受 `whole/half/dotted_half`，但 A 面板只支持 1/2/3/4/6；B 补映射与长时值按钮，回执须写明该边界。
- `SetAnswerBodies` 只覆盖命中的步、不清除旧值（与 556 `SetExerciseBodies` 同型）；文档热重载的通用化留 583，不在 A 的范围。
- 端测边界：Go/单测 + mock agent + Chromium 浏览器级 DOM；未起真实内核栈。真栈端到端（新文档重绑 + 实践一/三判分 + 编辑器网格）并入 lead 栈窗。

## 四、处置

- A 合入 `efba6e93b`；B 继续（卡保持 doing）；B 完成后再出整卡验收。
- 不改变 563/595/574/597/598 的口径。
