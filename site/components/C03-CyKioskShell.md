# C03 CyKioskShell

> 02 布局 · 应用根容器：顶栏、告警条占位、主内容区、叠层宿主与全屏登录层。

## 定位

应用根容器：顶栏、告警条占位、主内容区、叠层宿主与全屏登录层。

## 基础用法

```go
ui.NewCyKioskShell(ui.CyKioskShellOptions{
	TopBar: /* *CyTopBar */,
	AlertBar: /* fyne.CanvasObject */,
	AlertVisible: /* bool */,
	})
```

## 构造签名

`ui.NewCyKioskShell(ui.CyKioskShellOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| TopBar | `*CyTopBar` | — |
| AlertBar | `fyne.CanvasObject` | — |
| AlertVisible | `bool` | — |
| Content | `fyne.CanvasObject` | `B03` / `B04` / `B05` / `B06` |
| OverlayHost | `*CyOverlayHost` | — |
| LoginLayer | `fyne.CanvasObject` | — |
| ShowLogin | `bool` | — |
| PageScroll | `bool` | — |
| Padding | `CyInsets` | — |

## 效果演示

![CyKioskShell default](C03-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
