# C07 CyTopBar

> 03 导航 · 应用顶部品牌区、时钟与操作按钮，支持自动运行/来源状态与导航角标。

## 定位

应用顶部品牌区、时钟与操作按钮，支持自动运行/来源状态与导航角标。

## 基础用法

```go
ui.NewCyTopBar(ui.CyTopBarOptions{
	BrandLogo: /* fyne.CanvasObject */,
	BrandName: /* string */,
	BrandSub: /* string */,
	})
```

## 构造签名

`ui.NewCyTopBar(ui.CyTopBarOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| BrandLogo | `fyne.CanvasObject` | — |
| BrandName | `string` | — |
| BrandSub | `string` | — |
| AutoRun | `bool` | — |
| LastAutoAt | `string` | — |
| SourceText | `string` | — |
| SourceTone | `string` | — |
| PrinterText | `string` | — |
| ClockText | `string` | — |
| ActiveView | `string` | — |
| NavBadge | `int` | — |
| ShowMeta | `bool` | — |
| OnAction | `func(key string)` | — |

## 效果演示

![CyTopBar default](C07-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
