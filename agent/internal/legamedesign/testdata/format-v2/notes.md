# format-v2 示例说明（609-B LEGAME-FORMAT-V2-1）

教学乐局分区 v2 全量正例：`design-v2-full.yaml`（0 E；W=1：set_time_signature_table
仅登记出 W-CHK；I=5：evidence_recording/submission/completion 段缺省注入提示、
runtime_operations 计数提示、s19 audition.switchable「v2 起缺省可切换，声明仅作备注」）。

覆盖的 v2 新词汇（同一 `vit.legame_design.v0`，纯加法；旧文档解析/诊断不变）：

- `bank.sources[]`：题库区题源索引（question_bank/readings/seed_manifest 三种 kind，
  本示例各登记一条）；`asks[].ref` 用 `<题源 id>#<题 id>` 引用 `unit2-questions#s18-main-contour`。
- `materials[].pickup_beats`：弱起量逐材料登记（`dongfang-midi` 声明 1 拍弱起；
  `show[].bars`/`audition.bars` 是 1 基页面小节号，弱起不占号）。
- `instruments[].params` 与路径形态 `plugin`：`gm-piano` 用随包插件相对路径
  `plugins/juicysf/JuicySF.vst3` + params（soundfont 文件引用、bank/preset 数值）；
  `keys-soft` 保留 v1 本机标识 token 写法（两种形态并存）。
- `flow.nodes[].show[]`：谱例面（midi/symbolic_reference 材料 + 1 基小节窗；s19 两条并排）。
- `flow.nodes[].locks`：节点加锁闭集 `{instrument, fx, question, metronome, tempo}`
  （用户 2026-12-03 晚裁定：加节拍器、速度；s18 锁试听面与题目，s19 锁节拍器与速度）。
- `flow.nodes[].timing` + `runtime_operations kind=set_timing`：速度/拍号命令的取值
  来源在节点声明上（操作只列命令名）；`set_time_signature_table` 仅登记（W-CHK 降级）。

资产均为占位 stub（dongfang.mid 复用 format-v1 的可解析 SMF；.vst3/.sf2 是文本占位），
仅供 ValidateAssetFiles 存在性检查与示例展示，不是真实插件/音色。

## 613-C INSTRUMENT-WIRING-1 增量

`design-v2-soundfont.yaml`：乐器声明带音色库的 v2 示例（0 E；W=0）。

- `instruments[].soundfont`：包内采样器音色库相对路径（MAT-PATH 同口径：POSIX 斜杠、
  禁绝对路径/'..'/反斜杠；扩展名 `.sf2`/`.sf3`；存在性由 `ValidateAssetFiles` 查）。
  缺省 = 不声明音色库（旧设计源行为不变）；仅采样器类乐器声明。
- 示例里 `gm-piano` 用 `plugins/juicysf/JuicySF.vst3` + `soundfont:
  assets/soundfonts/GeneralUser_GS.sf2` + params（bank/preset 数值，键=内核参数标识）。
- 编译侧车 `vit.legame_audition_plan.v0` 的 `instruments[]` 携带 `soundfont` 与数值型
  `params`（文本型文件引用值不进侧车）；运行时在乐器装载后做状态补丁 + 载入校验 +
  `set_plugin_param`（见 `agent/internal/chat/legame_instrument_soundfont.go`）。
- 资产仍是占位（`.vst3`/`.sf2` 文本 stub），只供形态/存在性检查，不是真实插件/音色。

