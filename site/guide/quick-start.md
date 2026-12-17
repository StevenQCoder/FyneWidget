# 快速开始 · 在业务项目中使用 TriwinFyneWidget

本文说明如何把 `TriwinFyneWidget` 组件库引入一个真实的 Fyne 业务项目并正确使用。组件库包名为 `ui`，模块路径 `github.com/triwin/TriwinFyneWidget`，导入路径 `github.com/triwin/TriwinFyneWidget/ui`。

## 1. 环境要求

| 项目 | 要求 |
|---|---|
| Go | ≥ 1.22 |
| Fyne | v2.8.4（`go.mod` 已声明；组件使用 `CardRadius` 等 v2.8 API） |
| 图形 | 桌面端构建依赖 CGO 与系统图形库（macOS / Windows / Linux）；单元测试使用 Fyne 测试驱动，无需图形窗口 |

## 2. 引入组件库

### 2.1 正式依赖（发布到可访问模块源后）

```bash
go get github.com/triwin/TriwinFyneWidget@latest
```

### 2.2 本地联调（业务模块与本仓库同机）

在**业务项目**的模块根目录执行：

```bash
go mod edit -require=github.com/triwin/TriwinFyneWidget@v0.0.0
go mod edit -replace=github.com/triwin/TriwinFyneWidget=../TriwinFyneWidget
go mod tidy
```

> 把 `../TriwinFyneWidget` 换成本仓库在磁盘上的实际相对路径。

## 3. 最小可运行示例

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"

	"github.com/triwin/TriwinFyneWidget/ui"
)

func main() {
	a := app.New()

	// 1) 初始化主题（可选：不设置则组件回退内置默认调色板）
	th := ui.NewCyTheme(ui.CyThemeOptions{})
	a.Settings().SetTheme(th)

	// 2) 设置语言（默认已是中文，可按需切英文）
	ui.SetLocale(ui.LocaleZhCN) // 或 ui.LocaleEnUS

	// 3) 组装组件
	btn := ui.NewCyButton(ui.CyButtonOptions{
		Text:     "保存",
		Kind:     "primary",
		Size:     "md",
		OnTapped: func() { /* 业务逻辑 */ },
	})

	w := a.NewWindow("示例")
	w.SetContent(container.NewCenter(btn))
	w.Resize(fyne.NewSize(800, 600))
	w.ShowAndRun()
}
```

## 4. 三步接入清单

1. **设置主题**：`a.Settings().SetTheme(ui.NewCyTheme(ui.CyThemeOptions{}))`。所有 Cy 组件的颜色、字号、圆角、间距统一从该主题的 §1.3 设计令牌取。
2. **设置语言**：`ui.SetLocale(ui.LocaleZhCN)`（默认即中文，可省略）；需要英文时 `ui.SetLocale(ui.LocaleEnUS)`。**必须在构造任何 Cy 组件之前调用**，详见 [多语言](i18n.md)。
3. **构造组件**：`ui.NewCy<Name>(ui.Cy<Name>Options{...})`（B 层为 `ui.NewB<NN><Name>(ui.B<NN><Name>Options{...})`）。所有枚举以字符串字面量传入，越界回退默认值并记调试日志，不 panic。

## 5. 组件分类速查

| 分层 | 编号 | 说明 |
|---|---|---|
| 01 基础 | C01–C02 | `CyTheme` 主题、`CyIcon` 矢量图标 |
| 02 布局 | C03–C06 | `CyKioskShell` 单屏外壳、`CyRatioGridLayout` 加权网格、`CyCard` 卡片、`CyDivider` 分割线 |
| 03 导航 | C07–C08 | `CyTopBar` 顶栏、`CyAutoStatusPill` 自动状态胶囊 |
| 04 数据展示 | C09–C18 | 状态标签、统计磁贴、进度条、描述网格/列表、空态、提示条、表格、头像、二维码 |
| 05 交互表单 | C19–C29 | 按钮、图标按钮、芯片组、分段标签、选项卡片/按钮组、输入框、下拉、开关、日期触发器、表单 |
| 06 反馈弹层 | C30–C35 | 弹层宿主、通用弹窗、确认弹窗、选项弹窗、日历选择器、Toast 宿主 |
| 07 业务复合 | B01–B08 | 登录、自检、任务页、设备页、设置页、日志页、详情弹窗、帮助弹窗 |

完整索引与每个组件的用法见 [组件文档](../components/README.md)。

## 6. 关键约定（务必遵守）

### 6.1 接口形态

- 构造函数统一 `ui.NewCy<Name>(ui.Cy<Name>Options) *Cy<Name>`；字段与方法命名采用 Element Plus 语义英文驼峰（`Kind`、`Size`、`Disabled`、`Value`、`OnTapped`、`OnChanged`）。
- 回调字段统一 `On*`，`nil` 安全忽略；事件在 `Tapped` 抬起时同步触发。
- 枚举以字符串字面量传入，只接受参数表「可选值」；越界回退默认值，**不 panic** 并记调试日志。

### 6.2 插槽（组合位）

Fyne 没有模板插槽，文档中的「插槽」指 `Options` 中类型为 `fyne.CanvasObject` 的字段（`Body` / `Footer` / `HeaderTools` / `Content` 等），把任意子组件传入即可组合。

### 6.3 组件层不接后端

组件不发起网络/文件/打印 I/O，不读写全局业务状态；数据经构造参数或 `Set*` 注入，事件只通过回调抛出。B 层只按规格 §6 蓝图把 C 组件装配成页面，业务数据由**调用方**（控制器/页面）注入。

### 6.4 线程模型

UI 结构与属性变更只在主线程。后台 goroutine / 异步回调需经 `fyne.Do`（Fyne v2.6+）回投主线程，再调用组件的 `Set*`。

### 6.5 刷新

禁止整页重建；数据变化调用组件对应的 `Set*` 方法（增量刷新）。无 `Set*` 的组件（C14/C18/C20/C21/C23/C24/C32/C33）由调用方重建实例或 `Refresh()`。

## 7. 常见接入示例

### 7.1 登录页（B01）

```go
login := ui.NewB01LoginView(ui.B01LoginOptions{
	HideDemoEntry: false, // 正式环境置 true 隐藏「DEMO 演示」入口
	OnLogin:       func() { /* 扫码成功后进入控制台 */ },
	OnDemo:        func() { /* 演示环境直接进入 */ },
})
```

### 7.2 表单校验（C29 + C25）

```go
urlIn := ui.NewCyInput(ui.CyInputOptions{Key: "taskUrl", Label: "任务地址", Required: true})
credIn := ui.NewCyInput(ui.CyInputOptions{Key: "credential", Label: "凭据", Required: true})

