# PKG-EXAMPLE-DESIGN-1：干净 design 绑定示例工程 + 611 打包脚本 design 绑定改写

- 发卡：lead（DSH 决策会话）/ 2026-12-05 14:0x
- 状态：**执行中**（lead 亲做；出包准备，不并入五卡验收）
- 来源：611 单安装器 DoD 边界「lead 应在手测窗生成干净工程后用 `-ExampleProject` 重新组装」；出包预检 DryRun 发现示例默认仍取冻结 fixture。
- 目标：
  1. 在产品内新建一个 **design 绑定**（`source_kind=design`）的干净工程（s0，未开始）作为安装包示例；工程文件 + `.vit_agent/<uuid>/lesson/binding.json`。
  2. `scripts/assemble_exhibition_bundle.ps1` 的 `-ExampleSidecar` 改写当前硬编码 `coord/.../lesson-document.v0.yaml`；S5 后 design 绑定应改写为包内 `design.v2.yaml` 并重算 `design_sha256`（否则绑定不一致，面板 gate 失败/降级）。
- 文件域：`scripts/assemble_exhibition_bundle.ps1`（仅示例 binding 改写分支）；示例工件 `D:/Vit_DAW_handtest/LEAD-PKG-EXAMPLE-20261205/`（不入库）；证据 `coord/runs/PKG-EXAMPLE-DESIGN-1/`。不改产品代码/课程内容/设计源。
- 验收：
  - 示例 `.vit` 的 `vit_project_uuid` 与 `.vit_agent/<uuid>/lesson/binding.json` 的 uuid 一致；binding `source_kind=design`、`design_sha256` 与 design.v2.yaml 一致。
  - `-Mode Project -OutDir <temp> -ExampleProject <vit> -ExampleSidecar <.vit_agent/<uuid>>` 组装 exit 0；包内示例 `binding.document_path` 指向包内 `coord/lesson-designs/music-creation-unit2/design.v2.yaml`，`design_sha256` 与包内文件一致。
  - `-SingleInstaller -DryRun -ExampleProject ... -ExampleSidecar ...` exit 0。
- 停止条件：`lesson/document/create` 不能产出 design 绑定（停，回 lead）；示例侧车含运行时大件（history/derived）→ 只复制 `.vit_agent/<uuid>/lesson` + `manifest.v2.json`。
- 领取：2026-12-05 14:0x / owner `lead` / 主检出（不建 worktree；脚本+示例工件）/ 基线 `54e2a8f78`。

## 验收（lead 自验，2026-12-05 14:1x）

- **示例**：产品 `/agent/lesson/document/create` 建 `example-design-lesson.vit`（VIT1 二进制 2,198 B，uuid `vitproj_b179…`，`source_kind=design`，`design_sha256=435255ae…`，21 步/38 材料/11 题）；侧车 `.vit_agent/<uuid>/{lesson/binding.json,manifest.v2.json}`；随证据复制到 `coord/runs/PKG-EXAMPLE-DESIGN-1/example-project/`。
- **脚本**：`New-ExampleProjectPayload` 增 VIT1 侧车目录名取 uuid（XML 回退）；design 绑定 `document_path` 改为**包根相对** `coord/lesson-designs/music-creation-unit2/design.v2.yaml` + `design_sha256` 按包内文件重算；document/旧绑定路径也改相对并重算 `document_sha256`；BOM 保留、Parser 0 error。
- **门禁**：`-Mode Project` 组装 **exit 0**（137 件/50.4MB）；`verify_bundle.ps1` **PASS**；包根 cwd agent 探针 `bound=True hash_match=True source_kind=design problem=""` + 图片 `200/png/155,155 B`；`-SingleInstaller -DryRun` **exit 0**（1.32GB/**2239** 件）。
- **最终出包**（用户复测通过后）：`-SingleInstaller -MakeInstaller -PackageVersion 1.1 -ExampleProject/-ExampleSidecar <本卡证据路径> -Force` + `verify_bundle` + 真实 UAC 安装/启动腿；安装后打开示例核 bound/hash_match/图片。若安装后 Start 腿不成立（相对路径依赖 cwd），回退默认 fixture。
- 证据：`coord/runs/PKG-EXAMPLE-DESIGN-1/REPORT.md`、`project-assembly.log`、`verify-project.log`、`probe-example-binding.txt`、`single-dryrun.log`、示例 `.vit`+侧车。
- 栈：产品栈已拆、六端口 free、三文件哈希复原；后续组装/探针/DryRun 零栈或 agent-only。
- 状态：**执行完成，待最终出包安装腿**。
