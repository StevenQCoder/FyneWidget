# C22 CySegmentedTabs

> 05 交互表单 · 分段式互斥标签切换，支持 SetValue 与换行布局。

## 定位

分段式互斥标签切换，支持 SetValue 与换行布局。

## 基础用法

```go
ui.NewCySegmentedTabs(ui.CySegmentedTabsOptions{
	Items: /* []TabItem */,
	Value: /* string */,
	MinHeight: /* float32 */,
	})
```

## 构造签名

`ui.NewCySegmentedTabs(ui.CySegmentedTabsOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Items | `[]TabItem` | — |
| Value | `string` | — |
| MinHeight | `float32` | — |
| OnChanged | `func(value string)` | — |

## 效果演示

![CySegmentedTabs default](C22-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
