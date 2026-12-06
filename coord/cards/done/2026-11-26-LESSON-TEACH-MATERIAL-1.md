# 530 LESSON-TEACH-MATERIAL-1（520 尾工 teach 腿补卡 / A3·S1）：teach 相位材料卡全链（Go additive + 资产 + webui，零栈）
- 发卡：GLM 主管决策流（ZCode PC，早窗会话）/ 2026-11-26
- 派发确认：已确认——526 goal 2 停止报告（E2 回执 teach 相位零材料+ref→wav 映射未定，锚点主管亲核属实：engine.go:493-497 仅 Main 相位附载荷、course.go 无 teach 材料字段）；验收清单 A3（谱例在 agent 窗口展示与试听）/S1（开场讲解带材料）；520 契约 teach 相位材料卡。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P1 / 零栈约 4 小时 / **前置 526 合入**（lesson/ 与 e2e 域重叠）。
- 目标（三段）：
  1. **Go additive（lessonrun+lessonbank）**：
     - E2 enter_step 在 `KindKnowledge && Phase==teach` 时附 **瘦身 teach 载荷**＝`{materials:[…]}`——只取主用题（MainQuestionID）payloadOf 的 materials 切片，**不带 question/choices/answer/click_ordinals**（P5 红线：答案面不得在 teach 相到达客户端；新增独立 TeachPayload 形状，不复用整只 QuestionPayload）。
     - `lessonbank/payload.go` PayloadMaterial 增可选 `audio_file_path`：由材料音频 manifest 解析（见目标 2）；ref 无映射=字段缺席（fail-honest，面板显示试听不可用）。manifest 路径解析沿 516 的 env+缺省锚定先例（env `VIT_LESSON_MATERIAL_WAV_MANIFEST` 缺省指向 assets/wav/material-wav-manifest.json，存在性门控）。
     - 测试：teach 载荷形状（materials 在场+answer 面零出现——负例断言）、audio_file_path 解析在场/缺席两态、既有 511/519 测试零回退。
  2. **资产落位（内容操作）**：`coord/runs/LESSON-RENDER-MATERIALS-1/LISTENING/` 的 19 枚 wav（P1 用户听核 19/19 通过稿）复制到 `coord/lesson-designs/music-creation-unit2/assets/wav/`，产 manifest（ref→{file, sha256, duration_seconds}）；sha256 与 513 `HASH-MANIFEST.json` 交叉核对（逐枚，不匹配=停止报告）。~30MB 一次性别入库（主管裁定：产品运行时材料；用户可在此后任一 gate 否决移位）。
  3. **webui（lesson/ 域）**：teach 卡挂材料卡——谱面只读渲染（`material_score` 端点既有+renderScoreInto 先例）+ MaterialAudition（518 缝；`audio_file_path` 在场才挂试听位，缺席=「试听未就绪」如实披露）；e2e：lesson-journey teach 相位材料卡断言（在场可读+可听 mock 两态）+ lessonMockScript 剧本 + mockAgentServer additive（lesson scenario 启用 audition 路由——526 已合入后此域空闲）。
