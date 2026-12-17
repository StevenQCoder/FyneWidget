# C18 CyQrCode

> 04 数据展示 · 确定性演示矩阵二维码，支持尺寸、颜色与点击回调。

## 定位

确定性演示矩阵二维码，支持尺寸、颜色与点击回调。

## 基础用法

```go
ui.NewCyQrCode(ui.CyQrCodeOptions{
	Matrix: /* [][]bool */,
	Modules: /* int */,
	Seed: /* int64 */,
	})
```

## 构造签名

`ui.NewCyQrCode(ui.CyQrCodeOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Matrix | `[][]bool` | — |
| Modules | `int` | — |
| Seed | `int64` | — |
| Size | `float32` | — |
| DarkColor | `color.Color` | — |
| LightColor | `color.Color` | — |
| OnTapped | `func()` | — |

## 效果演示

![CyQrCode default](C18-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
