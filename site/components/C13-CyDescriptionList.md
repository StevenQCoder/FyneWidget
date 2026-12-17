# C13 CyDescriptionList

> 04 数据展示 · kv/boxed/summary/chip 多形态描述列表。

## 定位

kv/boxed/summary/chip 多形态描述列表。

## 基础用法

```go
ui.NewCyDescriptionList(ui.CyDescriptionListOptions{
	Rows: /* []KVRow */,
	Variant: /* string */,
	Dividers: /* bool */,
	})
```

## 构造签名

`ui.NewCyDescriptionList(ui.CyDescriptionListOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Rows | `[]KVRow` | — |
| Variant | `string` | — |
| Dividers | `bool` | — |
| RowPadding | `float32` | — |
| LabelWidth | `float32` | — |

## 效果演示

![CyDescriptionList default](C13-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
