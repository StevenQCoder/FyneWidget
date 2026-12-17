# C05 CyCard

> 02 布局 · 统一卡头、主体与可选底栏，支持强调、渐变与内部滚动。

## 定位

统一卡头、主体与可选底栏，支持强调、渐变与内部滚动。

## 基础用法

```go
ui.NewCyCard(ui.CyCardOptions{
	Title: /* string */,
	Subtitle: /* string */,
	Icon: /* string */,
	})
```

## 构造签名

`ui.NewCyCard(ui.CyCardOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Title | `string` | — |
| Subtitle | `string` | — |
| Icon | `string` | — |
| HeaderTools | `fyne.CanvasObject` | — |
| HeaderGradient | `bool` | — |
| Emphasized | `bool` | — |
| Body | `fyne.CanvasObject` | — |
| Scrollable | `bool` | — |
| Footer | `fyne.CanvasObject` | — |
| BodyMinHeight | `float32` | — |

## 效果演示

![CyCard default](C05-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
