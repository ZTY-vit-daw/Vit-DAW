# BOOT-DRAFT-PRISTINE-EXEMPT-1：新建链首开空白草稿治理卡豁免（363 边界③）

- 池序 448；P2；PC；发卡=lead（2026-11-21 晨会）；派发确认=用户裁定「授权小改」（[裁定档](../../rulings/2026-11-21-score-draft-tradeoffs-T1T9.md) §363③）；验收负责人=lead（真栈腿并入 363 手测窗）。

## 背景

SHELL-4 遗留边界③：新建链首开必弹页内治理三键卡（boot 草稿=当前工程），对空白 boot 草稿弹「保存当前工程？」语义冗余。勘察结论（363 S1）：豁免触发点在仓外宿主 `D:/Godot/project/vit-daw-frontend/VitShell/launcher_bridge.cpp` RunChain（~617-624）——`need_confirm = !current_path.empty() || !state_error.empty()`；仓库内 React 侧跳过无效（决定权在宿主）。

## 目标

1. **agent 侧披露 pristine 判据字段**：GET /agent/state 的 current_project 增 pristine_draft（bool）。判据源必须内核可证据：boot 草稿身份+零轨道/零 clip/零用户内容（edit-state 面）；**fail-closed：判据不可得/存疑=false**（照旧弹卡）。锚点勘察从 agent 内 current_project 状态投影入手（363 名实链同域，grep current_project）。
2. **宿主 need_confirm 窄化**：launcher_bridge.cpp RunChain——current_path 非空且 pristine_draft=true 时不弹页内治理卡；其余路径（有内容草稿/state_error）行为不变。
3. 零栈验证：agent 单测覆盖 pristine 两态+fail-closed 态；go build/test 绿。宿主侧按其真实构建面验证（勘察后如实记录验证方式；无法本地构建则静态核对+登记，真栈腿验证）。
4. 真栈腿（lead，不在本执行轮）：随 363 手测窗验证新建链首开不弹卡+有内容草稿仍弹。

## 约束与验收

- 文件域：agent 侧状态投影相关文件（勘察定，尽量窄）+其测试；仓外 `D:/Godot/project/vit-daw-frontend/VitShell/launcher_bridge.cpp`（独立 git 仓：单独提交、消息含 448、**禁止 push**）。
- 红线：不为过卡对 /agent/state 说谎（pristine=false 必须如实）；LAUNCHER-CHAT-BE-1 同源对账契约不破坏（新增字段=additive）。
- 停止条件：pristine 判据在内核/agent 面不可证据化（无可靠零内容信号）→ 停卡上交锚点，不猜判据。
- 验收：`cd agent && go build ./...` + 定向 `go test`（涉改包）exit 0；worktree+§12 纪律；回执≤15 行。

## 证据索引

- PD 条目：`coord/PENDING-DECISIONS.md` 2026-11-21 节（勘察细节在卷）。
- 363 勘察：`coord/runs/KERNEL-NEWPROJ-NAME-1/PROGRESS.md` S1 段。
- worktree：续 kname363 产线 `D:/Vit_DAW_wt_pc363kname`，新分支 `pc448-pristine`（自当前 main HEAD）。

## 领取（2026-11-21）

