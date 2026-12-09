# DR Launcher

一个 Windows 程序启动器，用 Go 和 [NSGo](https://github.com/nsgo-dev/nsgo) 原生 UI 引擎编写。界面复刻 [PowerToys Run](https://github.com/microsoft/PowerToys)，匹配算法移植自 [Flow Launcher](https://github.com/Flow-Launcher/Flow.Launcher)。

## 功能

- 按 **Alt+Space**（全局快捷键，与 Flow Launcher 默认一致）呼出/隐藏搜索框
- 索引当前用户和所有用户的「开始」菜单（`.lnk`、`.url`、`.appref-ms`、`.exe`）
- 模糊匹配和首字母缩写匹配，算法移植自 Flow Launcher，例如 `vsc` 匹配 Visual Studio Code，命中的字符加粗
- 外观按 PowerToys Run 一比一复刻：640 宽的 Mica 窗口、Windows 11 圆角和阴影，出现在鼠标所在屏幕的水平中央、四分之一高度处；结果行的尺寸、字号、选中底色和强调色指示条都取自 PowerToys 源码，跟随系统切换浅色/深色和强调色
- 显示每个程序的真实图标（通过 Windows Shell 读取，与资源管理器一致）；默认显示 4 个结果，更多的可以滚动
- `↑`/`↓` 选择，`Enter` 启动，`Esc` 隐藏；也可以用鼠标点击结果
- 选中或鼠标悬停的结果右侧有和 PowerToys Run 相同的操作按钮：以管理员身份运行（`Ctrl+Shift+Enter`）、以其他用户身份运行（`Ctrl+Shift+U`）、打开所在文件夹（`Ctrl+Shift+E`）、在控制台中打开路径（`Ctrl+Shift+C`）
- 常驻托盘：启动后托盘图标直接显示在任务栏上，不会被收进 `^` 溢出区；单击显示启动器，右键菜单可以重新加载程序列表或退出
- 界面支持英文和简体中文，跟随系统语言

> 关于托盘图标：Windows 11 默认把新出现的托盘图标收进 `^` 溢出区。DR Launcher 首次启动时会把**自己的**图标设为「在任务栏显示」，也就是「设置 › 个性化 › 任务栏 › 其他系统托盘图标」里的开关。之后如果你手动把它拖回溢出区，这个选择会被保留，程序不会再改。

## 运行与构建

需要 Go 1.27.4 或更高版本。

```powershell
go tool nsgo dev      # 开发运行，保存后自动热重载
go tool nsgo test     # 运行测试
go tool nsgo check    # 静态检查
go tool nsgo build    # 打包到 dist/
```

## 目录结构

| 路径 | 内容 |
| --- | --- |
| `main.go` | 应用入口：面板、全局快捷键、托盘 |
| `launcher.go` | 搜索框与结果列表界面 |
| `theme.go` | PowerToys Run 使用的 WPF Fluent 颜色与字体（浅色/深色） |
| `placement.go` | 窗口位置（PowerToys Run 的规则） |
| `catalog.go` | 在后台扫描程序列表 |
| `icons.go` | 程序图标缓存，在后台读取 |
| `internal/matcher` | 移植自 Flow Launcher `StringMatcher` 的模糊匹配算法 |
| `internal/programs` | 「开始」菜单扫描、搜索排序，以及通过 `ShellExecuteW` 启动程序（含管理员、其他用户、控制台） |
| `internal/shellicon` | 通过 `IShellItemImageFactory` 读取程序图标 |
| `internal/accent` | 读取系统强调色 |
| `internal/traypin` | 让托盘图标首次显示在任务栏上 |
| `tools/genicon` | 生成应用图标和托盘图标（`go run ./tools/genicon`） |
| `assets/` | 生成的图标 |
| `locales/` | 界面文案（en、zh-Hans） |

## 后续可以做的

- 拼音匹配（Flow Launcher 的 `IAlphabet`），例如用 `wx` 搜「微信」
- UWP / 商店应用、注册表 App Paths、PATH 中的程序
- 启动次数记录和按使用频率排序
- 插件机制（计算器、网页搜索、文件搜索等）
- 设置窗口（自定义快捷键、开机自启）

## 开源协议与致谢

本项目以 [MIT License](LICENSE) 发布。

- **Flow Launcher**（MIT License，Copyright (c) 2019 Flow-Launcher，Copyright (c) 2015 Wox）：`internal/matcher` 中的匹配算法和测试用例移植自 Flow Launcher；程序索引和交互方式也参考了它。
- **NSGo**（Apache License 2.0，Copyright 2026 ONEO）：作为 UI 引擎依赖使用，未做修改。
- **PowerToys**（MIT License，Copyright (c) Microsoft Corporation）：界面复刻 PowerToys Run 的设计，尺寸、位置规则、结果副标题和操作按钮取自其源码，用 Go 重新实现，没有复制代码、图片或字体。
- **WPF Fluent 主题**（MIT License，Copyright (c) .NET Foundation and Contributors）：PowerToys Run 用它绘制界面，`theme.go` 使用它的浅色/深色颜色值。

应用图标由 `tools/genicon` 原创绘制。

每个文件来自哪里、改了什么，见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。上游许可证原文和 NSGo 的 NOTICE 原样保存在 [`licenses/`](licenses/)。分发二进制时，请一并附上这两部分。

本项目与 Flow Launcher、PowerToys、NSGo 均无隶属或背书关系。
