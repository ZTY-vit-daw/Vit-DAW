# SCORE-DRAFT-CONTRACT-1：392-D0 未落轨MIDI草稿契约

- 池序400；P1；PC；发卡/验收Codex主管`/root`；用户已批准草稿目标，本卡只读设计，生产实现0文件，不阻塞397/398/399。
- 前提修正：现有媒体池=已落轨生成音频，artifact仅登记路径，未证工程包内未落轨clip库。不得声称现成格式可直接复用。
- 目标：比对标准.mid+现有artifact记录与专属小manifest方案；明确稳定assetID、作用域、项目包内相对路径、拍号/显式容器长度、空/全休止、save/reopen/save-as/fork/export/移目录语义、旧工程缺省与未知schema策略。给后续≤5生产文件的存储/接口/UI/转正子卡建议。
- 不实施、不改schema/门/模型prompt；有产品取舍交主管/用户，不自行改“不默认落位”。
- 产出报告=coord/runs/SCORE-DRAFT-CONTRACT-1/CONTRACT.md，真实代码锚点+持久化往返验收矩阵；主管裁定后才发实施卡。
- 领取/回执/验收待回填。

## 领取（2026-11-21，draftct400）

- owner=`draftct400`（免费车道 GLM-5.3 Flash，主仓直接执行——零生产代码只读卡，无 worktree/分支）；领取基线 main `c3f0e8e4c3d5ea0b74a4a5115c4c7ce37265a220`，`git status --short` 43 文件既有他卡改动（未触碰，diff 归属核对本卡仅 coord 三文件）。
- 392 裁定档 §二、397/432 done 卡、score-binding-recon 已读；recon 全部锚点在 c3f0e8e4 重 grep 验证，发现并修正一处 recon 未覆盖面：现行生命周期=V2 projectstore（普通 save 不建 legacy 包，save_as=ForkAgentStore 整树复制+rebindTree），详见 CONTRACT.md §1.3。

## 回执（2026-11-21，执行完成候验收）

- 产出：[CONTRACT.md](../../runs/SCORE-DRAFT-CONTRACT-1/CONTRACT.md)（零生产代码；本卡 commit 仅含本卡 coord 文件+ROSTER 行）。
- 方案推荐：**C=标准 .mid 载荷+专属小 manifest（index.json），存 V2 agent store `.vit_agent/<uuid>/score_drafts/`**；B（artifact 复用）降为可选披露腿，A（纯 .mid）不可独担。
- 契约要素 9 项全定义（assetID/作用域/相对路径/拍号显式容器长度/空休止/save-reopen-save_as-fork-export-移目录/旧工程缺省/未知 schema fail-closed/artifact 关系）；往返验收矩阵 R1-R16；子卡建议 5 张（存储/接口/UI/生命周期/转正，依赖序 5.1→5.2→5.3/5.5→5.4）；产品取舍点 9 项（T1-T9）交主管，含 T9 维持「不默认落位」。
- 边界：未实施、未改 schema/门/模型 prompt、零真实栈占用；转正末端 `import_midi_to_track` 的 :1880 拒空与 :1883 max(lastNoteEnd,4) 改写是转正子卡的硬约束前提。验收待主管裁定。
