# C31 CyDialog

> 06 反馈弹层 · 带头部渐变、主体滚动与页脚操作区的通用弹窗。

## 定位

带头部渐变、主体滚动与页脚操作区的通用弹窗。

## 基础用法

```go
ui.NewCyDialog(ui.CyDialogOptions{
	Title: /* string */,
	Subtitle: /* string */,
	Width: /* float32 */,
	})
```

## 构造签名

`ui.NewCyDialog(ui.CyDialogOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Title | `string` | — |
| Subtitle | `string` | — |
| Width | `float32` | — |
| Height | `float32` | — |
| MaxHeightRatio | `float32` | — |
| HeaderGradient | `bool` | — |
| ShowHeader | `bool` | — |
| ShowClose | `bool` | — |
| CloseEnabled | `bool` | — |
| MaskClosable | `bool` | — |
| Body | `fyne.CanvasObject` | — |
| BodyScroll | `bool` | — |
| BodyPadding | `[4]float32` | — |
| Footer | `fyne.CanvasObject` | — |
| FooterAlign | `string` | `end` / `between` |
| OnClose | `func()` | — |

## 效果演示

![CyDialog default](C31-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
