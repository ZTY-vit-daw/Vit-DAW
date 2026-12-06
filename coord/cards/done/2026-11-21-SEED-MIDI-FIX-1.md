# SEED-MIDI-FIX-1：《三十里铺》种子旋律 MIDI 节拍修复+模板随改+459 重渲

- 池序 464；P1；PC；发卡=lead（2026-11-21 用户听核否决 6 枚样本后的根因修复）；派发确认=free 车道授权；验收负责人=lead（重渲听核=用户）。

## 根因（证据链在卷）

- `reference-sanshilipu-melody_first8_C_80bpm.mid`（MATERIAL-TRANSCRIBE-2 批4产物，transcribed_unverified）：每句 bar3 末两音 onset 晚一整拍（5.0→6.0、5.5→6.5），bar4 二分音符被挤成同刻重复音、长音丢失。
- 符号读数正确（与目录视觉核对一致 `1̇2̇2̇｜5̇1̇6｜5.6 5 2｜5-`）；错在生成器节拍累加；其「验证 PASS」为生成器自回读自洽，未对拍已核对的节奏版。
- 已核对节奏版 `sanshilipu-first8_rhythm-only_GM37_80bpm.mid` 的 onset 为正确基准：0,0.5,1.5,2.0,2.5,3.5,4.0,4.75,5.0,5.5,6.0（每句 11 音）×2。

## 目标

1. **重制旋律 MIDI**：节奏版 onset（checked 基准）+ 目录音高 `[72,74,74,79,72,69,67(附点0.75),69(0.25),67(0.5),62(0.5),67(2.0)]`×2；保留原调号/拍号/BPM 元数据；新生成脚本+对拍验证（对节奏版 onset 逐音断言+对目录符号断言，**禁止生成器自回读当验证**）。
2. **模板随改**：教学模板（melody-drum-v1 资产）旋律 clip 音符按修正 MIDI 重建（373/384 固化 state 不动——音色后续由 459 选定后再换）。
3. **459 装置随改**：MELODY_NOTES 改为修正序列。
4. **459 重渲（lead 真栈）**：先跑 alias 引导环补桥接覆盖率（上轮 186/573=残缺音色的根因，不得再跳），再 capture/probe/sample 重出样本候用户听核。
5. **八度点余项**：若用户听重渲后音区仍不对=高八度点误读（转写自declared），按用户指示整体移八度一行改。

## 约束与验收

- 文件域：`coord/lesson-designs/music-creation-unit2/assets/midi/`（新 MIDI+生成脚本）+`coord/lesson-designs/music-creation-unit2/tools/`+模板资产目录+459 装置文件+`coord/runs/SEED-MIDI-FIX-1/`。
- 旧 MIDI 不删（历史工件），新文件以 `_v2` 后缀落地+catalog.yaml 更新条目指向 v2（原条目标注 superseded_by）。
- 零栈门：新脚本回读+对拍断言 exit 0；§12；回执≤15 行。worktree：新建，分支 `pc464-seedfix`。
- 流程规则随卡落 AGENTS/裁定档：**transcribed_unverified 素材入教学模板前必须过对拍（与 checked 同源参照）或听核门**（373 教训）。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道子代理 seedfix464）
- 领取时 main HEAD：`c8795b79182633c25cf575a467bc975b1b77a82f`
- owner：免费车道执行子代理（GLM-5.3 flash 产线 seedfix464）／PC（Windows Git Bash）
- 分支：`pc464-seedfix`；worktree：`D:/Vit_DAW_wt_pc464`（基线=领取时 main HEAD，干净检出）
- 领取时 main 工作树 diff（与本卡无关、不重叠）：47 files（CURRENT-STATE.md / VitApp Workspace 两件 / coord/runs 各卡工件，4849+/4616-），均为领取前既有改动，不整理不覆盖
- 本轮范围：目标 1/2/3+catalog+裁定档（零栈）；目标 4 真栈重渲与 5 用户听核留 lead
- 执行进度日志：`coord/runs/SEED-MIDI-FIX-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：seedfix464（worktree D:/Vit_DAW_wt_pc464，分支 pc464-seedfix）。
- **病灶定位（防再发）**：transcribe_batch4.py **第 102 行**——bar3「5 2」锚 `t+2*Q`，而附点八分(360)+十六分(120)恰占 1 拍（480 tick=Q），正确锚 `t+Q`；5.0/5.5→6.0/6.5，且第 105 行 bar4 二分音落 6.0 与错位音同刻同音高碰撞（batch4 verification JSON 每句末三音 67,67,62 铁证）；459 装置零栈解析同刻去重→长音丢失→20 音。其 PASS=生成器自回读自洽。详见 REPORT。
- 交付：①v2 MIDI `assets/midi/reference-sanshilipu-melody_first8_C_80bpm_v2.mid`（22 音，onset/时值解析自 checked 节奏版，音高取目录读数；format0/PPQ480/2/4/80 与 v1 元数据族一致）+生成器 `tools/build_reference_melody_v2.py`；②独立对拍验证 `tools/verify_reference_melody_v2.py` **10/10 PASS exit 0**（对 checked 节奏版逐音 onset+卡面基准双锚、目录音高、总拍 16.0、时值、元数据；与生成器零共享代码，验证器首跑抓出拍号分母笔误后修正复跑）；记录 `coord/runs/SEED-MIDI-FIX-1/verification_v2.json`；③459 装置 MELODY_NOTES→v2 22 音（py_compile 0+装置 vs v2 逐音 MATCH），注释 20→22 同步；④catalog.yaml v1 标 superseded_by+defect_note、新条目 v2（generated_symbolic_checked/sound_check=not_performed）；⑤裁定档 `coord/rulings/2026-11-21-unverified-transcription-gate.md`（对拍门/听核门+自回读不算门+消费链回查义务）。
- **模板随改=前提被证据推翻，模板未动待 lead 裁定**：melody-drum-v1 资产内**不存在**三里铺旋律音符（两 melody clip 均为占位 p60 scaffold：manifest kind=placeholder_pitch+builder src_template_build.py 占位生成+coursetemplate.go 校验器强制；全库 grep p=72/74/79 命中仅 run 快照与 B4 变异痕迹）；错位旋律活体仅 catalog 资产（已重制）与 459 装置注入（已随改）两处。若需模板内嵌参考旋律（manifest kind/校验器/design r-reference 语义配套变更）请另开卡。373/384 state 未触碰。
- 验收命令+退出码：`python -I build_reference_melody_v2.py`=0；`python -I verify_reference_melody_v2.py`=0（10/10）；`py_compile` 装置=0；`cd agent && go build ./...`=0；`go test ./internal/coursetemplate -count=1`=ok；catalog YAML 解析=OK。
- 遗留/风险：①目标 4（lead 真栈 alias 环补桥接+capture/probe/sample 重渲）与目标 5（用户听核音区裁定）未做——本腿零栈交付不构成端到端完成；②v2 音区按八度点读法（1̇=72/2̇=74/5̇=79），听核后若不对按目标 5 整体移八度；③batch4 其余 4 条 transcribed_unverified（develop-*）不扩域，消费前各自过裁定档门。
- 证据：`coord/runs/SEED-MIDI-FIX-1/`（PROGRESS.md 全日志+REPORT.md 病灶/证据链+verification_v2.json）。
