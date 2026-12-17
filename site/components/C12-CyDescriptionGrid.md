# C12 CyDescriptionGrid

> 04 数据展示 · 按列权重排布的描述项网格，支持跨列与等宽数值样式。

## 定位

按列权重排布的描述项网格，支持跨列与等宽数值样式。

## 基础用法

```go
ui.NewCyDescriptionGrid(ui.CyDescriptionGridOptions{
	Columns: /* int */,
	Items: /* []DescItem */,
	Style: /* string */,
	})
```

## 构造签名

`ui.NewCyDescriptionGrid(ui.CyDescriptionGridOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Columns | `int` | — |
| Items | `[]DescItem` | — |
| Style | `string` | — |
| Size | `string` | — |
| LabelTone | `color.Color` | — |

## 效果演示

![CyDescriptionGrid default](C12-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
