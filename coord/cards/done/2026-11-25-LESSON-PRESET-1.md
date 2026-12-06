# 514 LESSON-PRESET-1（课程线 A-5 + M-6）：答题区预置与进题切状态的固定脚本（零栈）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——503 拆卡 A-5 + M-6 并入；511 契约 §4.3 已冻结 PresetRunner 接口形态。509 已合入（白名单域空闲）。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 3 小时 / 依赖 511 契约（已冻结）；**实现放独立包，不写 lessonrun 包与 server.go**（511 实现在飞，同包冲突；接线随 511 合入后由主管小卡接上）。
- 目标：
  1. **新包 `agent/internal/lessonpreset`**：实现 511 契约 §4.3 的两件（结构对齐契约，包独立）：
     - `PresetAnswerArea`：A1 预置——add_track ×4（add_track 无命名参数，需 rename_track 两步，503 §5.3-5）+ set_mute ×4；名字闭集「答题一/答题二/答题三/鼓」、位置=现有轨之后（§5-5）；幂等（重入跳过已对名轨）；**学生原有内容零触碰**（负例测试：既有轨/clip/拍号不变）。
     - `EnterStepPreset`：A2 切状态——mute 切换（解静音该题答题轨、静音其余答题轨）+ 拍号（单值 set_time_signature 或表 set_time_signature_table，经内核/agent 命令面）+ transport 循环区间（实践步）；全部**绝对设定值**（从任何题跳任何题一致）；回执 PresetReceipt（unmuted/muted/meter/loop）。
     - 命令驱动经既有 kernel send 缝（仿 tutor_sim.go:574 先例）；`time_unit: "beats"` 显式传（今晚 d755adbb 教训，insert 类命令一律显式单位）。
  2. **M-6 两件**：`internal/legamedesign/compile_tables.go` tempo-and-meter 域按新课程闭包表增补（拍号表工具进域；闭包表是按课程登记的——新课程的表随本卡登记，v0 结构沿用）；`internal/edu/command.go` 的小节守门**维持 fail-closed**（time_sig_setting_count>1 时按小节寻址不可核对——补一条钉死测试防回归，不改行为）。
  3. **白名单**：勘察 goalrunner_chat.go 现有行（490 已加 transport.set_time_signature_table）——本卡命令族若已有行则零改，缺则补行+同型测试。
  4. 测试：预置幂等、原内容零触碰、切状态绝对性（连续两次进同一题/跳题后状态一致）、四轨命名与位置、M-6 两件。假内核供命令（仿 harness 测试先例）。
- 文件域：`agent/internal/lessonpreset/`（新包全部）、`agent/internal/legamedesign/compile_tables.go`（仅增补）、`agent/internal/edu/command.go`（仅当测试需要锚点注释；行为不改）+ 对应测试、`agent/internal/chat/goalrunner_chat.go`（仅当勘察出缺行）、`coord/runs/LESSON-PRESET-1/`。
- 验收标准：`go build ./...`、`go vet ./internal/lessonpreset`、`go test ./internal/lessonpreset ./internal/legamedesign ./internal/edu -count=1` 全 exit 0；回执 ≤15 行（diff 清单、命令退出码、白名单勘察结论、与 511 契约的对齐点、自行决定点）。
- 停止条件：命令面缺某操作（如 set_mute 不存在）→ 停下报告缺口与替代；compile_tables 的课程闭包表结构不支撑按课程登记 → 停下报告。
- 领取：flash 子代理 `lessonpreset514` 2026-11-25 晚派发；worktree `D:/Vit_DAW_wt_pc514` / 分支 `pc514-lessonpreset`。
- 回执：执行侧自提交 ff7e4a96：lessonpreset 两方法+M-6 两件+白名单勘察零改；三包全绿；自决五点见回执。
- 验收：**PASS，合入 main `b0708fca`**（2026-11-25 晚窗）。主管复跑三包一致。S18 参照内容预置挂账（需 insert 显式 time_unit）。
