# 规范正文（消费侧）

本文件汇总「怎么在项目里用 TriwinFyneWidget 写页面」的正确做法；语义以组件库源码与组件文档站为准。

## 1. 接入

```go
import "github.com/triwin/TriwinFyneWidget/ui"

a := app.New()
a.Settings().SetTheme(ui.NewCyTheme(ui.CyThemeOptions{})) // 主题
ui.SetLocale(ui.LocaleZhCN)                              // 语言（默认中文，可省略）
```

本地联调用 `replace`：

```bash
go mod edit -require=github.com/triwin/TriwinFyneWidget@v0.0.0
go mod edit -replace=github.com/triwin/TriwinFyneWidget=../TriwinFyneWidget
go mod tidy
```

## 2. 组件分类速查（43 项）

| 分层 | 编号 | 组件 |
|---|---|---|
| 01 基础 | C01–C02 | CyTheme、CyIcon |
| 02 布局 | C03–C06 | CyKioskShell、CyRatioGridLayout、CyCard、CyDivider |
| 03 导航 | C07–C08 | CyTopBar、CyAutoStatusPill |
| 04 数据展示 | C09–C18 | CyStatusTag、CyStatTile、CyProgressBar、CyDescriptionGrid、CyDescriptionList、CyEmpty、CyAlert、CyDataTable、CyAvatar、CyQrCode |
| 05 交互表单 | C19–C29 | CyButton、CyIconButton、CyChipGroup、CySegmentedTabs、CyOptionCardGroup、CyOptionButtonGroup、CyInput、CySelect、CySwitch、CyDateTrigger、CyForm |
| 06 反馈弹层 | C30–C35 | CyOverlayHost、CyDialog、CyConfirmDialog、CyChoiceDialog、CyCalendarPicker、CyToastHost |
| 07 业务复合 | B01–B08 | LoginView、SelfCheckDialog、TasksView、DeviceView、SettingsView、LogsView、DetailDialog、HelpDialog |

写任何组件前先查 `../api/<编号>-<Name>.md` 卡片。

## 3. 多语言

- 默认 `zh-CN`；`ui.SetLocale(ui.LocaleEnUS)` 切换，**须在构造任何组件之前调用**。
- 组件内置文案（状态默认、日历星期/月份、校验提示、业务默认文案等）随语言切换。
- 业务自定义文案（`Options` 传入的 `Title`/`Label`/`Text`/`Placeholder`）不翻译，由调用方决定。

## 4. 主题与令牌

- 颜色一律 `ui.TokenColor(ui.<Token>)`，禁止硬编码色值。
- 令牌见源码 `ui/cy_tokens.go`（`Bg`、`Surface`、`Text`、`Primary`、`StatusDone` 等）。
- 覆盖主题：`ui.NewCyTheme(ui.CyThemeOptions{Palette: p})`。

## 5. 线程与刷新

- UI 变更只在主线程；后台回调经 `fyne.Do(...)` 回投。
- 数据变化调用组件 `Set*` 增量刷新；禁止整页重建。
- 无 `Set*` 的组件（C14/C18/C20/C21/C23/C24/C32/C33）由调用方重建或 `Refresh()`。
