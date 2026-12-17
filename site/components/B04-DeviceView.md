# B04 DeviceView

> 07 业务 · 设备信息两列装配：横幅、摘要、身份、耗材与系统信息卡片。

## 定位

设备信息两列装配：横幅、摘要、身份、耗材与系统信息卡片。

## 基础用法

```go
ui.NewDeviceView(ui.B04DeviceOptions{
	BannerCard: /* *CyCard */,
	SummaryCard: /* *CyCard */,
	IdentityCard: /* *CyCard */,
	})
```

## 构造签名

`ui.NewDeviceView(ui.B04DeviceOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| BannerCard | `*CyCard` | — |
| SummaryCard | `*CyCard` | — |
| IdentityCard | `*CyCard` | — |
| CupsCard | `*CyCard` | — |
| SysInfoCard | `*CyCard` | — |

## 效果演示

![DeviceView default](B04-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