- 文件域：`agent/internal/lessonrun/`、`agent/internal/lessonbank/payload.go`（+测试）、`coord/lesson-designs/music-creation-unit2/assets/wav/`（新）、`agent/webui/src/lesson/*`、`agent/webui/e2e/lesson-journey.e2e.mjs`、`lessonMockScript.mjs`、`mockAgentServer.mjs`、`coord/runs/LESSON-TEACH-MATERIAL-1/`。禁：beatPad/*、内核、chat/server.go（527 第二步在飞时避撞——若同窗须串行）。
- 验收标准：`go build ./...`、`go vet ./internal/lessonrun ./internal/lessonbank`、`go test ./internal/lessonrun ./internal/lessonbank ./internal/chat -count=1` 全 0 + `npm run test`、`npm run build`、`npm run test:e2e` 全 0；回执 ≤15 行（teach 载荷锚点、manifest 校验结果、e2e 断言数、覆盖边界声明）。
- 停止条件：materials 切片与 payloadOf 形状不合需改 lessonbank 语义 → 停下报告；manifest 与 513 哈希不匹配 → 停下报告；mockAgentServer 的 scenario 门结构撑不起 lesson+audition 并启 → 停下报告。
- 真栈断言（材料谱面真数据+试听真出声）→ E-2 真栈窗；本卡零栈。
- 领取：候 526 合入后派（flash；lessonpanel/lessonrun 产线均可续）。

## 回执（lessonpanel526 续任，2026-11-26）

- 完成：worktree `D:/Vit_DAW_wt_pc530` / `pc530-teachmat`，commit `4748a615`（基线 main `a4742138`；33 文件，未 push）。
- **teach 载荷锚点**：`lessonrun/engine.go` EnterReceipt.Teach（独立 TeachPayload{materials}）——work/review 分支 `Phase==teach` 时附主用题 materials 切片（engine.go teachPayloadFor→payloadOf(MainQuestionID)）；P5 负例断言=回执 JSON 答案面键闭集（question_id/prompt/options/answer/click_ordinals/hint/highlight_ordinals/phrase_only）零出现（engine_teach_test.go 8 条，含 main 相退场/重放幂等/review 只读/未绑定+bank 未就绪防御 nil/env→manifest→teach 全链 audio_file_path）。
- **manifest 校验结果**：19 枚 wav 复制自 LISTENING，逐枚 sha256 三源交叉核对（磁盘 vs 513 渲染 run2 18 枚+run3 补渲 1 枚 vs HASH-MANIFEST 在卷 1 枚）**19/19 全一致**；manifest 27 键=19 wav+8 个 bank ref 别名（catalog supersedes 链）；rhythm-even 无渲染 wav→字段缺席（fail-honest）。注意：513 HASH-MANIFEST.json 仅 1/19 在卷（单枚补渲覆写缺陷，513 SHEET 已记），其余以 run 报告 recorded sha256 为权威——零不匹配，未触发停止条件。核对表 coord/runs/LESSON-TEACH-MATERIAL-1/wav-manifest-verification.json。lessonbank 侧：PayloadMaterial.audio_file_path+manifest 缝（env `VIT_LESSON_MATERIAL_WAV_MANIFEST`/缺省锚 assets/wav/material-wav-manifest.json，516 先例存在性门控）+LoadedBank.WavAudio（bank.go 一行结构位，超出卡面单文件清单，特此申报）+BuildPayload 挂载（payload_wav_test.go 5 条）。
- **e2e 断言数**：lesson-journey 章节 9 s3 teach 增 8 条（材料卡区/甲试听就绪/甲只读谱面 SVG 可读/乙缺席态/乙「试听未就绪」披露/**答案面零到达 P5 负例（选项+提交面计数=0）**/播放态 play_material 面通/停止态显式收敛）；全卷 13 章节、8 场景全 PASS。
- 验收：`go build ./...`=0、`go vet lessonrun lessonbank`=0、`go test lessonrun+lessonbank+chat -count=1`=0；`npm run test`=1171 全过/`build`/`test:e2e`=8/8，全 0（零栈）。
- 渲染面覆盖边界声明：teach 材料卡为新增呈现面（steps.tsx+css）——由 e2e 章节 9 浏览器级 DOM 断言覆盖（Chromium headless 真渲染）；MaterialAudition 真出声属内核 audition 面，本卡断言到 mock 播放/停止状态收敛为止，真栈出声与真材料谱面留 E-2 真栈窗（卡面预告）。mockAgentServer 轮询上限放宽（2→8）仅 lesson 场景，518 场景零改动。
- 域内申报：bank.go 的 LoadedBank.WavAudio 一行字段与 assets/wav/.gitignore（豁免根 `*.wav` 规则以落主管入库裁定）为两处必要微扩，均在本卡资产/结构意图内。

## 验收（主管，2026-11-26 午前）

**PASS，合入 main `38eb0137`**（执行 `4748a615`，33 文件含 19 wav+manifest）。主管复跑 Go 四包（chat 126.7s ok）+ vitest 1171 + build + e2e 8/8 全 0；TeachPayload 瘦身形状亲审（P5 答案面闭集负例）。自决点全采纳：资产目录内置负向 .gitignore（入库裁定自文档化）、18 枚以 513 run 报告 sha256 为权威核对（HASH-MANIFEST 仅 1/19 在卷系 513 覆写缺陷已披露）、rhythm-even 诚实缺席。真栈听感（材料谱面真数据+试听真出声）→ 532 E-2 窗。
