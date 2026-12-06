# LESSON-DOC-LOAD-1（P1）：乐局文档加载与绑定链

- 发卡：lead 主管决策流 / 2026-11-26 晚（依据 `decisions/2026-11-26-lesson-as-level-document.md`）
- 派发确认：用户 2026-11-26「你按照你顺手的来修就好」+ 决策流自主子代理授权（2026-11-17）
- 领取基线：`c9c38c5441faf4c639b6f0be9e55e4af1c269d34`（main）
- worktree / 分支：`D:/Vit_DAW_wt_lessondoc1` / `pc-lessondoc-1`
- 文件域（只准动这些）：
  - 新增 `agent/internal/lessondoc/**`（文档模型/加载/校验/绑定）
  - `agent/internal/chat/server.go`（**仅**新增 `/agent/lesson/document/*` 端点与装配行）
  - `agent/webui/src/project/ProjectSurface.tsx`（lesson 面板 gate +「加载乐局文档」入口）
  - `agent/webui/src/launcher/*`（启动台「新建乐局」入口，需选文件时走既有 choose_file 通道）
  - `agent/webui/src/lib/api.ts`（只加 document 三端点封装）
  - 对应 `*_test.go` / `*.test.tsx`
  - **禁动**：`agent/internal/lessonrun/**`、`agent/webui/src/lesson/**`、`VitApp/**`、内容 YAML（另一条线在改）
- 依赖输入：`coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml`（`vit.lesson_document.v0`，21 步）

## 目标

1. **文档模型与校验**：解析 `vit.lesson_document.v0`，校验 schema_version / id / 21 步且 step_id 唯一 / kind 闭集 / 题目引用可解析（复用 lessonbank 三验）/ materials/bank 引用文件存在；错误 fail-closed 并逐项披露。
2. **绑定**：工程内 `.vit_agent/<uuid>/lesson/binding.json` = `{lesson_id, document_sha256, schema_version, source, bound_at}`；提供读/写（原子写）。
3. **端点**（agent HTTP，Go）：
   - `GET /agent/lesson/document/status?project_path&project_uuid` → `{bound, lesson_id, hash_match, document_sha256, schema_version}`（未绑定=bound=false，不报错）。
   - `POST /agent/lesson/document/load` `{project_path, project_uuid, document_path}` → 校验→绑定→返回摘要（steps 数、teach 块数）。
   - `POST /agent/lesson/document/create` `{document_path, project_path?, project_name?}` → 建工程（可复用既有 new/save 命令面）→ 绑定 → 返回工程路径+uuid。
   - 三端点必须 fail-honest（错误码+message），不改 lesson 引擎行为。
4. **面板 gate**：`ProjectSurface` 里 `LessonPanel` 只在 document status `bound && hash_match` 时挂载；未绑定显示「这不是乐局工程」+「加载乐局文档…」按钮（调 load 端点；文件选择走宿主 choose_file，桥不可用=诚实降级文案）。
5. **启动台新建乐局**：入口按钮（可最小样式），选择 YAML → 调 create → 进工程（沿用既有进工程链）。

## 验收（本卡自验，不占用真栈）

- `cd agent && go build ./...`、`go test ./internal/lessondoc ./internal/chat -count=1` 全绿。
- `cd agent/webui && npx vitest run src/lesson src/project`（或相关）全绿 + `npx tsc --noEmit` + `npm run build` exit 0。
- 单测至少覆盖：文档校验正例/三负例（缺 step、kind 非法、题号不可解析）；绑定读写往返；status 未绑定/已绑定/hash 不匹配三态；gate 未绑定时不挂 LessonPanel。
- **真栈由 lead 另跑**（本卡不启动内核/agent/Godot，不碰 `coord/resources/PC-RUNTIME-STACK.md`）。

## 停止条件

- 若需改 `lessonrun` 或内容 YAML 才能继续 → 停，回执写明具体依赖与最小改动建议（不越域）。
- 同一断言连续两轮同型失败 → 停（AGENTS §8）。

## 回执格式（≤15 行 + 工件路径）

基线/分支/领取提交、实现文件清单、三门命令与退出码、关键断言列表、未做/边界、风险。

## 回执（执行侧自验；决策验收未做）

