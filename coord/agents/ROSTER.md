# 子代理名册（复用优先）

> **worktree 清理（2026-11-24 晚窗）**：D 盘写满后做了清理，下表里标 inactive 的旧行所列的 worktree 多数已移除——分支都在 main 里，续用时用 `git worktree add` 重建；未提交的内容保存在 `D:/Vit_DAW_backup/worktree_salvage_2026-11-24/`，经过与清单见 [清理记录](../reports/2026-11-24-disk-cleanup.md)。当晚仍在跑的行（490–493）与 `pc459`、`273impl` 的 worktree 未动。
> 用途：主管发卡前先查此表，优先 `send_message` 复用同一产线子代理；新卡/完结后更新。最后更新：2026-11-25 22:05（晚窗终态：500–523 全部合入归档；gate 收尾）（494、495、496、497、499 结案入册；498 领取入册）；此前：2026-11-25 00:22（497 领取入册——`planstore494` 同名新建）；上一版：2026-11-25 00:25（494 结案；495、496 领取入册；482、485–487 行的 worktree 列按清理后的实际更正）；上一版：2026-11-24 晚窗（482–489 全部结案入册；上一版：2026-11-22 晚窗（programs470/mount471 入册领取 470/471；seedfix464 结案、timbrev3_459 转候用户；ROSTER 终同步=11-22 gate 收尾债清偿）。

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `exec-handoff1206` | 自由态音源 handoff（Go） | D:/Vit_DAW_wt_pc524 / pc-free-state-target-1206（基线 cea49e493） | B2-A FIX-FREE-STATE-HANDOFF-TARGET-1 零栈 PASS 合入 `2b5e8964f`；真栈 s8 试听轨待 | inactive（待真栈） |
| `exec-sf2name1206` | SF2 程序名一致（harness） | D:/Vit_DAW_wt_lessonwire3 / pc-sf2-name-1206（基线 cea49e493） | B2-B FIX-PRESET-SF2-NAME-1 零栈 PASS 合入 `7f6d5eb01`；真栈 violin/808 待 | inactive（待真栈） |
| `exec-auditionctx1206` | 试听上下文透传（webui） | D:/Vit_DAW_wt_fixaudition / pc-active-audition-1206（基线 cea49e493） | B2-C FIX-ACTIVE-AUDITION-CONTEXT-1 零栈 PASS 合入 `e62d71dda`；真栈/浏览器待 | inactive（待真栈） |
| `exec-authority1206` | 工程窗权限开关（webui） | D:/Vit_DAW_wt_fixaudition / pc-project-authority-toggle-1206（基线 408829064） | D-PROJECT-AUTHORITY-TOGGLE-1 零栈 PASS 合入 `ffa52b4d2`；真栈/浏览器待 | inactive（待真栈） |
| `exec-click1206` | 课程试听节拍器（per-audition + 手动开关） | D:/Vit_DAW_wt_fixaudition / pc-click-toggle-1206（基线 `41cd72b91`） | FIX-AUDITION-CLICK-PER-AUDITION-1 合入 `b27e3c086`；FEAT-AUDITION-CLICK-TOGGLE-1 零栈 PASS 合入 `c55d1fdad`；真栈耳听/浏览器 E2E 待 | inactive（待真栈） |
| `exec-preset1206` | 音色面 Juicy SF/Surge 分支（harness/tools） | D:/Vit_DAW_wt_pc524 / pc-preset-sf2-face-1206（基线 049cce73e） | FIX-PRESET-FACE-JUICY-SF-1 零栈 PASS 合入 `eccb3b406`；真栈 128/25 回读+非静音待 | inactive（待真栈） |
| `convrail418` | 入口/对话流 UI | pc418-convrail / pc421-cross / pc426-settings / pc428-window / pc429-motion / pc430-motion / pc431-motion | 431 左栏 800ms | inactive（可续） |
| `legameparse423` | 乐局 Go 线（W01） | pc423-parse / pc424-compile / pc425-bind | 425 零栈绑定；真栈腿待栈位 | inactive（可续） |
| `score397stack` | 评分绑定/真栈 | pc397-merge / codex/score-binding-397-integ | 397 真栈 PASS | inactive（可续） |
| `materials420` | 教学材料线 | pc420-materials | 420 材料批2-4 PASS | inactive（可续） |
| `railb1` | 入口壳层 B1 | pc417-rail | 417 B1 PASS | inactive（可续） |
| `convopen419` | agent 组合工具 | pc419-open | 419 conversation_open PASS | inactive（可续） |
| `w02clip` | W02 乐局上下文/clip | pc432-clip / codex/w02-a1a-clip-432 | 432 A1a PASS 66ad1d66 | inactive（可续） |
| `w02ctx` | W02 课程上下文注入 | pc432-context / codex/w02-a1b-context-432 | A1b + free-state/diag fix dcee3135 | inactive（可续） |
| `w02real` | W02 真栈旅程 | pc432-real / codex/w02-a1c-real-432 | 432 A1c PASS 20cb3657 | inactive（可续） |
| `w02ht` | W02 手测 prep | pc434-handtest / codex/w02-a1-handtest-434 | 434 same-stack prep（产品 v0 superseded） | inactive（可续） |
| `tutorsrv` | TUTOR-SIM 导师循环 | pc435-tutor / codex/tutor-sim-1-435 | 435 TUTOR-SIM-1 PASS 97708aee | inactive（可续） |
| `tutorui` | TUTOR-SIM UI 控件 | pc436-ui / codex/tutor-sim-2-ui-436 | 437 widgets 执行完成 b0c83c85（待手测） | inactive（可续） |
| `tutorprod438` | TUTOR-SIM 生产节点 | （未建——勘察停卡） | 438 勘察停卡：音频材料前提推翻，证据 coord/runs/TUTOR-SIM-4/ | inactive（可续，拆卡后领新腿） |
| `tutorprod438b` | TUTOR-SIM 生产节点 | pc438b / port/tutor-sim-4-438b（基线 841b9ef4） | 438 v2 续任实现完成：v1 schema+MIDI 材料装载+webui 材料卡，三门绿合入 main（950f1695→51eff149），done 待验收，证据 coord/runs/TUTOR-SIM-4/v2/ | inactive（待验收，可续真栈腿） |
| `w02fb` | W02 A2a 作品反馈装置 | pc433-feedback / codex/w02-a2a-feedback-433 | A2a device 073d5f37（真回合未跑） | inactive（可续） |
| `combo422` | 422 跨工作树验证装置 | pc422-combo / codex/conv-cross-combo-422 | 422 真栈 PASS 218dff3c | inactive（可续） |
| `scorecard441` | SIM 线对话流谱面卡 | pc441-scorecard / pc441-scorecard（基线 cd6032c7） | 441 SIM-MUSIC-WIDGET-1 零栈执行完成：谱面卡（midiScore 装置解析+renderScoreInto 复用）三门绿合入 main（d9daabf3→08f24c7b），done 待验收，证据 coord/runs/SIM-MUSIC-WIDGET-1/ | inactive（待验收，可续真栈数据链腿） |
| `scorexfer440` | YUE 纯器乐谱迁移线 | pc440 / scorexfer440（基线 7e77c7b7） | 440 腿A+腿B 零栈执行完成：金样对账逐字节（197→0/78→275）+两段式接线，两门绿合入 main（05be3d6f），done 待验收，证据 coord/runs/YUE-INSTRUMENTAL-SCORE-TRANSFER-1/ | inactive（待验收，可续腿C 真栈腿） |
| `forge334` | goal_status 伪造面清扫（chat 决策应答面） | pc334forge / port/goalstatus-forgery-sweep-1（基线 948d7b1c） | 334 全树普查+同型修 5 处（三罐头兜底+no_candidate+F4 finalize 回填/运行时双守卫）：红 4/4 活体复现→绿 7/7，chat 全包绿合入 main（c656d675→9c0fd8c3），done 待验收，证据 coord/runs/FIX-GOALSTATUS-FORGERY-SWEEP-1/ | inactive（待验收，可续同族存疑站点清扫） |
| `sighyg331` | VST3 信令卫生线（C++ engine） | wt_pc331 / pc331-sighyg（engine 分支 pc331-sighyg 在主模块仓库 .git/modules/tracktion_engine） | 331 VST3-SIGNAL-HYGIENE-1 零栈执行完成：engine 98fb0200（守卫模式感知+VIT331_SETUP/SIGNAL 断言面，env 门 VIT331_CONSISTENT_SETUP 默认关），四门绿（configure/冷构建/go build/定向 go test），done 待验收（真栈腿 lead 留决策侧），证据 coord/runs/VST3-SIGNAL-HYGIENE-1/ | inactive（待验收，可续真栈腿/翻默认） |
| `leaseparam442` | ps1 装置 lease 门卫生线 | pc442-lease / pc442-lease（基线 d170d36a） | 442 STACKLEASE-OWNER-PARAM-1 零栈执行完成：5 装置收口（owner 参数化+记录行解析容错+拒绝可诊断，entry388/restore403 硬编码清零）+自测 18 案×3 副本绿，合入 main（b71a37df→c6ce90bb），done 待验收，证据 coord/runs/STACKLEASE-OWNER-PARAM-1/ | inactive（待验收，可续装置面同族卫生） |
| `scorefollow398` | 谱面选轨同步线（scoreworkbench） | pc398follow / pc398-follow（基线 36a0bc1d） | 398 SCORE-GUI-FOLLOW-1 零栈执行完成：两入口选择同步（边沿触发跟随+select_track 回写核对+dirty 待切防抢回/busy defer/跨工程清簿记），三门绿合入 main（31eff44e→56ea1732），done 待验收，证据 coord/runs/SCORE-GUI-FOLLOW-1/ | inactive（待验收，可续真栈 Godot 装配腿） |
| `livescore443` | SIM 线谱面 live 数据链 | pc443livescore / pc443-livescore（基线 479d328c） | 443 SIM-LIVE-SCORE-LINK-1 零栈执行完成：material_score 只读回读端点（ParseMidi 复用，零内核命令）+App 容器 tutorScoreLoader 接线（receipt 扩展 conversationID），四门绿（vitest 846/846）合入 main（0c3ebd73），done 待验收（真栈手测留 lead），证据 coord/runs/SIM-LIVE-SCORE-LINK-1/ | inactive（待验收，可续真栈手测随行腿） |
| `inputtype444` | 导师步骤卡输入型线 | pc444input / pc444-input（基线 0a1e409b，worktree D:/Vit_DAW_wt_pc444input） | 444 TUTOR-INPUT-TYPE-1 零栈执行完成：workflow_data.answer_kind（expect 纯数字判定，v0 缺省 number）+ TutorStepCard 数字/文本框自适应，四门绿合入 main（7195a8b1→b5f7b6ab），done 待验收，证据 coord/runs/TUTOR-INPUT-TYPE-1/ | inactive（待验收，可续真栈手测腿并入 443 窗口） |
| `draftct400` | 400 草稿契约只读设计线 | 主仓（零生产代码，无 worktree） | 400 SCORE-DRAFT-CONTRACT-1 只读契约交付：CONTRACT.md（三方案比对推荐 C=.mid 载荷+专属 manifest 存 V2 store、契约要素 9 项、往返矩阵 R1-R16、子卡建议 5、取舍点 T1-T9），证据 coord/runs/SCORE-DRAFT-CONTRACT-1/ | inactive（可续实施子卡先期设计答疑） |
| `cfgiso351` | 内核配置目录隔离线（C++ 内核+装置脚本） | pc351 / pc351-cfgiso（基线 4d785180，worktree D:/Vit_DAW_wt_pc351） | 351 REC-ISOLATION-CONFIGDIR-1 零栈执行完成：resolveConfigDirectory() env 优先/fail-open（VitHeadlessService 零改动+prependRecentProject 本体未动）+新单测 env 两态/字节级零漂移+三装置脚本注入/种子双分支/teardown 亲证，build exit 0+ctest 16/16 合入 main（4d785180→85019adf），done 待验收，证据 coord/runs/REC-ISOLATION-CONFIGDIR-1/ | inactive（待验收，可续真栈烟测腿候栈窗） |
| `entry413` / `ringfix416` / `presmerge412` / `producer410` / `ready411` | 窗口线旧执行 | 各自 worktree | 已结案 | inactive（一般不再复用） |
| `clipstrip399` | 谱面轨内 clip 小条线（scoreworkbench） | pc399clipstrip / pc399-clipstrip（基线 cc33c6f3，worktree D:/Vit_DAW_wt_pc399clipstrip） | 399 SCORE-CLIP-STRIP-1 零栈执行完成：轨内 clip 时间小条（真实 start/end 百分比几何+点选走 397 守卫+重叠/空轨/删除失效诚实显示），三门绿合入 main（cc33c6f3→bca7c96f），done 待验收（真栈回归留 lead），证据 coord/runs/SCORE-CLIP-STRIP-1/ | inactive（待验收，可续真栈回归腿） |
| `kname363` | 内核命令面/新建链名实线（C++ 内核+agent 接线） | pc363-kname / pc363-kname（基线 8b8fbaac，worktree D:/Vit_DAW_wt_pc363kname） | 363 KERNEL-NEWPROJ-NAME-1 零栈执行完成：new_project 可选 project_name（fail-closed+vit_project_name edit-state 属性+boot/reload 净化+状态面披露）+shadow/ui_state/webui 名实链+VitProjectNameTests，四门绿合入 main（8b8fbaac→4e24ec3d），done 待验收（真栈烟测+手测留 lead），边界③豁免登记候裁定，证据 coord/runs/KERNEL-NEWPROJ-NAME-1/ | inactive（待验收，可续真栈烟测腿） |
| `e2eskel445` | webui E2E 装置骨架线 | pc445-e2e / pc445-e2e（基线 1ae9c04a，worktree D:/Vit_DAW_wt_pc445e2e） | 445 E2E-WEBUI-SKELETON-1 零栈执行完成：agent/webui/e2e/ 浏览器级 DOM 旅程烟测装置（mock agent HTTP 脚本序列+vite dev+Playwright Chromium headless；tutor 全旅程场景 1 六点断言；test:e2e 连续 4 run exit 0；data-testid 钩子 0 处），三门绿合入 main（1ae9c04a→cc636005），done 待验收，证据 coord/runs/E2E-WEBUI-SKELETON-1/ | inactive（待验收，可续 E2E-WEBUI-1 后续场景腿） |
| `e2escn446` | webui E2E 场景扩展线（续 445 产线） | pc446-e2e（worktree D:/Vit_DAW_wt_pc445e2e 续用） | 446 done 主管验收 PASS（2026-11-21：9 断言+三门绿双树复跑+抽审零弱化；merge d626dd06） | inactive（可续 E2E-WEBUI-1 后续场景腿；注意真栈在线时 E2E_MOCK_PORT 覆盖） |
| `playerrecon447` | 播放器命令面勘察线（W06/W07 前置） | 主仓只读（零生产代码） | 447 W06-PLAYER-CMD-RECON-1 勘察交付 done 待验收（REPORT.md 203 行+草案 2 张；2026-11-21 free） | inactive（可续 W06/W07 实施线） |
| `pristine448` | 新建链 pristine 豁免线（续 kname363 产线） | pc448-pristine（worktree D:/Vit_DAW_wt_pc363kname 续用） | 448 done 零栈 PASS（2026-11-21：六门判据 fail-closed+宿主 cmake/ctest 过；merge 19a61449+宿主 0f72887；真栈腿并 363 手测窗） | inactive（可续同线） |
| `beatpad457` | W07 Tap 节拍控件线 | pc457-beatpad（worktree D:/Vit_DAW_wt_pc457） | 457 done 主管验收 PASS（907 测+抽审 40/40；merge 45d0cc21） | inactive（可续 beatPad 消费端接线） |
| `playerab456` | W06 播放器 A/B 线 | pc456-playerab（worktree D:/Vit_DAW_wt_pc456） | 456 done 主管验收 PASS（954 测+抽审 45/45；merge 0ec92f0c；真栈互斥烟测留 lead） | inactive（可续 W06 后续） |
| `stylemap460` | 中文 style 映射线 | pc460-stylemap（worktree D:/Vit_DAW_wt_pc460） | 460 done 主管验收 PASS（7 用例+复跑亲证；merge 96c58c6e；真栈听核留 lead） | inactive |
| `godotrefresh463` | Godot 回刷线（仓外 Godot 仓域） | pc463-godotrefresh（D:/Godot/project/vit-daw-frontend） | 463 done 主管验收 PASS（Godot f3e68ac；用户复测候窗） | inactive（可续 Godot 域） |
| `presetwire461` | 预设对话接线线 | pc461-presetwire（worktree D:/Vit_DAW_wt_pc461） | 461 done 主管验收 PASS（抽审 TestPreset 绿；演示重跑候 464 后合并窗） | inactive |
| `seedfix464` | 种子 MIDI 修复线 | pc464-seedfix（worktree D:/Vit_DAW_wt_pc464） | 464 done 主管验收 PASS（verify 10/10；f9f14eb7→main 81918791；真栈重渲+alias 环+音区听核留 lead/用户） | inactive |
| `timbrev3_459` | M2 音色预设直选线（续 384 srcpreset 产线） | pc459-timbrev3（worktree D:/Vit_DAW_wt_pc459） | 459 真栈腿 PASS 候用户终选（capture 6/6+样本 6 枚 LISTENING）；11-22 用户「先别调了」挂起，重开时续用（2026-11-24 用户裁定删除其内核运行日志 22 GB；音色音频 88 MB、预设抓取与笔记保留） | inactive（候用户） |
| `draftstore449` | 谱面草稿存储线（400 子卡链） | pc449-draftstore（worktree D:/Vit_DAW_wt_pc449draft） | 449 done 主管验收 PASS（18 用例+fork 前提验证；22b9fbcc→b2bfef3d；主管复跑亲证） | inactive（产线由 draftbridge450 接棒） |
| `draftbridge450` | 谱面草稿工具面线（续 449 产线） | pc450-draftbridge（worktree D:/Vit_DAW_wt_pc449draft 续用） | 450 done 主管验收 PASS（4 命令+两上裁点裁定；9a57ee6f→c1b73846） | inactive（产线由 draftui451 接棒） |
| `nonrt455` | 渲染 nonrt 生效链线（331 回炉） | pc455-nonrtreach（engine 仓；主仓 worktree wt_pc455） | 455 done 零栈 PASS（勘察定谳时序错位+修法落地；989e5638；真栈矩阵候 lead） | inactive（可续真栈腿随行） |
| `draftui451` | 谱面草稿 UI 线（续草稿产线） | pc451-draftui（worktree D:/Vit_DAW_wt_pc451） | 451 done 主管验收 PASS（979 测+抽审 136/136；merge f01f2bc4） | inactive（可续 452/453 同域） |
| `pitchdrag462` | 谱面编辑交互线 | pc462-pitchdrag（worktree D:/Vit_DAW_wt_pc462） | 462 done 主管验收 PASS（989 测+抽审 146/146；merge 651681af；用户复测候窗） | inactive |
| `programs470` | VST3 预设通道线（内核域） | pc470-programs（worktree D:/Vit_DAW_wt_pc470） | 470 done 零栈段 PASS 合入 68bc4b30（2792020f→merge；真栈腿走 472 装置+lead 窗） | inactive |
| `mount471` | SIM 音乐控件挂载线（webui） | pc471-mount（worktree D:/Vit_DAW_wt_pc471） | 471 done 主管验收 PASS 合入 f3260ff5（249d5d0e→merge；用户手测+真栈 set_tempo 腿候窗） | inactive |
| `stackleg472` | 470/457 真栈腿装置线 | pc472-stackleg（worktree D:/Vit_DAW_wt_pc472） | 472 done 整卡 PASS（374aa998→merge；真栈窗 runs1-7 收口含装置 v2/v3 主管迭代）；Leg B 回读路径小修候卡 | inactive |
| `presetlib473` | 预设库清点+音色实验装置线 | pc473-presetlib（worktree D:/Vit_DAW_wt_pc473） | 473 done 整卡收口（40cb3e86/c96cabfe/b25d9777 三轮合入；装置 7 笔现场修由 lead 侧落 main）；可续预设对话面产品化接线线 | inactive |
| `journeyrecon474` | DG2 旅程装置勘察线（JOURNEY-1 建设卡前置） | 主仓只读（零生产代码，无 worktree） | 474 勘察 PASS（2026-11-23；J1–J10 锚点图+三卡串行方案；R1/R4 上交用户） | inactive（可续 JOURNEY 建设卡同线） |
| `canaryrecon475` | 作曲 canary 勘察线 | 主仓只读（零生产代码，无 worktree） | 475 勘察 PASS（2026-11-23；§9 12 行证实 7/部分 4；canary 7/11 步现有工具可做） | inactive（可续作曲线） |
| `timbreear476` | 音色耳朵描述子线（纯 Python 零栈，实验装置） | pc476-timbreear / D:/Vit_DAW_wt_pc476（基线 a5dae8db） | 476 零栈金样 PASS 合入 0b647d99（真实素材验证待独奏渲染） | inactive（可续 476 续卡同线） |
| `eargate477` | 耳朵门渲染装置线（473 装置同族，实验装置） | pc477-eargate / D:/Vit_DAW_wt_pc477（基线 a5dae8db） | 477 零栈段 PASS 合入 693137eb（library/sweep+sustain；真栈跑腿留 lead 窗） | inactive（可续音色实验装置同线） |
| `bridge478` | 模拟课补全勘察线（展前 P0 前置） | 主仓只读（零生产代码，无 worktree） | 478 勘察 PASS（2026-11-23；缺项清单+三方案+四张实施卡） | inactive（可续模拟课实施卡同线） |
| `planct479` | 作曲计划契约设计线（沿 400 模式） | 主仓只读（零生产代码，无 worktree） | 479 契约草案 PASS（2026-11-23；T2/T8 候用户裁定） | inactive（可续作曲线实施卡答疑） |
| `midiexp480` | 多轨 MIDI 导出线（agent-local 工具） | pc480-midiexport / D:/Vit_DAW_wt_pc480（基线 c5cec297） | 480 done PASS 合入（build + 三包测试主管复跑） | inactive（可续作曲线实施卡） |
| `sampling481` | LLM 采样配置线 | pc481-samplingcfg / D:/Vit_DAW_wt_pc481（基线 c5cec297） | 481 done PASS 合入 e17d1c3c（build/test/vet 主管复跑全 0） | inactive（可续 llm 包同线） |
| `materials482` | 教学材料修复线（续 420 / 464 产线） | pc482-materialfix / worktree 已在清理中移除（分支保留） | 482 LESSON-MATERIAL-FIX-1 done PASS 合入 ef8d7035（三轮：R1 卡面标准通过→验收查出前提错误→R2 停止报告纠正主管读数→R3 按原页读数重制；五条材料可消费，未听核） | inactive（可续材料重做同线） |
| `readings483` | 教学材料读数线（放大取证显式读数） | pc483-readings / D:/Vit_DAW_wt_pc483（基线 = 11-24 晚窗领取提交） | 483 LESSON-READINGS-1 done PASS 合入 62fa317a（14 条显式读数 + 91 张取证图 + 差异表；不确定 2 处；约 2600 万 token） | inactive（可续读数答疑） |
| `rebuild488` | 材料重做线（按读数生成 MIDI，续 464 / 482 产线） | pc488-rebuild / D:/Vit_DAW_wt_pc488（基线 = 11-24 晚窗领取提交） | 488 LESSON-REBUILD-1 done PASS 合入 361aaa40（生成器 + 独立验证器 + 14 条 _v2 MIDI + catalog 42 条；主管独立核对 7 条；未听核） | inactive（可续听核修正同线） |
| `govet489` | Go vet 卫生线 | pc489-govet / D:/Vit_DAW_wt_pc489（基线 = 11-24 晚窗领取提交） | 489 FIX-GO-VET-UNREACHABLE-1 done PASS 合入 5b0c5270（删两处死代码；chat 包 go vet 恢复 exit 0） | inactive |
| `agentsig490` | agent 拍号表工具面线（M-2，续 375 的 agent 侧） | pc490-agentsig / worktree 已在合入后移除（基线 = 11-24 晚窗领取提交） | 490 AGENT-TIMESIG-TABLE-1 done PASS 带偏差合入 d18a431c（catalog / harness 入口校验 / chat 白名单 / presenter；go vet 的 harness 基线既有 unsafeptr 告警属域外、良性） | inactive（可续 M-6 课程接线同线） |
| `pickupgo491` | 材料弱起线（Go tutorsim + 生成器） | pc491-pickupgo / worktree 已在合入后移除（基线 = 11-24 晚窗领取提交） | 491 MATERIAL-PICKUP-GO-1 done PASS 合入 b11bf005（MIDI marker VIT_PICKUP_BEATS + Go 解析 + 响应 pickup_beats；主管核标记字节与复跑全 0） | inactive（可续弱起同线） |
| `pickupweb492` | 谱面弱起线（webui，续 486 产线） | pc492-pickupweb / worktree 已在合入后移除（基线 = 11-24 晚窗领取提交） | 492 SCORE-PICKUP-WEB-1 done PASS 合入 cf8d371d（两轮：R1 把拍号表原点定在弱起结束处，主管读 diff 查出与线格式不一致；R2 统一到谱的起点并加三入口收敛测试；1105 用例与 5 个 e2e 场景全过） | inactive |
| `e2edir493` | e2e 工件目录卫生线 | pc493-e2edir / worktree 已在合入后移除（基线 = 11-24 晚窗领取提交） | 493 E2E-ARTIFACT-DIR-1 done PASS 合入 ded0f646（三个旧场景脚本的工件目录改仓库内相对路径；主管复跑 4/4，合入后主检出 5/5） | inactive |
| `planstore494` | 作曲计划存储线（Go，新包 compositionplans） | pc494-planstore、pc497-planfork / worktree 均已在合入后移除（分支保留） | 494 COMPOSITION-PLAN-STORE-1 PASS 合入 03abfdf5；497 COMPOSITION-PLAN-FORK-IMMUTABLE-1 PASS 合入 2b618b11（一轮过：先跑红再加跳过规则；主管用自己的探针独立验证） | inactive（可续存储侧同线） |
| `legamefix499` | Go 测试卫生线 | 500 的 worktree 已在合入后移除（分支 pc500-testlogs 保留） | 500 FIX-TEST-AGENT-LOGS-1 PASS 合入 f0951d51（2026-11-25 晚窗，一轮过；主管复跑四门全 0）；前作 499 PASS 合入 b7678b03 | inactive |
| `planbridge495` | 作曲计划工具面线（Go harness / tools，494 之上的工具与核对） | pc495-planbridge / worktree 已在合入后移除（分支保留） | 495 COMPOSITION-PLAN-BRIDGE-1 PASS 合入 4a6840e3（两轮：第一轮实现与核对逻辑无异议；执行侧登记「工具面不暴露决定日志追加」，主管裁定为缺口，第二轮补上 append_decisions） | inactive（可续工具面同线） |
| `planlife498` | 作曲计划生命周期线（Go harness 集成测试） | pc498-planlife / worktree 已在合入后移除（分支保留） | 498 PLAN-LIFECYCLE-1 PASS 合入 951d709c（一轮过，约 9 分钟；6 个生命周期测试，没有改生产代码，没有暴露缺陷） | inactive |
| `planinject496` | 作曲计划注入线（Go contextruntime / chat / agentloop） | pc496-planinject / worktree 已在合入后移除（分支保留） | 496 COMPOSITION-PLAN-INJECT-1 PASS 合入 713090d2（两轮：第一轮实现无异议，执行侧如实登记自由态中性轮会剥掉该键的覆盖边界；主管扩域加 agentloop/helpers.go，第二轮照 lesson overlay 三步带法补齐） | inactive（可续注入侧同线） |
| `meterrecon484` | 拍号与节拍器勘察线 | 主仓只读（零生产代码，无 worktree） | 484 METER-CHANGE-RECON-1 done PASS（2026-11-24：引擎原生支持多段拍号点、内核节拍器自动跟随；拆卡 M-1..M-6；主管抽查 7 处锚点属实） | inactive（可续拍号实施卡同线答疑） |
| `planinj502` | 行为指导线（续 496 产线） | worktree 已清（分支 pc502-discipline 保留） | 502 整卡闭环：第一步草案 PASS+第二步落位 PASS 合入 `e9c79964`（甲版用户定案；v3→v4；锁定测试零弱化；真实 LLM 行为验证候真栈窗） | inactive（可续 502 验证轮） |
| `lessonrecon503` | 模拟课清单勘察线（续 478 产线） | worktree 已清（分支 pc503-lessonrecon 保留） | 503 LESSON-ACCEPT-RECON-1 PASS 合入 d90668f1（2026-11-25 晚窗；45 行全覆盖、两技术未知定谳、拆卡 18 张；主管抽查三锚点属实） | inactive（可续课程实施卡同线） |
| `stackdev501` | 真栈烟测装置线（续 472 装置先例） | worktree 已清（分支 pc501-devices 保留） | 501+504 装置腿 PASS 合入 `f7354909`（2026-11-25 晚窗；两脚本+两开关接线；干跑全 0；四自决点主管裁可接受） | inactive（可续真栈装置同线） |
| `lessonbank505` | 课程线 A-1 题库线 | worktree 已清（分支 pc505-lessonbank 保留） | 505 LESSONBANK-1 PASS 合入 76ba19ff（S1–S11 复算全一致；三统计表差异挂 D-4 对账） | inactive（可续 A-3/D-4 同域） |
| `lessonjudge506` | 课程线 A-2 判定器线 | worktree 已清（分支 pc506-lessonjudge 保留） | 506 LESSONJUDGE-1 PASS 合入 3d735500（主管复跑 34/34 一致） | inactive（可续课程线同域） |
| `drum44-507` | 课程线 D-2 鼓模板线 | worktree 已清（分支 pc507-drum44 保留） | 507 LESSON-DRUM44-1 PASS 合入 f941c978（主管重生成幂等复验） | inactive（可续模板同域） |
| `scorehi508` | 课程线 W-2 谱面高亮线（scoreworkbench 域续任） | worktree 已清（分支 pc508-scorehi 保留） | 508 SCORE-HIGHLIGHT-1 PASS 合入 70582558（主管三门复跑全绿） | inactive（可续 W 组同域） |
| `complanvis509` | chat 工具可见性线（续 490 白名单先例） | worktree 已清（分支 pc509-complanvis 保留） | 509 CHAT-COMPLAN-VISIBILITY-1 PASS 合入 5faebd0b（路由定谳+加法修法+四测；模型面名/命令面名差异候裁定） | inactive（可续同族白名单） |
| `kernaudition510` | 内核命令面线（续 485 先例） | worktree 留作内核域续任（分支 pc510-kernaudition/pc515-gapfix 保留） | 510 材料试听命令 PASS 合入 `df151479`；515 跳段拍号修复 PASS 合入 `8639528f`（红→绿单点修；主管复跑 19/19） | inactive（可续内核域） |
| `lessonrun511` | 课程流程引擎线（A 组） | worktree 已清（分支 pc511-lessonrun/pc522-looptempo 保留） | 511 整卡 PASS 合入 `f7048a3e`（契约→冻结→实现一晚贯通）；522 循环速度 additive PASS 合入 `a73d6bcd` | inactive（可续 lessonrun 域） |
| `seedread512` | seed 读数门线（readings483 续任） | worktree 已清（分支 pc512-seedread 保留） | 512 SEED-READINGS-1 PASS 合入 b13c5190（对拍零差异+取证链完整） | inactive |
| `lessonrender513` | 材料渲染装置线（472/473 先例） | worktree 已清（分支 pc513-lessonrender 保留） | 513 整卡 PASS：装置+渲染腿 19/19 NON-SILENT（三段迭代：instantiate track_id/tally 回写/SHEET 覆写/内核跳段缺陷转 515）；P1 材料门用户听核通过 | inactive |
| `lessonpreset514` | 课程线 A-5 预置线 | worktree 已清（分支 pc514-lessonpreset 保留） | 514 LESSON-PRESET-1 PASS 合入 `b0708fca`（预置+M-6 闭包表+edu 守门钉死） | inactive（可续 lessonpreset 域） |
| `lessonwire516` | 课程线接线缝合线 | worktree 已清（分支 pc516-lessonwire 保留） | 516 LESSON-WIRING-1 PASS 合入 `922d8e71`（真 PresetRunner 注入+缺省路径；内容↔引擎↔预置贯通） | inactive |
| `softrev517` | 软条件评议线（A-4） | worktree 已清（分支 pc517-softreview 保留） | 517 LESSON-SOFTREVIEW-1 PASS 合入 `dfe170a6`（四红线测试锚定；装配点随装配卡） | inactive |
| `matlisten518` | 材料试听控件线（W-4，audioPlayer 域续任） | worktree 已清（分支 pc518-matlisten 保留） | 518 LESSON-AUDITION-WIDGET-1 PASS 合入 `5fdff300`（只读端点+互斥不扩面+e2e 7/7） | inactive（可续 audioPlayer 域） |
| `bankcontent519` | 题库内容线（D-4） | worktree 已清（分支 pc519-bankcontent 保留） | 519 LESSONBANK-CONTENT-1 PASS 合入 `9a996a23`（28 题三验全过；对账表三处全定位） | inactive（可续内容修订） |
| `lessonbank521` | 题库 additive 线（505 产线续任新会话） | worktree 已清（分支 pc521-bankadd 保留） | 521 LESSONBANK-ADDITIVE-1 PASS 合入 `dc7da4f1`（highlight+三验第[5]门+32 题） | inactive |
| `lessonpanel520` | 课程面板线（W 组主体） | worktree 已清（分支 pc520-lessonpanel 保留） | 520 整卡 PASS 合入 `bb138056`（契约→冻结→实现→合入；限额截停一次续完；面板 15 文件+E14+e2e 8 章节 88 断言） | inactive（可续 W-1 尾工：待补 3 场景与 teach 相位材料卡） |
| `mataudfix523` | 材料试听装置修复线（518 线续任） | worktree 已清（分支 pc523-mataudfix 保留） | 523 MAT-AUD-GALLERY-FIX-1 PASS 合入 `bbb9aee2`（装置页落库+api.ts 错误体透传恢复；§11 截停-扩域标准流程） | inactive |
| `lessonwire524` | 课程引擎装配线（516 产线续任） | worktree 留存 / pc524-lessoninject（已合入 af3cc8e8） | 524 PASS 合入（2026-11-26 早窗；主管复跑三门+主检出复跑） | inactive（可续同线） |
| `beatpad525` | 节拍器内核统一线（457 产线续任） | D:/Vit_DAW_wt_pc525 / pc525-beatkernel（续用，基线换当前 main） | 525 重发执行中（2026-11-26：解堵 528+529 已合入，原契约全拼得出） | active |
| `kernclick528` | 内核命令面线（510/515 产线续任） | worktree 留存 / pc528-clickdisc（已合入 e20d5fd4） | 528 PASS 合入（单行披露+闭包测试 target+红探针；ctest 20/20 主管复跑） | inactive（可续同线） |
| `shadowadd529` | shadow 投影透传线 | worktree 留存 / pc529-shadowmusic（已合入 2f3ae047） | 529 PASS 合入（四键白名单 fail-honest；主管复跑三门全 0） | inactive（可续同线） |
| `lessonpanel526` | 课程面板尾工线（520 产线续任） | worktree 留存 / pc526-lessontail（已合入 d86fc084） | 526 goal1+3 PASS 合入；goal2 停止正确转 530（2026-11-26 早窗） | inactive（可续同线） |
| `finalver527` | W-5 成曲两版对比线（511 产线续任） | worktree 留存 / pc527-finalver（已合入 62eab688） | 527 契约+实现整卡收口（装置已交付候主管真栈腿；D6 真 TrackNotesReader 落地解堵 E4） | inactive（可续真栈腿随行） |
| `teachmat530` | teach 材料全链线（lessonpanel526 续任） | worktree 留存 / pc530-teachmat（已合入 38eb0137） | 530 PASS 合入（瘦身载荷+manifest+资产+材料卡+e2e；主管复跑全门全 0） | inactive（可续同线） |
| `e2estab531` | e2e 稳定性取证线 | worktree 留存 / pc531-e2estab（已合入 ed408ec0） | 531 PASS 合入（三重根因+R1-R3 加固；主管复跑 8/8；同型 7 场景低危债登记） | inactive（可续同线） |
| `kerneltimesig485` | 内核拍号表命令面线（C++ 内核，续 375 产线） | pc485-timestable / worktree 已在清理中移除（分支保留） | 485 KERNEL-TIMESIG-TABLE-1 done PASS 合入 512b3609（两轮：命令面与披露 + 测试组 E；非整拍起点 fail-closed；主管复跑 ctest 18/18 与主程序构建；真栈行为归 M-5） | inactive（可续 M-2 / M-5 同线） |
| `scoremeter486` | 谱面拍号表线（webui scoreworkbench / midiScore / projectService） | pc486-scoremeter / worktree 已在清理中移除（分支保留） | 486 SCORE-METER-MAP-1 done PASS 合入 2b7fdbd6（R1 停止报告→主管改卡→R2：模型带拍号表、按小节推导与渲染、material_score 透传、e2e 场景；1054 用例与 4 个 e2e 场景全过） | inactive（可续弱起偏移卡同线） |
| `gomiditsig487` | 材料谱面拍号线（Go tutorsim / chat tutor_sim） | pc487-tutortimesig / worktree 已在清理中移除（分支保留） | 487 TUTORSIM-TIMESIG-1 done PASS 合入 f4eca4f7（带偏差：go vet chat 的基线既有失败另开 489） | inactive |

