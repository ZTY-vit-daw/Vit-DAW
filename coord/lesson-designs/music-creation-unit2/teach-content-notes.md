# LESSON-TEACH-CONTENT-532-1 讲稿内容说明（来源与取舍）

- 卡：`coord/cards/doing/2026-11-26-LESSON-TEACH-CONTENT-532-1.md`（P3a 讲稿内容）
- 文件域：只改 `lesson-document.v0.yaml` 的 `teach` 块与材料引用；本文件为新增。代码、`bank.yaml`、`readings`、`wav` 均未动。
- 基线：`2d2b85c42386879bc3dfdc2bd03565628dbdf114`（worktree `D:/Vit_DAW_wt_teachcontent1`，分支 `pc-teachcontent-1`）。
- 原则：只引用来源，不编造。教材内容一律出自 `LESSON-V2-DRAFT.md`（定稿）与 `TEXTBOOK-NOTES.md`（教材转述）；题面/材料口径出自 `ACCEPTANCE-CHECKLIST.md` 与 `lessonbank/bank.yaml`；谱例/试听 ref 一律出自 `assets/catalog.yaml` 与 `assets/wav/material-wav-manifest.json`。找不到可用材料就留空（fail-honest），不硬凑。
- 知识点编号（`knowledge_point: s1..s11`）、题目 `question.main/equivalent`、`window`/`meter`/`versions`/`assessment` 等判定口径全部未改；删掉的旧行只是 `teach` 占位文案。

## 1. 覆盖统计

| 项 | 块数 | 说明 |
|---|---|---|
| 共 | 21 | s0、s1–s11、s12、s13–s16、s17、s18、s19、s20 |
| 有教材页图 `images` | 19 | s19、s20 无对应教材页，留空 |
| 有谱例 `score` | 14 | s1–s12、s17、s18；s0、s13–s16、s19、s20 无谱例（实践一是学生自写，不套教材谱） |
| 有试听 `audition` | 15 | 缺 s0、s4、s17、s18、s19、s20（见 §4 TODO，均为材料不存在而非遗漏） |

每块 `teach` 均含：`points`（3–5 条教材口径陈述句）、`text`（可朗读讲解正文，实测 82–113 字）、`images`、`score`、`audition`、`listening_focus`、`common_mistakes`（1–3 条）、`check_question`（可空，本稿 21 块全给）。`text` 中无「AI/模型/LLM」，无「答案」字样，不写选项字母。

## 2. 逐块来源

行号指各来源文件的当前行；`catalog`/`manifest` 同时给条目 id 与行号。