- 领取时间：2026-11-21 晚窗（PC，free 车道子代理 pristine448，续 kname363 产线）
- 领取读基线时点 main HEAD：`bde395ceb697eb2dd2c40119a747b55709f74b01`（"coord(445): E2E 骨架 PASS 盖章"）；分支 `pc448-pristine` 自该点建立（实现期间 main 并行推进至 c22f792b（351/363 真栈收口），与卡文件域零重叠后合并）
- owner：免费车道执行子代理（GLM-5.3-Flash 产线 pristine448）／PC（Windows Git Bash）
- worktree：`D:/Vit_DAW_wt_pc363kname`（续用；363 线已合并，worktree 仅余 untracked 构建目录 VitApp/build-tests 不触碰）
- 领取时 main 工作树状态（与本卡无关、不重叠）：`git status --short` 88 条；tracked diff --stat 48 files, +4597/-4626——均为领取前既有改动，不整理不覆盖
- 本轮范围：腿1 agent 侧 pristine_draft 判据披露（零栈）+腿2 仓外宿主 need_confirm 窄化（静态+构建验证）；真栈腿留 lead 并入 363 手测窗。文件域 `agent/internal/harness`+`agent/internal/chat`（server.go+测试）+ 仓外 `VitShell/launcher_bridge.cpp/.h` + 本卡 coord 文件
- 宿主仓领取基线：D:/Godot/project/vit-daw-frontend HEAD 8c3801f4（main），仅触碰 launcher_bridge.cpp/.h 两文件
- 执行进度日志：`coord/runs/BOOT-DRAFT-PRISTINE-EXEMPT-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：pristine448（worktree D:/Vit_DAW_wt_pc363kname，分支 pc448-pristine）；真栈腿（新建链首开不弹卡+有内容草稿仍弹）未动，留 lead 363 手测窗。
- 提交：agent 分支 f1f9aa42（5 文件 +563/-3：harness/pristine_draft.go 新增 + chat/server.go 接线 + 两新测试文件 + launcher_flow_test.go 解码形状适配）→ merge 19a61449 合入本地 main（与并行推进零冲突，合入后 main 上复跑门仍绿）；宿主仓单独 commit 0f72887（launcher_bridge.cpp/.h 2 文件 +64/-5，未 push）。
- 验收命令+退出码：`cd agent && go build ./...` exit 0；`go test ./internal/chat ./internal/harness -count=1` 两包 ok exit 0（合入后 main 复跑同绿）；宿主 `cmake --build VitShell/build --config Release` exit 0 + 宿主 ctest 3/3 PASS exit 0。原始输出：`coord/runs/BOOT-DRAFT-PRISTINE-EXEMPT-1/agent_gates.log`+`host_gates.log`。
- 判据实现（kernel-evidenced+fail-closed，harness.CurrentProjectPristineDraft）：六门全过才 true——①engine_snapshot 在；②kernel project_path==""（保存绑定前恒空=未保存草稿身份）；③tracks 数组在且 shadow.CompactUserTrackRows=零用户轨；④每行 system-like（零 clips/非 audio/非 folder——封 name 启发式漏判：改名 "Marker" 的用户轨/空 folder 均拦）；⑤music_context 结构缺省（tempo/timesig setting_count==1、style_note==""、key_signature==null、无 key_signature_raw，键缺席=fail-closed）；⑥project_name 缺席或空。任一不可得/存疑=false（照旧弹卡）；只读不物化 draft。**不为过卡说谎：所有可证据内容类一律 false**。
- 登记边界（如实，非猜判据）：tempo/timesig 基点 VALUE 编辑、marker/chord/arranger 轨内容、master 推子值、audio_settings payload——内核 get_project_state 面不披露、agent 面不可判，pristine_draft=true 仅承诺披露面（代码注释+本回执双登记）；如不可接受→后续卡扩内核披露（不在本卡文件域）。
- 宿主改动（0f72887）：AgentStateCurrentProjectPath 增 pristine_draft out-param（缺席=旧 agent→false）；RunChain need_confirm 窄化为 `(!current_path.empty() && !current_pristine) || !state_error.empty()`（state_error/flag 缺席/已存或有内容草稿均照旧弹，337 保守规则不变）；governance.none 日志诚实拆分 pristine skip vs no current project；JsonBoolValue 沿宿主单键手写解析纪律。同源对账：path/uuid 两面语义未动，新键=additive。
- 测试卫生：全部 t.TempDir/内嵌 seed，未触碰 sealed/holdout、源码树运行态与真实栈；既有测试修复仅为 additive 解码适配（missing 语义=指针 nil 精确保留，断言未放宽）。
- 遗留/风险：①真栈腿未做——lead 手测窗验证前不构成端到端宣称；②登记边界内的用户内容（bpm 值改/marker/master 推子）在零轨草稿上不可判，豁免窗口内若存在此类编辑将被跳卡保护遗漏（低概率+低损失，已登记候裁）；③boot 默认 XML 含默认轨（或已被烟测污染含 stem 轨）时 pristine=false 照旧弹卡=保守正确；④go vet 既有 2 处历史告警（shm_windows/semantic_treatment_strategy，非本卡域）；⑤PENDING-DECISIONS 2026-11-21 节与 ROSTER.md 未由本卡更新（该两文件有并行未提交改动，留决策侧收口）。
- 证据：`coord/runs/BOOT-DRAFT-PRISTINE-EXEMPT-1/`（PROGRESS.md 全日志+agent_gates.log+host_gates.log）。
