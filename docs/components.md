# 组件 API 手册

所有组件默认遵循应用当前 Fyne 主题。推荐在创建应用后启用本库主题：

```go
a := app.New()
a.Settings().SetTheme(tritheme.New())
```

> 导入路径中的 `github.com/triwin/TriwinFyneWidget` 如与实际仓库地址不同，请以 `go.mod` 为准。

## theme（主题基础）

```go
import tritheme "github.com/triwin/TriwinFyneWidget/theme"
```

| 符号 | 说明 |
| --- | --- |
| `Tone` | 语义色调枚举：`ToneNeutral`、`TonePrimary`、`ToneSuccess`、`ToneWarning`、`ToneDanger`，实现 `String()` |
| `ColorSet` / `Palette` | 浅色（`Light`）与深色（`Dark`）两套语义色：`Primary`、`Success`、`Warning`、`Danger` |
| `DefaultPalette() Palette` | 返回内置调色板 |
| `New() fyne.Theme` | 基于 Fyne 默认主题 + 内置调色板的主题 |
| `NewWithPalette(p Palette) fyne.Theme` | 使用自定义调色板覆盖语义色，其余令牌沿用 Fyne 默认主题 |
| `ToneColor(tone Tone) color.Color` | 语义色调在当前主题下的前景色 |
| `ToneBackground(tone Tone) color.Color` | 语义色调的浅色背景（中性色用按钮背景，其余约 12% 不透明度叠加） |
| `WithAlpha(c color.Color, alpha uint8) color.Color` | 保留 RGB、替换 Alpha |

```go
palette := tritheme.DefaultPalette()
palette.Light.Primary = color.NRGBA{R: 0x0f, G: 0x76, B: 0x6e, A: 0xff}
a.Settings().SetTheme(tritheme.NewWithPalette(palette))
```

## widget/button（按钮类）

```go
import "github.com/triwin/TriwinFyneWidget/widget/button"
```

所有构造函数签名均为 `func(text string, tapped func(), opts ...Option) *widget.Button`：

| 构造函数 | 对应 `widget.Importance` | 使用场景 |
| --- | --- | --- |
| `Primary` | `HighImportance` | 主操作（保存、提交、确认） |
| `Secondary` | `MediumImportance` | 次操作（取消、返回） |
| `Subtle` | `LowImportance` | 弱化辅助操作 |
| `Success` | `SuccessImportance` | 完成、通过等正向操作 |
| `Warning` | `WarningImportance` | 需要留意的操作 |
| `Danger` | `DangerImportance` | 删除、清空等危险操作 |

选项：

| 选项 | 说明 |
| --- | --- |
| `WithIcon(icon fyne.Resource)` | 设置前置图标 |
| `WithAlignment(alignment widget.ButtonAlign)` | 设置内容对齐方式 |
| `WithDisabled(disabled bool)` | 设置初始禁用状态 |

```go
saveBtn := button.Primary("保存", onSave, button.WithIcon(theme.DocumentSaveIcon()))
deleteBtn := button.Danger("删除", onDelete, button.WithDisabled(true))
```

## widget/display（展示类）

### Card

```go
import "github.com/triwin/TriwinFyneWidget/widget/display"
```

| 符号 | 说明 |
| --- | --- |
| `NewCard(title, subtitle string, content fyne.CanvasObject) *Card` | 创建卡片，标题/副标题可为空，`content` 可为 `nil` |
| `NewCardWithAction(title, subtitle string, content, action fyne.CanvasObject) *Card` | 创建带右上角操作区的卡片 |
| `(*Card).SetTitle(string)` | 更新标题 |
| `(*Card).SetSubtitle(string)` | 更新副标题 |
| `(*Card).SetContent(fyne.CanvasObject)` | 更新主体内容 |
| `(*Card).SetAction(fyne.CanvasObject)` | 更新右上角操作区，传 `nil` 移除 |

`Card` 使用 `InputBackground` 背景、`Separator` 描边与 `CardRadius` 圆角，标题与副标题自动换行；相较原生 `widget.Card` 增加操作区与动态更新能力。

### Tag

| 符号 | 说明 |
| --- | --- |
| `NewTag(text string, tone theme.Tone) *Tag` | 创建胶囊标签 |
| `(*Tag).SetText(string)` | 更新文本 |
| `(*Tag).SetTone(theme.Tone)` | 更新语义色调 |

```go
card := display.NewCardWithAction(
    "项目概览", "最近更新于 5 分钟前",
    widget.NewLabel("卡片主体内容"),
    display.NewTag("进行中", tritheme.TonePrimary),
)
```

## widget/input（输入类）

### FormField

