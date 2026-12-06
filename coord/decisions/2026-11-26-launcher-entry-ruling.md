# 手测/演示启动入口（2026-11-26 晚，用户要求 + 实测定案）

## 事实

- 桌面 `Vit-DAW手测v6-VitShell.cmd` 失败根因：文件是 **LF-only 换行**（10 LF、0 CRLF）。
  cmd.exe 对批处理的 LF 解析不可靠——注释行被当命令执行（用户看到 `'Vit-DAW'`、
  `'Wrapper:'` 报错），`set "WRAPPER=..."` 也失效 → `[ERROR] Wrapper not found:`。
  与内容/路径无关，纯换行格式问题。
- 产品入口本体可用：`VitShell.exe` + `--dev-root/--godot-exe/--godot-project-dir`
  直连实测 exit 无异常，Vit 主窗 + agent(7878) + 内核(5555/5556) 全起，关窗全退。

## 定案（本晚起用）

1. **主入口 = 桌面快捷方式 `C:\Users\timoz\Desktop\Vit-DAW.lnk`**：直接指向
   `D:\Godot\project\vit-daw-frontend\VitShell\build\Release\VitShell.exe`，参数
   内嵌（dev-root D:\Vit_DAW、godot-exe、godot-project-dir），工作目录=Release，
   图标=`docs/Vit-logo.ico`。已实测：双击后 Vit 窗 + 三进程起，关窗全退。
2. **备用 = 桌面 `Vit-DAW手测v6-VitShell.cmd` 已重写为 CRLF + 纯 ASCII**（直连
   VitShell.exe，不再经中文路径 wrapper）。
3. 原 `VitShell/build/Release/启动VitShell.cmd` 保留不动（历史 wrapper，不再作桌面入口）。

## 最终形态（待用户选定后开卡）

- 方案 B（推荐给展演）：做一个**便携 launcher exe**（`Vit-DAW.exe`，带图标）放在
  Release 目录旁，自己解析相对路径并拉起 VitShell（用户无需任何参数/快捷方式也可双击）。
- 方案 C（发版形态）：安装包/发布目录让 `VitShell.exe` **无参启动**（读同目录配置），
  安装器创建开始菜单+桌面快捷方式（图标随 exe）。Mac 侧对应 `Vit-DAW.app`。
- 现状 A（快捷方式+参数）已满足展演；B/C 不影响今晚使用。