## 2026-11-26 晚（DSH 会话，deepseek-flash；均已合入，行由 11-27 主管从「复用规则」段后归位）

| owner | 产线 | 模型 | worktree | 分支 | 状态 |
|---|---|---|---|---|---|
| `lessondoc1` | 课程线 P1 乐局文档加载/绑定/gate | deepseek-flash | D:/Vit_DAW_wt_lessondoc1 | pc-lessondoc-1 | 完成并合入 |
| `teachcontent1` | 课程线 P3a 讲稿内容 | deepseek-flash | D:/Vit_DAW_wt_teachcontent1 | pc-teachcontent-1 | 完成并合入 |
| `teachprompt1` | 教学环 prompt（ruleset.v5） | deepseek-flash | D:/Vit_DAW_wt_teachprompt1 | pc-teachprompt-1 | 完成并合入 |
| `versionb1` | B 版三轨真编配 | deepseek-flash | D:/Vit_DAW_wt_versionb1 | pc-versionb-1 | 完成并合入 |
| `lessonsync1` | 面板相位外部刷新 | deepseek-flash | — | — | 完成并合入 |
| `lessonimg1` | 讲稿教材图端点与面板渲染 | deepseek-flash | D:/Vit_DAW_wt_lessonimg1 | pc-lessonimg-1 | 完成并合入 |

