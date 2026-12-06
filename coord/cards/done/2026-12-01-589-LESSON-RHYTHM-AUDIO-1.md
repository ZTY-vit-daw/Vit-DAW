# 589 LESSON-RHYTHM-AUDIO-1：节奏例音高正常化 + 补齐缺失试听渲染件

- 发卡：lead / 2026-12-01 夜窗。来源：用户第四轮手测第 2、3 条 + 20:2x 追问（「不要什么明天补，今天就做」）。
- 验收负责人：lead（渲染在 lead 的栈窗口跑）；用户复测。
- 优先级：P0（节奏例谱面画在谱表外、甲试听未就绪）。
- 约束：不改课程文档 `lesson-document.v0.yaml`（哈希不变，用户进度保留）。

## 现象与根因

- 节奏例（`rhythm-even`、`rhythm-long-short(-v2)`、`rhythm-short-long(-v2)`、`rhythm-syncopation(-v2)`）的 MIDI 与生产读数都用 **GM37**（边击）当作纯节奏占位 → 谱面把音画在谱表外很低处；用户指出：节奏谱也应写正常音高，播放用打击/鼓音色即可。
- 试听走内核「Audition Preview Plane 播 wav」路径（`agent/internal/chat/material_audition.go` → kernel `audition.play_material`，参数是 `audio_file_path`）。`rhythm-even` 与 `sanshilipu-first-two-phrases-rhythm` 没有渲染 wav（513 的 19 条不含），所以「试听未就绪」。

## 目标（本卡只做内容/装置输入，渲染由 lead 跑）

1. **音高正常化**：上面四个节奏例的音高统一改为 **60（C4）**（保留节奏/时值/小节/起点/拍号/速度）：
   - 生产读数 `coord/runs/LESSON-READINGS-1/readings.yaml` 与 `coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml` 中对应条目的 `pitch`；
   - 对应 MIDI（`assets/midi/rhythm-*`）重新生成（同一节拍/起点，只换音高）；
   - `assets/catalog.yaml` 的 excerpt/status 说明更新（不再写 GM37/无音高）；`assets/seed-midi-manifest.json` 若含这些条目同步（没有则说明）。
   - 核对：`lessonbank` 三验复算（click 答案集合按序号，不依赖音高）与 `lessonjudge` 不受影响；`s18` 判分只查总拍+网格，不查音高——**逐项核对并写进回执**。
2. **试听材料补齐（可渲染）**：把以下两条加入 `scripts/lesson_render_materials.py` 的 `MATERIAL_SOURCES` 与审计口径（照 482/488 先例）：
   - `rhythm-even`（文件 `assets/midi/rhythm-even_uniform-4bars_GM37_80bpm.mid`，改名/重生成后以新高音为准）；
   - `sanshilipu-first-two-phrases-rhythm`（参照节奏，2/4、第 1–8 小节、22 音；文件 `assets/midi/sanshilipu-first8_rhythm-only_GM37_80bpm.mid`）。需在 `assets/catalog.yaml` 补一条目录项（含 excerpt/status/file），并在 `assets/wav/material-wav-manifest.json` 预留条目（`file`/`sha256` 由渲染后填，留空亦可，但格式合法）。
3. 跑 `python scripts/lesson_render_materials.py --self-check`（零栈）确认两条进入可渲染集合且审计通过；**不要自己起栈渲染**（lead 在栈窗口跑 `run_lesson_render_materials.ps1 -Materials ...`）。

## 文件域

`coord/lesson-designs/music-creation-unit2/assets/{catalog.yaml,seed-midi-manifest.json,midi/*}`、`coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml`、`coord/runs/LESSON-READINGS-1/readings.yaml`（生产读数；**只改这四个节奏例的 pitch 行**）、`scripts/lesson_render_materials.py`。不碰 Go/webui/内核/课程文档。

## 自动门

- 先红后绿，日志 `coord/runs/589-LESSON-RHYTHM-AUDIO-1/`。
- `cd agent && go test ./internal/lessonbank ./internal/lessonrun ./internal/lessonjudge -count=1` 全 0；`go build ./...` 0。
- `python scripts/lesson_render_materials.py --self-check` 退出 0，输出含两条新材料。
- MIDI/读数一致性脚本（可自写小工具）：每个节奏例逐音 onset/时值不变、pitch 全 60。

## 领取

- owner=`rhythmaudio`（DSH 子代理）。worktree `D:/Vit_DAW_wt_rhythmaudio`，分支 `pc-589-rhythm-audio`，基线 main `5236180cb`。零栈。

## 验收（lead，2026-12-01 21:3x）**PASS**

- 内容：8 个节奏 MIDI 只改音高 37→60（188 音逐音核对；节奏/起点/时值/拍号/速度/通道/力度不变），两处生产读数 `key_note_midi=60`；题库三验 **32/32** 与 s18 判分零变化；渲染清单 19→21 且 `--self-check` 21/21。
- 渲染（lead 亲跑 kernel-only 513 同管线）：`rhythm-even` **NON-SILENT** peak −20.04 dBFS，`sanshilipu-first-two-phrases-rhythm` **NON-SILENT** peak −18.75；import 回读 15/22 音、soft_keys 10 项、pickup 0；wav 入 `assets/wav/` 并回填 manifest（sha256 `1887fbf7…` / `0f17146e…`，12.0s）。
- 合入 `98f5fc5f0`（内容）+ `24bd26a80`（wav/manifest）。真栈试听出声已由 588 的参照卡验证（同一 510 面）。
