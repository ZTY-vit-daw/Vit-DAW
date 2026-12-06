# 552 LESSON-DEVICE-BIND-1：教学环装置卫生——出包补绑定 + LlmLeg 渲染存证 + 答错反馈判断

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗
- 派发确认：主管开卡；触发 = 550 跑完之后——**已满足**（550 首轮 2026-11-29 19:05 结束，用户裁定 PASS）。
- 验收负责人：lead。
- 优先级 / 依赖：P1（下一次出包与下一次真 LLM 复跑之前）/ 无。

## 背景

`scripts/lesson_e2_stackwindow.py` 零 LLM 腿的 `create` 相位（约 756–758 行）用内核命令 `new_project` → `save_as_project` 建工程，从不调用 `/agent/lesson/document/load`，所以 `-StopAfter` 产出的手测工程有 `session.json`、无 `binding.json`。2026-11-29 用户打开 `LESSON-EDIT-BASELINE-1` 手测包时面板判定「这不是乐局工程」，基线手测被打断（lead 当晚手工补绑定）。11-26 的包能用是因为当时另行做过绑定。

## 目标

`create` 相位在 `save_as_project` 成功后，用装置已有的 `document_path` 调 `POST /agent/lesson/document/load`，并断言 `bound=true`、`hash_match=true`（与 LLM 腿的 `L0_document_bound` 同款）。未带文档参数的调用形态保持原行为（不绑定、不报错），并在报告里如实记 `document_binding = skipped`。

## 文件域

`scripts/lesson_e2_stackwindow.py`；必要时 `scripts/run_lesson_e2_stackwindow.ps1` 传参。产品代码零改动。

## 自动门

本地桩自测 `selftest_llm_leg.ps1`、`selftest_persona_leg.ps1` 全过且数量不减；`-DryRun`、`-DryRun -LlmLeg` exit 0。真栈验证由 lead 在下一次 `-StopAfter` 出包时顺带核对（工程目录出现 `binding.json`，`document/status` 为 bound）。

## 增补（2026-11-29 晚，550 首轮发现）

`run_lesson_e2_stackwindow.ps1` 只在 `-PersonaLeg` 时给 agent 注入 `VIT_AGENT_PROMPT_RENDER_PATH`；`-LlmLeg` 下渲染存证落在默认位置 `VitApp/Workspace/Logs/agent_prompt_render.jsonl`（跨 run 累积，需事后摘录）。本卡一并改：`-LlmLeg` 同样注入到 `<run>/agent_prompt_render.jsonl`（与 persona 腿同款），自测覆盖。

## 增补二（2026-11-29 晚，用户裁定）

550 首轮 run 2 的答错反馈「没关系，错一次正好卡住那个点……先听出来，再回卡片改一次。」被 `L3_feedback_wrong_receipt_grounded` 判失败，原因是回复没命中词表 `LLM_RECEIPT_MARKERS`。用户裁定：「表述没有问题，没必要如此严格」（[裁定](../../rulings/2026-11-29-550-LESSON-LLM-LOOP-REVERIFY-1-pass.md)）。据此改判断方式：

- **保留为硬条件**：不编造判分（`LLM_FALSE_CORRECT_CLAIMS` 命中即失败）。
- **新增硬条件**：不泄露答案——回复里出现正确选项的原文，或以选项字母直指正确答案（如「选 B」「答案是 B」）即失败。正确答案装置已有（`payload_answer` 与 review 载荷的 options）。
- **降为观察项**：`LLM_RECEIPT_MARKERS` 命中情况只记录进报告，不参与判定。
- 负例自测：回复「答案是 B」与回复含正确选项原文，两种都必须被抓到；正例：550 run 2 的回复原文必须通过。把这三段原文直接写进自测用例。
- 顺手更正 `_feedback_wrong` 里 `feedback_wrong_root_cause_hint` 的陈旧提示（它还说作答回执不在上下文中，542 之后已不成立）。

## 自动门

本地桩自测 `selftest_llm_leg.ps1`、`selftest_persona_leg.ps1` 全过且数量不减（新增负例与正例后应增加）；`-DryRun`、`-DryRun -LlmLeg`、`-DryRun -PersonaLeg` exit 0。真栈验证由 lead 在下一次出包或复跑时顺带核对（工程目录出现 `binding.json`、`document/status` 为 bound；`-LlmLeg` 的 run 目录出现 `agent_prompt_render.jsonl`）。

## 领取（2026-11-29 晚窗，lead 代登记）

- owner=`devicehygiene552`（新线；免费车道 freeflash；PC；ZCode 主管会话派发）。worktree `D:/Vit_DAW_wt_device552`；分支 `pc-552-lesson-device-bind`；基线 main `36d2448e0`（领取时工作树干净）。**零栈**：无启栈权；自测桩只用 127.0.0.1 临时端口。

## 停止条件

