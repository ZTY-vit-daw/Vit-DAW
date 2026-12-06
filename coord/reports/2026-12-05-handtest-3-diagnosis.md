# 2026-12-05 午后手测（第三轮）诊断报告

- 时间：2026-12-05 14:4x（诊断）/15:0x（§0 审计更正）；诊断基线 `bf5454a30`；只读诊断；栈空闲。
- 被测：dev 入口（VitShell + agent `5D6371B5…` + dist 13:28 + 内核 `15EC81AA…`），design 源 21 步。
- 结论先说：**S5/S6 的 YAML 驱动架构是工作的**（design 绑定、21 步真栈、实践二原型在引擎确有 `proto_notes=7`）；问题分三类：
  1. **内容/数据（约 6 条）**：v1 历史谱例与 v2 重制音频/读数混用、v2 读数缺失、v1 节奏目录缺 `demo_tempo_bpm`、s4 讲稿第2小节 vs 题目第3小节、show[1] 死、s1 click、实践一讲解试听。
  2. **UI/交互（3 条）**：答题轨返听未纳入全局试听互斥（叠加）、软评议位置、实践二目录加载中的按钮/原型可见性（答题轨预置缺失为引擎侧）。
  3. **s3 v2 MIDI 资产缺陷（1 条）**：v2 MIDI 在低八度 6 处仍是 59；「照抄 v2 读数」不能修用户问题（§0.1）。

## 0）审计更正（2026-12-05 15:0x，内容审计实测；覆盖下文对应表述）

1. **s3 v2 音频也不是对的**：v1 读数 bar1 onset2 degree6/octave-1（MIDI 59）、v1 MIDI beat2.5=59、**v2 MIDI beat2.5=59**（v2 只修首音 55→67）；v2 是照 483 读数重制，未按页重校。用户要高音 6 = degree6/octave0 = **71（B4）**；从现有 v2 MIDI 生成读数仍 59。s3 必须先重制 v2 MIDI + 读数，不能照抄。
2. **题目/讲稿试听都走 `play_ref`（DAW）**：`MaterialAudition` 默认 `playCourseAudition`；legacy `play_material` 只在 `legacyMode`（成曲两版 s19）用。诊断「题目材料仍走 legacy wav」错误；v1 题目整条播的真因是 **catalog v1 缺 `demo_tempo_bpm`**（+ s3 弱起负起点 → 无 start/duration）。
3. **s6/s7/s8 的 v1/v2 音乐同源**（short-long 23/23；syncopation 27/29 两处延音线合并；contour-free 25 vs 28 装饰音编码差异）。可听问题不是「谱例装错顺序」，而是 **s4 讲稿第2小节 vs 题目第3小节**、**s6/s7 题目 v1 无 tempo 整条播**、**s3 低八度6**。s5 的 long-short 3 音谱卡是 s5 前长后短自己的；s7 串谱仍按 UI 跨步残留处理。
- 审计表 `coord/runs/HANDTEST-3-AUDIT/rhythm-mapping.md`；内容线已按原页改 s1/s4/s5/s6/s7/s8 + v2 读数 + v1 tempo + 内容守卫；s3 已扩卡重制，未猜。

---

## 1）s3《东方之珠》第一小节错音（P0，内容/MIDI 资产）

- 现象：s3 谱卡（`pitch-large-leap · 第 1–4 小节 · 24 音`）第一小节低八度 6；应高八度 6；**试听 v2 其实也低八度 6（59）**——见 §0.1；v2 只修了首音 55→67。
- 证据：
  - `design.v2.yaml:274-277`：s3 `show[0]=pitch-large-leap`（**v1 历史件**），`auditions=[pitch-large-leap-v2]`（v2）。
  - `lesson-document.v0.yaml:126`：s3 `score.ref=pitch-large-leap`（v1）。
  - `unit2-main.readings.yaml:152` `pitch-large-leap` 的 bar 1 有 `degree: 6, octave: -1`（MIDI 59）；v1/v2 MIDI 在 beat2.5 **均 59**（v2 只修首音 55→67）。
  - 读数卷里**没有 `pitch-large-leap-v2`**（只有 v1）→ 谱面只能拿 v1；且照抄 v2 MIDI 仍 59。
