# 裁定：SCORE-DRAFT-CONTRACT-1（400）九取舍点 + 363 边界③

- 时间：2026-11-21 晨会；裁定人：主管（T1-T7/T9/363③ 依用户晨会答复与契约推荐）。
- 依据：`coord/runs/SCORE-DRAFT-CONTRACT-1/CONTRACT.md` §6；用户答复（T9 维持、363③ 授权小改、T8 待解释后定）。

## T1-T7（主管按契约推荐裁定）

| # | 裁定 |
|---|---|
| T1 | a：存储根=agent V2 store `.vit_agent/<uuid>/score_drafts/`（fork 自动携带；用户可见性诉求将来可翻案另卡） |
| T2 | a：不做 artifact 镜像登记腿（权威=manifest；对话流需要时再 additive） |
| T3 | a：转正=复制（草稿保留、可重复转正） |
| T4 | a：允许空/休止草稿转正（insert_midi_clip 空容器+显式 container_length_beats） |
| T5 | a：export v1 不携带草稿+回执披露（copy_referenced_drafts 留后续 additive） |
| T6 | a：单 index.json |
| T7 | a：软上限（默认 200 条/10MB，超限披露不拒绝；阈值可调） |

## T8（草稿列表 UI 入口）

- 晨会首轮用户要求先解释清楚；主管会话内白话解释（草稿=谱面工作台内容的 .mid 暂存，不自动落轨；T8=列表入口放哪）后用户选定。
- **用户裁定：a=谱面工作台侧栏**（392 §二 已指定；对话流控件留阶段 2，将来可 additive）。

## T9（不默认落位）

- **用户裁定：维持**——草稿绝不自动落轨，转正必须显式（对话指令/显式按钮）。与 392 裁定一致，契约全文按此设计。

## 363 边界③（PENDING-DECISIONS 2026-11-21 条目）

- **用户裁定：授权宿主域小改**——launcher_bridge.cpp RunChain 增 pristine-draft 判据（读 agent 新披露字段）+ need_confirm 窄化；空白 boot 草稿首开不再弹「保存当前工程？」三键卡，有内容草稿仍弹。
- 实施转卡 448 BOOT-DRAFT-PRISTINE-EXEMPT-1（free 车道）；agent 侧 pristine 判据必须内核可证据+fail-closed；真栈验证并入 363 手测窗。
- 本条落定后 PENDING-DECISIONS 对应条目关闭。

## 生效

- 400 实施子卡按 CONTRACT §5 依赖序发卡：449=SCORE-DRAFT-STORE-1（5.1）→ 450=SCORE-DRAFT-BRIDGE-1（5.2）→（451=UI 5.3 候 T8、452=PROMOTE 5.5）→ 453=LIFECYCLE 5.4 随插。
