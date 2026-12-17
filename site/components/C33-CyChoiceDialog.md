# C33 CyChoiceDialog

> 06 反馈弹层 · 单选选项弹窗，支持图标、选项描述与当前选中标记。

## 定位

单选选项弹窗，支持图标、选项描述与当前选中标记。

## 基础用法

```go
ui.NewCyChoiceDialog(ui.CyChoiceOptions{
	Title: /* string */,
	Description: /* string */,
	Icon: /* string */,
	})
```

## 构造签名

`ui.NewCyChoiceDialog(ui.CyChoiceOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Title | `string` | — |
| Description | `string` | — |
| Icon | `string` | — |
| Options | `[]ChoiceOption` | — |
| Value | `string` | — |
| Width | `float32` | — |
| Padding | `float32` | — |
| OnPick | `func(value string)` | — |
| OnClose | `func()` | — |

## 效果演示

![CyChoiceDialog default](C33-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