form := ui.NewCyForm(ui.CyFormOptions{
	Fields:    []ui.CyField{urlIn, credIn},
	ColumnGap: 16,
	OnSubmit: func(values map[string]string) {
		// 全部字段校验通过后触发
	},
})
form.Validate() // 全量校验：逐字段 SetError，全部通过才 OnSubmit
```

### 7.3 状态标签（C09）

```go
tag := ui.NewCyStatusTag("online")          // 内置「在线」文案 + 语义色
tag2 := ui.NewCyStatusTag("")               // 自定义模式
tag2.SetLabel("自定义")
tag2.SetTone("warn")
```

### 7.4 弹层宿主 + 确认弹窗（C30 + C32）

```go
host := ui.NewCyOverlayHost(ui.CyOverlayHostOptions{})
dlg := ui.NewCyConfirmDialog(ui.CyConfirmDialogOptions{
	Title:       "确认重新打印？",
	Description: "该任务将移回打印队列。",
	ConfirmText: "确认",
	CancelText:  "取消",
	OnConfirm:   func() { /* ... */ },
	OnCancel:    func() { /* ... */ },
})
host.Show(dlg)
```

## 8. 预览与校验

- 运行组件预览程序（含全部 43 个组件的可视化示例）：

  ```bash
  make preview        # 等价 go run ./examples/preview
  ```

- 运行完整校验（格式 + 静态检查 + 测试）：

  ```bash
  make check          # gofmt 检查 + go vet + go test ./...
  go test -race ./ui/...   # 竞态检测
  ```

## 9. 进一步阅读

- [多语言支持](i18n.md) — `SetLocale` / `CurrentLocale` / 新增语言的扩展方式
- [主题与令牌](theme.md) — `CyTheme` / `CyPalette` / 设计令牌覆盖
- [组件文档](../components/README.md) — 43 个组件的完整 API 与示例
