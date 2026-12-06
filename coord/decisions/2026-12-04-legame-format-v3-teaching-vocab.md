# vit.legame_design.v0 格式 v3 草案：教学流词汇（609-D 五族等价缺口的格式面收口）

- 状态：**lead 裁定，用户 2026-12-04 18:2x 同意**（原话「3.同意。」）。落地卡 [617](../cards/todo/2026-12-04-617-LEGAME-FORMAT-V3-1.md)。
- 依据：[609-D 停止报告](../cards/blocked/2026-12-03-609-D-LESSON-COMPILE-BRIDGE-1.md)（黄金门旧路径基线 + 五族缺口）、[609-C 覆盖说明](../runs/609-C-UNIT2-DESIGN-SOURCE-1/COVERAGE.md)、[v2 草案](2026-12-03-legame-format-v2-draft.md)。
- 一句话：**v2 的骨架不动，v3 只补「教学流运行时需要、而设计源目前表达不了」的五类词汇**，让设计源继续成为唯一事实源；不把这些值藏进 609-D 桥里的 unit2 常量（否则代码里留第二事实源）。

## 1. 五族缺口与 v3 词汇

| # | 缺口（609-D 实证） | v3 词汇 | 形态 / 闭集 |
|---|---|---|---|
| ① | `StepConfig.Kind` 8 值相位机在格式里没有声明 | `flow.nodes[].kind` | 可选枚举 `opening \| listen_only \| knowledge \| practice1_form \| practice2_technique \| practice3_reference \| final_versions \| closing` |
| ② | `StepConfig.Form` 4 值（实践一判定形态）无法表达 | `flow.nodes[].answer.form` | 可选枚举 `free_curve \| flat_line \| gentle_motion \| undulating`；**口径修订（2026-12-04）**：form 是 `answer` 子字段，「无 answer 的 form」结构不可达、不设 E-REQ；`answer: {form: …}` 无 grid/durations 合法（空 grid=缺省十六分） |
| ③ | `ClickEnabled` 在 kind 内不均匀（s2–s11 true、其余 false），kind→缺省表不成立 | `flow.nodes[].click_enabled` | 可选布尔；缺省 false（该节点不出节拍器）；教学局逐节点显式声明 |
| ④ | 一步多条试听 + 逐条 `listen_for` 被聚合进材料 `purpose`，信息损失 | `flow.nodes[].auditions[]`（每条 = 现有 audition 字段 + `listen_for`） | 可选列表；非空；与单数 `audition` **互斥**（同时出现 = E-SCHEMA） |
| ⑤ | 共享教材页的 per-step caption 被「／」合并进材料 `purpose` | `flow.nodes[].figures[]`（`{material, caption}`） | 可选列表；`material` 须为 `kind: image` 材料；`caption` 可选非空字符串 |

## 2. YAML 形态

```yaml
flow:
  nodes:
    - id: s2
      kind: knowledge                 # ①
      click_enabled: true             # ③
      figures:                        # ⑤
        - {material: pdf-024_book-019, caption: "教材第 19 页：《小白菜》的下行级进。"}
      show:
        - {material: pitch-step-up-v2, bars: [1, 4]}
      auditions:                      # ④（替代单数 audition；一条也可）
        - {source_kind: material_midi, material: pitch-step-up-v2, bars: [1, 4], listen_for: 每个音是不是只比前一个高一点点}
        - {source_kind: material_midi, material: pitch-step-down-v2, bars: [1, 4], listen_for: 下行级进的方向与平和的语感}
      answer:
        form: free_curve              # ②（仅 practice1 节点）
```

- `audition`（单数）**保留**以兼容 v1/v2 文档；`auditions[]` 存在时以列表为准。两者同时出现 = E-SCHEMA（歧义不允许静默取一）。
- `figures[]` 与 `show[]` 分工：`figures` = 教材页图（`kind: image` 材料 + 本步 caption）；`show` = 谱例（`kind: midi|symbolic_reference` 材料 + 小节窗）。不再用「／」把多步 caption 合并进材料 `purpose`。
- 材料 `purpose` 保留为「材料级说明」，v3 教学局的逐节点文案以 `figures[].caption` / `auditions[].listen_for` 为准。

## 3. 桥接契约（609-D 修正版；替代 609-C 覆盖说明 §「609-D 桥接契约」第 1 条）

- **Score** = `show[0]`（无 show = 无谱例面）。
- **试听清单** = `auditions[]`（按声明序）；无 `auditions` 时 = `[audition]`（若存在）。**不再**从 `show[1:]` 反推试听。
- **教材页图** = `figures[]`（按声明序），每条带本步 caption。
- 步的相位机 kind / 实践一 form / click 门 = 节点 `kind` / `answer.form` / `click_enabled` 逐节点读取；缺失即桥的停止条件（不得回落 unit2 常量）。

## 4. 校验规则（617 落地）

| 规则 | 触发 |
|---|---|
| E-SCHEMA | `kind` 非空但闭集外；`answer.form` 闭集外；`click_enabled` 为真正非布尔值（YAML 解码即报；注意 yaml.v3 的 YAML 1.1 兼容会把 `yes`/`on` 静默解为 true——已知行为，不作格式承诺） |
| E-REQ | `auditions` 存在但空；`figures[]` 条目缺 `material`；`figures[].material` 不存在（REF） |
| E-SCHEMA | `audition` 与 `auditions` 同时出现；`figures[].material` 的 kind ≠ image |
| E-AUD | `auditions[]` 每条沿用现有 audition 全部校验（source_kind 互斥、bars 形态、instrument 仅 MIDI 等），路径前缀改 `auditions[i]` |
| 兼容 | `auditions`/`figures`/`click_enabled`/`kind`/`answer.form` 缺省 = 既有行为；13 份旧设计文档诊断逐条不变；v2 示例文档不变 |

## 5. 明确不做（本草案范围外）

- 不改 `design.v2.yaml`：把 unit2 转写成 v3 词汇是 **609-C 续卡**（纯搬移 + 重钉覆盖表）的事。
- 不改 `lessonrun` / 判分 / 编译桥：617 只做格式解析与校验；609-D 的桥等格式落地后再续。
- 不引入「教学模板」「成曲生成」等更大改动（S8 方向另议）。

## 6. 落地顺序

617（本草案）→ 609-C 续卡（unit2 设计源转写 v3 + 覆盖表重钉）→ 609-D 重启（黄金门以 v3 设计源对旧路径）→ 609-F（入口/绑定）→ S6（`DefaultCourse` 退场）。
