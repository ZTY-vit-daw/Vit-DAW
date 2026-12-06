# 2026-12-05 下午修复轮 gate：手测四缺陷 + 鼓音色全部验收

- 时间：2026-12-05 13:3x；main `b1f84e94e`（未 push）；栈空闲。
- 被测/交付入口（dev）：VitShell + agent `5D6371B50F6A49A77EFF0EDF646127A7AF731A6D9AA83402ADDACF62812CE6E7`（12:59 构建，含 B/C）+ webui dist 13:28（含 A/D）+ 内核 `15EC81AA40C692FF6079F564185ED719C86D415426919B245C28314E1B54D9BA`（未变）。
- 结论：**五卡全部验收合入；零栈门禁全绿；真栈窗 1 通过；用户复测 R2 待跑；安装包尚未重出。**

## 1）交付表

| 卡 | 用户手测项 | 合入 commit | 验收要点 |
|---|---|---|---|
| [FIX-PRACTICE-UISTATE-1](../cards/done/2026-12-05-FIX-PRACTICE-UISTATE-1.md) | 实践一「轨道目录不可得」卡死 | `b1f84e94e`（执行 `63141fd3a`） | 根因=入口壳单次 ui/state 快照缺课内后建「答题一」（非 5xx、非轨名不匹配）；练习步内三态门：loading + 0.5/1/2/3s×5 重取 / ready / failed+候选轨名+重试按钮；新 e2e L1/L2/L3 |
| [FIX-TEACH-IMAGE-DESIGN-1](../cards/done/2026-12-05-FIX-TEACH-IMAGE-DESIGN-1.md) | 设计源绑定教材页图 404 | `ced43f417` | `lessonimg.Resolve` design 分支（figures→materials[kind=image].file，design 目录根、路径守卫、扩展名闭集）；document 旧行为不变 |
| [FIX-AUDITION-EXCLUSIVE-1](../cards/done/2026-12-05-FIX-AUDITION-EXCLUSIVE-1.md) | 第二试听与第一 clip 叠加 | `5ee5a82d3` | 全局单一活动试听：课程 ref/legacy 材料任意 key 新起播先停其它（stop+clear loop），轨级 `set_mute` 互斥/恢复；零内核改动 |
| [Q-RHYTHM-DRUM-TIMBRE-1](../cards/done/2026-12-05-Q-RHYTHM-DRUM-TIMBRE-1.md) | 节奏例改用原声鼓（用户 02:5x 裁定） | `8a8bbcb1d` | `rhythm-*` → GeneralUser GS bank **128 / preset 16**（Power）；非节奏仍 0/2；808/909 仍只登记 |
| [SCORE-TUPLET-1](../cards/done/2026-12-05-SCORE-TUPLET-1.md) | s3《东方之珠》`grid_misaligned` | `a9f1f0208`（spike `2a0b9a84d`） | 只读材料谱面 1/12 网格 + VexFlow `Tuplet(3:2)`；s3 四组（4/8/10/12 拍）整组同小节；跨 Stave 组 fail-closed；编辑器/判分/Go/内核/YAML 零改动 |

- 旧 s3 卡 [FIX-SCORE-GRID-DONGFANG-1](../cards/blocked/2026-12-05-FIX-SCORE-GRID-DONGFANG-1.md) 转 blocked：取证证明 v1/v2 均含 12 个 1/3 拍音符，「换 v2」前提不成立；用户 12:47 选 B（做三连音支持）→ 新卡承接。

## 2）lead 零栈门禁（合并后 main `b1f84e94e`）

- Go：`go build ./...` **0**、`go test ./... -count=1` **0**。
- WebUI：`VITEST_MAX_FORKS=4 npm run test` **147 文件 / 1604 tests exit 0**（含 A 7 例 + D 21 例）；`npm run build` **0**。
- e2e：`npm run test:e2e`（`E2E_MOCK_PORT=18783`）**场景 10 / PASS 10 / FAIL 0**（含新 `ui-state-practice` 三腿）。
- 稳定性/静态：试听互斥 8 个 `TestAuditionExclusive*` **×10** + `internal/auditionnode` **×10** 全过（exit 0）；`go vet ./internal/chat ./internal/auditionnode ./internal/lessonrun ./internal/lessonimg ./internal/lessonbank` **0**。`-race` 不可用（`CGO_ENABLED=0`、gcc missing）——课程/材料状态 map 各由独立 mutex 保护、无嵌套锁；跨请求“停其它+起播”无全局事务锁，UI 串行调用（边界登记）。
- 日志：`coord/runs/2026-12-05-lead-gate/`；D 的 spike/门禁证据 `coord/runs/SCORE-TUPLET-1/`。