## 2026-11-27 展演排期（ZCode PC 主管会话，GLM 子代理——**派发未经用户授权，已按用户指令全部停止**）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `pickerd1` | 启动台/宿主桥（webui launcher + VitShell） | D:/Vit_DAW_wt_d1picker / pc-lesson-d1-picker；D:/Godot/vit-daw-frontend-wt-d1 / vitshell-lesson-picker-d1 | 533-D1 合入 `0354e662` / `f3b410c` | inactive（真栈手测+D2 留明天窗口） |
| `lessonredo` | 课程引擎/面板（lessonrun + lesson） | D:/Vit_DAW_wt_d4redo / pc-lesson-d4-redo | 533-D4 重做展前最小修复 | **已收回**（同上） |
| `macrecon` | Mac 移植前置勘察（只读） | 主仓只读（零生产代码，无 worktree） | 536 MAC-PORT-RECON-1 | **已收回**（无结论；留未跟踪 `coord/runs/MAC-PORT-RECON-1/PROGRESS.md`） |
| `llmloop535` | 真 LLM 教学环装置线 | D:/Vit_DAW_wt_535llmloop / pc-535-llm-loop（基线 2d8bab693） | 535 装置腿实现完成 `787ee026f`（未合入 main） | inactive（真栈窗验证后合入） |
| `lessonwire` | 教学工具接线（Go） | D:/Vit_DAW_wt_llmwire / pc-lesson-llm-wire（基线 20463469a） | LESSON-LLM-WIRE-1 合入 `e4060af2f` | inactive（真栈行为留 535） |
| `lessonnewproj` | 乐局建工程默认名 | D:/Vit_DAW_wt_newproj / pc-lesson-newproj-collide（基线 5ab544f26） | LESSON-NEWPROJ-COLLIDE-1 合入 `2fe31389a` | inactive |
| `lessonrail` | 乐局右侧轨迹条 | D:/Vit_DAW_wt_rail2 / pc-lesson-rail2（基线 ffeb21d93） | 534-D6B1-RAIL-2 合入 `7e4978456` | inactive |
| `lessonopened` | 工程打开播报（Go） | D:/Vit_DAW_wt_openparent / pc-lesson-open-parent（基线 756d3c38a） | LESSON-OPEN-PARENT-1 合入 `7e4978456` | inactive |
| `lessonredo` | 乐局重做语义（前端+引擎） | D:/Vit_DAW_wt_d4min / pc-lesson-d4-min（基线 9d34e841a） | 533-D4-min 合入 `cad3af863` | inactive（真栈重做留 12/2） |
| `lessonopener` | 乐局 C 层开场白（Go+前端） | D:/Vit_DAW_wt_opener / pc-lesson-opener（基线 69df8b220） | LESSON-LLM-OPENER-1 合入 `b8a759d47`（v2 `506f4fd9a`） | inactive（可续 21 页台词/质量迭代） |

