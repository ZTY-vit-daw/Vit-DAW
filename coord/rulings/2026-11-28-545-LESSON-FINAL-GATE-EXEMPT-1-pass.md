# 裁定：545 LESSON-FINAL-GATE-EXEMPT-1 — pass（2026-11-28 晚窗，lead）

- 合入：main `7f5b13dda`（分支 `pc-lesson-chat-wire-2` @ `5b9521432`）。
- 内容：
  - A2：`messageLoopFinalIssue` 在活跃乐局会话轮跳过 MIDI 前提分支（media / compressor / mix.observe 分支保留）。
  - A4：乐局轮零 JSON 候选且无工具调用标记的口语回复按 final 收下，不烧修复调用；DSML 包裹的合法 JSON 直解。
- 主管验收返工一次：A4 初版的工具调用标记探测认不出真轨里 DeepSeek 的原生形态 `<｜DSML｜ invoke …>`（调用体为空），会把工具调用当纯文本终答吞掉，可能让同意轮倒退；执行侧改为保守取向（不区分大小写的 `invoke` / `dsml` / `<tool` / `function` 词面 + 正则 `<.{0,16}invoke`），并以真栈原文补测试。
- 主管复跑全绿（返工后 `5b9521432`：go build / vet / chat·agentloop）。抽审：A2 位置在三个保留分支之后、MIDI 分支之前；非乐局轮四条不变性钉 + 字节锁定与 parity 测试零改动。
- 真栈证据：535 复验轮 4——每轮响应 2–6 秒（此前 10–40 秒），无占位句，run 3 整条旅程通过。证据 `coord/runs/545-LESSON-FINAL-GATE-EXEMPT-1/`。
- 余项（未做，候用户）：A1 前提随消息刷新、A3 独立预算、B 独立乐局对话路径。
