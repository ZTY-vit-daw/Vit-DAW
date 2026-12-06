# FFPARSE-ADAPTER-1：FabFilter .ffp 解析+One/Twin3 适配器条目（标准音色轮前置）

- 池序 468；P1；PC；发卡=lead（2026-11-22 晨，466 判定「可转写装载」+467 清单基建已合入）；派发确认=free 车道授权；验收负责人=lead（真栈 F1-F3+Keys 听核轮）。

## 依据

- 466 REPORT（coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/）：One=`FFPr` 扁平 float32 全∈[0,1]（26/32 两代布局，109 枚）；Twin 3=`FT3i`+版本(15/17/18)+参数数(1288/1292)+float32 内部域数组+`CuSV` 尾块（302 枚，ver18=292）；预设目录 `Documents/FabFilter/Presets/`；诚实缺口=索引对齐/面差额 2 槽/版本漂移，验证腿 F1-F3 设计在 §2.4。
- 467 基建：`agent/internal/instruments/adapters/`（schema+registry+版本门+surge 首条目范例）。

## 目标（零栈段）

1. **.ffp 解析器**：`agent/internal/srcpreset/`（或 adapters 域）——One（FFPr 两代布局）+Twin 3（FT3i 三版本，CuSV 尾块分离）→ 参数值数组+元数据；越界/未知版本 fail-honest。
2. **One 适配器条目**：`one.manifest.json`——surface 映射待 lead 真栈面捕获后填入（本卡先落 schema 骨架+解析器对接+合成面单测）。
3. **Twin 3 适配器骨架**：同上；内部域换算表设计（哪些槽归一/哪些内部域——按 466 探针数据 740/1288 恒归一）。
4. **验证腿装置**：F1（One GUI 装载对照 state 逐字节）/F2（Twin3 spot 抽验）/F3（state 注入捷径探测）装置脚本写好留 lead 真栈跑（沿 459 装置模式）。
5. **Keys 候选枚举**：One/Twin3 预设目录中键盘/正典类候选清单（按目录名/预设名启发式）+听核轮渲染装置（真栈留 lead）。

## 约束与验收

- 文件域：`agent/internal/srcpreset/`+`agent/internal/instruments/adapters/`+测试+`coord/runs/FFPARSE-ADAPTER-1/`。
- 红线：manifest 纯接口描述（不含 .ffp 内容）；typed 写+回读纪律；fail-honest 版本门。
- 验收：go build+涉改包 test exit 0（解析器用 One/Twin3 真实样本文件做金样单测——从 Documents/FabFilter/Presets/ 取只读样本）；§12；回执≤15 行。worktree：新建 `pc468-ffparse`。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道子代理 ffparse468）
- 领取时 main HEAD：`900f9791f736b7fe9612b08e9b0e7cc4b6bf47b2`
- owner：免费车道执行子代理（GLM-5.3 flash 产线 ffparse468）／PC（Windows Git Bash）
- 分支：`pc468-ffparse`；worktree：`D:/Vit_DAW_wt_pc468`（基线=领取时 main HEAD，干净检出，diff --stat 空）
- 领取时 main 工作树 diff（与本卡无关、不重叠）：CURRENT-STATE.md / VitApp Workspace 两件 / coord/runs 多会话工件，均为领取前既有改动，不整理不覆盖
- 执行进度日志：`coord/runs/FFPARSE-ADAPTER-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：ffparse468（worktree D:/Vit_DAW_wt_pc468，分支 pc468-ffparse）；单 commit 合入本地 main（merge 不 rebase、不 push；合入后 main 两门复跑绿）。
- 改动（9 文件）：srcpreset 新增 ffparse.go（FFPr 26/32 两代+FT3i 15/17/18 三版本逐版本参数数 pin+CuSV 分离，未知 magic/版本/布局/NaN/截断/非法尾 fail-honest）+ffbridge.go（BridgeFFPByIndex 索引前缀映射，slot_NNNN 流名约定，ver≠18 version_drift_skip 硬门，CT 表+legacy 行域双路径，surface delta 披露）+两测试文件；adapters 新增 one.manifest.json/twin3.manifest.json（identity=磁盘版本资源 One 3.3.7.42/Twin 3 3.0.2.61+version_hash 自检；aliases 空待 lead 面捕获；twin3 control_types=identity 740 槽机器生成+466 枚举两组）+manifest_test.go 扩展；卡面补全。
- **468 新发现**：31/302 Twin3 文件 CuSV 声明条目游走后残留 3–181 字节（writer quirk，文本片段/重复条目）——参数数组不受影响，裁定解析继续+`metadata.residue_bytes`+warning 披露（不 interpreted 不静默不 fail）；越界类长度前缀仍硬错。
- 金样单测：hermetic 合成 fixture 全分支（正例 5 布局+CuSV；负例 12+ 场景）+`VIT_FFPARSE_REAL_SMOKE=1` env 门真样本普查（One 109 layouts{26:25,32:84} 越界 0+Twin3 302 vers{18:292,17:2,15:8}+residue 31+Default Sound 19 条目，466 全对账），缺省 skip 零厂商字节入库。
- 换算表设计：`coord/runs/FFPARSE-ADAPTER-1/TWIN3-CONVERSION-TABLE.md`+`twin3_slot_domain_table.json`（292 文件×1288 槽扫描：identity 740/enum_candidate 383 其中 full_coverage 97/internal_other 165）+F2 逐槽回填协议（num_steps 对账）。
- 验收命令+退出码（worktree）：`go build ./...` exit 0；`go test ./internal/srcpreset ./internal/instruments/... -count=1` exit 0（3 包 ok）；金样普查 ok；gofmt/vet 涉改文件干净。
- 真栈腿装置就绪留 lead（零 LLM、env 门、RECENTS-HYGIENE-1）：F1 write/compare 两相对照腿、F2 机械对齐对账+spot 转写、F3 state 注入 magic 探测、Keys 听核渲染矩阵（58 候选枚举+301/309 同构渲染装置）——`coord/runs/FFPARSE-ADAPTER-1/ffp_f1f2f3_device.py`+`ffp_keys_render_device.py`，运行契约见脚本头部。
- 证据：`coord/runs/FFPARSE-ADAPTER-1/`（PROGRESS.md 全步骤+TWIN3-CONVERSION-TABLE.md+域表 JSON+候选枚举 JSON）。
