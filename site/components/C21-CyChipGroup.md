# C21 CyChipGroup

> 05 交互表单 · 单值互斥筛选芯片组，支持数量/高度/间距与可选样式。

## 定位

单值互斥筛选芯片组，支持数量/高度/间距与可选样式。

## 基础用法

```go
ui.NewCyChipGroup(ui.CyChipGroupOptions{
	Options: /* []ChipOption */,
	Value: /* string */,
	Size: /* string */,
	})
```

## 构造签名

`ui.NewCyChipGroup(ui.CyChipGroupOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Options | `[]ChipOption` | — |
| Value | `string` | — |
| Size | `string` | — |
| Height | `float32` | — |
| Gap | `float32` | — |
| Variant | `string` | — |
| Wrap | `bool` | — |
| OnChanged | `func(value string)` | — |

## 效果演示

![CyChipGroup default](C21-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
