# 裁定：565 SCORE-GHOST-WYSIWYG-1 真栈验收 FAIL → 返修

- 日期：2026-11-30 晚窗；验收人：lead（GLM 主管决策流，ZCode PC）。
- 背景：零栈腿（单测 + 真实浏览器 e2e）PASS 后合入 main `2dece1489`；lead 随后在真栈上做卡面要求的 5 次像素测量。

## 证据

产品入口按 main `73912480c`（含 565）重建，手测包 A 的新副本，实践一第二道。脚本 `coord/runs/HANDTEST-20261130/ghost-565-check.cjs`，工件 `coord/runs/HANDTEST-20261130/ghost565/`：

| 位置 | 虚影中心 x | 实际音符头中心 x | 偏移 |
|---|---|---|---|
| m0 tick 0（空小节第一音） | 394.1 | 483.6 | +89.5 |
| m0 tick 8 | 678.8 | （同偏移） | ≈ +89 |
| m0 tick 12 | 821.1 | （同偏移） | ≈ +89 |

`svg-peek.json`：m0 四个符号的音符头组 x = 477.3 / 615.9 / 754.5 / 893.1，而位置点（`data-score-tick-rows`）在 388.6 / 526.6 / 665.6 / 803.6——整体右移 88.7–89.5px；虚影与位置点自身是一致的。

## 根因

`render.ts` 的固定间距覆盖：`slotX(rel) = noteStartX + rel / spanTicks × (noteEndX − noteStartX)`，`tickContext.setX(slotX(rel))`，anchors 也取 `slotX(t)`。VexFlow 画音符时 `Note.getAbsoluteX() = tickContext.getX() + stave.getNoteStartX() + Stave.padding (+ centerShift)`，所以实际位置 = 槽位 + noteStartX + padding：**noteStartX 被加了两次**。偏移 = 78 + 10.7 ≈ 88.7，与实测吻合。

## 零栈为什么全绿

- 单测断言「两份渲染同 tick 的 x 相等」——等式两边带同一个偏差。
- e2e L 段「虚影中心 = 音符头中心 ±2px」里的音符头中心是按位置点算的期望值，不是实际字形；「重现于同位」同理。
- 567 勘察报告的公式是相对槽位（`x = rel × formatWidth / spanTicks`），实施时改成了含 noteStartX 的绝对公式并沿用到 anchors。

## 处置

1. **产品入口回退**到用户手测过的 main `76480cc99`（栈台账有记录）；返修并真栈复验通过之前不再刷新。
2. **返修**派回 `scoreedit553`：覆盖改写相对槽位；anchors 改回 format 后读回 `getAbsoluteX()`；补单测「位置点 = 实际 `getAbsoluteX()`」（空小节与有音符小节两个场景）与 e2e「虚影中心 = 实际符头 path 字形中心」。
3. 返修后 lead 重做真栈 5 次测量（含空小节第一音），通过才归档。

## 教训

- 几何 / 布局类改动，「同一公式互比」证明不了正确，必须有对**实际渲染产物**的断言。
- 零栈门禁全绿不等于可交付；真栈核对不能省（AGENTS §5、§7）。这一条今晚第二次应验（前一次是 568）。
