# B02 SelfCheckDialog — API 卡片

> 生成自 `ui/b02_self_check_dialog.go` 的 `B02SelfCheckOptions`。构造：`ui.NewSelfCheckDialog(ui.B02SelfCheckOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| Force | `bool` | true=首次强制态 |
| Items | `[]CheckItem` | 固定 5 项 |
| Summary | `string` | 汇总 C15 文案（空则不显示） |
| SummaryTone | `string` | "success" | "warn" | "error"（空默认 success） |
| ReceiverConfig | `fyne.CanvasObject` | 右栏运行配置块 |
| OnRecheck | `func()` |  |
| OnComplete | `func()` |  |
| OnClose | `func()` |  |
