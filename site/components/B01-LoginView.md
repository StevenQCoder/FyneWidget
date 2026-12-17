# B01 LoginView

> 07 业务 · 深色渐变全屏登录面板，含二维码登录与演示入口显隐。

## 定位

深色渐变全屏登录面板，含二维码登录与演示入口显隐。

## 基础用法

```go
ui.NewLoginView(ui.B01LoginOptions{
	OnDemoLogin: /* func() */,
	OnQrTapped: /* func() */,
	Logo: /* fyne.Resource */,
	})
```

## 构造签名

`ui.NewLoginView(ui.B01LoginOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| OnDemoLogin | `func()` | — |
| OnQrTapped | `func()` | — |
| Logo | `fyne.Resource` | — |
| Compact | `bool` | — |
| HideDemoEntry | `bool` | — |

## 效果演示

![LoginView default](B01-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
