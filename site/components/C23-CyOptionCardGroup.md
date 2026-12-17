# C23 CyOptionCardGroup

> 05 交互表单 · 可跨列的选项卡片组，支持说明、禁用与选中标记。

## 定位

可跨列的选项卡片组，支持说明、禁用与选中标记。

## 基础用法

```go
ui.NewCyOptionCardGroup(ui.CyOptionCardGroupOptions{
	Items: /* []OptionCard */,
	Value: /* string */,
	Columns: /* int */,
	})
```

## 构造签名

`ui.NewCyOptionCardGroup(ui.CyOptionCardGroupOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Items | `[]OptionCard` | — |
| Value | `string` | — |
| Columns | `int` | — |
| Compact | `bool` | — |
| OnChanged | `func(value string)` | — |

## 效果演示

![CyOptionCardGroup default](C23-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