- 回执：LESSON-DOC-LOAD-1 执行子代理 lessondoc1；领取基线 2d2b85c4 / 分支 pc-lessondoc-1 / worktree D:/Vit_DAW_wt_lessondoc1。
- 实现（Go）：新增 `agent/internal/lessondoc/{errors,document,validate,binding,service}.go`（schema 解析/21 步+kind 闭集+题目经 lessonbank 三验/materials 存在性；binding.json 原子写；status/load/create 用例 + ProjectCreator 缝）。
- 实现（Go 端点）：`agent/internal/chat/server.go` 新增 GET `/agent/lesson/document/status`、POST `.../load`、POST `.../create` + mux 装配 + `lessonDocKernelCreator`（内核 new_project→save_as_project 缝）；lessonrun/lessonrun 端点零改动。
- 实现（webui）：`lib/api.ts` 三端点封装（4xx/5xx 错误体透传）；`ProjectSurface.tsx` 新增 `LessonDocumentGate`（仅 bound && hash_match 挂 LessonPanel；未绑定/文档变化/读取失败显示真实原因 +「加载乐局文档…」，桥不可用诚实降级）；`launcher/ConvergedLauncher.tsx` 抽屉「新建乐局」（choose_file→create→既有 open directive 进工程）。
- 自验 1：`cd agent && go build ./...` → exit 0。
- 自验 2：`cd agent && go test ./internal/lessondoc ./internal/chat -count=1` → exit 0（lessondoc ok 0.9s / chat ok 133s）。
- 自验 3：`cd agent/webui && npx tsc --noEmit` → exit 0；`npx vitest run src/lesson src/project` → 20 文件 252 用例全过 exit 0；`npm run build` → exit 0。
- 断言：文档校验正例（21 步/21 teach 块/35 teach points/22 题引用）+ 三负例（缺 step、kind 非法、题号不可解析→11 条 problems）+ schema 版本门 + 题库三验拦截 + materials 缺失点名。
- 断言：绑定往返/坏绑定诚实报错/status 三态（未绑定 bound=false 不报错；已绑定 hash_match=true；改文档→hash_match=false + document_hash_mismatch）/load 校验失败零写入/create 校验先于建工程缝。
- 断言：端点 status 未绑定 200、load 后 bound+hash_match、hash 不匹配 problem、422 invalid_document+problems、create 内核命令序+409 project_exists+503 seam_not_configured、405 方法门。
- 断言：gate 未绑定/hash 不匹配/status 失败均**不挂** `[data-lesson-panel]`，显示「这不是乐局工程」+「加载乐局文档…」；桥不可用=诚实文案且不调 load；choose_file 回执带 file_path 才调 load、失败码原样披露、load 成功才挂面板。
- 真实文档亲证：`VIT_LESSON_DOC_REPO_CHECK=coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml go test ./internal/lessondoc -run TestValidateRepoLessonDocument` → PASS（id=music-creation-unit2 / steps=21 / teach_blocks=21 / teach_points=35 / question_refs=22 / bank_questions=32）。
- 未做/边界：① `agent/webui/e2e/lessonMockScript.mjs` 需补一行 `GET /agent/lesson/document/status → {ok:true,bound:true,hash_match:true,...}`，否则 lesson-journey e2e 会卡在面板未挂载（e2e 目录不在本卡文件域，未改）；② 宿主 choose_file 回执是否真带 `file_path` 未真栈验证（桥不可用=诚实降级）；③ create 未预置四轨/拍号（A-5 预置属 lessonrun 域）；④ status 绑定记录为 hash_match 复算增加 additive `document_path/document_id`（卡面字段表之外，必需）。
- 风险：create 依赖内核 `new_project`（会清空当前编辑），生产应在启动台态调用（入口已在启动台，但端点本身不拦工程内调用）；默认落点 `~/.vit/projects`（env `VIT_LESSON_PROJECTS_DIR` 覆盖）且目标已存在=409 不覆盖。本卡未启动内核/agent/Godot/真栈。
- 验收：**PASS**（簿记追认，lead 2026-11-28 补记）——实现 `8d355ba17`、回执 `ce6f4d3a3`、合入 `6a96e7a9d`；真栈证据 532 P1 gate（11-26 22:20）；[裁定](../../rulings/2026-11-26-LESSON-DOC-LOAD-1-pass.md)。

