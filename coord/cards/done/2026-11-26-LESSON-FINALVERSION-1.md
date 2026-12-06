# 527 LESSON-FINALVERSION-1（课程线 W-5 / S19 / E8）：成曲两版对比（契约先行 + 真栈渲染腿）
- 发卡：GLM 主管决策流（ZCode PC，早窗会话）/ 2026-11-26
- 派发确认：已确认——503 拆卡 W-5；S19 用户裁定=内核重渲双音色；gate 2026-11-25 晚窗② 排序 W-5 在 520 尾工后、D-5+E-2 真栈窗前。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P1 / 契约约 1 小时 + 实现约 4 小时 + 真栈腿约 1 小时 / 依赖 510（K-1 试听命令）+511（E8 记录面）+513（渲染装置先例）+520（versions 相位占位），**前置：524 与 526 合入后领取**（文件域重叠：chat 装配段/lesson 面板）。
- 目标，分两步（沿 511/520 先例：**契约先行，主管冻结后实现**）：
  1. **第一步（契约）**：`coord/runs/LESSON-FINALVERSION-1/CONTRACT.md`——触发模型（进入 versions 相位自动 vs 显式「生成两版」钮；渲染同步等待 vs 后台 job；重进幂等——重渲染是否复用已渲资产）；渲染配方（学生答题轨八小节 → 双音色各一版，内核 offline render；**版本 A=Surge 384 soft-keys**（513 先例中性旋律音色），**版本 B=明显可区分的第二音色**（执行侧从 459 已抓取 states 或 Surge 内置预设选一个，契约里记候选与理由；最终定版候 D-5/用户窗）；资产落点（工程自己的存储域，A13 隔离；禁落源码树）；可听性信号端点形状（两版就绪态披露，520 契约 §5 T10 偏好按钮解禁依据）；失败诚实（渲染失败如实披露+偏好维持禁用，S19「不假装完成」）；E8 偏好只写课记录（不路由 judgment，ComparePair 红线②同款纪律，核对 511 E8 面 additive 无需改）。交完停下候冻结，回执 ≤10 行。
  2. **第二步（实现+真栈腿，冻结后）**：Go 侧触发/渲染/信号端点 + webui versions 相位接线（ComparePair/audition 两候选面复用，379/audition 状态机+playbackMutex 互斥）+ mock e2e（versions 解禁剧本）；真栈腿=513 型 kernel-only berth 装置（442 lease+351 隔离+recents 快照强还原+teardown 全零；零 LLM），断言：两版渲染 NON-SILENT、可听性信号就绪、偏好落记录、失败注入腿如实披露。
- 文件域（第一步只写 coord/runs/；第二步待定于契约，预期）：`agent/internal/lessonrun/` 或 `chat/` 装配段、`agent/webui/src/lesson/`、`scripts/` 渲染装置、`coord/runs/LESSON-FINALVERSION-1/`。领取前核对 524/526 已合入。
- 验收标准：第一步=契约五要素齐（触发/配方/资产/信号/失败诚实）+主管冻结；第二步=go build/vet/test 定向全 0 + npm test/build/test:e2e 全 0 + 真栈腿脚本 exit 0。
- 停止条件：学生答题轨八小节的读取缝（TrackNotesReader/E 面）撑不起整段渲染 → 停下报告；audition 两候选面与 lesson 互斥语义冲突 → 停下报告。
- 真栈听感（两版音色最终听感+偏好体验）→ E-2 真栈窗用户在场；本卡真栈腿只证链路与非静音。
- 领取：flash 子代理 `finalver527`（511 lessonrun 产线续任）；**第一步契约即日可做**（只写 coord/runs/，与在飞卡零冲突），第二步实现候 526 合入（524 已合入 `af3cc8e8`）。worktree 第二步再建：`D:/Vit_DAW_wt_pc527` / 分支 `pc527-finalver`。

## 回执（finalver527，2026-11-26，契约腿）

- 契约已落 `coord/runs/LESSON-FINALVERSION-1/CONTRACT.md`（基线 `2f3ae047`）；**五要素齐**（触发/配方/资产/信号/失败诚实，锚点全回指真实代码）。
- 版本 B 推荐 **EP 1**（459 转写 6 枚候选中；备选 Church / Magic Music Box / Piano Remains 1）；应用通道=473 Leg-S 转写逐参写；probe 红线与 NON-SILENCE 在位出声证已写入。
- **取舍点 8 个（§11）**，其中 D5 为卡面偏差申报：真栈腿「kernel-only」字面与断言面（agent HTTP 可听性/E8）冲突，建议内核+agent（无 Godot）513 型 lifecycle。
- 两条决定性事实：内核端口写死 5555（ZmqGateway.h:19）→ 双内核不可行 → 渲染必须活工程瞬态轨方案（§2.5 读前写后台账）；读缝真实现未接线（server.go:712）→ D6 归属待裁。
- E8 核对：additive 无需改（machine.go:340-357 只写记录零路由）；FinalStep/versionsReady 接线点=LessonPanel.tsx:432。
- 停止条件两条均未触发（§7）；交完停下候冻结。

## 回执（finalver527，2026-11-26，实现腿）

