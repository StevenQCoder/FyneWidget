# C16 CyDataTable — API 卡片

> 生成自 `ui/cy_data_table.go` 的 `CyDataTableOptions`。构造：`ui.NewCyDataTable(ui.CyDataTableOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| Columns | `[]TableColumn` |  |
| Rows | `[]TableRow` |  |
| OnRowTapped | `func(id string)` |  |
| Dense | `bool` |  |
| HeaderHeight | `float32` |  |
| RowMinHeight | `float32` |  |
| ShowHeader | `bool` |  |
| HighlightTopRow | `bool` |  |
| EmptyView | `fyne.CanvasObject` |  |
| A11yLabel | `string` |  |
