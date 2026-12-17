# C32 CyConfirmDialog

> 06 反馈弹层 · 危险/主色/成功确认弹窗，支持说明、信息行与双按钮。

## 定位

危险/主色/成功确认弹窗，支持说明、信息行与双按钮。

## 基础用法

```go
ui.NewCyConfirmDialog(ui.CyConfirmDialogOptions{
	Icon: /* string */,
	IconTone: /* string */,
	Title: /* string */,
	})
```

## 构造签名

`ui.NewCyConfirmDialog(ui.CyConfirmDialogOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Icon | `string` | — |
| IconTone | `string` | — |
| Title | `string` | — |
| Intro | `string` | — |
| IntroTone | `string` | — |
| Message | `string` | — |
| Rows | `[]KVRow` | — |
| Tip | `string` | — |
| TipTone | `string` | — |
| ConfirmText | `string` | — |
| ConfirmKind | `string` | — |
| ShowConfirm | `bool` | — |
| CancelText | `string` | — |
| Width | `float32` | — |
| Padding | `float32` | — |
| MaxDescHeight | `float32` | — |
| MaskClosable | `bool` | — |
| OnConfirm | `func()` | — |
| OnCancel | `func()` | — |

## 效果演示

![CyConfirmDialog kind primary](C32-kind-primary.svg)

![CyConfirmDialog kind danger](C32-kind-danger.svg)

![CyConfirmDialog kind success](C32-kind-success.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
