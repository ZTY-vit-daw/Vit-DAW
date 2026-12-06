# MULTIVENDOR-PRESET-CHANNEL-1：多厂商乐器预设通道勘察（FabFilter/Waves/PA）

- 池序 466；P1；PC；发卡=lead（2026-11-21 用户裁定「不局限于 Surge，还有 Waves/FabFilter/插件联盟」）；派发确认=free 车道授权；验收负责人=lead。

## 已知事实（lead 今晚实测在卷）

- 乐器清单（991 扫描，is_instrument=17）：FabFilter **Twin 3**（1290 参数面）/**One**（35 参数面）均实例化 ok；**Waves 14 件**（Electric88/Electric200/Clavinet/Electric Grand 80/Grand Rhapsody/Element/CODEX/Flow Motion/Bass Fingers/Bass Slapper/OVox/CR8/COSMOS/StudioVerse）；Surge XT。
- Twin 3/One **不暴露 Program/预设参数**（探针亲证）——预设走各家浏览器，参数面无捷径。
- Waves 系离线渲染 RT-SILENT 历史在案（309/384），但用户近期在 GUI 实时试过 FabFilter 乐器有声。

## 目标（勘察+可运行通道）

1. **FabFilter 预设装载通道**：勘察 .ffp 预设文件格式（Documents/FabFilter/ 与安装目录）——若为可解析的参数块则写转写装载（沿 459/465 模式）；若加密不可解析，勘察替代（如 preset 内参数枚举对 kernel 参数面直写：FabFilter 参数面 1290 行已可达）。
2. **Waves 渲染矩阵**：对 Electric88/Clavinet/Electric Grand 80（教学可用键盘族）实测离线渲染活性（非静音?）；RT-SILENT 维持则登记授权面结论。
3. **PA/其他**：扫 991 清单中 Plugin Alliance 乐器（有则同法勘察）。
4. 产出：`coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/REPORT.md`（通道结论+每厂商可行性+锚点）+可运行装载腿设计（不实现生产代码，勘察性质=纯读+装置级验证）。
5. 真栈验证腿留 lead（栈窗另开）。

## 约束与验收

- 零栈轮不启栈（Waves 渲染矩阵腿写好脚本留 lead 跑，或 lead 授权后另窗）；文件域=coord/runs 工件+（如需）装置脚本。
- 验收：报告含每厂商通道判定（可行路径/阻塞点/锚点）；§12；回执≤15 行。worktree：主仓只读勘察（无生产代码）或轻装置。

## 领取（2026-11-21）

- 领取时间：2026-11-21 深夜（PC，free 车道子代理 vendor466）
- 领取时 main HEAD：`c38ef643231191c2a581f3cf7d2c3c422c473fa7`
- owner：免费车道执行子代理（GLM-5.3 flash 产线 vendor466）／PC（Windows Git Bash）
- worktree：**主仓只读勘察**（本卡零生产代码改动，无新建分支/worktree）；领取时主仓工作树既有 diff（CURRENT-STATE.md/VitApp Workspace/各卡 coord runs 工件，4849+/4616-）与本卡文件域零重叠，不整理不覆盖
- 本轮范围：腿1 FabFilter 格式勘察+判定、腿2 Waves 矩阵装置（不跑）、腿3 PA 扫描登记；文件域=`coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/`+卡面
- 参照：459/465 Surge 通道（fxp 转写+别名+归一化转换全模式）
- 执行进度日志：`coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：vendor466（主仓只读，零栈，零 commit——产物全为 coord/runs 工件+卡面）。
- 产物：`coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/REPORT.md`（判定总表+锚点+三腿设计）+ffp 分析三脚本三 JSON+`waves_keys_render_matrix.py` 装置+PROGRESS.md。
- 腿1 判定=**FabFilter 可转写装载**（三选一之第一）：预设定位 Documents/FabFilter/Presets（Twin 3=302/One=109 枚 .ffp）；One=`FFPr`+扁平 float32（26/32 两代），109 文件全值∈[0,1] 零越界；Twin 3=`FT3i`+u32 版本+u32 参数数+float32[n]+`CuSV` 元数据尾块（调制槽名，非参数）；Twin 3 数组=**内部单位域**（枚举 0..7/0..10、dB 值、连续内部区间；740/1288 恒归一）——465 同构，需域换算表（运行时面 min/max 机制可复用）。
- FabFilter 诚实缺口（真栈腿裁决）：索引对齐、面差额 2 槽（面 1290 vs ver18 文件 1288）、版本漂移（只采 ver18=292 枚）。装载腿 F1（One 对齐+域双证，GUI 对照 state 逐字节）+F2（Twin 3 spot）+F3（state 注入捷径探测）设计在卷 REPORT §2.4。
- 腿2 装置就绪：`waves_keys_render_matrix.py` 沿 309 waveshell_stackleg_smoke 契约同构（同 fixture/计量/退出码语义），三插件矩阵（Electric88/Clavinet/Electric Grand 80 needle 动态匹配）+RECENTS-HYGIENE-1 快照/还原亲证+只读顺产 param surface 与全量 instrument census。lead 栈窗运行：`VIT_WAVES_MATRIX_CONFIRM=1 python .../waves_keys_render_matrix.py --kernel-zmq tcp://127.0.0.1:5555 --kernel-sub tcp://127.0.0.1:5556 --artifacts-dir <dir> --plugin-select all`。零栈未启。
- 腿3 登记：权威 991 is_instrument=17（FF2+W14+Surge1）不含 PA；磁盘 `Common Files/VST3/Plugin Alliance/` 218 枚中乐器类候选 Knif Audio Soma/Karanyi Wavesurfer 不在权威清单——裁决留腿2 census 顺产物；Waves 厂预设不落盘（嵌入 shell），Waves 预设通道若立项走参数面/state 路线非文件转写。
- 自测命令+退出码：`python -I -m py_compile waves_keys_render_matrix.py` exit 0；env 门拒绝自测 exit 2（预期，零副作用）；selector needle 三命中自测 OK。
- 边界：真栈腿（FabFilter F1-F3/Waves 矩阵/PA census）全留 lead；零生产代码/未 push/未启栈/未触碰 sealed/holdout 与 recents。
