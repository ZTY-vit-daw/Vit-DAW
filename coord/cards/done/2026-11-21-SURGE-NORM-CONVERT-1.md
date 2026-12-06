# SURGE-NORM-CONVERT-1：Surge fxp 值→VST3 归一化转换层（459 音色装载收口）

- 池序 465；P1；PC；发卡=lead（2026-11-21，459 真栈重渲暴露：341 写入全验证但**关键音色参数全部 out_of_range**——env/filter/osc/pitch 族单位域不匹配）；派发确认=free 车道授权；验收负责人=lead（recapture+sample+用户听核）。

## 证据链（lead 已钉死，全部在卷）

1. 内核参数面为**归一化 0..1**（surface_rows.json：min=0/max=1/normalized_value）。
2. fxp 流值在 Surge 内部域：env/lfo 时间=log2 秒（-8..4）、cutoff=pitch 域、osc octave/pitch=半音偏移、枚举=内部 int。135 关键参数被 out_of_range 诚实跳过（env1_*/filter1_cutoff/osc1_type 等全在列）——当前 341 个「已验证」写入全是次要参数，音色仍是骨架。
3. 别名映射已源码级定谳（SurgePatch.cpp:501 `e==1→feg`⇒env1=Amp/env2=Filter；:560 `lid=(l%6)+1, l<6→vlfo`⇒lfo0-5=voice1-6/lfo6-11=scene1-6；Parameter.cpp get_prefix `env{i+1}`）——aliases.json 290 条已在 main 装置目录，readback 全验证=映射正确，只差单位换算。

## 目标

1. **提取 Surge 控制类型内部区间表**：Parameter.cpp 构造器的大 switch（ControlType→val_min.f/val_max.f/valtype/i_cat）。源码参考：`/tmp/SurgeParam.cpp`（本机缓存）或 raw GitHub `src/common/Parameter.cpp` + `src/common/dsp/SurgePatch.cpp`（assign 调用处给每参数的 ct）。
2. **转换层**：`agent/internal/srcpreset` transcript/plan——按目标参数的控制类型把 fxp 内部值换算为 normalized=(v-min)/(max-min)（枚举=离散步进；log2 时间直接线性于内部域**不要先转秒**）。写入用 normalized；读回对账同域。
3. **控制类型识别**：bridge 时按 display 名/参数族推断控制类型（env time 族/lfo rate 族/cutoff 族/octave/pitch/enum 族……以 SurgePatch.cpp 的 ct_* 指派为锚）。
4. **单测**：已知锚点换算（如 ct_envtime 区间、cutoff 区间、init 值往返）+ 越界仍诚实 out_of_range。
5. 零栈交付；lead 之后 recapture（期待 bridged≥450+关键参数全部写入）→sample→用户听核。

## 约束与验收

- 文件域：`agent/internal/srcpreset/`+`coord/runs/SURGE-NORM-CONVERT-1/`；不改内核/装置脚本。
- 验收：go build+srcpreset test exit 0；转换表带源码行号锚；§12；回执≤15 行。worktree：新建，分支 `pc465-normconvert`。

## 领取（2026-11-21）

- 领取时 main HEAD：`616dee5b55c9e4c0488c561b14b22327619fe77c`（stack: 464/459 重渲窗中场释放）
- owner：免费车道执行子代理（GLM-5.3 flash 产线 normconvert465）／PC（Windows Git Bash）
- 分支：`pc465-normconvert`；worktree：`D:/Vit_DAW_wt_pc465`（新建，干净检出，`git status --short` 空、`git diff --stat` 空）
- 领取时 main 工作树 diff（与本卡无关、不重叠，不整理不覆盖）：CURRENT-STATE.md/VitApp Settings/converge-shell 运行工件，与文件域（agent/internal/srcpreset+coord/runs/SURGE-NORM-CONVERT-1）零交集
- 执行进度日志：`coord/runs/SURGE-NORM-CONVERT-1/PROGRESS.md`
- 版本锚定亲证：被测安装插件 Surge XT **1.3.4**（VST3 FileVersion，2026-11-21 读取）；源码双锚=surge main 缓存 + tag `release_xt_1.3.4`（区间逐族一致）；sst-filters/sst-waveshapers 子模块 sha pin 自 release_xt_1.3.4 的 libs/sst 清单。

## 回执（执行完成待验收，2026-11-21）

- 执行：normconvert465（worktree D:/Vit_DAW_wt_pc465，分支 pc465-normconvert，基于领取时 main 616dee5b）。
- 验收命令+退出码（worktree 实测）：`cd agent && go build ./...` exit 0；`go test ./internal/srcpreset -count=1` exit 0；`go vet ./internal/srcpreset` exit 0；邻包 `go test ./internal/instruments ./internal/coursetemplate -count=1` exit 0。
- 转换表：64 族全带 file:line 双锚（Parameter.cpp main/release_xt_1.3.4 + SurgePatch.cpp assigns + sst 子模块常量），落 `coord/runs/SURGE-NORM-CONVERT-1/CT-TABLE.md`+`ct_range_table.json`；常量解析：n_osc_types=12/n_fx_types=30/num_filter_types=35/n_ws_types=43/n_lfo_types=10/n_lfo_trigger_modes=3 等 12 项。
- 转换层：`srcpreset/controltypes.go`（分类器+Normalize/Denormalize+CheckReadback）接入 `bridge.go` BuildWritePlan——normalized=(v-val_min)/(val_max-val_min)；log2 时间域直接线性（不转秒）；枚举整数区间；bipolar (v+1)/2；写步骤带 ct 审计字段。
- 单测 9 项全绿：env time（log2 直归一断言，拒绝秒换算）/cutoff/lfo rate/枚举四门族+往返+越界负例+位掩码/动态族诚实拒绝+读回对账同域+分类器全覆盖。
- 零栈重放 459 真实 capture（6 transcript×真 surface×真 aliases）：135 out_of_range→**1**（fx_disable 位掩码=设计内诚实拒绝）；bridged 341→476/plan；2855 行全带 ct；关键锚点值抽验全对（cutoff 0.617019/osc type 2/11/env -8→0/f_balance 0→0.5 等）；证据=REPLAY459-VALIDATION.md+replay459/*.plan.json。
- 波及面披露：bipolar 族（filter keytrack/f_balance/pan/pan2/feedback/noisecol）+sendlevel+master volume 原为静默错域恒等写（读回 |Δ| 无法发现，两侧同错），新表修正取值域语义——recapture 时这些参数将按新域重写重验。
- 声明边界：osc#_param#/fx#_p# 为 ct_none 动态族（装载时按 osc/fx type 定 ct），静态表不覆盖，∈[0,1] 恒等写+越界诚实拒绝；未匹配 608 行=既有命名离差，lead 别名通道补录即自动走 ct 换算。
- 遗留：真栈 recapture+sample+用户听核=lead 腿（本卡零栈交付）；若 recapture 读回超差优先怀疑插件 wrapper normalized 定义漂移（版本），按 §8/§11 上报。
