# 裁定：549 E2E-ARTIFACT-UNTRACK-1 — pass（2026-11-28 晚窗，lead）

- 合入：main `77fa484a3`（**squash**，分支 `pc-549-e2e-artifact-untrack` @ `a64e8718f`）。squash 的原因：执行分支首个提交误把 44MB 的 vitest 日志加进历史（补丁提交已从最终树移除，blob 仍被分支历史引用）；常规 merge 会把它永久带进 main。已核：main 树不含该文件，坏提交不是 main 的祖先。
- 内容：10 个 e2e 脚本的工件目录改为 `coord/runs/<场景>/run_<时间戳>/`（`E2E_ARTIFACT_DIR` 可覆盖）；27 个纯运行工件移出跟踪并加入 `.gitignore`；3 个裁定类 md 保留跟踪。断言零改动（主管用关键字过滤核对）。
- 主管复跑全绿（worktree `a64e8718f`）：`lesson-conversation` e2e（18779）六断言、`lesson-conversation-practice` e2e（18780）五断言、vitest 1268 / 1268、build；跑完后工作区无被跟踪文件改动。
- 合入操作记录：主检出有 8 个被当日 e2e 运行改脏的被跟踪工件。先备份到仓库外（`D:\Vit_DAW_handtest\e2e-artifact-salvage-2026-11-28\`，逐字节核对 8/8），恢复到提交版本后 squash 合入，再把备份原样放回磁盘（逐字节核对 8/8）。这些路径现为被忽略的未跟踪工件，无数据丢失。
- 执行偏差登记：误把门 3 的全量 stdout 日志 add 进库（44MB）。教训：子代理只 add 源码与卡面，日志一律不进索引；主管合入前核分支历史里的大对象。
