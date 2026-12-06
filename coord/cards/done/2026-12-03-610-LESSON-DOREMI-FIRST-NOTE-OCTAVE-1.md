# 610 LESSON-DOREMI-FIRST-NOTE-OCTAVE-1：《哆来咪》谱例首音低了一个八度（内容修）

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**已确认，已派发**（2026-12-03 22:0x，用户裁定「修补以当前任务做完为准」）。执行：新开课程内容线子代理，worktree `D:/Vit_DAW_wt_lessoncontent610` / 分支 `pc-610-doremi-first-note`；零栈，真栈腿 lead 亲跑。
- 验收负责人：lead；用户耳听/看谱终验。
- 优先级 / 预估 / 依赖：P1 / 小 / 无依赖（纯内容；与 S5 改同一份课程材料时由 lead 决定并入或串行）。
- 目标：《哆来咪》第一句首音由 G3 改为 **G4**，读数、MIDI、题库注释与验证记录同步，三验与 Go 测试全绿。

## 证据（lead 2026-12-03）

- 教材第 18 页（`coord/lesson-designs/music-creation-unit2/source/pages/pdf-023_book-018.png`）首行为 `5. 1̲ | 2̲ 3̲ 4̲ 5̲ | 6 - | 6 -`，首音 `5.` **下方无低音点**（3× 放大核对；同页第三行 `7̣. 3̲ | ♯4̣ ♯5̣` 的低音点清晰可辨，排版没有漏点）。1=C 时 `5` = G4。
- 读数卷 `coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml:82` 与副本 `agent/internal/lessonbank/testdata/unit2-core-materials.readings.yaml:82` 均为 `{onset: 0, dur: 1.5, degree: 5, octave: -1}`（= G3）。
- MIDI `assets/midi/pitch-step-up_textbook-excerpt_C_96bpm_v2.mid` 首音 MIDI 55（G3）1.5 拍（lead 解析：12 小节 21 音，其余 20 音与原页一致）。
- `lessonbank/bank.yaml` s2 `registered_answer` 注释写「5̣→1 为四度大跳」；改后 5→1 为**下行五度大跳**，仍属大跳，`step_motion_dominant` 复算结果（6 对里 5 对级进）不变——须复算确认而非假定。
- 顺带疑点（lead 读放大图，待执行侧裁图确认）：第 5 小节首音 `6.` 似也无低音点（应为 A4，MIDI 现为 A3=57）；第 9 小节 `7̣.` 有低音点（B3，MIDI 59 正确）。

## 目标明细

1. 读数：首音 `octave: 0`（两份副本同步）；第 5 小节首音按裁图结果处理。
2. MIDI v2：重生成（生成器 `tools/build_lesson_fix_482_r3.py` 同口径）或等价直改；`tools/verify_lesson_fix_482_r3.py` 的原页读数期望同步，复验 9/9。
3. `assets/catalog.yaml#pitch-step-up-v2` 的 provenance / verification / note 追加一条修正记录（不删历史）。
4. `bank.yaml` s2 注释改口径；三验 + `go test ./internal/lessonbank ./internal/lessonrun ./internal/chat -count=1` 全 0。
5. legacy wav `assets/wav/pitch-step-up-v2.wav`（Edu 1.0 包回退路径仍在用）：重渲染 NON-SILENT 并回填 manifest，或在回执里显式声明不重出的理由。
6. 课程文档 `lesson-document.v0.yaml` 不动（引用的是 ref，不含音高）。

## 文件域

上列 6 处 + `coord/runs/610-LESSON-DOREMI-FIRST-NOTE-OCTAVE-1/`。越域 = 停下上报。

## 验收标准

- 重新解析 MIDI：首音 67；逐音 = 原页读数。
- Go 三包测试 exit 0；题库三验通过日志。
- 真栈/手测：lead 在下一栈窗核对 `GET /agent/lesson/material_score?ref=pitch-step-up-v2&first_bar=1&last_bar=4` 首音 pitch=67；用户耳听确认。

## 停止条件

- 裁图后对原页读数有歧义 → 停，把放大图交用户裁定。

## 领取 / 回执 / 验收

