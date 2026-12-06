# Vit 作曲 Agent 讨论摘要：计划、观察、生成与可控性

- 日期：2026-11-22
- 状态：**讨论摘要**，非决策、非任务卡、非实验结论。
- 用途：交给其他 agent 继续讨论、设计、评审。
- 参与：用户 + lead（DSH）；2026-11-23 增补：用户 + GLM 复核会话（见 §14）。
- 背景：展演线（模拟课乐局）+ 论文第三章实践案例；用户明确**不做对照实验，只写实践**。
- 边界：不构成实现授权；不替用户做产品/论文裁定；引用仓库状态时以实际代码为准。

---

## 0. 一句话

**Agent 真正作曲的第一步不是“上手写”，而是“计划”。** 计划形式 = **可执行的音乐意图 + 可演化的结构假设 + 可核对的约束 + 可回看的决策日志**。

Vit 的贡献不是“让 AI 会作曲”，而是**让 AI 的作曲过程可整合、可控制、可复核**。这是“整合 + 可控性”，不是“必要性”或“唯一性”。

---

## 1. 讨论起点与已落定结论

### 1.1 MIDI 2.0

- MIDI 2.0 的更新不止参数扩容：UMP、MIDI-CI、Profiles、Property Exchange、per-note、attribute、时间戳、传输。
- 对当前作曲实践：**不是瓶颈**。它不会让模型更有乐思；它是未来的观察/表达维度，先排除。
- 不要为了 MIDI 2.0 做完整认证；先做 1.0 能做的。

### 1.2 作曲观察层

- **不存在“客观、通用”的曲式分析层**。曲式分析依赖理论、目的、语境，没有唯一答案。
- 可行形态：**符号结构视图族 + 计划核对**，不是“一个全能分析器”。
- 观察层能观察**句法/结构**，不能观察**语义/价值**；评价不在层里。
- 必须是：多视图、显式假设、非规范、不做自动 view 选择；越界报告 unavailable/degraded。
- 用 MIDI 1.0 就能做；MIDI 2.0 不是前提。

### 1.3 LLM 作曲与“前瞻”

- LLM 的“前瞻”是**生成—检查—修正**的反馈循环；coding 之所以行，是因为有编译器/测试；作曲没有编译器，需要自建反馈。
- “描述 = 生产”只在有执行引擎时成立（代码→编译器，音乐→DAW）；执行引擎保证“会被执行”，不保证“值得被执行”。
- 没有客观的“好”；但有公共约束（可演奏性、音域、声部进行、风格一致性、结构闭合）+ 外部判断（人耳、盲评、市场）。
- 不能让生成者当唯一裁判；LLM 自评容易 sycophancy。

### 1.4 Personal system / composition method

- LLM 不需要“通用乐理”，需要一套**项目内的工作假设**：可借标准术语，也可自定义；关键是 explicit、consistent、checkable、revisable。
- 从 **seed** 开始，不是从 treatise 开始：3–5 个决定 + 3–5 条规则 + 2–3 个开放问题 + 8–16 小节 sketch。
- 计划是 living document；音乐可以推翻计划，但要记录为什么。

### 1.5 乐局与文档边界

- **同一个工程包，两个文档**：
  - **乐局设计源** = 发布者/教师的契约，编译成卡，强制 checks/flow；
  - **composition method/plan** = 模型的工作假设，可改、可核对、不编译。
- `legame.json` 可以加 method 策略/引用；设计源不写 method 内容。
- 教学局严格分离（答案隔离、权限）；创作局可以软，但仍建议分文件。
- method ≠ `vit.project_intent.v0`：intent 是 what/why，method 是 how。

### 1.6 Vit vs 通用 agent

- 计划形式是可移植的，**不是护城河**。
- 通用 agent 的代码路径（mido/music21 → render → analyze）是**强 baseline**，尤其是谱面/MIDI 任务。
- Vit 的优势在**执行底座**：live project、细粒度/可观察/可回滚的编辑、试听、多轨/插件/音频集成、用户在环。
- 但 DAW 不是自动的优势；如果工具是 note-by-note、读回全量、没有事务/试听，DAW 就是税。
- 当前题面是“符号创作 + 试听”，不是完整生产；Vit 的优势可能在**过程**，不一定在**输出**。

