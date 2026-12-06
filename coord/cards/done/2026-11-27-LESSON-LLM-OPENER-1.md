# LESSON-LLM-OPENER-1：C 层——AI 现场说开场白（教师人设 + A 层回退）

- 发卡：DSH 主管决策流（lead）/ 2026-11-27 19:4x。依据用户 19:44 口径：**先按 C 试，教师人设提示词前置；控制不住再回 A**。
- 派发确认：用户 2026-11-27 19:44「今晚至少完成到 C 层」。
- 验收负责人：lead；用户真栈目检。
- 优先级 / 预估 / 依赖：P0 / 2–3 小时（今晚）/ 依赖 `LESSON-LLM-WIRE-1`（已合 `e4060af2`）、D6-A 会话面（已合）。
- 目标：进入讲解步时，由真实 LLM 依据「已核对材料」现场生成 1–3 句开场白，随 `enter_step` 回执返回；对话面优先显示它，失败/超时/不合格时**静默回退**到 `teach.text`。开关默认关，演示窗口再打开。

## 一、红线

1. **不改 `agent/internal/lessonrun`**（D4-min 正在改 engine.go，避免冲突）；回执加字段在 HTTP 层完成。
2. 只对 `mode=work` 且 kind ∈ {opening, knowledge} 生成；`review`/`redo` 不生成、不缓存命中（redo 可复用缓存但不得新调用）。
3. 模型只拿到材料，不拿题库答案/选项/题号；输出必须过校验，不合格就丢弃。
4. 失败静默回退，不影响 `enter_step` 成功；不得把 LLM 错误暴露成课程错误。
5. 开关 `VIT_LESSON_LLM_OPENER=1` 才启用；默认关。

## 二、实现

### 1. 生成器（Go，`agent/internal/chat/lesson_opener.go` 新增）

- `lessonOpenerEnabled()`：读 env，`1/true/on/yes` 为真。
- `Server.lessonOpenerFor(ctx, projectPath, projectUUID, stepID) string`：
  - 读绑定文档（`lessondoc.LoadBinding`+`ReadDocument`），取该步 `teach` 的 points/text/score/audition 与 `brief.audience`；
  - 组 prompt（见 §三）；
  - `s.llm.CompleteRequest(ctx, s.llmConfig(), llm.Request{...})`，`temperature=0.4`、`max_tokens=220`、`context.WithTimeout(2500ms)`；
  - 校验（见 §四）；通过则返回，任何失败返回 `""`；
  - 缓存：`map[string]string` + `sync.Mutex`，键 `project_uuid|step_id|document_sha256`，上限 64；命中不再调用。
- 在 `handleLessonEnterStep` 成功回执后（仅 `mode=work`、kind 合格、开关开）：把回执 marshal 成 map，additive 写入 `"opener": <string>`，再 `writeJSON`。不改 `lessonrun` 类型。

### 2. UI（`agent/webui/src/lesson/conversation/`）

- `types.ts` 的 `EnterReceipt` 增 `opener?: string`（additive）。
- `LessonConversation` 渲染节点时：若 `receipt.opener` 非空，先渲染
  `<p className="lesson-conv-speech" data-lesson-conv-opener>{opener}</p>`，
  并把传给 `TeachBodyCard` 的 `teach` 复制成 `{...teach, text: ""}`（保留 points/谱例/试听/图片；**不改 `steps.tsx`**，避免与 D4 冲突）。
- 无 opener 时行为逐字不变；`data-lesson-conv-opener` 供 e2e。
- 组件测试：有 opener 时显示且 teach.text 不重复；无 opener 时旧渲染不变。

## 三、教师人设提示词（首版，用户可改）

```text
你是 Vit，一位带高二学生上音乐模拟课的老师。现在要开始讲这一小节。

只输出你对学生说的开场话本身：1–3 句，口语短句，像当面说话；总长不超过 120 个汉字。
先给一个学生马上能做的动作（听哪一小节、看哪段谱、比较哪两个音），再给这一小节的结论或术语。
只用下面「备课材料」里的已核对事实；不要补充材料外的说法；不要说「教材里说」除非材料明确写了。
不要提「讲稿/稿子/材料/资产 ID/题号」；不要提前说题目答案；不要替学生答题。
如果这一小节是实践或收尾，直接用一句话说清这一步要做什么。
不要输出标题、列表、Markdown、引号包裹的整段话。
```

备课材料片段（按步拼装）：课程名、教学对象、本步标题/类型、已核对要点（`teach.points`）、讲稿参考（`teach.text`，标注「参考，不要逐字念」）、材料引用（谱例/试听的小节范围，**不给内部 ID**）。

## 四、输出校验（任一不合格 → 丢弃回退）

- 去首尾空白后长度 8–180 字；含换行 ≤ 2；不含 Markdown 标记（`#`、`- `、`*`、`|`）。
- 不含内部串：`-v2`、`pitch-`、`score`、`asset`、`step_`、`题号`、`答案是`、`选项`、`A.`、`B.`、`C.`。
- 不含「讲稿」「稿子」「材料」「资产」四个词（避免元话语）。
- 不包含 `teach` 之外的教材断言无法自动核验——由人审兜底；本卡只做形状与禁用词校验。

