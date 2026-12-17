# C31 CyDialog — API 卡片

> 生成自 `ui/cy_dialog.go` 的 `CyDialogOptions`。构造：`ui.NewCyDialog(ui.CyDialogOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| Title | `string` |  |
| Subtitle | `string` |  |
| Width | `float32` |  |
| Height | `float32` |  |
| MaxHeightRatio | `float32` |  |
| HeaderGradient | `bool` |  |
| ShowHeader | `bool` |  |
| ShowClose | `bool` |  |
| CloseEnabled | `bool` |  |
| MaskClosable | `bool` |  |
| Body | `fyne.CanvasObject` |  |
| BodyScroll | `bool` |  |
| BodyPadding | `[4]float32` | 上/右/下/左 |
| Footer | `fyne.CanvasObject` |  |
| FooterAlign | `string` | "end" | "between" |
| OnClose | `func()` |  |
