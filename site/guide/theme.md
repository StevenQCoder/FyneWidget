# 主题与设计令牌

组件库通过 `CyTheme`（C01）统一提供颜色、字体、字号、圆角、间距与断点令牌。所有 Cy 组件从该主题取令牌，保证视觉一致。

## 1. 初始化

```go
import "github.com/StevenQCoder/FyneWidget/ui"

a := app.New()
th := ui.NewCyTheme(ui.CyThemeOptions{})
a.Settings().SetTheme(th)
```

## 2. 可配置项

```go
th := ui.NewCyTheme(ui.CyThemeOptions{
	Palette:     ui.DefaultCyPalette(), // 覆盖调色板；未提供的字段回退内置表
	FontRegular: myRegularFont,         // 常规字体（fyne.Resource）
	FontBold:    myBoldFont,            // 粗体字体（nil 则回退常规）
	FontMono:    myMonoFont,            // 等宽字体
	BaseScale:   1.0,                   // 基准字号倍率（0.9–1.3）或 px 基准（13.5/14/15）
	Compact:     false,                 // 紧凑档位
	Breakpoint:  ui.BPWide,             // 断点档位（compact/medium/wide）
})
```

## 3. 调色板（CyPalette）

`ui.DefaultCyPalette()` 返回 §1.3 的 26 项默认色（`Bg`、`Surface`、`Text`、`Primary`、`StRunning` 等）。覆盖示例：

```go
p := ui.DefaultCyPalette()
p.Primary = color.NRGBA{R: 0x0e, G: 0x74, B: 0x8c, A: 0xff} // 品牌主色
th := ui.NewCyTheme(ui.CyThemeOptions{Palette: p})
a.Settings().SetTheme(th)
```

## 4. 取令牌色

组件内部与业务侧都可用包级函数按当前主题取色：

```go
c := ui.TokenColor(ui.Primary)       // 主色
c2 := ui.TokenColor(ui.StatusDone)   // 完成态文字色
```

`TokenColor` 优先读取当前 `app.Settings().Theme()`（若实现令牌提供者）的覆盖值，否则回退内置令牌表。

## 5. 断点

- 断点只用 1400 / 1500 两界，三档：`Compact`（≤1400）、`Medium`（1400–1500）、`Wide`（≥1500），按**可用宽度**判定，不按 DPI。
- 主题提供 `Breakpoint()`、`Compact()`、`SetBreakpoint(bp)`、`SetCompact(bool)`；组件据此隐藏副标题、切换间距等。

## 6. 字号与紧凑

- 基准字号默认 14px，紧凑档 13.5px；所有字号/间距令牌随基准字号等比缩放，边线与圆角固定。
- `BaseScale` 支持倍率（0.9–1.3）或 px 基准（13.5/14/15）。

## 7. 字体与图标资源

- 内嵌 Noto Sans SC Regular/Bold + Mono 子集（附 OFL 许可）与 32 个 24×24 SVG 图标（`ui/assets/`），经 `//go:embed` 打包。
- 未提供字体时回退内嵌字体，未知图标名回退 `info` 并记调试日志；不会回退到不可控系统字体。