### 领取（2026-12-03，GLM-5.3 执行子代理）

- worktree：`D:/Vit_DAW_wt_lessoncontent610`，分支 `pc-610-doremi-first-note`（自 main 新开，不 push，随分支提交）。
- 领取基线：HEAD = `c566e713e19d6c245acfc003fbb42b9cc5e1b284`（= main）；`git status --short` 空、`git diff --stat` 空（干净树）。
- 基线快照：`coord/runs/610-LESSON-DOREMI-FIRST-NOTE-OCTAVE-1/baseline/sha256_baseline.txt`（8 文件，含不动的 wav 留对照）。

### 回执（2026-12-03：触发停止条件，未实施改动）

裁图核对结果（证据：`coord/runs/610-LESSON-DOREMI-FIRST-NOTE-OCTAVE-1/evidence/`）：

- **第 1 小节首音 `5.`：无低音点**（与卡面一致）。数字 x227-237/y1192-1210，下方 y1211-1237 全净（min_gray=255）；附点在右 x242-245/y1204-1207（灰 32）。→ G4=67，维持卡面修正目标。
- **第 5 小节首音 `6.`：无低音点**（顺带疑点裁定：确认）。数字 x727-739，下方全净；附点在右 x742-746/y1204-1207。→ 应为 A4=69（现 MIDI 57）。
- **第 9 小节首音 `7.`：像素证据显示同样无低音点——与卡面前提「7̣. 有低音点（B3，59 正确）」冲突**。数字 x465-476/y1342-1360，下方 y1361-1391 全净；附点在右 x480-484/y1354-1357（灰 32）。同一行 `1̇` 的两个高音点（x764/x885，y1334-1339，灰 32）证明"有圆点必被检出"的判据有效。8 倍放大视觉复核同判无低音点。旁证：三段句首构成 G4→A4→B4→C5 逐级上行（原曲结构），且三句互为严格 +2 半音移调，仅第 9 小节低八度会破坏该移调一致性。
- 版面澄清：本页谱面实为 **2 行 × 各 6 小节**（行 A=小节 1-6，行 B=小节 7-12），下方 y1440+ 仅页脚；卡面证据节的"第三行"应为乐句分段（Ti 段），非谱面第三行。

**停止执行**：按停止条件「裁图后对原页读数有歧义 → 停」，小节 9 读数现有两说（卡面：有低音点/59；裁图：无低音点/71），未改任何读数/MIDI/catalog/bank 文件，交用户裁定。裁定后修复集：{小节1}（已定）∪{小节5}（已定）∪{小节9 若判无低音点}。

## 验收（lead，2026-12-03 22:4x）

**执行侧按停止条件停在实施之前（未改任何内容文件，8 个文件 sha256 未动）**：裁图（`D:/Vit_DAW_wt_lessoncontent610/coord/runs/610-LESSON-DOREMI-FIRST-NOTE-OCTAVE-1/evidence/`，8 张 + `pixel_analysis.txt`）确认第 1 小节 `5.`、第 5 小节 `6.` 均无低音点（G4=67、A4=69），但**第 9 小节 `7.` 像素证据同样无低音点（应为 B4=71）**，与卡面前提「有低音点 → B3=59」冲突 → **blocked，候用户裁定第 9 小节**（旁证：三句互为严格 +2 半音移调 G4→A4→B4）。裁定后一次构建覆盖 {小节1 + 小节5 + 小节9（若判无低音点）}，避免二次改 MIDI。分支 `pc-610-doremi-first-note`（`bd24feff6`，仅领取记录与证据）。谱面实为 2 行 × 6 小节（卡面「第三行」系乐句分段）。

## 用户裁定（2026-12-04 18:2x）

**第 9 小节按无低音点处理 = B4（MIDI 71）**，与第 1/5 小节一次改完。用户原话：「1.可以修。」裁图：`D:/Vit_DAW_handtest/LEAD-610-20261204/bar9.png`（`7.` 下方无点，右侧点 = 附点）。三句首音目标：第 1 小节 G4=67、第 5 小节 A4=69、第 9 小节 B4=71。**卡解除 blocked，回 doing，续派同一内容线子代理。**