- 归因：v1/v2 双源混用 + **v2 MIDI 资产本身未按页重校**；谱面/音频同错。
- 修法方向：重制 v2 MIDI（bar1 onset2 59→71）+ 新增 v2 读数 → s3 show/document/bank/highlight 切 v2 → 复算 s3-click/score-click 大跳计数/答案；v1 保留历史。见 `FIX-RHYTHM-CONTENT-1` 卡末 s3 追加。

## 2）节奏环节：MIDI 谱例与试听轨对不上（P0，内容/数据）

- 现象：试听按原页打，谱例却是一排一小节四分 + 一小节后十六；用户判断「谱例装错顺序」。
- 已核数据：
  - **s4 讲稿** `show: rhythm-even [2,2]`（原页第 2 小节 = 两个二分音符），**无 auditions**；**s4 题目**材料是 `rhythm-even [3,3]`（第 3 小节 = 四个四分）+ `rhythm-long-short-v2 [3,3]`（第 3 小节 = 附点四分+八分+附点四分+两十六分，即「后十六」那一条）。**讲稿谱面（第 2 小节）与题目试听/谱卡（第 3 小节）不是同一小节**。
  - **s5 讲稿** `show: [rhythm-long-short-v2 [1,1], rhythm-long-short-v2 [3,3]]`，`auditions: [1,1],[3,3]`；但 609-D 桥契约 **Score 只取 show[0]**，show[1] 是死数据；谱卡只出第 1 小节（3 音），第 3 小节谱面不显示（试听有两条）。
  - **s6** 讲稿 `show: rhythm-short-long`（v1）`[1,1]`，试听 `rhythm-short-long-v2`；**s7** 讲稿 `show: rhythm-syncopation`（v1）`[1,1]`，试听 `rhythm-syncopation-v2`；**s8** 讲稿 `show: contour-free`（v1），试听 `contour-free-v2`——同型 v1/v2 双源。
  - 读数卷里 **`rhythm-short-long-v2` / `rhythm-syncopation-v2` 没有读数**（只有 v1）；`rhythm-long-short-v2` 有读数（第 1–3 小节）。
  - `assets/catalog.yaml`：**v1 `rhythm-long-short` / `rhythm-short-long` / `rhythm-syncopation` 没有 `demo_tempo_bpm`**，v2 条目有 80。`lessonbank` 的 `auditionWindowSeconds` 无 bpm → 题目载荷**不带 `start_seconds/duration_seconds`**，`MaterialAudition` 退化为整条播放；而`rhythm-even`/`rhythm-long-short-v2` 有 80 → 有窗口。**s6/s7 题目试听整条播、谱卡只显示一小节**，正是「试听是原页、谱例对不上」的一个确定来源。
  - 题目/讲稿试听**都走 `play_ref`（DAW）**（`MaterialAudition` 默认 `playCourseAudition`；legacy `play_material` 只在 `legacyMode` s19 用）。v1 题目无窗口的真因是 **catalog v1 缺 `demo_tempo_bpm`**（`payload.go:94-110`），不是端点族；s3 弱起负起点也会 nil。
- 归因：**内容层**（s4 讲稿 show 与题目 bars 不同、show[1] 死、v1/v2 标签混用、v2 读数缺、v1 缺 tempo）+ **s3 v2 MIDI 资产缺陷**；无「题目材料走 legacy wav」。
- 修法方向：按原页 P21 全表重排（审计表 §5/§7 已给目标值）；s4 show 与题目同窗、s5 show[1] 去、s6/s7/s8 切 v2、v1 补 tempo；s3 重制 v2 MIDI。内容线已做（s3 除外）。

