# 608 LEGAME-AUDITION-COURSE-WIRING-1（S4）：课程材料试听切 DAW MIDI/audio runtime，淘汰课程 wav 调用

- 发卡：lead（2026-12-02，架构主线 S4）
- 依据：[607 S3b PASS](2026-12-02-607-LEGAME-AUDITION-MATERIAL-RUNTIME-1-pass.md)；[584](../runs/584-LEGAME-AUDITION-MIDI-1/REPORT.md) §1；[604](../runs/604-LEGAME-AUDITION-AUDIO-RETURN-1/REPORT.md) §1；用户：材料不止 MIDI，音频也是正式材料；课程试听不能再用 wav 捷径。
- 派发确认：已确认（按展后阶段全速；S4 为课程可见切换）。
- 验收负责人：lead；真栈由 lead 跑。
- 优先级：**P0 架构 S4** / 依赖 S3b（已合入）。
- owner：`legamefmt603`（同线续任；worktree `D:/Vit_DAW_wt_auditionwire608`，分支 `pc-legame-wire-608`，基线 `773813b5d`）。

## 目标

把**课程线的材料试听**接到 S3b 的 `auditionnode` runtime，课程 UI 不再调 wav `audition.play_material`：

1. **ref→材料源**：在 `lessonbank`/课程材料层解析每个试听 ref 的**真实源文件**——优先 `assets/midi/<ref>.mid`（或既有 ref→MIDI 映射），无 MIDI 时用音频源（audio_clip）；保留窗口（bars/秒）与 ref 语义；缺源 fail-honest。
2. **课程适配端点**：新增 `POST /agent/lesson/audition/play_ref`（legame 名可 `/agent/legame/audition/course` 别名）body：`ref/window/context`（teach/practice/reference/versions）；服务端构造 `auditionnode.MaterialTrackSpec`（material_audio 或 material_midi）→装配轨/乐器/FX→loop/seek/play；`stop/status` 按 ref 键隔离；**不写临时侧车、不渲染 wav**。
3. **前端切换**：`MaterialAudition`/`lessonMaterialAudition.ts` 从 `/agent/lesson/audition/{play,stop,status}_material` 切到新端点；保留现有窗口/三态/失败披露；讲稿/题面/参照/成曲入口共用；删除课程 UI 对 wav 端点的调用（端点保留 legacy，不再被课程路径使用）。
4. **成曲两版**：先不强行改 render；但课程 UI 的试听入口不再走 wav；s19 仍可作对照，S4b 再切同轨 A/B。
5. **真栈验收（lead）**：s14 讲解/题面材料「试听」→ DAW 轨 + Surge + loop/play；RTLEVEL 非静音；零 `start_render`/零 `audition.play_material`；rhythm 材料（GM37）至少一条；截图。
6. **回归**：S3a/S3b 的端点/测试不弱化；课程 e2e 的材料试听用例改为新端点断言（不再断言 wav）。

## 文件域

- `agent/internal/lessonbank/`（ref→MIDI/audio 源解析；catalog/manifest 读取）
- `agent/internal/lessonrun/`（材料载荷/窗口；只小改）
- `agent/internal/chat/{server.go,material_audition.go,lesson_audition_course*.go}` + 测试
- `agent/webui/src/audioPlayer/`、`agent/webui/src/lesson/lessonMaterialAudition.ts`、`steps.tsx`/`questions.tsx` 调用点、e2e/mock
- `coord/runs/608-.../`
- **不改**课程文档/题库语义/scoreworkbench/内核/C++；不做 S5 设计源化/DefaultCourse 退场。

## 停止条件

- 课程 ref 无法解析到 MIDI/音频源（须先补材料映射卡）；需要改课程文档/题库语义；需要内核新命令；必须弱化既有断言 → 停手上报。

## 端测边界

零栈 Go/webui 测试 + 真栈试听（lead）；耳听音色/音乐性留用户；S4b（成曲两版同轨切链）另卡。

## 领取 / 回执 / 验收

- 领取：2026-12-02 22:50（UTC+8）；基线 `8aa07faf8`（工作树领取时干净）；owner `legamefmt603`
  （S1/S2/S3a/S3b 同线续任 / DSH 实现子代理，PC）；分支 `pc-legame-wire-608`；
  worktree `D:/Vit_DAW_wt_auditionwire608`；任务板 `task-19`。
