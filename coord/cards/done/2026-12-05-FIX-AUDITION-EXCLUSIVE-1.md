# FIX-AUDITION-EXCLUSIVE-1：第二个试听与第一个 clip 叠加（两套播放路径互不停）

- 发卡：lead（DSH 决策会话）/ 2026-12-05 凌晨 gate 后
- 优先级：**P0**（课程试听面错误，用户明确报告）
- 来源：用户手测 2026-12-05 01:39；gate 报告 §2
- 验收负责人：lead（真栈 RTLEVEL 按轨 + 用户耳听）

## 现象

第一个问题试听正常；第二个试听播放时，第一个试听的 clip 仍在**叠加播放**，同时节拍器在响。

## 现状锚点

- 课程试听：`agent/internal/chat/lesson_audition_course.go`（`POST /agent/lesson/audition/play_ref`）——有「停掉其它 ref」循环，但只遍历 `courseAuditions` 且只处理 `IsPlaying=true` 的状态。
- 题目材料试听：`agent/webui/src/lesson/questions.tsx` → `audioPlayer/MaterialAudition.tsx` → `lessonMaterialAudition`（legacy `/agent/lesson/audition/material` 面）——与课程 `play_ref` 是**两套播放路径**，互不知道对方在响。
- 节拍器：`step.click_enabled`（s2–s11 = true，用户裁定表保留），材料试听期间是否该响需明确。

## 复现（执行侧先做，不改代码）

1. 起真栈（kernel+agent，可不开 Godot）→ 新建乐局（设计源）→ 进 s2。
2. 播放题目材料 A → 播放题目材料 B（或先课程试听再题目试听，覆盖两条交叉顺序）。
3. 抓：`/agent/lesson/audition/*` 请求序列、`/agent/ui/state` 轨表、内核 RTLEVEL 按轨、`courseAuditions` 状态（日志/回执）。
4. 断言当前时刻**只有一条材料轨非静音**；记录实际响的轨与请求。

## 修复口径（倾向组合，最终实现可调整）

1. **统一独占**：所有材料/题目试听走同一独占路径（优先 `play_ref`；legacy `audition/material` 端点也要停课程 ref，反之亦然），保证「最后激活者赢」。
2. **轨级互斥**：播放前 solo 当前 `材料试听·<ref>` 轨、mute 其它 `材料试听·*` 轨（与课程试听的 track 命名同源）；停止时恢复。
3. **节拍器**：材料试听期间按 step `click_enabled` 决定（若要静音 click，明确写下口径并告知用户，不擅改用户裁定）。
4. 不做「位置错开」式规避（会改变乐局内容/位置）；若确实需要，先停上报。

## 文件域

- 改：`agent/internal/chat/lesson_audition_course.go`、`agent/internal/chat/legame_audition_material.go`（legacy 端点互停）、必要时 `auditionnode` 播放口；webui 仅在需要统一路由时改 `questions.tsx`/`MaterialAudition.tsx`。
- 新增：`coord/runs/FIX-AUDITION-EXCLUSIVE-1/`。
- 不改：课程内容、设计源、判分、内核（若需内核 mute/solo 命令先停上报）。

## 验收

- 零栈：单测覆盖「A 在响时请求 B → A 停、B 播」与反向（legacy↔course），两条路径互停；已有 620 装置测试不回归。
- 真栈：复现步骤 exit 0；RTLEVEL 证明同一时刻仅一条材料轨非静音；stop_ref 后全静音。
- 用户耳听：连续点两个试听不叠加。

## 停止条件

- 需要改内核命令面（如缺 mute/solo 原子命令）→ 停，出证据。
- 两套端点语义冲突到无法统一（例如 legacy 被其它产品面依赖）→ 停，列兼容面。

## 领取 / 回执

- 领取：2026-12-05 12:2x（lead 代登记；用户 12:07 确认「A. 三线全做」）
- owner：`fixaudition`（线 C）/ 机器 PC / worktree `D:/Vit_DAW_wt_fixaudition` / 分支 `pc-fix-audition`
- 同 worktree 顺序：本卡 → Q-RHYTHM-DRUM-TIMBRE-1
- 基线：`3d03e075d`（main 领取前 HEAD）；领取提交 = 本轮簿记提交
- 状态：**执行完成，已合入；真栈待 lead 窗**

## 验收（lead，2026-12-05 13:0x）

- 合入 main：`5ee5a82d3`（执行侧 `fe6f66993`）。
- lead 零栈门禁：`go build ./...` 0、`go test ./... -count=1` 0；webui 1576 通过 + build 0（同上 canvas 隔离）。
- 真栈（2026-12-05 13:0x，620/612 腿，run `run_20261205_130042`）：5 refs 顺序 play/status/stop 全 PASS、RTLEVEL 非静音、零 wav 面——课程 ref 路径与轨静音代码在真栈被执行。
- **真栈跨路径状态核对（2026-12-05 13:44，product stack，lead 亲跑）**：legacy 材料（track 1007）↔ 课程 `rhythm-even`（track 1016）**双向 PASS**——legacy→course：kernel `get_project_state` 1007 **mute=true**、1016 **mute=false**，legacy `is_playing=false`；course→legacy：1016 **mute=true**、1007 **mute=false**，course `status=stopped`。证据 `coord/runs/2026-12-05-lead-gate/exclusivity-crosspath.txt`。**RTLEVEL 未测**（产品栈 kernel 未设 `VIT309_RTLEVEL=1`）；kernel 权威静音态 + transport stop + session 状态证明音频路径，用户耳听终验。注：`ui/state` 投影 mute 字段有滞后（首次采样两轨均 true），kernel 为准。
- 耳听：用户复测五条时确认（第二试听不叠第一 clip）。
- **稳定性/静态（2026-12-05 14:2x）**：8 个 `TestAuditionExclusive*` **×10** + `internal/auditionnode` **×10** exit 0；`go vet` 五包 0。`-race` 不可用（`CGO_ENABLED=0`、gcc missing）；状态 map 独立 mutex、无嵌套锁；跨请求停/起无全局事务锁（UI 串行），登记边界。
- 边界：节拍器未改（仍按 step.click_enabled 响；用户手测提到「节拍器在响」，是否在材料试听期间静音需用户另裁）；`restoreAuditionTrackAudibility` 会把所有试听轨解除静音（若用户曾手动静音某试听轨会被恢复）；两条并发 play 的全局原子性未加事务锁（UI 串行调用）。
