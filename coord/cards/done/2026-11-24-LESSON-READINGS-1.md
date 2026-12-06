# 483 LESSON-READINGS-1：教材谱例显式读数（放大取证；只读材料，零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——用户 2026-11-23 晚窗「其他的可以修」（课程设计裁定档 §六）与 2026-11-21 未听核转写门裁定（`coord/rulings/2026-11-21-unverified-transcription-gate.md`）。本卡只产出读数与取证图，不改任何 MIDI 与 catalog；发卡依据是 482 验收的发现：批量转写普遍只对了音高数字，减时线、拍号、延音线有系统性错误。
- 验收负责人：GLM 主管决策流（抽查取证图）；读数的最终确认 = 用户听核
- 优先级 / 预估 / 依赖：P1（课程设计线，题库与程序校验的前置）/ 零栈约 1–1.5 小时 / 无依赖
- 目标：对下列 14 条谱例，按原页**逐小节放大转写成显式读数**并留取证图；与现有 MIDI 逐音对比，只报差异不修。14 条（catalog id）：
  - 板块一：`pitch-step-down`（小白菜，P19）、`pitch-small-leap`（共产儿童团歌，P19）、`pitch-large-leap`（东方之珠，P20）
  - 板块二：`rhythm-short-long`、`rhythm-syncopation`（P21；该页扫描模糊，尽力而为，读不清的小节标 uncertain）
  - 板块三：`contour-free`（二月里来，P22）、`contour-smooth`（早晨的问候，P25）、`contour-wave`（海港之夜，P26，只取第一行）
  - 板块四：`analysis-huainian`（怀念战友，P27）、`analysis-xiaocao`（小草，P28）
  - 实践二：`develop-ornament`、`develop-rhythm`、`develop-augment-meter`、`develop-shift-rhythm`（P29）
- 文件域：只写 `coord/runs/LESSON-READINGS-1/`（`readings.yaml`、`REPORT.md`、`validate_readings.py`、`diff_existing_midi.py`、`evidence/*.png`、`diff.json`）。**不得写入** `coord/lesson-designs/music-creation-unit2/` 下的任何文件（`assets/`、`tools/`、`source/`、`catalog.yaml`），不得改卡片、POOL-INDEX、ROSTER。
- 并行与资源：零栈、零 LLM 调用、不启栈；独立 worktree；与 482 续任（分支 `pc482-materialfix`，在改 `assets/` 与 `catalog.yaml`）并行——本卡对那些路径只读，以自己 worktree 里的版本为准。
- 读数格式（`readings.yaml`，`schema_version: vit.lesson_readings.v0`）：每条谱例一个 entry：`id`、`title`、`source_image`、`printed_page`、`key_note_midi`（调 do 的 MIDI 音高，沿目录既有八度）、`bars`（按原页顺序；每个 bar：`index`、`meter`（如 `3/4`；谱内换拍号逐小节写）、`pickup`（弱起小节 true）、`beats`（本小节实有拍数）、`notes`：每音 `{onset, dur, degree, octave, accidental, beam}`——`onset`/`dur` 以四分音符为 1 拍、相对全曲第一个音；`octave` 是八度点数（0 无、1 上一点、2 上两点、-1 下一点）；`accidental` 取 `null`/`sharp`/`flat`；`beam` 是减时线数 0/1/2））、`ties`（同音高延音线，音符全局序号对）、`slurs`（不同音高的弧线）、`tuplets`（三连音等：组内音符序号与比率）、`grace_notes`（小音符序号）、`uncertain`（读不准的小节、音符与原因）、`evidence`（取证图相对路径）。休止不写成音符，写进 bar 的 `rests`（`{onset, dur}`）。
- 验收标准：
  1. `python -I coord/runs/LESSON-READINGS-1/validate_readings.py` 退出码 0：YAML 可解析；14 条齐全；每个音字段完整；每个小节的音符与休止时值合计等于拍号拍数（弱起小节与末小节的尾部休止允许不等，但须在 bar 上显式声明）；`evidence` 指向的文件存在；`uncertain` 里的条目都能定位到具体小节与音符。
  2. `python -I coord/runs/LESSON-READINGS-1/diff_existing_midi.py` 退出码 0，产出 `diff.json`：14 条逐条与 `assets/midi/` 现有 MIDI 对比，列出音符数、音高、起点、时值的差异，逐小节给出。
  3. 每条谱例至少一张不小于 6 倍的整行取证图；每个音的减时线数、八度点有据可查（像素坐标记录进 `REPORT.md` 或 JSON，做法沿用 482 续任 R2）。
  4. 回执不超过 12 行，写明：uncertain 的小节数与清单、与现有 MIDI 有差异的条目数、明确「零真栈、未听核、未改任何材料」。
- 停止条件：原页上某小节放大后仍读不清 → 标 `uncertain` 并说明，**不猜**；发现需要改 `assets/`、`tools/`、`catalog.yaml` 才能完成任务 → 停下报告；页面的拍号、音高与 catalog `excerpt` 文字冲突 → 以页面为准并写进 `REPORT.md`，不改 catalog。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `readings483` / 分支 `pc483-readings` / worktree `D:/Vit_DAW_wt_pc483`（基线 = 本卡的领取提交）
- 回执：（执行侧 `readings483`）commit `bda09f31`；`coord/runs/LESSON-READINGS-1/`：`readings.yaml`（14 条显式读数）、`REPORT.md`、`diff.json`、`validate_readings.py`、`diff_existing_midi.py`、`evidence/` 91 张取证图与 `evidence_index.json`。validate exit 0（0 errors, 0 warnings）；diff exit 0。与现有 MIDI：音高有差异 9 条、起点或时值有差异 6 条、完全一致 4 条。页面与 catalog 文字冲突 6 项。不确定 2 处：切分 bar2 第 4 个 X 的附点；二月里来 bar4 装饰音 6 的八度。零真栈、未听核、未改任何材料。子代理用量约 2600 万 token。
- 验收：**PASS，合入 main `62fa317a`**（2026-11-24 晚窗）。主管复核：复跑 validate 与 diff 均 exit 0；核对分支改动只在 run 目录内（131 个文件）；抽查 4 张取证图（《怀念战友》整行、切分 bar2 的 16 倍图、《海港之夜》整行、《二月里来》整行），与报告一致。读数的最终确认留用户听核；2 处不确定留用户对原书。后续：按读数重做 MIDI 另开卡。