- 回执（完整证据 `coord/runs/608-LEGAME-AUDITION-COURSE-WIRING-1/README.md`）：
  - commit：`e38e13181`（分支 `pc-legame-wire-608`，基线 `8aa07faf8`）；本卡回执/归档 commit 紧随其后。
  - ref→源覆盖：`lessonbank.LoadMaterialMIDI`（catalog `items[].file`=assets/midi/*.mid；v1 沿
    `superseded_by` 取现役条目，不回流缺陷 v1）+ `ResolveCourseAuditionSource`：
    **①MIDI 优先 ②`assets/midi/<ref>.mid` 直接命名回退 ③音频 audio_clip（wav manifest/alias 键）
    ④无源=404 `course_audition_source_missing`**（中文 fail-honest，不猜/不用 wav 捷径）；
    `LoadedBank.MaterialMidi` additive；窗口=payload 592 的 start_seconds/duration_seconds 原样保留，
    缺省整条（导入后按 clip 长度定尾）。
  - 端点：`POST /agent/lesson/audition/play_ref`（legame 别名 `/agent/legame/audition/course`）+
    `/stop_ref`/`/status_ref`——服务端按 ref 构造 `auditionnode.MaterialTrackSpec`（MIDI=
    import_midi_to_track+Surge+soft-keys 10 参读回；音频=import_media_to_track 无乐器）→装配轨→
    transport loop/seek/play；按 ref 隔离、交叉起播披露 interrupted_session_id、播尽 status 主动
    stop+clear loop；518 线形状回执 + `source_kind`/`audition_node_mode=daw_track`；零 render/
    零 audition.play_material、不写临时侧车；legacy `*_material` 端点零改动保留（s19 对照，S4b 切）。
  - 前端切换：`lessonMaterialAudition.ts` 缺省端口切三新端点 + 每会话端口族（legacy stop/status
    回同族）；`MaterialAudition` 新增 `ref`/`legacy` props（课程材料按 ref 走新端点；
    `legacy` 仅 `VersionAuditionSlot` 成曲两版 s19 对照）；讲解/题面/参照/实践三原旋律调用点零改签名
    自动走新端点；保留窗口/三态/clipped/接管/失败直显；`lib/api.ts` 增课程试听三函数。
  - e2e：`material-audition-journey` 断言新端点 + **零 legacy wav 面**（实测 play_ref=3/stop_ref=1/
    status_ref=3/legacy=0）；mock/lessonMock 增三路由；区间/裁剪/自动停/接管/坏文件断言保持。
  - 探针（lead 跑；执行侧不启栈）：`scripts/audition_course_wiring_smoke.py`（每个 `--ref` 跑
    play_ref/status_ref/stop_ref + 断言 source_kind/DAW 轨/params_verified（MIDI=10/音频无乐器）/
    有效窗口/零 render/零 play_material/零 legacy + 内核 `VIT309_RTLEVEL` 非静音）+
    `scripts/run_audition_course_wiring_smoke.ps1`（RUNBOOK，未授权 exit 3、recents 快照/还原
    sha256 亲证、lease 记录、每次新 run 目录）。
  - 命令 exit code：`go build ./...` **0**；`go test ./internal/lessonbank -count=1` **0**；
    `go test ./internal/lessonrun -count=1` **0**；`go test ./internal/chat -count=1` **0**
    （S3a/S3b 端点测试未弱化）；`go vet -unsafeptr=false` 三包 **0**；`npm run test` **0**
    （143 files / 1560 tests）；`npm run build` **0**；材料 e2e **0**；五条课程 e2e
    （lesson-journey/lesson-conversation/-practice/-final/-closing，端口错峰串行）**全 0**。
  - 红→绿：基线缺失红证 `red-baseline-absence.log`（基线无三端点/无 ref→源解析/webui 仍调 legacy
    wav 端点）；实现后 `gate-*.log`/`e2e-*.log` 全绿。
  - 未做/风险：真栈未跑（执行侧不启栈，由 lead 按探针跑）→ 耳听/RTLEVEL 真值/DAW 出声待 lead 确认；
    前端就绪位仍 payload `audio_file_path`（纯 MIDI 无 wav 渲染件的 ref 面板不出试听按钮，S5 设计
    源化后改以源解析可用性披露）；装配轨保留工程不自动删轨（teardown 留 S4b/S5）；MIDI 用 513
    soft-keys 默认音色（设计侧 instruments/FX 未接课程线）；成曲两版 s19 仍 legacy（S4b 切同轨）；
    不改课程文档/题库语义/scoreworkbench/内核/C++；不做 S5/S6。
- 验收：**PASS**（lead，2026-12-02；零栈 + 真栈课程试听）。裁定见 [2026-12-02-608-LEGAME-AUDITION-COURSE-WIRING-1-pass.md](../../rulings/2026-12-02-608-LEGAME-AUDITION-COURSE-WIRING-1-pass.md)。真栈：[STACK4-RESULT.md](../../runs/2026-12-02-repair-stack4/STACK4-RESULT.md)：pitch-repeat-v2/rhythm-even 均 source=midi、Surge+10 参、playing；RTLEVEL −19.22/−18.83 dB；零 render/play_material/legacy。

