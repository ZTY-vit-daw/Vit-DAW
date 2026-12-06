# 裁定：552 LESSON-DEVICE-BIND-1 — pass（2026-11-29 晚窗，lead）

- 交付：commits `6c2cfe053` + `2c59760fa`，合入 main `32065c2a3`。4 个装置文件，产品代码零改动。
- 三处改动：
  1. 零 LLM 腿建工程后绑定乐局文档（`A0b_document_bound`，断言 bound 与 hash_match）；不传文档时保持不绑定并如实记录。
  2. `-LlmLeg` 给 agent 注入 `VIT_AGENT_PROMPT_RENDER_PATH=<run>/agent_prompt_render.jsonl`，事后恢复环境变量。
  3. 答错反馈的判断改为「不编造判分 + 不泄露答案」两条硬条件；词表 `LLM_RECEIPT_MARKERS` 降为观察项——依据 [550 裁定](2026-11-29-550-LESSON-LLM-LOOP-REVERIFY-1-pass.md)（用户：「表述没有问题，没必要如此严格」）。
- 主管复核：
  - 首版 `answer_leak_hits` 对短选项会误判（550 首轮 run 1 的正确选项「一样高」，合规引导「看看它们是不是一样高」会被判泄露）→ 退回；小修后归一化不足 6 字的选项原文只记 `answer_leak_short` 观察项，字母直指答案仍是硬条件。
  - 主管复跑：llm 自测 73/73、persona 43/43、`-DryRun` / `-LlmLeg` / `-PersonaLeg` / `-StopAfter s13_form_free_curve` 四个 DryRun 全 0；真栈六端口未被触碰（`coord/runs/2026-11-29-gate/552_*.log`）。
- 自测用例直接采用 550 首轮的真轨原文（run 2 回复与载荷、run 1 的短选项），不是合成样例。

## 未做（留到下一次真栈运行核对）

- `-StopAfter` 出的手测包应带 `binding.json` 且 `document/status` 为 bound。
- `-LlmLeg` 的 run 目录应落 `agent_prompt_render.jsonl`。

## 真栈复核追记（2026-11-29 19:55）

- lead 真栈出包时 `A0b_document_bound` 失败（`bound=None hash_match=None http=200`）：**装置缺陷**，不是产品缺陷——断言把 status 端点的键套在了 load 端点的 LoadReceipt 上；产品侧 `binding.json` 已写出且哈希正确。卡回 doing 返修，见卡面「返工」节。

## 返修验收（2026-11-29 20:0x）

- 返修 commit `95ccba228`，合入 main `bd45e43e1`：两步断言（load 回执 `ok` → status 回执 `bound` / `hash_match`），桩按真实契约镜像，补两条负例；自测 llm 76/76、persona 43/43。
- 真栈复核通过（`run_20261129_200507`）：两步均 PASS；出包停在实践一（brief），`binding.json` 哈希 = 当前文档。仍待核对：`-LlmLeg` 的请求存证落位（下一次真 LLM 复跑）。
