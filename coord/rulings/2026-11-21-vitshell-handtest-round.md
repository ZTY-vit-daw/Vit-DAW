# VitShell 手测轮裁定（2026-11-21 晚，用户）

- 入口=产品 `启动VitShell.cmd`（2026-11-17 裁定路径）；用户亲测、lead 只读登记。
- **448 BOOT-DRAFT-PRISTINE-EXEMPT-1：整卡 PASS**——空白 boot 草稿新建链首开不弹「保存当前工程？」三键卡（用户确认）；零栈段六门判据+宿主 cmake/ctest 在卷。真栈腿闭环。
- **363 KERNEL-NEWPROJ-NAME-1：整卡 PASS**——新建时工程名在工程态可见、名实一致（用户确认）；烟测 N1-N3（名入内核身份+缺省语义+agent 状态披露）本轮早前已过。
- **398 SCORE-GUI-FOLLOW-1：手测观察项 PASS**——工作台可映射当前轨各 MIDI clip 选择编辑（用户确认绑定/跟随面）；装置面（ScoreWorkbenchSmoke 33 断言）本轮早前已过。
- 缺陷转出：462（谱面点击编辑锁同音高+写入后不可拖动）、463（内核 clip 变更 Godot GUI 不回刷）——均 P1 候槽派发，修复后用户复测。
