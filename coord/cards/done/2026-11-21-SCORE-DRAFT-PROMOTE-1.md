# SCORE-DRAFT-PROMOTE-1：草稿转正（400 实施子卡 5.5）

- 池序 452；P2；PC；发卡=lead（2026-11-21 晨会）；派发确认=T3=复制/T4=允许空草稿转正/T9=显式转正；验收负责人=lead（真栈腿候栈窗）。
- **依赖：450 合入后可领（与 451 并行，文件域不相交）**。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道子代理 draftpromote452）
- 领取时 main HEAD：`c8795b79182633c25cf575a467bc975b1b77a82f`（coord(461/462/463) 盖章+464 派发；契约 §5.5 行号按该 HEAD 复核：insert_midi_clip 内核空容器面 MidiService.cpp:1949、import :1880 拒空/:1883 max 推导、450 score_draft_bridge.go 四命令、451 pending-452 置灰位 ScoreWorkbenchPanel.tsx:916，均与卡面假设一致，不触发停止条件）
- owner：免费车道执行子代理（GLM-5.3 flash 产线 draftpromote452）／PC（Windows Git Bash）
- 分支：`pc452-draftpromote`；worktree：`D:/Vit_DAW_wt_pc452`（新建，`git worktree add -b pc452-draftpromote main`，干净检出 status=0 行）
- 领取时 main 工作树 diff（与本卡无关、不重叠，不整理不覆盖）：主树 CURRENT-STATE.md/VitApp Workspace 运行态/多张 coord run 工件属他卡未提交改动，与本卡文件域（MidiService.cpp/score_draft_promote.go 新文件/harness.go+catalog.go+reply.go+execution_memory.go 增量/webui scoreworkbench 增量）零交集
- 本轮范围：`VitApp/Source/Service/MidiService.cpp`（handleInsertMidiClip 可选 source_file_kind 入参）、`agent/internal/harness/score_draft_promote.go`+`score_draft_promote_test.go`（新文件）、`agent/internal/harness/harness.go` invokeLocal 一 case、`agent/internal/tools/catalog.go` spec+argHint、`agent/internal/presenter/reply.go` 回执文案、`agent/internal/agentloop/execution_memory.go` bindCreatedClip 组、`agent/webui/src/scoreworkbench/`（draft.ts/ScoreWorkbenchPanel.tsx/两测试/render-smoke.mjs 增量）
- 执行进度日志：`coord/runs/SCORE-DRAFT-PROMOTE-1/PROGRESS.md`

## 目标（依 CONTRACT §5.5）

- `VitApp/Source/Service/MidiService.cpp` 增量：import_midi_to_track 支持显式长度入参/绕过 max 推导（或按勘察走 insert_midi_clip 空容器路径，T4 裁定允许）。
- `agent/internal/harness/harness.go` 转正装配+webui/对话指令接线：对话指令「放到旋律轨开头」→选轨→转正（复制语义，草稿保留）→目标轨回读核对。
- RiskConfirm 保持；R13/R14 验收行；转正后目标轨 clip 内容与草稿一致才报成功。
- 验收：零栈门（ctest 涉改+go build/test+vitest）exit 0；真栈腿（转正→回读）候栈窗由 lead 排队；§12 纪律；回执≤15 行。
- 停止条件：内核命令面与契约假设冲突（如 import 路径不可扩）→停卡上交锚点。

## 回执（执行完成待验收，2026-11-21）

