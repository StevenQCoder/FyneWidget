# C11 CyProgressBar

> 04 数据展示 · 支持主色/完成/警告/错误色调与 450ms 动画的进度条。

## 定位

支持主色/完成/警告/错误色调与 450ms 动画的进度条。

## 基础用法

```go
ui.NewCyProgressBar(ui.CyProgressBarOptions{
	Value: /* float32 */,
	Max: /* float32 */,
	Height: /* float32 */,
	})
```

## 构造签名

`ui.NewCyProgressBar(ui.CyProgressBarOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Value | `float32` | — |
| Max | `float32` | — |
| Height | `float32` | — |
| Tone | `string` | — |
| TrackColor | `color.Color` | — |
| Animate | `bool` | — |

## 效果演示

![CyProgressBar default](C11-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
