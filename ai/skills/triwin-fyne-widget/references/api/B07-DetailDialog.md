# B07 DetailDialog — API 卡片

> 生成自 `ui/b07_detail_dialog.go` 的 `B07DetailOptions`。构造：`ui.NewDetailDialog(ui.B07DetailOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| Src | `string` | "shipments" | "queue" | "history"；空或未知回退 "shipments" |
| Title | `string` | 空则按 Src 取默认标题 |
| Subtitle | `string` |  |
| Body | `fyne.CanvasObject` | 4 分区内容（由控制器用 C12 + C16 装配） |
| Footer | `fyne.CanvasObject` | 动作组 +「关闭」ghost（由控制器按来源装配） |
| OnClose | `func()` |  |
