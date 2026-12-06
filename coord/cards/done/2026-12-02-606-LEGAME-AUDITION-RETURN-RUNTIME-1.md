# 606 LEGAME-AUDITION-RETURN-RUNTIME-1（S3a）：实践后返听答题轨 MIDI（DAW 轨 + 乐器 + FX + transport）

- 发卡：lead（2026-12-02，架构主线 S3a）
- 依据：[583 S3](../runs/583-LEGAME-GENERIC-AUDIT-1/REPORT.md)；[584](../runs/584-LEGAME-AUDITION-MIDI-1/REPORT.md) §4；[604](../runs/604-LEGAME-AUDITION-AUDIO-RETURN-1/REPORT.md) §2.3 R1；S2 侧车已合入。
- 派发确认：已确认（用户「实践后把用户输入的 MIDI 返送回来」；按展后阶段全速）。
- 验收负责人：lead；真栈/耳听由 lead 跑。
- 优先级：**P0（第一用户可见架构结果）** / 依赖 S1/S2（已合入）。
- owner：`auditionrt606`（实现子代理；worktree `D:/Vit_DAW_wt_auditionrt606`，分支 `pc-legame-audition-606`，基线 `fa1a629e6`）。

## 目标（R1 最小闭环）

学生在一节实践步**写入答题轨**后，点「听听我写的」：

1. 课程线按 `Engine.AnswerClip(step_id)` 定位答题轨/片段/窗口（不猜，找不到就如实“还没有内容”）。
2. 在该答题轨上挂中性键盘（Surge XT + soft-keys 10 参，写后读回 |Δ|≤1e-3）；可选挂一个 FX（如 Pro-R）。
3. 按 `answer_window` 拍→秒（复用 `lessonpreset` 的 tempo/loop 口径；End=0 开窗用 clip 长度定尾），`transport_set_loop`→`seek`→`play`。
4. `stop` 后改一个音（`apply_midi_note_patch`）→ `get_midi_clip_notes` 重读（音符变化）→ 再 `play`。
5. **全程零 `start_render`、零 `audition.play_material`**；wav 只作可选的测量/导出，不在产品路径。

同时为通用线留接口：`auditionnode` 接收“已解析的源”（track/clip/秒窗），不 import lessonrun；S5 设计源化时由侧车 `answer_track` 适配。

## 交付

1. **`agent/internal/auditionnode/`（新包，纯 runtime）**
   - 类型：`Source{TrackID, ClipID, StartSeconds, EndSeconds, Loop}`、`Instrument{PluginID/Needle, Params}`、`FXChain{Slots}`、`PlayOptions`。
   - `Player`：`EnsureInstrument`（rack 路径 `rack_add_node` + `set_plugin_param` + 读回）、`MountFX`、`Play/Stop/SwitchFX/Observe`；发送缝 `SendFunc`；错误 fail-honest（无轨/无 clip/插件未就绪/未静音未知）。
   - 单测：假 send 断言命令序列/回执/参数读回/无 render/无 play_material。
2. **chat 端点**：`POST /agent/legame/audition/{answer,stop,switch_fx,status}`（legame 名；lesson 别名一轮可选）。
   - `answer`：body identity + step_id → `Engine.AnswerClip` → 秒窗 → `auditionnode` 播放；回执含 track_id/clip_id/plugin_id/is_playing/position；失败码中文可读。
   - `stop/status`：幂等；`switch_fx`：停播→换尾部 FX→再播（rack 删节点未证时退化“停播换 FX 再播”，回执写明）。
   - **顺带修** `chat/edu_jam_chat.go:1699→1725` 自递归（回退到正确的加载函数，加测试）。
3. **webui**：实践步在「写入内核/提交」附近加「听听我写的」按钮；调用端点；显示播放/停止/失败原因；未写入/无 clip 时禁用并说明；不渲染 wav、不新增课程专用字段。api 客户端 + vitest + e2e mock 路由。
4. **真栈探针**：`scripts/audition_answer_smoke.py` + `scripts/run_audition_answer_smoke.ps1`（kernel+agent berth；照 527/513 纪律：新 run 目录、recents 快照还原、lease 登记；断言 R1 步 1–5 + RTLEVEL 非静音 + 日志零 `start_render`/零 `play_material`）。**由 lead 跑**，执行侧不得启栈。

## 文件域

- `agent/internal/auditionnode/`（新）
- `agent/internal/chat/{server.go,lesson_audition*.go,edu_jam_chat.go}` + 测试
- `agent/webui/src/lesson/{steps.tsx,lessonApi.ts}`、`agent/webui/e2e/` mock/断言 + 单测
- `scripts/audition_answer_smoke.py`、`scripts/run_audition_answer_smoke.ps1`
- `coord/runs/606-LEGAME-AUDITION-RETURN-RUNTIME-1/`
- **不改内核/C++、不改 scoreworkbench 编辑器、不改课程文档/题库、不接设计源编译（S2 已做）**。

## 自动门

- 先红后绿：Go 单测（auditionnode 命令序列/回执/无 render；chat 端点/AnswerClip 无 clip/失败码；递归测试）。
- `go build ./...`；`go test ./internal/auditionnode ./internal/chat -count=1`；`go vet -unsafeptr=false` 两包。
- webui：`npm run test`；`npm run build`；既有五条乐局 e2e + 新按钮 e2e（端口与在用线错峰）。
- 不弱化既有断言；新 e2e 断言“按钮存在/禁用说明/播放回执/零 wav 请求”。

## 停止条件

