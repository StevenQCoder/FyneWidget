# C30 CyOverlayHost

> 06 反馈弹层 · 按 Z 序管理页面弹层与遮罩，支持按 ID 移除与遮罩回调。

## 定位

按 Z 序管理页面弹层与遮罩，支持按 ID 移除与遮罩回调。

## 基础用法

```go
ui.NewCyOverlayHost(ui.CyOverlayHostOptions{
	MaxWidthRatio: /* float32 */,
	MaxHeightRatio: /* float32 */,
	})
```

## 构造签名

`ui.NewCyOverlayHost(ui.CyOverlayHostOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| MaxWidthRatio | `float32` | — |
| MaxHeightRatio | `float32` | — |

## 效果演示

![CyOverlayHost default](C30-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
