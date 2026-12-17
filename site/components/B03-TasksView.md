# B03 TasksView

> 07 业务 · 三列任务首页装配：当前任务、已接收、队列、统计与历史卡片。

## 定位

三列任务首页装配：当前任务、已接收、队列、统计与历史卡片。

## 基础用法

```go
ui.NewTasksView(ui.B03TasksOptions{
	CurrentCard: /* *CyCard */,
	ReceivedCard: /* *CyCard */,
	QueueCard: /* *CyCard */,
	})
```

## 构造签名

`ui.NewTasksView(ui.B03TasksOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| CurrentCard | `*CyCard` | — |
| ReceivedCard | `*CyCard` | — |
| QueueCard | `*CyCard` | — |
| StatsCard | `*CyCard` | — |
| HistoryCard | `*CyCard` | — |
| Compact | `bool` | — |

## 效果演示

![TasksView default](B03-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
