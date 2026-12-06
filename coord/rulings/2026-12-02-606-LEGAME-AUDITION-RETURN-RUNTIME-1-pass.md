# 606 LEGAME-AUDITION-RETURN-RUNTIME-1（S3a）验收裁定

- 日期：2026-12-02
- 卡：[606](../cards/done/2026-12-02-606-LEGAME-AUDITION-RETURN-RUNTIME-1.md)
- 执行：`legamefmt603`；分支 `pc-legame-audition-606`；实现 `b9aed332c` + 卡 `47f1fc022`
- 合入：main `b9aed332c` / `47f1fc022`
- 验收：**PASS（零栈 + 真栈 R1）**

## 一、改动复核

- `agent/internal/auditionnode/`：纯 runtime `Player`（EnsureInstrument/MountFX/Play/Stop/SwitchFX/Observe；`SendFunc`；不 import lessonrun）；假 send 单测钉命令序列。
- chat `/agent/legame/audition/{answer,stop,status,switch_fx}`：`AnswerClip(step_id)` 定位 → 拍→秒 → `transport_set_loop`/`seek`/`play`；中文失败码；状态隔离。
- webui 实践步「听听我写的」：未写入禁用+说明、播放/停止/失败；`PracticeAuditionButton` 4 例单测 + 新 e2e 5 断言（含 no_clip 控制腿）。
- 顺带修 `chat/edu_jam_chat.go:1699→1725` 自递归：红证 fatal stack overflow → 回退 `loadEduJamLevelCard`；`edu_jam_card_recursion_test.go`。
- 探针 `scripts/audition_answer_smoke.py` + `run_audition_answer_smoke.ps1`：R1-1..R1-5 + RTLEVEL + 零 wav 面 + recents 快照/还原 + 未授权 exit 3。

## 二、零栈门禁（lead 独立）

| 命令 | 结果 |
|---|---|
| `go build ./...` | **0** |
| `go test ./internal/auditionnode ./internal/chat -count=1` | **0**（auditionnode ~0.4s；chat ~155s） |
| `go vet -unsafeptr=false` 两包 | **0** |
| `npm run test` | **0**（143 files / 1560 tests） |
| `npm run build` | **0** |
| 五条既有乐局 e2e（端口错峰串行） | **全 0** |
| 新 e2e `lesson-audition-return.e2e.mjs`（18935） | **0**（5 断言：播放/停止/零 wav/禁用说明/无 clip 控制腿） |

## 三、真栈 R1（lead 亲跑，REPAIR-STACK-2）

- 证据：[STACK2-RESULT.md](../runs/2026-12-02-repair-stack2/STACK2-RESULT.md)；工件 `coord/runs/606-LEGAME-AUDITION-RETURN-RUNTIME-1/stack-run_20261202_2244/`；探针 exit 0。
- AnswerClip track 1007「答题一」/clip 1020/window [8,16] beats（88 bpm → 5.4545–10.9091 s）。
- `/agent/legame/audition/answer` 200：Surge plugin 1025、`params_verified=10`、`is_playing=true`、`produces_audio_asset=false`、命令 `transport_set_loop/seek/play`。
- 内核 `VIT309_RTLEVEL`：答题一 −18.58/−22.42 dB（首播/改音后重播）；其它轨 −100 dB；threshold −60。
- `apply_midi_note_patch` 改音 → `get_midi_clip_notes` 重读变化 → 再播 `is_playing=true`。
- agent 日志零 `start_render`/零 `audition.play_material`；请求账无 wav 路径。
- UI：实践步「听听我写的」按钮在场（1 个）；截图 `coord/runs/2026-12-02-repair-stack2/stack/practice-audition-button.png`。
- 拆栈/还原：进程全停、端口全 free；recents/Settings/default_project 哈希回到 `0D8F…`/`72F0…`/`2F08…`。

## 四、边界

- 本卡只做 R1（课程线 answer_track 返听）；**A1 音频材料、MIDI/音频通用材料试听、通用侧车运行时未做**（S3b/S5）。
- 出声自动断言=RTLEVEL 非静音 + 音符变化；音色/音乐性耳听留用户/lead。
- `switch_fx` 本窗未跑；rack 内删节点不可用时走降级（旧 FX 保留+追加，回执如实披露）。
- 探针健康检查 `/health` 与 ps1 BOM 的修正属脚本面（`daf5bce8d`/`ec8babde7`/`893867403`），不影响产品。
- 零栈门禁未覆盖真栈插件加载稳定性；单次真栈 exit 0 只证一条成功路径。

## 五、后续

- **S3b**：A1 音频材料（原曲→DAW 音频轨+FX）与 MIDI 材料试听；FX 切换/开关；复用 `auditionnode`。
- **S4**：淘汰课程 wav 试听调用点；成曲两版同轨切链/A-B；真栈耳听。
- **S5/S6**：unit2 设计源化；`DefaultCourse`/8 kind/四判定器退场；侧车 answer_track 适配。
- 本卡关闭；不改 603/605 的口径。
