# C25 CyInput — API 卡片

> 生成自 `ui/cy_input.go` 的 `CyInputOptions`。构造：`ui.NewCyInput(ui.CyInputOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| Key | `string` |  |
| Label | `string` |  |
| Required | `bool` |  |
| Value | `string` |  |
| Placeholder | `string` |  |
| Kind | `string` | "text" | "password" | "number" |
| PrefixIcon | `string` |  |
| Help | `string` |  |
| Error | `string` |  |
| Disabled | `bool` |  |
| MinHeight | `float32` |  |
| Radius | `float32` |  |
| ValidateFn | `func(value string) error` |  |
| OnChanged | `func(value string)` |  |
| OnSubmitted | `func(value string)` |  |
