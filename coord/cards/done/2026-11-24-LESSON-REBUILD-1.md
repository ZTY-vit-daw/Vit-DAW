# 488 LESSON-REBUILD-1：按读数重做 14 条谱例 MIDI + catalog 更新（零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——用户 2026-11-23 晚窗「其他的可以修」（[课程设计裁定档](../../decisions/2026-11-23-simulated-lesson-coursedesign.md) §六）。输入是已验收的 483 读数（合入 `62fa317a`）：与现有 MIDI 相比，14 条里音高有差异 9 条、起点或时值有差异 6 条、完全一致只有 4 条。
- 验收负责人：GLM 主管决策流；听核 = 用户
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5 小时 / 依赖 483（已合入）
- 目标：
  1. **生成器** `coord/lesson-designs/music-creation-unit2/tools/build_from_readings.py`：读 `coord/runs/LESSON-READINGS-1/readings.yaml`（只读），为 14 条各生成一个新 MIDI，文件名 = 原 catalog 条目的文件名去掉 `.mid` 加 `_v2`。规则：
     - 音高：`key_note_midi` + 级数的半音数（1 至 7 对应 0、2、4、5、7、9、11）+ `octave × 12` + 升降号。X 谱（`key_note_midi` 为 null）写 GM 打击乐（通道 10、音符 37）。
     - 时间：拍 × 480 取整成 tick。`dur = 0` 的装饰音不写入 MIDI；休止不写音符。
     - 延音线（`ties`，两端同音高）：合并为一个发声的音，时值相加。
     - 拍号事件：tick 0 必写首项拍号；之后每个与前一拍号不同的小节起点写 0x58。
     - 速度、通道与音色沿原条目（catalog 的 `demo_tempo_bpm`、`instrument_hint`）；力度沿原文件取值，查不到就用 80 并在回执里说明。
     - 弱起：文件从第一个音或第一个休止开始，弱起小节照读数的拍数；tick 0 写该小节的拍号。
     - 输出确定：同一份读数连跑两次，文件字节相同。
  2. **独立验证器** `tools/verify_from_readings.py`（与生成器零共享代码，自带 SMF 解析）：逐条回读新 MIDI，与读数逐音对拍——音高、起点、时值（装饰音跳过、延音线合并后比较）、拍号事件序列、每个小节的音符加休止合计等于该小节拍数、无同刻叠音、无空小节（弱起小节除外）。输出 `coord/runs/LESSON-REBUILD-1/verification.json`。
  3. **catalog 文本级更新**（不整体重写；改完用 PyYAML `safe_load` 验证）：
     - 14 条原条目加 `superseded_by` 与 `defect_note`（要点引 483 `REPORT.md` §4）。
     - 14 条新条目：`status: generated_symbolic_checked`（仅指与读数对拍通过）、`sound_check: not_performed`、`provenance`（指向 readings.yaml 与生成器）、`verification`（指向验证 JSON）、`pickup_beats`（弱起小节实有拍数，无弱起写 0）、`grace_notes_not_encoded`（数量）、读数里的 `uncertain` 原样带入。
     - `excerpt` 文字按页面更正：483 `REPORT.md` §3 的 6 项冲突（含《怀念战友》拍号为 2/4、3/4 混合）。
     - 另修两处 482 遗留：《烈士墓前》provenance 的「第 4 小节=四个八分+八分休止」改为「三个八分+八分休止」；`rhythm-short-long` 的 excerpt「两八分+四分+二分延长」改为「两八分+附点二分」。
  4. **体检**：`python -I tools/lint_lesson_catalog_midi.py` exit 0；结果写进 `coord/runs/LESSON-REBUILD-1/LINT.md`（新文件里不应再有碰撞与空小节）。
- 文件域：`coord/lesson-designs/music-creation-unit2/assets/midi/`（只新增 `_v2` 文件，不改任何既有文件）、`assets/catalog.yaml`（文本级）、`tools/`（新生成器与验证器；既有脚本不动）、`coord/runs/LESSON-REBUILD-1/`。`coord/runs/LESSON-READINGS-1/` 只读。
- 并行与资源：零栈、零 LLM 调用、不启栈；独立 worktree；与 485（`VitApp/`）、486（`agent/webui/`）、489（`agent/internal/chat/semantic_treatment_strategy.go`）并行，文件域不相交。
- 验收标准（主管复跑）：
  1. `python -I coord/lesson-designs/music-creation-unit2/tools/build_from_readings.py` exit 0；连跑两次后 `git status --short` 不出现新变化。
  2. `python -I coord/lesson-designs/music-creation-unit2/tools/verify_from_readings.py` exit 0，14 条全部 PASS。
  3. `python -I coord/lesson-designs/music-creation-unit2/tools/lint_lesson_catalog_midi.py` exit 0。
  4. `catalog.yaml` 可被 PyYAML `safe_load` 解析，文件引用唯一。
  5. 回执不超过 12 行：diff 文件清单、三条命令与退出码、14 条各多少音、合并了多少处延音线、明确「零真栈、未听核」。
- 停止条件：读数文件某条通不过 `coord/runs/LESSON-READINGS-1/validate_readings.py` → 停；读数内部矛盾（某小节拍数与拍号对不上、延音线两端音高不同等）→ 停下报告是哪一条；必须改 `readings.yaml` 才能继续 → 停；需要改任何既有 MIDI 或既有脚本 → 停。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `rebuild488` / 分支 `pc488-rebuild` / worktree `D:/Vit_DAW_wt_pc488`（基线 = 本卡的领取提交）
- 回执：（执行侧 `rebuild488`）commit `2f30c56f`；23 个文件：`catalog.yaml`（42 条）、14 个 `_v2.mid`、`tools/build_from_readings.py`、`tools/verify_from_readings.py`、`coord/runs/LESSON-REBUILD-1/`；另有 lint 工具硬编码的输出刷新了 `coord/runs/LESSON-MATERIAL-FIX-1/lint_482_r3.json`。build 连跑两次 exit 0 且无变化；verify exit 0（14/14，每条 11 项检查）；lint exit 0。延音线合并 4 处；装饰音 6 个未编码。零真栈、未听核。
- 验收：**PASS，合入 main `361aaa40`**（2026-11-24 晚窗）。主管复核：另写解析器独立读 7 条 v2（《怀念战友》《海港之夜》、切分、《东方之珠》《早晨的问候》《二月里来》《小草》），与读数一致——混合拍号事件、弱起前的休止、跨小节延音线合并、三连音、十六分休止留空都对；复跑 build 两次、verify、lint 均 exit 0，复跑后工作树无变化；catalog 42 条、id 唯一。读数里 2 处不确定随条目标注，留用户对原书与听核。
