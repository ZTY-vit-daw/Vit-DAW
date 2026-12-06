# INSTRUMENT-ADAPTER-MANIFEST-1：音源适配器清单设计与 Surge 首条目固化

- 池序 467；P1；PC；发卡=lead（2026-11-21 深夜，用户架构裁定「不能每次调用重新研究，要有音源版 VPS 功能文档」）；派发确认=free 车道授权；验收负责人=lead。

## 目标

1. **适配器清单 schema**（仿 VSP 契约模式）：`agent/internal/instruments/adapters/<plugin>.manifest.json`——字段：identity（identifier+版本哈希）、surface 映射（流名→param_id+控制类型+单位域）、preset 通道（格式/装载器类型：transcribe|program-param|ui-capture|blocked）、乐器族标签（GM/正典族：piano/violin/brass/bell/ep…）、音域与性格标注、健康面（已知渲染活性）。
2. **Surge 首条目固化**：把 459/465 产物（aliases.json 290+CT-TABLE 64 族+渲染活性）编译成 `surge-xt.manifest.json`，`preset.load`（461）消费它装载预设——**运行时不再内联研究逻辑，全部查表**。
3. **装载器接口**：srcpreset 的 plan/write 走 manifest 驱动（现有代码参数化改造，逻辑不变）。
4. 文档：`docs/`（现行索引登记）适配器契约说明——新增一个插件=写一份 manifest（一次性）。

## 约束与验收

- 文件域：`agent/internal/instruments/adapters/`（新）+srcpreset 消费改造+测试+`coord/runs/INSTRUMENT-ADAPTER-MANIFEST-1/`。
- 验收：go build+test exit 0；manifest 驱动下 Surge 预设装载零栈干跑等价（对拍现有 plan 输出）；§12；回执≤15 行。worktree：新建 `pc467-adapter`。


## 用户设计裁定并入（2026-11-21 深夜，本节为权威范围扩展）

用户架构裁定+lead 补充=采纳为完整机制设计：

1. **常驻提示规则**（轻量，非工作流）：控制效果器前先查 adapters/<identifier+版本哈希>——
   - 有记录：直接按清单控制（参数级/preset.load）
   - 无记录+参数级任务：裸读参数面操控（本月 plugin-control 实验证实的模型能力），**顺手追加学习笔记进记录**
   - 无记录+预设级任务：走建卡流程（一次性）
2. **三件套载体**：提示规则（prompt 面）+适配器存储（manifest 文件，机器本地——插件安装/版本因机而异）+工具面（461 preset.* 已接线）。
3. **写入纪律常量**：typed 写+回读验证不随查表豁免；首次探索的已验证写入配方沉淀为记录内容。
4. **版本失效**：manifest 键=identifier+版本哈希；不匹配→表面差分复核（便宜）不重建。
5. **有界披露协同**：manifest=披露摘要层（能力路由轮不再全目录检索——11-08 缺口的解法之一）。
6. **Token 经济**：首次贵（全表面+探索）/后续 KB 级；用户用得越多越省=设计目标而非副产品。

7. **分享就绪（用户裁定 2026-11-21 深夜二则）**：manifest 格式设计即满足跨用户分享——
   - 纯接口描述红线：清单**不得含厂商预设内容**（.fxp/.ffp 本体=版权物），只含名字映射/单位表/写入配方等接口事实；
   - schema 校验+出处字段（author/source/签名位）随 schema 首版落位；
   - 载入即校验：版本哈希+表面差分=兼容门，坏清单靠回读纪律大声失败不静默；
   - 仓库/分发入口=产品期另卡，本卡只保证格式 share-ready。

## 领取（2026-11-21）

- 执行=adapter467（free 车道）；worktree=D:/Vit_DAW_wt_pc467（分支 pc467-adapter，基于领取时 main fb6865212b0d90bd282d20db9895679afe8b4555）。
- 领取时 main 工作树 diff（与本卡无关、不重叠，不整理不覆盖）：CURRENT-STATE.md/VitApp settings/coord runs 其他目录运行工件，与文件域（instruments/adapters 新包+srcpreset+harness preset_wire+docs+本卡+coord/runs/INSTRUMENT-ADAPTER-MANIFEST-1）零交集。
- 原料核验：aliases.json 290（pc459 worktree，目标全在 459 surface 776 行内）；controltypes.go 编译表 66 条（注释"63 families"过时）；CT-TABLE.md 64 族=粗粒度族名；461 fake 测试流名不在 aliases 表内。

## 回执（执行完成待验收，2026-11-21）

- 执行：adapter467（worktree pc467-adapter，基线 fb686521）。验收命令+退出码（worktree 实测）：`cd agent && go build ./...` exit 0；`go test ./internal/srcpreset ./internal/instruments/... ./internal/harness -count=1` exit 0（含新增 adapters 包全绿）。
- ①schema：`agent/internal/instruments/adapters/`（manifest.go 类型+载入即校验：DisallowUnknownFields+全 schema+version_hash=sha256(identifier␀vendor␀plugin_version) 自检；table.go CTDomain/Normalize/Denormalize+CompileControlTypes fail-closed；registry.go go:embed 内建+VIT_ADAPTER_MANIFEST_DIR 机器本地覆盖+Select 三态版本门）。
- ②Surge 首条目：surge-xt.manifest.json=66 条编译控制类型（465 表机械提取，anchor 双版本逐条保留）+2 条 dynamic 声明+290 别名+健康面（verified_alive+4 诚实缺口）+provenance（author/source/created+signature 位）。红线落实：零厂商预设内容（纯名字映射/域表/配方）。
- ③srcpreset manifest 驱动：BuildWritePlanWithTable/WithManifest（别名目标缺席→逐条扣发 AliasesWithheld omitempty 披露）；旧编译表移出生产代码；ClassifyStream/NormalizeForCT API 不变（type alias 转发）。
- ④preset.load 经 registry.Select 查表：unknown=诚实拒绝路由建卡；mismatch=别名整体扣发+reconcile{surface_diff_review} stub 披露；exact=全量查表+aliases_applied/withheld 计数。typed 写+回读纪律不变。
- ⑤等价证明（duipai/）：旧表 vs manifest 表 288 采样+32 交叉+17 负空间+逐 pattern 保序全等价（等价测试机械生成）；旧二进制 vs 新二进制 plan 双腿（无别名/manifest 别名 vs aliases.json）diff 零字节差；465 recorded replay 6/6 MATCH。
- 既有失败修复披露：main 现状 461 两件 fake 测试本就 FAIL（465 改域语义后 cutoff fixture 域值 0..1 未随真实 typed 域 [-60,70] 更新，main 树复跑实证）；随本卡修正 fixture 域值（断言零改动），非改断言凑过。
- 测试卫生：零真实栈占用（零栈干跑对拍）；测试全走 t.TempDir/env 覆盖；未触碰 sealed/holdout；版本降级 stub 接口留好（ReconcilePlan），深复核留后续卡。
- 证据：coord/runs/INSTRUMENT-ADAPTER-MANIFEST-1/（PROGRESS.md 全程+compile_surge_manifest.py+gen_equiv_test.py+duipai/ 四份 plan+双腿 diff）。
