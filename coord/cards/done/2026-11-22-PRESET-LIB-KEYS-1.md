# PRESET-LIB-KEYS-1：预设库清点+键盘类筛选+应用装置（音色实验前置）

- 池序 473；P1；PC；发卡=lead（2026-11-22 晚窗，用户指令「找到合适的音源→搞清预设列表→调用音色实验」）；派发确认=用户 2026-11-22「可以发卡了」；验收负责人=lead（+用户听核轮）。
- 依据：472 真栈窗盘上普查（`coord/runs/STACKLEG-PRESET-TEMPO-1/RESULT.md` §盘上预设普查）——Waves 厂库=明文 XML 落 bundle Resources/Presets/1000.xml；FabFilter 用户预设=Documents .ffp；Surge=.fxp 通道全通（467）。

## 选型（lead 定，用户授权）

1. **Waves CODEX**（首选）：789 条/键盘类 58；`C:\Program Files (x86)\Waves\Plug-Ins V17\CODEX.bundle\Contents\Resources\Presets\1000.xml`（PresetXMLTree v2，RealWorld 参数值）。
2. **Surge XT**（对照线，通道现成）：厂库 .fxp 经 467 适配器/vitsrcpreset 直装载。
3. **Waves Element2**（第二梯队）：553 条/键盘类 17。
4. FabFilter One（第三梯队，转写路线）不入本轮，只登记。

## Phase 1（零栈，本卡主体）

1. **解析器+目录**：解析两件 1000.xml → 预设目录 JSON（名称/GenericType/参数向量元信息）+键盘类 shortlist（词界正则：keys/piano/organ/rhodes/wurli/ep/electric/clav/harpsi/suitcase——沿 472 装置 KEYBOARD_PROGRAM_RE 语义）。
2. **Surge 厂库定位+清点**：定位本机 Surge XT 厂预设目录（参考 459/467 工件与 manifest；`C:\Program Files\Common Files\VST3\Surge Synth Team` 为插件位，数据目录另寻），枚举键盘类 shortlist。
3. **CODEX XML→参数面映射可行性分析**（关键风险腿）：对照 466 参数 census（`coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/`）——XML `<Parameters Type="RealWorld">` 的向量长度/顺序语义 vs VST3 参数面 ID 序；结论三态：可直接序映射 / 需逐参数语义映射（给出证据锚点）/ 不可映射（如实上交）。Element2 同法轻量核对。
4. **应用+渲染装置**（沿 472 装置模式，442 lease/351/recents/teardown 逐字复用）：Leg W=CODEX 键盘类 N 条（参数面应用→离线渲染→电平判定）+Leg S=Surge 键盘类 N 条（.fxp 装载→同段渲染）；渲染素材=459 方法论同段同鼓唯一变量=音色（MELODY_NOTES 沿 464 v2 22 音或装置等价物）；产物=每候选一枚 WAV 落 run 目录 LISTENING/。

## Phase 2（真栈窗，lead 亲跑+用户听核）

- 装置交付后 lead 开窗跑两腿→WAV 清单→**用户 Keys 听核轮**。

## 约束与验收

- 文件域：`scripts/`（新装置/解析器）+`coord/runs/PRESET-LIB-KEYS-1/`；零内核/零 webui/零 Go 改动。
- 不启动真实栈（Phase 1 零栈）；解析器对厂商文件只读（不写 bundle/Documents/FabFilter 任何内容——§10 权威输入防污染）。
- 验收门：目录 JSON+shortlist+映射三态结论+装置 -DryRun exit 0；§12；回执≤15 行。
- worktree：新建 `pc473-presetlib`（D:/Vit_DAW_wt_pc473）。
