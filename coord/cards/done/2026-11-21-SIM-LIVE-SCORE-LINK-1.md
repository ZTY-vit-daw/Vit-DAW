# SIM-LIVE-SCORE-LINK-1：谱面卡 live 数据链接线

- 池序 443；P1；PC；发卡=lead（2026-11-21 凌晨，441 真栈腿收口时确认接缝未接）；验收负责人=lead。
- **领取（2026-11-21）**：owner=livescore443 / 分支 pc443-livescore / worktree D:/Vit_DAW_wt_pc443livescore；基线 main 4d785180（398 已合入 56ea1732）；领取时主树已有其他会话未提交改动（CURRENT-STATE.md、VitApp settings、coord/runs UI-* 工件），与本卡文件域不相交，不触碰。
- **执行完成（2026-11-21，livescore443）**：实现 commit 0c3ebd73（分支 pc443-livescore，11 文件 +718/-27）→ 合入 main；四门 exit 0——go build / `go test ./internal/chat ./internal/tutorsim -count=1`（含 438 全链回归+TestTutorMaterialScoreEndpoint）/ vitest **846/846**（main 基线 837+本卡 9，含 441 面）/ npm run build。回读通道=**新只读端点** `GET /agent/tutor/material_score?conversation_id=&title=`（/agent/invoke 工具族与既有面无 clip notes 读回，故走卡面授权的新端点；服务端复用 438 tutorsim.ParseMidi 读材料文件，零内核命令；守门 405/400/404 会话/404 材料/409 未装载/422 not_midi_clip/material_unavailable）；接线=App.tsx 模块级 `createTutorScoreLoader(createProjectLiveService())` 注入 ProjectSurface 唯一 mount 点（receipt 扩展 conversationID，surface 内部导师会话寻址）；notes→ScoreModel 走 midiScore.ts 新导出 `scoreModelFromNotes`（441 装置解析尾段抽出共用，同语义排序/单音守门/validateModel）。三态接线单测：成功（conversationID 回执断言+SVG）/失败（抛错+null）/非 midi_clip（loader 不被调用）。
- 边界登记：live 链拍号默认 4/4（tutorsim.ParseMidi 不解析拍号 meta 0x58；装置侧 midiScore.ts 注入链保留完整拍号）；网格外材料 fail-honest 无谱面（与 kernel.reload/441 同约束）。
- 证据：coord/runs/SIM-LIVE-SCORE-LINK-1/（PROGRESS.md+gates.md 四门原始输出）。零栈完成；**真栈手测（装载→查看谱面→42 音 4/4 渲染）留 lead 窗**，PASS 后 441/443 同链收口。
- 背景：441 谱面卡零栈+渲染面 PASS，但 live 链 `tutorScoreLoader` 接缝设计上由调用方接线、本卡未接——真栈实测：装载成功而谱面入口不渲染（fail-honest 正确，但产品要的是能看到谱）。

## 目标

1. **回读通道**：给 webui 提供已装载材料的音符序列回读——优先走 agent HTTP 既有面（如 /agent/invoke 工具族有 clip notes 读回命令则直接用；无则在 tutor 域加只读端点 `GET /agent/tutor/material_score?conversation_id=&title=`，服务端复用 438 的 tutorsim.ParseMidi 读材料文件返回音符序列——不新增内核命令）。
2. **接线**：App.tsx 的 project surface 容器给 ProjectSurface 传 `tutorScoreLoader`（调回读通道→midiScore.ts 同构数据或直接返回 Go 侧解析结果→ScoreModel）。
3. 441 既有测试不回归；新增 live 接线单测（loader 失败/非 midi_clip/成功三态）。

## 约束与验收

- 文件域：`agent/internal/chat/tutor_sim.go`(+test 只读端点如需)、`agent/webui/src/project/`、`agent/webui/src/App.tsx`（surface 容器一处）；不改内核/冻结件。
- 零栈：go test 定向+vitest+build 全绿；真栈手测（装载→查看谱面→42 音 4/4 渲染）=lead 窗口，PASS 后 441/443 同链收口。
- 与夜班在跑卡域互斥：331=Go vst3、398=webui-scoreworkbench、442=scripts——本卡 chat/tutor 域+project/App 容器；**注意 398 动 scoreworkbench 选择面，本卡读 scoreworkbench 只读**；若 398 尚未合入则基于其合入后 main 领取。
