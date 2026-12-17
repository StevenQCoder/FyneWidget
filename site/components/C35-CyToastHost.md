# C35 CyToastHost

> 06 反馈弹层 · 右上角堆叠 Message Toast，支持类型、时长、操作按钮。

## 定位

右上角堆叠 Message Toast，支持类型、时长、操作按钮。

## 基础用法

```go
ui.NewCyToastHost(ui.CyToastHostOptions{
	Width: /* float32 */,
	Top: /* float32 */,
	Right: /* float32 */,
	})
```

## 构造签名

`ui.NewCyToastHost(ui.CyToastHostOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Width | `float32` | — |
| Top | `float32` | — |
| Right | `float32` | — |
| Gap | `float32` | — |
| DefaultDuration | `int` | — |
| ActionDuration | `int` | — |
| MaxVisible | `int` | — |

## 效果演示

![CyToastHost default](C35-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