| 块 | 讲解内容来源 | 图（`images`） | 谱例（`score`）/ 试听（`audition`）与 bars 来源 |
|---|---|---|---|
| s0 开场 | `LESSON-V2-DRAFT.md` L46（开场讲解）；`TEXTBOOK-NOTES.md` L29–31（旋律构成） | `source/pages/pdf-021_book-016.png`（`TEXTBOOK-NOTES.md` L11，书内 16 页） | 无（开场不设题、不挂谱） |
| s1 同音反复 | 定稿 L48–57；教材 L35；`ACCEPTANCE-CHECKLIST.md` L54 | `pdf-022_book-017.png`（教材 L12） | score `pitch-repeat-v2`（catalog L21；manifest L92）bars [1,4] 源自 bank L31–42；audition 同件 + 备用 `pitch-repeat-lieshimuqian`（catalog L37；manifest L85）bars [1,1] 源自 bank L53–63 |
| s2 级进 | 定稿 L59–69；教材 L36；清单 L55 | `pdf-023_book-018.png`（教材 L13）、`pdf-024_book-019.png`（教材 L14） | score `pitch-step-up-v2`（catalog L63；manifest L113）bars [1,4] 源自 bank L65–76；audition 下行 `pitch-step-down-v2`（catalog L90；manifest L106）bars [1,4] 源自 bank L78–87 |
| s3 跳进 | 定稿 L71–81；教材 L38；清单 L56 | `pdf-024_book-019.png`、`pdf-025_book-020.png`（教材 L14–15） | score/audition `pitch-large-leap-v2`（catalog L148；manifest L78）bars [0,4] 源自 bank L98–109 |
| s4 均分 | 定稿 L98–107；教材 L43–45；清单 L57 | `pdf-026_book-021.png`（教材 L16） | score `rhythm-even`（catalog L166）bars [2,2] 源自 bank L155–167（看谱题那一小节）；audition 空（manifest 无 rhythm-even，见 §3） |
| s5 前长后短 | 定稿 L109–118；教材 L45–46；清单 L58 | `pdf-026_book-021.png` | score/audition `rhythm-long-short-v2`（catalog L186；manifest L120）bars [1,1] 源自 bank L169–180、[3,3] 源自 bank L181–191 |
| s6 前短后长 | 定稿 L120–129；教材 L47；清单 L59 | `pdf-026_book-021.png` | score/audition `rhythm-short-long-v2`（catalog L214；manifest L127）bars [1,1] 源自 bank L203–214 |
| s7 切分 | 定稿 L131–139；教材 L48；清单 L60 | `pdf-026_book-021.png` | score/audition `rhythm-syncopation-v2`（catalog L244；manifest L134）bars [1,1] 源自 bank L238–249 |
| s8 自由曲线 | 定稿 L165–175；教材 L56；清单 L61 | `pdf-027_book-022.png`（教材 L17） | score/audition `contour-free-v2`（catalog L275；manifest L29）bars [1,4] 源自 bank L262–273 |
| s9 平直线 | 定稿 L177–187；教材 L57；清单 L62 | `pdf-027_book-022.png` | score/audition `contour-flat-v2`（catalog L305；manifest L22）bars [1,8] 源自 bank L296–307 |
| s10 平缓进行 | 定稿 L189–199；教材 L58；清单 L63 | `pdf-030_book-025.png`（教材 L20） | score/audition `contour-smooth-v2`（catalog L332；manifest L36）bars [0,4] 源自 bank L330–342 |
| s11 跌宕起伏 | 定稿 L201–211；教材 L59；清单 L64 | `pdf-031_book-026.png`（教材 L21） | score/audition `contour-wave-v2`（catalog L361；manifest L43）bars [0,4] 源自 bank L365–376 |
| s12 赏析 | 定稿 L232–263（知识点 12/13 与收束）；教材 L65–73；清单 L65 | `pdf-032_book-027.png`、`pdf-033_book-028.png`（教材 L22–23） | score `analysis-huainian-v2`（catalog L390；manifest L8）bars [1,4]、audition `analysis-xiaocao-v2`（catalog L419；manifest L15）bars [1,8]，两组 bars 均源自 `lessonbank/unit2-s12-display.yaml` L16–17、L27–28；只讲不设题（该卷 L21、L32 `questions: []`） |
| s13 实践一·自由曲线 | 定稿 L265–290（实践一）；教材 L77–83；清单 L66 | `pdf-034_book-029.png`（教材 L24） | score 空（学生自写）；audition 复用 s8 教材例 `contour-free-v2` bars [1,4]（catalog L275；manifest L29） |
| s14 实践一·平直线 | 定稿 L268–283（平直线硬条件 L279）；教材 L57；清单 L66 | `pdf-034_book-029.png` | audition `contour-flat-v2` bars [1,8]（catalog L305；manifest L22） |
| s15 实践一·平缓进行 | 定稿 L280；教材 L58；清单 L66 | `pdf-034_book-029.png` | audition `contour-smooth-v2` bars [0,4]（catalog L332；manifest L36） |
| s16 实践一·跌宕起伏 | 定稿 L281；教材 L59；清单 L66 | `pdf-034_book-029.png` | audition `contour-wave-v2` bars [0,4]（catalog L361；manifest L43） |
| s17 实践二 | 定稿 L292–303；教材 L85–93；清单 L67 | `pdf-034_book-029.png` | score `develop-prototype`（catalog L437）bars [1,2]（原型两小节 4/4，教材 L91、定稿 L294）；audition 空（见 §3） |
| s18 实践三 | 定稿 L305–316；教材 L95–110（8 小节节奏表 L104–108）；清单 L68 | `pdf-035_book-030.png`（教材 L25） | score `reference-sanshilipu-rhythm`（catalog L597）bars [1,8]（前两句 8 小节，教材 L98）；audition 空（该件无 wav） |
| s19 成曲两版 | 定稿 L318–322；清单 L69；`versions` presets 沿用原 YAML 未改 | 无（教材无对应页） | 无（两版由学生作品生成，非教材材料） |
| s20 收局 | 定稿 L321–322；清单 L70；`ACCEPTANCE-CHECKLIST.md` L31（A11 摘要由记录生成） | 无 | 无 |

## 3. 留空处的具体原因（fail-honest，未硬凑）

