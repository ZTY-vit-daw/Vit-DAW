# SIM-WIDGET-MOUNT-1：W07 Tap/节拍控件挂载 App+消费端接线（SIM 线音乐控件收尾）

- 池序 471；P2；PC；发卡=lead（2026-11-22，用户问询「可视化控件什么时候装」——457 交付时明确登记消费端接线另派）；派发确认=free 车道授权；验收负责人=lead（+用户手测窗）。

## 背景

457（W07-BEATPAD-1）交付了完整的 `agent/webui/src/beatPad/` 模块（tap 计时/演示拍号/合成拍点/set_tempo 应用缝），但**未挂载 App**——用户不可见。456（W06）播放器已接线试听卡。SIM 线音乐控件三件（谱面✅/播放器✅/Tap❌）只差这一件挂载。

## 目标

1. **挂载面勘察**：按 SIM/教学线设计（W02/W05 单元、乐局流程）确定 Tap 控件的产品入口——候选：教学/导师面板的节奏环节区、谱面工作台侧栏相邻位；以设计文档为准（grep lesson/SIM 设计卡），不擅自发明入口。
2. **挂载+接线**：BeatPad 组件挂到选定 surface；「应用速度」按钮经 set_tempo 走 `/agent/invoke`（真发）；结果事件接口接面板反馈位。
3. **渲染面+E2E**：render-smoke 扩一场景（挂载可见性+交互断言）；E2E（445/446 装置）增量一场景（tap 点击→BPM 显示→应用速度 mock 回执）。
4. 462 复测相关：若挂载面与谱面工作台相邻，确认与 462 的交互修复无冲突（同域兼容性核对）。

## 约束与验收

- 文件域：`agent/webui/src/beatPad/`（消费端增量）+挂载目标 surface 文件+render-smoke/E2E 装置+`coord/runs/SIM-WIDGET-MOUNT-1/`。
- 红线：演示拍号不写工程（W07 裁定不变）；不破坏 456 互斥逻辑。
- 验收门：npm test/build/test:render exit 0+E2E 场景绿；§12；回执≤15 行。worktree：新建 `pc471-mount`。
