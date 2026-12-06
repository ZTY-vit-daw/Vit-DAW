# 491 MATERIAL-PICKUP-GO-1：材料带出弱起拍数（MIDI 标记 + Go 解析 + 响应；零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——同 485 的授权（用户 2026-11-24 晚窗：按小节切换拍号的功能要做；「可以发卡」）。背景：课上三条谱例（《东方之珠》《早晨的问候》《海港之夜》）的读数标了弱起，而网页端现在完全拿不到弱起信息，谱面卡的小节线会偏半拍。《怀念战友》首小节以休止开头，但读数把休止计入拍数、未标弱起，不在此列。本卡是弱起这条链的材料与 Go 侧那一半，网页端是 492 SCORE-PICKUP-WEB-1。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1 小时 / 依赖 488（已合入）
- 目标：
  1. **约定（主管定）**：材料 MIDI 在 tick 0 写一个 marker meta 事件（类型 0x06），文本恰为 `VIT_PICKUP_BEATS=<n>`；`n` 是弱起小节的拍数（四分音符为 1 拍，可有小数，按最短精确写法，例如 `0.5`）。没有弱起的材料不写这个事件。
  2. **生成器**：`coord/lesson-designs/music-creation-unit2/tools/build_from_readings.py` 在读数首小节 `pickup: true` 时写该 marker，拍数取该小节的 `beats`；重新生成 488 的 14 个 `_v2` 文件（只有带弱起的条目字节会变）。输出仍须确定。
  3. **验证器**：`tools/verify_from_readings.py` 增加对拍——带弱起的条目 marker 存在且数值等于读数；不带弱起的条目没有 marker。
  4. **Go 解析**：`agent/internal/tutorsim/midi.go` 解析该 marker → `MidiDocument.PickupBeats float64`（没有 marker 为 0）；marker 文本不符合上面的格式、数值不是有限非负数、或出现在 tick 0 以外 → 返回错误（fail-closed），错误信息写明位置与原文。
  5. **响应**：`GET /agent/tutor/material_score`（`agent/internal/chat/tutor_sim.go`）增 `pickup_beats`（JSON number；解析成功时必有，无弱起为 0）。其余字段不变。
  6. **测试（新增，不改既有测试）**：Go——有 marker（`0.5`）→ 0.5；没有 → 0；文本格式错、负数、非 tick 0 各一例 → 错误；`handleTutorMaterialScore` 响应含 `pickup_beats` 且数值正确。Python——验证器的新增对拍通过。
- 文件域：`agent/internal/tutorsim/midi.go`（含测试）、`agent/internal/chat/tutor_sim.go`（含测试）、`coord/lesson-designs/music-creation-unit2/tools/build_from_readings.py`、`tools/verify_from_readings.py`、`coord/lesson-designs/music-creation-unit2/assets/midi/` 下 488 生成的 14 个 `_v2.mid`。读数文件与 `coord/runs/LESSON-READINGS-1/` 只读；catalog 不动；网页端不动（归 492）；`agent/internal/chat/goalrunner_chat.go` 不动（490 在改）。工件写 `coord/runs/MATERIAL-PICKUP-GO-1/`。
- 并行与资源：零栈、零 LLM 调用；独立 worktree；与 490、492、493 并行，文件域不相交。lint 工具 `tools/lint_lesson_catalog_midi.py` 运行时会刷新它硬编码路径下的 `coord/runs/LESSON-MATERIAL-FIX-1/lint_482_r3.json`，属已知副作用，照实随卡提交即可。
- 验收标准（主管复跑）：
  1. 在仓库根：`python -I coord/lesson-designs/music-creation-unit2/tools/build_from_readings.py` → exit 0；连跑两次后 `git status --short` 不出现新变化
  2. `python -I coord/lesson-designs/music-creation-unit2/tools/verify_from_readings.py` → exit 0，14 条全部 PASS
  3. `python -I coord/lesson-designs/music-creation-unit2/tools/lint_lesson_catalog_midi.py` → exit 0
  4. 在 `agent/` 下：`go build ./...`、`go vet ./internal/tutorsim ./internal/chat`、`go test ./internal/tutorsim -count=1`、`go test ./internal/chat -count=1` → 全部 exit 0（`chat` 包较慢，整包跑一次）
  5. 回执不超过 12 行：diff 文件清单、四条命令与退出码、哪几条材料的文件字节变了（应为读数里标了弱起的 3 条：《东方之珠》《早晨的问候》《海港之夜》；若读数里另有弱起条目则一并列入并说明）、新增测试名单、「零栈；真实栈上的响应未验」
- 停止条件：读数里弱起条目的首小节拍数与「第二小节起点」对不上 → 停下报告是哪一条；需要改读数文件 → 停；需要改网页端或 catalog → 停；既有测试必须改动才能通过 → 停下报告。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `pickupgo491` / 分支 `pc491-pickupgo` / worktree `D:/Vit_DAW_wt_pc491`（基线 = 本卡的领取提交）
- 回执：（执行侧 `pickupgo491`）commit `da87dcc7`。改动：`agent/internal/tutorsim/midi.go`（解析 marker，`MidiDocument.PickupBeats`）、`agent/internal/chat/tutor_sim.go`（响应增 `pickup_beats`）、`tools/build_from_readings.py` 与 `tools/verify_from_readings.py`、新增测试 `midi_pickup_test.go` 与 `tutor_sim_pickup_test.go`、3 个 `_v2.mid` 字节变化（《东方之珠》《早晨的问候》《海港之夜》各多 22–24 字节）、`build_manifest.json` 与 `verification.json` 记账。build 两次、verify（14/14，每条 12 项）、lint、go build、go vet、go test（tutorsim、chat 整包 124.7 秒）均 exit 0。新增测试 8 个，未改既有用例。零栈。
- 验收：**PASS，合入 main `b11bf005`**（2026-11-24 晚窗）。主管复核：自写脚本读 19 个 `_v2` 文件的原始字节——恰 3 个带 tick 0 的 `FF 06` marker（`VIT_PICKUP_BEATS=1`、`=0.5`、`=1`），其余没有；读 Go 侧 diff（前缀匹配、非 tick 0、非法数值、多 marker 值不一致均 fail-closed，无关 marker 忽略）；复跑 build 两次、verify、lint、go build、go vet、go test（tutorsim、chat 整包 124 秒）均 exit 0，复跑后工作树无变化。worktree 已在合入后移除（链接检查 0 处、状态干净）。真实栈上的响应未验。派发经过：21:07 首次建工作树时 D 盘写满未建成，21:33 清理后重建再派。
