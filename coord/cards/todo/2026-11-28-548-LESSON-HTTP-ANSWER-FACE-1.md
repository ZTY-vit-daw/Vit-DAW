# 548 LESSON-HTTP-ANSWER-FACE-1：HTTP 面乐局回执是否把答案发到前端（先核后修）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：主管开卡（[543 裁定](../../rulings/2026-11-28-543-LESSON-TOOL-RESULT-REDACT-1-pass.md)的登记项）。
- 验收负责人：lead。
- 优先级 / 依赖：**P2（展后）/ 触发 = 12/4 定稿 push 之后**（第一步 P1 已完成）。

## 背景

543 只脱敏「模型工具结果」这一条出口，并登记：`/agent/invoke` 面的 lesson.* 回执仍带 `answer` / `click_ordinals` / `highlight_ordinals` 给调用方；`/agent/lesson/*` 端点未逐一核对。

## 第一步（只读）

列出所有把题目载荷发给前端的 HTTP 端点及其消费方：webui 是否依赖 `answer` / `highlight_ordinals` 做呈现或判定；判分是否已在服务端完成。产出清单与建议（`coord/runs/548-HTTP-ANSWER-FACE-1/REPORT.md`）。

## 第二步（主管确认后）

若前端不依赖 → 端点回执去答案；若依赖 → 改为服务端判定后只下发结果，不下发答案。

## 停止条件

需要改判分引擎或前端作答交互语义 → 上交。

## 第一步领取（2026-11-29 晚窗，lead 代登记）

- owner=`httpface548`（新线；免费车道 freeflash；PC；ZCode 主管会话派发）。**只读**：主检出只读，不建 worktree，不改源码，不启任何进程（今晚真栈 = 用户基线手测 + 550）。
- 范围在卡面基础上加一项：除 HTTP 端点外，一并核对**发往前端的事件流**（agent events / 轨迹 / shadow 等会把工具结果带到界面的通道）里是否有带答案的 `lesson.*` 工具回执——543 只脱敏了模型工具结果这一条出口。
- 产出：`coord/runs/548-HTTP-ANSWER-FACE-1/REPORT.md`（端点 / 字段 / Go 锚点 `文件:行号` / webui 消费方锚点 / 是否依赖答案字段 / 判分是否在服务端 / 建议）。只出清单与建议，第二步等主管确认。

## 第一步验收（lead，2026-11-29 晚窗）

- **PASS**：[裁定](../../rulings/2026-11-29-548-HTTP-ANSWER-FACE-1-step1-pass.md)。带答案字段出口 5 个；webui 不依赖 `answer` / `click_ordinals`；事件流干净。
- **第二步展后再做**（触发 = 12/4 push 之后）：装置的脚本学生靠 HTTP 回执里的答案作答（`scripts/lesson_e2_stackwindow.py:266-275`），去答案前必须先给它换答案来源；设计要点见裁定。卡回 todo。
