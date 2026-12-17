# C29 CyForm — API 卡片

> 生成自 `ui/cy_form.go` 的 `CyFormOptions`。构造：`ui.NewCyForm(ui.CyFormOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| Fields | `[]FormField` |  |
| Columns | `int` |  |
| ColumnGap | `float32` |  |
| RowGap | `float32` |  |
| Actions | `[]fyne.CanvasObject` |  |
| ActionsAlign | `string` | "start" | "end" | "between" |
| Padding | `[4]float32` |  |
| ShowErrorSummary | `bool` |  |
| OnSubmit | `func()` |  |
