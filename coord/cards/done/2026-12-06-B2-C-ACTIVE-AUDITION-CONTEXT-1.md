# 2026-12-06 B2-C FIX-ACTIVE-AUDITION-CONTEXT-1：把当前试听轨带进 chat 上下文

- 发卡：lead（用户 2026-12-06 17:2x：s8 试听轨与 agent 改的 1059 不是同一条；chat 没有 active audition）
- owner：`exec-auditionctx1206`
- 基线：main `cea49e493`；worktree `D:/Vit_DAW_wt_fixaudition` / branch `pc-active-audition-1206`

## 根因

`MaterialAudition` 起播回执里有 `session_id/ref/track_id/clip_id`，但工程窗 `sendMessage` 只发 conversation_id/message/authority；chat 上下文没有“当前试听轨”，agent 只能看 DAW 选中轨 1024 和乐器候选清单，于是改到 1059。

## 契约：`context.active_audition`

```json
{
  "session_id": "material-audition-...",
  "ref": "contour-free-v2",
  "track_id": "1131",
  "clip_id": "1134",
  "source_kind": "material_midi",
  "is_playing": true
}
```

- 由 `MaterialAudition` 的 play/status 回执提供；stop 后保留最后一次（`is_playing:false`），供“刚才试听”的指示语使用。
- `ProjectSurface`（工程/乐局窗）把最近一次 active audition 存起来，随 `send` 放进 `/agent/chat` 的 `context.active_audition`。
- `projectService.sendMessage` 新增可选 context/activeAudition，**不覆盖**已有 context 字段；未试听时请求体与旧形状一致。
- B2-A（Go）会消费该字段；本卡只负责前端产出与透传。

## 目标

1. `MaterialAudition` 在 play/status 回执后触发 `onActiveAudition(session)`；session 含 session_id/ref/track_id/clip_id/source_kind/is_playing；播放中 status 可刷新。
2. `ProjectSurface`/乐局 conversation 持有最近 active audition（state/ref），`send` 时传给 `projectService`。
3. `projectService.sendMessage(text, cid?, authorityMode?, activeAudition?)` 把 `context.active_audition` 放进 `ChatRequest.context`；不丢其他 context。
4. stop/播尽：保留最后一条为 `is_playing:false`；切步/换材料更新；没有试听过则 null，不发字段。
5. 单测：起播回执→回调；send 请求体含 active_audition；stop 保留；未试听旧请求形状不变；authority_mode 仍透传。

## 文件域

- `agent/webui/src/audioPlayer/MaterialAudition.tsx`
- `agent/webui/src/project/ProjectSurface.tsx`、`projectService.ts`
- `agent/webui/src/lesson/{steps,questions}.tsx` / conversation（只透传回调）
- `agent/webui/src/lib/api.ts` / `types.ts`（类型）
- 对应测试；不改 Go/kernel/design.v2/installer。

## 验收

- webui `npm run test -- --silent --maxWorkers=4` 0；`npm run build` 0。
- 单测覆盖上述 5 条；旧 ProjectSurface 无试听时请求体字节级旧形状。
- 真栈/浏览器：s8 点试听→在对话里说“把这段音色改成小提琴”→ `/agent/chat` 请求 context.active_audition.track_id=1131（或实际活跃轨），不是 1024。
- 回执 ≤15 行；证据 `coord/runs/B2-C-ACTIVE-AUDITION-CONTEXT-1/`。

## 停止条件

- 试听回执/status 不带 track_id/clip_id → 停，带证据（可回后端补回执字段）。
- 工程窗 composer 无法拿到最近 audition（组件层级/状态隔离）→ 停，报最小方案。
- 需要改 Go/kernel 才能拿到 session 信息 → 先报。

## 执行回执（2026-12-06）

- 分支 `pc-active-audition-1206` commit `8c6d67da4`；main merge `e62d71dda`。
- `MaterialAudition` 起播/status/stop 发布 active audition（模块单例+回调）；stop/播尽保留最后一条 `is_playing:false`；缺 track_id/clip_id 不发布（fail-closed）。
- `ProjectSurface` 订阅持有最近试听轨；`send` 第 4 参传 `projectService`；`sendMessage(text,cid?,authorityMode?,activeAudition?)` 只在 `context` 补 `active_audition`，不覆盖已有 context；未试听时请求体旧形状。
- 契约：`{session_id,ref,track_id,clip_id,source_kind,is_playing}`，与 B2-A 服务端解析一致。
- 门禁：`tsc --noEmit` 0；`npm run test -- --silent --maxWorkers=4` 152 文件/1679 测试 0；`npm run build` 0；13 条新单测。
- 待真栈/浏览器：s8 试听→对话 `/agent/chat` 带 `context.active_audition.track_id=1131`（或实际活跃轨）。
- 证据：`coord/runs/B2-C-ACTIVE-AUDITION-CONTEXT-1/`。

## 决策验收（lead，2026-12-06 晚）

- 用户 2026-12-06 手测通过（原话「换音色已经手测」），并裁定 HEAD `9cfc8964f` 为展演线完成版、可以冻结；据此验收通过，卡转 done。
- lead 在该提交复跑零栈门禁：`go build ./...` 0；`go test ./...` 117 包 ok / 0 FAIL；webui `tsc --noEmit` 0、vitest 152 文件 / 1679 测试 0。
- 边界：真栈证据 = 用户手测，未留 run 工件；回执里列的其余真栈细项未逐条单独复验，随冻结裁定收口。运行件重建后的包上回归见 PKG-1.2-EXHIBITION-FREEZE-1。
