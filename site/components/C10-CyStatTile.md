# C10 CyStatTile

> 04 数据展示 · 带图标与色调的统计数值磁贴，支持 SetValue 更新。

## 定位

带图标与色调的统计数值磁贴，支持 SetValue 更新。

## 基础用法

```go
ui.NewCyStatTile(ui.CyStatTileOptions{
	Label: /* string */,
	Value: /* string */,
	Tone: /* string */,
	})
```

## 构造签名

`ui.NewCyStatTile(ui.CyStatTileOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Label | `string` | — |
| Value | `string` | — |
| Tone | `string` | — |
| Icon | `string` | — |

## 效果演示

![CyStatTile default](C10-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
