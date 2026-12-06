# 2026-12-05 FIX-RHYTHM-CONTENT-1：s1 click / s3 v2 / 节奏段按原页 P21 重排

- 发卡：lead（用户 2026-12-05 14:36 确认：s1 从 S1 给 click；s13/s14 保留；节奏按原页重排）
- owner：执行子代理 `content-audit`（内容/读数/设计/文档/题库文件域；主检出；不 commit，lead 验收后提交）
- 验收负责人：lead
- 基线：main `21e2ffb80`（诊断后；审计表 `coord/runs/HANDTEST-3-AUDIT/rhythm-mapping.md` 先行）

## 目标

1. **s1 click**：`design.v2.yaml` s1 `click_enabled: true`；`lesson-document.v0.yaml` s1 同步；618 设计测试期望改 s1=true（`TestUnit2DesignV3Resync`）；`DefaultCourse()` s1=true 由 Go 线改（FIX-AUDITION-ANSWER-1），不再有「s1 无 click」。
2. **s3 错音**：为 v2 MIDI 生成 `pitch-large-leap-v2` 读数（含 1/3 拍三连音，D Tuplet 已支持）；s3 show / document score / 题库主问题+高亮统一切 v2；v1 保留历史件。谱面第一小节高八度 6 必须与 v2 音频一致。
3. **节奏段按原页 P21 重排（s4-s7）**：
   - 以原页四个节奏例（均分/前长后短/前短后长/切分，各 4 小节）为准，重排每步的 show / auditions / 题库 materials+bars / highlight / document score+audition；
   - 讲稿谱面与题目试听/谱卡使用**同一小节窗**（s4 当前 show 第2小节 vs 题目第3小节必须统一；具体目标以审计表原页映射为准）；
   - s4 补 auditions；s5 `show[1]` 死数据按目标处理（去掉或按多谱卡口径，桥当前只取 show[0]）；s6/s7 切 v2（需补 `rhythm-short-long-v2` / `rhythm-syncopation-v2` 读数）；v1 目录补 `demo_tempo_bpm: 80`（若保留 v1 引用）；
   - s3/s8 的 v1/v2 同源问题同批修（s8 `contour-free` show→v2；v2 读数可生成则同批，否则登记边界）；
   - s13/s14 讲解试听保留，不改。
4. **内容守卫**：新增/扩展测试：每个 design step 的 show/auditions ref 在读数卷有对应、catalog 有 tempo、v1/v2 一致、bars 可渲染；题库主问题 materials/bars 与题面第N小节一致；design 与 document 同源；防止再漂移。

## 文件域

- `coord/lesson-designs/music-creation-unit2/design.v2.yaml`
- `coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml`
- `coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml`
- `coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml`、`unit2-main.readings.yaml`
- `coord/lesson-designs/music-creation-unit2/assets/catalog.yaml`（仅 tempo/版本一致性所需字段）
- `agent/internal/legamedesign/design_v2_unit2_test.go`（618 期望；若路径不同按实际）
- 不改：Go 运行时（`lessonrun`/`chat`，Go 线）、webui（UI 线）、v1 历史读数删除（保留）

## 验收

- 审计表（原页→步/题/读数/小节/tempo）落 `coord/runs/HANDTEST-3-AUDIT/rhythm-mapping.md`，修复后更新为「目标 vs 实际」。
- `TestUnit2DesignV3Resync` / `TestUnit2MainReadings` / 读数/设计相关 `go test` 0；`go build` 0。
- 内容守卫测试 0（新增）；s3 谱面第一小节高音 6 与 v2 音频一致（读数级断言）。
- 真栈（lead 跑）：609-A 21 步（S7 门应落 s1）、620 5 refs、s4/s5/s7 讲稿谱卡与题目试听窗口一致、节奏四题逐条耳听/录屏；612 三条弱起不回归。
- 回执 ≤20 行：改动文件、映射表路径、测试/退出码、真栈步骤、遗留边界。

## 边界

- 不改产品 Go/UI 逻辑；不改原页图片资产；v1 读数保留；619 不并入。
- 若原页某小节在读数/MIDI 间本身有歧义，先在回执标「原页依据不足」并停在取证，不猜。

## 执行回执（2026-12-05 14:5x，content-audit；≤20 行）

