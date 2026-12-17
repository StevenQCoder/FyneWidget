# C26 CySelect

> 05 交互表单 · 带占位与字段错误态的下拉选择，实现 CyField。

## 定位

带占位与字段错误态的下拉选择，实现 CyField。

## 基础用法

```go
ui.NewCySelect(ui.CySelectOptions{
	Key: /* string */,
	Label: /* string */,
	Options: /* []SelectOption */,
	})
```

## 构造签名

`ui.NewCySelect(ui.CySelectOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Key | `string` | — |
| Label | `string` | — |
| Options | `[]SelectOption` | — |
| Value | `string` | — |
| Placeholder | `string` | — |
| Disabled | `bool` | — |
| MinHeight | `float32` | — |
| OnChanged | `func(value string)` | — |

## 效果演示

![CySelect default](C26-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
