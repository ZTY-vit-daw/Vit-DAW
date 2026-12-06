# 决策草案：输入控件（Input Parts）+ 输出控件（Output Widgets）

- 日期：2026-11-26 深夜讨论（用户提出「A2UI 的镜像面」；本档为草案，未冻结）
- 背景：A2UI（输出侧可控套件）已部分存在；用户要输入框「+」提供五线谱/节拍器等**输入控件**

## 1. 用户已确认的设计口径

1. **输入控件产物只作为消息附件**，不直接写工程——用户在对话流里编辑，代表他希望 agent
   辅助修改/思考，而不是直接落工程。
2. **编辑=新消息**：与现有对话流一致；发送后再改就是一条新消息（不修改已发送消息）。
3. 记谱需要：**五线谱 + 简谱**、**单声部 + 双声部**，都要。
4. 入口：输入框「+」为主；「时间轴选中 → 右键发给 Vit」很酷，但要评估效率与时间。
5. 节拍器输入器希望**可切换音色**；音频侧需确认内核是否支持。

## 2. 输入零件（message input parts）模型草案

```yaml
schema_version: vit.chat.input_part.v1
kind: notation | rhythm_grid | metronome | clip_ref | audio_ref
summary: "4 小节 · 2/4 · 8 音"      # 气泡摘要
data:
  notation:
    clefs: [treble, bass]
    key: "C"                        # 调号（简谱按首调显示）
    meter: "2/4"
    staves: [{clef: treble, voices: [{id: v1, notes: [{pitch: 60, start_beats: 0, duration_beats: 1, tie: false}]}]}]
  metronome: {tempo_bpm: 88, meter: "2/4", click_timbre: builtin|wood|beep, accent: "1"}
  clip_ref: {track_id: "...", clip_id: "...", range_beats: [0, 8], fingerprint: "..."}
```

- 纯数据、非命令；发送后由 agent 决定如何辅助（可引用、可建议写入，但写入仍走既有确认）。
- 存储：随消息存 JSON（可回放/点开再编辑 → 生成新消息）。
- LLM 只看到摘要 + part 引用；需要细节时用工具读（避免把上百音符塞进 prompt）。

## 3. 记谱输入器（notation editor）设计草案

- 统一音高模型（MIDI + 拼写），两种显示：
  - 五线谱：VexFlow（复用现有 ScoreCardView/练习编辑器资产）；
  - 简谱：自绘 SVG（数字 1–7、八度点、减时线/增时线、小节线、双声部两行）。
- 编辑：点网格落音 + 时值调色板 + 休止/连音线/升降号；键盘 1–7 输入首调级数、↑↓ 八度；
  预览播放用 WebAudio（输入面板内，轻量）；发送时折叠成 part 卡片。
- 双声部：同谱表两 voice（颜色区分、符干方向自动），简谱两行括号。
- 分期：V1 五线谱单声部 → V2 简谱单声部 → V3 双声部；初始不做歌词/装饰音。

## 4. 输出控件（LLM 自主调用可视化）现状与缺口

- 现状（已有）：对话流有 **declarative interaction cards**（choice/button/action 卡）+
  **artifacts 卡片**（工具产物摘要，如渲染音频）+ action card 注册表；
  但**没有乐谱/记谱控件类型**；教学乐局里的谱面卡由 E2 回执预置，不是 LLM 自主选择。
- 缺口：一个「乐谱卡」widget + 一个让 LLM 调用的工具/动作：
  `ui.show_score {ref, bars}` 或 `{notes[], meter, clef}`（只读、无确认），webui 渲染
  ScoreCardView；失败退回文本。
- 价值：用户问“给我看这段谱子/这个动机长什么样”，agent 能当场画出来——即用户说的
  “让 LLM 自主调用当前可视化控件”。
- 估算：M1 乐谱卡（复用 E14+VexFlow）约 2–3 天；简谱卡后置。

## 5. 「选中 → 右键发给 Vit」可行性

- 现状：Godot 前端已有 Q+选中在坐标处新建对话流的交互；选中信息已进 agent 上下文
  （current_selection）。
- 便宜做法（推荐先做）：webui 输入框加「引用当前选中片段」按钮 → 生成 clip_ref part
  （复用现有 current_selection，不改 Godot）。
- 右键菜单：需改 Godot 前端（外部仓 C#），估 0.5–1 天但跨仓联调风险高；排在 clip_ref 之后。

## 6. 节拍器音色

- 输入面板内预览可先用 WebAudio 合成（木鱼/哔声两种），零资产依赖。
- 工程内 click 音色切换当前未做（内核 click 为内置音）；需要内核命令扩展，列为 P3。

## 7. 建议里程碑

| 里程碑 | 内容 | 估时 |
|---|---|---|
| M1 | input part 模型 + 节拍器输入器（速度/拍号/重音，WebAudio 预览） | 2–3 天 |
| M2 | clip_ref（引用选中片段）+ 节奏速记格 | 3–4 天 |
| M3 | 五线谱输入（单声部） | 3–4 天 |
| M4 | 简谱输入（单声部）→ 双声部 | 5–7 天 |
| O1 | 输出乐谱卡（ui.show_score）+ 对话内渲染 | 2–3 天 |

## 8. 待用户确认

- 先做 M1 还是 O1？（O1 见效快、直接服务“让 agent 画谱子”）
- 谱种切换是否要求“同一 part 内随时换显示”？
- 简谱是否按首调（1=调式主音）显示，调号变化时如何提示？
