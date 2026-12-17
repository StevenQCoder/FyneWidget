# B05 SettingsView

> 07 业务 · 三列设置页装配：默认打印机、运行参数、纸张、用户与表单卡片。

## 定位

三列设置页装配：默认打印机、运行参数、纸张、用户与表单卡片。

## 基础用法

```go
ui.NewSettingsView(ui.B05SettingsOptions{
	DefaultPrinterCard: /* *CyCard */,
	RuntimeCard: /* *CyCard */,
	PaperCard: /* *CyCard */,
	})
```

## 构造签名

`ui.NewSettingsView(ui.B05SettingsOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| DefaultPrinterCard | `*CyCard` | — |
| RuntimeCard | `*CyCard` | — |
| PaperCard | `*CyCard` | — |
| UserCard | `*CyCard` | — |
| FormCard | `*CyCard` | — |
| Compact | `bool` | — |

## 效果演示

![SettingsView default](B05-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
