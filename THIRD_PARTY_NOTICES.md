# Third-party notices

DR Launcher uses or adapts the open-source projects below. Their full license texts are in [`licenses/`](licenses/), copied unchanged from the upstream repositories. DR Launcher is not affiliated with or endorsed by either project.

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
| `launcher.go` | Flow Launcher's UI behavior | The interaction model is the same: Alt+Space, arrow keys, Enter, Ctrl+Enter to open the folder, Esc. No code or assets are copied. |

Both copyright notices and the MIT permission notice are reproduced in the header of `internal/matcher/matcher.go` and in `licenses/Flow.Launcher-LICENSE.txt`.

## NSGo

- Project: https://github.com/nsgo-dev/nsgo
- License: Apache License 2.0 ([`licenses/nsgo-LICENSE.txt`](licenses/nsgo-LICENSE.txt))
- Copyright 2026 ONEO <https://oneo.me>
- NOTICE: [`licenses/nsgo-NOTICE.txt`](licenses/nsgo-NOTICE.txt), reproduced unchanged as section 4(d) of the Apache License requires. It also credits the projects NSGo itself builds on, such as NSH, purego, Ebitengine, Lucide, Taffy and the Unicode CLDR.

DR Launcher depends on NSGo as an unmodified Go module, the UI engine, and links it into the executable. No NSGo source file is copied into this repository or modified. The search glyph and the placeholder glyphs for programs without an icon are drawn with NSGo's bundled Lucide icon set (`icons/lucide`, ISC License, listed in NSGo's NOTICE).

## Fluent 2 design

`theme.go` uses the Windows color values and type ramp of Microsoft's Fluent 2 design system (https://fluent2.microsoft.design), such as TextFillColorPrimary and SubtleFillColorSecondary, as a reference for the look. No Fluent UI code, fonts or icons are copied. Segoe UI Variable is the system font Windows 11 ships and is not distributed with DR Launcher. The app and tray icons are original, drawn by `tools/genicon`.

When you distribute DR Launcher in binary form, include this file and the `licenses/` directory, for example next to the executable or in the installer.