## 3）真栈窗 1（lead 亲跑；已释放，三文件哈希亲证）

- 609-A 默认 design **21 步 ALL GREEN**（A0b/A1/A5/S7/A3/S19/A2 18/18/A6；driver/wrapper 0；run `run_20261205_125938`）。
- 620/612 试听腿 **5/5 PASS**（`pitch-large-leap-v2` / `contour-smooth-v2` / `contour-wave-v2` / `pitch-repeat-v2` = 0/2；`rhythm-even` = **128/16**；RTLEVEL 10/16/30/38/47 行非静音；零 wav 面；run `run_20261205_130042`）。
- 教材图端点 **agent-only 真二进制探针 PASS**（design 绑定 200/png/155,155 B + PNG magic、`../` 400、未登记 404、document 200 同字节；该端点零内核）。
- 节奏鼓试听渲染（kernel-only，613 装置）：`rhythm-even` / `rhythm-long-short` 均 **bank 128 / program 16**（readback `bank_text=128`/`program_text=16`）、NON-SILENT（peak −9.4 dBFS；rms −37.74/−35.7；12.0s）；wav `D:/Vit_DAW_handtest/LEAD-RHYTHM-20261205/probe/wav/*.wav`，试听页 `D:/Vit_DAW_handtest/LEAD-RHYTHM-20261205/listen.html`；拆栈哈希亲证。
- 产品入口刷新检查（agent-only 7879）：`/app/` 200；served `sprite-CRv59zgg.js` 含 A 的 `missing_track` / `正在获取轨道目录` / `重新获取轨道目录` 与 D 的 `tuplet_incomplete` / `gridPerBeat`；agent `5D6371B5…`（Go 自 `8a8bbcb1d` 起零变化）+ dist 13:28。证据 `coord/runs/2026-12-05-lead-gate/product-refresh-probe.txt`（服务面）+ `product-dist-string-check.txt`（dist 文件字符串）。
- **试听互斥跨路径真栈状态核对（product stack）**：legacy 材料（plan `material-audio-midi` node `n-audio`，track 1007）与课程 `rhythm-even`（track 1016）双向——**legacy→course**：course playing 时 kernel `get_project_state` 1007 **mute=true**、1016 **mute=false**，legacy `is_playing=false`；**course→legacy**：legacy playing 时 1016 **mute=true**、1007 **mute=false**，course `status=stopped`。证据 `coord/runs/2026-12-05-lead-gate/exclusivity-crosspath.txt`。**RTLEVEL 未测**（产品栈 kernel 未设 `VIT309_RTLEVEL=1`）；kernel 权威静音态 + transport stop + session 状态证明音频路径，用户耳听 R2 终验。注：`ui/state` 投影的 mute 字段有滞后（首次采样两轨均 true），kernel `get_project_state` 为准；投影滞后非音频缺陷。
- **CDP 真栈浏览器核对（practice 1）**：VitShell + CDP 9333 打开 620 工程（实际推进到 s14，同族 `practice1_form`），**6/6 PASS**——目录门无死路、无 `data-lesson-catalog-error`、点「新建片段」后 `[data-score-root]` + `data-score-kernel=connected`、console.error 0；证据 `D:/Vit_DAW_handtest/LEAD-CDP-20261205/cdp/`（report.json + 3 截图）。s3 谱面无法用 `enter_step mode=review` 让面板切步（只读不持久化）→ **s3 留用户整课复测**；s3 的 webui 渲染由 D 单测/e2e + dist 字符串覆盖。
- 首跑 `run_20261205_130023` 的 `-StopAfter s14` 是用法错误（真 id `s14_form_flat_line`），栈正常拆除、哈希复原，不计产品轮次；换 id 重跑通过。
- 拆栈：进程 0、5555/5556/7878 释放；recents `AE18472E…` / Settings `99715276…` / default_project `C0008BD9…` 还原哈希亲证。

## 4）用户复测 R2

- 清单：[USER-HANDTEST-20261205-R2.md](D:/Vit_DAW_handtest/USER-HANDTEST-20261205-R2.md)。
- 覆盖：教材图、连续试听不叠加、s3 三连音谱面/高亮、实践一三态门、节奏鼓耳听、实践二/三/成曲/收局回归。
- 通过后重出安装包（含 S5/S6 + 613-D + 本轮修复；**619 click 不在包**）。

## 5）边界与后置（如实登记）

