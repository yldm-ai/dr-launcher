# DR Launcher

一个 Windows 程序启动器，用 Go 和 [NSGo](https://github.com/nsgo-dev/nsgo) 原生 UI 引擎编写。界面复刻 [PowerToys Run](https://github.com/microsoft/PowerToys)，匹配算法移植自 [Flow Launcher](https://github.com/Flow-Launcher/Flow.Launcher)。

## 功能

- 按 **Alt+Space**（全局快捷键，与 Flow Launcher 默认一致）呼出/隐藏搜索框
- 索引当前用户和所有用户的「开始」菜单（`.lnk`、`.url`、`.appref-ms`、`.exe`），以及 Microsoft Store 等打包应用（如 Windows Terminal、计算器、设置），后者通过 `shell:AppsFolder` 读取和启动
- 模糊匹配和首字母缩写匹配，算法移植自 Flow Launcher，例如 `vsc` 匹配 Visual Studio Code，命中的字符加粗
- 内置常用别名（`internal/programs/aliases.go`），例如 `vscode` 找到 Visual Studio Code、`wt` 或 `windows terminal` 找到 Terminal、`regedit` 找到注册表编辑器、`wechat` 找到微信
- 外观按 PowerToys Run 一比一复刻：532 宽的 Mica 窗口（PowerToys Run 是 640，这里按使用习惯调窄，且宽度固定不随内容变化）、Windows 11 圆角和阴影，出现在鼠标所在屏幕的水平中央、四分之一高度处；结果行的尺寸、字号、选中底色和强调色指示条都取自 PowerToys 源码，跟随系统切换浅色/深色和强调色
- 显示每个程序的真实图标（通过 Windows Shell 读取，与资源管理器一致）；默认显示 4 个结果，更多的可以滚动
- `↑`/`↓` 选择，`Enter` 启动，`Esc` 隐藏；也可以用鼠标点击结果
- 选中或鼠标悬停的结果右侧有和 PowerToys Run 相同的操作按钮：以管理员身份运行（`Ctrl+Shift+Enter`）、以其他用户身份运行（`Ctrl+Shift+U`）、打开所在文件夹（`Ctrl+Shift+E`）、在控制台中打开路径（`Ctrl+Shift+C`）
- 常驻托盘：启动后托盘图标直接显示在任务栏上，不会被收进 `^` 溢出区；单击显示启动器
- 托盘右键菜单是自绘的 Mica 面板（仿 WinUI MenuFlyout），出现在图标上方：显示启动器、重新加载程序、设置、退出，支持 `↑`/`↓`/`Enter`/`Esc`
- 设置窗口（托盘右键 › 设置…）：仿 NSGo gallery 的布局，侧边栏铺 Mica 云母材质，分「常规 / 外观 / 搜索 / 关于」四页
- 配置保存在 TOML 文件里，设置窗口里的每次改动立即写入并生效；手动编辑文件也会在一秒内被读取
- 界面支持英文和简体中文，跟随系统语言

## 配置文件

位置：`%APPDATA%\DR Launcher\config.toml`，首次启动时自动生成（带注释）。写错的值会被恢复为默认值，并在设置窗口顶部提示；文件无法解析时设置保持不变。

```toml
[general]
hotkey = "alt+space"          # 全局快捷键：修饰键（ctrl、alt、shift、meta）加一个键
launch_at_login = false       # 开机时启动
clear_query_on_show = true    # 每次呼出时清空搜索框

[appearance]
theme = "system"              # "system"、"light" 或 "dark"
backdrop = "mica"             # 启动器背景："mica"、"acrylic" 或 "none"

[search]
visible_results = 4           # 滚动前显示的结果数（1–10）
max_results = 30              # 最多结果数（10–100）
internet_shortcuts = true     # 是否包含「开始」菜单里的 .url
```

> 关于托盘图标：Windows 11 默认把新出现的托盘图标收进 `^` 溢出区。DR Launcher 首次启动时会把**自己的**图标设为「在任务栏显示」，也就是「设置 › 个性化 › 任务栏 › 其他系统托盘图标」里的开关。之后如果你手动把它拖回溢出区，这个选择会被保留，程序不会再改。

## 运行与构建

需要 Go 1.27.4 或更高版本。

```powershell
go tool nsgo dev      # 开发运行，保存后自动热重载
go tool nsgo test     # 运行测试
go tool nsgo check    # 静态检查
go tool nsgo build    # 打包到 dist/
```

`scripts/` 里有现成的脚本：

| 脚本 | 作用 |
| --- | --- |
| `scripts/lrun.ps1` | 一键编译并运行：检查、测试、编译本机版本，然后在当前控制台运行（日志直接输出）。加 `-SkipTests` 跳过检查和测试 |
| `scripts/build.ps1` | 检查、测试并编译到 `dist/`；`-SkipTests` 跳过检查和测试，`-Run` 编译后在后台启动 |
| `scripts/package.ps1` | 把上一次编译结果和许可证文件整理成便携版，放到 `out/DRLauncher` |

```powershell
.\scripts\lrun.ps1             # 一键编译运行
.\scripts\lrun.ps1 -SkipTests  # 跳过测试，更快
```

DR Launcher 每个用户只运行一份，再次启动只会把请求交给已经在运行的那一份，然后自己退出。所以 `lrun.ps1` 和 `build.ps1 -Run` 会先结束正在运行的 DR Launcher（包括 `nsgo dev` 启动的那份），再运行新编译的版本。

## 目录结构

| 路径 | 内容 |
| --- | --- |
| `main.go` | 应用入口：面板、全局快捷键、托盘 |
| `launcher.go` | 搜索框与结果列表界面 |
| `settings.go` | 设置的读取、保存和文件监视 |
| `settingsview.go` | 设置窗口 |
| `traymenu.go` | 自绘的托盘右键菜单 |
| `internal/config` | TOML 配置文件的格式、默认值和校验 |
| `theme.go` | PowerToys Run 使用的 WPF Fluent 颜色与字体（浅色/深色） |
| `placement.go` | 窗口位置（PowerToys Run 的规则） |
| `catalog.go` | 在后台扫描程序列表 |
| `icons.go` | 程序图标缓存，在后台读取 |
| `internal/matcher` | 移植自 Flow Launcher `StringMatcher` 的模糊匹配算法 |
| `internal/programs` | 「开始」菜单和打包应用扫描、别名、搜索排序，以及通过 `ShellExecuteW` 启动程序（含管理员、其他用户、控制台） |
| `internal/shellicon` | 通过 `IShellItemImageFactory` 读取程序图标 |
| `internal/nobeep` | 让输入框不再响铃：把 RichEdit（msftedit.dll）导入的 `MessageBeep` 换成空函数 |
| `internal/accent` | 读取系统强调色 |
| `internal/traypin` | 让托盘图标首次显示在任务栏上 |
| `scripts/` | 编译、一键运行、打包便携版的 PowerShell 脚本 |
| `tools/genicon` | 生成应用图标和托盘图标（`go run ./tools/genicon`） |
| `assets/` | 生成的图标 |
| `locales/` | 界面文案（en、zh-Hans） |

## 后续可以做的

- 拼音匹配（Flow Launcher 的 `IAlphabet`），例如用 `wx` 搜「微信」
- 注册表 App Paths、PATH 中的程序
- 在配置文件里自定义别名；打包应用的右键操作（如以管理员身份运行 Terminal）
- 启动次数记录和按使用频率排序
- 插件机制（计算器、网页搜索、文件搜索等）
- 在设置窗口里直接录制任意快捷键（目前提供常用组合，其它组合可以写进配置文件）

## 开源协议与致谢

本项目以 [MIT License](LICENSE) 发布。

- **Flow Launcher**（MIT License，Copyright (c) 2019 Flow-Launcher，Copyright (c) 2015 Wox）：`internal/matcher` 中的匹配算法和测试用例移植自 Flow Launcher；程序索引和交互方式也参考了它。
- **NSGo**（Apache License 2.0，Copyright 2026 ONEO）：作为 UI 引擎依赖使用，未做修改。设置窗口的布局参考了它的 `examples/gallery` 示例，用 NSGo 自带的 `ui` 组件搭建，没有复制示例代码。
- **BurntSushi/toml**（MIT License，Copyright (c) 2013 TOML authors）：读取 TOML 配置文件，作为依赖使用，未做修改。
- **PowerToys**（MIT License，Copyright (c) Microsoft Corporation）：界面复刻 PowerToys Run 的设计，尺寸、位置规则、结果副标题和操作按钮取自其源码，用 Go 重新实现，没有复制代码、图片或字体。
- **WPF Fluent 主题**（MIT License，Copyright (c) .NET Foundation and Contributors）：PowerToys Run 用它绘制界面，`theme.go` 使用它的浅色/深色颜色值。

应用图标由 `tools/genicon` 原创绘制。

每个文件来自哪里、改了什么，见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。上游许可证原文和 NSGo 的 NOTICE 原样保存在 [`licenses/`](licenses/)。分发二进制时，请一并附上这两部分。

本项目与 Flow Launcher、PowerToys、NSGo 均无隶属或背书关系。
