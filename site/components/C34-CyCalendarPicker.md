# C34 CyCalendarPicker

> 06 反馈弹层 · 周一起始的月历选择器，支持跨月切换、今天/清空与已选状态。

## 定位

周一起始的月历选择器，支持跨月切换、今天/清空与已选状态。

## 基础用法

```go
ui.NewCyCalendarPicker(ui.CyCalendarOptions{
	Title: /* string */,
	Subtitle: /* string */,
	Value: /* string */,
	})
```

## 构造签名

`ui.NewCyCalendarPicker(ui.CyCalendarOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Title | `string` | — |
| Subtitle | `string` | — |
| Value | `string` | — |
| Today | `string` | — |
| Clearable | `bool` | — |
| Width | `float32` | — |
| OnSelect | `func(date string)` | — |
| OnClear | `func()` | — |
| OnClose | `func()` | — |

## 效果演示

![CyCalendarPicker default](C34-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