1. **s4 试听**：`rhythm-even` 无渲染 wav。manifest L6 `alias_note` 明写「rhythm-even 无渲染 wav（513 十九枚不含），缺席=试听不可用（fail-honest）」。主用听辨题的另一半 `rhythm-long-short-v2` 有 wav，但只放乙会误导（题面是甲乙对比），故整块 `audition: []`。
2. **s17 试听**：`develop-prototype` 只有 catalog MIDI（catalog L437），不在 wav manifest；四种手法示例（`develop-ornament-v2` 等，manifest L57/64/71）在 manifest 中只有件没有 bars 登记，来源里没有可引的区间，故留空，不编 bars。
3. **s18 试听**：`reference-sanshilipu-rhythm`（catalog L597）与 `reference-sanshilipu-melody-v2`（catalog L581）均无 wav；留空。
4. **s19/s20 无图无谱例**：教材第二单元没有对应「成曲两版」「收局」的页与谱，按卡面「找不到就留空」处理。

## 4. TODO（留给决策侧）

- [ ] s4 均分试听：需补渲 `rhythm-even` 的 wav，或改用已有 wav 的等价材料后再填 `audition`。
- [ ] s17 发展手法示例试听：需在 manifest/来源里登记四种手法示例的 `bars`，再补 `audition`；原型动机也仍无 wav。
- [ ] s18 参照节奏试听：需为 `reference-sanshilipu-rhythm` 出 wav（当前只有 MIDI）。
- [ ] s9 图只挂了 `pdf-027`；《怒吼吧，黄河》`pdf-028`、《嘉陵江上》`pdf-029` 只在 caption 里点名，未单独挂图（避免把两页当作「平直线」唯一例证）。
- [ ] `bars` 区间沿用 bank / s12 展示卷的既有登记，未逐音复核；若加载器对 bars 语义有更严定义，以题库卡为准。

## 5. 自验（真实执行，零栈）

校验器用 Python + PyYAML 读 `lesson-document.v0.yaml`，只读断言：`schema_version == vit.lesson_document.v0`、恰好 21 步且 id/顺序符合课程骨架、每块 `teach` 必有 3–5 条 `points` 与非空 `text`（去掉空白后 60–120 字）、`text`/`points` 不含「答案」与「AI/模型/LLM」、`images[].file` 必须真实存在于 `source/pages/`、`score.ref ∈ catalog ids`、`audition[].ref ∈ wav manifest keys`、`bars` 为两个整数、`listening_focus` 非空、`common_mistakes` 1–3 条。

执行命令与退出码：

```text
python C:/Users/timoz/AppData/Local/Temp/532-validate.py
-> steps=21
-> images blocks=19, score blocks=14, audition blocks=15
-> text lengths: s0_opening=91 s1=98 s2=99 s3=99 s4=103 s5=102 s6=93 s7=102 s8=99 s9=102
   s10=101 s11=103 s12_listen=113 s13_form_free_curve=100 s14_form_flat_line=96
   s15_form_gentle_motion=82 s16_form_undulating=82 s17_technique=106 s18_reference=102
   s19_versions=91 s20_closing=91
-> PASS: all assertions
-> exit code 0
```

（首次执行曾以退出码 1 报 4 处「答案」字样：s2 的「不是固定答案」与 s20 的「每题答案各在自己的答题轨上」。改为「不是必须绑定的情绪判断」「每题的作答」后重跑，退出码 0。上表为最终一次执行结果。）

校验器全文（可原样保存为 `532-validate.py` 复跑；路径按本 worktree）：

