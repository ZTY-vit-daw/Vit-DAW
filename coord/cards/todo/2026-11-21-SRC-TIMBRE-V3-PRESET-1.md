# SRC-TIMBRE-V3-PRESET-1：M2 音色第三版——现有音源预设库直选（384 余腿）

- 池序 459；P1；PC；发卡=lead（2026-11-21，用户裁定「现有是有可用的音源乐器效果器的，你可以加载并且找合适的乐器音色模板直接使用」）；派发确认=free 车道授权；验收负责人=lead（渲染+用户听核）。

## 背景

M2 音色域两版不过关：v1=GM 音源（机械）；v2=Surge craft 近似钢琴（用户人耳=「塑料 MIDI+单音感」，soft-keys 单振荡+低通 0.38 糊掉音高感）。模板旋律本身有完整音程（三十里铺首句 22 音）。用户裁定路线=**不再手调 craft 参数，从现有可用音源的现成乐器音色模板（预设）里直接选**。

## 目标

1. **预设候选枚举+试听筛选**：384 腿A 已建 Surge 624 预设索引（`agent/internal/srcpreset` 域）——枚举键盘/钢琴/EP 类候选预设，经真实探针验证可发声（吸取 309 教训：先证活再采用），列出 top 候选（如真钢琴感不足则扩展到 EP/拨弦/风琴等「听感干净有音高感」的族）。
2. **模板音色替换**：选中预设以**厂商预设整体 state**（非手调内参）装载为模板旋律轨音色（沿用 384 的 state 固化机制：选定预设→typed 写入→probe 出声→state 固化入模板目录）。鼓轨 percussion craft 维持不动（本轮只动旋律）。
3. **装置渲染+听核物**：复用 `-SrcTemplateSmoke` 渲染 B1-B7 全绿+双 WAV 落 `coord/runs/SRC-TIMBRE-V3-PRESET-1/` LISTENING/ 候用户听核。
4. 候选预设≥3 枚各渲一枚短样本（同旋律段），让用户挑选（一次听核轮）。

## 约束与验收

- 文件域：`agent/internal/srcpreset`（预设枚举/装载增量）+模板资产目录+`coord/runs/SRC-TIMBRE-V3-PRESET-1/`；不动内核。
- 零栈门：go build/test+定向；真栈渲染腿留 lead（栈窗随 384 点音色窗合并）。
- 红线：预设必须探针证活才可入候选（RT-SILENT 族直接剔除并登记）；不弱化 B1-B7 断言。
- §12 纪律；回执≤15 行。worktree：新建，分支 `pc459-timbrev3`。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道产线 timbrev3_459）
- 领取时 main HEAD：`0b55c461`（worktree add 时刻；执行期间 main 并行推进至 `e6fc545c`——384 点音色窗 FAIL=capability_blocked 如实收口+461 卡入池；合并按派发规则走 merge 不 rebase）
- owner：免费车道执行子代理（GLM-5.3 flash 产线 timbrev3_459）／PC（Windows Git Bash）
- 分支：`pc459-timbrev3`；worktree：`D:/Vit_DAW_wt_pc459`（新建，`git worktree add -b pc459-timbrev3 main`，领取时 status/diff 空干净基线）
- 域内核对：main 上 `agent/internal/srcpreset` 不存在（卡面所指包未建）→本卡新建；384 腿A 实际产物=`agent/internal/instruments`（只读复用其 FactoryIndex，零改动）；模板资产=`coord/lesson-designs/music-creation-unit2/templates/melody-drum-v1/`（本轮只读，固化写入留听核后）
- 本轮范围（零栈）：srcpreset 新包+CLI 面+run 工件；零内核/零 instruments/零 coursetemplate 改动；真栈三相未跑（不启动栈，留 lead）
- 执行进度日志：`coord/runs/SRC-TIMBRE-V3-PRESET-1/PROGRESS.md`（步骤 0-7 全账）

## 回执（执行完成待验收，2026-11-21）

- 执行：timbrev3_459（worktree D:/Vit_DAW_wt_pc459，分支 pc459-timbrev3，基于 0b55c461；实现 commit `9430c313` 18 文件 +20523 行）。
- **候选数**：真盘 624 .fxp/17 分类（invalid=0）→ 词面+目录枚举 **60 候选/5 族**（piano 2/epiano 13/mallet 7/organ 6/pluck 32，candidates_top60.json）；听核推荐集 5 枚=Piano Remains 1（piano）/EP 1（EP）/Church（organ）/Magic Music Box（mallet）/Ambient E-Guitar（pluck），6 枚真转录 560-586 参数、stepsequences 全空、无 wt 风险→转写完备。
- **剔除数**：负词整词+无效头剔除 564 枚不入候选（规则+单测在卷）；零栈轮零 RT-SILENT 剔除（probe 真栈相留 lead 按 RUNBOOK 登记）。
- **装载路径裁定**（STATE-DECODE-FINDINGS.md）：离线 fxp→state 合成**不可行**（解码实验：源码形态 0x21324356+明文 XML 被实测高熵二进制压倒，9 魔数 0 命中+三解压全 FAIL，裁定 384 腿E §4 并扩证）→现存通道转写装载（get_plugin_parameters 行含 id/名/值/归一/min/max → typed 写计划 → set_plugin_param 逐参写+读回 |Δ|≤1e-3 → save → sidecar → verify-state 固化门），零内核改动；桥接哈希推导不可行（djb2/FNV 全试 NO MATCH）→运行时规范形 token 匹配+alias 表（唯一命中，未命中 fail-honest 登记）。
- **装置**：`preset_capture_device.py` 三相（capture/probe/sample，env 门 VIT_PRESET_STACK_CONFIRM=1+RECENTS-HYGIENE-1 快照缝+309 先证活红线）；样本段=sanshilipu 首句 20 音（reference MIDI 零栈解析）；装置装配面零栈已验（melody/theme 两轨 state 换装+20 音注入+鼓轨 percussion craft 不动+base64:layout 命名空间兼容）。
- **门**（worktree 实测）：`go build ./...` exit 0；`go test ./internal/srcpreset -count=1` exit 0（16 测试）；`go vet` exit 0；instruments/coursetemplate 邻包回归 exit 0；`VIT_SRCPRESET_REAL_SMOKE=1` 真盘冒测 PASS。
- **遗留**：真栈三相（capture/probe/sample）未跑——零栈轮不启动栈，lead 按 RUNBOOK §0-§5 执行（首跑预期桥接未命中行→alias 引导环，红线=不为覆盖率放宽桥接）；选定 state 固化入模板资产目录待用户听核后执行；「内核 state 形态与钉住版 JUCE 源码不符」根因（384 LEG-E 遗留矛盾，本轮已扩证）零栈不可解，不扩域。
