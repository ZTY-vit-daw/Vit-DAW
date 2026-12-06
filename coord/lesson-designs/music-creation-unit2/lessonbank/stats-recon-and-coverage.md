# 519 LESSONBANK-CONTENT-1 对账附表与题型覆盖（供用户过目定案；不阻塞内容卷）

- 起草：bankcontent519 执行子代理 / 2026-11-25；worktree `D:/Vit_DAW_wt_pc519`（分支 `pc519-bankcontent`，基线 `0b4c9346`）。
- 复算口径：505 LESSONBANK-1 在 `agent/internal/lessonbank/facts.go` 定死并在测试钉死的三个口径（口径一弱起跨界算相邻；口径二五声三度 6—1、3—5 计级进；口径三变化音参与按半音距离归类；方向变化=跳过同音对后的方向翻转；大跳折回=大跳后第一个方向事件反向）。
- 复算数据出处：`coord/runs/LESSONBANK-CONTENT-1/validation-final.log`（TestContent519ReconStats 段；命令与退出码见同目录 COMMANDS.txt）。

## A. 三处统计表对账（505 上报的三处差异 + 本卡新查出一处）

| 行 | 谱例/条目 | 定稿统计表值 | 505 复算口径实测 | 差异定位 | 进课堂展示哪版（待用户定案） |
|---|---|---|---|---|---|
| 1 | 《哆来咪》级进（定稿板块一表） | 级进 20、大跳 0 | 全卷 21 音 20 对 = 级进 14 + 四度大跳 3（5̣→1、6̣→2、7̣→3）+ 八度大跳 3（句间 6→6̣、7→7̣ 跨句）；第一句在卷 7 音 6 对 = 上行级进 5 + 四度 1 | 「级进 20/大跳 0」按 v2 MIDI 不可复算；20 对中仅 14 对是级进（505 差异台账第 2 条，本卡复跑第一句旁证一致） | 题库与课堂展示建议用复算口径行（S2 主用答案 A 不受影响）；用户定 |
| 2 | 《烈士墓前》行内和（定稿板块一表） | 同音 6、级进 3、五声 0、小跳 1、大跳 1（=11 对） | 13 音 12 对 = 同音 6、级进 4（严格级进 2＋五声三度 2）、三度小跳 1、大跳 1（=12 对） | 差的那 1 对已定位：**第 9 对 1̇→6（下行五声三度 6—1 形态，口径二计入级进）**——定稿行只计了上行镜像对（第 6 对 6→1̇）。505 台账的「差 1 对无法归属」就此关掉；catalog excerpt「13 音」正确 | 建议修正行 = 同音 6／级进 4／（五声三度 2 计入级进）／小跳 1／大跳 1＝12 对；用户定 |
| 3 | 《乘胜追击》方向变化（定稿板块三表） | 方向变化 7 | 方向变化 3（跳过同音对口径）；同音 18／级进 4／三度 0／大跳 1 均逐格复现 | 7 与现行复算口径不可复算（疑按含同音对的口径）；定稿表其余各格都能在现行口径下复现，唯独此格 | 题库用复算口径（S9 主用答案 A＝同音 18/23 过半，不受影响）；用户定 |
| 4 | S1 等价题问法窗（本卡新查出） | 定稿 S1 出题 3「问法同第 1 题」（听开头**四个**音） | 《烈士墓前》第 1 小节仅 3 音、全卷第 4 音已换 6（pitch 69）→ count=4 复算**题不适定**（fail-closed，复算不出 B） | 内容卷按 count=3、播放区间=第 1 小节登记（前 3 音 5 5 5 同高→复算 B，与清单 S1 行「备用题答案 B」一致）；bank.yaml s1-equiv 注释已带差异标注 | 认可 count=3，或改问法（如「听第 1 小节」）；用户定 |

## B. 题型覆盖表（清单 §2 题型行，全部有端到端一例）