| `lessonconv` | 乐局对话化（webui lesson/project） | D:/Vit_DAW_wt_d6conv / pc-d6-conversation（基线 94fe0fc6） | 534-D6A 合入 main `8e5525bb` | inactive（可续 D6-B） |
| `teachab` | 教学表达 A/B（零栈实验） | 主仓 coord/runs/LESSON-TEACH-EXPRESSION-AB-1（不建 worktree） | AB 完成、验收 PASS、裁定入库 | inactive（可续同线实验） |

| `lessonembed` | 乐局对话化（实践步接缝） | D:/Vit_DAW_wt_d6b1 / pc-d6-embedded-panel（基线 06f97845d） | 534-D6B1 合入 `0ee01566` | inactive（可续 D6-B2） |

## 2026-11-28 晚窗（ZCode PC 主管会话 · 免费车道 freeflash 子代理；用户 11-28 18:1x 确认派发）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `llmloop535run` | 535 真 LLM 教学环真栈腿（持栈） | 主检出只读（装置已在 main `dc118ba31`） | 535 正式轮：2 run 均 consent 阶段失败（llm_behavior），止损 0/2；续任失败轮取证（DIGEST） | active（取证中） |
| `legamepersona537` | 乐局人设对话（Go chat + webui conversation） | D:/Vit_DAW_wt_persona1 / pc-legame-persona-1（零栈腿与装置腿均已合入 main） | 537 零栈腿 PASS + **真栈腿 4/4 PASS**（`coord/runs/537-REALSTACK-1/`）；剩余 = 产品入口刷新后的用户手测三条；**D6-B2 由本线续做** | inactive（候产品入口刷新与用户手测） |
| `teachscriptd3` | 讲稿台词内容线（课程 YAML） | D:/Vit_DAW_wt_d3full / pc-533-d3-full @ 518446405（基线 dfaa7cd5e） | 533-D3 其余 18 块 + 对照稿（事实修正 8 / 存疑 4）；未合 main | inactive（候用户逐块审，可续改稿） |
| `d6bprecon538` | D6-B2 只读预勘察 | 主检出只读 | 538 D6B-PRECON-1 PASS（`coord/runs/538-D6B-PRECON-1/`；裁定 2026-11-28） | inactive（可续 D6-B2 答疑） |
| `llmforensic539` | 535 连败代码锚点取证（只读） | 主检出只读 | 539、544 PASS（`coord/runs/544-FORENSICS-1/`）——循环语义摩擦取证与方案 sizing；裁定 A 先行 B 中期 | inactive（可续答疑） |
| `e2ehygiene549` | e2e 工件目录卫生线 | D:/Vit_DAW_wt_e2ehygiene / pc-549-e2e-artifact-untrack（已 squash 合入 main `77fa484a3`） | 549 E2E-ARTIFACT-UNTRACK-1 PASS；注意分支历史含 44MB 日志 blob，勿常规 merge | inactive（worktree 可清） |
| `lessonwire540` | 乐局教学环接入真实聊天路径（Go chat + agentloop + contextruntime） | D:/Vit_DAW_wt_lessonwire2 / pc-lesson-chat-wire-2（540 / 541 / 542 / 543 / 545 / 547 / 546A 均已合入 main） | 修复链七卡零栈 PASS 合入；535 真栈 1/3 停损上交（预算用尽）；可续 546 B 节 / A3 / B | inactive（可续同线） |
| `personareview537` | 537 只读复核（R4） | 主检出只读（读 worktree 分支） | 537 零栈腿风险清单：10 过 / 1 问题（skip 后称呼不进下游注入） | inactive |

