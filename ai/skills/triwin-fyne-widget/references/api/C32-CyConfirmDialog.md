# C32 CyConfirmDialog — API 卡片

> 生成自 `ui/cy_confirm_dialog.go` 的 `CyConfirmDialogOptions`。构造：`ui.NewCyConfirmDialog(ui.CyConfirmDialogOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| Icon | `string` |  |
| IconTone | `string` | danger / primary / success（只接受三值，不设 "err" 别名） |
| Title | `string` |  |
| Intro | `string` |  |
| IntroTone | `string` | default / danger / success |
| Message | `string` |  |
| Rows | `[]KVRow` |  |
| Tip | `string` | 单 Tip；多条提示由控制器合并 |
| TipTone | `string` | info / warn |
| ConfirmText | `string` |  |
| ConfirmKind | `string` | primary / danger |
| ShowConfirm | `bool` |  |
| CancelText | `string` |  |
| Width | `float32` |  |
| Padding | `float32` |  |
| MaxDescHeight | `float32` |  |
| MaskClosable | `bool` |  |
| OnConfirm | `func()` |  |
| OnCancel | `func()` |  |