| # | 清单题型行条目 | schema 题型/规则 | 本卷题目（id） |
|---|---|---|---|
| ① | 选择题·听一段 | choice_listen | s1/s2/s3/s5/s6/s8/s9/s10/s11 主用＋s1 等价＋s5 等价＋s11 等价（12 题） |
| ② | 选择题·听辨两条（甲、乙） | choice_listen_pair | s4-main-uniform-pair、s4-equiv-uniform-pair、s6-equiv-short-long-pair |
| ③ | 选择题·看谱（并排小节） | choice_score | s4-score-uniform-bar（并排三小节）、s7/s8/s9 等价看谱 |
| ④ | 选择题·听且同时出节拍器拍点 | choice_listen_click | s7-main-syncopation-click-beat（拍点经内核出声＝S7 真栈腿） |
| ⑤ | 谱面点选·点出所有满足条件的音 | score_click: click_same_as_previous（s1、s9）、click_large_leap_landings（s3、s11） | 4 题 |
| ⑥ | 谱面点选·点出长的那一个音 | score_click: click_longest_note（s5＝第 1 音、s6＝第 3 音） | 2 题 |
| ⑦ | 谱面点选·点出最高与最低的音 | score_click: click_extreme_pitch_notes（s10，最高 3̇×2＋最低 6×1） | 1 题 |
| — | （附）点出句首出现次数最多的音 | score_click: click_most_frequent_pitch（s8 核心音 2×7） | 1 题 |

注：①–⑦ 按卡面「全部七种」计；清单 §2 行的点选括号实列四子类，本卷四子类各自独立成题（⑤含两种规则实例），任何数法下均全覆盖。共 28 题，S1–S11 每知识点 ≥1 题，等价题链 8 条。

## C. 505 schema 装不下清单（未擅自凑装；需 505 additive 或主管裁内容改法）

| # | 清单/定稿要求的题 | 装不下的原因（程序证据） | 需要什么 |
|---|---|---|---|
| G1 | S2 备用《小白菜》「一个音挨一个音往下走」答案 A | `step_motion_dominant` 的 A 分支要求 `DescendingSteps==0`（只表达上行主导）；实测小白菜 18 对＝同音 5／级进 9（下行 9、上行 0）／小跳 1／大跳 3 → 级进不过半且非纯上行，规则永远无法输出下行键（validation-final.log 小白菜行） | additive：规则加方向参数或新增下行主导规则 |
| G2 | S2 点选（备用）「点出所有上行级进／下行级进的音」 | 点选规则闭集只有 5 条（同高／大跳落音／最长音／极值音高／核心音），无级进点选 | additive：`click_step_notes`＋方向参数 |
| G3 | S3 备用术语题「三度的跳进叫什么，四度及以上叫什么」 | choiceRules 全部 minMate≥1（必须挂 ≥1 材料引用）；术语题无谱例可挂，挂材料即造假题面 | additive：无材料规则或新题型 |
| G4 | S10 备用听辨两条「哪一条有大跳」（甲=平缓进行、乙=跌宕起伏，答案乙） | `large_leap_presence` minMate=maxMate=1（仅单材料）；无甲乙 pair 版大跳规则 | additive：pair 版大跳规则 |
| G5 | 高亮集合（D1 裁定：逐音集合作为可选字段 highlight 登记） | `Question` 无 highlight 字段且解析 KnownFields(true) fail-closed——写进 bank.yaml 整卷被拒 | additive：Question 增加可选 highlight 字段；本卡口径已在 `unit2-highlight-annex.yaml` 定死（29 条，逐音集合/小节窗/教师选择三类），落字段后并入 |

## D. 随卷登记件指针

- 内容卷：`lessonbank/bank.yaml`（28 题）；负例自检卷：`lessonbank/bank-negative-check.yaml`（故意错答 C，三验拦截实证见 run 日志）。
- 补充读数：`lessonbank/unit2-lieshimuqian.readings.yaml`（烈士墓前 13 音，来源=482 R3 PAGE_LIESHI 页面读数＋P1 听核过；505 同法）。
- S12 展示条目（只讲不设题）：`lessonbank/unit2-s12-display.yaml`（《怀念战友》《小草》，含拍号混合与倚音注记）。
- 高亮附卷：`lessonbank/unit2-highlight-annex.yaml`。
- 装饰音纪律：S8《二月里来》5 个装饰音（读数 grace_notes=[4,5,12,13,28]，dur=0）不进判定序列、不出装饰音题；S12《怀念战友》1 个倚音只在展示讲解口头提。
