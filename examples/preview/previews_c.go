package main

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/StevenQCoder/FyneWidget/ui"
)

// ---------------- C07 CyTopBar ----------------

func buildC07Preview(pc *previewContext) fyne.CanvasObject {
	autoRun := true
	activeView := "tasks"

	statusLabel := widget.NewLabel("")
	statusLabel.Wrapping = fyne.TextWrapWord
	actionLabel := widget.NewLabel("（点击顶栏按钮或状态胶囊查看 OnAction 回调）")
	actionLabel.Wrapping = fyne.TextWrapWord
	actionLabel.Importance = widget.LowImportance

	var topBar *ui.CyTopBar
	var autoCheck *widget.Check

	updateStatus := func() {
		statusLabel.SetText(fmt.Sprintf("AutoRun=%v · ActiveView=%s · NavBadge=7 · ShowMeta=false（紧凑档）", autoRun, activeView))
	}

	applyState := func() {
		if topBar == nil {
			return
		}
		topBar.SetState(ui.CyTopBarState{
			AutoRun:     autoRun,
			LastAutoAt:  "10:00:00",
			SourceText:  "云平台已连接",
			SourceTone:  "ok",
			PrinterText: "一号机 · 车间",
			ActiveView:  activeView,
			NavBadge:    map[string]int{"tasks": 7},
		})
		updateStatus()
	}

	topBar = ui.NewCyTopBar(ui.CyTopBarOptions{
		BrandName:   "创盈云枢",
		BrandSub:    "云印控制台",
		AutoRun:     autoRun,
		LastAutoAt:  "10:00:00",
		SourceText:  "云平台已连接",
		SourceTone:  "ok",
		PrinterText: "一号机 · 车间",
		ClockText:   "10:00:00",
		ActiveView:  activeView,
		NavBadge:    7,
		ShowMeta:    false,
		OnAction: func(key string) {
			actionLabel.SetText("OnAction：" + key)
			switch key {
			case "toggle-auto":
				autoRun = !autoRun
				if autoCheck != nil {
					autoCheck.SetChecked(autoRun)
				}
				applyState()
			case "view:tasks":
				activeView = "tasks"
				applyState()
			case "view:device":
				activeView = "device"
				applyState()
			case "view:settings":
				activeView = "settings"
				applyState()
			case "goto-logs":
				activeView = "logs"
				applyState()
			}
		},
	})

	autoCheck = widget.NewCheck("AutoRun（SetState）", nil)
	autoCheck.SetChecked(autoRun)
	autoCheck.OnChanged = func(v bool) {
		autoRun = v
		applyState()
	}

	views := []string{"tasks", "device", "logs", "settings"}
	viewButton := widget.NewButton("切换当前页（SetState）", func() {
		idx := 0
		for i, v := range views {
			if v == activeView {
				idx = i
				break
			}
		}
		activeView = views[(idx+1)%len(views)]
		applyState()
	})
	clockButton := widget.NewButton("更新时钟（SetClockText）", func() {
		topBar.SetClockText("10:00:42")
		actionLabel.SetText("已调用 SetClockText(\"10:00:42\")（紧凑档不显示时钟区）")
	})

	updateStatus()

	content := container.NewVBox(
		previewTitle("C07 CyTopBar 顶栏（ShowMeta=false 紧凑档）"),
		previewSurface(topBar),
		previewSurface(container.NewVBox(
			container.NewHBox(autoCheck, viewButton, clockButton),
			statusLabel,
			actionLabel,
		)),
		previewNote("顶栏为纯受控组件：全部交互只经 OnAction 抛出固定 key（toggle-auto / resync / view:tasks / view:device / goto-logs / view:settings / help-open / check-open），点击胶囊触发 check-open。上图演示 SetState 切换运行态与当前页、SetClockText 只更新时钟段。"),
		previewNote("ShowMeta=true 时按宽屏 1366 展开数据源、打印机与时钟摘要区；预览右侧内容区较窄，因此以紧凑档展示（宽度不足时可横向压缩）。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C08 CyAutoStatusPill ----------------

func buildC08Preview(pc *previewContext) fyne.CanvasObject {
	running := true
	lastAutoAt := "09:41:12"

	info := widget.NewLabel("")
	info.Wrapping = fyne.TextWrapWord

	var pill *ui.CyAutoStatusPill
	update := func() {
		mode := "已暂停（琥珀态）"
		if running {
			mode = "自动运行中（绿色态）"
		}
		info.SetText(fmt.Sprintf("Running=%v · LastAutoAt=%q · 当前样式：%s", running, lastAutoAt, mode))
	}
	toggle := func() {
		running = !running
		pill.SetState(running, lastAutoAt)
		update()
	}

	pill = ui.NewCyAutoStatusPill(ui.CyAutoStatusPillOptions{
		Running:       running,
		LastAutoAt:    lastAutoAt,
		PausedSubText: "手动模式 · 点击「开始」进入无人值守",
		OnTapped:      toggle,
	})
	staticPaused := ui.NewCyAutoStatusPill(ui.CyAutoStatusPillOptions{
		Running:    false,
		LastAutoAt: "09:30:00",
	})
	update()

	bar := container.NewStack(
		canvas.NewRectangle(ui.TokenColor(ui.Bar)),
		container.NewPadded(container.NewHBox(pill, staticPaused)),
	)

	toggleButton := widget.NewButton("切换运行态（SetState）", toggle)
	advanceButton := widget.NewButton("模拟自动推进（更新 LastAutoAt）", func() {
		lastAutoAt = "09:42:00"
		running = true
		pill.SetState(running, lastAutoAt)
		update()
	})

	content := container.NewVBox(
		previewTitle("C08 CyAutoStatusPill 自动运行状态胶囊"),
		previewNote("深色条内左侧为实时胶囊，右侧为静态暂停态示例（PausedSubText 使用默认文案）。"),
		bar,
		previewSurface(container.NewVBox(
			container.NewHBox(toggleButton, advanceButton),
			info,
		)),
		previewNote("点击胶囊本身会触发 OnTapped（本预览合并为切换运行态）；SetState 更新运行态与最近自动推进时间，胶囊不自行打开弹层。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C09 CyStatusTag ----------------

func buildC09Preview(pc *previewContext) fyne.CanvasObject {
	statusKeys := []string{
		"running", "queued", "priority", "normal",
		"printed", "blocked", "processing", "pending",
		"completed", "held", "received", "enabled",
		"authed", "online", "offline", "idle",
	}

	cells := make([]fyne.CanvasObject, 0, len(statusKeys))
	for _, key := range statusKeys {
		cells = append(cells, container.NewVBox(
			container.NewCenter(ui.NewCyStatusTag(key)),
			widget.NewLabelWithStyle(key, fyne.TextAlignCenter, fyne.TextStyle{Monospace: true}),
		))
	}
	grid := container.NewGridWrap(fyne.NewSize(136, 62), cells...)

	customTag := ui.NewCyStatusTag("")
	customTag.SetLabel("自定义状态")
	customTag.SetTone("info")
	customTag.SetSize("normal")

	labelEntry := widget.NewEntry()
	labelEntry.SetText("自定义状态")
	labelEntry.OnChanged = func(s string) {
		customTag.SetLabel(s)
	}

	statusOptions := append([]string{"（自定义）"}, statusKeys...)
	statusSel := widget.NewSelect(statusOptions, nil)
	statusSel.SetSelected("（自定义）")
	statusSel.OnChanged = func(s string) {
		if s == "（自定义）" {
			customTag.SetStatus("")
			customTag.SetLabel(labelEntry.Text)
			return
		}
		customTag.SetStatus(s)
	}

	toneSel := widget.NewSelect([]string{"neutral", "running", "priority", "done", "blocked", "plain", "info", "warn"}, nil)
	toneSel.SetSelected("info")
	toneSel.OnChanged = func(s string) {
		customTag.SetTone(s)
	}

	sizeSel := widget.NewSelect([]string{"normal", "mini"}, nil)
	sizeSel.SetSelected("normal")
	sizeSel.OnChanged = func(s string) {
		customTag.SetSize(s)
	}

	controls := previewSurface(container.NewVBox(
		previewTitle("自定义模式（SetStatus / SetLabel / SetTone / SetSize）"),
		container.NewHBox(
			widget.NewLabel("状态键"), statusSel,
			widget.NewLabel("尺寸"), sizeSel,
		),
		container.NewHBox(
			widget.NewLabel("Tone"), toneSel,
		),
		container.NewBorder(nil, nil, widget.NewLabel("Label  "), nil, labelEntry),
		container.NewCenter(customTag),
		previewNote("16 个状态键映射默认文案与语义色（下表）；空状态进入自定义模式，Tone 与 Label 生效。非空状态时 Tone 由状态键决定，Label 仅覆盖显示文案（清空恢复默认）。"),
	))

	content := container.NewVBox(
		previewTitle("C09 CyStatusTag 状态标签（16 个状态键）"),
		grid,
		controls,
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C10 CyStatTile ----------------

func buildC10Preview(pc *previewContext) fyne.CanvasObject {
	tileCells := []fyne.CanvasObject{
		ui.NewCyStatTile(ui.CyStatTileOptions{Label: "累计打印", Value: "1,284", Tone: "blue", Icon: "printer"}),
		ui.NewCyStatTile(ui.CyStatTileOptions{Label: "在线设备", Value: "12", Tone: "green", Icon: "check"}),
		ui.NewCyStatTile(ui.CyStatTileOptions{Label: "待执行任务", Value: "03", Tone: "amber", Icon: "tasks"}),
		ui.NewCyStatTile(ui.CyStatTileOptions{Label: "今日异常", Value: "01", Tone: "slate", Icon: "box"}),
	}
	grid := container.NewGridWithColumns(4, tileCells...)

	liveTile := ui.NewCyStatTile(ui.CyStatTileOptions{
		Label: "实时指标（SetValue）",
		Value: "42",
		Tone:  "blue",
		Icon:  "activity",
	})
	valueEntry := widget.NewEntry()
	valueEntry.SetText("42")
	valueEntry.OnChanged = func(s string) {
		liveTile.SetValue(s)
	}

	liveSection := previewSurface(container.NewVBox(
		previewTitle("实时修改数值（SetValue）"),
		container.NewHBox(liveTile, widget.NewLabel("Value  "), valueEntry),
		previewNote("Value 接收已格式化字符串；Tone 支持 slate / blue / amber / green，Icon 支持 box / printer / tasks / check，构造后仅可更新 Value。"),
	))

	content := container.NewVBox(
		previewTitle("C10 CyStatTile 统计卡片（四种语义色）"),
		previewNote("纯展示只读指标块：语义色图标块 + 指标名 + 大号数值；下列四块分别使用 blue / green / amber / slate 与 printer / check / tasks / box 图标。"),
		grid,
		liveSection,
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C11 CyProgressBar ----------------

func buildC11Preview(pc *previewContext) fyne.CanvasObject {
	value := float32(45)
	valueLabel := widget.NewLabel("")

	type barEntry struct {
		title string
		bar   *ui.CyProgressBar
	}
	entries := []*barEntry{
		{"primary（主色渐变）", nil},
		{"auto（按占比变色：<60 done 绿 / <80 warn 琥珀 / ≥80 err 红）", nil},
		{"done（完成）", nil},
		{"warn（警告）", nil},
		{"err（错误）", nil},
	}
	tones := []string{"primary", "auto", "done", "warn", "err"}
	for i, tone := range tones {
		entries[i].bar = ui.NewCyProgressBar(ui.CyProgressBarOptions{
			Value:   value,
			Max:     100,
			Height:  8,
			Tone:    tone,
			Animate: false,
		})
	}

	setValue := func(v float32) {
		if v < 0 {
			v = 0
		}
		if v > 100 {
			v = 100
		}
		value = v
		for _, e := range entries {
			e.bar.SetValue(v)
		}
		valueLabel.SetText(fmt.Sprintf("Value = %.0f / 100", v))
	}

	slider := widget.NewSlider(0, 100)
	slider.Step = 1
	slider.SetValue(float64(value))
	slider.OnChanged = func(v float64) {
		setValue(float32(v))
	}
	setValue(value)

	quickValues := []float32{25, 55, 65, 85, 100}
	quickButtons := make([]fyne.CanvasObject, 0, len(quickValues))
	for _, qv := range quickValues {
		q := qv
		quickButtons = append(quickButtons, widget.NewButton(fmt.Sprintf("%.0f%%", q), func() {
			slider.SetValue(float64(q))
			setValue(q)
		}))
	}

	barRows := make([]fyne.CanvasObject, 0, len(entries)*2)
	for _, e := range entries {
		barRows = append(barRows, widget.NewLabel(e.title), e.bar)
	}

	content := container.NewVBox(
		previewTitle("C11 CyProgressBar 进度条"),
		previewSurface(container.NewVBox(
			container.NewBorder(nil, nil, widget.NewLabel("Value  "), valueLabel, slider),
			container.NewHBox(quickButtons...),
			widget.NewSeparator(),
			container.NewVBox(barRows...),
		)),
		previewNote("五种 Tone：auto 根据目标占比阈值（60 / 80）自动选择 done / warn / err，也可指定 done / warn / err 固定色。Animate=true 时启用 450ms 补间；本预览以 Animate=false 展示即时 SetValue 更新，拖动滑块或点击快捷按钮立即生效。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C12 CyDescriptionGrid ----------------

func buildC12Preview(pc *previewContext) fyne.CanvasObject {
	columns := 3
	styleName := "boxed"
	sizeName := "normal"
	progress := "12 / 30 页"

	var current *ui.CyDescriptionGrid
	holder := container.NewStack()

	buildItems := func(cols int) []ui.DescItem {
		span := 2
		if cols < 2 {
			span = 1
		}
		return []ui.DescItem{
			{Label: "任务编号", Value: "RW-2026-001234", Mono: true},
			{Label: "当前状态", Value: "打印中", Tone: "ok"},
			{Label: "目标设备", Value: "一号机 · 车间"},
			{Label: "打印进度", Value: progress, Tone: "warn"},
			{Label: "异常数量", Value: "0", Tone: "err"},
			{Label: "备注", Value: "等待人工确认后继续，值按字符换行不省略。", Span: span},
		}
	}

	rebuild := func() {
		current = ui.NewCyDescriptionGrid(ui.CyDescriptionGridOptions{
			Columns: columns,
			Items:   buildItems(columns),
			Style:   styleName,
			Size:    sizeName,
		})
		holder.Objects = []fyne.CanvasObject{current}
		holder.Refresh()
	}

	colSel := widget.NewSelect([]string{"1", "2", "3", "4"}, nil)
	colSel.SetSelected("3")
	colSel.OnChanged = func(s string) {
		v, err := strconv.Atoi(s)
		if err != nil {
			return
		}
		old := columns
		columns = v
		if current == nil {
			rebuild()
			return
		}
		// 调整列数时避免 Span 越界日志：从 1 列扩展到多列时先设列数再替换条目。
		if old == 1 && columns > 1 {
			current.SetColumns(columns)
			current.SetItems(buildItems(columns))
		} else {
			current.SetItems(buildItems(columns))
			current.SetColumns(columns)
		}
	}

	styleSel := widget.NewSelect([]string{"boxed", "grid"}, nil)
	styleSel.SetSelected("boxed")
	styleSel.OnChanged = func(s string) {
		styleName = s
		rebuild()
	}

	sizeSel := widget.NewSelect([]string{"compact", "normal"}, nil)
	sizeSel.SetSelected("normal")
	sizeSel.OnChanged = func(s string) {
		sizeName = s
		rebuild()
	}

	refreshBtn := widget.NewButton("刷新数据（SetItems）", func() {
		if progress == "12 / 30 页" {
			progress = "18 / 30 页"
		} else {
			progress = "12 / 30 页"
		}
		if current != nil {
			current.SetItems(buildItems(columns))
		}
	})

	rebuild()

	controls := previewSurface(container.NewVBox(
		container.NewHBox(
			widget.NewLabel("Columns"), colSel,
			widget.NewLabel("Style"), styleSel,
			widget.NewLabel("Size"), sizeSel,
			refreshBtn,
		),
		previewNote("Style 支持 boxed（独立圆角块）与 grid（1px 间隙拼合）；Size 支持 compact / normal；Span=2 的「备注」项在 Columns≥2 时跨两列。Columns 使用 SetColumns，数据更新使用 SetItems，Style/Size 变化时重建实例。"),
	))

	content := container.NewVBox(
		previewTitle("C12 CyDescriptionGrid 键值网格"),
		controls,
		previewSurface(container.NewVBox(
			previewTitle("当前实例"),
			holder,
		)),
		previewNote("纯展示只读；Value 为空渲染「—」，Tone 支持 ok / warn / err，Mono 使用等宽字体。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C13 CyDescriptionList ----------------

func buildC13Preview(pc *previewContext) fyne.CanvasObject {
	variant := "kv"
	dividers := true
	progress := "12 / 30 页"

	var current *ui.CyDescriptionList
	holder := container.NewStack()

	buildRows := func() []ui.KVRow {
		rows := []ui.KVRow{
			{Label: "任务编号", Value: "RW-2026-001234", Mono: true},
			{Label: "目标设备", Value: "一号机 · 车间", Icon: "printer"},
			{Label: "当前状态", Value: "打印中", Icon: "activity", Tone: "ok"},
			{Label: "打印进度", Value: progress, Icon: "tasks", Tone: "warn"},
			{Label: "最近更新", Value: "2026-12-18 09:41", Mono: true, Icon: "clock"},
			{Label: "异常提示", Value: "无", Icon: "check", Tone: "ok"},
		}
		if variant == "summary" {
			rows[3].Trailing = ui.NewCyProgressBar(ui.CyProgressBarOptions{
				Value: 40, Max: 100, Height: 8, Tone: "primary",
			})
		}
		return rows
	}

	rebuild := func() {
		current = ui.NewCyDescriptionList(ui.CyDescriptionListOptions{
			Rows:     buildRows(),
			Variant:  variant,
			Dividers: dividers,
		})
		holder.Objects = []fyne.CanvasObject{current}
		holder.Refresh()
	}

	variantSel := widget.NewSelect([]string{"kv", "boxed", "summary", "chip", "kv-mono"}, nil)
	variantSel.SetSelected("kv")
	variantSel.OnChanged = func(s string) {
		variant = s
		rebuild()
	}

	dividersCheck := widget.NewCheck("Dividers（行间分隔线）", nil)
	dividersCheck.SetChecked(dividers)
	dividersCheck.OnChanged = func(v bool) {
		dividers = v
		rebuild()
	}

	refreshBtn := widget.NewButton("刷新数据（SetRows）", func() {
		if progress == "12 / 30 页" {
			progress = "18 / 30 页"
		} else {
			progress = "12 / 30 页"
		}
		if current != nil {
			current.SetRows(buildRows())
		}
	})

	rebuild()

	controls := previewSurface(container.NewVBox(
		container.NewHBox(widget.NewLabel("Variant"), variantSel, dividersCheck, refreshBtn),
		previewNote("五种变体：kv（透明底两行键值 + 行底分隔）、boxed（圆角外框 + surface2 底）、summary（标签带图标与语义值色、右侧 Trailing 进度条）、chip（32px 胶囊横向等宽列）、kv-mono（kv 且全部值等宽）。Dividers 按字面值生效，Variant/Dividers 变化需重建实例，行更新使用 SetRows。"),
	))

	content := container.NewVBox(
		previewTitle("C13 CyDescriptionList 键值行列表"),
		controls,
		previewSurface(container.NewVBox(
			previewTitle("当前实例"),
			holder,
		)),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C14 CyEmpty ----------------

func buildC14Preview(pc *previewContext) fyne.CanvasObject {
	icon := "box"
	compact := false

	holder := container.NewStack()
	rebuild := func() {
		empty := ui.NewCyEmpty(ui.CyEmptyOptions{
			Icon:        icon,
			Title:       "暂无打印任务",
			Description: "新的发货任务同步后会自动出现在这里，也可以点击「刷新任务」手动拉取。",
			Compact:     compact,
		})
		holder.Objects = []fyne.CanvasObject{container.NewStack(
			canvas.NewRectangle(ui.TokenColor(ui.Surface2)),
			empty,
		)}
		holder.Refresh()
	}

	iconSel := widget.NewSelect(previewIconNames, nil)
	iconSel.SetSelected(icon)
	iconSel.OnChanged = func(s string) {
		icon = s
		rebuild()
	}

	compactCheck := widget.NewCheck("Compact（紧凑档）", nil)
	compactCheck.SetChecked(compact)
	compactCheck.OnChanged = func(v bool) {
		compact = v
		rebuild()
	}

	rebuild()

	content := container.NewVBox(
		previewTitle("C14 CyEmpty 空状态"),
		previewSurface(container.NewVBox(
			container.NewHBox(widget.NewLabel("Icon"), iconSel, compactCheck),
			previewNote("无 setter：Icon/Title/Description/Compact 变化由控制器重建实例。宽态最小高 150、紧凑态 130，整体水平居中。"),
		)),
		previewSurface(holder),
		previewNote("空状态占位由图标块 + 标题 + 说明三段组成，无事件、无交互；此处切换 Icon 与 Compact 观察尺寸和间距变化。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C15 CyAlert ----------------

func buildC15Preview(pc *previewContext) fyne.CanvasObject {
	alertType := "warn"
	showSummary := true

	actionLabel := widget.NewLabel("（点击提示条上的行动作查看 OnTapped 回调）")
	actionLabel.Wrapping = fyne.TextWrapWord
	actionLabel.Importance = widget.LowImportance

	description := "任务地址：{code}http://192.168.1.100:8080{/code} · 连续 3 次同步失败，请检查 {b}云平台连接{/b}。"
	summaryText := "最近 5 分钟内 3 条同步告警"

	actions := []ui.AlertAction{
		{Label: "重试连接", OnTapped: func() {
			actionLabel.SetText("OnTapped：重试连接")
		}},
		{Label: "查看帮助", OnTapped: func() {
			actionLabel.SetText("OnTapped：查看帮助")
		}},
	}

	alert := ui.NewCyAlert(ui.CyAlertOptions{})
	apply := func() {
		sum := ""
		if showSummary {
			sum = summaryText
		}
		alert.SetAlert(ui.AlertData{
			Type:        alertType,
			Title:       "云平台连接异常",
			Description: description,
			Summary:     sum,
			Actions:     actions,
		})
	}

	typeSel := widget.NewSelect([]string{"info", "warn", "error", "ok"}, nil)
	typeSel.SetSelected("warn")
	typeSel.OnChanged = func(s string) {
		alertType = s
		apply()
	}

	summaryCheck := widget.NewCheck("Summary（摘要紧凑样式）", nil)
	summaryCheck.SetChecked(showSummary)
	summaryCheck.OnChanged = func(v bool) {
		showSummary = v
		apply()
	}

	apply()

	content := container.NewVBox(
		previewTitle("C15 CyAlert 提示条"),
		previewSurface(container.NewVBox(
			container.NewHBox(widget.NewLabel("Type"), typeSel, summaryCheck),
			actionLabel,
			previewNote("Type 支持 info / warn / error / ok；Icon 缺省按 Type 映射；Description 支持富文本 {b}…{/b}、{code}…{/code} 与换行。Summary 非空时启用摘要紧凑样式（行动作不展示）。SetAlert 整体替换内容。"),
		)),
		previewSurface(alert),
		previewNote("提示条无关闭按钮；条件解除后由外层隐藏。颜色、图标与文案三重编码，告警可独立传达信息。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C16 CyDataTable ----------------

func buildC16Preview(pc *previewContext) fyne.CanvasObject {
	columns := []ui.TableColumn{
		{Key: "task", Title: "任务 / 客户", Weight: 1.6},
		{Key: "status", Title: "状态", Width: 96},
		{Key: "priority", Title: "优先级", Width: 72, Align: "center"},
		{Key: "time", Title: "接收时间", Width: 110},
		{Key: "op", Title: "操作", Width: 96, Align: "right"},
	}
	customers := []string{"广州华辰物流", "深圳恒通供应链", "东莞永泰贸易", "佛山顺达仓储"}
	statuses := []string{"running", "queued", "printed", "blocked", "priority"}

	tappedLabel := widget.NewLabel("点击行或行内「查看」按钮查看 OnRowTapped / OnTapped 回调")
	tappedLabel.Wrapping = fyne.TextWrapWord

	makeRow := func(idx int, st string) ui.TableRow {
		rowID := fmt.Sprintf("RW-2026-%04d", idx)
		priority := "普通"
		if st == "priority" {
			priority = "优先"
		}
		row := ui.TableRow{
			ID: rowID,
			Cells: map[string]fyne.CanvasObject{
				"task":     widget.NewLabel(fmt.Sprintf("%s · %s", rowID, customers[(idx-1)%len(customers)])),
				"status":   container.NewHBox(ui.NewCyStatusTag(st)),
				"priority": widget.NewLabelWithStyle(priority, fyne.TextAlignCenter, fyne.TextStyle{}),
				"time":     widget.NewLabelWithStyle(fmt.Sprintf("09:%02d:%02d", 10+idx, (idx*7)%60), fyne.TextAlignLeading, fyne.TextStyle{Monospace: true}),
				"op": ui.NewCyButton(ui.CyButtonOptions{
					Text: "查看",
					Kind: "reprint",
					Size: "sm",
					OnTapped: func() {
						tappedLabel.SetText("行内按钮 OnTapped：查看 " + rowID)
					},
				}),
			},
		}
		return row
	}

	seq := 10
	curRows := make([]ui.TableRow, 0, seq+2)
	for i := 1; i <= seq; i++ {
		curRows = append(curRows, makeRow(i, statuses[(i-1)%len(statuses)]))
	}

	showHeader := true
	highlightTop := true
	emptyData := false

	var table *ui.CyDataTable
	holder := container.NewStack()

	rebuild := func() {
		var rows []ui.TableRow
		if !emptyData {
			rows = curRows
		}
		table = ui.NewCyDataTable(ui.CyDataTableOptions{
			Columns:         columns,
			Rows:            rows,
			Dense:           true,
			HeaderHeight:    34,
			RowMinHeight:    42,
			ShowHeader:      showHeader,
			HighlightTopRow: highlightTop,
			EmptyView: ui.NewCyEmpty(ui.CyEmptyOptions{
				Icon:        "box",
				Title:       "暂无打印任务",
				Description: "点击「追加一行」向表格写入数据。",
				Compact:     true,
			}),
			A11yLabel: "打印任务列表",
			OnRowTapped: func(id string) {
				tappedLabel.SetText("OnRowTapped：" + id)
			},
		})
		holder.Objects = []fyne.CanvasObject{container.NewGridWrap(fyne.NewSize(860, 400), table)}
		holder.Refresh()
	}

	showHeaderCheck := widget.NewCheck("ShowHeader", nil)
	showHeaderCheck.SetChecked(showHeader)
	showHeaderCheck.OnChanged = func(v bool) {
		showHeader = v
		rebuild()
	}

	highlightCheck := widget.NewCheck("HighlightTopRow", nil)
	highlightCheck.SetChecked(highlightTop)
	highlightCheck.OnChanged = func(v bool) {
		highlightTop = v
		rebuild()
	}

	emptyCheck := widget.NewCheck("空数据（EmptyView）", nil)
	emptyCheck.SetChecked(false)
	emptyCheck.OnChanged = func(v bool) {
		emptyData = v
		rebuild()
	}

	appendBtn := widget.NewButton("追加一行（SetRows）", func() {
		seq++
		curRows = append(curRows, makeRow(seq, "queued"))
		wasEmpty := emptyData
		emptyData = false
		if wasEmpty {
			emptyCheck.SetChecked(false) // 触发 rebuild（使用新的 curRows）
		} else {
			table.SetRows(curRows)
		}
		tappedLabel.SetText(fmt.Sprintf("SetRows：当前 %d 行", len(curRows)))
	})

	rebuild()

	content := container.NewVBox(
		previewTitle("C16 CyDataTable 数据表格"),
		previewSurface(container.NewVBox(
			container.NewHBox(showHeaderCheck, highlightCheck, emptyCheck, appendBtn),
			tappedLabel,
			previewNote("固定表头 + 内部垂直滚动行区（860×400 演示区）；Dense=true、ShowHeader/HighlightTopRow 显式传入；行高含行内 CyButton 自动撑开；空集合时以 EmptyView 整体替代表头与行区。"),
		)),
		holder,
		previewNote("列定义支持固定 Width 与 Weight 权重列、Align / HeaderAlign（left / center / right）。点击行空白区域触发 OnRowTapped(id)；行内按钮优先消费点击（OnTapped 独立触发）。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C17 CyAvatar ----------------

func buildC17Preview(pc *previewContext) fyne.CanvasObject {
	type avatarSample struct {
		text string
		icon string
		tone string
		size float32
		desc string
	}
	samples := []avatarSample{
		{"alice", "", "primary", 56, "56px · primary"},
		{"bob", "", "muted", 48, "48px · muted"},
		{"陈", "", "primary", 40, "40px · primary"},
		{"", "user", "muted", 64, "64px · 图标态"},
	}
	cells := make([]fyne.CanvasObject, 0, len(samples))
	for _, s := range samples {
		avatar := ui.NewCyAvatar(ui.CyAvatarOptions{
			Text: s.text,
			Icon: s.icon,
			Tone: s.tone,
			Size: s.size,
		})
		cells = append(cells, container.NewVBox(
			container.NewCenter(avatar),
			widget.NewLabelWithStyle(s.desc, fyne.TextAlignCenter, fyne.TextStyle{Monospace: true}),
		))
	}
	grid := container.NewGridWithColumns(4, cells...)

	curText := "张三"
	curTone := "primary"
	curSize := float32(56)

	var live *ui.CyAvatar
	holder := container.NewStack()
	rebuildLive := func() {
		live = ui.NewCyAvatar(ui.CyAvatarOptions{
			Text: curText,
			Tone: curTone,
			Size: curSize,
		})
		holder.Objects = []fyne.CanvasObject{container.NewCenter(live)}
		holder.Refresh()
	}

	textEntry := widget.NewEntry()
	textEntry.SetText(curText)
	textEntry.OnChanged = func(s string) {
		curText = s
		if live != nil {
			live.SetUser(curText, curTone)
		}
	}

	toneSel := widget.NewSelect([]string{"primary", "muted"}, nil)
	toneSel.SetSelected(curTone)
	toneSel.OnChanged = func(s string) {
		curTone = s
		if live != nil {
			live.SetUser(curText, curTone)
		}
	}

	sizeSel := widget.NewSelect([]string{"40", "48", "56", "64"}, nil)
	sizeSel.SetSelected("56")
	sizeSel.OnChanged = func(s string) {
		v, err := strconv.Atoi(s)
		if err != nil {
			return
		}
		curSize = float32(v)
		rebuildLive()
	}

	rebuildLive()

	liveSection := previewSurface(container.NewVBox(
		previewTitle("实时更新（SetUser / Size 重建）"),
		holder,
		container.NewBorder(nil, nil, widget.NewLabel("Text  "), nil, textEntry),
		container.NewHBox(widget.NewLabel("Tone"), toneSel, widget.NewLabel("Size（重建）"), sizeSel),
		previewNote("SetUser(text, tone) 更新首字（转大写）与色调；text 为空切换为 user 图标态；Size 无 setter（40–64，越界夹取），变化时重建实例。"),
	))

	content := container.NewVBox(
		previewTitle("C17 CyAvatar 文字头像"),
		previewTitle("静态样例（多尺寸 / 图标态）"),
		grid,
		widget.NewSeparator(),
		liveSection,
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C18 CyQrCode ----------------

func buildC18Preview(pc *previewContext) fyne.CanvasObject {
	modules := 25
	seed := int64(20261216)
	tapCount := 0

	info := widget.NewLabel("")
	info.Wrapping = fyne.TextWrapWord
	holder := container.NewStack()

	updateInfo := func() {
		info.SetText(fmt.Sprintf("Modules=%d · Seed=%d · Size=190 · 点击次数=%d", modules, seed, tapCount))
	}

	rebuild := func() {
		qr := ui.NewCyQrCode(ui.CyQrCodeOptions{
			Modules: modules,
			Seed:    seed,
			Size:    190,
			OnTapped: func() {
				tapCount++
				updateInfo()
			},
		})
		holder.Objects = []fyne.CanvasObject{container.NewCenter(qr)}
		holder.Refresh()
		updateInfo()
	}

	moduleSel := widget.NewSelect([]string{"21", "23", "25", "29", "33"}, nil)
	moduleSel.SetSelected("25")
	moduleSel.OnChanged = func(s string) {
		v, err := strconv.Atoi(s)
		if err != nil {
			return
		}
		modules = v
		rebuild()
	}

	seedButton := widget.NewButton("新 Seed 重新生成", func() {
		seed++
		rebuild()
	})

	rebuild()

	stage := container.NewStack(
		canvas.NewRectangle(ui.TokenColor(ui.Surface2)),
		container.NewPadded(holder),
	)

	content := container.NewVBox(
		previewTitle("C18 CyQrCode 二维码占位图"),
		previewSurface(container.NewVBox(
			container.NewHBox(widget.NewLabel("Modules"), moduleSel, seedButton),
			info,
			previewNote("Modules 需为 21–33 的奇数（越界回退 25）；Matrix 为空时按 Modules/Seed 生成确定性演示矩阵；整块可点触发 OnTapped。无 setter，参数变化时重建实例。"),
		)),
		stage,
		previewNote("Size 范围 120–260（默认 190），DarkColor / LightColor 默认 #111a2b / #ffffff。点击二维码区域查看 OnTapped 计数变化。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C19 CyButton ----------------

func buildC19Preview(pc *previewContext) fyne.CanvasObject {
	clickedLabel := widget.NewLabel("点击任意按钮查看 OnTapped 回调")
	clickedLabel.Wrapping = fyne.TextWrapWord

	type kindSample struct {
		kind string
		text string
		icon string
	}
	kindSamples := []kindSample{
		{"primary", "保存设置", "save"},
		{"ghost", "取消", "x"},
		{"danger", "清空队列", "alert"},
		{"dangerGhost", "移除设备", "block"},
		{"block", "拦截任务", "block"},
		{"top", "置顶优先", "top"},
		{"reprint", "重新打印", "reprint"},
	}
	makeKindButton := func(kind, text, icon string) *ui.CyButton {
		k := kind
		t := text
		return ui.NewCyButton(ui.CyButtonOptions{
			Text: t,
			Icon: icon,
			Kind: k,
			Size: "md",
			OnTapped: func() {
				clickedLabel.SetText(fmt.Sprintf("OnTapped：%s（Kind=%s）", t, k))
			},
		})
	}
	kindCells := make([]fyne.CanvasObject, 0, len(kindSamples))
	for _, s := range kindSamples {
		kindCells = append(kindCells, container.NewVBox(
			makeKindButton(s.kind, s.text, s.icon),
			widget.NewLabelWithStyle(s.kind, fyne.TextAlignCenter, fyne.TextStyle{Monospace: true}),
		))
	}
	kindGrid := container.NewGridWrap(fyne.NewSize(180, 76), kindCells...)

	sizes := []struct {
		size string
		text string
	}{
		{"xs", "xs 小号"},
		{"sm", "sm"},
		{"md", "md 中号"},
		{"touch", "touch 触控"},
		{"lg", "lg 大号"},
	}
	sizeButtons := make([]fyne.CanvasObject, 0, len(sizes))
	for _, s := range sizes {
		sz := s.size
		t := s.text
		sizeButtons = append(sizeButtons, ui.NewCyButton(ui.CyButtonOptions{
			Text: t,
			Kind: "primary",
			Size: sz,
			OnTapped: func() {
				clickedLabel.SetText(fmt.Sprintf("OnTapped：%s（Size=%s）", t, sz))
			},
		}))
	}

	clickCount := 0
	liveLabel := widget.NewLabel("live OnTapped：0 次")
	live := ui.NewCyButton(ui.CyButtonOptions{
		Text: "主操作按钮",
		Icon: "check",
		Kind: "primary",
		Size: "md",
		OnTapped: func() {
			clickCount++
			liveLabel.SetText(fmt.Sprintf("live OnTapped：%d 次", clickCount))
		},
	})

	textEntry := widget.NewEntry()
	textEntry.SetText("主操作按钮")
	textEntry.OnChanged = func(s string) {
		live.SetText(s)
	}

	disabledCheck := widget.NewCheck("Disabled（SetDisabled）", nil)
	disabledCheck.SetChecked(false)
	disabledCheck.OnChanged = func(v bool) {
		live.SetDisabled(v)
	}

	content := container.NewVBox(
		previewTitle("C19 CyButton 文字按钮"),
		previewTitle("七种 Kind（Size=md）"),
		kindGrid,
		clickedLabel,
		widget.NewSeparator(),
		previewTitle("五档 Size（xs / sm / md / touch / lg）"),
		container.NewHBox(sizeButtons...),
		widget.NewSeparator(),
		previewSurface(container.NewVBox(
			previewTitle("实时更新（SetText / SetDisabled）"),
			container.NewHBox(live, liveLabel),
			container.NewBorder(nil, nil, widget.NewLabel("Text  "), nil, textEntry),
			disabledCheck,
			previewNote("SetDisabled(true) 后点击被忽略且整体淡化；SetText 会重算 MinSize。Kind 支持 primary / ghost / danger / dangerGhost / block / top / reprint；Size 支持 xs / sm / md / touch / lg。"),
		)),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C20 CyIconButton ----------------

func buildC20Preview(pc *previewContext) fyne.CanvasObject {
	type kindSample struct {
		kind  string
		icon  string
		badge int
	}
	kindSamples := []kindSample{
		{"plain", "settings", -1},
		{"blue", "save", -1},
		{"red", "alert", -1},
		{"green", "check", -1},
		{"task", "tasks", 7},
		{"help", "help", -1},
		{"reprint", "reprint", -1},
		{"logout", "logout", -1},
	}

	kindLabel := widget.NewLabel("点击任意图标按钮查看 OnTapped 回调")
	kindLabel.Wrapping = fyne.TextWrapWord

	kindCells := make([]fyne.CanvasObject, 0, len(kindSamples))
	for _, s := range kindSamples {
		k := s.kind
		ic := s.icon
		badge := s.badge
		btn := ui.NewCyIconButton(ui.CyIconButtonOptions{
			Icon:      ic,
			Kind:      k,
			Size:      48,
			Badge:     badge,
			A11yLabel: "图标按钮 " + k,
			OnTapped: func() {
				kindLabel.SetText(fmt.Sprintf("OnTapped：Kind=%s · Icon=%s · Badge=%d", k, ic, badge))
			},
		})
		kindCells = append(kindCells, container.NewVBox(
			container.NewCenter(btn),
			widget.NewLabelWithStyle(k, fyne.TextAlignCenter, fyne.TextStyle{Monospace: true}),
		))
	}
	kindGrid := container.NewGridWrap(fyne.NewSize(110, 84), kindCells...)

	curKind := "plain"
	curIcon := "settings"
	curSelected := false
	curBadge := -1
	curDisabled := false
	tapCount := 0

	clickLabel := widget.NewLabel("live OnTapped：0 次")
	holder := container.NewStack()
	var live *ui.CyIconButton
	rebuildLive := func() {
		live = ui.NewCyIconButton(ui.CyIconButtonOptions{
			Icon:      curIcon,
			Kind:      curKind,
			Size:      56,
			Selected:  curSelected,
			Badge:     curBadge,
			Disabled:  curDisabled,
			A11yLabel: "实时预览图标按钮",
			OnTapped: func() {
				tapCount++
				clickLabel.SetText(fmt.Sprintf("live OnTapped：%d 次", tapCount))
			},
		})
		holder.Objects = []fyne.CanvasObject{container.NewCenter(live)}
		holder.Refresh()
	}

	kindSel := widget.NewSelect([]string{"plain", "blue", "red", "green", "task", "help", "reprint", "logout"}, nil)
	kindSel.SetSelected(curKind)
	kindSel.OnChanged = func(s string) {
		curKind = s
		rebuildLive()
	}

	iconSel := widget.NewSelect(previewIconNames, nil)
	iconSel.SetSelected(curIcon)
	iconSel.OnChanged = func(s string) {
		curIcon = s
		rebuildLive()
	}

	badgeSel := widget.NewSelect([]string{"-1", "0", "3", "12", "99"}, nil)
	badgeSel.SetSelected("-1")
	badgeSel.OnChanged = func(s string) {
		if s == "-1" {
			curBadge = -1
			rebuildLive()
			return
		}
		v, err := strconv.Atoi(s)
		if err != nil {
			return
		}
		curBadge = v
		rebuildLive()
	}

	selectedCheck := widget.NewCheck("Selected", nil)
	selectedCheck.SetChecked(false)
	selectedCheck.OnChanged = func(v bool) {
		curSelected = v
		rebuildLive()
	}

	disabledCheck := widget.NewCheck("Disabled", nil)
	disabledCheck.SetChecked(false)
	disabledCheck.OnChanged = func(v bool) {
		curDisabled = v
		rebuildLive()
	}

	rebuildLive()

	content := container.NewVBox(
		previewTitle("C20 CyIconButton 图标按钮（8 种 Kind）"),
		previewNote("plain / blue / red / green / task / help / reprint / logout 八种配色；无角标需显式传 Badge:-1（零值 0 会显示「0」角标），task 示例显示角标 7。"),
		kindGrid,
		kindLabel,
		widget.NewSeparator(),
		previewSurface(container.NewVBox(
			previewTitle("实时配置（无 setter，参数变化时重建实例）"),
			holder,
			clickLabel,
			container.NewHBox(widget.NewLabel("Kind"), kindSel, widget.NewLabel("Icon"), iconSel),
			container.NewHBox(widget.NewLabel("Badge（-1 隐藏）"), badgeSel, selectedCheck, disabledCheck),
			previewNote("Selected=true 时覆盖任意 Kind 为主色渐变底 + 白图标；Size 范围 36–56（默认 48）；Disabled 忽略点击并淡化。"),
		)),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C21 CyChipGroup ----------------

func buildC21Preview(pc *previewContext) fyne.CanvasObject {
	options := []ui.ChipOption{
		{Value: "all", Label: "全部"},
		{Value: "queued", Label: "待打印"},
		{Value: "running", Label: "打印中"},
		{Value: "done", Label: "已完成"},
		{Value: "blocked", Label: "已拦截"},
	}
	curValue := "all"
	sizeName := "sm"
	variant := "chip"
	wrap := false

	valueLabel := widget.NewLabel("")
	updateValue := func() {
		valueLabel.SetText("OnChanged 当前值：" + curValue)
	}

	holder := container.NewStack()
	rebuild := func() {
		group := ui.NewCyChipGroup(ui.CyChipGroupOptions{
			Options: options,
			Value:   curValue,
			Size:    sizeName,
			Variant: variant,
			Wrap:    wrap,
			OnChanged: func(v string) {
				curValue = v
				updateValue()
			},
		})
		holder.Objects = []fyne.CanvasObject{group}
		holder.Refresh()
		updateValue()
	}

	sizeSel := widget.NewSelect([]string{"sm", "md"}, nil)
	sizeSel.SetSelected("sm")
	sizeSel.OnChanged = func(s string) {
		sizeName = s
		rebuild()
	}

	variantSel := widget.NewSelect([]string{"chip", "outline"}, nil)
	variantSel.SetSelected("chip")
	variantSel.OnChanged = func(s string) {
		variant = s
		rebuild()
	}

	wrapCheck := widget.NewCheck("Wrap（换行）", nil)
	wrapCheck.SetChecked(false)
	wrapCheck.OnChanged = func(v bool) {
		wrap = v
		rebuild()
	}

	resetBtn := widget.NewButton("重置为「全部」（重建 Value）", func() {
		curValue = "all"
		rebuild()
	})

	rebuild()

	content := container.NewVBox(
		previewTitle("C21 CyChipGroup 单选筛选胶囊组"),
		previewSurface(container.NewVBox(
			container.NewHBox(widget.NewLabel("Size"), sizeSel, widget.NewLabel("Variant"), variantSel, wrapCheck, resetBtn),
			valueLabel,
			previewNote("点击胶囊由组件内部切换选中并回调 OnChanged；组件无 setter，程序化改值或切换 Size/Variant/Wrap 由控制器重建实例（此处下拉与重置按钮演示）。Size 支持 sm（36px） / md（44px），Variant 支持 chip / outline，Height 30–46、Gap 4–8 越界夹取。"),
		)),
		previewSurface(container.NewVBox(
			previewTitle("当前实例"),
			holder,
		)),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C22 CySegmentedTabs ----------------

func buildC22Preview(pc *previewContext) fyne.CanvasObject {
	items := []ui.TabItem{
		{Value: "tasks", Label: "打印任务"},
		{Value: "device", Label: "设备状态"},
		{Value: "logs", Label: "运行日志"},
		{Value: "settings", Label: "系统设置"},
	}
	curValue := "tasks"
	valueLabel := widget.NewLabel("")
	update := func() {
		valueLabel.SetText("当前激活值：" + curValue)
	}

	tabs := ui.NewCySegmentedTabs(ui.CySegmentedTabsOptions{
		Items:     items,
		Value:     curValue,
		MinHeight: 40,
		OnChanged: func(v string) {
			curValue = v
			update()
		},
	})
	update()

	setDeviceBtn := widget.NewButton("SetValue(\"device\")", func() {
		tabs.SetValue("device")
		curValue = "device"
		update()
	})
	setSettingsBtn := widget.NewButton("SetValue(\"settings\")", func() {
		tabs.SetValue("settings")
		curValue = "settings"
		update()
	})

	content := container.NewVBox(
		previewTitle("C22 CySegmentedTabs 分段标签页"),
		previewSurface(container.NewVBox(
			previewTitle("点击标签切换（触发 OnChanged）"),
			tabs,
			valueLabel,
			container.NewHBox(setDeviceBtn, setSettingsBtn),
			previewNote("灰底轨道 + 主色胶囊选中态；MinHeight 范围 36–44（默认 40）。SetValue 静默切换并重绘，不触发 OnChanged（上方按钮手动同步显示标签）。"),
		)),
		previewNote("Items 为空时渲染空容器不 panic；Value 不在 Items 中时回退首项并记录 [C22] 日志。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C23 CyOptionCardGroup ----------------

func buildC23Preview(pc *previewContext) fyne.CanvasObject {
	cards := []ui.OptionCard{
		{Value: "base", Label: "标准打印", Note: "适用于普通文档任务", CompactNote: "普通文档"},
		{Value: "secure", Label: "安全打印", Note: "需在终端输入取件码", CompactNote: "取件码"},
		{Value: "batch", Label: "批量队列", Note: "合并多份任务连续打印", CompactNote: "连续打印"},
		{Value: "cloud", Label: "云模板打印", Note: "二期迭代能力", Disabled: true, DisabledBadge: "二期迭代"},
	}

	curValue := "base"
	columns := 2
	compact := false
	valueLabel := widget.NewLabel("")
	update := func() {
		valueLabel.SetText("当前选中：" + curValue)
	}

	holder := container.NewStack()
	rebuild := func() {
		group := ui.NewCyOptionCardGroup(ui.CyOptionCardGroupOptions{
			Items:   cards,
			Value:   curValue,
			Columns: columns,
			Compact: compact,
			OnChanged: func(v string) {
				curValue = v
				update()
			},
		})
		holder.Objects = []fyne.CanvasObject{group}
		holder.Refresh()
		update()
	}

	colSel := widget.NewSelect([]string{"1", "2", "3"}, nil)
	colSel.SetSelected("2")
	colSel.OnChanged = func(s string) {
		v, err := strconv.Atoi(s)
		if err != nil {
			return
		}
		columns = v
		rebuild()
	}

	compactCheck := widget.NewCheck("Compact（紧凑样式）", nil)
	compactCheck.SetChecked(false)
	compactCheck.OnChanged = func(v bool) {
		compact = v
		rebuild()
	}

	rebuild()

	content := container.NewVBox(
		previewTitle("C23 CyOptionCardGroup 大选项卡组"),
		previewSurface(container.NewVBox(
			container.NewHBox(widget.NewLabel("Columns"), colSel, compactCheck),
			valueLabel,
			previewNote("卡片式单选：选中项显示「当前」徽标与主色描边；禁用卡片显示 DisabledBadge（默认「二期迭代」）。无 setter，Columns / Compact 变化或程序化改值由控制器重建实例（OnChanged 同步保留当前值）。"),
		)),
		previewSurface(container.NewVBox(
			previewTitle("当前实例"),
			holder,
		)),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C24 CyOptionButtonGroup ----------------

func buildC24Preview(pc *previewContext) fyne.CanvasObject {
	options := []ui.OptionItem{
		{Value: "recv", Label: "按接收时间", Icon: "clock", ActiveIcon: "clock"},
		{Value: "print", Label: "按打印时间", Icon: "printer", ActiveIcon: "printer"},
		{Value: "priority", Label: "按优先级", Icon: "top", ActiveIcon: "top"},
		{Value: "manual", Label: "手动排序", Icon: "settings", ActiveIcon: "check"},
	}

	curValue := "recv"
	columns := 0
	valueLabel := widget.NewLabel("")
	update := func() {
		valueLabel.SetText("当前选中：" + curValue)
	}

	holder := container.NewStack()
	rebuild := func() {
		group := ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
			Options:   options,
			Value:     curValue,
			Columns:   columns,
			MinHeight: 46,
			Gap:       8,
			OnChanged: func(v string) {
				curValue = v
				update()
			},
		})
		holder.Objects = []fyne.CanvasObject{group}
		holder.Refresh()
		update()
	}

	colSel := widget.NewSelect([]string{"单行（Columns=0）", "2 列", "3 列"}, nil)
	colSel.SetSelected("单行（Columns=0）")
	colSel.OnChanged = func(s string) {
		switch s {
		case "2 列":
			columns = 2
		case "3 列":
			columns = 3
		default:
			columns = 0
		}
		rebuild()
	}

	rebuild()

	content := container.NewVBox(
		previewTitle("C24 CyOptionButtonGroup 选项按钮组"),
		previewSurface(container.NewVBox(
			container.NewHBox(widget.NewLabel("Columns"), colSel),
			valueLabel,
			previewNote("等高按钮单选：未选（surface + borderStrong）与选中（primarySoft + primary 描边）两态，图标随选中切换为 ActiveIcon。Columns=0 为单行等宽，1–4 为网格；无 setter，布局变化或程序化改值由控制器重建实例。"),
		)),
		previewSurface(container.NewVBox(
			previewTitle("当前实例"),
			holder,
		)),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C25 CyInput ----------------

func buildC25Preview(pc *previewContext) fyne.CanvasObject {
	info := widget.NewLabel("编辑输入框或点击按钮查看 OnChanged / OnSubmitted / Validate / SetError 回调")
	info.Wrapping = fyne.TextWrapWord

	nameInput := ui.NewCyInput(ui.CyInputOptions{
		Key:         "taskName",
		Label:       "任务名称",
		Required:    true,
		Value:       "发货任务-A1024",
		Placeholder: "请输入任务名称",
		Kind:        "text",
		PrefixIcon:  "tasks",
		Help:        "用于在任务列表与日志中标识本次任务",
		OnChanged: func(v string) {
			info.SetText("OnChanged(taskName)：" + v)
		},
		OnSubmitted: func(v string) {
			info.SetText("OnSubmitted(taskName)：" + v)
		},
		ValidateFn: func(v string) error {
			if strings.TrimSpace(v) == "" {
				return fmt.Errorf("任务名称不能为空")
			}
			return nil
		},
	})

	copiesInput := ui.NewCyInput(ui.CyInputOptions{
		Key:         "copies",
		Label:       "打印份数",
		Value:       "3",
		Placeholder: "1–99",
		Kind:        "number",
		Min:         1,
		Max:         99,
		PrefixIcon:  "printer",
		Help:        "范围 1–99",
		OnChanged: func(v string) {
			info.SetText("OnChanged(copies)：" + v)
		},
		ValidateFn: func(v string) error {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || n < 1 || n > 99 {
				return fmt.Errorf("请输入 1–99 的整数")
			}
			return nil
		},
	})

	codeInput := ui.NewCyInput(ui.CyInputOptions{
		Key:         "pickupCode",
		Label:       "取件码",
		Required:    true,
		Placeholder: "请输入 6 位取件码",
		Kind:        "password",
		PrefixIcon:  "shield",
		Help:        "Password 仅隐藏显示，Value() 返回明文",
		ValidateFn: func(v string) error {
			if len(v) != 6 {
				return fmt.Errorf("取件码必须为 6 位")
			}
			return nil
		},
	})

	errorInput := ui.NewCyInput(ui.CyInputOptions{
		Key:        "printerAddr",
		Label:      "打印机地址",
		Value:      "192.168.1.100:9999",
		Kind:       "text",
		PrefixIcon: "link",
		Error:      "端口超出范围（示例错误态）",
		Help:       "错误文案会覆盖帮助行",
	})

	disabledInput := ui.NewCyInput(ui.CyInputOptions{
		Key:        "lockedKey",
		Label:      "设备密钥（Disabled）",
		Value:      "••••••••",
		PrefixIcon: "shield",
		Help:       "禁用态不可聚焦、不可编辑",
		Disabled:   true,
	})

	remarkInput := ui.NewCyInput(ui.CyInputOptions{
		Key:         "remark",
		Label:       "备注",
		Placeholder: "选填，例如纸张规格或特殊要求",
		Kind:        "text",
	})

	grid := container.NewGridWithColumns(2,
		nameInput, copiesInput,
		codeInput, errorInput,
		disabledInput, remarkInput,
	)

	validateBtn := widget.NewButton("校验（Validate）", func() {
		results := make([]string, 0, 3)
		check := func(label string, input *ui.CyInput) {
			if err := input.Validate(); err != nil {
				input.SetError(err.Error())
				results = append(results, label+"："+err.Error())
				return
			}
			input.ClearError()
			results = append(results, label+"：通过")
		}
		check("任务名称", nameInput)
		check("打印份数", copiesInput)
		check("取件码", codeInput)
		info.SetText("Validate → " + strings.Join(results, "；"))
	})

	setErrBtn := widget.NewButton("SetError（任务名称）", func() {
		nameInput.SetError("任务名称已存在，请更换")
		info.SetText("nameInput.SetError 已调用")
	})

	clearErrBtn := widget.NewButton("ClearError", func() {
		nameInput.ClearError()
		copiesInput.ClearError()
		codeInput.ClearError()
		info.SetText("ClearError：已清除任务名称 / 打印份数 / 取件码错误")
	})

	disableFlag := false
	disableBtn := widget.NewButton("切换 SetDisabled（打印份数）", func() {
		disableFlag = !disableFlag
		copiesInput.SetDisabled(disableFlag)
		info.SetText(fmt.Sprintf("copiesInput.SetDisabled(%v)", disableFlag))
	})

	setValueBtn := widget.NewButton("SetValue（任务名称）", func() {
		if nameInput.Value() == "发货任务-A1024" {
			nameInput.SetValue("发货任务-B2048")
		} else {
			nameInput.SetValue("发货任务-A1024")
		}
		info.SetText("SetValue 静默写入：" + nameInput.Value())
	})

	content := container.NewVBox(
		previewTitle("C25 CyInput 输入框（常态 / 聚焦 / 错误 / 禁用）"),
		previewSurface(grid),
		previewSurface(container.NewVBox(
			container.NewHBox(validateBtn, setErrBtn, clearErrBtn, disableBtn, setValueBtn),
			info,
			previewNote("Kind 支持 text / password / number（Min/Max 范围校验）；Required 与 ValidateFn 由 Validate 按规格顺序校验；SetError / ClearError 驱动错误态与边框；SetValue 静默写入不触发 OnChanged；SetDisabled 切换禁用态。"),
		)),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C26 CySelect ----------------

func buildC26Preview(pc *previewContext) fyne.CanvasObject {
	info := widget.NewLabel("选择下拉选项或点击按钮查看 OnChanged / SetError / FieldKey 回调")
	info.Wrapping = fyne.TextWrapWord

	sortSel := ui.NewCySelect(ui.CySelectOptions{
		Key:   "sort",
		Label: "排序方式",
		Options: []ui.SelectOption{
			{Value: "recv", Label: "按接收时间"},
			{Value: "print", Label: "按打印时间"},
			{Value: "priority", Label: "按优先级"},
		},
		Value: "recv",
		OnChanged: func(v string) {
			info.SetText("OnChanged(sort)：" + v)
		},
	})

	paperSel := ui.NewCySelect(ui.CySelectOptions{
		Key:         "paper",
		Label:       "纸张规格",
		Placeholder: "请选择纸张规格",
		Options: []ui.SelectOption{
			{Value: "a4", Label: "A4 · 210×297mm"},
			{Value: "a5", Label: "A5 · 148×210mm"},
			{Value: "b5", Label: "B5 · 176×250mm"},
		},
		Value: "a4",
		OnChanged: func(v string) {
			info.SetText("OnChanged(paper)：" + v)
		},
	})

	batchSel := ui.NewCySelect(ui.CySelectOptions{
		Key:   "batch",
		Label: "批处理模式",
		Options: []ui.SelectOption{
			{Value: "single", Label: "单任务"},
			{Value: "merge", Label: "合并连续打印"},
		},
		Value: "merge",
		OnChanged: func(v string) {
			info.SetText("OnChanged(batch)：" + v)
		},
	})

	lockedSel := ui.NewCySelect(ui.CySelectOptions{
		Key:      "locked",
		Label:    "禁用态（Disabled）",
		Options:  []ui.SelectOption{{Value: "x", Label: "不可更改"}},
		Value:    "x",
		Disabled: true,
	})

	grid := container.NewGridWithColumns(2, sortSel, paperSel, batchSel, lockedSel)

	setErrBtn := widget.NewButton("SetError（排序方式）", func() {
		sortSel.SetError("排序服务暂不可用，请稍后重试")
		info.SetText("sortSel.SetError 已调用")
	})
	clearErrBtn := widget.NewButton("ClearError", func() {
		sortSel.ClearError()
		info.SetText("sortSel.ClearError：已清除错误行")
	})
	fieldKeyBtn := widget.NewButton("读取 FieldKey", func() {
		info.SetText(fmt.Sprintf("FieldKey：sort=%q · paper=%q · batch=%q · locked=%q",
			sortSel.FieldKey(), paperSel.FieldKey(), batchSel.FieldKey(), lockedSel.FieldKey()))
	})

	content := container.NewVBox(
		previewTitle("C26 CySelect 下拉选择"),
		previewSurface(grid),
		previewSurface(container.NewVBox(
			container.NewHBox(setErrBtn, clearErrBtn, fieldKeyBtn),
			info,
			previewNote("CySelect 包装原生 widget.Select，显示文（Label）与业务值（Value）分离，OnChanged 回调业务值；实现 CyField：FieldKey / CanvasObject / Validate（恒 nil）/ SetError / ClearError。Disabled 禁用交互；MinHeight 范围 40–52（默认 46）。"),
		)),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C27 CySwitch ----------------

func buildC27Preview(pc *previewContext) fyne.CanvasObject {
	info := widget.NewLabel("点击开关查看 OnChanged 回调")
	info.Wrapping = fyne.TextWrapWord

	silentFlag := true
	autoSync := ui.NewCySwitch(ui.CySwitchOptions{
		Key:     "autoSync",
		Checked: true,
		Label:   "自动同步任务地址",
		Animate: true,
		OnChanged: func(checked bool) {
			silentFlag = checked
			info.SetText(fmt.Sprintf("OnChanged(autoSync)：%v", checked))
		},
	})

	autoPrint := ui.NewCySwitch(ui.CySwitchOptions{
		Key:     "autoPrint",
		Checked: false,
		Label:   "无人值守自动打印",
		OnChanged: func(checked bool) {
			info.SetText(fmt.Sprintf("OnChanged(autoPrint)：%v", checked))
		},
	})

	wideSwitch := ui.NewCySwitch(ui.CySwitchOptions{
		Key:         "wide",
		Checked:     true,
		Label:       "自定义轨道 60×32（TrackWidth / TrackHeight）",
		TrackWidth:  60,
		TrackHeight: 32,
		OnChanged: func(checked bool) {
			info.SetText(fmt.Sprintf("OnChanged(wide)：%v", checked))
		},
	})

	disabledSwitch := ui.NewCySwitch(ui.CySwitchOptions{
		Key:      "locked",
		Checked:  true,
		Label:    "禁用态（Disabled）",
		Disabled: true,
	})

	silentBtn := widget.NewButton("SetChecked 切换（静默）", func() {
		silentFlag = !silentFlag
		autoSync.SetChecked(silentFlag)
		info.SetText(fmt.Sprintf("autoSync.SetChecked(%v)：静默更新，不触发 OnChanged", silentFlag))
	})

	content := container.NewVBox(
		previewTitle("C27 CySwitch 开关"),
		previewSurface(container.NewVBox(
			autoSync,
			autoPrint,
			wideSwitch,
			disabledSwitch,
			widget.NewSeparator(),
			container.NewHBox(silentBtn),
			info,
			previewNote("整行（轨道 + 说明文）可点击；Animate=true 时点击播放 180ms 滑块位移动画；SetChecked 静默设置且不触发 OnChanged（按钮演示）。TrackWidth 40–60（默认 46）、TrackHeight 22–32（默认 26）；Disabled 不响应点击。实现 CyField（Validate 恒 nil，SetError/ClearError 无操作）。"),
		)),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C28 CyDateTrigger ----------------

func buildC28Preview(pc *previewContext) fyne.CanvasObject {
	tapCount := 0
	dateValue := "2026-12-18"

	info := widget.NewLabel("")
	info.Wrapping = fyne.TextWrapWord

	var trigger *ui.CyDateTrigger
	update := func() {
		info.SetText(fmt.Sprintf("OnTapped 次数=%d · 当前 Value=%q · AccessibilityLabel=%q",
			tapCount, dateValue, trigger.AccessibilityLabel()))
	}

	trigger = ui.NewCyDateTrigger(ui.CyDateTriggerOptions{
		Value:       dateValue,
		Placeholder: "选择发货日期",
		Size:        "md",
		Width:       260,
		OnTapped: func() {
			tapCount++
			if dateValue == "2026-12-18" {
				dateValue = ""
			} else {
				dateValue = "2026-12-18"
			}
			trigger.SetValue(dateValue)
			update()
		},
	})
	update()

	resetBtn := widget.NewButton("SetValue(\"2026-12-18\")", func() {
		dateValue = "2026-12-18"
		trigger.SetValue(dateValue)
		update()
	})

	staticSM := ui.NewCyDateTrigger(ui.CyDateTriggerOptions{
		Value:       "2026-12-18",
		Placeholder: "选择日期",
		Size:        "sm",
		Width:       200,
	})
	staticXS := ui.NewCyDateTrigger(ui.CyDateTriggerOptions{
		Value:       "",
		Placeholder: "未选择日期（Placeholder）",
		Size:        "xs",
		Width:       200,
	})

	content := container.NewVBox(
		previewTitle("C28 CyDateTrigger 日期触发器"),
		previewSurface(container.NewVBox(
			container.NewHBox(trigger, resetBtn),
			info,
			previewNote("只读日期显示框 + 日历图标 + 下拉箭头；点击只发出 OnTapped，不改变自身状态，需控制器调用 SetValue(YYYY-MM-DD 或空串)。示例固定日期 2026-12-18。"),
		)),
		previewTitle("尺寸变体（sm / xs）"),
		previewSurface(container.NewVBox(
			widget.NewLabel("sm（Width=200，有值态）"),
			staticSM,
			widget.NewLabel("xs（Width=200，Placeholder 空值态）"),
			staticXS,
			previewNote("Size 支持 md / sm / xs；Width<=0 时按内容最小宽。AccessibilityRole 为按钮，读屏语义 = Placeholder + 当前 Value（或「未选择」）。"),
		)),
		previewNote("典型组合：点击 C28 → 打开 C34 CyCalendarPicker 弹层 → OnSelect(date) 后再调用 C28.SetValue(date)。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C29 CyForm ----------------

func buildC29Preview(pc *previewContext) fyne.CanvasObject {
	nameInput := ui.NewCyInput(ui.CyInputOptions{
		Key:         "taskName",
		Label:       "任务名称",
		Required:    true,
		Value:       "发货任务-A1024",
		Placeholder: "请输入任务名称",
		PrefixIcon:  "tasks",
		Help:        "必填",
		ValidateFn: func(v string) error {
			if strings.TrimSpace(v) == "" {
				return fmt.Errorf("任务名称不能为空")
			}
			return nil
		},
	})

	copiesInput := ui.NewCyInput(ui.CyInputOptions{
		Key:        "copies",
		Label:      "打印份数",
		Kind:       "number",
		Value:      "2",
		Min:        1,
		Max:        99,
		PrefixIcon: "printer",
		Help:       "范围 1–99",
		ValidateFn: func(v string) error {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || n < 1 || n > 99 {
				return fmt.Errorf("请输入 1–99 的整数")
			}
			return nil
		},
	})

	codeInput := ui.NewCyInput(ui.CyInputOptions{
		Key:         "pickupCode",
		Label:       "取件码",
		Required:    true,
		Placeholder: "6 位取件码",
		PrefixIcon:  "shield",
		Help:        "必填，长度 6",
		ValidateFn: func(v string) error {
			if len(v) != 6 {
				return fmt.Errorf("取件码必须为 6 位")
			}
			return nil
		},
	})

	printerSel := ui.NewCySelect(ui.CySelectOptions{
		Key:   "printer",
		Label: "目标打印机",
		Options: []ui.SelectOption{
			{Value: "p1", Label: "一号机 · 车间"},
			{Value: "p2", Label: "二号机 · 仓库"},
		},
		Value: "p1",
		OnChanged: func(v string) {
			_ = v
		},
	})

	startSwitch := ui.NewCySwitch(ui.CySwitchOptions{
		Key:     "autoStart",
		Checked: true,
		Label:   "提交后立即开始打印",
	})

	resultLabel := widget.NewLabel("点击「提交表单」：空取件码将触发字段错误与错误汇总。")
	resultLabel.Wrapping = fyne.TextWrapWord

	var form *ui.CyForm

	submitBtn := ui.NewCyButton(ui.CyButtonOptions{
		Text: "提交表单",
		Icon: "check",
		Kind: "primary",
		Size: "md",
		OnTapped: func() {
			if form.Validate() {
				resultLabel.SetText("Validate：全部通过，调用 Submit()")
				form.Submit()
				return
			}
			resultLabel.SetText("Validate：存在错误，已写入各字段与错误汇总")
		},
	})
	clearBtn := ui.NewCyButton(ui.CyButtonOptions{
		Text: "清除错误",
		Icon: "x",
		Kind: "ghost",
		Size: "md",
		OnTapped: func() {
			form.ClearErrors()
			resultLabel.SetText("ClearErrors：已清除全部字段错误与错误汇总")
		},
	})
	resetBtn := ui.NewCyButton(ui.CyButtonOptions{
		Text: "重置字段",
		Icon: "refresh",
		Kind: "ghost",
		Size: "md",
		OnTapped: func() {
			nameInput.SetValue("发货任务-A1024")
			codeInput.SetValue("")
			copiesInput.SetValue("2")
			form.ClearErrors()
			resultLabel.SetText("已重置字段并清除错误（SetValue 不触发 OnChanged）")
		},
	})

	form = ui.NewCyForm(ui.CyFormOptions{
		Fields: []ui.FormField{
			{Field: nameInput, Wide: false},
			{Field: copiesInput, Wide: false},
			{Field: codeInput, Wide: false},
			{Field: printerSel, Wide: false},
			{Field: startSwitch, Wide: true},
		},
		Columns:          2,
		ColumnGap:        14,
		RowGap:           14,
		Actions:          []fyne.CanvasObject{resetBtn, clearBtn, submitBtn},
		ActionsAlign:     "end",
		Padding:          [4]float32{12, 14, 12, 14},
		ShowErrorSummary: true,
		OnSubmit: func() {
			resultLabel.SetText(fmt.Sprintf("OnSubmit：任务「%s」已提交 · 取件码=%s · 份数=%s",
				nameInput.Value(), codeInput.Value(), copiesInput.Value()))
		},
	})

	content := container.NewVBox(
		previewTitle("C29 CyForm 表单容器"),
		previewSurface(form),
		previewSurface(container.NewVBox(
			widget.NewLabelWithStyle("提交结果", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			resultLabel,
		)),
		previewNote("CyForm 仅依赖 CyField 接口编排字段：跨列网格（Columns 1–3，Wide 跨全行）、校验编排（逐字段 SetError 记录首个错误）、ShowErrorSummary 错误汇总、底部动作栏（ActionsAlign start / end / between）与 OnSubmit（仅 Validate 全部通过时触发）。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C30 CyOverlayHost ----------------

func buildC30Preview(pc *previewContext) fyne.CanvasObject {
	host := ui.NewCyOverlayHost(ui.CyOverlayHostOptions{
		MaxWidthRatio:  0.94,
		MaxHeightRatio: 0.94,
	})

	stateLabel := widget.NewLabel("")
	stateLabel.Wrapping = fyne.TextWrapWord
	updateState := func() {
		stateLabel.SetText(fmt.Sprintf("Count()=%d · IsOpen(\"confirm\")=%v · IsOpen(\"choice\")=%v · IsOpen(\"help\")=%v",
			host.Count(), host.IsOpen("confirm"), host.IsOpen("choice"), host.IsOpen("help")))
	}

	openConfirm := func() {
		dialog := ui.NewCyConfirmDialog(ui.CyConfirmDialogOptions{
			Icon:         "alert",
			IconTone:     "danger",
			Title:        "确认拦截该打印任务？",
			Message:      "拦截后任务会移入「已拦截」记录并停止打印。",
			ConfirmText:  "确认拦截",
			ConfirmKind:  "danger",
			CancelText:   "取消",
			ShowConfirm:  true,
			Width:        480,
			Padding:      24,
			MaskClosable: true,
			OnConfirm: func() {
				host.Remove("confirm")
				updateState()
			},
			OnCancel: func() {
				host.Remove("confirm")
				updateState()
			},
		})
		host.Show(ui.OverlayLayer{
			ID:           "confirm",
			Z:            ui.ZModalConfirm,
			Mask:         true,
			MaskClosable: true,
			Content:      dialog,
			OnDismiss: func() {
				host.Remove("confirm")
				updateState()
			},
		})
		updateState()
	}

	openChoice := func() {
		dialog := ui.NewCyChoiceDialog(ui.CyChoiceOptions{
			Title:       "选择排序方式",
			Description: "点选后由控制器处理 OnPick；组件不会自动关闭弹层。",
			Icon:        "calendar",
			Options: []ui.ChoiceOption{
				{Value: "recv", Label: "按接收时间（最新在前）"},
				{Value: "print", Label: "按打印时间（最早在前）"},
				{Value: "priority", Label: "按优先级（优先置顶）"},
			},
			Value:   "recv",
			Width:   420,
			Padding: 24,
			OnPick: func(v string) {
				stateLabel.SetText("OnPick：" + v)
				host.Remove("choice")
				updateState()
			},
			OnClose: func() {
				host.Remove("choice")
				updateState()
			},
		})
		host.Show(ui.OverlayLayer{
			ID:           "choice",
			Z:            ui.ZDialog,
			Mask:         true,
			MaskClosable: true,
			Content:      dialog,
			OnDismiss: func() {
				host.Remove("choice")
				updateState()
			},
		})
		updateState()
	}

	openHelp := func() {
		footer := container.NewHBox(widget.NewButton("知道了", func() {
			host.Remove("help")
			updateState()
		}))
		dialog := ui.NewCyDialog(ui.CyDialogOptions{
			Title:          "快捷键帮助",
			Subtitle:       "无遮罩层示例（Mask=false · ZHelp=300）",
			Width:          440,
			HeaderGradient: true,
			ShowHeader:     true,
			ShowClose:      true,
			CloseEnabled:   true,
			MaskClosable:   false,
			BodyScroll:     true,
			BodyPadding:    [4]float32{14, 18, 14, 18},
			Body: container.NewVBox(
				widget.NewLabel("F1 打开帮助；F5 重新同步任务。"),
				widget.NewLabel("无遮罩层仍由宿主居中呈现；可按标题栏关闭按钮或底部按钮移除。"),
			),
			Footer:      footer,
			FooterAlign: "end",
			OnClose: func() {
				host.Remove("help")
				updateState()
			},
		})
		host.Show(ui.OverlayLayer{
			ID:      "help",
			Z:       ui.ZHelp,
			Mask:    false,
			Content: dialog,
			OnDismiss: func() {
				host.Remove("help")
				updateState()
			},
		})
		updateState()
	}

	confirmBtn := widget.NewButton("显示确认弹窗（ZModalConfirm + Mask）", openConfirm)
	choiceBtn := widget.NewButton("显示选择弹窗（ZDialog + Mask）", openChoice)
	helpBtn := widget.NewButton("显示帮助（ZHelp · 无遮罩）", openHelp)
	clearBtn := widget.NewButton("清空全部（Clear）", func() {
		host.Clear()
		updateState()
	})

	controls := previewSurface(container.NewVBox(
		container.NewHBox(confirmBtn, choiceBtn),
		container.NewHBox(helpBtn, clearBtn),
		stateLabel,
		previewNote("C30 未导出画布挂载方法（viewObject 包内私有），因此本预览按真实装配方式通过 C03 CyKioskShell 的 OverlayHost 字段挂载宿主视图。"),
	))

	page := ui.NewCyCard(ui.CyCardOptions{
		Title:         "C30 CyOverlayHost 弹层宿主",
		Subtitle:      "通过 C03 CyKioskShell OverlayHost 字段挂载",
		Icon:          "box",
		BodyMinHeight: 120,
		Body: container.NewVBox(
			widget.NewLabel("点击上方按钮调用 host.Show(OverlayLayer{...}) 叠加弹层。"),
			widget.NewLabel("层按 Z 升序渲染（同 Z 后加入者在上）；同 ID 覆盖；Remove / RemovePrefix / Clear 管理。"),
			widget.NewLabel("遮罩层设置 Mask=true、MaskClosable=true；点击遮罩触发 OnDismiss，由控制器 Remove。"),
			previewNote("Z 常量：ZToast=150、ZModalConfirm=200、ZDialog=210、ZCheckDetail=230、ZLinkAlert=240、ZCalendar=260、ZHelp=300。"),
		),
	})

	shell := ui.NewCyKioskShell(ui.CyKioskShellOptions{
		TopBar: ui.NewCyTopBar(ui.CyTopBarOptions{
			BrandName:  "创盈云枢",
			BrandSub:   "云印控制台",
			AutoRun:    true,
			LastAutoAt: "10:00:00",
			ActiveView: "device",
			NavBadge:   2,
		}),
		Content:     page,
		OverlayHost: host,
		ShowLogin:   false,
		PageScroll:  false,
		Padding:     ui.CyInsets{Top: 12, Right: 14, Bottom: 14, Left: 14},
	})

	updateState()
	return container.NewBorder(controls, nil, nil, nil, shell)
}

// ---------------- C31 CyDialog ----------------

func buildC31Preview(pc *previewContext) fyne.CanvasObject {
	closeCount := 0
	closeLabel := widget.NewLabel("OnClose 调用次数：0")
	closeLabel.Wrapping = fyne.TextWrapWord

	titleEntry := widget.NewEntry()
	titleEntry.SetText("编辑打印机配置")
	subtitleEntry := widget.NewEntry()
	subtitleEntry.SetText("C31 通用对话框 · 头/体/脚三段式")

	bodyA := container.NewVBox(
		widget.NewLabel("对话框主体支持任意 fyne.CanvasObject，超出高度时在内部滚动。"),
		previewNote("BodyScroll=true 时主体内容位于垂直 Scroll 内；BodyPadding 为上/右/下/左四值（0–24）。"),
	)
	bodyB := container.NewVBox(
		widget.NewLabel("已替换为第二组主体内容（SetBody）。"),
		previewNote("再次点击「切换 Body（SetBody）」可切回第一组内容。"),
	)
	bodyIndex := 0

	var dialog *ui.CyDialog

	cancelBtn := ui.NewCyButton(ui.CyButtonOptions{
		Text: "取消",
		Kind: "ghost",
		Size: "sm",
		OnTapped: func() {
			if dialog != nil {
				dialog.Close()
			}
		},
	})
	saveBtn := ui.NewCyButton(ui.CyButtonOptions{
		Text: "保存",
		Icon: "save",
		Kind: "primary",
		Size: "sm",
		OnTapped: func() {
			if dialog != nil {
				dialog.Close()
			}
		},
	})
	footer := container.NewHBox(cancelBtn, saveBtn)

	dialog = ui.NewCyDialog(ui.CyDialogOptions{
		Title:          "编辑打印机配置",
		Subtitle:       "C31 通用对话框 · 头/体/脚三段式",
		Width:          520,
		HeaderGradient: true,
		ShowHeader:     true,
		ShowClose:      true,
		CloseEnabled:   true,
		MaskClosable:   true,
		Body:           bodyA,
		BodyScroll:     true,
		BodyPadding:    [4]float32{16, 20, 16, 20},
		Footer:         footer,
		FooterAlign:    "end",
		OnClose: func() {
			closeCount++
			closeLabel.SetText(fmt.Sprintf("OnClose 调用次数：%d", closeCount))
		},
	})

	titleEntry.OnChanged = func(s string) {
		dialog.SetTitle(s)
	}
	subtitleEntry.OnChanged = func(s string) {
		dialog.SetSubtitle(s)
	}

	toggleBodyBtn := widget.NewButton("切换 Body（SetBody）", func() {
		if bodyIndex == 0 {
			bodyIndex = 1
			dialog.SetBody(bodyB)
			return
		}
		bodyIndex = 0
		dialog.SetBody(bodyA)
	})
	closeBtn := widget.NewButton("调用 Close()", func() {
		dialog.Close()
	})

	controls := previewSurface(container.NewVBox(
		container.NewBorder(nil, nil, widget.NewLabel("SetTitle  "), nil, titleEntry),
		container.NewBorder(nil, nil, widget.NewLabel("SetSubtitle  "), nil, subtitleEntry),
		container.NewHBox(toggleBodyBtn, closeBtn, closeLabel),
		previewNote("HeaderGradient / ShowHeader / ShowClose / CloseEnabled / MaskClosable / BodyScroll 在 Go 中按字面值生效（此处显式传 true）；Close() 仅在 CloseEnabled=true 时触发 OnClose，组件不自行从宿主卸载。"),
	))

	bg := canvas.NewRectangle(ui.TokenColor(ui.Bg))
	bg.SetMinSize(fyne.NewSize(0, 360))
	stage := container.NewStack(bg, container.NewCenter(dialog))

	content := container.NewVBox(
		previewTitle("C31 CyDialog 通用对话框"),
		controls,
		previewTitle("弹层外观（居中展示）"),
		stage,
		previewNote("头（标题 + 副标题 + 关闭按钮）— 体（可滚动内容）— 脚（动作区，FooterAlign 支持 end / between）。组件不负责显示/隐藏，由 C30 CyOverlayHost 增删层控制。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C32 CyConfirmDialog ----------------

func buildC32Preview(pc *previewContext) fyne.CanvasObject {
	presets := []string{"二次确认（危险操作）", "通知弹窗（单按钮）"}
	presetIdx := 0

	resultLabel := widget.NewLabel("点击弹窗按钮查看 OnConfirm / OnCancel 回调")
	resultLabel.Wrapping = fyne.TextWrapWord

	holder := container.NewStack()

	rebuild := func() {
		var dlg *ui.CyConfirmDialog
		if presetIdx == 0 {
			dlg = ui.NewCyConfirmDialog(ui.CyConfirmDialogOptions{
				Icon:      "alert",
				IconTone:  "danger",
				Title:     "确认拦截该打印任务？",
				Intro:     "即将拦截 {b}任务 #A1024{/b}，请确认操作影响。",
				IntroTone: "danger",
				Message:   "拦截后该任务将从打印队列移入「已拦截」记录并停止打印，可在随后提示条中撤销。",
				Rows: []ui.KVRow{
					{Label: "任务编号", Value: "A1024", Mono: true},
					{Label: "客户", Value: "广州华辰物流"},
					{Label: "优先级", Value: "优先"},
				},
				Tip:          "拦截后已消耗的纸张计数不会回退。",
				TipTone:      "warn",
				ConfirmText:  "确认拦截",
				ConfirmKind:  "danger",
				ShowConfirm:  true,
				CancelText:   "取消",
				Width:        520,
				Padding:      28,
				MaskClosable: true,
				OnConfirm: func() {
					resultLabel.SetText("OnConfirm：已确认拦截（组件不自行关闭弹层）")
				},
				OnCancel: func() {
					resultLabel.SetText("OnCancel：已取消（组件不自行关闭弹层）")
				},
			})
		} else {
			dlg = ui.NewCyConfirmDialog(ui.CyConfirmDialogOptions{
				Icon:         "check",
				IconTone:     "success",
				Title:        "任务已提交打印",
				Intro:        "任务 {b}#A1024{/b} 已进入打印队列",
				IntroTone:    "success",
				Message:      "可在「当前正在执行」中查看实时进度。",
				Tip:          "预计 2 分钟内完成。",
				TipTone:      "info",
				ConfirmText:  "知道了",
				ConfirmKind:  "primary",
				ShowConfirm:  false,
				CancelText:   "知道了",
				Width:        520,
				Padding:      28,
				MaskClosable: false,
				OnConfirm: func() {
					resultLabel.SetText("OnConfirm：通知态回调")
				},
				OnCancel: func() {
					resultLabel.SetText("OnCancel：通知态单按钮（知道了）")
				},
			})
		}
		bg := canvas.NewRectangle(ui.TokenColor(ui.Bg))
		bg.SetMinSize(fyne.NewSize(0, 420))
		holder.Objects = []fyne.CanvasObject{container.NewStack(bg, container.NewCenter(dlg))}
		holder.Refresh()
	}

	presetSel := widget.NewSelect(presets, nil)
	presetSel.SetSelected(presets[0])
	presetSel.OnChanged = func(s string) {
		if s == presets[1] {
			presetIdx = 1
		} else {
			presetIdx = 0
		}
		resultLabel.SetText("已重建弹窗实例；点击按钮查看回调")
		rebuild()
	}

	rebuild()

	controls := previewSurface(container.NewVBox(
		container.NewHBox(widget.NewLabel("预设"), presetSel),
		resultLabel,
		previewNote("C32 无内部状态与 setter，不自行关闭；交互只通过 OnConfirm / OnCancel 向外抛出。二次确认态为「取消 + 确认」双按钮（ConfirmKind primary / danger），通知态 ShowConfirm=false 时仅显示单个主按钮样式按钮（文案取 CancelText，回调 OnCancel）。IconTone 只接受 danger / primary / success；IntroTone 接受 default / danger / success；TipTone 接受 info / warn。"),
	))

	content := container.NewVBox(
		previewTitle("C32 CyConfirmDialog 二次确认 / 通知弹窗"),
		controls,
		holder,
		previewNote("弹窗天然宽度 480–640（默认 520），Padding 20–32（默认 28）；支持 KVRow 键值清单、富文本 Intro/Message（{b}…{/b}、{br}）与单条 Tip。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C33 CyChoiceDialog ----------------

func buildC33Preview(pc *previewContext) fyne.CanvasObject {
	resultLabel := widget.NewLabel("点击选项或关闭按钮查看 OnPick / OnClose（组件不会自动关闭弹层）")
	resultLabel.Wrapping = fyne.TextWrapWord

	dialog := ui.NewCyChoiceDialog(ui.CyChoiceOptions{
		Title:       "选择排序方式",
		Description: "当前列表支持按接收时间、打印时间或优先级排序；点选后由控制器处理并关闭弹层。",
		Icon:        "calendar",
		Options: []ui.ChoiceOption{
			{Value: "recv", Label: "按接收时间（最新在前）"},
			{Value: "print", Label: "按打印时间（最早在前）"},
			{Value: "priority", Label: "按优先级（优先任务置顶）"},
		},
		Value:   "recv",
		Width:   460,
		Padding: 24,
		OnPick: func(v string) {
			resultLabel.SetText("OnPick：" + v + "（组件保持打开，选中高亮仍为初始 Value）")
		},
		OnClose: func() {
			resultLabel.SetText("OnClose：点击了底部「关闭」")
		},
	})

	bg := canvas.NewRectangle(ui.TokenColor(ui.Bg))
	bg.SetMinSize(fyne.NewSize(0, 400))
	stage := container.NewStack(bg, container.NewCenter(dialog))

	content := container.NewVBox(
		previewTitle("C33 CyChoiceDialog 选项选择弹窗"),
		previewSurface(resultLabel),
		stage,
		previewNote("图标块 + 标题 + 说明 + 大号纵向选项列表（当前项高亮并带「当前选中」徽标）+ 底部「关闭」。点击任意选项（含已选中项）都回调 OnPick(value)，点击「关闭」回调 OnClose；组件不自动关闭，由宿主移除层。无 setter，Value 决定静态高亮；Width 380–600（默认 460），Padding 20–28（默认 24）。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C34 CyCalendarPicker ----------------

func buildC34Preview(pc *previewContext) fyne.CanvasObject {
	info := widget.NewLabel("OnSelect / OnClear / OnClose 回调将显示在这里")
	info.Wrapping = fyne.TextWrapWord

	cal := ui.NewCyCalendarPicker(ui.CyCalendarOptions{
		Title:     "选择发货日期",
		Subtitle:  "点击日期选择，支持跨月翻页（固定示例：2026-12-18）",
		Value:     "2026-12-18",
		Today:     "2026-12-18",
		Clearable: true,
		Width:     440,
		OnSelect: func(date string) {
			info.SetText("OnSelect：" + date)
		},
		OnClear: func() {
			info.SetText("OnClear：已请求清空（组件不自行改值，由宿主重建或更新 Value）")
		},
		OnClose: func() {
			info.SetText("OnClose：点击了关闭按钮")
		},
	})

	resetViewBtn := widget.NewButton("SetView(2026, 11)", func() {
		cal.SetView(2026, 11)
		info.SetText("SetView(2026, 11)：已切换到 2026 年 12 月（month 为 0 基）")
	})

	controls := previewSurface(container.NewVBox(
		container.NewHBox(resetViewBtn),
		info,
		previewNote("固定示例日期：Today=2026-12-18、Value=2026-12-18；Clearable=true 时底栏显示「今天 / 清空 / 关闭」。顶部左右箭头按月翻页；SetView(year, month) 可程序化切换展示月份（不改变选中值）。"),
	))

	bg := canvas.NewRectangle(ui.TokenColor(ui.Bg))
	bg.SetMinSize(fyne.NewSize(0, 520))
	stage := container.NewStack(bg, container.NewCenter(cal))

	content := container.NewVBox(
		previewTitle("C34 CyCalendarPicker 触摸日历弹层"),
		controls,
		stage,
		previewNote("月份导航 + 周一起始星期头 + 42 格日期网格（跨月置灰、今天浅蓝底、选中主色底）+ 底栏行动作；Width 380–480（默认 440）。点击日期只回调 OnSelect，组件不负责关闭自身。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}

// ---------------- C35 CyToastHost ----------------

func buildC35Preview(pc *previewContext) fyne.CanvasObject {
	host := ui.NewCyToastHost(ui.CyToastHostOptions{
		Width:           340,
		Top:             16,
		Right:           16,
		Gap:             10,
		DefaultDuration: 6000,
		ActionDuration:  8000,
		MaxVisible:      4,
	})

	actionLabel := widget.NewLabel("最近动作 / 回调将显示在这里")
	actionLabel.Wrapping = fyne.TextWrapWord

	successBtn := widget.NewButton("成功 Toast", func() {
		host.Show(ui.Toast{
			Type:     "success",
			Title:    "设置已保存",
			Desc:     "云平台地址与端口已更新。",
			Duration: 6000,
		})
		actionLabel.SetText("已 Show：成功 Toast（Duration=6000ms）")
	})

	warnBtn := widget.NewButton("警告 Toast（带动作）", func() {
		host.Show(ui.Toast{
			Type:  "warn",
			Title: "任务已拦截",
			Desc:  "任务 #A1024 已移入「已拦截」记录。",
			Action: &ui.ToastAction{
				Label: "撤销",
				OnTapped: func() {
					actionLabel.SetText("ToastAction.OnTapped：撤销拦截")
				},
			},
			Duration: 8000,
		})
		actionLabel.SetText("已 Show：警告 Toast（含 ToastAction，Duration=8000ms）")
	})

	errorBtn := widget.NewButton("错误 Toast", func() {
		host.Show(ui.Toast{
			Type:     "error",
			Title:    "打印失败",
			Desc:     "一号机缺纸，请检查纸盒。",
			Duration: 6000,
		})
		actionLabel.SetText("已 Show：错误 Toast（Duration=6000ms）")
	})

	infoBtn := widget.NewButton("信息 Toast", func() {
		host.Show(ui.Toast{
			Type:     "info",
			Title:    "正在同步任务",
			Desc:     "已向云平台拉取最新队列。",
			Duration: 6000,
		})
		actionLabel.SetText("已 Show：信息 Toast（Duration=6000ms）")
	})

	clearBtn := widget.NewButton("清除全部（Clear）", func() {
		host.Clear()
		actionLabel.SetText("Clear：已移除全部 Toast 并停止定时器")
	})

	host.Show(ui.Toast{
		ID:       "demo-init",
		Type:     "info",
		Title:    "Toast 宿主已就绪",
		Desc:     "点击上方按钮追加提示，或点击卡片右上角关闭。",
		Duration: 6000,
	})
	actionLabel.SetText("已 Show 初始信息 Toast（ID=demo-init，6000ms 后自动消失）")

	controls := previewSurface(container.NewVBox(
		container.NewHBox(successBtn, warnBtn, errorBtn, infoBtn, clearBtn),
		actionLabel,
		previewNote("C35 通过导出方法 View() 取得内部视图并挂载到 C30 OverlayLayer.Content（Z=ZToast）；右上角堆叠、最多 MaxVisible 条（1–8，默认 5）、按 Duration 自动消失；Show / Dismiss(id) / Clear / Count 管理。"),
	))

	bg := canvas.NewRectangle(ui.TokenColor(ui.Surface2))
	bg.SetMinSize(fyne.NewSize(0, 460))
	stage := container.NewStack(bg, host.View())

	content := container.NewVBox(
		previewTitle("C35 CyToastHost Toast 提示宿主"),
		controls,
		previewTitle("Toast 堆叠区（host.View() 挂载于 Surface2 区域）"),
		stage,
		previewNote("卡片顶部右侧堆叠：类型色条（success / warn / error / info）+ 图标 + 标题 + 说明（可选行动作 + 关闭按钮）；宿主自身不绘制底板，右上布局按 Width / Top / Right / Gap 定位。"),
	)
	return container.NewVScroll(container.NewPadded(content))
}
