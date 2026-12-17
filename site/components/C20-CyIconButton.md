# C20 CyIconButton

> 05 交互表单 · 八种图标按钮样式，支持选中态、角标与禁用态。

## 定位

八种图标按钮样式，支持选中态、角标与禁用态。

## 基础用法

```go
ui.NewCyIconButton(ui.CyIconButtonOptions{
	Icon: /* string */,
	Kind: /* string */,
	Size: /* float32 */,
	})
```

## 构造签名

`ui.NewCyIconButton(ui.CyIconButtonOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Icon | `string` | — |
| Kind | `string` | — |
| Size | `float32` | — |
| IconSize | `float32` | — |
| Selected | `bool` | — |
| Badge | `int` | — |
| Disabled | `bool` | — |
| A11yLabel | `string` | — |
| OnTapped | `func()` | — |

## 效果演示

![CyIconButton default](C20-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
