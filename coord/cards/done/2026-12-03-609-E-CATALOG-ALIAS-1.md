# 609-E CATALOG-ALIAS-1：catalog 同文件别名准入规则（legamedesign.loadMaterialCatalog）

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**已确认**。授权依据同 609/609-A/609-B/609-C（2026-11-17 自主子代理执行裁定）。零栈。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 小 / 无前置。**阻塞 609-C 的 Compile 门**，先于 609-C 合入。
- 目标：让材料目录 `assets/catalog.yaml` 允许**多个 id 指向同一个文件**（别名），同时保住 T-13 材料准入的 fail-closed 不变式。

## 背景（609-C 停止条件触发的域外缺陷）

- `coord/lesson-designs/music-creation-unit2/assets/catalog.yaml:621` 与 `:646` 把同一 MIDI `assets/midi/sanshilipu-first8_rhythm-only_GM37_80bpm.mid` 登记了两次：
  - `reference-sanshilipu-rhythm`：历史条目，`design.v1.yaml` 的 music_region 定位条目；
  - `sanshilipu-first-two-phrases-rhythm`：589 新增，id 即课程运行时 `reference_key`（`lessonrun` 的 `play_ref` 用）。
  - 这是 589 的有意别名（catalog 注释写明「指向同一 MIDI」），两个消费者都是现役，**删任何一条都会断一条现役链路**。
- `agent/internal/legamedesign/compile_tables.go` 的 `loadMaterialCatalog` 对归一化后的 `file` 做唯一性检查，重复即 `catalog 文件路径重复登记` fail-closed。这是 main 上的潜伏缺陷：凡带别名的课例包，`Compile` 一律失败。
- 编译域对 catalog 的**唯一**用法是 `planMaterialAdmission` → `catalog.byFile(norm)` → 看 `item.Status` 是否 ∈ `AdmissibleCatalogStatuses`；`item.ID` 不进判定（`compile_tables.go:341-382`）。所以「同文件多条」只有在**准入字段不一致**时才有歧义。

## 口径（lead 定）

1. **按文件判准入，不按登记条数**：同文件多条登记允许存在，条件是各条的准入字段 `status` 与 `sound_check` **完全一致**；不一致 = 报错 fail-closed，错误文案含「准入字段不一致」并列出冲突的 id。
2. `byFile` 语义不变（取首条命中）；因为准入字段已被 1 保证一致，取哪条对判定无差别。
3. `schema_version`、路径归一化、空 `file` 跳过、文件缺失返回 `(nil, nil)` 等既有行为**一律不动**。
4. 不改 unit2 的 `catalog.yaml`（别名保留），不复制 MIDI（避免两份可漂移的文件），不动 `design.v1.yaml`。
5. 不扩 `catalogItem` 的读取面（仍只有 `id/file/status/sound_check` 四个字段进编译域）。

## 文件域

- 改：`agent/internal/legamedesign/compile_tables.go`（**仅 `loadMaterialCatalog` 函数体**及其上方注释）。
- 新增：`agent/internal/legamedesign/catalog_alias_test.go`；`coord/runs/609-E-CATALOG-ALIAS-1/`（门禁日志）。
- 仅填两节：本卡「领取」「回执」。
- **不改**：上述以外的任何文件（含 `planMaterialAdmission`、`byFile`、unit1/unit2 任何课例数据）。越域 = 停下上报。

## 做法

1. 在 `D:/Vit_DAW_wt_legamefmt609b` 从 main 当前提交 `58fe9fa0c` 新开分支 `pc-609e-catalog-alias`（不要在 `pc-609c-unit2-design-source` 上改）。领取时记 `git rev-parse HEAD` / `git status --short` / `git diff --stat`。
2. 改 `loadMaterialCatalog`：`seen` 改为记录首条 `catalogItem`；命中同文件时比较 `Status` 与 `SoundCheck`，不一致返回错误；一致则放行并把本条 `File` 归一化。
3. 写 `catalog_alias_test.go`（表驱动，catalog YAML 写 `t.TempDir()`，不写源码树）：
   - 同文件两条、准入字段一致 → 无错，两条 `ID` 都保留，`byFile` 命中且 `Status` 正确；
   - 同文件两条、`status` 不同 → 报错且文案含「准入字段不一致」与两个 id；
   - 同文件两条、`sound_check` 不同 → 同上报错；
   - 不同文件各一条 → 行为与改前一致；
   - 一条 `file` 为空、另一条有文件 → 空条跳过、不误判重复。