### 1.7 生成模型的使用

- 生成是**工具**，不是**作者**。
- **滥用**：一句话→整首；生成即成品；没有 plan/edit/attribution/review；生成是 oracle。
- **不滥用**：plan-first；scoped call；editable output；provenance；review/revise；budget；role separation。
- 目标不是“AI 会生成”，而是“AI 会把生成当成工具用”：从“生成即产品”到“生成即制作”。

---

## 2. 框架 A：作曲决策七轴（第一性原理）

**第一性原理不在“哪个理论最根本”，而在“哪些问题任何一次作曲都必须回答”。** 这七个轴不是从某一种理论推出来的，而是从“为一个目的、用一些材料、在时间里、按某些关系、在约束下、做出可判断的产物、并迭代”这个造物行为本身推出来的。

| 轴 | 问题 | 输出 | 怎么核对 |
|---|---|---|---|
| 1 意图/语境 | 为什么写？给谁？什么场合？多长？ | brief、成功标准、边界 | 用户/教师确认 |
| 2 材料 | 用什么材料？音高语言、节奏、音色、织体、文本 | palette、动机、词汇表 | 可听/可看/可唱 |
| 3 结构 | 怎么在时间里展开？段落、比例、能量、高潮、结尾 | form map、timeline | 段落/比例/终止 |
| 4 语法/理论 lens | 什么关系支配它？调性/功能、申克、模态、爵士、集合、频谱、groove…… | lens 声明、scope、规则 | 结构音/功能/声部/律动 |
| 5 约束 | 什么固定、什么自由？hard/soft、protected/free、可演奏性、原创性 | 约束清单、保护范围 | 规则检查/人审 |
| 6 验证 | 怎么知道它在成立？结构检查、听感检查、谱面检查、谁来判断 | hooks、证据 | 观察层/人耳/盲评 |
| 7 过程 | 怎么开始、怎么改？first move、checkpoint、revision protocol | plan 版本、sketch、decision log | 过程记录 |

### 2.1 理论在框架里的位置

- 申克、里曼、爵士、集合、频谱、groove……都是**第 4 轴的候选**，有时影响第 2/3 轴。
- 它们**不回答**第 1、5、6、7 轴。
- 所以“申克代表所有作曲法”不成立：它只是第 4 轴的一个强 lens，不是整个框架。
- **允许一个 lens 填满第 4 轴，甚至影响第 2/3 轴**；那是 lens commitment，不是错误。
- **不允许**：一个 lens 冒充整个框架，替代第 1/5/6/7 轴；或不声明 scope。
- 一个项目可以**多 lens 并存**；也可以**单 lens 承诺**。关键是声明、可核对、可修订。

### 2.2 理论的多轴分类（不是“理论 vs 补充”）

| 类型 | 例子 | 对象 | 范围 | 性质 |
|---|---|---|---|---|
| 局部大理论 | 申克、里曼、集合论、爵士理论、raga/maqam | 某类音乐的结构/语法 | 特定 repertoire | 分析+规范+教学 |
| 中层框架 | Caplin 曲式、GTTM、配器法 | 曲式/节奏/配器 | 特定问题 | 分析/教学 |
| 技法 | shell voicing、tritone sub、sidechain | 具体手法 | 局部 | 可教/可用 |
| 诗学/美学 | 频谱乐派、极简主义、音色音乐 | 创作理念 | 局部/流派 | 理念+技术 |
| 制作/craft | 混音、sound design、arrangement | 声音/制作 | 局部 | 经验/工艺 |

- 爵士是**局部理论**，不是技法补充；它有自己完整的框架，只是 scope 是 jazz。
- 申克也是局部理论（tonal common-practice），只是看起来“grand”。
- 非西方：raga/maqam/gamelan 是它们自己音乐的传统理论，不是西方理论的补充。

---

## 3. 框架 B：最小计划形式

### 3.1 一句话 → 七层

