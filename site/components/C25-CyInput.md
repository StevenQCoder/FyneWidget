# C25 CyInput

> 05 交互表单 · 带标签、帮助、错误与校验函数的输入框，实现 CyField。

## 定位

带标签、帮助、错误与校验函数的输入框，实现 CyField。

## 基础用法

```go
ui.NewCyInput(ui.CyInputOptions{
	Key: /* string */,
	Label: /* string */,
	Required: /* bool */,
	})
```

## 构造签名

`ui.NewCyInput(ui.CyInputOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Key | `string` | — |
| Label | `string` | — |
| Required | `bool` | — |
| Value | `string` | — |
| Placeholder | `string` | — |
| Kind | `string` | `text` / `password` / `number` |
| PrefixIcon | `string` | — |
| Help | `string` | — |
| Error | `string` | — |
| Disabled | `bool` | — |
| MinHeight | `float32` | — |
| Radius | `float32` | — |
| ValidateFn | `func(value string) error` | — |
| OnChanged | `func(value string)` | — |
| OnSubmitted | `func(value string)` | — |

## 效果演示

![CyInput state default](C25-state-default.svg)

![CyInput state focus](C25-state-focus.svg)

![CyInput state error](C25-state-error.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
