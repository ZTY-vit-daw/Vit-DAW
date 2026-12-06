# 503 LESSON-ACCEPT-RECON-1：模拟课验收清单逐行现状勘察（只读）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——用户 2026-11-25 晚窗对验收清单 §5 七点答复「都按默认」，清单（`coord/lesson-designs/music-creation-unit2/ACCEPTANCE-CHECKLIST.md`）定稿为验收依据；§6 第 1 步即本卡。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 只读约 1.5 小时 / 依赖无
- 输入：验收清单（定稿）、[课程设计定稿](../lesson-designs/music-creation-unit2/LESSON-V2-DRAFT.md)、[裁定档](../decisions/2026-11-23-simulated-lesson-coursedesign.md)、材料读数 `coord/runs/LESSON-READINGS-1/readings.yaml`、清单 §4 已知现状（起点，不是结论）、[447 播放器命令面勘察](../runs/W06-PLAYER-CMD-RECON-1/REPORT.md)。
- 目标：
  1. **逐行核对**：对照清单 P1–P5、A1–A14、Q1–Q6、S0–S20、§3 末尾的硬条件负例，每行给三态——**已有**（文件:行 锚点，说明离清单要求还差什么）/ **部分**（锚点 + 缺口）/ **缺失**。锚点必须落到真实代码或脚本，不许猜。
  2. **两处技术未知给出结论**：
     a. **内核能否直接试听材料片段而不装进工程**（A3 的前提）：勘察内核命令面（audition.* 家族、transport、447 报告的 13 transport/track + audition.*10）——材料 MIDI 在不进工程轨的前提下能否出声？可行就给命令序列与锚点；不行就写明缺哪一环、替代路径（如临时装轨+播完删轨）的代价。
     b. **成曲两版用什么生成**（S19）：盘点现有生成资产（YuE 谱迁移两段式〔440/390，style 须英文乐器描述词形〕、渲染面、MIDI 重渲、预设音色面），给出至少两条候选路径，各写前提、成本、确定性（能不能保证两版有差异）与锚点。
  3. **拆卡建议**：按层（内核 / agent / webui）与文件域给实施卡分组草案；M-6（课程接线）并入；标注哪些卡可并行（文件域不相交）、哪些是 e2e 先行、哪些真栈腿集中到真栈窗；每卡给依赖关系。
  4. **不改任何生产代码**；全部产出写 `coord/runs/LESSON-ACCEPT-RECON-1/REPORT.md`。
- 文件域：只写 `coord/runs/LESSON-ACCEPT-RECON-1/`。
- 并行与资源：零栈只读；独立 worktree（产物经分支合入）。
- 验收标准：REPORT.md 覆盖清单全部行（一行不漏，含每个知识点行与负例）；两处技术未知各有明确结论与锚点；拆卡建议分组清晰可执行；主管抽查锚点属实。
- 停止条件：发现清单前提与现状矛盾（如某机制其实已存在）→ 如实记录在报告里，不停卡；发现必须先做的前置（如装置债、格式冻结）→ 写进报告的拆卡建议里。
- 领取：flash 子代理（bridge478 产线续任）2026-11-25 晚派发；worktree `D:/Vit_DAW_wt_pc503` / 分支 `pc503-lessonrecon`；基线 = main `76b4b12c`。
- 回执：执行侧 `c5d6928e` + 计数更正 `7b68364c`（分支 pc503-lessonrecon，一轮主体 + 一次 fixup 更正计数）：REPORT.md 182 行、45 清单行全覆盖，锚点均基线 76b4b12c 实开核对。三态：已有 0 / 部分 11 / 缺失 34。技术未知 a=内核不能直接试听材料片段（audition 面只收恰好 2 个 audio_file 候选，MIDI 不可解码）；b=YuE 两段式×2（概率性）vs 内核 MIDI 重渲双音色（确定性，推荐）。拆卡 18 张、五张可立即并行、E-1 e2e 先行、真栈腿集中 E-2。前提矛盾五条如实记录。自行决定三点在回执（行口径、已有不给满格、两个裁定点上交不代裁）。
- 验收：**PASS，合入 main `d90668f1`**（2026-11-25 晚窗）。主管复核：抽查三锚点属实（AuditionPreviewAudioPlane.cpp 音频读取面、tutor_sim.go load_material 装进工程注释、compile_tables.go 闭包表）；计数更正的诚实披露接受。**两个上裁点留待拆卡时定**：技术未知 a 的替代路径（K-1 新命令 vs 临时装轨）与 S19 成曲主路径（重渲双音色 vs YuE）。worktree 留作课程线续任。
