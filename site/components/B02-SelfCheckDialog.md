# B02 SelfCheckDialog

> 07 业务 · 强制/非强制自检弹窗，展示检查项、摘要与接收端配置。

## 定位

强制/非强制自检弹窗，展示检查项、摘要与接收端配置。

## 基础用法

```go
ui.NewSelfCheckDialog(ui.B02SelfCheckOptions{
	Force: /* bool */,
	Items: /* []CheckItem */,
	Summary: /* string */,
	})
```

## 构造签名

`ui.NewSelfCheckDialog(ui.B02SelfCheckOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Force | `bool` | — |
| Items | `[]CheckItem` | — |
| Summary | `string` | — |
| SummaryTone | `string` | `success` / `warn` / `error"（空默认 success）` |
| ReceiverConfig | `fyne.CanvasObject` | — |
| OnRecheck | `func()` | — |
| OnComplete | `func()` | — |
| OnClose | `func()` | — |

## 效果演示

![SelfCheckDialog default](B02-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
