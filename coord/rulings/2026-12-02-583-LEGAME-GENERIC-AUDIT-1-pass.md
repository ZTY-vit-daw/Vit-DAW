# 583 LEGAME-GENERIC-AUDIT-1 验收裁定

- 日期：2026-12-02
- 卡：[583](../cards/done/2026-12-01-583-LEGAME-GENERIC-AUDIT-1.md)
- 执行：`legameaudit583`（只读、零栈、主检出，未改产品/未 commit）
- 报告：[REPORT.md](../runs/583-LEGAME-GENERIC-AUDIT-1/REPORT.md)（301 行）+ `FILE-CLASSIFICATION.csv`
- 验收：**PASS**

## 一、抽查锚点（lead 亲核）

| 锚点 | 核对结果 |
|---|---|
| `lessonrun/course.go:200` `DefaultCourse()` | 属实：21 步骨架仍在 Go 代码里 |
| `lessonrun/types.go:56-65` 8 kind 闭集 | 属实 |
| `legamedesign/compile_tables.go:146-161` CAP-BRIDGE | 属实：闭包只有笔记/`set_tempo` 等，`play-reference`/`compare-versions` 为空 |
| `lessonbank/payload.go:229-237` wav manifest env/仓库缺省 | 属实 |
| `VitApp/Source/Service/MaterialAuditionService.cpp:47-95` | 属实：`audition.play_material` 走 Audition Preview Plane，不经工程轨/插件链 |
| `lessonrender/renderer.go:271-352` add→import→instantiate→set_param→start_render | 属实：去 `start_render` 即试听/返听链的现成序列 |
| `chat/edu_jam_chat.go:1699/1725` 自递归 | **属实：`eduJamSessionCard` 末行 `return s.eduJamSessionCard(session)`；缓存未命中会无限递归**，属通用线 P0 缺陷 |
| CSV 行数/行数合计 | 272 行 / 112,293，与报告一致 |

## 二、结论

- **两线并存**：lesson 线在飞（21 步/8 kind/四判定器/答题轨 + **wav 试听捷径**）；通用线设计源编译/装配/卡运行时齐，但仅 chat 文本入口、无 UI/HTTP、不建工程、不预置工作区/MIDI/乐器/FX。
- **566-A/B、601 只是组件级通用化**（answer.grid/durations、材料标签），不等于架构汇合；`DefaultCourse()`、四种本课专用 kind、专用判定器、21 步 schema 全未动。
- **通用线最大缺口**：①设计源/卡无 instruments/fx_chains/audition；②CAP-BRIDGE 未登记 `instantiate_plugin/set_plugin_param/play` 等现有内核命令；③运行时无预置执行器（不建轨/不载 MIDI/不实例化插件/不 transport）；④乐器 preset/FX 链不进包；⑤无 UI。
- **C1 主线**：wav 试听链路是绕过 `materials.kind=midi`/`workspace.tracks.initial_material`/CAP-BRIDGE/DAW 轨监听的捷径；目标 = DAW MIDI 轨 + 乐器 + 可切换 FX 链 + transport；`instantiate_plugin/set_plugin_param/play/transport_set_loop` 等命令已存在，`renderer.go` 序列可复用，去掉 `start_render` 即试听/返听链。
- **格式**：扩展 `vit.legame_design.v0`，不另起格式；补 `instruments[]` / `fx_chains[]` / track 引用 / 节点 `audition` / `persona` / `asks`；必需段只保留引擎必须读懂的最小骨架，`flow` 0..N、白页优先；`legame.*` 先行、旧名别名一轮、删旧名。
- **迁移顺序**：S1 格式修订+校验器 → S2 C1-M0 编译先行 → S3 C1-M1 运行时 MIDI 轨/乐器/play → S4 淘汰 wav 试听 + FX 切换/A-B/返听（高风险）→ S5 unit2 写成设计源 → S6 DefaultCourse/8 kind/四专用语义退场 → S7 素材/包统一 → S8 格式入口 → S9 删旧名。C1 先于汇合，避免把 wav 假设焊进新架构。

## 三、处置

- 583 收口 PASS；报告/CSV 入卷。
- **架构重排进入主线**：先 S1 格式修订草案 + 校验器，再 S2/S3；584 的试听 MIDI 勘察报告并入 S2/S3 的节点 schema。
- **P0 缺陷登记**：`edu_jam_chat.go:1699/1725` 自递归必须在 S2/S3 接线前修掉（加测试；若需独立小卡，随 S1 一起派）。
- **未查清/已排除**按报告 §9 接受：任意插件链序增删、wav 是否留作导出、通用线真栈今日状态、`design.v1.yaml` 实际编译诊断、12/4 包构建清单、仓库外 Godot/宿主桥入口。
- 不以本报告替代实现验证；S1..S9 每步独立门禁 + 真栈耳听。

## 四、残余风险

- 插件扫描/实例化延迟与真栈稳定性；Surge 工厂 preset 的包内许可/体积/路径；任意 FX 链序增删未核；设计源材料债（22 项仅 2 份 MIDI）；写操作需进 CAP-BRIDGE/确认策略；旧 wav e2e/装置断言需改目标而非弱化。
- 报告是静态读码 + 既有工件引证，未跑构建/测试/真栈；实现步必须补运行证据。