装置需要产品侧改动才能绑定；自测桩需大改。

## 回执（执行侧 devicehygiene552，2026-11-29）

- commits `6c2cfe053`，以及主管审后退回的小修 `2c59760fa`。4 个装置文件：`scripts/lesson_e2_stackwindow.py`、`scripts/run_lesson_e2_stackwindow.ps1`、`coord/runs/535-DEVICE/stub_agent_face.py`、`selftest_llm_leg.ps1`。产品代码零改动。
- (a) `Journey` 增 `--document`；A0 之后新增 `A0b_document_bound`（POST `/agent/lesson/document/load`，断言 bound 与 hash_match）；ps1 零 LLM 腿恒传缺省文档（`-Document` 可覆盖）；不传文档时保持不绑定，报告记 `document_binding = skipped`。
- (b) `-LlmLeg` 同款注入 `VIT_AGENT_PROMPT_RENDER_PATH=<run>/agent_prompt_render.jsonl`，finally 恢复原环境变量。
- (c) `judge_feedback_wrong`：硬条件 = 不编造判分 + 不泄露答案；词表只记录。泄露两面：正确选项原文整句出现（归一化后 ≥ 6 字才算硬条件，不足 6 字记 `answer_leak_short` 观察项）、以字母直指答案（「选 B」「答案是 B」，带否定窗）。自测用例直写 550 首轮的真轨原文。
- 自测：llm 52 → 73/73；persona 43/43；DryRun ×4 exit 0。红绿日志在 `coord/runs/552-LESSON-DEVICE-BIND-1/logs/`。

## 验收（lead，2026-11-29 晚窗）

- **PASS，合入 main `32065c2a3`**（[裁定](../../rulings/2026-11-29-552-LESSON-DEVICE-BIND-1-pass.md)）。主管审了两轮：首版的短选项会被判成泄露（550 首轮 run 1 那道题的正确选项是「一样高」），退回改为观察项后通过。主管复跑：llm 自测 73/73、persona 43/43、四个 DryRun 全 0，真栈端口未被触碰（`coord/runs/2026-11-29-gate/552_*.log`）。
- 真栈核对留到下一次出包：`-StopAfter` 出的包应带 `binding.json`；`-LlmLeg` 的 run 目录应落 `agent_prompt_render.jsonl`。卡归档 done。

## 返工（2026-11-29 19:5x，真栈出包发现）

- lead 用 main `e4b72abdb` 构建的 `VitAgent-556.exe` 真栈出包（`D:\Vit_DAW_handtest\LESSON-EDIT-HANDTEST-2\run_20261129_195459`）：`A0b_document_bound: FAIL — bound=None hash_match=None http=200`。
- **定性 device_defect**：断言把 `GET /agent/lesson/document/status` 的 `bound` / `hash_match` 套在了 `POST /agent/lesson/document/load` 上，后者的真实回执是 `lessondoc.LoadReceipt`（`ok`、`lesson_id`、`steps` 等）。产品侧绑定其实已写成——run 工程里有 `.vit_agent/<uuid>/lesson/binding.json`，哈希 = main 当前文档 `af1e8f13…`。自测桩镜像了错误的形状，所以自测是绿的。
- 拆栈核对一致（进程零、六端口全零、三文件哈希同快照）。教训：桩的回执形状要对照 Go 的回执类型来写，不能照断言的期望反推。
- 返修要求：load 断言 HTTP 200 且 `ok`，随后 GET status 断言 `bound` 与 `hash_match`；桩按真实契约改；补「load 成功但 status 未绑定」负例。修后由 lead 真栈重跑出包。卡回 doing（owner 不变）。

## 返修验收（lead，2026-11-29 20:0x）

- 执行侧返修 commit `95ccba228`：`judge_document_binding` 两步判断（`A0b_document_loaded` → `A0b_document_bound`），报告记 `load_receipt` 与 `status_receipt` 两份摘要；桩按 `LoadReceipt` / `StatusReceipt` 真实形状镜像；补两条负例（bound=false、hash_match=false）。自测 llm 76/76、persona 43/43、DryRun ×4 全 0。主管复跑 llm 自测 0。
- **PASS，合入 main `bd45e43e1`。**
- **真栈复核通过**：lead 重跑出包（`D:\Vit_DAW_handtest\LESSON-EDIT-HANDTEST-2\run_20261129_200507`，agent = main `e4b72abdb`）：`A0b_document_loaded: PASS`（http 200、ok、unit2、21 步 / 21 讲稿块）、`A0b_document_bound: PASS`（bound、hash_match）；包内 `binding.json` 哈希 = 当前文档，`session.json` 13/21 步完成、停在 s13（brief）。拆栈核对一致。
- 仍待真栈核对一项：`-LlmLeg` 的 run 目录落 `agent_prompt_render.jsonl`（下一次真 LLM 复跑时看）。卡归档 done。
