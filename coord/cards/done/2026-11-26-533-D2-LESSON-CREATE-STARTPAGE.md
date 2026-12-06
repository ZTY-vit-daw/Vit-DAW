# 533-D2：新建乐局成功后先弹“旧启动页”，再进工程

- 报告：用户手测 2026-11-26 晚；指派：lead；状态：待诊断/修
- 复现：启动台 →「新建乐局」→ create 成功 → 进入工程前出现旧启动页（start page）
- 假设（待真栈验证）：`document/create` 端点走内核 `new_project`（清空当前编辑）→
  宿主 lifecycle 播报触发启动页；随后 `save_as_project` + open_project 才进工程。
  即启动页是 `new_project` 的宿主副产物，不是 create 端点自己画的
- 调查项：
  1. `agent/internal/chat/server.go` 的 `lessonDocKernelCreator`（new_project→save_as_project）；
  2. 宿主对 `new_project` 的播报链（`version.project_new` → start_page_try_enter_main）；
  3. 是否有“不触发启动页”的建工程路径：直接写最小 .vit 工程文件 + open_project，
     或 new_project 后抑制启动页/同帧切工程
- 验收：新建乐局后直接进工程面，不出现旧启动页；普通「新建工程」行为不受影响
- 风险：直接写 .vit 需与内核工程格式一致（当前 save_as 写 XML；new_project 后保存是
  VIT1 二进制？见 527 笔记），选型前先真栈取证

## 2026-11-27 主管复核：成因大概率在 D1，不在 new_project

- VitShell 宿主的 `launcher_choose_file` 处理器（`launcher_bridge.cpp` ~459）在选到文件后固定
  `StartChain(open_project)`：关 DAW → 拉起 Godot 去打开所选文件。新建乐局选 YAML 后 Godot 被多余地
  拉起一次，页面的新建乐局流程靠这条链失败回执里的 `file_path` 才继续——多出来的那次 Godot 拉起
  就是「先弹旧启动页」。
- 处置：**并入 533-D1**（新路径只回路径、不启链）。D1 合入并刷新入口产物后，在同一真栈窗复验
  「新建乐局 → 直接进工程」。若启动页仍出现，再查上面的 new_project 假设与调查项 1–3。
- 状态：等 D1 合入后真栈复验；本卡不单独派发。

## 验收（lead，2026-11-27 19:2x）PASS

- 前置：533-D1 合入（`0354e662` / `f3b410c`），新建乐局走 `purpose=lesson_document` → `picked` → create → open 链。
- 真栈证据：用户手测新建乐局进入 `music-creation-unit2_3.vit`，**未出现旧启动页**；Godot 日志本窗仅一条 `[VitShellLaunch] direct.begin`（打开 `_3.vit`），无重复拉起。
- 结论：D2 收口。
