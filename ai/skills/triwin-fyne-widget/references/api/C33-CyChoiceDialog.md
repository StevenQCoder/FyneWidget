# C33 CyChoiceDialog — API 卡片

> 生成自 `ui/cy_choice_dialog.go` 的 `CyChoiceOptions`。构造：`ui.NewCyChoiceDialog(ui.CyChoiceOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| Title | `string` |  |
| Description | `string` |  |
| Icon | `string` |  |
| Options | `[]ChoiceOption` |  |
| Value | `string` |  |
| Width | `float32` |  |
| Padding | `float32` |  |
| OnPick | `func(value string)` |  |
| OnClose | `func()` |  |