## 2026-11-29 晚窗（ZCode PC 主管会话 · 免费车道 freeflash 子代理 ×3；用户 18:2x 确认四项后派发）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `lessonwire540` | 乐局教学环纪律段（Go ruleset，产线续任；新会话同产线名新建） | D:/Vit_DAW_wt_lessonwire3 / pc-lesson-chat-wire-3（基线 `a27b5454e`；已合入 main `dd3b9135c`） | 546 B + C 节 PASS 合入：用户过目通过的措辞 + 段 Version 1→2、ruleset v5→v6 | inactive（可续 A3 / B，等 550 证据） |
| `legamepersona537` | 乐局对话化（webui conversation，产线续任；新会话同产线名新建） | D:/Vit_DAW_wt_d6b2 / pc-534-d6b-full（S1 / S2 / S3 均已合入 main，S3=`1f2bc5baa`） | 534-D6B S1 成曲入流 + S2 收局入流 + S3 对话面缺省开 PASS 合入；S6 排在编辑器修复（553–555）之后，S4 / S5 未动 | inactive（可续 S6 / S4 / S5） |
| `exercise556` | 实践步题面（乐局文档 exercise 块 + Go 透传 + 卡片组件） | D:/Vit_DAW_wt_exercise556 / pc-556-lesson-exercise-statement（已合入 main `9c61487c8`） | 556 零栈腿 PASS 合入（措辞退回小修一次）；组件未挂载，措辞待用户过目 | inactive（worktree 可清） |
| `scoreuxresearch` | 谱面编辑器交互调研（只读） | 主检出只读 | 检索摘要 `coord/runs/SCORE-EDITOR-UX-RESEARCH-1/DIGEST.md`（Q1–Q4 官方为主，Q5–Q7 部分） | inactive |
| `devicehygiene552` | 教学环装置卫生（scripts/lesson_e2_stackwindow.py + ps1 + 自测桩） | D:/Vit_DAW_wt_device552 / pc-552-lesson-device-bind（552 及返修均已合入 main，返修=`bd45e43e1`） | 552 PASS（自测 llm 76/76、persona 43/43；真栈出包复核两步绑定通过） | inactive（worktree 可清） |
| `scoreedit553` | 谱面答答题编辑器（webui scoreworkbench + PracticeStep） | D:/Vit_DAW_wt_scoreedit / pc-553-554-score-canvas-entry（553–560 均已合入 main，560=`8a2a44273`） | 编辑器修复链 553 答题区画全 / 554 落点与光标输入 / 555 工具与提交即写入 / 557 编号冲突 / 558 滚入视野 / 559 符杆符杠 / 560 按本题窗口绑片段 全部 PASS 合入；真栈 DOM 核对四轮后 19 过，第二道子题端到端做完——首任（freeflash）在 554 中途因免费车道额度用尽中断，20:1x 起由 flash-worker（付费）续做 | inactive（可续 561 / 562 / 563；展后项：拖动提交手势 / 删除前移 / 框选多选 / 开放谱） |
| `httpface548` | 乐局回执答案面审计（只读） | 主检出只读 | 548 第一步 PASS（`coord/runs/548-HTTP-ANSWER-FACE-1/REPORT.md`）；第二步展后（12/4 push 之后） | inactive（第二步届时可续） |
| `lessonload551` | 工程内加载乐局文档入口（webui ProjectSurface） | D:/Vit_DAW_wt_lessonload / pc-551-lesson-load-purpose（已合入 main `6ffe44e35`） | 551 零栈腿 PASS 合入；真栈复验留产品入口刷新窗 | inactive（worktree 可清） |

