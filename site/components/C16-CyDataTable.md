# C16 CyDataTable

> 04 数据展示 · 列宽加权分配的数据表格，支持高亮行、空态与长表告警。

## 定位

列宽加权分配的数据表格，支持高亮行、空态与长表告警。

## 基础用法

```go
ui.NewCyDataTable(ui.CyDataTableOptions{
	Columns: /* []TableColumn */,
	Rows: /* []TableRow */,
	OnRowTapped: /* func(id string) */,
	})
```

## 构造签名

`ui.NewCyDataTable(ui.CyDataTableOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Columns | `[]TableColumn` | — |
| Rows | `[]TableRow` | — |
| OnRowTapped | `func(id string)` | — |
| Dense | `bool` | — |
| HeaderHeight | `float32` | — |
| RowMinHeight | `float32` | — |
| ShowHeader | `bool` | — |
| HighlightTopRow | `bool` | — |
| EmptyView | `fyne.CanvasObject` | — |
| A11yLabel | `string` | — |

## 效果演示

![CyDataTable default](C16-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
