# 622 LEGACY-DOCUMENT-COURSE-SKELETON-RETIRE-1：legacy document 课程骨架的最终退场（S6 遗留）

- 发卡：lead（DSH 决策会话）/ 2026-12-04 晚窗
- 派发确认：**候排期**（依赖「Edu 1.0 / 旧 lesson-document 包是否继续维护」的用户裁定）。
- 验收负责人：lead。
- 背景：S6（621）把 `DefaultCourse()` 从 `lessonrun` 生产退场；但 document 旧路径仍需 21 步骨架，故骨架**代码平移**进 `agent/internal/legameassembly/document_course.go`（`documentCourse()`，legacy 过渡源，输出与设计源装配等价、黄金门守）。这是 S6 验收时接受的域外改动，登记为遗留。
- 目标：当旧文档路径正式退场（不再有 Edu 1.0 包或旧工程需要 document 加载）时，删除 `documentCourse()` 与 `AssembleFromDocument` 的骨架依赖——document 加载改为「一次性转译到设计源」或直接拒绝并提示；`lesson-document.v0.yaml` 仅作为历史归档。
- 前置：用户裁定旧包退出维护；或旧工程全部完成重绑/迁移。
- 文件域：`agent/internal/legameassembly/{document.go,document_course.go}`、`agent/internal/lessondoc/`、相关测试与黄金门（删除 document 侧比较或改为转译测试）。
- 停止条件：任何仍随包分发/仍在维护的旧工件需要 document 直接加载 → 停，等用户裁定。
- 领取 / 回执：（待填）
