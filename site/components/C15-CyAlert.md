# C15 CyAlert

> 04 数据展示 · info/ok/warn/error 多类型提示条，支持摘要与动作按钮。

## 定位

info/ok/warn/error 多类型提示条，支持摘要与动作按钮。

## 基础用法

```go
ui.NewCyAlert(ui.CyAlertOptions{
	Type: /* string */,
	Icon: /* string */,
	Title: /* string */,
	})
```

## 构造签名

`ui.NewCyAlert(ui.CyAlertOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Type | `string` | — |
| Icon | `string` | — |
| Title | `string` | — |
| Description | `string` | — |
| Summary | `bool` | — |
| Actions | `[]AlertAction` | — |

## 效果演示

![CyAlert type info](C15-type-info.svg)

![CyAlert type warn](C15-type-warn.svg)

![CyAlert type error](C15-type-error.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