## 3）第一个谱例无节拍器、第二个开始有（P2，内容设置）

- `design.v2.yaml:207` s1 `click_enabled: false`；`:237` s2 起 `true`（`lesson-document.v0.yaml` 同）。
- 609-A 的 S7 门也把「第一个 click 步」判在 s2。**这不是代码 bug，是设计源的内容设置**；用户已定：s1=true（DefaultCourse 一行 + 618 期望 + 609-A S7 门落 s1）。

## 4）s4 甲/乙「哪个每个音长短一样」题（P1，内容，已修待复验）

- 原页均分例（P21）四小节是：全音符｜两二分｜四四分｜八八分。**第 3 小节（四四分）确实是等时值**；题目甲 `rhythm-even [3,3]` 指向它，乙 `rhythm-long-short-v2 [3,3]` 不是等时值 → 题面答案 A 在数据上成立。
- 审计确认：主问题甲/乙 [3,3] 与 prompt 第3小节**匹配**；讲稿 s4 谱面 [2,2]（两二分）是错的，且讲稿无 auditions。内容线已改 show `rhythm-even [3,3]` + 2 条 auditions、document 同窗；equiv/score 的 v1 short-long 无 tempo 整条播也切 v2。待真栈耳听复验。

## 5）`rhythm-long-short-v2 · 1–1 小节 · 3 音` 与「教切分」（P1，待复现：疑似 UI 跨步残留）

- 数据上：`rhythm-long-short-v2 [1,1]`（3 音）是 **s5 前长后短**的讲稿 score；**s7 切分**的讲稿 score 是 `rhythm-syncopation [1,1]`。s5/s6/s7 的题目类型也各自正确（long-short / short-long / syncopation），**数据层没有把 long-short 装到切分步**。
- **代码机制已定位（lead 2026-12-05 14:5x 补证）**：`LessonPanel.tsx:593-594` 的 `<KnowledgeStep>` **没有 `key={step.view.step_id}`**（只有 `PracticeStep` 在 `:615-616` 有 key）；而 `ScoreCardView`（`questions.tsx:130-165`）在 material 变化时**只清 error、不清旧 model**——新的 `lessonMaterialScore` 在飞/失败期间，旧谱面仍渲染。s5→s6→s7 切步时同一个 `KnowledgeStep`/`ScoreCardView` 实例被复用，旧 long-short 谱面可以停在新 step 的讲稿里（标题/meta 与谱面来自不同步的状态），这正是「切分步看到 long-short 3 音」的**可信机制**。仍需一次 s5→s6→s7 的 CDP 时序抓帧确认具体混合形态（以及是否有请求失败）。
- 修法：`KnowledgeStep` 加 `key={step.view.step_id}`（或对 `TeachBodyCard` 的谱卡加 key）+ `ScoreCardView` 材料变化先清空/loading；补 e2e：s5→s7 后谱卡 `data-lesson-score-card` 必须等于当前 step 的 teach.score.ref，不得残留上一步。属 **UI 卡（B4）**，不需要改内容。

## 6）实践一的 `contour-free-v2` 讲解试听（P2，内容/UX）

- `design.v2.yaml:574-575` s13、`:605-606` s14 各自带 `auditions: contour-free-v2 / contour-flat-v2`；这是讲稿的「参照教材例」试听，不是学生自己写的返听。
- 用户觉得「和实践一一起推出来逻辑奇怪」——内容/UX 问题；用户已定：**保留**（s13/s14 不动）。

## 7）实践一「自己写的试听」与讲稿试听叠加（P0，平台）

