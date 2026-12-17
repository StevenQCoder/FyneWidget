# C01 CyTheme

> 01 基础 · 全局主题对象：颜色令牌、字体与字号、断点与紧凑档位。

## 定位

全局主题对象：颜色令牌、字体与字号、断点与紧凑档位。

## 基础用法

```go
ui.NewCyTheme(ui.CyThemeOptions{
	Palette: /* CyPalette */,
	FontRegular: /* fyne.Resource */,
	FontBold: /* fyne.Resource */,
	})
```

## 构造签名

`ui.NewCyTheme(ui.CyThemeOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Palette | `CyPalette` | — |
| FontRegular | `fyne.Resource` | — |
| FontBold | `fyne.Resource` | — |
| FontMono | `fyne.Resource` | — |
| BaseScale | `float32` | — |
| Compact | `bool` | — |
| Breakpoint | `Breakpoint` | — |

## 效果演示

![CyTheme default](C01-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
