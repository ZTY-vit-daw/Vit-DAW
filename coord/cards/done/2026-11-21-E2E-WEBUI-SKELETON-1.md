# E2E-WEBUI-SKELETON-1：浏览器级 DOM 旅程烟测装置骨架（E2E-WEBUI-1 第一腿）

- 池序 445；P1 建设债；PC；发卡=lead（2026-11-21 凌晨）；验收负责人=lead。
- **领取（2026-11-21）**：owner=e2eskel445（GLM-5.3-Flash 免费车道执行子代理）；机器=PC；领取时 main HEAD=4ad4b7dc；分支=pc445-e2e；worktree=D:/Vit_DAW_wt_pc445e2e；证据目录=coord/runs/E2E-WEBUI-SKELETON-1/。Playwright 领取时确认：webui devDependency 1.65.0 已在卷（node_modules 在位），复用；Chromium 二进制可用性待开工核验。
- **执行完成（2026-11-21，待验收）**：装置骨架+场景 1 全旅程交付。`npm run test:e2e` 连续 4 run exit 0（六点断言全过：开场 1/3 number→错输入不推进→对推进→文本输入型切换→completed 双禁用→装载材料→谱面 SVG）。三门：build exit 0 / test:render exit 0 / vitest 终确认 run exit 0（69 files / 864 tests）。**data-testid 钩子 0 处**（data-tutor-* 属性足够，产品代码零改动）。已知登记：vitest 既有 teardown 间歇 flake（ScoreWorkbenchPanel.test.tsx，main 树同签名亲证 ~1/6，非本卡回归，修复卡建议见证据）。实现 commit=cc636005；伪象绕开=步骤表单 requestSubmit() + 按钮 force click。
- 背景：AGENTS §5 渲染面门槛——webui 改动须过浏览器级 DOM 断言，但至今只有 jsdom 级 test:render；近三日 437/438/443 真栈手测全靠 lead 手工浏览器驱动（berth 记录在卷），方法已固化，**装置化**可重复。另：Playwright 定位器 click 对 tutor 步骤卡按钮的 actionability 拦截=已知伪象（437/443 两次亲证，dom_cua 真实点击可用）——本装置选型时须绕开（用 dispatchEvent/force click 或键盘路径）。

## 目标（第一腿=骨架+一个场景）

1. **装置骨架**：`agent/webui/e2e/` 新目录——node 脚本起 mock HTTP 服务（脚本化 /agent/tutor/start、/agent/chat、/agent/tutor/load_material、/agent/tutor/material_score、/agent/state 响应序列，端口 7878 或可配）+ 启动 vite dev/preview 服务 + Playwright（devDependency 或复用仓库既有 playwright 依赖，领取时确认）驱动真实 Chromium；断言用 DOM locator（沿用手工流程的选择器：data-tutor-* 属性/aria 标签）。
2. **场景 1=tutor 控件全旅程**（复刻 437/443 手工流）：surface=project → 自动开场 1/N → 错输入不推进 → 对推进 → completed 双禁用 → 装载材料 → 查看谱面 svg → 文本输入型切换。mock 响应用脚本化序列（不做真 LLM）。
3. **npm 脚本入口**：`npm run test:e2e` exit 0 = PASS；CI 可选（不接 CI 也行，本腿本地可重复即可）。
4. 不动产品代码；若需 data-testid 钩子，只加不改既有属性（≤5 处，登记清单）。

## 约束与验收

- 文件域：`agent/webui/e2e/`（新）+ package.json 脚本行 + 如需的 data-testid 钩子（≤5）；不改产品逻辑/server。
- 验收：`npm run test:e2e` exit 0（自证条款：原始输出末 5 行）；既有 vitest/build/test:render 不回归。
- 停止条件：Playwright 依赖不可用（离线装不了）→ 改用仓库既有浏览器自动化面或停卡上报。
