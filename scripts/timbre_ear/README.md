# timbre_ear — 音色描述子「耳朵」（卡 476 TIMBRE-EAR-DESCRIPTORS-1）

实验装置，不动产品代码。从**同一段音符**渲染出的 WAV 量出一组确定性音色描述子
（schema `timbre_descriptors.v0`），供后续「目标 vs 当前」比较。纯 numpy + scipy，
零栈、零 LLM、不占端口。确定性：同一输入两次运行输出字节一致。

## 用法

```powershell
# 分析（exit 0 可用 / 3 unavailable：静音、过短 <0.30 s、WAV 不可读 / 2 用法错）
python scripts/timbre_ear/descriptors.py analyze <wav> [--mode auto|sustain|phrase] [--out <json>]

# 比较（exit 0；输入不是描述子 JSON 时 exit 2）
python scripts/timbre_ear/descriptors.py compare <a.json> <b.json> [--out <diff.json>]

# 金样测试（必须 exit 0）
python scripts/timbre_ear/test_descriptors.py
```

模式：`sustain` 单音（金样验收主对象）；`phrase` 多音（**只做聚合统计**，见局限）；
`auto` 按包络迟滞检测的音符边界数判定（≤1 → sustain）。

## 输出 schema（timbre_descriptors.v0）

`meta`（file / mode / requested_mode / duration_s / sample_rate / channels / status =
ok|degraded|unavailable / unavailable_reasons[]，phrase 模式另有 `phrase_stats`）。

| 组 | 字段 | 定义（一句话） | 算法（一句话） |
|---|---|---|---|
| harmonic | `partial_amplitudes[16]` | 1..16 次分音线性幅度，相对最强分音 | Hann 窗 FFT 后按 Parseval 在 k·f0 ± 0.35·f0 带内积分能量（对分箱对齐不敏感，抗颤音涂抹） |
| harmonic | `odd_even_ratio` | 奇/偶分音幅度和之比 | 上限封顶 1e4（偶次只余泄漏底时保持有限） |
| harmonic | `inharmonicity` | 分音偏离精确 k·f0 的 RMS 相对失谐（无量纲） | 带内功率质心给出 f_k，按 A_k² 加权 sqrt(Σ A_k² δ_k² / Σ A_k²) |
| spectral | `centroid_hz` | 频谱质心（亮度代理） | 幅度谱 |X| 加权平均频率，带 [20 Hz, 0.999·Nyquist) |
| spectral | `centroid_relative` | 质心 / f0（音高无关亮度） | f0 由自相关估计后用 ±0.35·f0 带功率质心精化 |
| spectral | `spread_hz` | 频谱带宽 | 质心二阶矩的平方根（|X| 加权） |
| spectral | `flatness` | 0=纯音 1=噪声 | 功率谱几何/算术平均之比（−120 dB 地板防 log(0)） |
| spectral | `rolloff85_hz` | 85% 频谱能量以下频率 | 能量累积和首次达 85% 的 bin |
| spectral | `noise_ratio` | 16 分音谐波模型残差能量占比 | （总带能量 − Σ 分音带能量）/ 总带能量 |
| envelope | `attack_ms` | 起音时间 | 包络 10%→90% 点线性拟合后外推到全摆幅（线性斜坡恢复精确值；包络为 Hilbert 解析信号幅度 + 2 ms 中心盒式平滑，零群延迟） |
| envelope | `decay_db_per_s` | 峰后 dB 包络斜率 | [峰+5 ms, min(峰+0.6·跨度, 首次跌破峰−35 dB)] 区间最小二乘 |
| envelope | `sustain_level_jitter` | 延续段电平抖动 | 活跃区末段 min(1 s, 35%) 去趋势（去线性）后的 dB 标准差 |
| modulation | `vibrato_rate_hz` / `vibrato_depth_cents` | 音高调制速率 / 深度 | 以 f0 异频解调取基频复包络（先取 Hilbert 解析信号消镜像；4 周期盒式平均零点压谐波），相位微分得 f(t)，FFT 找峰 [0.4,16] Hz，深度用该速率的相干投影（cents 域） |
| modulation | `am_mod_rate_hz` / `am_mod_depth` | 颤音（幅度调制）速率 / 相对深度 | 基频包络幅度去趋势后同法；深度 = 调制分量 / 平均包络，地板 0.5% |
| modulation | `beating_hz` | 拍频 | 显著谱峰（> 峰值 −30 dB，Hann 第一旁瓣 −31.5 dB 过不了阈）两两配对 |Δf| ≤ 20 Hz 取权重最大对 |
| stereo | `width` | 1 − 声道间相关 | Pearson 相关后取 1−r；单声道按双单声道展开 → width 0 |
| stereo | `side_mid_ratio_db` | side/mid 能量比 | 10·log10(Σside²/Σmid²)，−120 dB 地板 |
| level | `peak_dbfs` / `rms_dbfs` | 电平 | 直接采样值；**仅记录，compare 不计入**（响度不是音色，T8） |

量不出的字段一律 `null` 并写入 `meta.unavailable_reasons`；输出经 sanitize +
`allow_nan=False` 双重门，**绝不出现 NaN/Inf**。

## compare 权重表

权重集中在 `descriptors.py` 顶部的 `COMPARE_WEIGHTS`，逐项注释。逐维归一距离
`d = |a−b| / max(|a|,|b|, eps)`（eps 为每维绝对地板，防止近零维度爆炸）；
总分 = 可比维度的加权平均。单侧 null 记距离 1.0 并计入（可测 vs 不可测是真实差异）；
双侧 null 排除。`level.*` 在报告中列出但 `counted=false`。维度共 34 个
（16 分音 + 奇偶比 + 失谐 + 6 谱 + 3 包络 + 5 调制 + 2 立体声）。

## 已知局限

- **phrase 模式只做聚合统计**：逐帧（60 ms 窗 / 20 ms 步）谱特征的 p25/p50/p75 与
  每音符包络特征中位数；谐波剖面与调制取**最长音符**；音符边界用包络迟滞检测，
  强渐弱乐句会漏边界。forced phrase 遇单音输入回退 sustain 分析。
- `noise_ratio` 以 16 分音为模型：亮音色（>16 次泛音）的高次分音会计入「残差」，
  读数偏高是模型边界不是噪声。
- `beating_hz` 只看谱峰对：深 AM（颤音）的边带对同样会被报为 beating（本义如此，
  感知上都是「波动」）；两峰主瓣重叠时配对频率有轻微内插偏差。
- vibrato 假设单正弦调制；跟踪相位在包络近零（深拍频）处会限幅并可能整组判
  `vibrato_tracking_unreliable`（fail-closed）。
- 谱统计带 [20 Hz, 0.999·Nyquist)：不带 20 kHz 上限，与解析值对照时注意口径。
- 距离的 eps 地板与封顶（奇偶比 1e4、side/mid −120 dB）让近零维度不主导总分，
  但也意味着「都接近零」的两维差异不敏感。
- onset 判定基于包络，不处理同电平换音（无凹陷）的多音符。
- 24-bit WAV 由 scipy 以 int32 左对齐读入，按 2³¹ 归一（等价满刻度）。

## 测试

`python scripts/timbre_ear/test_descriptors.py`：T1–T13 金样（卡面容差，48 kHz
合成信号全部写 tempfile，浮点 WAV，固定种子）+ 附加 CLI 契约检查（用法错 exit 2、
缺文件 exit 3）。失败一项即 stop condition，不放宽容差、不改断言。