- 代码：`agent/internal/chat/lesson_audition_return.go:162` `handleLegameAuditionAnswer` 用 answer track 的 clip 直接 `player.Play`，写入**独立的** `legameAuditionReturnState`；**没有调用 `stopActiveAuditionSessions`**，也不在 `courseAuditions`/`auditionMaterials` 全局状态里。C 卡的全局互斥只覆盖课程 ref ↔ legacy 材料，**漏了答题轨返听**。
- 所以 s13 的 `play_ref`（contour-free-v2）在响时点「试听自己写的」→ 两条同时响，与你听到的叠加一致。
- 归因：**平台（不是内容）**。修法：把 answer 返听纳入同一全局「最后激活者赢」状态（双向：answer 起播停课程/legacy；课程/legacy 起播停 answer），补零栈/真栈 RTLEVEL + 耳听；注意 answer track 是学生作答轨，mute/solo 口径要单独定。

## 8）软评议位置（P2，UI）

- `steps.tsx:1228-1233` 的 `SoftReviewRegion` 在实践步内部、提交区之后；用户要求放到「谱例下面、实践一·平缓进行（第 5–6 小节）这一行的上面」，作为离底栏最近的回复点。属 UI 次序调整，需要 e2e 断言顺序。

## 9）实践二：目录加载中报错 + 没看到原题内容（P1，UI/UX + 待复现）

- 「答题轨目录还在获取中（正在自动重试）」是 A 卡新增的 loading 文案（`steps.tsx` 目录三态门）；它本身是「未就绪≠失败」的正确语义，但 **「放进答题轨」按钮在加载中仍可点**，用户点了才看到提示——应改成按钮 loading/禁用，或点击时显示进度，避免用户误以为卡死。
- 用户已确认：**答题轨应有预置原型片段，现在没有** → 引擎侧 seed（R2）；原型卡/引用说明卡在引擎侧存在（`proto_notes=7`），但答题轨 clip 为空。

---

## 额外发现（尚未在你列表里）

1. **v1/v2 双源不止 s3**：s6（show v1 / 试听 v2）、s7（show v1 / 试听 v2）、s8（show `contour-free` v1 / 试听 v2）同型；**审计确认音乐同源**（s6 23/23；s7 27/29 两处延音线合并；s8 25 vs 28 装饰音编码差异），是版本标签不一致，不是音高/节奏错。题库 s3 主问题/高亮、s6/s7 题目也用 v1。
2. **v2 读数缺口**：`pitch-large-leap-v2`、`rhythm-short-long-v2`、`rhythm-syncopation-v2` 没有读数；s3/s6/s7 若要切 v2 谱面，必须补读数（含 s3 的 1/3 拍三连音，D 已支持）。
3. **show[1] 死数据**：s1（`pitch-repeat-v2` + `lieshimuqian`）、s2（`pitch-step-up-v2` + `step-down-v2`）、s5（long-short [1,1] + [3,3]）都有第二个 show，但桥 `Score=show[0]` → 第二张谱面不显示；s1/s2 的第二例只作为试听。需要内容口径：要么去掉 show[1]，要么桥/UI 支持多谱卡（后者是平台改动）。
4. **s4 无 auditions**：讲稿 s4 只有 show，没有课程试听；用户听到的 s4 音频只能来自题目材料。讲稿/题目音频来源不一致，是第 2 条的一个结构性原因。
5. **v1 节奏缺 `demo_tempo_bpm`**：s6/s7 题目（v1）没有试听窗口 → 整条播；补 `demo_tempo_bpm: 80` 或题目切 v2，即可让窗口与谱卡一致。
6. **题库/高亮 v1**：s3（pitch-large-leap v1）、s6/s7（rhythm v1）的题目材料/高亮仍是 v1；若切 v2，需同批改题库并重跑三验/黄金门。
7. **`rhythm-long-short-v2` 读数只到第 3 小节**（标题「第 1–3 小节」），catalog 写 4 小节；若后续用第 4 小节需补读数。
8. **`formatMaterialBarsLabel`** 对 bars[0]>0 显示「start–end」（如 3–3），不是「第 3」；与 601「1 基显示」的意图有边界差异，暂不影响数据对齐，但学生面文案可统一。
9. **`KnowledgeStep` 无 step key + `ScoreCardView` 材料变化不重置旧 model**（第 5 条已定位）：s5→s7 串谱的可信机制；`LessonPanel.tsx:593-594`/`:615-616`、`questions.tsx:130-165`；修法是 key + 清空/loading + e2e。
10. **审计更正：题目/讲稿试听都走 `play_ref`（DAW）**；legacy `play_material` 只在 `legacyMode`（成曲两版 s19）用。v1 题目整条播真因是 catalog v1 缺 `demo_tempo_bpm`（+ s3 弱起负起点），不是端点族；内容线已补 v1 tempo / 切 v2。

