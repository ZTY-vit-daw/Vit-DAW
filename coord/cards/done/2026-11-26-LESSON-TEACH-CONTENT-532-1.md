# LESSON-TEACH-CONTENT-532-1（P3a）：乐局文档讲稿内容初稿

- 发卡：lead 主管决策流 / 2026-11-26 晚（用户 2026-11-26 授权：lead 起草、用户改语气与教学取舍）
- 派发确认：同上 + 决策流自主子代理授权（2026-11-17）
- 领取基线：`c9c38c5441faf4c639b6f0be9e55e4af1c269d34`（main）
- worktree / 分支：`D:/Vit_DAW_wt_teachcontent1` / `pc-teachcontent-1`
- 文件域（只准动这些）：
  - `coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml`（**仅 teach 块与 materials 引用**）
  - `coord/lesson-designs/music-creation-unit2/teach-content-notes.md`（新增：来源与取舍说明）
  - **禁动**：任何代码、bank.yaml、readings、wav、其他卡文件

## 目标

把 21 步的 `teach` 块从占位扩成**可直接渲染的讲稿内容**，每块包含：

```yaml
teach:
  points: [3–5 条要点，教材口径，陈述句]
  text: 一段 60–120 字的讲解正文（口语、可朗读；不出现“AI/模型”字样）
  images: [{file: source/pages/pdf-0xx_book-0yy.png, caption: 一句说明}]   # 教材页；无合适图可空
  score: {ref: <catalog ref>, bars: [a,b]}                                  # 谱例（可空）
  audition: [{ref: <材料 ref>, bars: [a,b], listen_for: 听什么}]            # 试听（可空）
  listening_focus: 一句话（听点）
  common_mistakes: [1–3 条学生常见错误]
  check_question: 一句话（供 agent 征询“是否进入测验”前的口吻提示，可空）
```

## 内容来源（只准引用这些，不得编造教材内容）

- `coord/lesson-designs/music-creation-unit2/LESSON-V2-DRAFT.md`（课程定稿：板块一/二/三/四、实践、成曲）
- `coord/lesson-designs/music-creation-unit2/ACCEPTANCE-CHECKLIST.md`（题面/答案口径）
- `coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml`（题目与材料 ref）
- `coord/lesson-designs/music-creation-unit2/assets/catalog.yaml`（材料/页图对应）
- `coord/lesson-designs/music-creation-unit2/TEXTBOOK-NOTES.md`（教材整理，若在）
- 已有 `teach.points` 初稿（本卡可改写，但不得改变知识点编号与判定口径）

## 逐块要求

- s0 开场、s1–s11 知识点、s12 赏析、s13–s16 实践一四形态、s17 实践二、s18 实践三、s19 双版、s20 收局，共 21 块全部补全。
- 图：从 `assets/catalog.yaml` / `source/pages/` 找真正对应该知识点的教材页（找不到就留空，不硬凑）。
- 谱例/试听：ref 必须存在于 bank/catalog/wav manifest（可自查 `grep`），并在 `teach-content-notes.md` 里逐条记来源行号。
- 不写答案给学生的口吻（题目答案不进 teach）。
- 中文，简体；术语与现有产品一致（同音反复/级进/跳进/均分/前长后短/前短后长/切分/自由曲线/平直线/平缓进行/跌宕起伏）。

## 验收（零栈）

- `python -c` 用 PyYAML 读 YAML：schema 通过、21 步、每块 teach 必有 `points` 与 `text`，`audition[].ref` 全在 wav manifest 键内、`score.ref` 全在 catalog 内（写一个小校验脚本或命令，退出码 0）。
- `teach-content-notes.md` 逐块列来源（文件+行号/条目 id）。
- `git diff --stat` 只含上述两文件。

## 停止条件

- 若某知识点在来源里找不到足够内容 → 该块 `text` 如实标注 `TODO(来源不足)` 并在回执列出（不得编造）。
- 不启动任何进程/真栈。

## 回执（≤15 行）

基线/分支、改了哪些块、来源覆盖统计（有图/有谱例/有试听各几块）、TODO 列表、校验命令退出码。

---

## 回执（teachcontent1，2026-11-26）

- 分支/worktree：`pc-teachcontent-1` / `D:/Vit_DAW_wt_teachcontent1`；基线 `2d2b85c4`；内容 commit `accbc5fb`。
- 改动文件：仅 `lesson-document.v0.yaml`（21 块 teach 重写；`question`/`window`/`meter`/`versions`/`assessment` 未动）+ 新增 `teach-content-notes.md`；代码/bank/readings/wav 未动。
- 覆盖：21/21 块补齐 points 与 text（去空白后 82–113 字）；有图 19 块、有谱例 14 块、有试听 15 块。
- 留空（fail-honest）：试听空＝s0、s4（rhythm-even 无 wav）、s17、s18、s19、s20；无图＝s19、s20；无谱例＝s0、s13–s16、s19、s20。
- TODO：① s4 `rhythm-even` 补渲 wav；② s17 原型无 wav、四手法示例 bars 未登记；③ s18 `reference-sanshilipu-rhythm` 无 wav；④ s9 只挂 pdf-027，pdf-028/029 未挂图；⑤ bars 沿用 bank/s12 展示卷登记，未逐音复核。
- 来源：逐块文件+行号见 `teach-content-notes.md` §2；讲解只引定稿与教材笔记，无编造；术语按卡面固定表。
- 校验（真实执行，零栈）：`python C:/Users/timoz/AppData/Local/Temp/532-validate.py` → `PASS: all assertions`，**exit 0**（脚本全文在 notes §5）。
- 未启动任何进程/真栈；建议验收重点：s12/s17/s18 留空口径、s2「倾向不是必须绑定的情绪判断」措辞、s18 八小节节奏表的可读性。
- 验收：**PASS**（簿记追认，lead 2026-11-28 补记）——实现 `accbc5fbc`、回执 `265e2f1c8`、合入 `b47f3185a`；真栈证据 532 P1+P3b 讲稿卡（11-26 22:20）+ 用户 11-26 手测；台词重设计另卡 533-D3；[裁定](../../rulings/2026-11-26-LESSON-TEACH-CONTENT-532-1-pass.md)。