4. 门禁：`go build ./...`；`go vet ./internal/legamedesign/...`；`go test ./internal/legamedesign -count=1`；全量 `go test ./...`。日志落 run 目录。
5. 一个提交，消息含卡 id；回执 ≤15 行写进卡并回报 lead。

## 验收标准

- 新测试全绿且未 skip；`TestUnit1DesignV2*` 等既有 legamedesign 测试不变。
- `go build ./...` 0；`go vet ./internal/legamedesign/...` 0；全量 `go test ./...` 0 fail。
- lead 复核 diff 只落在 `loadMaterialCatalog`；main 复跑全量后合入。
- 合入后 609-C：把 main 合进 `pc-609c-unit2-design-source`，`compile-zero-errors` 子项应转绿，其余不动。

## 停止条件

- 需要动 `planMaterialAdmission` / `byFile` / `catalogItem` 字段才能成立。
- 发现除 unit2 之外还有课例包依赖「重复即报错」的旧行为。
- 任何既有测试因本改动变红且不是本卡口径所致。

## 领取

（执行侧填）

- 领取实测（legamefmt609b，2026-12-03）：worktree `D:/Vit_DAW_wt_legamefmt609b` 自 main `58fe9fa0c` 新开分支 `pc-609e-catalog-alias`；`git rev-parse HEAD` = `58fe9fa0c9de94801c9209762473bad089e91229e`；`git status --short` = 空（干净）；`git diff --stat` = 空。注：卡文件在 lead 主检出的 todo/ 下尚未提交进 main 树，本 worktree 按同路径落卡副本并填两节。

## 回执

（≤15 行摘要；完整证据见 `coord/runs/609-E-CATALOG-ALIAS-1/`）

- 分支 `pc-609e-catalog-alias`（609-C 三提交原样保留在 `pc-609c-unit2-design-source`，未动）；单提交，hash 见交付报告。
- 改动仅 `compile_tables.go` 的 `loadMaterialCatalog` 函数体+上方注释（git diff --stat：1 文件 +12/−4）：`seen` 改记首条 `catalogItem`，同文件命中时对拍 `Status`/`SoundCheck`，不一致 = fail-closed（文案含「准入字段不一致」+两条冲突 id 与两组字段值）；一致放行并照旧归一化 `File`。`byFile`/`planMaterialAdmission`/`catalogItem`/schema 校验/空 file 跳过/缺文件 (nil,nil) 全部未动。
- 新测试 `catalog_alias_test.go`：五种情形（一致别名放行且两条 ID 保留+byFile 命中正确 / status 不一致报错 / sound_check 不一致报错 / 不同文件行为同改前 / 空 file 跳过不误判）+ 缺文件仍 (nil,nil) 钉住；YAML 夹具全部写 `t.TempDir()`。
- 门禁（日志 gates/01–04）：`go build ./...`=0；`go vet ./internal/legamedesign/...`=0；`go test ./internal/legamedesign -count=1`=0（0 SKIP）；全量 `go test ./...`=0（0 FAIL）。
- 未 skip 证据：gates/03 中 `--- PASS: TestLoadMaterialCatalogAlias` 及五个子测试逐行 PASS，`grep -c SKIP` = 0。
- 停止条件未触发：无需动 planMaterialAdmission/byFile/catalogItem；未发现依赖旧行为的课例包；既有测试全绿。

## 验收

（lead 填）

2026-12-03 晚：**PASS，合入 main `6134efb17`**（合并提交；执行提交 `cc18257fb`）。diff 亲审 = 仅 `loadMaterialCatalog` 函数体与注释（+12/−4）：`seen` 记首条，命中同文件对拍 `Status`/`SoundCheck`，一致放行、不一致 fail-closed 且文案含冲突 id；`byFile` / `planMaterialAdmission` / `catalogItem` / schema / 空 file / 缺文件行为未动。lead 在 worktree 复跑：`go build ./...` 0、`go vet` 0、包测试 0（`TestLoadMaterialCatalogAlias` 五子测试 + `TestLoadMaterialCatalogMissingStillNil` 全 PASS）；main 全量 `go test ./...` 115 ok / 0 fail（`gates/05-lead-main-go-test-all.log`）。合并冲突仅卡文件（main 空回执版 vs 执行侧已填版），取执行侧版。后续：609-C 把 main 合进分支收 Compile 门。
