# C03 CyKioskShell — API 卡片

> 生成自 `ui/cy_kiosk_shell.go` 的 `CyKioskShellOptions`。构造：`ui.NewCyKioskShell(ui.CyKioskShellOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| TopBar | `*CyTopBar` | C07（必需） |
| AlertBar | `fyne.CanvasObject` | C15，可空 |
| AlertVisible | `bool` | 控制告警条占位（默认 false） |
| Content | `fyne.CanvasObject` | B03|B04|B05|B06 |
| OverlayHost | `*CyOverlayHost` | C30 |
| LoginLayer | `fyne.CanvasObject` | B01，可空 |
| ShowLogin | `bool` |  |
| PageScroll | `bool` |  |
| Padding | `CyInsets` | Wide 12/14/14/14；Compact 9/10/10/10（由调用方传入） |
