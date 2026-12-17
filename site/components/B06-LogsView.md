# B06 LogsView

> 07 业务 · 单列日志页视图，在接收/打印/操作日志间切换。

## 定位

单列日志页视图，在接收/打印/操作日志间切换。

## 基础用法

```go
ui.NewLogsView(ui.B06LogsOptions{
	LogsCard: /* *CyCard */,
	})
```

## 构造签名

`ui.NewLogsView(ui.B06LogsOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| LogsCard | `*CyCard` | — |

## 效果演示

![LogsView default](B06-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
