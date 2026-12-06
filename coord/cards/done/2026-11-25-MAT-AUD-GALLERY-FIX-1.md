# 523 MAT-AUD-GALLERY-FIX-1：材料试听 e2e 的 gallery 装置页补齐（零栈小修卡）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——520②验收时主管在 main 上亲证：`material-audition-journey.e2e.mjs` 等 `[data-material-audition-sample="good"]` 宿主 120s 超时（`/tmp/mat_aud_verify.log`）；518 当时的 e2e 靠其 worktree 未提交的装置页通过，装置页从未落库。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P1 / 零栈约 0.5–1 小时 / 依赖 518（已合入）。
- 目标：
  1. 照 508 `emphasis-harness` 先例落一个 dev-only gallery 装置页（或等价挂载路径），承载 `data-material-audition-sample` 宿主（good/bad 至少两态），MaterialAudition 控件真实挂载、mock 数据走 518 场景现有 mock 形状；不进 build inputs 的约定沿 508。
  2. 场景本体不改断言；跑通 `node e2e/material-audition-journey.e2e.mjs` 与整包 `npm run test:e2e`（应 8/8）。
  3. vitest 若有组件测试依赖同装置则一并归位；既有测试零回退。
- 文件域：`agent/webui/src/audioPlayer/`（装置页+注册）、`agent/webui/e2e/material-audition-journey.e2e.mjs`（仅当路由/URL 必须修正）、`coord/runs/MAT-AUD-GALLERY-FIX-1/`。
- 验收标准：单场景 exit 0 + 整包 e2e 8/8 + `npm run test`/`build` 全 0；回执 ≤10 行。
- 停止条件：装置页必须进 build inputs 或改动生产组件才能挂载 → 停下报告。
- 领取：
- 回执：两轮——R1 装置页落地后 §11 正确截停（点 5 断言失败×2=卡外缺陷：api.ts 吞 4xx body）；R2 主管扩域授权后落 materialAuditionRequest 专用 helper（与 518 对照件逐字同语义、全局 requestJSON 零改动），自提交 77c833de。
- 验收：**PASS，合入 main `bbb9aee2`**（2026-11-25 深夜）。主管复跑单场景八点/整包 e2e 8/8/build 全 0。§11 截停-扩域流程标准执行。