---

## 修复建议（用户 2026-12-05 14:36 已确认口径）

### 批次 A：内容/数据一致性（建议先做，收益最大）
- **A1 读数补全**：`rhythm-short-long-v2` / `rhythm-syncopation-v2` / `contour-free-v2` 读数已由内容线补；**s3 不能照抄 v2 MIDI**（2.5 仍 59），须先重制 v2 MIDI（59→71）再补 `pitch-large-leap-v2` 读数。
- **A2 双源统一**：s3/s6/s7/s8 的讲稿 show、题库主问题/高亮、document 的 score 全部切 v2（同一提交改 design + document + bank）；v1 保留历史件。
- **A3 节奏窗口/小节**：s4 讲稿 show 与题目 [3,3] 对齐（或题目改 [2,2]）；s4 补 auditions；s5 show[1] 处理（去掉或改多谱卡口径）；s6/s7 v1 tempo 补 80（若暂不切 v2）。
- **A4 内容口径**：s1 click_enabled；s13/s14 讲解试听去留/标签；s5 第 3 小节谱面是否要显示。
- **A5 守卫**：加一条「show/audition/bank/highlight 的 ref 版本一致 + tempo/读数存在 + bars 可渲染」的内容守卫测试（设计/文档/题库三源），防止再漂移。

### 批次 B：平台/UI
- **B1** 答题轨返听纳入全局试听互斥（第 7 条，P0）。
- **B2** 软评议位置调整（第 8 条）。
- **B3** 「放进答题轨」加载中按钮 loading/禁用 + 实践二原型可见性提示（第 9 条）。
- **B4** `KnowledgeStep` 加 `key={step.view.step_id}` + `ScoreCardView` 材料变化清空/loading（第 5 条机制已定位；CDP 抓帧确认混合形态），e2e 断言切步后谱卡 ref 等于当前步。
- **B5** 审计更正：题目/讲稿都走 `play_ref`，legacy 仅 s19；v1 题目整条播已由内容线补 tempo/切 v2 解决，无需换端点族。

### 批次 C：复现/取证（修 A4/B4 前）
- 节奏四题：抓 `play_ref` 请求的 `start_seconds/duration_seconds` 与内核实际播放（题目/讲稿都 play_ref；legacy 仅 s19），逐条确认甲/乙窗口。
- s5→s7 跨步谱卡：CDP 抓 `data-lesson-teach-score`/`data-lesson-score-card` 与请求时序，确认是否残留。
- 实践二：确认用户当时相位/位置（原型卡 vs 答题轨 clip）。

---

## 确认记录（用户 2026-12-05 14:36）

- s1 click=true（从 S1 起，查无教学理由）；s13/s14 讲解试听保留；节奏按原页 P21 重排；软评议按「谱例下、下一实践行上」（A）；实践二答题轨应预置原型片段（`exercise2-prototype`，现在没有）；答题轨返听互斥同轮；包修完复测再出。

---

## 本轮不做/边界

- 本报告/审计为只读；修复在 R1/R2/R3 三线，未 commit，不在本报告。
- 结论中「待复现」的条目（第 4/5/9、B4）以 CDP/真栈取证后再定；不把推测写成定论。
- 619 click、622 legacy 骨架、616 等价题等仍后置；本轮不涉及。
