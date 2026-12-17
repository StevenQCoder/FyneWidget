# B01 LoginView — API 卡片

> 生成自 `ui/b01_login_view.go` 的 `B01LoginOptions`。构造：`ui.NewLoginView(ui.B01LoginOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| OnDemoLogin | `func()` | 「直接进入」点击 → 控制器 doLogin("demo") |
| OnQrTapped | `func()` | 二维码点击 → 控制器弹 info Toast |
| Logo | `fyne.Resource` | logo.svg；nil/不可用时回退 C02 "printer" 30×30 primary |
| Compact | `bool` | 断点紧凑态（面板 430 且 ≤94vw 自适应；文案不缩减） |
| HideDemoEntry | `bool` | 默认 false 显示演示入口；正式环境传 true 隐藏（不改变结构） |