- 真栈：今晚先由用户做实践步五线谱编辑基线手测（台账首行预留，lead）；546 B/C 合入后 lead 跑 550（独立二进制）。

## 2026-11-30 晚窗（ZCode PC 主管会话 · 付费 flash-worker；用户 18:1x 确认全序派发 + 并行 S4 / 565 勘察）

- 引擎：免费车道 `freeflash` 三条启动均报 `provider-not-found`（其定义写死的 `bigmodel-start-plan` 账号在本会话不存在；当前可用 = 个人 Coding Plan、闲时 Plan、高速卡）→ 按环境中断登记，三条线全部改付费 flash-worker（GLM-5.3-Flash，个人 Coding Plan，晚窗内）。闲时 Plan 只能走闲时任务（排队、不保证开始时间、无人值守续跑本会话），今晚的边做边验不适用。

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `scoreedit553` | 谱面答题编辑器（webui scoreworkbench + PracticeStep） | D:/Vit_DAW_wt_scoreedit / pc-553-554-score-canvas-entry（561–579 全部合入，最近 `b273d1d14`；580 执行侧完成待验收 / 581 排队） | 编辑器线自 11-30 起 15 个 commit 合入：561 / 561-补 / 562 / 568 / 565（三次返修）/ 564 / 569 / 570 / 573 / 573 修正 / 575 / 576 / 577 / 578 / 579；真栈复验全部通过；队列（12-01）：563 第 1 项 → 566-A → 566-B（合入等用户手测结束） | **idle**（12-01 18:3x：580 已验收 PASS 并合入 `aed0b0e32`；581 交同产线新会话 `scoreedit581`（同 worktree）执行中；之后 563 第 1 项 / 566） |
| `legamepersona537` | 乐局对话化（webui conversation）；产线续任，新会话同产线名新建 | D:/Vit_DAW_wt_d6b2 / pc-534-d6b-full（S4a 已合入 main `b25e89a53`） | 534-D6B S4a / S4a-补 / S5-lite / 571 / 572 零栈腿 PASS 合入（`b25e89a53` / `447cfb6e3` / `a816f5a62` / `dbf91a480`：赏析步入流、e2e 覆盖、圆点前缀、两档宽度溢出探测、滚到当前步、圆点摘要节选）；563 第 2 项 PASS；S4b 用户裁定展后；下一步 S6 焦点探针（待编辑器线稳定后） | inactive |
| `scoreprobe567` | 谱面位置点固定间距可行性勘察（只读） | 主检出只读；参考 `D:/Vit_DAW_wt_scoreedit`（只读） | 567 PASS 归档（`coord/runs/567-SCORE-FIXED-SPACING-PRECON-1/REPORT.md`；固定间距可行，结论与实施口径已写入 565 卡） | inactive（可续答疑） |

## 2026-12-01 晚窗（DSH 主管会话 · deepseek-flash 子代理；用户 18:2x 确认今日顺序「580 → 581，合并一轮手测」）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `scoreedit581` | 谱面答题编辑器（580 后同线续任；新会话同产线名新建） | D:/Vit_DAW_wt_scoreedit / pc-553-554-score-canvas-entry（基线 `aed0b0e32`，提交 `64c7bf27a` 已合入 main `198ee9e91`） | 581 SCORE-FOCUS-MODE-1 完成：放大 / 聚焦浮层（同实例 position:fixed、缓冲/撤销栈保留、1800px、Esc、滚动还原）+ 分隔条（拖动/键盘/本地记忆/零占位）；零栈门禁与 lead 真栈 15/0 全过 | inactive（可续 563 第 1 项 / 566-A） |
| `kernstate613b` | 内核命令面产线（`PluginRackControlService` / `CommandDispatcher`；528 内核命令线同型，新开：文件域与 legame 线不相交） | worktree `D:/Vit_DAW_wt_kernel613b` / 分支 `pc-613b-plugin-state`（自 main `d0478d267`） | 613-B 内核 `get_plugin_state` / `set_plugin_state` + 真栈烟测脚本：执行中（执行侧零栈：实现 + VitApp 构建 + ctest + 脚本零栈自检；真栈腿 lead 亲跑） | active（613-B 执行中；613-C 待 613-B 合入后续派） |
| `lessoncontent610` | 课程内容线（课例读数 / MIDI / 题库注释 / 课程文案；与 legame 格式线、音源线文件域不相交） | worktree `D:/Vit_DAW_wt_lessoncontent610` / 610 分支 `pc-610-doremi-first-note`、614 分支 `pc-614-xiaocao-appreciation`（均自 main） | 610 哆来咪首音 G3→G4（读数两副本 + MIDI 重生成 + catalog/bank 记录）→ 614 小草赏析文案（课程文档 + design.v2 同提交）执行中 | active（610 执行中 → 614） |
| `scoretie615` | 谱面编辑器线（`agent/webui/src/scoreworkbench`；`scoreedit553` 同产线新开） | worktree `D:/Vit_DAW_wt_scoretie615` / 分支 `pc-615-score-tie-gesture`（自 main） | 615 延音线手势（音尾拖到下一个同音高符头）+ 可发现性 + Ctrl+Z；执行中（零栈开发） | active（615 执行中） |
| `lead`（本会话） | 决策 / 验收 / 真栈 | 主检出 `D:/Vit_DAW` | 609-B / 609-E / 609-C 验收 PASS；609-D 执行中；613 三轮真栈出声 + 用户耳听定音色（裁定记录入库）；613-B 内核命令已合入、真栈烟测首跑因 driver 脚本缺陷环境中断（待修后重跑）；修补队列 610 / 614 / 615 已派 | active |

