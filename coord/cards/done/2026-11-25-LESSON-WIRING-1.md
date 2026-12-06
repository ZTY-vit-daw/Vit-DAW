# 516 LESSON-WIRING-1：课程线接线缝合（lessonpreset ↔ lessonrun ↔ server 注入，零栈小卡）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——511（引擎+端点）与 514（预置实现）均已合入，缝未接。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P1 / 零栈约 1 小时 / 依赖 511+514（已合入）。
- 目标：
  1. server.go 的 lessonrun 引擎装配处（511 的 env 注入缝）接真 PresetRunner：lessonpreset 的两方法适配 511 契约 §4.3 的 PresetRunner 接口（必要时在 lessonpreset 加一个薄适配层，不改两包既有语义与测试）。
  2. 题库路径注入默认值：bank/corpus/seed-manifest 三个 env 的缺省解析（VIT_LESSON_BANK_PATH 未设时指向 D-4 内容卡的目标产物路径形态，缺省「bank 未就绪→端点 503+bank_not_ready 披露」行为已有，保持）。
  3. 测试：一条装配断言（server 起动后 lessonrun 引擎持有真 PresetRunner 非-nil fake）；既有 511/514 测试零回退。
- 文件域：`agent/internal/chat/server.go`（装配段）、`agent/internal/lessonpreset/`（仅薄适配层+测试）、`coord/runs/LESSON-WIRING-1/`。
- 验收标准：`go build ./...`、`go vet ./internal/chat ./internal/lessonpreset`、`go test ./internal/chat ./internal/lessonpreset ./internal/lessonrun -count=1` 全 exit 0；回执 ≤10 行。
- 停止条件：两包接口形态对不齐需要改 511 或 514 的既有语义 → 停下报告差异。
- 领取：flash 子代理 `lessonwire516`；worktree `D:/Vit_DAW_wt_pc516` / 分支 `pc516-lessonwire`。
- 回执：2026-11-25 lessonwire516 完成，基线 main 0b4c9346（分支 pc516-lessonwire，worktree D:/Vit_DAW_wt_pc516，未提交未 push）。
  1. 装配：server.go New() 经 lessonPresetRunner()（kernel SendCommand 包装，测试缝 lessonKernelSendOverride）注入 lessonpreset 真实现；薄适配层 lessonpreset/adapter_run.go 满足 lessonrun.PresetRunner，两包既有语义/测试零改动（lessonrun 零触碰）。
  2. 缺省解析：bank→coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml（519 目标，未落=空注入）、corpus→coord/runs/LESSON-READINGS-1/readings.yaml（483 卷；seed 读数卷待主管裁不并）、manifest→coord/lesson-designs/music-creation-unit2/assets/seed-midi-manifest.json；存在性门控+cwd/exe 双锚回溯，env 显式值原样优先；bank_not_ready 503 披露零变化。
  3. 测试：新增 8 条全 PASS（适配层 5：A1 映射/重入 skips 不冒充 renamed/A2 映射/拍号表映射/loop fail-closed；chat 3：装配断言只读反射核 presets 非 nil 且=真适配器+nil kernel 不注入+缺省解析）；511/514 既有测试零回退。
  4. 验收命令全 exit 0：go build ./...；go vet ./internal/chat ./internal/lessonpreset；go test ./internal/chat ./internal/lessonpreset ./internal/lessonrun -count=1（chat 122.1s / lessonpreset 0.36s / lessonrun 0.67s 全 ok）。
  5. 挂账（不阻塞）：lessonrun.StepConfig loop 为拍、lessonpreset.LoopRegion 为秒，StepConfig 无速度字段——适配层 fail-closed 拒配（零命令下发，不折算不猜测）；缺省课无 loop 步零影响，启用 loop 需 511 additive 增速度来源，交主管另卡。
  6. 过程失败 3 次（AGENTS §8）：vet 1（测试 map 解构类型错）、test 2（反射比对用值类型非指针；重入场景误以已建轨起跑）——均测试侧断言构造缺陷，生产代码零改动即修复，无凑过。详见 coord/runs/LESSON-WIRING-1/PROGRESS.md。
- 验收：**PASS，合入 main `922d8e71`**（2026-11-25 晚窗）。主管复跑全 0；519 的 bank.yaml 恰在缺省路径=内容↔引擎↔预置贯通。loop 速度来源另卡。
