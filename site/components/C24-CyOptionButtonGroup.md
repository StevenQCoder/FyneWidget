# C24 CyOptionButtonGroup

> 05 交互表单 · 支持图标与多列等宽排布的选项按钮组。

## 定位

支持图标与多列等宽排布的选项按钮组。

## 基础用法

```go
ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
	Options: /* []OptionItem */,
	Value: /* string */,
	Columns: /* int */,
	})
```

## 构造签名

`ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Options | `[]OptionItem` | — |
| Value | `string` | — |
| Columns | `int` | — |
| MinHeight | `float32` | — |
| Gap | `float32` | — |
| OnChanged | `func(value string)` | — |

## 效果演示

![CyOptionButtonGroup default](C24-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