- 580 真栈证据：`coord/runs/HANDTEST-20261201/lead-580/`（`split-580-check.cjs` 9/0、回归脚本日志、`before/` 三份基线哈希）。

## 2026-12-01 夜窗（第四轮手测卡住后的两条 P0 修复；DSH 子代理）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `lessonmatfix` | 课程引擎 Go 线（lessonrun） | D:/Vit_DAW_wt_matfix / pc-585-material-bars（`4b4d4bddb`，已合入 main `35c2afb92`） | 585 LESSON-MATERIAL-SCORE-BARS-1：`material_score` 0 基小节窗 + 测试；零栈门禁全 0；真栈 API 三处 200 | inactive（可续同线） |
| `p2seed` | 实践二原型全栈线（lessonrun 视图 + webui lesson） | D:/Vit_DAW_wt_p2seed / pc-586-p2-prototype（`3f6ebc69e`，已合入 main `5ab383a83`） | 586 PRACTICE2-PROTOTYPE-SEED-1：原型披露 + 一键放入 + 手法 3 项；零栈门禁全 0；真栈 6/0 | inactive（可续同线） |
| `thesis582stage0` | 论文 582 阶段 0 只读勘察 | 主检出只读 | 582 STAGE0-REPORT + REFERENCE-NOTES；结论「甲臂通路存在」 | inactive（阶段 1 由 lead 跑） |
| `splitdrag` | 谱面编辑器拖动落位线（scoreworkbench） | D:/Vit_DAW_wt_splitdrag / pc-587-split-drag（`0062dcde8`，合入 `f72abbaf0`） | 587 拆分音拖动：`dragPlacementTick` 唯一口径；零栈门禁 1482 测；真浏览器探针 13/15→15/15 | inactive（可续编辑器线） |
| `p3ref` | 实践三参照卡（lessonrun + webui lesson） | D:/Vit_DAW_wt_p3ref / pc-588-p3-reference（588 `8ece4c7e5`→`7ab689170`；593 `397075d27`→`7b18e2bcb`） | 588：22 音参照卡 + 一键放入；593：先听原旋律（reference_melody_audio_path）、参照节奏卡去试听（用户现场判定）；零栈门禁 1490 测；lead 真栈 4/4 | inactive（可续同线） |
| `rhythmaudio` | 课程内容/渲染输入（节奏例音高 + 两处试听） | D:/Vit_DAW_wt_rhythmaudio / pc-589-rhythm-audio（`1bd58c0ec`，合入 `98f5fc5f0`；wav `24bd26a80`） | 589：8 个 MIDI 37→60、题库三验 32/32、渲染清单 21/21；lead 渲染两条 NON-SILENT | inactive（可续内容线） |
| `pkg590` | 展演 PC 两包组装（scripts） | D:/Vit_DAW_wt_pkg590 / pc-590-pc-bundle（`0b6426b81`，合入 `f51d12f4c`） | 590：RECON（dev-root/env、Godot 必须随包）+ assemble/verify 脚本；Project 真组装 PASS（132 文件/48.1MB）；App 包待冻结后真打 | inactive（冻结后续做） |
| `conform591` | 模拟课设计一致性审计（只读） | 主检出只读，无 worktree | 591：17 条偏差（P0×2/P1×7/P2×8）+ 8 项待裁定 + 13 项已确认一致（`coord/runs/591-.../REPORT.md`） | inactive（可续答疑） |
| `audbars` | 听辨试听区间（lessonbank/lessonrun/webui） | D:/Vit_DAW_wt_audbars / pc-592-audition-bars（`6c33c9171`，合入 `f27913d8c`） | 592：载荷 start/duration（catalog bpm 换算）；s4 甲 6.0/3.0s；零栈门禁 1490 测 | inactive（可续同线） |




## 2026-12-02 论文 582 两臂（DSH 主管会话）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `armb582` | 论文 582 乙臂（DSH 裸跑） | 无 worktree（scratch `D:/Vit_DAW_handtest/582-arm-b`） | 乙臂 22 音 + notes + worklog；自检 PASS；框架隔离 grep 0 | inactive（可续） |
| `engrave582` | 582 两臂配图（VexFlow 刻谱工具） | 无 worktree（`coord/runs/582-THESIS-CH3-COMPOSE-AB-1/tools/`） | `render_score.cjs` + 样例 20/20 PASS；两臂正式图同版式 | inactive（可续） |
| `lead`（本会话） | 决策 / 验收 / 真栈 | 主检出 `D:/Vit_DAW` | 甲臂真栈 run 4（plan.json → 22 音）+ 两臂交付 + 拆栈还原 | active |

## 2026-12-02 全面修补轮（DSH 主管会话 · Agent Teams；用户 19:5x 确认）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `scoreedit553` | 编辑器线（563-1 / 566 / 601） | D:/Vit_DAW_wt_scoreedit / `pc-repair-563-566` + `pc-repair-material601` | 563-1 PASS；566 整卡 PASS；**601 PASS 合入 `36660b105`**（材料小节 1 基 + chips；lead 门禁 142/1556 + 5 e2e） | inactive（候下一卡） |
| `legamepersona537` | 对话线（595 S6 + 600 提示重载） | D:/Vit_DAW_wt_d6b2 / `pc-repair-595` + `pc-repair-hint600` | 595 **整卡 PASS**（零栈 + REPAIR-STACK-1 真栈焦点两腿）；**600 PASS 合入 `3ff554ec8`**（hint 刷新恢复，lead 门禁全 0） | inactive（候栈窗/用户手测） |
| `e2estab531` | e2e 稳定性线（574） | D:/Vit_DAW_wt_pc531 / `pc-repair-574`（基线本轮 main） | 574 **PASS 合入 `8b605dee1`/`8bec87ab2`**；10/10 + 3 并行，lead 独立复跑 solo/并行均 0；零栈 | inactive（可续同线） |
| `llmforensic539` | chat/agentloop 只读取证（596） | 主检出只读（不建 worktree） | 596 PASS（报告 204 行；两缺陷根因/锚点已核；dirty build 边界已登记） | inactive（候实现卡排期） |
| `chatfix597` | chat 快路径修复线（597，agentloop-only） | D:/Vit_DAW_wt_chatfix597 / `pc-repair-chat597`（基线本轮 main） | 597 **PASS 合入 `f28b83a95`**；60-rune 长度闸 + 任务动作词闸，红→绿；lead Go 门禁全 0 | inactive（597 关闭） |
| `lessonhyg599` | P3 文案纠正（599，lessonrun/lessonjudge 纯文字） | D:/Vit_DAW_wt_lessonhyg599 / `pc-repair-lessonhyg599`（基线本轮 main） | 599 **PASS 合入 `062abb997`**；5 文件 +17/−15 纯文字，ClickEnabled 值未动，测试加严 | inactive（599 关闭） |
| `chatfix598` | chat 确认续跑修复线（598） | D:/Vit_DAW_wt_chatfix598 / `pc-repair-chat598`（基线含 566-A 的 main） | 598 **PASS 合入 `b99a55ea5`**；过期回执 + 恢复不降级 + cancel 留痕；lead go 门禁全 0 | inactive（598 关闭） |
| `lead`（本会话） | 决策 / 验收 / 真栈 / 合入 | 主检出 `D:/Vit_DAW` | 发卡、零栈门禁复核、cherry-pick 合入、真栈窗、ROSTER/POOL 更新 | **active** |

## 复用规则

- 同一产线新卡：直接 `send_message` 给 owner，附卡路径+本次新增约束；不重述 AGENTS 全文。
- 小修/连续调参：合并给同一 owner，一次给多步指令。
- 仅当文件域不同/原 owner 阻塞/需并行不相交时新建子代理；新名字按产线命名便于入册。
- 跨会话：名册保留作参考；若原 agent 不可续，用同产线名新建，先读 `NEXT-SESSION-BRIEF` + 卡/裁定，不读旧聊天。

| `legameaudit583` | legame 通用性只读审计（583） | 主检出只读（不建 worktree） | 583 **PASS**：报告 301 行 + CSV 272/112,293；两线/试听 wav 捷径/汇合顺序核定；架构重排进主线 | inactive（583 关闭） |
| `audition584` | 试听 MIDI/音频 + 返听勘察（584/604） | 主检出只读（不建 worktree） | 584 PASS；**604 PASS**：音频材料/答题轨返听路径、R1/A1 最小切片；材料形态中立 | inactive（604 关闭） |
| `legamefmt603` | legame 格式/编译/返听/材料/课程试听（603/605/606/607/608） | + D:/Vit_DAW_wt_auditionwire608 / `pc-legame-wire-608` | 603 **S1 PASS**；605 **S2 PASS**；606 **S3a PASS（真栈 R1）**；607 **S3b PASS（真栈 audio/MIDI）**；608 **S4 PASS（真栈课程试听）**；架构主线 S1–S4 完成，S5/S6 建议新会话 | inactive |

## 2026-12-02 23:1x gate
- 所有执行子代理 inactive；S1–S4 已 PASS；S5/S6 由下一会话新开执行线。