1. **试听互斥**：跨课程↔legacy 的**真栈状态核对已双向通过**（§3；kernel 权威 mute + transport stop + session 状态；RTLEVEL 未测，用户耳听 R2 终验）。节拍器仍按 `step.click_enabled` 响，本轮未静音 click；`ui/state` 投影的 mute 字段有滞后（首次采样两轨均 true，kernel 为准），属投影面登记，非音频缺陷。
2. **s3 弱起行未单列**：`material_score` 不回传 `pickup_beats`（Go 无字段），谱卡小节线 0/4/8…；**不报错、三连音组不跨小节**。已建 [SCORE-PICKUP-RECEIPT-1](../cards/todo/2026-12-05-SCORE-PICKUP-RECEIPT-1.md)（P2，候用户复测后决定）。
3. 12 网格渲染不铺 GhostNote，`tickRows` 为公式锚点（只读材料路径）；跨拍/非整组/跨 Stave tuplet fail-closed（不取整、不错位）。
4. 教材图探针为 agent-only（端点零内核），未起内核；design 绑定的 `design_sha256` 不参与图端点校验。
5. 实践一修复是练习步内自愈重取（5 次/约 6.5s）；入口壳单次取数（`App.tsx`）域外未改。
6. **619**（内核打拍子换 Wood Block）仍为独立内核 C++ 卡，不在本轮、不在包。
7. 后置：622 legacy document 骨架退场、616 等价题实验、591 P0-2、612 异地复装（候出包）、SCORE-PICKUP-RECEIPT-1。

## 6）栈与状态

- 栈：空闲（5555/5556/7878/8787/9333 free；无 VitApp/VitAgent/VitShell/Godot 进程）。
- 工作树：仅 `VitApp/Workspace/Settings/Settings.xml`、`VitApp/Workspace/default_project.xml` 两份运行态改动（不提交）。
- main 未 push（候「开发完成」/出包）。

## 7）出包预检（DryRun，2026-12-05 13:5x；未写盘）

- `scripts/assemble_exhibition_bundle.ps1 -SingleInstaller -DryRun -PackageVersion 1.1 -RuntimeSourceRoot D:/Vit_DAW` **exit 0**，无缺件/告警；payload **1.32 GB / 2238 件 + 12 生成件**；app 根 `VitDAW-Edu-App-1.1-20261205-e4b56bf79`；日志 `coord/runs/2026-12-05-lead-gate/package-dryrun.log`。
- 随包核对：VitShell + WebView2、Godot 4.6.1（GUI+console）、VitApp `15EC81AA…` 30.9MB、VitAgent `5D6371B5…` 41.5MB、VspHub、webui dist 2.1MB/9；课例文档/素材/题库/试听 wav 50.4MB/131；三卷读数；Juicy SF 13.1MB + GeneralUser GS 30.8MB + 许可（Juicy 15 件依赖 + GeneralUser 2 件）；无「一键安装并启动.cmd」。
- 示例工程默认仍取冻结 fixture `手测·小星星乐局.vit`（13.6KB/2）；**最终包应由 lead 用产品内新建的 design 绑定干净工程经 `-ExampleProject` 重新组装**（用户复测通过后）。
- 最终出包（用户通过后）：去掉 `-DryRun` 加 `-MakeInstaller`（ISCC 560s 级）+ `verify_bundle.ps1` PASS + 真实 UAC 安装/启动腿；版本提议 **1.1**（候用户确认；619 click 不在包）。

## 8）出包示例 design 绑定（PKG-EXAMPLE-DESIGN-1，2026-12-05 14:1x）

- 产品端点 `/agent/lesson/document/create` 建干净示例 `example-design-lesson.vit`（VIT1 二进制 2,198 B，uuid `vitproj_b179…`，`source_kind=design`，`design_sha256=435255ae…`，21 步 / s0 未开始）。
- 611 打包脚本：VIT1 侧车目录名取 uuid（XML 回退）；design 绑定 `document_path` 写**包根相对** `coord/.../design.v2.yaml` + 包内 `design_sha256`；document/旧绑定同样相对 + 重算 `document_sha256`；BOM/Parser 0。
- 门禁：`-Mode Project` 组装 exit 0（137 件/50.4MB）→ `verify_bundle.ps1` **PASS**；包根 cwd agent 探针 `bound=True hash_match=True source_kind=design` + 图片 `200/png/155,155 B`；`-SingleInstaller -DryRun` exit 0（1.32GB/**2239** 件）。证据 `coord/runs/PKG-EXAMPLE-DESIGN-1/`。
- 最终出包用该示例（`-ExampleProject`/`-ExampleSidecar` 指向 `coord/runs/PKG-EXAMPLE-DESIGN-1/example-project/`）；**安装后 Start 腿**待最终 UAC 验收（相对路径依赖 `Start-VitDAW.ps1 -WorkingDirectory <app root>`；失败回退默认 fixture）。
