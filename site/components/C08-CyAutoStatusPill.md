# C08 CyAutoStatusPill

> 03 导航 · 展示手动/无人值守运行状态、最近自动推进时间与点击入口。

## 定位

展示手动/无人值守运行状态、最近自动推进时间与点击入口。

## 基础用法

```go
ui.NewCyAutoStatusPill(ui.CyAutoStatusPillOptions{
	Running: /* bool */,
	LastAutoAt: /* string */,
	PausedSubText: /* string */,
	})
```

## 构造签名

`ui.NewCyAutoStatusPill(ui.CyAutoStatusPillOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Running | `bool` | — |
| LastAutoAt | `string` | — |
| PausedSubText | `string` | — |
| OnTapped | `func()` | — |

## 效果演示

![CyAutoStatusPill default](C08-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
