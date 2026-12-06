# 512 SEED-READINGS-1（课程线 D-3）：两条 seed MIDI 的读数门（零栈，放大取证）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——503 前提矛盾第 2 条：exercise2-prototype 与 sanshilipu-first-two-phrases-rhythm（S17/S18 的参照 seed）不在 19 条读数门清单内，消费前必须过读数或听核门（P1 纪律）。483 读数先例（`readings483` 产线）续任。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P2 / 零栈约 1.5 小时 / 依赖无。
- 输入：`assets/seed-midi-manifest.json`（两条 seed 的显式音符表与 source_sha256=教材 PDF）；教材 PDF 原页（483 的取证图来源与坐标原点约定：**原点=第一个音、前导休止为负 onset**）；读数 schema 沿 `coord/runs/LESSON-READINGS-1/readings.yaml` 现有条目形态。
- 目标：
  1. 两条 seed 逐音读数：每音的减时线数、八度点、升降号、附点/延音线（483 语义），写成独立读数卷 `coord/runs/SEED-READINGS-1/seed_readings.yaml`（不直接改 483 的 readings.yaml——合入与否主管定）。
  2. **放大取证图**：每条至少一张原页放大图（能看清减时线与八度点），存 run 目录。
  3. **与 seed MIDI 对拍**：seed manifest 的显式音符表逐音核对读数；不一致处如实列出（不改 seed 不改读数）。
  4. 不确定处显式标 uncertain（先例：483 两处不确定留听核裁定）。
- 文件域：只写 `coord/runs/SEED-READINGS-1/`。
- 验收标准：读数卷两条齐全、取证图在卷、对拍结论明确（一致/差异清单）、uncertain 标注；回执 ≤10 行。
- 停止条件：教材原页找不到或 seed 的 source_sha256 对不上来源 → 停下报告；读数与 seed 音符表大面积矛盾（可能是 seed 本身错）→ 停下报告取证，不擅自改。
- 领取：flash 子代理 `seedread512`（readings483 产线续任）2026-11-25 晚派发；worktree `D:/Vit_DAW_wt_pc512` / 分支 `pc512-seedread`。
- 回执：读数卷 `coord/runs/SEED-READINGS-1/seed_readings.yaml`（两条齐全，vit.lesson_readings.v0 沿 483 形态）+ 逐音对拍 `seed_diff.json` + 取证图 12 张 `evidence/`（动机行 10x；三十里铺整行 6x 两张 + 逐小节 14x/16x 九张）+ 方法工件（crop_evidence.py、spec_round*.json、diff_vs_manifest.py），均在 worktree pc512-seedread，未提交未合入。
  对拍结论：exercise2-prototype 7/7 一致（onset/dur/degree/pitch 含 1=C 映射全对）；sanshilipu-first-two-phrases-rhythm 22/22 节奏一致（rhythm-only）。mismatch=0；uncertain=0；停止条件零触发——教材原 PDF sha256 `4fe0fedd…` 直接亲证一致，两页 PNG 与两只 seed MIDI 哈希均与 manifest/source 缓存一致。
  自行决定点①：sanshilipu 原页有真实音高（不同于 483 rhythm-X"谱无音高才占位"前提），degree/octave 如实录（key_note_midi=60，页头明示 1=C），rhythm_only=true 仅标注 seed 侧 GM37 不编码音高；②动机行内未印调号，1=C 沿 483 同页（printed 29）develop-* 先例 + manifest 音高映射互证。
  读数发现（供知悉，不改 seed 不改读数）：b1/b5 三音八度点 16x 钉死为上方点（整页低分辨率疑似 2̣ 下点，放大后排除）；第一行 b3 有两条圆滑线（5.→6、5→2）、第二行 b7 整小节无弧线，已如实分记；全摘引无延音线/升降号/装饰音/三连音。
- 验收：**PASS，合入 main `b13c5190`**（2026-11-25 晚窗）。对拍机械证据强于目检，主管采纳；b1/b5 八度点上位 16x 钉死。S17/S18 参照材料的 P1 门达成（读数侧；听核仍候 513 渲染）。
