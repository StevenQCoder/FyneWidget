# C27 CySwitch

> 05 交互表单 · 可带动画的开关控件，支持 SetChecked 与字段错误态。

## 定位

可带动画的开关控件，支持 SetChecked 与字段错误态。

## 基础用法

```go
ui.NewCySwitch(ui.CySwitchOptions{
	Key: /* string */,
	Checked: /* bool */,
	Label: /* string */,
	})
```

## 构造签名

`ui.NewCySwitch(ui.CySwitchOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Key | `string` | — |
| Checked | `bool` | — |
| Label | `string` | — |
| TrackWidth | `float32` | — |
| TrackHeight | `float32` | — |
| Animate | `bool` | — |
| Disabled | `bool` | — |
| OnChanged | `func(checked bool)` | — |

## 效果演示

![CySwitch default](C27-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
