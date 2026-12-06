# 608 LEGAME-AUDITION-COURSE-WIRING-1（S4）验收裁定

- 日期：2026-12-02
- 卡：[608](../cards/done/2026-12-02-608-LEGAME-AUDITION-COURSE-WIRING-1.md)
- 执行：`legamefmt603`；分支 `pc-legame-wire-608`；实现 `e38e13181` + 卡 `329435c27`；探针修正 `585f49a5d`/`75b83331e`
- 合入：main `ff28255da` / `24a18f2e1` / `d4df92f67` / `75b83331e`
- 验收：**PASS（零栈 + 真栈课程试听）**

## 一、改动复核

- `lessonbank/audition_source.go`：ref→源解析：MIDI 优先（catalog `items[].file`，v1 沿 `superseded_by` 取现役；`assets/midi/<ref>.mid` 回退），无 MIDI 用音频 `audio_clip`；无源 404 `course_audition_source_missing`；窗口沿用 592 秒域。
- `chat/lesson_audition_course.go` + `/agent/lesson/audition/{play_ref,stop_ref,status_ref}`（legame 别名）：按 ref 构造 `auditionnode.MaterialTrackSpec`→装配轨/乐器/FX→loop/seek/play；按 ref 隔离；播尽主动 stop；回执 `source_kind`/`audition_node_mode=daw_track`；零 `start_render`/零 `audition.play_material`；不写临时侧车。
- webui：`lessonMaterialAudition.ts` 三新端点 + 端口族；`MaterialAudition` `ref/legacy` props；讲解/题面/参照/实践三原旋律调用点自动走新端点；s19 `legacy` 保留；`lib/api.ts` 三函数。
- e2e `material-audition-journey`：新端点断言 + **零 legacy wav 面**（play_ref=3/stop_ref=1/status_ref=3/legacy=0），七点断言全过。
- 门禁：`go build ./...`；`go test ./internal/lessonbank ./internal/lessonrun ./internal/chat`；`go vet` 三包；`npm run test`（143 files/1560 tests）；`npm run build`；五条课程 e2e 全 0。

## 二、真栈证据（lead，REPAIR-STACK-4）

- 证据：[STACK4-RESULT.md](../runs/2026-12-02-repair-stack4/STACK4-RESULT.md)；run `coord/runs/608-LEGAME-AUDITION-COURSE-WIRING-1/stack-run_20261202_2315/`；探针 exit 0。
- `pitch-repeat-v2`：`source_kind=midi`；track 1055/clip 1058；Surge 1062；`params_verified=10`；窗口 0–6.136 s；`status_after_play=playing`；RTLEVEL **−19.22 dB**。
- `rhythm-even`：`source_kind=midi`；track 1063/clip 1066；Surge 1070；`params_verified=10`；窗口 0–10.909 s；`status_after_play=playing`；RTLEVEL **−18.83 dB**。
- 零 `start_render`/零 `audition.play_material`/`legacy_paths=[]`；status/stop 正常。
- 拆栈：五进程停、六端口 free；recents/Settings/default_project 还原哈希 `0D8F…`/`72F0…`/`2F08…`。

## 三、边界

- 前端就绪位仍按 payload `audio_file_path`：纯 MIDI 且无 wav 渲染件的 ref 面板不出试听按钮；S5 设计源化后改源解析可用性披露。本窗真栈用端点探针验证 runtime。
- s19 成曲两版仍 legacy wav（S4b 再切同轨）；装配轨不自动删；MIDI 默认 513 soft-keys；音频媒体 reference_original（`audio_self_contained=false`）。
- 探针 wrapper/健康/驻留修正为脚本面（`585f49a5d`/`75b83331e`），不改产品。
- 单次真栈 PASS 不等于稳定性；耳听音色留用户/lead。

## 四、后续

- **S4b**（可选）：s19 成曲两版同轨切链/A-B，删 legacy 版本试听。
- **S5**：unit2 课程写成设计源（课程文档成为 legame 文档；ref 以设计源 materials 表达）；前端就绪位以源解析可用性披露。
- **S6**：`DefaultCourse()`/8 kind/四判定器退场，判定并入登记表。
- 本卡关闭。
