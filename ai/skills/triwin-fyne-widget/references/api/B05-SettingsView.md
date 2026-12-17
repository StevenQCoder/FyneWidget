# B05 SettingsView — API 卡片

> 生成自 `ui/b05_settings_view.go` 的 `B05SettingsOptions`。构造：`ui.NewSettingsView(ui.B05SettingsOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| DefaultPrinterCard | `*CyCard` | 左列 1：默认打印机设备 |
| RuntimeCard | `*CyCard` | 左列 2：运行与接收配置 |
| PaperCard | `*CyCard` | 中列：打印机与纸张配置 |
| UserCard | `*CyCard` | 右列 1：当前登录用户（按内容高） |
| FormCard | `*CyCard` | 右列 2：打印任务数据获取接口（占余量） |
| Compact | `bool` | ≤1400 列宽比与间距 |