```python
import io, json, os, re, sys
import yaml

BASE = r"D:/Vit_DAW_wt_teachcontent1/coord/lesson-designs/music-creation-unit2"
DOC = os.path.join(BASE, "lesson-document.v0.yaml")
CATALOG = os.path.join(BASE, "assets/catalog.yaml")
WAV = os.path.join(BASE, "assets/wav/material-wav-manifest.json")

EXPECTED = ["s0_opening", "s1", "s2", "s3", "s4", "s5", "s6", "s7", "s8", "s9", "s10",
            "s11", "s12_listen", "s13_form_free_curve", "s14_form_flat_line",
            "s15_form_gentle_motion", "s16_form_undulating", "s17_technique",
            "s18_reference", "s19_versions", "s20_closing"]

fail = []
def chk(cond, msg):
    if not cond:
        fail.append(msg)

doc = yaml.safe_load(io.open(DOC, encoding="utf-8"))
cat = yaml.safe_load(io.open(CATALOG, encoding="utf-8"))
wav = json.load(io.open(WAV, encoding="utf-8"))

cat_ids = {it["id"] for it in cat["items"]}
wav_keys = set(wav["materials"].keys())

chk(doc.get("schema_version") == "vit.lesson_document.v0", "schema_version 不对")

steps = doc["course"]["steps"]
ids = [s["id"] for s in steps]
chk(len(steps) == 21, "步数不是 21：%d" % len(steps))
chk(ids == EXPECTED, "步 id/顺序不符")

for s in steps:
    sid = s["id"]
    t = s.get("teach")
    chk(isinstance(t, dict), "%s: 缺 teach" % sid)
    if not isinstance(t, dict):
        continue
    pts = t.get("points")
    chk(isinstance(pts, list) and 3 <= len(pts) <= 5, "%s: points 不是 3-5 条" % sid)
    for p in pts or []:
        chk(isinstance(p, str) and p.strip(), "%s: points 有空项" % sid)
        chk("答案" not in p, "%s: points 出现“答案”" % sid)
    txt = t.get("text")
    chk(isinstance(txt, str) and txt.strip(), "%s: 缺 text" % sid)
    if isinstance(txt, str):
        n = len(re.sub(r"\s", "", txt))
        chk(60 <= n <= 120, "%s: text 长度 %d 不在 60-120" % (sid, n))
        chk("答案" not in txt, "%s: text 出现“答案”" % sid)
        for bad in ("AI", "模型", "LLM"):
            chk(bad not in txt, "%s: text 出现禁用词 %s" % (sid, bad))
    imgs = t.get("images")
    chk(isinstance(imgs, list), "%s: images 不是列表" % sid)
    for im in imgs or []:
        chk(isinstance(im, dict) and im.get("file") and im.get("caption"), "%s: images 缺 file/caption" % sid)
        if isinstance(im, dict) and im.get("file"):
            chk(im["file"].startswith("source/pages/"), "%s: 图不在 source/pages/" % sid)
            chk(os.path.isfile(os.path.join(BASE, im["file"])), "%s: 图不存在：%s" % (sid, im["file"]))
    sc = t.get("score")
    if sc is not None:
        chk(isinstance(sc, dict) and "ref" in sc, "%s: score 缺 ref" % sid)
        if isinstance(sc, dict):
            chk(sc.get("ref") in cat_ids, "%s: score.ref 不在 catalog" % sid)
            b = sc.get("bars")
            chk(isinstance(b, list) and len(b) == 2 and all(isinstance(x, int) for x in b), "%s: score.bars 非法" % sid)
    au = t.get("audition")
    chk(au is None or isinstance(au, list), "%s: audition 不是列表" % sid)
    for a in au or []:
        chk(isinstance(a, dict) and a.get("ref") and a.get("listen_for"), "%s: audition 缺 ref/listen_for" % sid)
        if isinstance(a, dict):
            chk(a.get("ref") in wav_keys, "%s: audition.ref 不在 wav manifest" % sid)
            b = a.get("bars")
            chk(isinstance(b, list) and len(b) == 2 and all(isinstance(x, int) for x in b), "%s: audition.bars 非法" % sid)
    chk(isinstance(t.get("listening_focus"), str) and t["listening_focus"].strip(), "%s: 缺 listening_focus" % sid)
    cm = t.get("common_mistakes")
    chk(isinstance(cm, list) and 1 <= len(cm) <= 3, "%s: common_mistakes 不是 1-3 条" % sid)
    cq = t.get("check_question")
    chk(cq is None or (isinstance(cq, str) and cq.strip()), "%s: check_question 非法" % sid)

if fail:
    print("FAIL: %d" % len(fail))
    for f in fail:
        print("  -", f)
    sys.exit(1)
print("PASS: all assertions")
sys.exit(0)
```

## 6. 术语与取舍说明

- 术语固定为：同音反复、级进、跳进、均分、前长后短、前短后长、切分、自由曲线、平直线、平缓进行、跌宕起伏。`text` 里把教材的「前长后短节奏」「均分节奏」等写法统一成上述术语。
- 讲解保留教材的表达边界：级进/跳进的情绪是「倾向」不是绑定；四种旋律线不做互斥分类；平直线可局部使用；大跳不是越多越好；「有限使用」是写作经验不是规定。这些均出自 `TEXTBOOK-NOTES.md` L37–39、L50、L59–61 与定稿 L143、L147、L215–219。
- s18 未写「论文案例」：定稿 L246 把这句写在设计文档里（面向项目），改成学生可读的「这是本课的主题写作」口吻；八小节节奏表按 `TEXTBOOK-NOTES.md` L104–108 的读数写进 `points`，不放逐音答案。
- s12 的「只讲不设题」写进 `points`，与 `unit2-s12-display.yaml` L21、L32 的 `questions: []` 一致；两首的 `bars` 直接取该展示卷，不另造。
- 不写选项字母与「答案」字样；`check_question` 只用于 agent 征询「是否进入测验」的口吻提示，不含判定结果。