- 需要新内核命令/改 C++；`AnswerClip` 无法解析答题轨；rack 挂乐器/loop 播放有硬阻断；webui 必须改课程文档/编辑器才能挂按钮；测试必须弱化 → 停手上报（附锚点/日志）。

## 端测边界

零栈单测 + mock e2e；真栈 R1 由 lead 按探针跑（kernel+agent，不开 Godot 也可）；“声音随改音变化”的听感由 lead/用户耳听，自动断言只能证音符变+非静音。

## 领取 / 回执 / 验收

- 领取：2026-12-02 21:52（UTC+8）；基线 `2c744d7e7`（工作树领取时干净）；owner `auditionrt606`
  （DSH 实现子代理 / PC）；分支 `pc-legame-audition-606`；worktree `D:/Vit_DAW_wt_auditionrt606`；
  任务板 `task-17`。
- 回执（完整证据 `coord/runs/606-LEGAME-AUDITION-RETURN-RUNTIME-1/README.md`）：
  - commit：`0468d3ad5`（分支 `pc-legame-audition-606`，基线 `2c744d7e7`）；本卡回执/归档 commit 紧随其后。
  - 命令序列（单测/端点测试钉死；真栈探针复证）：`get_project_state`(tempo) → `rack_add_node`
    (答题轨 Surge XT) → `set_plugin_param`×10（confirmed + actual 读回 |Δ|≤1e-3）→
    `transport_set_loop`→`seek`→`play`（AnswerClip 窗口拍→秒；End=0 用 clip 长度定尾）→
    `stop`→`transport_clear_loop`；switch_fx=停播→delete_plugin→rack_add_node→seek→play（删节点不可用
    则降级保留旧 FX + 回执 degraded）；改音=apply_midi_note_patch→get_midi_clip_notes 重读→再播。
    全程零 `start_render`、零 `audition.play_material`。
  - 回执面：`POST /agent/legame/audition/answer` 返回 track_id/clip_id/plugin_id/window_beats/
    window_seconds/tempo_bpm/params_verified=10/is_playing/position_seconds/commands/
    produces_audio_asset=false；无 clip=409「这一步还没有写入内容」；stop/status 幂等；状态按
    project_uuid+step_id 隔离。
  - 端到端：webui 实践步「听听我写的」按钮（未写入/无片段禁用+中文说明；播放/停止/失败态；不渲染 wav）
    + `PracticeAuditionButton.test.tsx` 4 例；新 e2e `lesson-audition-return.e2e.mjs`（scenario
    lesson-audition-return + no_clip 控制腿；5 断言 + 零 wav 请求账 + 3 截图）；mock 路由见
    `e2e/mockAgentServer.mjs`（`POST /__e2e/audition/no_clip` 控制）。
  - 顺带修复：`chat/edu_jam_chat.go:1699→1725` 自递归（普通工程 legacy 卡装载栈溢出崩溃）→ 回退
    `loadEduJamLevelCard(level_id)`；回归测试 `edu_jam_card_recursion_test.go`（红证=stack overflow，
    见 evidence `red-recursion.log`）。
  - 真栈探针（lead 执行；执行侧不启栈）：`scripts/audition_answer_smoke.py` +
    `scripts/run_audition_answer_smoke.ps1`——R1-1 answer_clip / R1-2 answer(10 参+秒窗+播放) /
    R1-3 内核 `VIT309_RTLEVEL` 非静音（缺失=失败）/ R1-4 改音重读再播 / R1-5 agent 日志启动后追加段
    零 start_render/零 play_material；ps1 未授权 exit 3、recents 快照+强制还原 sha256 亲证、
    -RuntimeOwner/-StackLeaseRef lease 记录、每次新 run 目录。
  - 命令 exit code：`go build ./...` **0**；`go test ./internal/auditionnode ./internal/chat -count=1`
    **0**（auditionnode ~0.4s / chat 全包 ~155s）；`go vet -unsafeptr=false` 两包 **0**；
    `npm run test` **0**（143 files / 1560 tests）；`npm run build` **0**；五条既有乐局 e2e
    （lesson-journey/lesson-conversation/-practice/-final/-closing，端口错峰串行）**全 0**；
    新 e2e `node e2e/lesson-audition-return.e2e.mjs`（E2E_MOCK_PORT=7881）**0**。
  - 未做/风险：只做 R1，不做 A1 音频材料（S3b 另卡）；不接 S2 侧车（课程线 AnswerClip；通用线 S5）；
    不改内核/C++/scoreworkbench/课程文档/题库；真栈 R1 未跑（执行侧不启栈，由 lead 按探针跑）→
    听感/RTLEVEL 真值/rack 节点可删性待 lead 真栈确认；`switch_fx` 删节点不可用时为降级路径
    （旧 FX 保留+追加，回执如实披露）；未提交 `dist`/`node_modules`/e2e run 工件。
- 验收：**PASS**（lead，2026-12-02；零栈 + 真栈 R1）。裁定见 [2026-12-02-606-LEGAME-AUDITION-RETURN-RUNTIME-1-pass.md](../../rulings/2026-12-02-606-LEGAME-AUDITION-RETURN-RUNTIME-1-pass.md)。真栈证据见 [STACK2-RESULT.md](../../runs/2026-12-02-repair-stack2/STACK2-RESULT.md)：AnswerClip 1007/1020/[8,16]→Surge 1025+10 参→loop/play→RTLEVEL −18.58/−22.42 dB→改音重读→再播；零 render/零 play_material；“听听我写的”按钮现场已截。

