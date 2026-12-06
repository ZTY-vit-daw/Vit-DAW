# 裁定：537 LEGAME-PERSONA-1 — 零栈腿 pass（2026-11-28 20:0x，lead；真栈腿与手测未做）

- 合入：main `f940316e9`（`--no-ff`，分支 `pc-legame-persona-1` @ `8834f965f`）。19 文件，+2667 / −33。含 D6-B S0（`lesson-conversation` e2e 279 行陈旧断言改为「要点列表不呈现」，验收门脚本在 main 上恢复绿）。
- 主管复跑两轮全绿（worktree，返工前 `cd5b834cf`、返工后 `8834f965f`）：`go build ./...`、`go vet`（chat / contextruntime / agentloop）、`go test` 同三包、vitest 1268 / 1268、`npm run build`、e2e `lesson-conversation`（18779）与 `lesson-conversation-practice`（18780）。主检出合入后复验：build / vet / 三包 / vitest（见 run 记录）。
- 机械核对：文件域全在卡面范围（返工经主管扩域 `agent/internal/contextruntime/context.go`、`agent/internal/agentloop/helpers.go`、`agent/internal/chat/goalrunner_chat.go` 各一处加法）；未碰 `lessonrun`、判分、catalog、前端默认开关与 fallback 接缝。既有断言改动三处（e2e 初始圆点「总数=1」→「节点点=1、测验点=0」；相位等待点；S0 要点断言）均为对齐已合入行为，渐进披露保证保留；vitest 既有用例零删改（复核项 9）。
- 返工两项必修均已修：① 跳过用已收集信息收口（`completed_via:"skip"`，additive）；② 画像到达真实循环路径（contextruntime 投影 + agentloop 孪生 + `runAgentLoopChat` 入口注入），披露测试先红后绿（`coord/runs/LEGAME-PERSONA-1/rework/r2-disclosure-RED.txt`）。新增持久化字段均有旧状态缺省语义与往返测试。
- 带注接受：挂载 effect 重跑无同级 start 守卫（既有姿态，服务端幂等兜底）；`VIT_LESSON_PERSONA_LLM` 默认关，演示需显式设。
- 后续：真栈腿（装置扩展、真模型 3 条对话、`VIT_AGENT_PROMPT_RENDER_PATH` 抓请求存证）与用户手测三条待做；工具面 / 纪律段的缺口由 540 修，两张卡在 `goalrunner_chat.go` 入口相邻行，540 合入时由 lead 处理。
- 过程更正：归档 539 卡时路径限定提交漏了删除路径（`c0a40fb72`），致 doing/ 与 done/ 新旧两份并存并阻塞本次合并；已以 `e8b8e1ff0` 补提交删除。教训：`git mv` 后的提交必须带删除路径或不用路径限定。
