# melody-drum44-v1：4/4 鼓模板（LESSON-DRUM44-1 / 503 拆卡 D-2）

- 形态：`template.v1.xml`（clear-XML Tracktion EDIT，288095 字节）+ `template_manifest.json`（vit.course_template.v1）。
- 内容：**4/4**、80 BPM、C 调；5 轨对齐 design.v1.yaml workspace.tracks（参考与示范/我的旋律/辅助律动（鼓）/我的八小节主题/我的成曲版本）；旋律/主题/鼓三轨 Surge XT（state 逐字固化，sha256 在 manifest）。
- 血统：melody-drum-v1 的 **4/4 同构兄弟模板**（不覆盖 2/4 本体）——同一 Surge fixture（309 E4）、同一双 craft state（384 腿D采集，本目录 states/ 为逐字拷贝）、同一 GM 记谱/音色分离声明、同一速度约定（80 BPM 演示态）。
- 鼓 groove（rhythm 轨两 clip 背靠背，channel 10）：
  - `groove-4-4-basic`：四小节同型 steady backbeat（32 音，0.0–12.0s）；
  - `groove-4-4-fill`：前三小节同上 + 第 4 小节 snare 三击递升填充 + open-hat 收尾（34 音，12.0–24.0s）。
- 占位 scaffold：`rhythm-lab-4-4`（旋律轨 4/4 四小节 16 拍占位音高 60）+ `eight-bar-theme-4-4`（主题轨 4/4 八小节 32 拍占位音高 60）。
- 听感边界：鼓/键音色与 groove 均为**演示态设定（未听核）**；人耳复听归 M2/P1 门。
- 真栈边界：DG1-B 真栈腿未跑（本卡零栈）；现行 `src_template_smoke.py` 断言面锚定 melody-drum-v1，4/4 挂腿需另开卡。
- 纪律（同 melody-drum-v1）：本目录是模板资产不是工程状态——禁止在真实栈打开后保存回写本文件；烟测/预演一律复制到隔离 run 目录（place-copy）。
- 模板漂移以 manifest `template_sha256` 为准核对；再生成用 `python scripts/src_template_build.py --template melody-drum44-v1`（确定性：同输入→同输出，重跑哈希亲证一致）。
- 服务对象：S13–S16 实践一（design.v1.yaml 判据 4/4；503 勘察报告 §6 D-2 行预登记「4/4 需新鼓模板」）。
