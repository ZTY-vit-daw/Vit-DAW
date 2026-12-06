# 476 TIMBRE-EAR-DESCRIPTORS-1：音色描述子脚本 + 金样测试（零栈，纯 Python）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-23 晚窗会话）/ 2026-11-23
- 派发确认：已确认——用户 2026-11-23 晚窗提出导师旧想「从参考音色在合成器上捏音色」并问是否可做；主管评估 bottleneck 在「耳」不在「手」（手 = 467 适配器清单 + 473 渲染装置已证成；现有声学观察 L1–L3 是混音面，无音色描述子），裁定先建「耳朵可用性门」，本卡交付耳朵的计算半边。实验装置，不动产品代码、不动观察层与内核。
- 验收负责人：GLM-5.4 PC 主管决策流
- 优先级 / 预估 / 依赖：P2（实验线，与展演线并行） / 零栈约 1–2 小时 / 无依赖（与 477 并行；477 只产出 WAV 与 manifest，不依赖本卡）
- 目标：`scripts/timbre_ear/descriptors.py` 从一段**同一段音符**渲染出的 WAV 计算确定性的音色描述子向量并输出 JSON；`compare` 输出逐维归一距离与加权总分（响度不计入）；配套金样测试证明每个描述子在合成信号上量得准。
- 文件域（仅此目录，新建）：`scripts/timbre_ear/` 下的 `descriptors.py`、`test_descriptors.py`、`README.md`。
- 并行与资源：worktree `D:/Vit_DAW_wt_pc476`、分支 `pc476-timbreear`；不启栈、零 LLM；只依赖本机已有的 numpy 与 scipy（不新增依赖；librosa 可选但不得必需）。
- 验收标准：
  1. CLI 三条，退出码：`python scripts/timbre_ear/descriptors.py analyze <wav> [--mode auto|sustain|phrase] --out <json>`（0 可用 / 3 unavailable / 2 用法错）；`... compare <a.json> <b.json> --out <diff.json>`（0）；`python scripts/timbre_ear/test_descriptors.py`（0）。
  2. 输出 schema `timbre_descriptors.v0`：`meta`（file、mode、duration_s、sample_rate、status = ok|degraded|unavailable、unavailable_reasons[]）；`harmonic`（`partial_amplitudes[16]` 相对最强分音的线性幅度、`odd_even_ratio`、`inharmonicity`）；`spectral`（`centroid_hz`、`centroid_relative` = centroid/f0、`spread_hz`、`flatness`、`rolloff85_hz`、`noise_ratio` = 谐波模型残差能量占比）；`envelope`（`attack_ms`、`decay_db_per_s`、`sustain_level_jitter`）；`modulation`（`vibrato_rate_hz`、`vibrato_depth_cents`、`am_mod_rate_hz`、`am_mod_depth`、`beating_hz`）；`stereo`（`width` = 1 − 相关度、`side_mid_ratio_db`）；`level`（`peak_dbfs`、`rms_dbfs`，仅记录、**不参与距离**）。量不出的字段取 null 并写进 `unavailable_reasons`；**禁止输出 NaN/Inf**。
  3. 模式：`sustain`（单音，金样验收的主对象）；`phrase`（多音，只做聚合统计：逐帧特征的中位数与四分位，谐波剖面取最长稳定音）；`auto` 按 onset 数判定。`compare` 的权重集中在文件顶部的一张表里并逐项注释。
  4. 金样测试（48 kHz 合成信号，全部落 `tempfile` 目录）：
     | 编号 | 信号 | 断言 |
     |---|---|---|
     | T1 | 锯齿波 f0=220 Hz | `partial_amplitudes` ≈ 1/n（n=1..16，相对误差 ±10%） |
     | T2 | 方波 | 奇次 ≈ 1/n，偶次 < 2%；`odd_even_ratio` 与之相符 |
     | T3 | 正弦 / 低通锯齿 / 锯齿 | `centroid_hz` 严格递增；带限锯齿 `centroid_relative` 在解析值 ±15% |
     | T4 | ADSR，attack = 20 / 80 / 300 ms | `attack_ms` 在 ±max(10 ms, 25%) 内 |
     | T5 | 衰减 −6 / −20 dB/s | `decay_db_per_s` ±25% |
     | T6 | 颤音 0 / 4.5 Hz × 深度 0 / 15 / 40 cents | rate ±0.5 Hz；depth ±25%（零深度时 < 3 cents） |
     | T7 | 双正弦 f0 与 f0+2 Hz | `beating_hz` = 2 ± 0.3 |
     | T8 | 同一信号衰减 −12 dB | `compare` 总距离 < 0.02（响度不变性） |
     | T9 | 单声道 vs 10 ms Haas 延迟 | `width` 0 ± 0.05 vs > 0.3 |
     | T10 | 正弦 vs 正弦 + −20 dB 白噪 | 加噪的 `noise_ratio` 与 `flatness` 更大 |
     | T11 | 0.5 幅度正弦 | `peak_dbfs` = −6.02 ± 0.1 |
     | T12 | 静音 / 过短文件 | exit 3，`status=unavailable`，输出里无 NaN |
     | T13 | 同一文件跑两次 | JSON 字节一致（确定性） |
  5. 实现分支上形成一个 commit（消息含卡 ID 476），**不合入 main、不 push、不改 `scripts/timbre_ear/` 之外的任何文件**。
- 停止条件：某项金样在合理算法下无法达到容差 → 停下，报告失败项、所用算法与原因，**不得放宽容差或改断言凑过**；发现需要新增依赖或越出文件域 → 停下上报。
- 领取：2026-11-23 晚窗 / 领取时本地 main `a5dae8db`（origin 未同步：main 领先 188，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `timbreear476` / 分支 `pc476-timbreear` / worktree `D:/Vit_DAW_wt_pc476`
- 回执：flash-worker `timbreear476`，2026-11-23 晚窗；零栈。分支 `pc476-timbreear` 一提交 `1cf8c2a9`：`scripts/timbre_ear/descriptors.py`（1204 行）、`test_descriptors.py`（499 行）、`README.md`（81 行）。金样 T1–T13 全过；compare 权重表 34 维（16 分音 + 奇偶比 + 失谐 + 6 谱 + 3 包络 + 5 调制 + 2 立体声），level 不计入。已知局限（见 README）：phrase 只做聚合统计；noise_ratio 以 16 分音为模型；beating 把 AM 边带对也报为拍频；vibrato 假设单正弦。子代理用量：约 388 万 token / 45 次工具调用 / 2861 秒。
- 验收：**零栈金样 PASS，合入 main `0b647d99`**，GLM-5.4 主管 2026-11-23。主管复跑：`python scripts/timbre_ear/test_descriptors.py` exit 0（14/14）；改动仅 `scripts/timbre_ear/` 三文件；真实 WAV 上两次运行逐字节一致、无 NaN。**真实渲染上的表现未验证**：主管用 473 窗的三段 LISTENING WAV 试跑，三段结果几乎相同且音高测不出（status=degraded）——查明原因是这三段是含鼓轨的整曲混音渲染（装置走 `start_render` 全工程渲染），不能用来评价分析器。后续两张续卡：渲染装置改独奏渲染（477 续）；独奏渲染到手后在真实素材上验证，并补「按刺激音符锚定」的分析入口（476 续）。