- 审计表：`coord/runs/HANDTEST-3-AUDIT/rhythm-mapping.md`（§0 三处诊断更正；§7 目标 vs 实际）。
- 已改内容：design.v2.yaml（s1 true；s4 show [3,3]+2 auditions；s5 去 show[1]；s6/s7/s8 show v2）；lesson-document.v0.yaml（s1 click；s4 score [3,3]+2 auditions；s6/s7/s8 score v2）；bank.yaml（s4 equiv/score、s6 含 click、s7、s8 全切 v2）；catalog.yaml（v1 rhythm-long-short/short-long/syncopation 补 tempo 80）；unit2-core-materials.readings.yaml（新增 rhythm-short-long-v2 / rhythm-syncopation-v2 / contour-free-v2）。
- 测试/夹具同步：legamedesign fixture s1 true；618 auditions 22/21 + Teach.Score；新增 `design_v2_content_guard_test.go`（s3 例外注释）；lessonbank/testdata 补 v2 读数；lessonbank_test s7 highlight 负例切 v2；legameassembly/bridge_contract_test s4 [3,3]。非 Go 运行时/webui。
- 门禁：`go test ./internal/legamedesign ./internal/lessonbank ./internal/legameassembly` 0；`go test ./...` 0（log `coord/runs/HANDTEST-3-AUDIT/go-test-full.log`）；`go build ./...` 0。
- **s3 未改/阻断**：v2 MIDI beat 2.5 pitch 59（低八度 6）；v2 照 483 读数（24/24，shift 1/2），未按页重校；v2 读数若照抄仍 59；show/doc/bank 仍 v1。需先重制 v2 MIDI + 修正读数（bar1 onset2 degree6 octave0=71），并复算 s3 click/score_click 大跳计数（v1/v2 首音 55/67 也影响邻接）。超出本卡文件域，停在取证。
- s1 `DefaultCourse()` s1=true 属 Go 线（FIX-AUDITION-ANSWER-1）；本卡只同步 design/doc/fixture；609-A S7 门应落 s1（lead 真栈）。
- 未 commit；s13/s14 auditions 与 v1 读数保留未动；s3 未猜。

## s3 追加（lead 2026-12-05 15:0x，用户高音 6=71；扩展文件域）

- 审计 §0.1/§3：v1/v2 MIDI bar1 onset2 都 **59（B3）**；v2 只修首音 55→67；目标 degree6/octave0=**71（B4）**；「照抄 v2 读数」仍 59，必须**重制 v2 MIDI**。
- 文件域扩展：`assets/midi/pitch-large-leap*v2*`、`assets/wav/...`（若 play_ref 需要）、`catalog.yaml` 的 v2 文件/哈希、`unit2-main`/`unit2-core` readings、design/document/bank、legamedesign/lessonbank/legameassembly 测试、seed manifest（如需）。
- 步骤：修正源读数（bar1 onset2=degree6/octave0；首音 67 保持）→ 用 483/488 管线重建 v2 MIDI → 新增 `pitch-large-leap-v2` 读数（1/3 三连音）→ s3 show/document/bank/highlight 切 v2 → 复算 s3-click/score-click 大跳计数与答案 → 移除 guard s3 例外 → 618/lessonbank/bridge 测试 → 真栈 s3 谱面/试听高音 6。
- 验收：v2 MIDI beat2.5=71；v2 读数 71；s3 谱卡高音 6；bank 答案/高亮复算且与音频一致；`go test` 三包 0；真栈（lead）s3 听/看；609-A s3 步不回归（答案若变，装置期望由 lead 更新）。
- 边界：v1 读数/MIDI 保留历史；若重制工具/源读数无法确定 71，停在取证；不改 s3 原页图片。

## s3 完成回执（2026-12-05 15:0x，content-audit）

- 源读数：483 pitch-large-leap bar1 onset2 degree6 octave0=71（首音 67 保持）；483/488 builder 过滤重制；v2 MIDI beat2.5=71（24 音/4 组 1/3 三连音）；verifier PASS（`coord/runs/HANDTEST-3-AUDIT/pitchfix/verification.json`）。
- `pitch-large-leap-v2` 读数入 core + lessonbank/testdata；design/document/bank/highlight 切 v2；catalog v2 verification/provenance 更新。
- s3-click 复算 7（原 9；59→71 消除 2 处大跳），登记/注释/测试更新；s3-main A 不变；高亮门通过。
- guard s3 例外移除并纳入；618/lessonbank/bridge 测试同步；三包 0。
- 未 commit；v1 历史件 59 保留；原页图未改。
