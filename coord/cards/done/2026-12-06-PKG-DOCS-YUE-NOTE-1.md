# 2026-12-06 PKG-DOCS-YUE-NOTE-1：随包文档如实描述（YuE2 不随包 / 课程不靠 Surge 成曲）

- 发卡：lead（出包前核对：RUNBOOK 与使用说明仍写「成曲两版渲染用 Surge、课例用预渲染 wav」，且没提成曲步依赖的 YuE2 不随包）
- owner：`exec-pkgdocs1206`（flash-worker）
- 验收负责人：lead
- 优先级 / 预估 / 依赖：P1 / 30 分钟 / 无
- 基线：main `9cfc8964f`

## 目标（仅文字，不改任何逻辑）

唯一文件：`scripts/assemble_exhibition_bundle.ps1`。只替换 here-string / 字符串里的文案，**不动**变量、分支、路径、函数、编码（UTF-8 BOM）与行尾（CRLF）。行号以基线为准，先读再改。

| 行 | 旧文（定位用） | 新文 |
|---|---|---|
| 1002 | `Surge XT VST3 与工厂预设内嵌安装器（缺了才装，安装到机器 VST3 目录）：成曲两版渲染（lessonrender）使用；课例试听用包内预渲染 wav，不需要 Surge` | `Surge XT VST3 与工厂预设内嵌安装器（缺了才装，安装到机器 VST3 目录）：仅供仍以 Surge 为乐器的轨与出厂预设（.fxp）路径。课程试听/返听走包内 Juicy SF + GeneralUser GS 实时渲染与包内预渲染 wav，不需要 Surge。成曲步（s19）依赖 YuE2 生成引擎，本包不随附；未配置或不可达时该步如实返回生成引擎不可用` |
| 1012 | `Surge XT VST3 与工厂预设不随包：成曲两版渲染（lessonrender）需要机器预装 Surge XT 1.3.4（VST3 + C:/ProgramData/Surge XT），试听用预渲染 wav 不受影响` | `Surge XT VST3 与工厂预设不随包：仅供仍以 Surge 为乐器的轨与出厂预设（.fxp）路径；课程试听/返听走包内 Juicy SF + GeneralUser GS 与预渲染 wav，不需要 Surge。成曲步（s19）依赖 YuE2 生成引擎，不随包；未配置或不可达时该步如实返回生成引擎不可用` |
| 1336 | `本包只负责把音源与许可随安装器落位；课程默认乐器的切换与运行期装载接线在 613-C/613-D，不在本包。` | `课程默认乐器即以上两个随包音源；运行时按包内相对路径从本资源根装载（接线见 613-C/613-D）。` |
| 1543 | `仅“成曲两版渲染”需要，课例试听使用包内预渲染 wav。` | `仅供仍以 Surge 为乐器的轨与出厂预设（``.fxp``）路径。课程试听/返听走包内 Juicy SF + GeneralUser GS 实时渲染与包内预渲染 wav，不需要 Surge。` |
| 1564 | `课程默认乐器切换与运行期装载接线在 613-C/613-D，不在本包。` | `课程默认乐器即这两个随包音源，运行时按包内相对路径从 ``resources\`` 装载。` |
| 1576 之后 | （新增一条 `- ` 列表项） | `- **成曲步（s19）依赖 YuE2 生成引擎，本包不随附**：未配置或不可达时该步如实返回「生成引擎不可用」，其余步骤不受影响。需要现场成曲时，在 ``%USERPROFILE%\.vit\genapi_providers.json`` 写入可达的引擎地址（或用环境变量 ``VIT_GENAPI_CONFIG`` 指定配置文件路径）。` |
| 1598 | `3. **Surge XT（仅“成曲两版渲染”需要）**：装 Surge XT 1.3.4 VST3（…）与工厂数据（…）。课例试听使用包内预渲染 wav，不需要 Surge；纯新建工程也不需要。缺失时成曲渲染会如实报 preset/plugin 不可用，不会伪造成功。` | `3. **Surge XT（非必需）**：仅供仍以 Surge 为乐器的轨与出厂预设（``.fxp``）路径；课程试听/返听走包内 Juicy SF + GeneralUser GS 与预渲染 wav，不需要 Surge；纯新建工程也不需要。成曲步（s19）依赖 YuE2 生成引擎，不随包；未配置或不可达时该步如实返回生成引擎不可用。` |
| 1670 之后 | （使用说明新增一条 `- ` 列表项） | `- 成曲步（s19）依赖 YuE2 生成引擎，安装包不含；未配置时该步如实不可用，其余功能正常。` |
| 2052 | `不含 Surge XT 与第三方 VST3；成曲两版渲染需在 app 包所在机器预装 Surge XT 1.3.4 与工厂预设。` | `不含 Surge XT 与第三方 VST3；成曲步（s19）依赖 YuE2 生成引擎，不随包。` |

注意：1543 / 1564 / 1576 / 1598 / 2052 在 here-string 里，反引号是 PowerShell 转义的双反引号（``…``），照原样保留。

## 停止条件

- 任一旧文在基线里找不到或对不上 → 停，报实际行内容，不要猜着改。
- 发现需要改逻辑（分支、路径、安装器条目）才能表达清楚 → 停，报给 lead。
- 文件编码 / 行尾在 diff 里出现整文件变化 → 回退，按「只动这几行」重做。

## 验收

1. `git diff --stat` 只有这一个文件；diff 里只有上表文字。
2. 文件仍是 UTF-8 BOM + CRLF（`git diff --stat` 行数量级与上表相当，无整文件重写）。
3. PowerShell 语法解析 exit 0。
4. 零栈真实组装（**不带** `-MakeInstaller`，**不碰** `_pkg/installer-out`）到临时目录，示例工程用主检出的只读路径：
   `powershell -NoProfile -ExecutionPolicy Bypass -File <worktree>/scripts/assemble_exhibition_bundle.ps1 -SingleInstaller -PackageVersion 1.2 -RuntimeSourceRoot D:/Vit_DAW -OutDir D:/Vit_DAW_handtest/_work/PKG-DOCS-YUE-NOTE-1 -ExampleProject D:/Vit_DAW/coord/runs/PKG-EXAMPLE-DESIGN-1/example-project/example-design-lesson.vit -ExampleSidecar D:/Vit_DAW/coord/runs/PKG-EXAMPLE-DESIGN-1/example-project/.vit_agent/vitproj_b17926e2cbc44e1aae8f239805106ada`
   exit 0 后读生成件 `RUNBOOK.md`、`使用说明.md`、`resources/README.md`、`MANIFEST.json`，确认新文案在、旧句不在、无乱码；核对完删除该临时目录。
5. 在分支上提交（提交信息含卡号）；回执（≤15 行）写 `coord/runs/PKG-DOCS-YUE-NOTE-1/RECEIPT.md` 并一起提交；**不合入 main、不 push**。

## 文件域

- `scripts/assemble_exhibition_bundle.ps1`（仅文案）
- `coord/runs/PKG-DOCS-YUE-NOTE-1/`（证据 + 回执）
- 不改：`verify_bundle.ps1`、README、任何 Go / webui / 内核 / 课例内容

## 执行环境

- 复用既有打包线 worktree `D:/Vit_DAW_wt_installsingle611`（干净；其分支 `pc-611-edu-installer` 是 main 的祖先）：在其上 `git checkout -b pc-pkgdocs-1206 main` 后开工，不新建 4GB 级检出。

## 决策验收（lead，2026-12-06 晚）

- 分支 `pc-pkgdocs-1206`：`8b3ef487c`（脚本 + 证据）、`0eb6665ba`（回执）；执行侧 owner `exec-pkgdocs1206`（flash-worker），复用 worktree `D:/Vit_DAW_wt_installsingle611`。
- lead 定向 diff 复核：仅 `scripts/assemble_exhibition_bundle.ps1` 9 处文案（+9/−7），与卡面对照表逐条一致；门禁：解析 0、DryRun 0、零栈组装 0，生成件（RUNBOOK / 使用说明 / resources README / MANIFEST）新句在、旧句零残留。
- 环境备注：从 Git Bash 调该脚本时 `tar` 解析到 GNU tar 会使 `git archive` 抽取 exit 2；需把 `C:\Windows\System32`（bsdtar）置前（lead 出包时同样处理）。
- 证据：`coord/runs/PKG-DOCS-YUE-NOTE-1/`。验收通过，转 done。