1. **Brief seed**：用户原话 + 场景（场合、听众、时长、媒介）。
2. **Creative brief**：什么作品？给谁？什么效果？参考/避免什么？
3. **Style lens**：风格是词汇/惯例/编制/美学，是 lens，不是“复刻”。
4. **Architecture**：曲式假设、段落/比例、能量曲线、高潮、结尾、过渡。
5. **Material**：动机/主题、和声计划、节奏细胞、织体、音色 palette。
6. **Constraints/rules**：音域、可演奏性、声部进行、受保护动机、重复策略、密度目标。
7. **First move**：8–16 小节 sketch / texture test / motif etude。

### 3.2 一页纸 + sketch + log

- **Goal / Palette / Form hypothesis / 3–5 条 operational rules / 2–3 个 open questions**。
- **8–16 小节 sketch**：材料的实体证明。
- **Decision log**：改了什么、为什么、试过什么、放弃了什么。

### 3.3 计划补全的判据

- **Decision-complete**：每个大选择都有 default 或 open question，没有隐藏假设。
- **First move**：有具体下一步。
- **Checkable hooks**：什么算“计划在成立”、什么算“计划破了”。
- **Room for discovery**：允许音乐推翻计划。
- **1–2 分钟可读**：20 页不是计划，是总谱。

### 3.4 UX 原则

**Propose, don't interrogate.** 先给 coherent default proposal，只问 3–5 个高杠杆问题，其余写成 assumptions/open questions，最后给 first move。

### 3.5 “音乐论文” vs “作曲 brief”

- 论文是**论证**，brief 是**决策**。
- 每个轴写两栏：**Rationale**（为什么这样想，1–3 句）+ **Decision**（到底怎么做，1–3 条）。
- 论文体是 rationale，不是 spec；LLM 沿着 decision 写，第三章引用 rationale。

---

## 4. 框架 C：作曲观察层

### 4.1 三层

| 层 | 例子 | 可行性 |
|---|---|---|
| 事实/关系 | 17–24 是 1–8 的 +7 半音移调重复；节奏有 2 处变化；音域 C4–A5 | 可行 |
| 解释/假设 | 在 C 大调 + 4 小节分段下，这是属调 restatement；按 A 小调读则是中音调 restatement | 可行，但多解 |
| 评价 | 这个 restatement 是否有效、是否成立 | 不可行 |

- 事实层在给定拼写/分段/声部归属的前提下可计算。
- 解释层依赖理论/语境，只能作为“在假设 X 下，结构是 Y”，保留多解。
- 评价层不是对象的可观察属性，是判断；不在层里。

### 4.2 设计原则

- **理论参数化**：调性候选、分段规则、声部归属、和弦词汇、曲式理论都是参数；层在给定参数下计算。
- **多视图**：`score.facts`、`score.relations`、`score.texture`、`score.segments`、`score.tonal`、`score.plan_check`。
- **显式假设/置信度/limitations/evidence refs**。
- **不做自动 view 选择**；缺失/partial 原样保留。
- **它能观察句法，不能观察语义**；越界报告 unavailable/degraded，不硬猜。

### 4.3 计划核对

- `score.plan_check` 最稳：不需要通用曲式理论，只需要模型自己的 claim。
- “你说第 57 小节是再现——谱上是不是？”这是 verification，不是 analysis。
- 计划越具体，能核对的越多；计划越模糊，层能做的越少。

---

## 5. 框架 D：知识/实践循环

### 5.1 六个环节

1. **Retrieve**：按任务/风格/小节，取 5–10 张卡 + 相似案例。
2. **Compose**：agent 按 plan 写，Vit 提供编辑/观察。
3. **Audition**：渲染/试听，用户听到真实产物。
4. **Feedback**：用户给结构化反馈。
5. **Attribute**：把反馈归因到 plan/卡片/决策（最难）。
6. **Update**：改作品、改 plan、更新卡片置信度、记录案例；下一轮检索用上。

### 5.2 反馈 schema

