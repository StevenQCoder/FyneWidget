package main

import (
	"fmt"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/triwin/TriwinFyneWidget/ui"
)

var previewIconNames = []string{
	"printer", "tasks", "device", "settings",
	"alert", "check", "info", "x",
	"refresh", "block", "top", "reprint",
	"link", "clock", "box", "activity",
	"shield", "save", "pause", "play",
	"search", "barcode", "calendar", "log",
	"qr", "logout", "user", "dept",
	"help", "caret", "left", "right",
}

func previewTitle(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func previewNote(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	l.Importance = widget.LowImportance
	return l
}

func previewSurface(content fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(
		canvas.NewRectangle(ui.TokenColor(ui.Surface)),
		container.NewPadded(content),
	)
}

func previewHex(c color.Color) string {
	if c == nil {
		return "nil"
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	return fmt.Sprintf("#%02x%02x%02x", n.R, n.G, n.B)
}

// ---------------- C01 CyTheme ----------------

type previewTokenSwatch struct {
	name  string
	token ui.Token
}

var previewThemeTokens = []previewTokenSwatch{
	{"Bg", ui.Bg},
	{"Surface", ui.Surface},
	{"Surface2", ui.Surface2},
	{"Border", ui.Border},
	{"BorderStrong", ui.BorderStrong},
	{"Text", ui.Text},
	{"Text2", ui.Text2},
	{"Text3", ui.Text3},
	{"Primary", ui.Primary},
	{"PrimaryDark", ui.PrimaryDark},
	{"PrimarySoft", ui.PrimarySoft},
	{"PrimaryBorder", ui.PrimaryBorder},
	{"PrimaryBorderSoft", ui.PrimaryBorderSoft},
	{"Bar", ui.Bar},
	{"Bar2", ui.Bar2},
	{"BarLine", ui.BarLine},
	{"BarText", ui.BarText},
	{"BarClock", ui.BarClock},
	{"BarMeta", ui.BarMeta},
	{"StatusRunning", ui.StatusRunning},
	{"StatusRunningBg", ui.StatusRunningBg},
	{"StatusQueued", ui.StatusQueued},
	{"StatusQueuedBg", ui.StatusQueuedBg},
	{"StatusPriority", ui.StatusPriority},
	{"StatusPriorityBg", ui.StatusPriorityBg},
	{"StatusDone", ui.StatusDone},
	{"StatusDoneBg", ui.StatusDoneBg},
	{"StatusBlocked", ui.StatusBlocked},
	{"StatusBlockedBg", ui.StatusBlockedBg},
	{"AlertWarnBg", ui.AlertWarnBg},
	{"AlertWarnBorder", ui.AlertWarnBorder},
	{"AlertWarnText", ui.AlertWarnText},
	{"AlertErrorBg", ui.AlertErrorBg},
	{"AlertErrorBorder", ui.AlertErrorBorder},
	{"AlertErrorText", ui.AlertErrorText},
	{"AlertOkBg", ui.AlertOkBg},
	{"AlertOkBorder", ui.AlertOkBorder},
	{"AlertOkText", ui.AlertOkText},
	{"AlertInfoBg", ui.AlertInfoBg},
	{"AlertInfoBorder", ui.AlertInfoBorder},
	{"AlertInfoText", ui.AlertInfoText},
	{"Mask", ui.Mask},
	{"ScrollBar", ui.ScrollBar},
	{"Disabled", ui.Disabled},
	{"Hover", ui.Hover},
	{"Selection", ui.Selection},
	{"ProgressFrom", ui.ProgressFrom},
	{"ProgressTo", ui.ProgressTo},
	{"BarActiveFrom", ui.BarActiveFrom},
	{"BarActiveTo", ui.BarActiveTo},
}

func buildC01Preview(pc *previewContext) fyne.CanvasObject {
	stateLabel := widget.NewLabel("")
	stateLabel.Wrapping = fyne.TextWrapWord

	syncing := false
	updateState := func() {
		stateLabel.SetText(fmt.Sprintf(
			"当前断点：%s · Compact=%v · 正文字号：%.1fpx · 卡片圆角：%.0fpx",
			pc.theme.Breakpoint(),
			pc.theme.Compact(),
			pc.theme.Size(theme.SizeNameText),
			pc.theme.Size(theme.SizeNameCardRadius),
		))
	}

	var compactCheck *widget.Check
	breakpointSelect := widget.NewSelect(
		[]string{string(ui.BPCompact), string(ui.BPMedium), string(ui.BPWide)},
		func(s string) {
			if syncing {
				return
			}
			pc.theme.SetBreakpoint(ui.Breakpoint(s))
			syncing = true
			compactCheck.SetChecked(pc.theme.Compact())
			syncing = false
			updateState()
		},
	)
	compactCheck = widget.NewCheck("Compact（紧凑档）", func(checked bool) {
		if syncing {
			return
		}
		pc.theme.SetCompact(checked)
		syncing = true
		breakpointSelect.SetSelected(string(pc.theme.Breakpoint()))
		syncing = false
		updateState()
	})
	syncing = true
	breakpointSelect.SetSelected(string(pc.theme.Breakpoint()))
	compactCheck.SetChecked(pc.theme.Compact())
	syncing = false
	updateState()

	sampleRegular := canvas.NewText("创盈云枢 · 云印控制台 Aa 123", ui.TokenColor(ui.Text))
	sampleRegular.TextSize = 14
	sampleBold := canvas.NewText("创盈云枢 · 云印控制台（粗体）", ui.TokenColor(ui.Text))
	sampleBold.TextSize = 15
	sampleBold.TextStyle = fyne.TextStyle{Bold: true}
	sampleMono := canvas.NewText("RB-2026-001234 2026-12-17HH:mm:ss", ui.TokenColor(ui.Text2))
	sampleMono.TextSize = 13
	sampleMono.TextStyle = fyne.TextStyle{Monospace: true}
	fontSamples := container.NewVBox(
		sampleRegular,
		sampleBold,
		sampleMono,
		previewNote("字体由 CyTheme 内嵌的 Noto Sans SC Regular/Bold 与等宽字体资源提供；字号随断点与 BaseScale 缩放。"),
	)

	swatchCells := make([]fyne.CanvasObject, 0, len(previewThemeTokens))
	for _, entry := range previewThemeTokens {
		c := pc.theme.TokenColor(entry.token)
		swatch := canvas.NewRectangle(c)
		swatch.SetMinSize(fyne.NewSize(148, 28))
		swatchCells = append(swatchCells, container.NewVBox(
			swatch,
			widget.NewLabelWithStyle(entry.name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			previewNote(previewHex(c)),
		))
	}
	swatchGrid := container.NewGridWrap(fyne.NewSize(168, 84), swatchCells...)

	content := container.NewVBox(
		previewTitle("断点与紧凑档"),
		container.NewHBox(
			widget.NewLabel("Breakpoint"),
			breakpointSelect,
			compactCheck,
		),
		stateLabel,
		previewNote("C01 提供 Breakpoint / Compact 运行态切换；其他 Cy 组件读取同一主题实例。"),
		widget.NewSeparator(),
		previewTitle("字体与字号样例"),
		fontSamples,
		widget.NewSeparator(),
		previewTitle("颜色令牌（§1.3）"),
		swatchGrid,
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C02 CyIcon ----------------

func buildC02Preview(pc *previewContext) fyne.CanvasObject {
	colorOptions := []struct {
		label string
		color color.Color
	}{
		{"primary（主色）", ui.TokenColor(ui.Primary)},
		{"text（主文字）", ui.TokenColor(ui.Text)},
		{"text2（次文字）", ui.TokenColor(ui.Text2)},
		{"text3（辅助文字）", ui.TokenColor(ui.Text3)},
		{"statusDone（成功）", ui.TokenColor(ui.StatusDone)},
		{"statusPriority（警告）", ui.TokenColor(ui.StatusPriority)},
		{"statusBlocked（错误）", ui.TokenColor(ui.StatusBlocked)},
	}
	colorLabels := make([]string, len(colorOptions))
	for i, c := range colorOptions {
		colorLabels[i] = c.label
	}

	currentName := "printer"
	currentSize := float32(18)
	currentStroke := float32(1.8)
	currentColorLabel := colorOptions[0].label

	bigIcon := ui.NewCyIcon(currentName, currentSize, colorOptions[0].color)
	bigIcon.SetSize(32)
	infoLabel := widget.NewLabel("")
	infoLabel.Importance = widget.LowImportance
	updateInfo := func() {
		infoLabel.SetText(fmt.Sprintf("当前：%s · 预览尺寸 32px（构造值 %v）· 线宽 %.1f · 颜色 %s",
			currentName, currentSize, currentStroke, currentColorLabel))
	}
	updateInfo()

	iconSelect := widget.NewSelect(previewIconNames, func(s string) {
		currentName = s
		bigIcon.SetName(s)
		updateInfo()
	})
	iconSelect.SetSelected(currentName)

	colorSelect := widget.NewSelect(colorLabels, func(s string) {
		currentColorLabel = s
		for _, c := range colorOptions {
			if c.label == s {
				bigIcon.SetColor(c.color)
				break
			}
		}
		updateInfo()
	})
	colorSelect.SetSelected(currentColorLabel)

	sizeLabel := widget.NewLabel("")
	strokeLabel := widget.NewLabel("")
	sizeSlider := widget.NewSlider(11, 32)
	sizeSlider.Step = 1
	sizeSlider.SetValue(float64(currentSize))
	sizeSlider.OnChanged = func(v float64) {
		currentSize = float32(v)
		bigIcon.SetSize(currentSize)
		sizeLabel.SetText(fmt.Sprintf("%.0fpx", v))
		updateInfo()
	}
	strokeSlider := widget.NewSlider(1.5, 2.2)
	strokeSlider.Step = 0.1
	strokeSlider.SetValue(float64(currentStroke))
	strokeSlider.OnChanged = func(v float64) {
		currentStroke = float32(v)
		bigIcon.SetStroke(currentStroke)
		strokeLabel.SetText(fmt.Sprintf("%.1f", v))
		updateInfo()
	}
	sizeLabel.SetText("18px")
	strokeLabel.SetText("1.8")

	bigBox := container.NewStack(
		canvas.NewRectangle(ui.TokenColor(ui.Surface2)),
		container.NewPadded(container.NewVBox(
			container.NewCenter(bigIcon),
			widget.NewLabelWithStyle(currentName, fyne.TextAlignCenter, fyne.TextStyle{Monospace: true}),
			infoLabel,
		)),
	)

	iconCells := make([]fyne.CanvasObject, 0, len(previewIconNames))
	for _, name := range previewIconNames {
		iconCells = append(iconCells, container.NewVBox(
			container.NewCenter(ui.NewCyIcon(name, 22, ui.TokenColor(ui.Text2))),
			widget.NewLabelWithStyle(name, fyne.TextAlignCenter, fyne.TextStyle{Monospace: true}),
		))
	}
	iconGrid := container.NewGridWithColumns(8, iconCells...)

	controls := previewSurface(container.NewVBox(
		container.NewHBox(
			widget.NewLabel("图标"), iconSelect,
			widget.NewLabel("颜色"), colorSelect,
		),
		container.NewHBox(
			widget.NewLabel("尺寸"), sizeSlider, sizeLabel,
			widget.NewLabel("线宽"), strokeSlider, strokeLabel,
		),
	))

	body := container.NewVScroll(container.NewPadded(container.NewVBox(
		bigBox,
		widget.NewSeparator(),
		previewTitle("32 个内置图标"),
		previewNote("列表中的图标固定为 22px、text2 色；上方预览区可通过 SetName / SetSize / SetStroke / SetColor 实时更新。"),
		iconGrid,
	)))

	return container.NewBorder(controls, nil, nil, nil, body)
}

// ---------------- C03 CyKioskShell ----------------

func buildC03Preview(pc *previewContext) fyne.CanvasObject {
	topBar := ui.NewCyTopBar(ui.CyTopBarOptions{})
	alertBar := container.NewStack(
		canvas.NewRectangle(ui.TokenColor(ui.AlertWarnBg)),
		container.NewPadded(widget.NewLabel("任务地址未配置 · 已暂停同步（AlertBar 占位示例）")),
	)

	makePage := func(title, text string) fyne.CanvasObject {
		return ui.NewCyCard(ui.CyCardOptions{
			Title:      title,
			Subtitle:   "Content 组合位：外壳只负责层次与尺寸，页面由控制器注入",
			Icon:       "tasks",
			Scrollable: true,
			Body:       previewNote(text),
		})
	}
	pageA := makePage("页面 A · 当前正在执行", "点击上方「切换内容」演示 SetContent 替换主区页面。")
	pageB := makePage("页面 B · 设备状态", "设备页是唯一允许 PageScroll=true 的页面；其余页面保持整页不滚动。")

	loginPanel := ui.NewCyCard(ui.CyCardOptions{
		Title:         "登录层占位（B01）",
		Subtitle:      "ShowLogin=true 时全屏显示并阻断下方输入",
		Icon:          "shield",
		Scrollable:    false,
		Body:          previewNote("登录层内容由 B01 LoginView 注入；此处用于演示外壳的层级关系与触摸阻断。"),
		BodyMinHeight: 72,
	})
	loginLayer := container.NewStack(
		canvas.NewRectangle(ui.TokenColor(ui.Mask)),
		container.NewCenter(container.NewGridWrap(fyne.NewSize(440, 200), loginPanel)),
	)

	shell := ui.NewCyKioskShell(ui.CyKioskShellOptions{
		TopBar:       topBar,
		AlertBar:     alertBar,
		AlertVisible: true,
		Content:      pageA,
		OverlayHost:  ui.NewCyOverlayHost(ui.CyOverlayHostOptions{}),
		LoginLayer:   loginLayer,
		ShowLogin:    false,
		PageScroll:   false,
		Padding:      ui.CyInsets{Top: 12, Right: 14, Bottom: 14, Left: 14},
	})

	showingA := true
	alertCheck := widget.NewCheck("AlertVisible", func(v bool) { shell.SetAlertVisible(v) })
	alertCheck.SetChecked(true)
	scrollCheck := widget.NewCheck("PageScroll", func(v bool) { shell.SetPageScroll(v) })
	loginCheck := widget.NewCheck("ShowLogin", func(v bool) { shell.SetShowLogin(v) })
	pageButton := widget.NewButton("切换内容", func() {
		showingA = !showingA
		if showingA {
			shell.SetContent(pageA)
		} else {
			shell.SetContent(pageB)
		}
	})

	controls := previewSurface(container.NewVBox(
		container.NewHBox(alertCheck, scrollCheck, loginCheck, pageButton),
		previewNote("顶栏使用 C07 最小依赖壳（尚未实现），仅占位 76px 高；告警条为自定义占位对象。"),
	))

	return container.NewBorder(controls, nil, nil, nil, shell)
}

// ---------------- C04 CyRatioGridLayout ----------------

func buildC04Preview(pc *previewContext) fyne.CanvasObject {
	bpLabel := previewNote("断点回调：拖动窗口宽度跨 1400 / 1500 阈值时触发（防抖 100ms）")

	gridCard := func(title, text string, emphasized bool) fyne.CanvasObject {
		return ui.NewCyCard(ui.CyCardOptions{
			Title:         title,
			Icon:          "tasks",
			Emphasized:    emphasized,
			Scrollable:    true,
			BodyMinHeight: 96,
			Body:          previewNote(text),
		})
	}

	presetNames := []string{
		"任务页 · 3 列 2 行",
		"设备页 · 2 列 2 行",
		"设置页 · 3 列 1 行",
	}
	presetIdx := 0
	gap := float32(12)
	holder := container.NewStack()
	var current *ui.CyRatioGridLayout

	buildGrid := func() *ui.CyRatioGridLayout {
		onBP := func(bp ui.Breakpoint) {
			bpLabel.SetText(fmt.Sprintf("断点回调：%s（窗口宽度跨 1400 / 1500 阈值时触发）", bp))
		}
		switch presetIdx {
		case 1:
			return ui.NewCyRatioGridLayout(ui.CyRatioGridLayoutOptions{
				Columns:      []float32{1, 1.15},
				Rows:         []ui.CyGridRow{{Kind: "fixed", Value: 0}, {Kind: "weight", Value: 1}},
				Gap:          gap,
				OnBreakpoint: onBP,
				Cells: []ui.CyGridCell{
					{Row: 0, Col: 0, RowSpan: 1, ColSpan: 2, Content: gridCard("设备横幅", "ColSpan=2，首行 Fixed=0 按内容自适应高度。", false)},
					{Row: 1, Col: 0, RowSpan: 1, ColSpan: 1, Content: gridCard("设备摘要", "左列 1fr。", false)},
					{Row: 1, Col: 1, RowSpan: 1, ColSpan: 1, Content: gridCard("系统信息", "右列 1.15fr。", false)},
				},
			})
		case 2:
			return ui.NewCyRatioGridLayout(ui.CyRatioGridLayoutOptions{
				Columns:      []float32{0.8, 1.05, 1.05},
				Rows:         []ui.CyGridRow{{Kind: "weight", Value: 1}},
				Gap:          gap,
				OnBreakpoint: onBP,
				Cells: []ui.CyGridCell{
					{Row: 0, Col: 0, RowSpan: 1, ColSpan: 1, Content: gridCard("纸张配置", "左列 0.8fr。", false)},
					{Row: 0, Col: 1, RowSpan: 1, ColSpan: 1, Content: gridCard("任务数据接口", "中列 1.05fr。", false)},
					{Row: 0, Col: 2, RowSpan: 1, ColSpan: 1, Content: gridCard("系统偏好", "右列 1.05fr。", false)},
				},
			})
		default:
			return ui.NewCyRatioGridLayout(ui.CyRatioGridLayoutOptions{
				Columns:      []float32{0.92, 1.5, 0.92},
				Rows:         []ui.CyGridRow{{Kind: "fixed", Value: 256}, {Kind: "weight", Value: 1}},
				Gap:          gap,
				OnBreakpoint: onBP,
				Cells: []ui.CyGridCell{
					{Row: 0, Col: 0, RowSpan: 1, ColSpan: 1, Content: gridCard("当前正在执行", "单元格 (0,0)。", false)},
					{Row: 1, Col: 0, RowSpan: 1, ColSpan: 1, Content: gridCard("已接收发货任务", "单元格 (1,0)。", false)},
					{Row: 0, Col: 1, RowSpan: 2, ColSpan: 1, Content: gridCard("即将执行的打印队列", "RowSpan=2 跨行，Emphasized 强调卡。", true)},
					{Row: 0, Col: 2, RowSpan: 1, ColSpan: 1, Content: gridCard("统计信息", "单元格 (0,2)。", false)},
					{Row: 1, Col: 2, RowSpan: 1, ColSpan: 1, Content: gridCard("已完成 / 已拦截", "单元格 (1,2)。", false)},
				},
			})
		}
	}
	rebuild := func() {
		current = buildGrid()
		holder.Objects = []fyne.CanvasObject{current}
		holder.Refresh()
	}

	presetSelect := widget.NewSelect(presetNames, func(s string) {
		for i, name := range presetNames {
			if name == s {
				presetIdx = i
				break
			}
		}
		rebuild()
	})
	presetSelect.SetSelected(presetNames[0])

	gapSelect := widget.NewSelect([]string{"9", "12", "16", "24"}, func(s string) {
		v, err := strconv.ParseFloat(s, 32)
		if err != nil {
			return
		}
		gap = float32(v)
		if current != nil {
			current.SetGap(gap)
		}
	})
	gapSelect.SetSelected("12")

	rebuild()

	controls := previewSurface(container.NewVBox(
		container.NewHBox(
			widget.NewLabel("预设"), presetSelect,
			widget.NewLabel("Gap"), gapSelect,
		),
		bpLabel,
	))

	return container.NewBorder(controls, nil, nil, nil, container.NewPadded(holder))
}

// ---------------- C05 CyCard ----------------

func buildC05Preview(pc *previewContext) fyne.CanvasObject {
	footer := container.NewHBox(
		widget.NewLabel("底栏（Footer）：surface2 底 + 上边框 + 内边距 9×14"),
	)
	tools := container.NewHBox(
		widget.NewLabel("进行中"),
		widget.NewLabel("1 项"),
	)
	body := container.NewVBox(
		widget.NewLabel("卡片主体（Body）支持任意 fyne.CanvasObject。"),
		widget.NewLabel("标题、副标题、图标与工具区由 C05 统一排布。"),
	)

	card := ui.NewCyCard(ui.CyCardOptions{
		Title:         "当前正在执行",
		Subtitle:      "触摸行内按钮即可「优先」或「拦截」",
		Icon:          "activity",
		HeaderTools:   tools,
		Body:          body,
		Scrollable:    false,
		Footer:        footer,
		BodyMinHeight: 92,
	})

	titleEntry := widget.NewEntry()
	titleEntry.SetText("当前正在执行")
	titleEntry.OnChanged = func(s string) { card.SetTitle(s) }

	subtitleEntry := widget.NewEntry()
	subtitleEntry.SetText("触摸行内按钮即可「优先」或「拦截」")
	subtitleEntry.OnChanged = func(s string) { card.SetSubtitle(s) }

	footerCheck := widget.NewCheck("显示 Footer", func(v bool) {
		if v {
			card.SetFooter(footer)
		} else {
			card.SetFooter(nil)
		}
	})
	footerCheck.SetChecked(true)

	toolsCheck := widget.NewCheck("显示 HeaderTools", func(v bool) {
		if v {
			card.SetHeaderTools(tools)
		} else {
			card.SetHeaderTools(nil)
		}
	})
	toolsCheck.SetChecked(true)

	longBody := make([]fyne.CanvasObject, 0, 16)
	for i := 1; i <= 16; i++ {
		longBody = append(longBody, widget.NewLabel(fmt.Sprintf("第 %02d 行内容：循环滚动只在卡片主体内发生。", i)))
	}

	emphasizedCard := ui.NewCyCard(ui.CyCardOptions{
		Title:          "即将执行的打印队列",
		Subtitle:       "Emphasized + HeaderGradient",
		Icon:           "tasks",
		HeaderGradient: true,
		Emphasized:     true,
		Scrollable:     false,
		Body:           previewNote("强调卡使用主色 1px 描边与浅主色底；单屏最多一张。"),
		BodyMinHeight:  76,
	})

	scrollCard := ui.NewCyCard(ui.CyCardOptions{
		Title:         "列表型卡片（Scrollable=true）",
		Subtitle:      "主体包入垂直 Scroll",
		Icon:          "log",
		Scrollable:    true,
		BodyMinHeight: 160,
		Body:          container.NewVBox(longBody...),
		Footer:        widget.NewLabel("超出内容在卡片内部滚动"),
	})

	controls := previewSurface(container.NewVBox(
		container.NewHBox(
			widget.NewLabel("SetTitle"), titleEntry,
			widget.NewLabel("SetSubtitle"), subtitleEntry,
		),
		container.NewHBox(footerCheck, toolsCheck),
	))

	cards := container.NewGridWrap(fyne.NewSize(440, 260), card, emphasizedCard, scrollCard)
	bodyArea := container.NewVScroll(container.NewPadded(container.NewVBox(
		previewTitle("实时修改（SetTitle / SetSubtitle / SetFooter / SetHeaderTools）"),
		previewNote("卡片尺寸由父布局给定；此处用 440×260 固定单元格展示默认、强调与内部滚动三种形态。"),
		cards,
	)))

	return container.NewBorder(controls, nil, nil, nil, bodyArea)
}

// ---------------- C06 CyDivider ----------------

func buildC06Preview(pc *previewContext) fyne.CanvasObject {
	vertical := false
	thickness := float32(1)
	dynamicHolder := container.NewStack()

	buildDynamic := func() fyne.CanvasObject {
		div := ui.NewCyDivider(vertical, thickness)
		var inner fyne.CanvasObject
		if vertical {
			inner = container.NewHBox(
				widget.NewLabel("顶栏按钮 A"),
				container.NewGridWrap(fyne.NewSize(thickness, 18), div),
				widget.NewLabel("顶栏按钮 B"),
				widget.NewLabel(fmt.Sprintf("竖向 · thickness=%.0f", thickness)),
			)
		} else {
			inner = container.NewVBox(
				widget.NewLabel("上方文本"),
				div,
				widget.NewLabel("下方文本"),
				previewNote(fmt.Sprintf("横向 · thickness=%.0f（撑满父容器宽度）", thickness)),
			)
		}
		return container.NewStack(
			canvas.NewRectangle(ui.TokenColor(ui.Surface)),
			container.NewPadded(inner),
		)
	}
	rebuild := func() {
		dynamicHolder.Objects = []fyne.CanvasObject{buildDynamic()}
		dynamicHolder.Refresh()
	}

	verticalCheck := widget.NewCheck("竖向（vertical=true）", func(v bool) {
		vertical = v
		rebuild()
	})
	thicknessSelect := widget.NewSelect([]string{"1", "2"}, func(s string) {
		v, err := strconv.ParseFloat(s, 32)
		if err != nil {
			return
		}
		thickness = float32(v)
		rebuild()
	})
	thicknessSelect.SetSelected("1")
	rebuild()

	horizontalCompare := previewSurface(container.NewVBox(
		widget.NewLabel("上方文本"),
		ui.NewCyDivider(false, 1),
		previewNote("thickness=1"),
		ui.NewCyDivider(false, 2),
		widget.NewLabel("下方文本 · thickness=2"),
	))

	verticalCompare := previewSurface(container.NewHBox(
		widget.NewLabel("顶栏按钮 A"),
		container.NewGridWrap(fyne.NewSize(1, 18), ui.NewCyDivider(true, 1)),
		widget.NewLabel("1px · 18px 高"),
		container.NewGridWrap(fyne.NewSize(2, 18), ui.NewCyDivider(true, 2)),
		widget.NewLabel("2px · 18px 高"),
		widget.NewLabel("顶栏按钮 B"),
	))

	content := container.NewVBox(
		previewTitle("动态示例"),
		container.NewHBox(verticalCheck, widget.NewLabel("Thickness"), thicknessSelect),
		dynamicHolder,
		widget.NewSeparator(),
		previewTitle("横向对比"),
		horizontalCompare,
		widget.NewSeparator(),
		previewTitle("竖向对比"),
		verticalCompare,
		widget.NewSeparator(),
		previewNote("当前冻结签名仅 NewCyDivider(vertical, thickness)；Length 与 Color 的传入方式未冻结，颜色固定取主题 border 令牌，粗细越界按 1 处理并记日志（见开发文档 §10）。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}
