# 482 LESSON-MATERIAL-FIX-1：两条谱例的空小节修复 + 《烈士墓前》补转写 + 全目录结构体检（零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-23 晚窗会话，收工前写卡）/ 2026-11-24
- 派发确认：已确认——用户 2026-11-23 晚窗备课讨论「其他的可以修」；针对主管报告的两处材料缺陷与一项补转写。**明日派发**（gate 不开新开发面）。
- 验收负责人：GLM 主管决策流；听核 = 用户
- 优先级 / 预估 / 依赖：P1（课程设计线） / 零栈约 1 小时 / 无依赖
- 目标：
  1. **修复两条谱例**：`coord/lesson-designs/music-creation-unit2/assets/midi/pitch-repeat_annotated-phrase_F_96bpm.mid`（《我向党来唱支歌》）与 `pitch-step-up_textbook-excerpt_C_96bpm.mid`（《哆来咪》）。主管实测：前者 7 小节里只有 4 小节有音，教材第 17 页原页是连续的 4 小节 `5 5 5 5｜5 5 6 5｜2 2 2. 3｜1 1 5`；后者 23 小节里只有 12 小节有音，教材为 12 小节。音符内容不动，以 `_v2` 后缀出新文件，把多插的空小节压掉；旧文件保留作历史工件，catalog 条目标 `superseded_by` 与 `defect_note`（沿 464 先例）。
  2. **补转写《烈士墓前》**（教材第 17 页下半，1=C 2/4：`5. 5 5 0｜6. 6 6 0｜i. i i 6｜3 i 2 0`，谱上有三处同音反复标注）。登记 catalog：status=transcribed_unverified、sound_check=not_performed；用途 = 同音反复备用题。
  3. **全目录结构体检**（只读、只报告）：对 catalog 全部 MIDI 跑一遍——(a) 同一时刻同一音高的碰撞；(b) 同音高音符在时间上重叠；(c) 有音小节数与 catalog `excerpt` 所写小节数是否一致；(d) 总拍数是否为整小节；(e) 音符起点是否落在十六分网格。结果写 `coord/runs/LESSON-MATERIAL-FIX-1/LINT.md`，逐条列出；除第 1 条授权的两条外一律不修。
- 文件域：`coord/lesson-designs/music-creation-unit2/assets/`（新 MIDI）、`assets/catalog.yaml`、`tools/`（新脚本）、`coord/runs/LESSON-MATERIAL-FIX-1/`。
- 并行与资源：零栈、零 LLM、不启栈；独立 worktree；不碰其余 MIDI 的内容。
- 验收标准：
  1. 独立验证脚本（与生成器零共享代码，「生成器自回读」不算验证）对两条 v2 断言：音符序列（音高、时值）与 v1 逐音相同；有音小节数分别为 4 与 12；无空小节；无同刻同音碰撞；拍号、BPM、PPQ 与 v1 一致。exit 0。
  2. 《烈士墓前》MIDI 回读与上行简谱逐音一致，4 小节 2/4，总拍 8.0。
  3. `catalog.yaml` 可解析；状态如实（不写 checked）。
  4. `LINT.md` 覆盖全部条目。
  5. 回执不超过 12 行，明确写「零真栈、未听核」。
- 停止条件：v1 的音符内容与教材原页不一致（空小节之外）→ 停下报告，不改音符；《烈士墓前》的节奏读数存疑 → 停下报告，由用户对原页确认；体检发现第 1 条之外的缺陷 → 只报告不修。
- 领取：2026-11-24 晚窗 / 领取时本地 main `6209b536`（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `materials482` / 分支 `pc482-materialfix` / worktree `D:/Vit_DAW_wt_pc482`（基线 = 本卡的领取提交）
- 回执：（执行侧 `materials482`，三轮）R1 `6bc4698f`：两条 v2 空小节压缩 + 《烈士墓前》补转写 + 全目录体检（26 条），卡面验收标准达到；其中《我向党来唱支歌》v1 第 1 小节四个八分叠在同一 tick，按原页排成连续八分并提请复核。R2 `9ecfc3e8`：按主管读数核对原页，发现主管两处读数与页面不符（《哆来咪》第 2/6/10 小节为四个八分；《乘胜追击》第 5/6 小节为附点八分、十六分、四分且无休止），按停止条件停下并交 19 张取证图。R3 `8c7164b2`：按裁定读数重制四个文件；独立验证 `tools/verify_lesson_fix_482_r3.py` exit 0（32/32）；体检 `tools/lint_lesson_catalog_midi.py` exit 0（28 条，支持小节内换拍号）。零真栈、未听核。工件：`coord/runs/LESSON-MATERIAL-FIX-1/`（REPORT / LINT / PROGRESS、verification_482_r3.json、lint_482_r3.json、取证图）。
- 验收：**PASS，合入 main `ef8d7035`**（2026-11-24 晚窗，[裁定](../../rulings/2026-11-24-482-LESSON-MATERIAL-FIX-1-pass.md)）。主管复核：另写解析器逐音读五个文件，与原页读数一致；复跑验证脚本 32/32、体检脚本 exit 0（合并前后各一次）；v1 文件字节未动；catalog 为文本级修改。验收中查出卡面前提错误（v1 的节奏本来就有不对的地方）与主管两处读数误读，均在卷。遗留两处文字瑕疵随下一张材料卡改，不阻塞：《烈士墓前》provenance 里「第 4 小节=四个八分+八分休止」应为「三个八分+八分休止」；`rhythm-short-long` excerpt 的「四分+二分延长」未更正为「附点二分」。听核留用户。