- **Hear**：你听到了什么？（描述）
- **Expect**：你期待什么？（意图）
- **Locate**：哪小节/哪声部/哪段？
- **Change**：保留/修改/删除/增加？
- **Why**：依据哪条 lens（voice-leading/律动/曲式/音色）？
- **Priority/Confidence**：多重要？多确定？

### 5.3 卡片 + 案例

卡片是“技法”，案例是“情境”：

```
case_id, task, plan, cards_used, audio_ref, feedback, revision, outcome, user_rating, notes
```

卡片 schema：

```yaml
id: jpop_minor.shell_voicing
source: bilibili:BV...
claim: "..."
scope: {style: jpop, instrument: guitar, texture: comping}
conditions: [...]
example: {score_ref: "...", bars: [1, 8]}
counterexample: "..."
confidence: 0.6
validation: unverified | cross-checked | expert-reviewed
tags: [...]
```

### 5.4 “自学”的定义

- LLM 权重不会因为一次练习更新；更新的是**知识库、案例库、置信度**。
- 所以是“**检索增强的 curated knowledge base**”，不是“模型参数学习”。
- “越学越好”的条件：可归因、可复现、有 scope、有反馈、有剪枝、有来源/版权。
- 没有这些，只是“越收集越多”，不是“越好”。

### 5.5 参考情报

- B 站「克劳德vibe大学习」：AI 走谱，和声单镜头，located detail + 聚合数字 + 明确 scope；可借格式/词汇/需求信号，不能当 ground truth。
- Sera（Selancee/Sera）：`ScorePatch` 事务、Composer 的“LLM 规划 + 本地生成 + 校验 + 用户选”、266 张规则卡的“大库小上下文”；可借架构，不是竞品。
- 两者都验证了“窄镜头 + located facts + 确定性聚合/校验”的方向。

---

## 6. 框架 E：生成作为工具

### 6.1 滥用 vs 不滥用

| | 滥用 | 不滥用 |
|---|---|---|
| 触发 | 一句话→整首 | plan-first，scoped call |
| 角色 | 生成是作者 | 生成是乐器 |
| 输出 | 黑箱成品 | stems/MIDI/notes，可编辑 |
| 追溯 | 无 provenance | 记录 generated/edited/written |
| 评审 | 无 review | audition + feedback + revise |
| 预算 | 无限制 | budget + justification |
| 角色分离 | 生成替代人 | LLM 是 composer/director，人是 final judge |

### 6.2 生成调用 schema

```
purpose: 为什么生成（角色/段落/目标）
scope: 生成到哪（bars/voice/instrument）
input: motif/harmony/rhythm/lyrics/constraints
output: stems/MIDI/notes/audio + metadata
budget: calls/time/cost
provenance: generated/edited/written
review: audition + feedback + revision
```

### 6.3 “等同”要收着说

- “人类纯手工”也不是无工具的；DAW、sample、plugin 都是工具。
- 更准确的说法：**流程同构**——intent → plan → material → write → arrange → audition → revise → deliver。
- “同构”可达、可辩护；“能力等同/结果等同”是另一层，不能一起 claim。
- 历史类比：synth、sampler、drum machine、auto-tune 都被当成“替代”，后来被吸收成“工具”。

---

## 7. 乐局与文档边界

| | 乐局设计源 | composition method/plan |
|---|---|---|
| 作者 | 教师/设计者（可模型起草，人发布） | 模型（用户策展） |
| 性质 | 契约/宪法 | 工作笔记/策略 |
| 生命周期 | revision → 编译 → 发布 | 随写随改，版本化 |
| 运行时 | 编译成卡，强制 checks/flow | 不编译，供模型自用/核对 |
| 可见性 | 按角色/答案隔离 | 模型 + 用户（可审计） |
| 作用 | 这个工程“要做什么” | 模型“打算怎么做” |

- 同一个工程包，两个文档；设计源是宪法，method 是工作笔记。
- `legame.json` 可加 method 策略/引用；设计源不写 method 内容。
- 教学局严格分离；创作局可以软，但仍建议分文件。
- method ≠ `vit.project_intent.v0`：intent 是 what/why，method 是 how。

