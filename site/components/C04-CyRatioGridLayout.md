# C04 CyRatioGridLayout

> 02 布局 · 按权重分配列宽、按固定/权重/内容分配行高的加权网格。

## 定位

按权重分配列宽、按固定/权重/内容分配行高的加权网格。

## 基础用法

```go
ui.NewCyRatioGridLayout(ui.CyRatioGridLayoutOptions{
	Columns: /* []float32 */,
	Rows: /* []CyGridRow */,
	Gap: /* float32 */,
	})
```

## 构造签名

`ui.NewCyRatioGridLayout(ui.CyRatioGridLayoutOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Columns | `[]float32` | — |
| Rows | `[]CyGridRow` | — |
| Gap | `float32` | — |
| Cells | `[]CyGridCell` | — |
| OnBreakpoint | `func(Breakpoint)` | — |

## 效果演示

![CyRatioGridLayout default](C04-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
