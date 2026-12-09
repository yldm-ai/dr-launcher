# Third-party notices

DR Launcher uses or adapts the open-source projects below. Their full license texts are in [`licenses/`](licenses/), copied unchanged from the upstream repositories. DR Launcher is not affiliated with or endorsed by any of them.

## Flow Launcher

- Project: https://github.com/Flow-Launcher/Flow.Launcher
- License: MIT ([`licenses/Flow.Launcher-LICENSE.txt`](licenses/Flow.Launcher-LICENSE.txt))
- Copyright (c) 2019 Flow-Launcher
- Copyright (c) 2015 Wox
- Version used: commit `a1d1e18d27491cb3fc08413cee6b8a84a2319ef7`

What DR Launcher uses:

| DR Launcher file | Derived from | How |
| --- | --- | --- |
| `internal/matcher/matcher.go` | `Flow.Launcher.Infrastructure/StringMatcher.cs`, `Flow.Launcher.Plugin/SharedModels/MatchResult.cs` | Ported from C# to Go (fuzzy and acronym matching, scoring, search precision). The file header lists the changes. |
| `internal/matcher/matcher_test.go` | `Flow.Launcher.Test/FuzzyMatcherTest.cs` | Test cases ported to Go tests. |
| `internal/programs/programs.go` | `Plugins/Flow.Launcher.Plugin.Program/Programs/Win32.cs` | Its behavior is the model (which Start Menu folders and file types are indexed). The Go code is new, not a translation. |
| `main.go` | Flow Launcher's default shortcut | Alt+Space shows the launcher. |

Both copyright notices and the MIT permission notice are reproduced in the header of `internal/matcher/matcher.go` and in `licenses/Flow.Launcher-LICENSE.txt`.

## PowerToys (PowerToys Run)

- Project: https://github.com/microsoft/PowerToys
- License: MIT ([`licenses/PowerToys-LICENSE.txt`](licenses/PowerToys-LICENSE.txt))
- Copyright (c) Microsoft Corporation. All rights reserved.
- Version used: commit `5ffe2b9b482c9992ca734507d0057ea29846d219`

The launcher's window and list reproduce PowerToys Run's design. No PowerToys code is compiled into DR Launcher, and no image, icon or font of it is copied. What is taken are its layout values, its placement rule, its result subtitles and its context buttons, written anew in Go with NSGo:

| DR Launcher file | Taken from (under `src/modules/launcher/`) | What |
| --- | --- | --- |
| `launcher.go` | `PowerLauncher/MainWindow.xaml`, `LauncherControl.xaml`, `ResultList.xaml`, `Styles/Styles.xaml`, `ViewModel/ResultsViewModel.cs`, `Converters/HighlightTextConverter.cs` | The window (640 wide there; DR Launcher keeps it at a fixed 532); the search box's margins, 20 pt search glyph and 16 pt text; the divider; the result rows (44 pt grid, 4 pt padding, 4 pt corners, 2 pt apart, 24 pt icon, 16 pt title with semibold matches, 12 pt subtitle at 0.6 opacity); the 3 by 24 selection pill; the hover and selected fills; the 42 pt context buttons; four visible results before the list scrolls (`MaxHeight = n × 56 + 16`, default n = 4). |
| `launcher.go`, `locales/en.yaml` | `Plugins/Microsoft.Plugin.Program/Programs/Win32Program.cs`, its `Properties/Resources.resx` | The context buttons (run as administrator, run as different user, open containing folder, open path in console), their Segoe Fluent Icons glyphs and Ctrl+Shift shortcuts, which ones Internet shortcuts get, the subtitles "Application" and "Internet shortcut application", and the placeholder "Start typing...". The Chinese translations are DR Launcher's own. |
| `placement.go` | `PowerLauncher/MainWindow.xaml.cs` (`MoveToDesiredPosition`) | The window shows centered on the monitor with the pointer, its top a quarter of the way down the work area. |
| `theme.go` | `PowerLauncher/Helper/ThemeManager.cs` | Mica behind the window on Windows 11; `#fafafa` and `#202020` without a backdrop. |

## WPF Fluent theme

- Project: https://github.com/dotnet/wpf (`src/Microsoft.DotNet.Wpf/src/Themes/PresentationFramework.Fluent`)
- License: MIT ([`licenses/dotnet-wpf-LICENSE.txt`](licenses/dotnet-wpf-LICENSE.txt))
- Copyright (c) .NET Foundation and Contributors
- Version used: commit `06f8eda9fda25ff1a159c7f9924adf90f0ec04f1`

PowerToys Run draws with this theme, so `theme.go` uses its light and dark color values (`Resources/Theme/Light.xaml`, `Dark.xaml`), named after their resources: TextFillColorPrimary, TextFillColorSecondary, DividerStrokeColorDefault, SubtleFillColorSecondary and Tertiary, ControlAltFillColorQuarternary, KeyboardFocusBorderColor, and the accent shades of ListViewItemPillFillBrush. No XAML is copied.

## NSGo

- Project: https://github.com/nsgo-dev/nsgo
- License: Apache License 2.0 ([`licenses/nsgo-LICENSE.txt`](licenses/nsgo-LICENSE.txt))
- Copyright 2026 ONEO <https://oneo.me>
- NOTICE: [`licenses/nsgo-NOTICE.txt`](licenses/nsgo-NOTICE.txt), reproduced unchanged as section 4(d) of the Apache License requires. It also credits the projects NSGo itself builds on, such as NSH, purego, Ebitengine, Lucide, Taffy and the Unicode CLDR.

DR Launcher depends on NSGo as an unmodified Go module, the UI engine, and links it into the executable. No NSGo source file is copied into this repository or modified.

The settings window (`settingsview.go`) follows the layout of NSGo's gallery example (`examples/gallery`, commit `d8aba68299f40c17a8924a0b0f006db59d6b2411`): a sidebar over Mica, a page title, and grouped rows of settings. It is built from NSGo's own `ui` components (`SidebarShell`, `Sidebar`, `FormSection`, `FormRow`, `Select`, `Switch`, `NumberInput`, `Button`), used through their public API; no gallery code is copied.

## BurntSushi/toml

- Project: https://github.com/BurntSushi/toml
- License: MIT ([`licenses/BurntSushi-toml-LICENSE.txt`](licenses/BurntSushi-toml-LICENSE.txt))
- Copyright (c) 2013 TOML authors
- Version used: v1.6.0

`internal/config` reads the settings file (`config.toml`) with it, as an unmodified Go module linked into the executable.

## System fonts

Segoe UI, Microsoft YaHei UI and Segoe Fluent Icons are fonts Windows ships. DR Launcher names them and uses them where Windows has them, and does not distribute them. The app and tray icons are original, drawn by `tools/genicon`.

When you distribute DR Launcher in binary form, include this file and the `licenses/` directory, for example next to the executable or in the installer.