- 执行：draftpromote452（worktree D:/Vit_DAW_wt_pc452，分支 pc452-draftpromote，基于领取时 main c8795b79）。
- 内核腿（勘察后最小面）：import_midi_to_track 路径不动（其 :1880 拒空/:1883 max 推导正是契约禁走面）；转正走 `insert_midi_clip` 空容器路径（T4 裁定允许）——handleInsertMidiClip 增可选 `source_file_kind` 入参（非空→setProperty `vit_source_file_kind`，镜像 import :1911 先例；缺省不传=行为逐字节不变，旧调用面/持久化零变化）。ctest 涉改=空集（无任何 ctest 目标编译 MidiService.cpp，Tests 全 std-only/AudioPlane 专项）；C++ 门=VitApp 目标 Release 编译 exit 0；属性级行为断言（回执读回 vit_source_file_kind）留真栈腿。
- harness 转正装配：新 `score_draft_promote.go`——`promote_score_draft`（agent-local，invokeLocal 分发）：显式入参守门（asset_id+目标轨必填，无 focus 补轨=RequiredTargetIDs 留空，T9）→前置拒（R12 promotion_blocked / 空占位 container≤0 / SMF 解码计数≠manifest / 多段 tempo 写前拒）→单次 list_tracks 解析目标轨（id 精确→名称精确→忽略大小写，歧义/未知名诚实拒）→`insert_midi_clip{start_beats,length_beats=container,source_file_kind:"midi"}`→音符草稿加 `add_midi_notes`(beats,带 velocity)→回读核对（get_midi_clip_notes 音符几何 pitch/start/length/velocity 精确比对+get_midi_clip_data length_seconds×恒定 tempo 换拍=container，tempo=get_project_state music_context 同 edu/工作台源）→一致才 promoted=true，回执含 draft_still_present（T3 复制语义证明）；内核步失败=fail-honest（promoted:false+failed_step+已建 clip_id 披露，不假成功）。
- 对话/webui 接线：catalog spec+argHint（「放到旋律轨开头」指引在案）；presenter 回执文案；agentloop bindCreatedClip 组（转正 clip 进执行记忆）；webui draft.ts bridge.promote（RiskConfirm confirmed:true 单次）+面板每行「转正…」显式入口（wired-452，missing/promotion_blocked 行禁用）+确认对话框（目标轨必填、起拍缺省 0=轨首）+回执披露（draft_still_present=false 异常如实显形）；451 的 pending-452 置灰位激活移除。诚实边界：无 clip_name 入参（内核 insert 面无命名参数、无 rename 命令——不做静默 no-op，目标 clip 保持内核默认无命名）。
- 验收命令+退出码（worktree 实测）：`go build ./...` exit 0；`go test ./internal/harness ./internal/tools ./internal/agentloop ./internal/scoredrafts -count=1` exit 0（presenter 无测试文件）；`npm run test` exit 0（82 文件 996 用例 PASS）；`npm run build` exit 0；`node src/scoreworkbench/render-smoke.mjs 452_promote_render_final <工件目录>` exit 0（33 断言 PASS）；`cmake -S VitApp -B VitApp/build -G "Visual Studio 18 2026" -DVIT_TRACKTION_ENGINE_DIR=D:/Vit_DAW/tracktion_engine` exit 0；`cmake --build VitApp/build --target VitApp --config Release` exit 0（MidiService.obj 含增量，VitApp.exe 产出）。
- 测试卫生：全部运行时状态 t.TempDir()（projectstore.Activate 隔离+t.Cleanup Deactivate）；内核面 fakeKernelClient 脚本化（本卡零真实栈占用）；未触 sealed/holdout/源码树运行态。测试 9 组：注册面（RiskConfirm+无 RequiredTargetIDs=无 focus 补轨）/显式入参/R13 有音符回执+内核命令面断言（source_file_kind=midi、length_beats=container verbatim、velocity 随行）/R14 休止（零 add 命令）/R12 blocked+空占位拒/计数漂移拒/多段 tempo 写前拒/回读音符漂移+长度漂移 fail-honest+partial 披露/选轨解析（id/名称/忽略大小写/歧义/未知名）/内核步失败披露/未知 asset。
- 证据：`coord/runs/SCORE-DRAFT-PROMOTE-1/`（PROGRESS.md 全日志+render-smoke 两轮工件 452_promote_render、452_promote_render_final）；真栈腿（转正→回读→属性断言）候 lead 栈窗，覆盖 R1/R2/R13。

## 证据索引

- 契约 §5.5+R13/R14；裁定档 T3/T4/T9。worktree：新建，分支 `pc452-draftpromote`。
