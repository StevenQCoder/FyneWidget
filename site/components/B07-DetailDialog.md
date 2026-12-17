# B07 DetailDialog

> 07 业务 · 900 宽详情弹窗，按来源映射默认标题并提供长正文滚动。

## 定位

900 宽详情弹窗，按来源映射默认标题并提供长正文滚动。

## 基础用法

```go
ui.NewDetailDialog(ui.B07DetailOptions{
	Src: /* string */,
	Title: /* string */,
	Subtitle: /* string */,
	})
```

## 构造签名

`ui.NewDetailDialog(ui.B07DetailOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Src | `string` | `shipments` / `queue` / `history"；空或未知回退 "shipments` |
| Title | `string` | — |
| Subtitle | `string` | — |
| Body | `fyne.CanvasObject` | — |
| Footer | `fyne.CanvasObject` | — |
| OnClose | `func()` | — |

## 效果演示

![DetailDialog default](B07-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
