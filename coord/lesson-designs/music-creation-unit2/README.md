# 第二单元「旋律写作」：共用资料与乐局课程第一稿

这份资料供本项目后续会话直接使用。用户已要求把教材内容整理下来，再依自定义乐局框架设计模拟课；不必每次从原始大 PDF 重做提取。

## 推荐读取顺序

0. **进行中的第二稿（讨论中，优先）**：[课程设计与机制裁定](../../decisions/2026-11-23-simulated-lesson-coursedesign.md)与[第二稿工作稿](LESSON-V2-DRAFT.md)——课按教材顺序教、最后做题，推进机制已裁定；先读这两份，下面的第一稿只作参考。未听核的转写素材进入消费链之前须过对拍或听核门（`coord/rulings/2026-11-21-unverified-transcription-gate.md`）。
1. [教材内容摘要与题目依据](TEXTBOOK-NOTES.md)：单元知识、曲目、三项实践、准确页码和容易误读的地方。
2. [乐局课程设计第一稿](LESSON-V1.md)：以学生作品贯穿教学与三项实践，接纯器乐 YuE2 成曲收尾。
3. [课程设计源 YAML](design.v1.yaml)：拟议 `vit.legame_design.v0`，供继续讨论/修改；**不是现有运行时可直接加载的 level.yaml**。
   配套 [教材遵循度与材料对照](TEXTBOOK-ALIGNMENT-AND-MATERIALS.md)、[谱例目录](assets/catalog.yaml)明确各概念使用哪段原例；当前22项规划中2项已生成MIDI，其余未伪装为已有。
4. [定向文本提取](source/unit2-extracted-text.md)：逐页原文文本；谱例应看同页图像。
5. [来源清单](source/manifest.json)、[逐页原始/清理文本 JSON](source/pages.json)、[全单元缩略图](source/unit2-contact-sheet.png)。
6. [两项精选符号材料](source/selected-symbolic-materials.json)：练习二原型动机的相对音级与节奏、《三十里铺》前两句的节奏转写。由此已生成两份 [MIDI及清单](assets/seed-midi-manifest.json)，尚未做实际音源听核，不代表全部谱例已转写。
7. [资料与设计核验结果](verification.json)：源文件/图像哈希、源格式引用、符号时值和未完成材料清单；不代表真实栈课程验收。

## 来源与范围

- 用户提供文件：`C:/Users/timoz/Downloads/2017年版高中教材-音乐编创（必修）.pdf`。
- SHA-256：`4fe0feddfe8abb15113925dd8480d8d2a2bebc363c8d4343beb8d9958acd4b65`；62,024,131 bytes，127 个 PDF 页面。
- 只缓存 PDF 第2页目录、第二单元封面第20页、正文第21-35页；正文对应书内第16-30页。边界第36页已核对为第三单元，未纳入缓存。
- 原书标题/目录可确认模块和单元；“2017年版”来自文件名，不据此断言出版年份/印次。
- 原书未修改。缓存约3.4 MB，不附整本 PDF。原页为定向渲染图像，文本层没有音符的位置仍能回查。

## 后续 agent 应遵守的资料边界

- `TEXTBOOK-NOTES.md` 中“教材”与“教学设计解释”分开；不能把课程新增环节说成教材原文。
- 三项实践原要求见书内29-30页，分别是四种旋律线各两小节、发展喜欢的旋律并即兴唱、参照《三十里铺》前两句节奏写八小节旋律。
- 这些谱例主要以简谱呈现；Vit 拟用五线谱交互是本项目设计。转换必须保留实际音乐内容，不能把图像/提取文本自动当成已验证 MIDI。
- 新课程检查器、音源、MIDI/MusicXML、YuE2 条件转换仍待实现或材料准备，不因设计中出现就宣称已可用。
- 用户明确按任务量与完成证据组织，不预设课时时长。真实进度由学生思考/输入、模型响应和生成耗时决定；**展演只有5分钟**，以真实过程录像、截图和生成产物组织，不现场跑完整乐局。

## 可复现提取

`tools/extract_unit2.py` 使用 pypdf/pypdfium2/Pillow，只读原 PDF，检查页数与单元边界，提取指定范围并核对提取前后源哈希。仅需要刷新缓存或更换源版本时运行，不作为每次会话入口。

共享规则与当前展演范围见 [用户定向](../../decisions/2026-11-11-legame-demo-experience-first.md)；已暂定的 YuE2 收尾详见 [收尾设计](../../reports/2026-11-11-legame-student-score-to-yue2-finale.md)。
