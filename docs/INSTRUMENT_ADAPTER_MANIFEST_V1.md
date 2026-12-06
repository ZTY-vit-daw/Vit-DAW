# INSTRUMENT ADAPTER MANIFEST V1 — 音源适配器清单契约（现行）

- 状态：**现行**（467 INSTRUMENT-ADAPTER-MANIFEST-1 首版，2026-11-21）。
- 实现：`agent/internal/instruments/adapters/`（schema+校验+registry+编译表）；内建清单 `surge-xt.manifest.json`（go:embed 进二进制）。
- 消费面：`agent/internal/srcpreset`（BuildWritePlanWithManifest / BuildWritePlanWithTable）、`agent/internal/harness/preset_wire.go`（preset.load 查表）、CLI `agent/cmd/vitsrcpreset plan --manifest`。

## 1. 定位

一次研究，永久查表：适配器清单是每插件一份的**接口描述**，运行时对插件的预设装载/参数控制一律查表，不再内联研究逻辑（用户裁定："不能每次调用重新研究，要有音源版 VPS 功能文档"）。

三件套载体（用户裁定 2026-11-21）：

1. **提示规则**（prompt 面）：控制效果器前先查 adapters/<identifier+版本哈希>——有记录直接按清单控制；无记录+参数级任务走裸读参数面并顺手追加学习笔记；无记录+预设级任务走建卡流程（一次性）。
2. **适配器存储**（本契约）：manifest 文件，机器本地可覆盖（插件安装/版本因机而异）。
3. **工具面**：461 preset.* 已接线（preset.load 经 registry.Select 查表）。

## 2. Schema v1

| 块 | 字段 | 说明 |
|---|---|---|
| `schema_version` | `1` | 只认 1；未知版本 fail-closed |
| `identity` | `identifier`（规范形：小写连字符，如 `surge-xt`）、`display_name`、`vendor`、`plugin_version`、`format`、`version_hash` | `version_hash = sha256(identifier␀vendor␀plugin_version)`，载入即自检——被改写的清单过不了校验 |
| `preset_channel` | `loader` ∈ {`transcribe`, `program-param`, `ui-capture`, `blocked`}；transcribe 须带 `preset_format`+`transcript` | 预设通道类型；`blocked` 是诚实终态 |
| `surface_map` | `matching`（桥接规则名）、`aliases`（流名→param_id）、`control_types`（有序，首中即停）、`dynamic_families`（声明性边界） | 见 §3 |
| `families` | 规范族标签（小写 `[a-z0-9_]`） | GM/正典族：piano/epiano/organ/mallet/pluck/bass/drums/pad/lead/polysynth/sequence/brass/wind/synth_fx/… |
| `range_character` | `range` + `notes` | 音域与性格标注 |
| `health` | `render_activity` ∈ {`verified_alive`,`silent_observed`,`unverified`} + `known_gaps` + `notes` | 已知渲染活性与诚实缺口 |
| `provenance` | `author`、`source`、`created`、`signature`（签名位，本版只定字段不定方案） | 分享就绪出处块 |

## 3. surface_map 细节

- **control_types**（有序表）：每条 `{pattern, ct, min, max, kind(float|enum), policy(range|bitmask), anchor}`。anchor 必填（双版本 file:line 证据）。换算契约（465 延续）：`normalized=(v-min)/(max-min)` 在控制类型**内部域**线性归一（log2 时间域不转秒）；枚举=整数区间（非整数诚实拒绝）；bitmask 仅 0 可写。
- **dynamic_families**（声明性，不参与匹配）：ct_none 装载时重定型的族（Surge `osc#_param#`/`fx#_p#`）：值∈[0,1] 恒等写，越界诚实 out_of_range。
- **aliases**：流名→surface param_id，目标唯一（重复=校验失败）。运行时按目标在场性**逐条扣发**（目标不在当前 surface→withheld 并披露，不硬失配，token 匹配仍可桥）。

## 4. 版本门与降级路径（版本失效裁定）

- manifest 键 = identifier + version_hash。`Registry.Select(name, version)` 三态：
  - `exact`：查表全量生效（version 未上报时 `version_checked=false` 诚实旗标，typed 回读纪律兜底）。
  - `version_mismatch`：**别名整体扣发**（旧版本的 alias 目标不可信），控制类型表保留（token 匹配仍按名桥接），响应披露 `reconcile: {required, mode: surface_diff_review, note}`——便宜复核，不重建。
  - `unknown`：预设级任务诚实拒绝（`adapter_manifest_missing`），路由建卡流程；参数级控制可裸读参数面+沉淀笔记（提示规则面）。
- typed 写 + 回读验证**不随查表豁免**（写入纪律常量）；回读失败=大声失败不静默。

## 5. 分享就绪红线

1. **纯接口描述**：清单不得含厂商预设内容（.fxp/.ffp 本体=版权物）——只有名字映射、单位/域表、写入配方等接口事实。
2. **载入即校验**：`ParseManifest` = JSON 严格解析（未知字段拒绝）+全 schema 校验+version_hash 自检；坏清单 fail-closed，机器本地覆盖目录（`VIT_ADAPTER_MANIFEST_DIR`）同样过校验。
3. **出处随 schema 首版落位**：author/source/created 必填，signature 占位。
4. 仓库/分发入口=产品期另卡；本版只保证格式 share-ready。

## 6. 新增一个插件 = 写一份 manifest（一次性）

1. 全表面采集（get_plugin_parameters 落盘）→ 参数面画像（域/枚举/单位逐参锚点）。
2. 编译 `control_types`（pattern 全锚定+首中即停序）+ `aliases`（桥接覆盖报告人工回填）。
3. 填 identity/version_hash（ComputeVersionHash）/preset_channel/families/health/provenance。
4. `vitsrcpreset plan --manifest` 对拍 + adapters 校验器过门 → 落 `agent/internal/instruments/adapters/<identifier>.manifest.json`（进 embed）或机器本地目录。

## 7. Surge XT 首条目（2026-11-21）

- `surge-xt.manifest.json`：66 条编译控制类型（465 双锚点表机械提取）+ 2 条 dynamic 声明 + 290 条别名（459 真栈桥接覆盖表）+ health（verified_alive，459 渲染探针出声证活）。
- 等价证据：`coord/runs/INSTRUMENT-ADAPTER-MANIFEST-1/duipai/`——旧编译表 vs manifest 表（288 采样+32 交叉+17 负空间逐点等价+逐 pattern 保序）；旧二进制 vs 新二进制 plan 输出双腿零字节差；465 recorded replay 6/6 MATCH。
- 已知缺口（health.known_gaps）：wt blob 不经参数面；stepsequences 不转写；动态 ct_none 仅恒等写；fx_disable 位掩码仅 0 可写。
