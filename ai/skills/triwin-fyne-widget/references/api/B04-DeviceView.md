# B04 DeviceView — API 卡片

> 生成自 `ui/b04_device_view.go` 的 `B04DeviceOptions`。构造：`ui.NewDeviceView(ui.B04DeviceOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| BannerCard | `*CyCard` | Row0 跨两列：当前识别设备横幅卡（隐藏卡头） |
| SummaryCard | `*CyCard` | Row1 左列第 1 卡：设备状态摘要 |
| IdentityCard | `*CyCard` | Row1 左列第 2 卡：设备身份信息 |
| CupsCard | `*CyCard` | Row1 左列第 3 卡：CUPS 打印队列 |
| SysInfoCard | `*CyCard` | Row1 右列：当前系统信息（7 分区） |
