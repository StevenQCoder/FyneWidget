package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	tritheme "github.com/triwin/TriwinFyneWidget/theme"
	"github.com/triwin/TriwinFyneWidget/widget/button"
	"github.com/triwin/TriwinFyneWidget/widget/display"
	"github.com/triwin/TriwinFyneWidget/widget/feedback"
	"github.com/triwin/TriwinFyneWidget/widget/input"
	flowlayout "github.com/triwin/TriwinFyneWidget/widget/layout"
	"github.com/triwin/TriwinFyneWidget/widget/navigation"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(tritheme.New())

	w := a.NewWindow("TriwinFyneWidget Showcase")
	w.SetContent(buildShowcase())
	w.Resize(fyne.NewSize(960, 780))
	w.ShowAndRun()
}

func buildShowcase() fyne.CanvasObject {
	status := widget.NewLabel("就绪：点击任意示例控件查看反馈")
	status.Importance = widget.LowImportance
	setStatus := func(message string) {
		status.SetText(message)
	}

	header := widget.NewLabelWithStyle("TriwinFyneWidget", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	header.SizeName = fynetheme.SizeNameHeadingText
	intro := widget.NewLabel("基于 Fyne v2 的可复用桌面端 UI 组件库示例")

	// 按钮：语义化构造器 + 原生 Button 选项。
	buttons := container.New(
		flowlayout.NewFlowLayout(8, 8),
		button.Primary("保存", func() { setStatus("按钮：保存") }, button.WithIcon(fynetheme.DocumentSaveIcon())),
		button.Secondary("取消", func() { setStatus("按钮：取消") }),
		button.Subtle("查看详情", func() { setStatus("按钮：查看详情") }),
		button.Success("通过", func() { setStatus("按钮：通过") }),
		button.Warning("稍后处理", func() { setStatus("按钮：稍后处理") }),
		button.Danger("删除", func() { setStatus("按钮：删除") }, button.WithIcon(fynetheme.DeleteIcon())),
	)
	buttonsCard := display.NewCard("按钮 Button", "统一语义与图标配置，返回原生 *widget.Button", buttons)

	// 展示：卡片 + 标签。
	tags := container.New(
		flowlayout.NewFlowLayout(8, 4),
		display.NewTag("草稿", tritheme.ToneNeutral),
		display.NewTag("进行中", tritheme.TonePrimary),
		display.NewTag("已通过", tritheme.ToneSuccess),
		display.NewTag("待确认", tritheme.ToneWarning),
		display.NewTag("已驳回", tritheme.ToneDanger),
	)
	displayCard := display.NewCardWithAction(
		"卡片 Card 与标签 Tag",
		"右上角可放置操作按钮或状态标签，主体支持任意 Fyne 对象",
		container.NewVBox(
			widget.NewLabel("标签通过全局语义色 Tone 渲染，随应用主题自动适配浅色/深色模式。"),
			tags,
		),
		display.NewTag("进行中", tritheme.TonePrimary),
	)

	// 输入：搜索框 + 表单字段。
	search := input.NewSearchEntry("搜索组件或文档")
	search.OnChanged = func(query string) {
		if query == "" {
			setStatus("搜索框：已清空")
			return
		}
		setStatus(fmt.Sprintf("搜索框输入：%s", query))
	}
	search.OnSearch = func(query string) {
		setStatus(fmt.Sprintf("执行搜索：%q", query))
	}

	email := widget.NewEntry()
	email.SetPlaceHolder("name@example.com")
	emailField := input.NewFormField("邮箱", email)
	emailField.SetHelper("用于接收通知，不会公开展示")

	workspace := input.NewFormField("工作空间名称", widget.NewEntry())
	workspace.SetError("名称不能为空")

	inputCard := display.NewCard(
		"输入 Input",
		"SearchEntry 提供搜索与清除交互；FormField 统一标签、帮助文本与错误提示",
		container.NewVBox(
			search,
			emailField,
			workspace,
		),
	)

	// 反馈：横幅与空状态。
	warningBanner := feedback.NewBanner("磁盘空间不足", "剩余空间低于 10%，请及时清理。", tritheme.ToneWarning)
	warningBanner.SetOnDismiss(func() {
		warningBanner.Hide()
		setStatus("横幅：已关闭磁盘空间提示")
	})

	emptyState := feedback.NewEmptyState(
		fynetheme.FolderOpenIcon(),
		"还没有项目",
		"创建第一个项目后，这里会显示最近的记录。",
	)
	emptyState.SetAction("新建项目", func() { setStatus("空状态：新建项目") })

	feedbackCard := display.NewCard(
		"反馈 Feedback",
		"Banner 用于内联提示，EmptyState 用于空数据引导",
		container.NewVBox(
			feedback.NewBanner("版本更新", "新增流式布局与深色主题适配。", tritheme.TonePrimary),
			feedback.NewBanner("保存成功", "配置已保存并生效。", tritheme.ToneSuccess),
			warningBanner,
			feedback.NewBanner("删除失败", "文件正在被另一个进程使用。", tritheme.ToneDanger),
			container.NewVBox(emptyState),
		),
	)

	// 导航：面包屑。
	breadcrumb := navigation.NewBreadcrumb(
		navigation.Crumb{Text: "首页", OnTapped: func() { setStatus("导航：首页") }},
		navigation.Crumb{Text: "工作台", OnTapped: func() { setStatus("导航：工作台") }},
		navigation.Crumb{Text: "组件总览"},
	)
	navCard := display.NewCard(
		"导航 Navigation",
		"Breadcrumb 支持为历史路径绑定点击回调",
		breadcrumb,
	)

	content := container.NewVBox(
		header,
		intro,
		buttonsCard,
		displayCard,
		inputCard,
		feedbackCard,
		navCard,
		status,
	)
	return container.NewVScroll(container.NewPadded(content))
}
