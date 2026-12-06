# 裁定：542 LESSON-CONTEXT-PROJECTION-1 — pass（2026-11-28 晚窗，lead）

- 合入：main `313f71bde`（分支 `pc-lesson-chat-wire-2` @ `bc126bcee`）。
- 内容：`projectLessonContext` 增补有界投影——`node.kind` / `node.phase`、`teach{points,text,listening_focus,common_mistakes,check_question}`、`latest_result`（不注入正确答案与题库原文）；`session_tools` 不进模型可见面；非乐局轮逐字节不变；缺新键的旧载荷往返不变。
- 主管复跑全绿（`bc126bcee`：go build / vet / chat·agentloop·contextruntime）。抽审：非测试代码仅改一段注释，其余全为加法；上限常量明确（讲稿正文 1200 字、列表 8 条、回执理由 3 条各 200 字）。
- 披露测试先红后绿（红态复现真栈「node 只有 id」的形态）；docs 无该 schema 登记处，按卡面只落代码注释。
- 真栈证据：535 复验轮 3 起模型请求带讲稿与作答回执（轮 4 的回复可看出讲稿内容进入模型）。证据 `D:/Vit_DAW_wt_lessonwire2/coord/runs/542-LESSON-CONTEXT-PROJECTION-1/`。