- 自提交 `b5f4e507`（pc527-finalver，24 文件 +4773/−24；禁 push 候主管）；基线 `d86fc084`（524/526 已合入核清）。worktree `D:/Vit_DAW_wt_pc527`。
- 测试门全 0：go build/vet + `go test ./internal/lessonrun ./internal/lessonrender ./internal/lessonbank ./internal/chat -count=1`；npm test **1148** / build / test:e2e **8/8 场景**。gofmt 新文件全清（共享文件 whole-file 标记=仓库级 CRLF 基线，主检出同判未触碰）。
- 落地面：lessonrun versions.go（守卫/指纹幂等/单飞/失败留档 D8）+ 4 错误码；lessonrender 新包（真 TrackNotesReader **D6 已接线**顺带解堵 E4 生产提交 + 513 型双版管线：瞬态轨+读前写后台账 D7、A=384 soft-keys 逐参读回、B=EP 1 fxp 转写 473 Leg-S 通道）；chat mux 两行+装配行；webui FinalStep 接线（`versionsReady={false}` 硬编码退役→status.ready 权威）+ e2e 章节 12/13（lesson-journey 11→**13** 章节，既有断言零回退；versions mock 全在 lessonMockScript.mjs，mockAgentServer.mjs 零触碰）。
- 真栈腿装置**只写不跑**：`scripts/run_lesson_finalversion_stackleg.ps1`（kernel+agent 无 Godot berth=D5 裁定；442/351/recents 快照/teardown 全零逐字 513 模式；DryRun 自检 exit 0）+ `lesson_finalversion_stackleg.py`（A0–A6）。候主管租约窗亲跑（-AgentExe 须含本卡）。
- 实现中发现并修复两处自身缺陷：A 版渲染轨在 B 版渲染期间未移除（真栈上会漏音——已改为每版渲染后立即删轨）；mock 失败行未留档 seq（已对齐引擎 versionsRowFrom 语义）。
- 域外观察（不动不扩域）：`gofmt -l` 对大量未触碰文件 whole-file 标记（仓库级 CRLF 基线，主检出同判）；chat 全量测试 122s 偏慢（存量）。
- 证据：`coord/runs/LESSON-FINALVERSION-1/{BASELINE-STEP2.txt, TEST-EVIDENCE.md}`；e2e 工件在 worktree `coord/runs/E2E-WEBUI-SKELETON-1/artifacts/`（未入 commit）。停止条件未触发。

## 验收（主管，2026-11-26 午前）

**实现步 PASS，合入 main `62eab688`**（执行 `b5f4e507`）。主管复跑 Go 四包（chat 121.5s ok）+ vitest 1148 + build + e2e 8/8（lesson-journey 13 章节）全 0；server.go 装配面亲审（D6 双缝 nil 守卫/env 优先/失败闭集映射）；装置腿留待主管租约窗亲跑（513 型 kernel+agent berth）。契约步+实现步整卡收口；真栈腿（A1-A7 断言）与听感定版候真栈窗。

## 回执追加（finalver527，2026-11-26，run2 热修）

- 热修自提交 `cf286bb2`（pc527-finalver 追加；3 文件 +187/−10；禁 push）。根因按主管亲核锚点修复：`kernelTrackState.Type`（track_type，回退 type）+ `isMuteableTrack`（Type 在场且≠"hybrid"→跳过 mute/还原/终值亲证；缺席=旧内核维持尝试）+ render_report 记 `mute_skipped_non_audio` 披露面。
- 单测：混合轨面回归锚点（hybrid 命中 mute+模板轨零 set_mute+渲染时点未动+披露清单）+ 旧内核无 track_type 兼容；lessonrender 全套 9 用例零回退。门：`go build ./...` / `go vet ./internal/lessonrender` / `go test ./internal/lessonrender -count=1` 全 0；gofmt 清。
- 域内小修零扩域（renderer.go/reader.go/lessonrender_test.go 三文件）；webui 与 lessonrun/chat 零改动零重验需要。候重建二进制复跑 run3（装置断点同型首败修复带锚点复跑，符合 §8）。

## 回执追加（finalver527，2026-11-26，run3 A5 热修）

- 热修自提交 `a2405a96`（pc527-finalver 追加；2 文件 +193/−15；禁 push）。游标方案：索引顶层 `LastError`（VersionsLastError{code,message,at}，additive 旧索引缺省 nil 兼容）+ RecordFailure/ClearLastError/FailureCursor；prepare 一切 §5 四类失败统一落游标（不占 seq 的 source_empty 也跨 status 可见——重进相位/520 §9 场景 8 呈现依赖成立）；成功（含 reused）清游标——ready 态不报陈旧旧账，失败历史保留 items 行。调用类错误与 seam_not_configured 不入游标（prepare 错误面已如实）。Status 取数：行级失败（带行时间戳）优先→游标回退；无行空视图也带游标。
- 单测：游标生命周期回归锚点（source_empty→exists=false 带 last_error→成功清空→渲染失败行级+游标同码→调用类错误不覆盖游标）；lessonrun/lessonrender/lessonbank 全套零回退。门：go build/vet 全 0 + chat versions 端点测试全 0 + gofmt 清。
- 候重建二进制跑 run4（A5 应全绿；游标语义取舍=成功清空/失败历史在行，回执即此口径）。

## 真栈腿验收（主管 lead 亲跑，2026-11-26 午前）

**整腿 PASS（run5 ALL GREEN，driver exit 0）**——[REALSTACK-RESULT](../../runs/LESSON-FINALVERSION-1/REALSTACK-RESULT.md)。五轮修复链全闭环（装置×2+产品×2，台账逐轮在卷）；EP 1 在位出声证回填 459；teardown 全零+recents 哈希还原。**527 整卡（契约→实现→真栈腿）收口**；听感定版留 533（D-5/用户窗）。
