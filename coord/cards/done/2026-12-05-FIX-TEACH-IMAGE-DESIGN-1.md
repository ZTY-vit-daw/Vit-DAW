# FIX-TEACH-IMAGE-DESIGN-1：设计源绑定下教材页图 404（「图片未就绪」）

- 发卡：lead（DSH 决策会话）/ 2026-12-05 凌晨 gate 后
- 优先级：**P0**（设计源入口下所有教材页图不可见）
- 来源：用户手测 2026-12-05 01:39；gate 报告 `coord/runs/2026-12-05-gate/REPORT.md` §1
- 验收负责人：lead

## 现象

s0 讲稿图显示「图片未就绪（教材第 16 页：旋律的定义，以及声乐旋律与器乐旋律的差别。）」；设计源绑定下全部教材页图都不可见。

## 根因（静态判定）

- 前端：`agent/webui/src/lesson/steps.tsx:74-86`，`<img src={lessonDocumentImageURL(identity, file)} onError>` → 显示「图片未就绪」。
- 端点：`GET /agent/lesson/document/image` → `agent/internal/chat/server.go:1796` → `agent/internal/lessonimg/lessonimg.go` `Resolve`。
- `Resolve` 先 `LoadBinding`，再加载**binding 指向的 lesson-document**，并要求 `file` 在文档 `teach.images[]` 逐字登记。S5（609-F）后默认绑定是设计源（`source_kind=design`，无 lesson-document），该端点没有 design 分支 → 404（`document_unavailable` / `image_not_registered`）。

## 修复口径

1. `lessonimg.Resolve` 增来源分支：
   - `source_kind=design`：从设计源 `flow.nodes[].figures[].material` → `materials[].file` 解析；限课例包根（`design` 文件所在目录），路径守卫沿用 MAT-PATH（禁绝对/`..`/反斜杠越界），扩展名闭集 png/jpg/jpeg/webp；`file` 必须能在设计源的 figures/materials 中找到，不得任意读盘。
   - `source_kind=document` 或旧绑定：保持现行为不变（文档 `teach.images` 登记面）。
2. 端点回执/错误码沿用现闭集；错误消息不泄漏绝对路径。
3. 不改课程内容、不改设计源格式、不改 webui 图片 URL 形状（`file` 仍传相对路径）。

## 文件域

- 改：`agent/internal/lessonimg/lessonimg.go`（+ 新分支）、`agent/internal/chat/lesson_document_image_test.go`（design 分支用例）；必要时 `chat/server.go` 仅透传。
- 新增：`coord/runs/FIX-TEACH-IMAGE-DESIGN-1/`。
- 不改：webui（除非发现 URL 形状问题，先停上报）、lessonrun、legamedesign、设计源/课程文档内容。

## 验收

- 单测：design 绑定 + 已登记 figure → 200 + MIME + 字节；未登记 → 404；`../`/绝对路径 → 4xx；非图片扩展 → 415；document 绑定旧用例全绿；未绑定 4xx；错误消息无绝对路径。
- 真栈/浏览器：新建乐局（设计源）→ s0/s1 图片可见（不再是「图片未就绪」）；旧文档工程图片仍可见。
- 门禁：`go test ./internal/lessonimg ./internal/chat -count=1`；全量 0 fail；webui 不改也跑 vitest/build。

## 停止条件

- 设计源 `figures[]` 到文件路径的映射有歧义（同 file 多材料）→ 停，回 lead。
- 需要改设计源格式或课程内容才能取图 → 停。

## 领取 / 回执

- 领取：2026-12-05 12:2x（lead 代登记；用户 12:07 确认「A. 三线全做」）
- owner：`fixmaterial`（线 B）/ 机器 PC / worktree `D:/Vit_DAW_wt_fixmaterial` / 分支 `pc-fix-material`
- 同 worktree 顺序：本卡 → FIX-SCORE-GRID-DONGFANG-1（前卡门禁与提交完成后再领后卡）
- 基线：`3d03e075d`（main 领取前 HEAD）；领取提交 = 本轮簿记提交
- 状态：**执行完成，已合入；真栈待 lead 窗**

## 验收（lead，2026-12-05 13:0x）

- 合入 main：`ced43f417`（执行侧 `d41a4b127`）。
- lead 零栈门禁：`go build ./...` 0、`go test ./... -count=1` 0；webui vitest 1550 + 隔离 26 = **1576 通过**、`npm run build` 0（全量首跑 3 个 canvas 套件 jsdom 风暴，隔离复跑 26/26 exit 0；日志 `coord/runs/2026-12-05-lead-gate/`）。
- 真栈/浏览器：**lead agent-only 真二进制探针 PASS**（`coord/runs/FIX-TEACH-IMAGE-DESIGN-1/lead-probe/result.txt`；真实 `VitAgent.exe` + 真实 design/document 绑定；该端点零内核）：design 绑定已登记图 **200 image/png 155,155 B（PNG magic）**、`../` 越界 **400**、未登记 **404**、document 旧绑定 **200 同字节**；探针结束 agent 已停。**未开内核**（端点零内核，属装置边界）。
- 用户复测待本轮收口。
- 边界：不核 `binding.design_sha256`（图端点只读、不参与绑定 gate）；词法守卫不含符号链接逃逸；每次请求重读设计源（无缓存）。