## 2026-12-03 晚窗（ZCode PC 主管会话 · GLM-5.4；L2-worker 只读预勘）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `legamefmt603`（续任；跨会话不可续，同产线名新建） | legame 架构主线 S5 预勘（609，只读） | 主检出只读（不建 worktree）；工件 `coord/runs/609-LEGAME-S5-PRECON-1/` | 609 **PASS**（映射 A158/B144/C27/D36；候用户裁定 6 条；拆卡建议 5 条）；609-B/C 等裁定后再续 | inactive（可续 609-B/C） |
| `lessondev609a` | 教学环真栈装置线（scripts/lesson_e2_stackwindow.py；`devicehygiene552`/`stackdev501` 产线后继） | worktree `D:/Vit_DAW_wt_lessondev609a` / `pc-609a-lesson-device-docdrive`（已合入 main `bba2b28e5`） | 609-A **PASS**：装置改状态/文档驱动（`b2db4cf21`）；lead 零栈四门禁 + 真栈完整走查 ALL GREEN | inactive（可续装置同线；worktree 可清） |
| `equivq616` | 等价题 LLM 现出可行性调研（只读） | 主检出只读（不建 worktree）；工件 `coord/runs/616-LESSON-EQUIV-QUESTION-LLM-FEASIBILITY-1/` | 616 **PASS**（32 题全可重算；难度 agent 低/引擎低–中/内容中；推荐预生成 + 三验过滤 + 已验池）；实验与实现卡候用户排期 | inactive（可续实验/实现答疑） |
| `legamefmt609b` | legame 格式线（`legamefmt603` 同产线后继；`agent/internal/legamedesign` 解析与校验 → 设计源转写） | worktree `D:/Vit_DAW_wt_legamefmt609b` / 609-B 分支 `pc-609b-legame-format-v2` 已合入 main `507dd4d85`；609-C 分支 `pc-609c-unit2-design-source` 与 609-E 分支 `pc-609e-catalog-alias` 均已合入 main；现分支 `pc-609d-compile-bridge`（自 `a5dfe4c54`） | 609-B **PASS**（格式 v2 词汇与校验；三提交 5f872df55 / 48484dc8e / d0f198ffd；main 全量 115 ok）→ 609-C unit2 设计源三提交已出（`32ee31a92` / `f5742699d` / `d03f78866`），停在 Compile 门（unit2 catalog 同文件别名，域外）→ 609-E catalog 别名准入规则 **PASS**（`cc18257fb` → main `6134efb17`）→ 609-C unit2 设计源 **PASS**（main `a5dfe4c54`；unit2 判定面登记表 + 15 条 ack 完成检查）→ 609-D 装配桥执行中 | active（609-D 执行中，分支 `pc-609d-compile-bridge`） |
| `lead`（本会话） | 决策 / 验收 / 真栈 | 主检出 `D:/Vit_DAW` | 进度核对；异地机手测六条取证并建卡 610–615（修补后队列）；609 / 609-A / 609-B 验收 PASS；609-C 续派；613 lead 占栈实测（内核单进程） | active |

## 2026-12-04 晚窗（DSH 决策会话 · lead + 三条执行线；用户 18:2x「按此执行」）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `lead`（本会话） | 决策 / 验收 / 真栈 / 合入 | 主检出 `D:/Vit_DAW` | 613-B 真栈烟测 **10/10 PASS**；615 `2bc022a8a` 与 614 `047cc7bc2` 验收合入；格式 v3 草案 + 617/618 卡；手测清单 USER-HANDTEST-20261204 | active |
| `lessoncontent610` | 课程内容线（610；同 worktree 续用） | `D:/Vit_DAW_wt_lessoncontent610` / `pc-610-doremi-first-note`（`ae9d3a349`，已合入 main `4e345bcae`） | 610 三处首音 G4/A4/B4 + MIDI/读数/catalog/bank + legacy wav 重渲（lead 栈窗）；验收 PASS | inactive（可续 612 复装/内容线） |
| `installsingle611` | 打包 / 发布线（611，新建；`pkg590` 产线后继） | `D:/Vit_DAW_wt_installsingle611` / `pc-611-edu-installer`（`f6a1a3c58`，已合入 main `fcf6ff0a8`） | 611 单一交互式 Inno 安装器：Setup.exe 编译 0、verify 11,227 件 PASS、安装/卸载探针 0 差异、无参启动课例根；验收 PASS | inactive（可续打包/612/613-D 重出包） |
| `instrumentwire613c` | 音源接线线（613-C，新建；`kernstate613b` 后继，Go 侧） | `D:/Vit_DAW_wt_instrumentwire613c` / `pc-613c-instrument-wiring`（`8a6cc240d`，已合入 main `c15c3059c`+`213929fe6`） | 613-C pluginstate + soundfont + 运行时校验；真栈烟测 17/17 PASS；验收 PASS | inactive（可续 613-D/音源线） |
| `legamefmt609b` | legame 格式线（617/618；同产线 worktree 新分支） | `D:/Vit_DAW_wt_legamefmt609b` / `pc-617-format-v3`（`0c55bcc8f` → main `27463284d`）、`pc-618-unit2-design-v3`（`dab3ed478` → main `a05b2bff4`） | 617 格式 v3 PASS；618 unit2 转写 PASS（21/21/4/20/22） | inactive（可续 609-D 桥 / 609-F 入口） |
| `courseinstr613d` | 课程默认音色线（613-D，新建） | `D:/Vit_DAW_wt_courseinstr613d` / `pc-613d-course-instruments`（`3f5a69828`，已合入 main `0b13c93d5`） | 613-D 默认钢琴/节奏 Marimba/click 勘察停项；验收 PASS | inactive（可续 619/620 装置线） |
| `legamefmt609b` | legame 入口/S6 线（S5/S6 均已验收） | `D:/Vit_DAW_wt_legamefmt609b` / `pc-609f-entry-design-binding`（`576733de3` → `f6e0dc7bc`）、`pc-621-defaultcourse-retire`（`5811a430e` → `278993cf2`） | 609-F PASS（S5 完成）；621 PASS（S6 完成）；真栈三腿全过 | inactive（可续 619/后续课程线） |
| `lessondev620` | 教学装置试听探针线（620，新建） | `D:/Vit_DAW_wt_lessonaudprobe620` / `pc-620-audition-probe`（`569eedc39` → main `6a10b6531`） | 620 装置 + 两次修复；真栈 5/5 PASS；验收 PASS | inactive（可续 612 复装/装置线） |

- 今日卡池：613-B/613/614/615 移 done；610 doing；611/613-C 执行中；617/618 todo（617 候 613-C 合入后派，618 候 617）；609-D 仍 blocked（方案 A 已裁定，617→618→609-D）。
- 栈：613-B 烟测 18:09 释放，五端口空闲；`D:/Vit_DAW/VitApp` 内核二进制含 613-B（sha256 `15EC81AA…`）。

## 2026-12-05 日窗（DSH 决策会话 · lead + 四条执行线；用户 12:07 确认三线 + 12:47 选 B 加线 D）

| owner | 产线 | worktree / 分支 | 最近任务 | 状态 |
|---|---|---|---|---|
| `lead`（本会话） | 决策 / 验收 / 真栈 / 合入 | 主检出 `D:/Vit_DAW` | 五卡全部验收合入；真栈 609-A 21 步 + 620/612 5/5；gate 报告 `coord/reports/2026-12-05-repair-gate.md`；等用户复测 R2 / 出包 | active |
| `fixuistate` | webui 实践一 ui/state 线（A） | `D:/Vit_DAW_wt_fixuistate` / `pc-fix-practice-uistate`（基线 `3d03e075d`） | FIX-PRACTICE-UISTATE-1 已回执 `63141fd3a`，lead 验收合入 `b1f84e94e`；1604 测试 + e2e 10/10 | inactive（待用户实践一复测） |
| `fixmaterial` | Go 材料/内容线（B） | `D:/Vit_DAW_wt_fixmaterial` / `pc-fix-material`（基线 `3d03e075d`） | 卡 1 FIX-TEACH-IMAGE-DESIGN-1 已回执并合入 `ced43f417`（agent-only 探针 PASS）；卡 2 取证停手（v2 含三连音）→ 旧 s3 卡 blocked，新卡 SCORE-TUPLET-1 走线 D | inactive（已合入；待用户教材图复测） |
| `fixaudition` | Go 播放/音色线（C） | `D:/Vit_DAW_wt_fixaudition` / `pc-fix-audition`（基线 `3d03e075d`） | FIX-AUDITION-EXCLUSIVE-1 → Q-RHYTHM-DRUM-TIMBRE-1 已回执（`fe6f66993` / `5a1ce1b20`），lead 合入 `5ee5a82d3` / `8a8bbcb1d`；真栈 620/612 5/5（rhythm-even 128/16） | inactive（已合入；待用户耳听） |
| `fixtuplets` | webui 谱面引擎三连音线（D，新建） | `D:/Vit_DAW_wt_fixtuplets` / `pc-score-tuplet-1`（基线 `c7fffb329`） | SCORE-TUPLET-1 执行完成（`346c86bc4`/`cba2c19ac`/`ab01f7e61`），lead 验收合入 `a9f1f0208`；1604 测试 + e2e 10/10 | inactive（已合入；待用户 s3 复测） |
