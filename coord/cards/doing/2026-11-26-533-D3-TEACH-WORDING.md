# 533-D3：讲稿内容与教学措辞重设计（内容面）

- 报告：用户手测 2026-11-26 晚「讲解流程合理，但内容表达设计与教学措辞待重新设计」
- 指派：lead（与用户过体例后再改文档）；状态：待设计讨论
- 现状：21 块 teach（正文/要点/听点/易错/口吻提示）能渲染（图文谱听），文案为 lead 初稿，
  教材口径但偏“说明文”，不够课堂口吻/不够像老师带学生
- 待定（需用户拍板）：
  1. 讲解体例：先例（听）→ 现象 → 概念 → 易错 → 一句练习衔接？每块字数上限？
  2. 是否引入“教师示范/追问句”模板（例：先别急着看谱，听这一句…）
  3. 是否需要分学段/分层措辞（当前只一套）
  4. 讲稿是否允许 agent 二次口头改写（红线：不改事实/不加教材外内容）
- 落地物：`coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml` 的 teach.text/
  points 重写 + 逐块审阅记录
- 验收：用户逐块手测审阅（先 3 块试点，认可后再全量）

## 全量 18 块派发（2026-11-28 18:2x，lead）

- 用户确认（11-28）：前 3 块（开场 / 同音反复 / 级进）口吻通过，按同体例铺开其余 18 块（s3–s20：知识点 3–11、板块四、实践一四形态、实践二、实践三、成曲两版、收局）。
- 领取（lead 代登记）：owner=`teachscriptd3`（免费车道 freeflash，GLM-5.3-Flash；PC；ZCode 主管会话派发）；worktree `D:/Vit_DAW_wt_d3full`；分支 `pc-533-d3-full`；基线 main `dc118ba31`。
- 范围：只改 `teach.text`、`teach.points`（≤3 条短语）、`teach.check_question`，并按前 3 块做法删 `listening_focus`；其余字段（id、顺序、kind、question_refs、材料引用、common_mistakes）不动。事实出处优先级：`LESSON-READINGS-1/readings.yaml` > 教材页图 > 现有 YAML；出处不足的不写进台词。事实修正逐条列入对照稿供用户审。
- 交付：分支上的 YAML + 逐块对照稿 `coord/decisions/2026-11-28-d3-full-script-draft.md`（原文 / 改后 / 出处 / 存疑）。**不合 main**，等用户逐块审阅后由 lead 合入。
- 自动门：YAML 可解析且 21 步；`go test ./internal/lessondoc ./internal/lessonbank ./internal/lessonrun ./internal/lessonrender -count=1` exit 0。

## 执行回执（`teachscriptd3`，2026-11-28 18:5x–19:0x）

- 分支 `pc-533-d3-full` @ `518446405`（基线 `dfaa7cd5e`）；18 块（s3–s20）全部完成；**未合 main**。
- 自动门（均 exit 0）：`TestValidateRepoLessonDocument`（steps=21，points=63）；lessondoc / lessonbank / lessonrun / lessonrender 四包；YAML 解析 21 步。执行侧注：卡面写的仓库相对路径在测试 cwd 解析不到，改用绝对路径传入。
- 对照稿 [2026-11-28-d3-full-script-draft.md](../../decisions/2026-11-28-d3-full-script-draft.md)：事实修正 8 条、存疑 4 条。
- 主管结构核对（lead 19:0x，脚本比对基线与分支）：除 `teach.text / points / check_question / listening_focus` 外全文相等；s0–s2 未动；`listening_focus` 余 0；每块 points=3。字数：讲解块 79–97（s3–s11 中 7 块超体例 80 字 1–17 字；已通过的试点 s0–s2 本身为 94 / 89 / 97），s12 115，其余 83–97。
- 状态：**候用户逐块审阅**（含事实修正 8 条与存疑 4 条）；审完后 lead 合入。
