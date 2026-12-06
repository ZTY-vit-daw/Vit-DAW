# LESSON-TEACH-IMAGE-1：讲稿教材图渲染（端点 + 面板）

- 发卡：lead 主管决策流 / 2026-11-26 晚（用户设计：图文音频交互一体；当前只有 caption 无图）
- 领取基线：`78dd8f344`（main）
- worktree / 分支：`D:/Vit_DAW_wt_lessonimg1` / `pc-lessonimg-1`
- 文件域（只准动这些）：
  - `agent/internal/chat/server.go`（**仅**新增图片端点与路由行）
  - `agent/internal/lessonimg/**`（新增：文档图片解析/路径守卫/含 MIME 判定）或并入 chat 新文件
  - `agent/webui/src/lesson/**`（TeachBodyCard 图片渲染 + api 封装 + 测试）
  - 对应 `*_test.go` / `*.test.tsx`
- **禁动**：`agent/internal/lessonrun/**`、`agent/internal/lessondoc/**`、`agent/webui/src/project/**`、内容 YAML、其他 worktree

## 目标

1. **端点**：`GET /agent/lesson/document/image?project_path=&project_uuid=&file=` 
   - 解析绑定（lessondoc.LoadBinding/ResolveAgentRoot）→ 文档目录 = binding.DocumentPath 的父目录；
   - `file` 必须是文档 `teach.images[].file` 里登记过、且清洗后仍在文档目录内的相对路径；
   - 仅允许 `.png/.jpg/.jpeg/.webp`；文件存在才 200，`Content-Type` 按扩展名；缺绑定/未登记/越界/非图片 → 4xx JSON（fail-honest，不泄漏绝对路径）。
2. **面板**：`TeachBodyCard` 渲染 `teach.images[]`：`<img>`（lazy、alt=caption、无图不占位）+ caption 小字；src 由新 api 函数拼端点 URL（用当前 LessonIdentity 的 projectPath/uuid）。
3. 图片不存在/端点失败：显示「图片未就绪（caption）」而不是破图 icon。

## 验收

- `cd agent && go build ./... && go test ./internal/chat -run 'LessonDocumentImage' -count=1` 全绿（覆盖：合法图 200+Content-Type、未绑定 4xx、越界 `../` 拒绝、未登记文件拒绝、非图片扩展拒绝）。
- `cd agent/webui && npx tsc --noEmit && npx vitest run src/lesson && npm run build` 全绿；新增测试：有 images 时渲染 img+caption、无 images 不渲染容器。
- 不启动真栈/浏览器。

## 停止条件

- 需要改 `lessondoc` 导出或 `lessonrun` → 停并回报最小改动建议（lessondoc 已导出 ReadDocument/Binding/DocumentPath，应够用）。
- 不另起端点命名风；跟随现有 `/agent/lesson/*` 风格与错误码映射。

## 回执（≤12 行）

基线/分支、端点与守卫要点、webui 渲染点、命令退出码、未做边界（如 真栈图片二进制未验）。

## 回执（执行侧自验；决策验收未做）

- 回执：执行子代理 lessonimg1；领取基线 0520523c5 / 分支 pc-lessonimg-1 / worktree D:/Vit_DAW_wt_lessonimg1；实现提交 037d74267。
- 端点：GET `/agent/lesson/document/image?project_path=&project_uuid=&file=`（server.go 仅新增 handler+路由+错误映射；解析/路径守卫/MIME 在新增 `agent/internal/lessonimg/lessonimg.go`，零写盘零内核）。
- 守卫与状态码：缺 path/uuid/file=400 invalid_input；未绑定=404 not_bound；文档不可读/结构不合法=404 document_unavailable；坏绑定=500 binding_unreadable；`../`/绝对路径/盘符=400 image_path_outside_document；未在文档 teach.images 登记=404 image_not_registered；非 png/jpg/jpeg/webp=415 unsupported_image_type；登记后文件缺失=404 image_missing；成功=200+按扩展名 Content-Type+字节（Cache-Control:no-store）。所有错误体不含绝对路径。
- 断言（chat LessonDocumentImage，7 tests PASS）：合法登记图 200+image/png+字节一致；未绑定 4xx 且无宿主路径；`../secret.png`、`source/pages/../../secret.png`、`/secret.png` 均拒；磁盘存在但未登记拒；登记 `.txt` 415；删登记图 404；POST 405、缺 file 400。
- 面板：`steps.tsx` 新增 `TeachImages`（`img loading="lazy" alt=caption` + caption 小字；onError→「图片未就绪（caption）」；无 images 整块不渲染）；`types.ts` 增 `TeachImage`/`TeachPayload.images?`；`lessonApi.ts` 增 `lessonDocumentImageURL(identity,file)`（apiPath 拼接）；`lesson.css` 增样式。URL 拼接放 lessonApi.ts 而非 lib/api.ts：卡面文件域限 `src/lesson/**`。
- webui 断言（teachImages.test.tsx 3 tests）：有 images 渲染 lazy img+caption+端点 src（project_path/uuid/file 均 URL 编码）；无 images 无 `[data-lesson-teach-images]`；dispatch error 后换「图片未就绪（caption）」且无 img。
- 自验：`cd agent && go build ./...` exit 0；`go test ./internal/chat -run 'LessonDocumentImage' -count=1` exit 0；另跑 `go test ./internal/lessonimg ./internal/lessondoc` exit 0。
- 自验：`cd agent/webui && npx tsc --noEmit` exit 0；`npx vitest run src/lesson` exit 0（7 文件 50 用例）；`npm run build` exit 0。
- 未做边界①（重要，需决策）：服务端 TeachPayload 当前不携带 images——`lessonrun.TeachBody`（teach_body.go:23）与 `lessondoc.TeachBodies()`（document.go:127-157）都不含图片字段，且两包在本卡禁动域；面板 `teach.images` 渲染通道已就绪但真栈暂无数据源。最小续卡改动（3 处小改、chat 装配零改）：lessonrun.TeachBody 增 `Images []{File,Caption}`、`teachPayloadFor` 合并、lessondoc.TeachBodies 从 `step.Teach.Images` 填充。
- 未做边界②：无真栈/浏览器/内核验证（卡面禁止）；未测图片二进制解码（只按扩展名判 MIME）；未设图片字节上限；未动 `agent/webui/src/lib/api.ts`、lessondoc、lessonrun、内容 YAML。
- 风险：端点每请求解析一次乐局文档（无缓存；文档级小）；若后续登记项用反斜杠/`./` 前缀，服务端同清洗后可命中；图片内容可变故禁缓存。

## 主管验收（2026-11-26 晚）

- 验收通过：端点守卫 7 例、面板渲染 3 例、越界/未登记/类型拒绝齐；主管补全 TeachBody→TeachBodies 图片管线后真栈亲证教材图加载（naturalWidth=904）+ 截图。
- 已合入 main；卡移入 done。
