# C28 CyDateTrigger

> 05 交互表单 · 显示日期值的触发器，支持 sm/md/xs 尺寸与点击打开日历。

## 定位

显示日期值的触发器，支持 sm/md/xs 尺寸与点击打开日历。

## 基础用法

```go
ui.NewCyDateTrigger(ui.CyDateTriggerOptions{
	Value: /* string */,
	Placeholder: /* string */,
	Size: /* string */,
	})
```

## 构造签名

`ui.NewCyDateTrigger(ui.CyDateTriggerOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Value | `string` | — |
| Placeholder | `string` | — |
| Size | `string` | — |
| Width | `float32` | — |
| OnTapped | `func()` | — |

## 效果演示

![CyDateTrigger default](C28-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