### 领取 / 回执（2026-12-04，续派同一内容线子代理）

- 领取基线：worktree `D:/Vit_DAW_wt_lessoncontent610` / 分支 `pc-610-doremi-first-note`；先 `git merge main`（冲突仅本卡，取两侧并集；merge `1a5e4682c`）；领取 HEAD `1a5e4682c`，status/diff 空。上轮交接 `bd24feff6`。
- 实施（一次改三处）：MIDI 第 1/5/9 小节首音 **67/69/71**（G4/A4/B4，原 55/57/59）；`regen_b.py` 用生成器同口径只重生成 B（sha256 `e0f78ef…`→`491f4dc…`，重跑稳定；独立回读 21 音仅 3 处首音变、其余 18 音逐音一致）；readings 两份副本第一句首音 `octave -1→0`；catalog#pitch-step-up-v2 provenance/verification/note 追加；bank.yaml s2 注释改「5→1 下行五度大跳」（复算 6 对=级进 5/大跳 1，登记 A 不变）；课程文档未动（sha 未变）。
- legacy wav **未重渲染**：须真实栈（内核+Surge XT，`run_lesson_render_materials.ps1`，唯一栈 owner）而本卡零栈；wav+manifest sha256 成对未动（不伪造回填），留 lead 栈窗重渲回填 manifest。
- 门禁（全 0）：`verify_lesson_fix_482_r3.py` **exit 0 / VERIFY PASS 32/32（B 段 7/7）**——卡面「9/9」系 catalog 历史记数（现脚本 32 项）；改前基线唯一 FAIL 为 589 已裁定的节奏例音高漂移，已按 589 同步期望（非本卡回归，原 482 报告未改写）；`go test ./internal/lessonbank ./internal/lessonrun ./internal/chat -count=1` **exit 0**（3 包 ok，chat 168.2s）；题库三验（32 题三验+S1–S11 复算+生产绑定派生）**exit 0**；lint **exit 0**；渲染链 `--self-check` **22/22 exit 0**。
- 证据：`coord/runs/610-LESSON-DOREMI-FIRST-NOTE-OCTAVE-1/`（REPORT.md、sha256 前后、MIDI 回读、验证/测试/lint/self-check 日志）。
- 提交：`c99de9ded`（`c99de9ded6c891e6873c3f2c39b7da270eaf3c49`，不 push）；`git show --stat --oneline HEAD` 核过（23 files, +808/−24）。
- 未做/移交：真栈 `material_score ref=pitch-step-up-v2&first_bar=1&last_bar=4` 首音 67 核对+耳听（lead）；legacy wav 重渲（lead 栈窗）。

## 验收（lead，2026-12-04 18:2x）

- **diff 亲审**：只落在读数两副本（第一句首音 `octave -1→0`）、MIDI（仅 3 处首音 67/69/71）、生成器 `B_NOTES`、验证器期望（新增 610 命名变换 + 按 589 同步节奏例音高；无断言弱化）、catalog/bank 记录与证据；课程文档未动（sha 不变）。
- **lead 复跑**：`verify_lesson_fix_482_r3.py` **VERIFY PASS 32/32**（B 段 7/7；`evidence/lead_verify.json`）；`go test ./internal/lessonbank ./internal/lessonrun ./internal/chat -count=1` 全 0（chat 165.9s）；MIDI 独立回读 21 音仅 3 处首音变、其余 18 音逐音一致。
- **legacy wav 已重渲**（kernel-only 真栈窗，run `run_20261204_182218`）：**NON-SILENT** peak −19.26 dBFS / rms −34.16 dBFS；已复制到 `assets/wav/pitch-step-up-v2.wav` 并回填 `material-wav-manifest.json`（sha256 `bacc7bb4…`，与文件哈希亲证一致）。513 的 LISTENING-SHEET / HASH-MANIFEST 保持 12-01 快照不改写。
- **合入**：merge main `4e345bcae`。
- **残差 / 端测边界（显式声明）**：agent HTTP `material_score` 首音 67 的实时核对未单独跑（无轻量装置）；同一 MIDI 已由独立 verifier 逐音核对，用户走到 s2 看谱/听即首验。若手测发现音高不对，按返工处理。