| 符号 | 说明 |
| --- | --- |
| `NewFormField(label string, field fyne.CanvasObject) *FormField` | 包装任意输入控件 |
| `(*FormField).SetLabel(string)` | 更新标签 |
| `(*FormField).SetHelper(string)` | 设置帮助文本（错误存在时被错误覆盖显示） |
| `(*FormField).SetError(string)` | 设置错误提示（`DangerImportance` 红色样式） |
| `(*FormField).ClearError()` | 清除错误并恢复帮助文本 |
| `(*FormField).SetField(fyne.CanvasObject)` | 替换输入控件 |

```go
field := input.NewFormField("邮箱", widget.NewEntry())
field.SetHelper("用于接收通知")
field.SetError("邮箱格式不正确")
```

### SearchEntry

| 符号 | 说明 |
| --- | --- |
| `NewSearchEntry(placeholder string) *SearchEntry` | 创建带搜索图标与清除按钮的输入框 |
| `(*SearchEntry).OnSearch func(query string)` | 回车提交或点击清除按钮时触发（清除时 `query == ""`） |
| `(*SearchEntry).OnChanged func(query string)` | 文本变化时触发（含 `SetText`） |
| `(*SearchEntry).Text() string` | 当前查询文本 |
| `(*SearchEntry).SetText(string)` | 设置文本（触发 `OnChanged`，不触发 `OnSearch`） |
| `(*SearchEntry).Entry() *widget.Entry` | 获取底层 `Entry`，用于焦点/禁用等扩展控制 |

## widget/feedback（反馈类）

### Banner

| 符号 | 说明 |
| --- | --- |
| `NewBanner(title, message string, tone theme.Tone) *Banner` | 创建内联提示横幅 |
| `(*Banner).SetTitle(string)` | 更新标题 |
| `(*Banner).SetMessage(string)` | 更新正文 |
| `(*Banner).SetTone(theme.Tone)` | 更新语义色调 |
| `(*Banner).SetOnDismiss(func())` | 设置关闭按钮回调；传 `nil` 移除关闭按钮 |

`Banner` 不自行管理显隐，关闭行为由调用方在 `OnDismiss` 中决定（例如 `banner.Hide()` 或从父容器移除）。

### EmptyState

| 符号 | 说明 |
| --- | --- |
| `NewEmptyState(icon fyne.Resource, title, description string) *EmptyState` | 创建空状态，`icon` 可为 `nil` |
| `(*EmptyState).SetIcon(fyne.Resource)` | 更新图标，传 `nil` 移除 |
| `(*EmptyState).SetTitle(string)` | 更新标题 |
| `(*EmptyState).SetDescription(string)` | 更新描述 |
| `(*EmptyState).SetAction(text string, onAction func())` | 设置操作按钮；`text == ""` 或 `onAction == nil` 时移除按钮 |

```go
empty := feedback.NewEmptyState(theme.FolderOpenIcon(), "还没有项目", "创建第一个项目后在这里显示")
empty.SetAction("新建项目", onCreate)
```

## widget/layout（布局类）

`FlowLayout` 将子对象从左到右排列，超出容器宽度时自动换行。

| 符号 | 说明 |
| --- | --- |
| `NewFlowLayout(horizontalGap, verticalGap float32) *FlowLayout` | 创建流式布局，负间距按 0 处理 |
| `(*FlowLayout).HorizontalGap` | 同行相邻子项水平间距 |
| `(*FlowLayout).VerticalGap` | 行间垂直间距 |
| `(*FlowLayout).Alignment` | 行内水平对齐：`FlowAlignLeading`（默认）、`FlowAlignCenter`、`FlowAlignTrailing` |

与 Fyne 内置 `layout.NewRowWrapLayout` 相比，支持自定义间距与逐行水平对齐。`MinSize` 在首次布局前按每项独占一行估算，`Layout` 执行后反映最近一次布局宽度下的实际换行结果。

```go
import (
    fynelayout "fyne.io/fyne/v2/layout"
    flowlayout "github.com/triwin/TriwinFyneWidget/widget/layout"
)

flow := flowlayout.NewFlowLayout(8, 8)
flow.Alignment = flowlayout.FlowAlignCenter
content := container.New(flow, button.Primary("保存", nil), button.Secondary("取消", nil))
```

## widget/navigation（导航类）

| 符号 | 说明 |
| --- | --- |
| `Crumb{Text string, OnTapped func()}` | 一级路径；`OnTapped` 非空表示可点击，当前页通常不设置 |
| `NewBreadcrumb(items ...Crumb) *Breadcrumb` | 创建面包屑导航 |
| `(*Breadcrumb).SetItems(items ...Crumb)` | 替换全部路径项（内部复制切片） |

```go
nav := navigation.NewBreadcrumb(
    navigation.Crumb{Text: "首页", OnTapped: func() { goHome() }},
    navigation.Crumb{Text: "工作台", OnTapped: func() { goWorkspace() }},
    navigation.Crumb{Text: "组件总览"},
)
```