---

## 8. Vit 的定位与边界

- **贡献**：整合 + 可控性；不是“必要性”或“唯一性”。
- **实践案例**：8 小节主题 + 两版编曲；不是对照实验；不写“谁更好”的结论。
- **论文写法**：“本案例不主张 Vit 是唯一可能载体；它展示的是在本实践中，Vit 把课例、编辑、观察、试听、生成收在同一工程里，使 agent 能按课例方法连续工作，并留下可复核的过程证据。”
- **“等同”**：流程同构，不是无限等同。
- **生成**：工具，不是作者。

---

## 9. 当前缺口与 v0 最小集

> 仓库状态截至 2026-11-22；接手前以实际代码/真栈为准。
> **2026-11-23 复核：下表部分条目已过时（四项已有能力被漏判为缺口），修正见 §14.1，缺口范围以 §14.1 为准。**

| 能力 | 现状 | 缺口 | 优先级 |
|---|---|---|---|
| 作曲计划 artifact | 无 | 一页 plan + rules + open questions + sketch ref | P0 |
| 计划注入 | 无 | bounded context block；与乐局设计源分离 | P0 |
| Note 读取 | `get_midi_clip_notes` 整 clip 全量 | range/limit/summary | P0 |
| Note 写入 | `apply_midi_note_patch` 支持区域 | protected scope、diff、readback、事务 | P0 |
| 多轨 MIDI 导出 | 未证实/可能无 | 带 track/voice/instrument/clip offset 的导出 | P0 |
| 试听/比较 | `render.start` 有 | agent-facing render→analyze→compare 薄封装 | P1 |
| 作曲观察 | 音频/混音投影 | 最小 facts/relations（音域/密度/重复/声部） | P1 |
| 计划核对 | 无 | 3–5 个 structural hooks | P1 |
| CC/MPE | 内核 `MidiList` 能存，IPC 不暴露 | 读写面 | P2 |
| 候选生成/排序 | 无 | Sera 式 candidate + validation | P2 |
| 采样参数 | temperature 硬编码 0.2，无 `reasoning_effort` | 实验配置对齐 | P0（实验） |
| 真栈预检 | 未通过 | canary | P0 |

**v0 的 7 件事**：`composition_plan`、`score.read_summary/range`、`score.write_region`、`score.export_midi`、`score.render/compare`、`score.observe`、`score.check_plan`。

**第一步不是建全套，而是 canary**：agent 自己写 8–16 小节、2–3 轨，读回、保存重开、导出多轨 MIDI、渲染、核对 3 个 plan hooks；失败的地方就是 backlog。

---

## 10. 待其他 agent 讨论的问题

1. **计划表示**：prose / structured / sketch / graph，最小组合是什么？
2. **粒度**：一页纸够不够？段落/乐句/动机，还是更细？
3. **验证钩子**：哪些可核对、哪些只能靠人耳？
4. **修订协议**：什么时候改计划、什么时候改音乐，怎么记录？
5. **观察视图优先级**：先做哪些 facts/relations？
6. **卡片 schema/检索/验证**：source/scope/confidence 怎么定？谁复核？
7. **生成调用 schema**：purpose/scope/output/provenance/review 怎么落？
8. **乐局 method 策略**：放在 `legame.json` 哪里，visibility/access 怎么定？
9. **实践案例边界**：8 小节 + 两版编曲的 artifacts 怎么冻结、怎么引用？
10. **模型采样对齐**：temperature/reasoning_effort 怎么在 Vit/DSH 间对齐？

---

## 11. 不要做

- 不要把本摘要当决策/任务卡/实现授权。
- 不要宣称 Vit 是必要条件；只能说“在本实践中，Vit 让这条链连续发生”。
- 不要宣称申克/任一理论代表所有作曲法；它是 lens，不是本体论。
- 不要用 B 站/Sera 的数字/结论当 ground truth；它们是 reference/hypothesis。
- 不要在 canary 前跑正式实验；不要用旧二进制结果冒充当前工作树。
- 不要让生成模型替代计划/编辑/评审；生成是工具，不是作者。
- 不要把“流程同构”写成“无限等同”。

