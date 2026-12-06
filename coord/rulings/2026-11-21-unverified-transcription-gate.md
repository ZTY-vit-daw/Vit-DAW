# 裁定：transcribed_unverified 素材入教学模板前必须过对拍门或听核门（373/464 教训）

- 时间：2026-11-21；落档：SEED-MIDI-FIX-1（池序 464）随卡执行；裁定人：lead（464 卡面约束「流程规则随卡落 AGENTS/裁定档」，发卡即裁定）。
- 依据：`coord/cards/todo/2026-11-21-SEED-MIDI-FIX-1.md`（根因节+约束节）；`coord/runs/MATERIAL-TRANSCRIBE-2/batch4/transcribe_batch4.py`（第 102 行节拍累加缺陷：bar3「5 2」锚 `t+2*Q`，应锚 `t+Q`=t+DE+S——附点八分+十六分恰占 1 拍；其验证 PASS 为生成器自回读自洽）；`coord/runs/SEED-MIDI-FIX-1/`（病灶定位 REPORT + v2 对拍记录）。

## 规则（即日起为现行语义）

1. 状态为 `transcribed_unverified`（或任何未经听核、未经独立校验的转录/生成素材）**不得直接写入教学模板资产、模板派生工程或装置注入序列**——melody-drum-v1 资产面、preset/教学装置的 `MELODY_*` 类注入序列、W01 编译装配面均在此列。
2. 入模板前必须二选一：
   - **对拍门**：与 checked 同源参照逐音断言——onset 对 checked 节奏版逐音比对、符号读数对目录/谱面断言、总拍数与小节结构断言；验证脚本必须**独立于生成器**（禁止生成器自回读当验证——v1 的 PASS 恰是自回读自洽），验证记录落 JSON 且可回指基准文件与脚本路径。
   - **听核门**：用户实际听核通过并留记录。
3. 通过对拍门的素材状态最高升 `generated_symbolic_checked`（symbolic 面）；`sound_check` 仍如实标 `not_performed`，不得写听核类状态，音区/音色歧义如实保留待听核裁定。
4. 生成器/转录批次自带的"验证 PASS"若为自回读自洽（对拍对象=同一份待验 spec），**不构成任何门**。批次验证记录必须写明对拍基准是什么；无 checked 同源参照时状态必须保持 `transcribed_unverified` 并停在本门外。
5. 消费链回查义务：判定某 unverified 素材"已被消费"时，除模板资产本体外，还须排查装置注入序列、派生工程、目录引用（464 实例：错位旋律本体不在模板资产内，而是经 459 装置零栈解析进入模板派生样本工程）。

## 违例链（为何立此门）

- MATERIAL-TRANSCRIBE-2 批4 产出 `reference-sanshilipu-melody_first8_C_80bpm.mid`（transcribed_unverified，自回读 PASS）→ 459 装置 `preset_capture_device.py` 零栈解析为 MELODY_NOTES 注入模板派生样本工程 → 用户听核 6 枚样本暴露节拍错位（bar3 末两音晚一拍、bar4 二分长音被同刻去重丢失，22→20 音）→ 464 定位为生成器节拍累加缺陷（非符号读数错误）。
- 373 教训：模板族消费链对"未过门的转录产物"没有闸口，机械面 PASS（含自回读）即可流入用户耳朵。

## 生效面

- catalog.yaml：`reference-sanshilipu-melody` 已标 `superseded_by`，新条目 `reference-sanshilipu-melody-v2`（status=generated_symbolic_checked，verification 指向 `coord/runs/SEED-MIDI-FIX-1/verification_v2.json`，10/10 对拍 PASS）。
- `coord/runs/SRC-TIMBRE-V3-PRESET-1/preset_capture_device.py` MELODY_NOTES 已换 v2 22 音序列（与 v2 MIDI 逐音一致交叉核对通过）。
- 后续任何转录/生成素材入教学域按本门执行；373/384 既有固化 state 不受影响；音区（八度点）与最终音色仍按 464 目标 4/5 走用户听核。
