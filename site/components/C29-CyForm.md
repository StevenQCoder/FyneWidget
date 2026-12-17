# C29 CyForm

> 05 交互表单 · 基于跨列网格的表单容器，支持字段校验汇总与动作栏。

## 定位

基于跨列网格的表单容器，支持字段校验汇总与动作栏。

## 基础用法

```go
ui.NewCyForm(ui.CyFormOptions{
	Fields: /* []FormField */,
	Columns: /* int */,
	ColumnGap: /* float32 */,
	})
```

## 构造签名

`ui.NewCyForm(ui.CyFormOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Fields | `[]FormField` | — |
| Columns | `int` | — |
| ColumnGap | `float32` | — |
| RowGap | `float32` | — |
| Actions | `[]fyne.CanvasObject` | — |
| ActionsAlign | `string` | `start` / `end` / `between` |
| Padding | `[4]float32` | — |
| ShowErrorSummary | `bool` | — |
| OnSubmit | `func()` | — |

## 效果演示

![CyForm default](C29-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