---

## 12. 参考

- 乐局课例：`coord/lesson-designs/music-creation-unit2/LESSON-V1.md`、`TEXTBOOK-NOTES.md`
- 乐局设计源契约：`docs/LEGAME_DESIGN_CONTRACT_V0.md`
- 乐局工程绑定：`agent/internal/projectpackage/legame.go`
- MIDI 内核：`VitApp/Source/Service/MidiService.cpp`
- Agent 工具目录：`agent/internal/tools/catalog.go`
- 观察投影拓扑：`docs/OBSERVATION_PROJECTION_MANIFEST.md`
- MIDI 摘要上下文：`agent/internal/contextruntime/context.go`
- LLM 请求构造：`agent/internal/llm/client.go`
- 交接摘要（作曲实验）：`C:/Users/timoz/Desktop/Vit-Codex作曲实验交接摘要.md`
- Sera：`https://github.com/Selancee/Sera`
- B 站参考：`https://www.bilibili.com/video/BV157s866E5q`

---

## 13. 接手提示

1. 先读 §0–§3，确认“计划形式”和“七轴框架”。
2. 再读 §4–§6，确认“观察层/知识循环/生成作为工具”的边界。
3. 从 §10 选一个具体问题继续；不要重开 §1 已落定结论，除非有新证据。
4. 任何实现建议都要回到 §9 的 canary/缺口，不要先建全套。
5. 引用外部内容（B 站/Sera）时标注为 reference/hypothesis，不标注为 ground truth。
6. 先读 §14（2026-11-23 代码复核 + 讨论推进）：v0 缺口范围以 §14.1 修正为准；§14.2/§14.3 含用户裁定，不要重开。

---

## 14. 增补：GLM 复核会话（2026-11-23）

- 来源：用户 + GLM（主管决策侧复核会话）对本摘要的代码复核与后续讨论。
- 性质：延续本文件"讨论摘要"状态——仍非任务卡、非实现授权；标 **[用户裁定]** 的条目为用户当场拍板，决策侧不要重开；其余为讨论输入。代码引用以实际工作树为准。

### 14.1 §9 缺口表修正（以代码复核为准）

**已有能力（§9 漏判，v0 起点不是从零建）**：

| 能力 | 实际状态 | 证据 |
|---|---|---|
| 作曲观察 facts（变换族） | `analyze_midi_transformations` 已存在：agent-local 只读、`range_beats` 范围、repeat / sequence(chromatic\|diatonic) / inversion / retrograde、`key:{tonic,mode}` 理论参数化、bar 锚定、evidence refs、自带 LLM context | `agent/internal/tools/catalog.go:593,1339` |
| sketch 基建 | score draft 工作台：`list/save/load/delete/promote_score_drafts`，完整性三态、edit-in-place、显式晋升 + 读回核对 | `agent/internal/tools/catalog.go:1341-1345` |
| 生成 provenance（部分） | `genapi_generate` / `gen.jobs.start`：版本归档（原始 notes、方言谱头部、dispatched request、replay+audio 路径）、错误分类、candidate take 落轨 | `agent/internal/tools/catalog.go:1428-1429` |
| 音色/乐器面 | `preset_list/load/current` 已有；473 预设线活跃开发中 | `agent/internal/tools/catalog.go:616-621` |
| 符号谱载体候选 | ABC 方言谱（双声部 + 小节内和弦，yue_local 路径已用）；§10.1 讨论 sketch 载体时应列为候选 | `agent/internal/tools/catalog.go:491` |

**确认为真缺口**：

- `get_midi_clip_notes` 整 clip 全量，无 range/limit/summary（`catalog.go:590-591`）；
- `apply_midi_note_patch` 无 protected scope / 读回核对（`catalog.go:602-604`）；
- 多轨 MIDI 导出：从"未证实"升级为**确定缺口**（agent 工具面无 export；Godot 前端 grep 到的 "export" 均为 `@export` 注解）；
- 采样参数：`temperature` **两处**硬编码（`agent/internal/llm/client.go:421`=0.2、`client.go:462`=0.0，§9 只记了一处）；`reasoning_effort` 不存在。

