# 裁定：548 LESSON-HTTP-ANSWER-FACE-1 — 第一步 pass；第二步展后再做（2026-11-29 晚窗，lead）

- 交付：`coord/runs/548-HTTP-ANSWER-FACE-1/REPORT.md`（60 行），24 个 `/agent/lesson/*` 端点 + `/agent/invoke` 5 个 lesson 工具逐个核对，带 `文件:行号`，读码确认与推断分开标；全程只读、零栈。
- 主管抽查（4/4 属实）：
  1. `agent/internal/chat/lesson_teaching.go:530-542` — `req.Source != "http"` 才脱敏，HTTP 源回执原样（即 543 登记项）。
  2. `agent/internal/lessonrun/engine.go:773` — `highlight.ordinals` 直接取 `payload.ClickOrdinals`（答错两次后的高亮即答案位置，Q5 设计面）。
  3. `scripts/lesson_e2_stackwindow.py:266-275` — 装置的脚本学生用回执里的 `answer` / `click_ordinals` 构造正确作答。
  4. `agent/internal/chat/lesson_teaching.go:575-593` — 脱敏函数 JSON 往返失败时返回 `stripped=false`，调用方原样放行（fail-open）。

## 结论

- **第一步 PASS。** 带答案字段的出口 5 个（enter_step、submit_answer 的 highlight 与 equivalent、equivalent、continue、invoke 的 HTTP 源）；webui 不读 `payload.answer` / `click_ordinals`（渲染纪律在位），判分全在服务端；事件流干净（agent events 只收模型源且经 543 脱敏后才发出，webui 只渲染工具名）。
- **第二步不在展前做，触发 = 12/4 定稿 push 之后。** 理由：
  1. 学生侧只能在开发者工具里看到答案字段，不影响课堂呈现，不是展演阻断项。
  2. 去答案要同时动引擎回执四处、webui 类型与装置。装置的脚本学生靠 HTTP 回执里的答案作答，535 / 550 及后续每次真栈验证都用它；答案来源不换，装置全红。展前动它风险大于收益。

## 第二步设计要点（届时派卡用）

- 引擎回执边界做瘦身投影：`EnterReceipt.Payload` / `EquivalentReceipt.Payload` / `ContinueReceipt.Payload` / `AnswerReceipt.Equivalent`，仿 530 TeachPayload 先例，配负例断言。
- 装置换答案来源：由 lessonbank 导出答案侧车（Go 小工具），`lesson_e2_stackwindow.py` 读侧车而不读回执；先于端点去答案落地。
- `/agent/invoke` HTTP 源复用 543 的同一脱敏。
- `highlight.ordinals` 是 Q5 教学设计（答错两次后高亮答案位置），去它等于改教学语义，届时单独请用户裁定。
- R1 脱敏 fail-open 改 fail-closed（当前类型下不可达，但红线路径应关死）。
- `material_score`（谱面渲染必需）、`hint` 不动。
