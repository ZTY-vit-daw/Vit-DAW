# 裁定：551 LESSON-LOAD-ENTRY-PURPOSE-1 — 零栈腿 pass（2026-11-29 晚窗，lead）

- 交付：commit `3871920e8`，合入 main `6ffe44e35`。产品改动一处：`agent/webui/src/project/ProjectSurface.tsx` 的 `chooseDocument` 调 `postLauncherChooseFile(requestId, { purpose: "lesson_document" })`；另加一条披露测试。
- 根因复核（主管读码）：purpose 缺省时宿主走既有「选文件 + 打开链」（`launcher_bridge.cpp:459-540`，`StartChain(open_project)`），与内核日志里对乐局 YAML 的 `open_project failed`（18:29 会话）吻合。533-D1 只给新建乐局入口加了 purpose，此处漏改。
- 主管复跑：`ProjectSurface.lessonGate.test.tsx` + `launcherBridge.test.ts` 20/20，exit 0。执行侧门禁：vitest 1269、build、lesson-journey e2e 13 章节全 0。
- 回归面：启动台「打开…」不带 purpose 属既有行为，由 `launcherBridge.test.ts:173` 钉住，未动。

## 未做

- 真栈复验（已打开的未绑定工程 → 加载乐局文档 → 绑定成功、无旧启动页）留产品入口刷新窗；结果回填卡面。
- 装置出包不绑定（本次手测包被打断的另一半原因）开 [552](../cards/todo/2026-11-29-552-LESSON-DEVICE-BIND-1.md)，550 之后做。