**修正后 v0 口径：不是从零建 7 件事，而是"扩 2 + 补缺"**：

- 扩：`score.observe` 按 `analyze_midi_transformations` 的形态扩展（agent-local 只读 + 范围 + 理论参数化 + evidence refs 的形态已被验证）；sketch 直接用 score draft，只差与 plan 关联（plan↔sketch↔promoted clip 互链）。
- 补：`composition_plan` artifact、note 读取摘要面、protected scope、多轨导出、render→compare 薄封装、采样配置面。

### 14.2 经验区（§5 知识循环）的澄清 **[用户裁定：命名不重要，功能区域落地]**

- 定位：一个"可检索的经验区"——收进来（摘要）→ 写曲时按场景挑 → 用 → 好用的留记号、不好用的降级。范围不限于乐理，含技法/制作类经验；具体命名待定，实现时避免与 coord/cards"任务卡"混淆即可。
- 成立条件（讨论结论）：
  1. **反馈能落到具体条目**：靠"用的时候留痕"（用了哪条、在哪几小节）。该留痕与作曲决策日志是同一份记录，两处受益；
  2. **每条带适用范围**：是什么 / 什么情况用 / 靠谱程度（用过几次、成功几次）/ 出处。
- 冷启动（讨论建议）：第一批从乐局课例起草，agent 起草、用户筛选把关；起步形态 = 结构化文本文件 + "用完追加记录"的规矩，不需要新系统。

### 14.3 三十里铺对比实验：定位与顺序 **[用户裁定：顺序]**

- 内容：展演线例曲三十里铺——DSH 写一遍 vs Vit 按本流程写一遍，对比可听性。
- **定位（讨论结论）**：内部工程判断依据（"值不值得继续投入"），不是"方案成立"的证明；论文仍按实践案例写法，§11"不做对照实验"裁定与艺术研究红线不变。
- **顺序 [用户裁定]**：放在工具缺口补完、开发完成之后，属内容呈现阶段；当前不启动、不细化。
- **"工具缺口补完"的验收标准 = canary 全绿**：写 8–16 小节 → 读回 → 存档重开 → 导出多轨 → 渲染，一条链走通；canary 同时记录量化税单（每次写入的 token 数 / 往返次数），喂"DAW 税"论点与论文过程证据。
- 若开跑，五条便宜规矩（讨论建议，未细化）：同题同材料；同返工额度；盲听；听前先定 3–5 条可听性标准；先明确比的是"平台"还是"方法论+平台"。

### 14.4 新增待讨论问题（并入 §10）

11. **观察层落点**（优先于 §10.5）：score 观察落 agent-local 工具（如 `analyze_midi_transformations`）、peer 投影（如 tim/tom）、还是 CCB view over DAD？GLM 倾向：plan_check 与 facts 类走 agent-local；"作品演化史"类证据才进 DAD。
12. **plan 宿主与日志复用**：score draft 已示范 agent store 资产模式（完整性 + 显式晋升），plan 可为同类资产并与 draft 互链；decision log 与 `journal`/`trajectory`/`history` 的关系需说明，或说明为何不复用。
13. **单速度假设**：bar 锚定字段继承 `analyze_midi_transformations` 的"单速度音乐上下文"限制；plan hooks 引用小节号时需显式声明该假设（并入 §4.2 参数化清单）。

### 14.5 对 §10 的倾向性回答（讨论输入）

- Q1 计划表示：prose 为主 + 仅 hooks 清单结构化；不建 graph。
- Q5 观察优先级：plan_check 最先（零理论依赖）；其次纯本地 facts（音域/密度/每小节分布，notes 已可读）；tonal 视图最后。
- Q7 生成 schema：不从零设计，改为审计 `genapi` 归档面与 §6.2 的差项（purpose/scope 已有、budget 部分、review 环节缺）。
- Q10 采样对齐：两处温度开配置面 + 实际值记入 run 工件（仓库证据纪律本就要求记关键开关）。
