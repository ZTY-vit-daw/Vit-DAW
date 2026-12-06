# SRC-PRESET-CHAT-WIRE-1：预设能力接进对话工具面（384 点音色腿修复卡）

- 池序 461；P1；PC；发卡=lead（2026-11-21，点音色演示 FAIL 根因转卡）；派发确认=free 车道授权；验收负责人=lead（演示重跑+用户听核）。

## 领取（2026-11-21）

- 领取时 main HEAD：`6745b244ac51720002a5cb2b5a96c22ebc2bc594`（stack(459) 真栈腿占用登记）
- owner：免费车道执行子代理（GLM-5.3 flash 产线 presetwire461）／PC（Windows Git Bash）
- 分支：`pc461-presetwire`；worktree：`D:/Vit_DAW_wt_pc461`（新建，干净检出）
- 领取时 main 工作树 diff（与本卡无关、不重叠，不整理不覆盖）：CURRENT-STATE.md/VitApp settings/coord runs 其他目录运行工件，与文件域（tools/harness/chat+本工件目录）零交集
- 执行进度日志：`coord/runs/SRC-PRESET-CHAT-WIRE-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：presetwire461（worktree D:/Vit_DAW_wt_pc461，分支 pc461-presetwire，基于领取时 main 6745b244）。
- 验收命令+退出码（worktree 实测）：`cd agent && go build ./...` exit 0；`go test ./internal/tools ./internal/harness ./internal/chat -count=1` exit 0（tools 0.7s/harness 52.3s/chat 189.7s 全 ok，含既有回归）。
- 工具面三件可 invoke：`preset.list`(RiskDirect 读；query/class/category/keyword/limit；无参=类别汇总；degrade 沿 instruments 四态)、`preset.load`(RiskConfirm+RequiresConfirmation+RefreshAfter，track_id 必填；459 转写通道=get_plugin_parameters→srcpreset.BuildWritePlan→set_plugin_param(confirmed:true) 逐步+读回 |Δ|≤1e-3→全部 verified 才 save_project)、`preset.current`(RiskDirect 读)。plugin_id 可选：shadow 轨插件链自动定位 Surge XT 实例（排除 Surge XT Effects）。
- 红线落实：typed 写入非裸写（每步经 bridge 计划）；回读失败=停止+不保存+披露 verified/planned 与失败步详情；回读证=每写后 get_plugin_parameters 重读核对 typed 值；wavetable 预设披露 wt blob 缺口。
- 对话可达（第五注册面族）：capability_pack 新包 `instrument_preset`；goalrunner_chat 意图路由 `agentLoopPresetIntent`（音色/音源/预设词，或 instruments 词表命中+换/加载动词；加法披露，纯乐器词不抢 midi/track 路由）；switch case+`agentLoopPresetTools` 白名单（第四注册面）；isPlanReadOnlyTool 加 preset namespace（preset.load RiskConfirm 天然排除于 plan 模式）。
- preset.current 语义裁定（卡面依赖实证）：内核参数面无预设名行（459 transcripts 573 参数无 preset 名行）→「当前预设名」诚实来源=会话内 preset.load 装载记录（harness 会话 map）；未装载=available=false degrade not_loaded_in_session 不编造。
- sidecar 边界（卡面裁量，详见 PROGRESS.md）：459 sidecar state 提取是 capture 装置腿的模板冻结产物（读 .vit XML 专用 hack）；对话装载腿持久化由内核 save_project 承载，本卡不产 sidecar，回执披露该边界。
- 测试卫生：fake kernel 参数面随写演进（value=min+normalized*(max-min)）离线全链；factory root 全走 t.TempDir()+VIT_SURGE_FACTORY_ROOT 覆盖（真盘 C:/ProgramData 只读未触碰）；状态零落源码树；未触碰 sealed/holdout；本卡零真实栈占用（真栈演示腿留 lead+用户另窗，卡面目标 4）。
- 测试覆盖：tools（spec 注册/档位/RequiredTargetIDs/schema/能力包披露摘要）；harness（类枚举+关键词+类别汇总+strings 诚实空+根不可读降级；typed 写入读回证+单 save+confirmed:true 断言；读回失配停止零保存零编造；零桥接零写入；空参数面诚实报错；save 失败披露不发布 preset 身份；current 诚实空/会话记录/nil shadow；surface 行收窄）；chat（意图路由 11 例正反+既有包保持+白名单披露）。
- 证据：`coord/runs/SRC-PRESET-CHAT-WIRE-1/`（PROGRESS.md 全日志+设计定稿+sidecar 裁量记录）。

## 背景

点音色演示（timbre_demo_20261121）实证：`agent/internal/instruments`（GM 128 词表+Surge 624 工厂索引+类语义匹配+state 装载）只被模板构建器路径消费，**对话能力面零接线**——用户对话点音色时 agent 诚实报能力缺失。用户底线=「agent 使用音源，找到合适的预设调用进来」。

## 目标

1. **工具面接线**：instruments 预设机器注册进 agent 工具目录（catalog spec+catalog.go）：至少三件——`preset.list`（按类/关键词枚举，复用 FactoryIndex.FilterByClass）、`preset.load`（对指定轨的 Surge 实例装厂商预设整体 state：typed 写入+回读预设名披露；RiskConfirm 档位沿 384/302 先例）、`preset.current`（回读当前预设名）。四态降级披露沿用 384 语义（不可得=诚实空）。
2. **对话可达**：能力路由/披露使普通对话（「换成小提琴音色」）能命中该面（按既有 capability 路由模式接入；若路由按能力包匹配，入对应能力包）。
3. **零栈门**：catalog spec 断言+invoke 单测（假内核/假插件回执）+chat 路由测试（点音色请求→工具披露含 preset.*）。
4. **真栈演示腿（lead+用户，另窗）**：复用 timbre_demo.py 装置重跑（对话→枚举→装载→渲染→用户听到音色变化）。

## 约束与验收

- 文件域：`agent/internal/tools/catalog.go`、`agent/internal/harness/`（装配）、`agent/internal/instruments`（只读消费或薄适配）、能力路由相关文件+`coord/runs/SRC-PRESET-CHAT-WIRE-1/`。
- 红线：预设装载必须 typed 写入+回读核对（非裸写）；回读失败=诚实披露不编造；PCA 准入面（若插件控制域）沿用 302/384 守卫先例。
- 验收：go build+涉改包 test exit 0；§12；回执≤15 行。worktree：新建，分支 `pc461-presetwire`。