## 五、文件域

- 新增 `agent/internal/chat/lesson_opener.go`、`lesson_opener_test.go`。
- `agent/internal/chat/server.go`（仅 `handleLessonEnterStep` 回执注入一处）。
- `agent/webui/src/lesson/types.ts`、`agent/webui/src/lesson/conversation/LessonConversation.tsx` 及测试。
- 工件 `coord/runs/LESSON-LLM-OPENER-1/`。
- 越域（lessonrun/engine、steps.tsx、LessonPanel）先停卡上报。

## 六、验收（全 exit 0）

1. `cd agent && go build ./...`
2. `go test ./internal/chat -run 'Test.*LessonOpener' -count=1`：开关关=无 opener；开关开=有 opener；LLM 超时/报错=无 opener 且 enter_step 仍成功；禁用词/超长=丢弃；缓存命中不重复调用。
3. `go test ./internal/chat -run 'Test.*Lesson' -count=1`
4. `cd agent/webui && npm run test -- src/lesson && npm run build`
5. 真栈（lead 窗口）：开 `VIT_LESSON_LLM_OPENER=1` 重建 agent，进 s1，节点显示 LLM 开场白；关开关时回退 `teach.text`。

## 七、停止条件

- 需要改 lessonrun/engine 或 `steps.tsx`；
- 生成耗时导致 `enter_step` >5s（超时回退后仍慢，需改异步/缓存策略）；
- 输出多次含事实错误（交用户裁定是否回 A）。

## 八、回执

worktree/分支/基线、改了什么、命令与退出码、人设提示词最终文本、真栈是否验证、未覆盖项。

## 九、执行回执（执行子代理 lessonopener，2026-11-27 19:4x–19:5x）

- `D:/Vit_DAW_wt_opener` / `pc-lesson-opener` / 基线 `69df8b220`（领取时工作树干净）；task-11；未提交 git（留 lead）。
- Go：新增 `agent/internal/chat/lesson_opener.go`（env 开关、材料读取、人设 prompt 逐字、`max_tokens=220` + 2.5s 总预算、形状/禁用词校验、`sync.Mutex` 缓存 键 `project_uuid|step_id|document_sha256` 上限 64）；`server.go` 仅 `handleLessonEnterStep` 回执注入一处（marshal→map additive `opener`，不改 lessonrun 类型）；新增 `lesson_opener_test.go` 9 例。
- UI：`types.ts` 增 `EnterReceipt.opener?`；`LessonConversation` 有 opener 先渲染 `<p class="lesson-conv-speech" data-lesson-conv-opener>`，teach 复制为 `{text:"", points:[]}` 传 `TeachBodyCard`（lead 追加：会话面一律不呈现要点列表；正文/谱例/试听/图片照旧，steps.tsx/LessonPanel 不动）；无 opener 时正文逐字不变；`mergeReceiptContent` 保留 opener；轨迹摘要优先 opener。组件测试新增有/无 opener 两例 + 要点不呈现断言。
- 验收（全 exit 0，日志 `coord/runs/LESSON-LLM-OPENER-1/logs/`）：`go build ./...`；`go test ./internal/chat -run 'Test.*LessonOpener'`；`go test ./internal/chat -run 'Test.*Lesson'`；`npm run test -- src/lesson`（99 tests）；`npm run build`。
- 人设提示词：首版未改（卡 §三逐字）。缓存键：`project_uuid|step_id|document_sha256`。
- 偏差/未覆盖：① temperature=0.4 未落请求体——`llm.Request` 无 per-request temperature（走全局 env/默认 0.2），未越域改 `internal/llm`；② redo 按「不生成」处理，未接缓存复用；③ 真栈与渲染面端侧烟测留 lead 窗口；④ 事实错误仅人审兜底（卡 §四）。


## 九、v2 迭代与用户裁定（2026-11-27 20:0x）

- 用户首轮真栈目检（19:59）：遥测两条 `source=lesson_opener`（601ms/1070ms，42 tokens）证明是模型现场话；用户评「表达质量太次」。
- 主管诊断：v1 提示词过松（1–3 句、无示例、允许总结路线）。`deepseek-v4-pro` 在 2.5s 预算内两次 `context deadline exceeded`，不可用于现场。
- v2（`506f4fd9a`）：1–2 句/≤70 字；第一句只给一个动作、第二句只给本步结论；禁止总结整节课/预告后面；加两条语气示例；材料块显式「谱例有/无、试听有/无、教材页图有/无」；句末标点 ≤3；新增 `VIT_LESSON_LLM_OPENER_MODEL`（可选模型覆盖）与 `VIT_LESSON_LLM_OPENER_DEBUG`（把接受/拒绝原文写日志）。
- v2 采样（flash）：开场「请先看教材这页上的例谱，比较相邻两个音的音高走向。旋律是音高和节奏一起构成的。」；同音反复「听开头第 1 小节的四个八分音符，它们停在同一个高度上吗？这就是同音反复。」
- 用户裁定：「v2 的效果还可以」→ C 层验收通过，保留开关默认关、演示时开；21 页固定台词按同风格重写作为 A 层回退。
