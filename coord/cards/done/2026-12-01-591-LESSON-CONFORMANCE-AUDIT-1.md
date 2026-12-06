# 591 LESSON-CONFORMANCE-AUDIT-1：模拟课「设计原意 vs 实现」一致性审计（只读）

- 发卡：lead / 2026-12-01 夜窗。来源：用户 12-01 20:5x——「很担心是否还有除了目前发现的这些问题外，和最初设计的乐局、模拟课设计思路不同的开发成果，我们需要检查，然后同步信息，这样才能确保最终产物正确」。
- 性质：**只读审计**；不改产品代码、不改课程文档、不改素材。零栈。
- 验收：lead 抽审 + 与用户同步会（用户逐条裁定「要改 / 接受 / 后置」）。

## 为什么要做

课程结构写死在 Go：`agent/internal/lessonrun/course.go:150` `DefaultCourse()` 固定 21 步（步号/步种/答题轨/判定窗口/节拍器），YAML **只按步号填内容**。设计稿说而运行时不做的、或运行时有而设计稿没写的，YAML 都不会报错——靠手测只能撞到走到的路径。

## 审计范围（逐条对照，给设计出处 + 实现 file:line）

### 设计侧权威来源（按优先级）
1. `coord/decisions/2026-11-23-simulated-lesson-coursedesign.md`（课程设计裁定，§八至§十）
2. `coord/decisions/2026-11-24-*`（板块二/三、按小节切换拍号、板块四只讲不设题、实践与收局六点、读数两处定案）
3. `coord/decisions/2026-11-26-lesson-as-level-document.md`、`2026-11-27-d6-pre-exhibition-correction.md`
4. `coord/decisions/2026-11-28/29/30-*`（教学环纪律、交互模型、D6-B2、手测反馈裁定）
5. `coord/lesson-designs/music-creation-unit2/{design.v1.yaml, LESSON-V1.md, lesson-document.v0.yaml, teach-content-notes.md, TEXTBOOK-ALIGNMENT-AND-MATERIALS.md}`
6. `lessonbank/{bank.yaml, unit2-highlight-annex.yaml, readings}`、`assets/catalog.yaml` + seed manifest
- 排除（展后）：`2026-12-01-lesson-generic-vs-course-case.md`（乐局通用化，583 另审）、`2026-11-30-music-production-model-and-environment.md`（头脑风暴）。

### 实现侧
`agent/internal/lessonrun/`（course/engine/material）、`lessonjudge/`、`lessonbank/`、`lessonpreset/`、`agent/webui/src/lesson/`（五形态、相位、编辑器、圆点、快照、收局）、`scripts/lesson_e2_stackwindow.py`（装置剧本——装置能跑通不代表设计对）。

### 至少覆盖这些设计承诺
- 21 步序列与四类环节（讲稿/知识/赏析/实践/成曲/收局）是否与裁定一一对应；步号与题面小节号/窗口是否一致。
- 每个知识点：讲解 → 对话 → 征询进入测验 → 程序判分 → 推进；答错 → 提示 → 等价题 → 提示后通过；软条件与快照。
- 实践一（四道）、实践二（三/四手法）、实践三（三十里铺）、成曲两版、收局（命名/保存/报表/摘要）。
- 只讲不设题的板块、赏析步呈现（无测验按钮）、listen_only、只读观察脚注、人设、教学纪律段。
- 判定口径：硬条件、软条件、跨引复算（s5/s6 钉值）、拍号表/弱起、练习窗口绑定。
- 设计稿里标注「待实现 / P3 门 / 暂不启用」的项，与实现里的 gate 是否一致（如实践二第 4 手法）。

## 交付

`coord/runs/591-LESSON-CONFORMANCE-AUDIT-1/REPORT.md`（≤ 300 行）：
1. **偏差总表**：`设计出处（文档:行/裁定节）` | `实现（file:line）` | `性质`（欠实现 / 多做 / 口径不同 / 文档过时） | `严重度`（P0 影响展演 / P1 影响体验 / P2 记录） | `建议`。
2. **需用户裁定清单**：设计本身有歧义或实现与设计都自洽但不同的点。
3. **已确认一致清单**（防重复讨论）。
4. **不可从代码判定、需真栈或用户确认的点**（单列）。
5. 每条给证据锚点；不确定标「未核实」，不猜。

## 纪律

- 只读、零栈；不跑真栈、不改任何仓库文件（只写本报告）。若需 grep 跨包，直接读。
- 不重开已裁定结论（如 11-23 的「不做对照实验」、12-01 的乐局通用化），只标「与后置裁定冲突」。
- 不把 bug 清单重复搬运（587/588/589/585 已修）；本审计只找**设计一致性**问题。

## 领取

- owner=`conform591`（DSH 只读子代理）。主检出只读；无 worktree；不提交代码。

## 交付（conform591，2026-12-01 21:2x）**报告已出，候用户裁定**

- [REPORT.md](../../runs/591-LESSON-CONFORMANCE-AUDIT-1/REPORT.md)：17 条偏差（**P0×2 / P1×7 / P2×8**）、8 项待用户裁定、13 项已确认一致、8 项需真栈/耳朵确认。
- P0-1（听辨整条播）→ 已开 [592](2026-12-01-592-LESSON-AUDITION-BARS-1.md) 并合入 `f27913d8c`。
- P0-2（默认对话面答错链缺高亮/等价题）→ **候用户裁定是否在展演演答错链**；演则必修，不演降展后。
- 审计不改产品/课程/素材；本卡只作裁定输入。
