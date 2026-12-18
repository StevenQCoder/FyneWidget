package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/StevenQCoder/FyneWidget/ui"
)

// previewBTextLabel 返回可换行的普通文本标签，避免窄卡片中标签撑大最小宽度。
func previewBTextLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

// previewBHeading 返回加粗小标题。
func previewBHeading(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

// previewBStatusTag 构造状态标签；label 非空时覆盖默认文案，mini 为紧凑尺寸。
func previewBStatusTag(status, label string, mini bool) *ui.CyStatusTag {
	tag := ui.NewCyStatusTag(status)
	if label != "" {
		tag.SetLabel(label)
	}
	if mini {
		tag.SetSize("mini")
	}
	return tag
}

// previewBModalStage 模拟遮罩宿主：底色 + mask 遮罩 + 内边距中的弹层内容。
func previewBModalStage(content fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(
		canvas.NewRectangle(ui.TokenColor(ui.Bg)),
		canvas.NewRectangle(ui.TokenColor(ui.Mask)),
		container.NewPadded(content),
	)
}

// previewBDescGrid 构造 C12 键值网格示例。
func previewBDescGrid(columns int, style, size string, items ...ui.DescItem) *ui.CyDescriptionGrid {
	return ui.NewCyDescriptionGrid(ui.CyDescriptionGridOptions{
		Columns: columns,
		Style:   style,
		Size:    size,
		Items:   items,
	})
}

// previewBDescList 构造 C13 键值行列表示例。
func previewBDescList(variant string, rows ...ui.KVRow) *ui.CyDescriptionList {
	return ui.NewCyDescriptionList(ui.CyDescriptionListOptions{
		Variant:  variant,
		Dividers: true,
		Rows:     rows,
	})
}

// previewBConfigBlock 构造运行与接收配置块（B02 右栏与 B05 运行卡共用）。
func previewBConfigBlock(onChange func(text string)) fyne.CanvasObject {
	notify := func(text string) {
		if onChange != nil {
			onChange(text)
		}
	}
	protocol := ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
		Value: "sse",
		Options: []ui.OptionItem{
			{Value: "sse", Label: "SSE（默认）", Icon: "link", ActiveIcon: "check"},
			{Value: "rabbitmq", Label: "RabbitMQ · 二期迭代", Icon: "block"},
			{Value: "mqtt", Label: "MQTT · 二期迭代", Icon: "block"},
		},
		OnChanged: func(v string) { notify("任务接收协议切换为 " + v + "（预览不写配置）。") },
	})
	receiveMode := ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
		Value: "all",
		Options: []ui.OptionItem{
			{Value: "all", Label: "全量接收（默认）", Icon: "tasks", ActiveIcon: "check"},
			{Value: "role", Label: "按账套角色", Icon: "user", ActiveIcon: "check"},
		},
		OnChanged: func(v string) { notify("接收模式切换为 " + v + "（预览不写配置）。") },
	})
	address := ui.NewCyInput(ui.CyInputOptions{
		Key:         "pushUrl",
		Label:       "状态推送接口",
		PrefixIcon:  "link",
		Placeholder: "https://example.local/print/status",
		Value:       "https://demo.local/print/status",
		MinHeight:   46,
		OnChanged:   func(v string) { notify("状态推送接口修改为 " + v + "（示例回调）。") },
	})
	save := ui.NewCyButton(ui.CyButtonOptions{
		Text: "保存", Icon: "save", Kind: "primary", Size: "touch",
		OnTapped: func() { notify("保存「运行与接收配置」被点击（预览不校验地址）。") },
	})
	return container.NewVBox(
		previewBTextLabel("任务接收协议"),
		protocol,
		previewNote("任务接收有效性 / 接收模式"),
		receiveMode,
		previewNote("状态推送接口"),
		address,
		save,
	)
}

// ---------------- B01 CyB01LoginView ----------------

func previewB01LoginView(hideDemo, compact bool, status *widget.Label) *ui.B01LoginView {
	setStatus := func(text string) {
		if status != nil {
			status.SetText(text)
		}
	}
	return ui.NewB01LoginView(ui.B01LoginOptions{
		HideDemoEntry: hideDemo,
		Compact:       compact,
		OnDemoLogin: func() {
			setStatus("OnDemoLogin 回调已触发：控制器应关闭登录层并进入自检流程（预览不执行业务）。")
		},
		OnQrTapped: func() {
			setStatus("OnQrTapped 回调已触发：控制器应弹出 info Toast「请使用企业微信扫码登录」。")
		},
	})
}

func buildB01Preview(pc *previewContext) fyne.CanvasObject {
	status := previewNote("点击「直接进入」或二维码热区可观察 OnDemoLogin / OnQrTapped 回调；登录层不持有业务状态。")
	holder := container.NewStack()

	hideDemo := false
	compact := pc != nil && pc.theme != nil && pc.theme.Compact()

	rebuild := func() {
		holder.Objects = []fyne.CanvasObject{previewB01LoginView(hideDemo, compact, status)}
		holder.Refresh()
	}

	hideCheck := widget.NewCheck("HideDemoEntry（隐藏演示入口）", func(v bool) {
		hideDemo = v
		rebuild()
	})
	compactCheck := widget.NewCheck("Compact（紧凑态）", func(v bool) {
		compact = v
		rebuild()
	})
	compactCheck.SetChecked(compact)
	rebuild()

	controls := previewSurface(container.NewVBox(
		previewTitle("B01 LoginView 登录层"),
		container.NewHBox(hideCheck, compactCheck),
		status,
		previewNote("Logo 传 nil 时回退 C02 printer 30×30 primary；登录层通常由 C03 CyKioskShell 的 LoginLayer + ShowLogin 承载。"),
	))
	return container.NewBorder(controls, nil, nil, nil, holder)
}

// ---------------- B02 CyB02SelfCheckDialog ----------------

func buildB02Preview(pc *previewContext) fyne.CanvasObject {
	status := previewNote("强制态：ShowClose=false、遮罩不可关闭，主按钮为「完成自检，进入控制台」；取消勾选 Force 可查看非强制态。")
	force := true
	holder := container.NewStack()

	rebuild := func() {
		items := []ui.CheckItem{
			{Name: "打印机设置", Passed: true, Note: "已识别 EPSON LQ-630KII，驱动可用"},
			{Name: "打印纸张设置", Passed: true, Note: "三联二等分 · 针式打印机"},
			{Name: "任务接收协议", Passed: true, Note: "SSE 可用并默认选中"},
			{Name: "任务接收有效性", Passed: true, Note: "任务地址与推送接口校验通过"},
			{Name: "打印机打印协议", Passed: true, Note: "ESC/P 2 打印协议响应正常"},
		}
		summary := "全部自检项已通过，可进入控制台"
		if !force {
			summary = "全部自检项已通过，可关闭弹层继续使用控制台"
		}
		receiver := container.NewVBox(
			previewBHeading("运行与接收配置"),
			previewBConfigBlock(func(text string) { status.SetText(text) }),
		)
		dlg := ui.NewB02SelfCheckDialog(ui.B02SelfCheckOptions{
			Force:          force,
			Items:          items,
			Summary:        summary,
			SummaryTone:    "success",
			ReceiverConfig: receiver,
			OnRecheck: func() {
				status.SetText("OnRecheck 回调已触发：控制器应重跑自检并更新 Items / Summary（预览仅更新文案）。")
			},
			OnComplete: func() {
				status.SetText("OnComplete 回调已触发：控制器应关闭弹层并进入控制台（预览仅更新文案）。")
			},
			OnClose: func() {
				status.SetText("OnClose 回调已触发：控制器应移除自检弹层（预览仅更新文案）。")
			},
		})
		holder.Objects = []fyne.CanvasObject{previewBModalStage(dlg)}
		holder.Refresh()
	}

	forceCheck := widget.NewCheck("Force（首次登录强制态）", func(v bool) {
		force = v
		rebuild()
	})
	forceCheck.SetChecked(true)
	rebuild()

	controls := previewSurface(container.NewVBox(
		previewTitle("B02 SelfCheckDialog 登录自检弹层"),
		container.NewHBox(forceCheck),
		status,
		previewNote("右栏 ReceiverConfig 传入运行与接收配置块；左栏为 5 项固定自检与 C15 汇总提示。"),
	))
	return container.NewBorder(controls, nil, nil, nil, holder)
}

// ---------------- B03 CyB03TasksView ----------------

func buildB03Preview(pc *previewContext) fyne.CanvasObject {
	currentCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:        "activity",
		Title:       "当前正在执行",
		Subtitle:    "设备实时处理 · 自动推进",
		HeaderTools: container.NewHBox(previewBStatusTag("running", "", true)),
		Body: container.NewPadded(container.NewVBox(
			previewBTextLabel("RB-2026-001234 · 广州华辰物流"),
			previewNote("客户订单 SO-88213 · 共 3 件 · 针式三联二等分"),
			ui.NewCyProgressBar(ui.CyProgressBarOptions{Value: 64, Max: 100, Tone: "auto"}),
			previewNote("进度 64% · 第 2 / 3 页"),
			ui.NewCyButton(ui.CyButtonOptions{Text: "完成并取下一项", Icon: "check", Kind: "primary", Size: "sm"}),
			container.NewHBox(
				ui.NewCyButton(ui.CyButtonOptions{Text: "优先", Icon: "top", Kind: "top", Size: "xs"}),
				ui.NewCyButton(ui.CyButtonOptions{Text: "拦截", Icon: "block", Kind: "block", Size: "xs"}),
			),
		)),
		Scrollable: false,
	})

	receivedCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:        "box",
		Title:       "已接收发货任务",
		Subtitle:    "接口拉取 · 自动生成打印任务",
		HeaderTools: container.NewHBox(previewBStatusTag("", "3 单", true)),
		Body: container.NewPadded(container.NewVBox(
			previewBTextLabel("SF-20261218-0012 · 广州华辰物流"),
			previewNote("接收时间 08:42 · 优先级 优先 · 3 项"),
			widget.NewSeparator(),
			previewBTextLabel("SF-20261218-0011 · 深圳前海仓储"),
			previewNote("接收时间 08:40 · 优先级 普通 · 1 项"),
		)),
		Scrollable: false,
	})

	queueRow := func(id, order, task string, status string, priorityDisabled bool, highlight bool) ui.TableRow {
		return ui.TableRow{
			ID:        id,
			Highlight: highlight,
			Cells: map[string]fyne.CanvasObject{
				"order":  widget.NewLabel(order),
				"task":   previewBTextLabel(task),
				"status": previewBStatusTag(status, "", true),
				"actions": container.NewHBox(
					ui.NewCyButton(ui.CyButtonOptions{Text: "优先", Kind: "top", Size: "xs", Disabled: priorityDisabled}),
					ui.NewCyButton(ui.CyButtonOptions{Text: "拦截", Kind: "block", Size: "xs"}),
				),
			},
		}
	}
	queueCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:           "tasks",
		Title:          "即将执行的打印队列",
		Subtitle:       "触摸行内按钮即可「优先」或「拦截」",
		Emphasized:     true,
		HeaderGradient: true,
		HeaderTools:    container.NewHBox(previewBStatusTag("", "4 项待打印", true)),
		Body: container.NewPadded(ui.NewCyDataTable(ui.CyDataTableOptions{
			Dense:      true,
			ShowHeader: true,
			Columns: []ui.TableColumn{
				{Key: "order", Title: "顺序", Width: 44},
				{Key: "task", Title: "打印任务 / 客户名称", Weight: 1},
				{Key: "status", Title: "状态", Width: 64},
				{Key: "actions", Title: "操作", Width: 116},
			},
			Rows: []ui.TableRow{
				queueRow("q1", "1", "RB-2026-001235 · 广州华辰物流", "queued", true, true),
				queueRow("q2", "2", "RB-2026-001236 · 深圳前海仓储", "priority", false, false),
				queueRow("q3", "3", "RB-2026-001237 · 东莞华南电子", "queued", false, false),
				queueRow("q4", "4", "RB-2026-001238 · 佛山南海商贸", "queued", false, false),
			},
		})),
		Footer:     container.NewHBox(previewNote("首行「优先」默认禁用；队列顺序由控制器维护。")),
		Scrollable: false,
	})

	statsCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:     "activity",
		Title:    "统计信息",
		Subtitle: "发货 / 打印中 / 待打印 / 已打印",
		Body: container.NewPadded(container.NewVBox(
			previewBDescGrid(2, "boxed", "compact",
				ui.DescItem{Label: "发货", Value: "128", Tone: "ok"},
				ui.DescItem{Label: "打印中", Value: "12"},
				ui.DescItem{Label: "待打印", Value: "5", Tone: "warn"},
				ui.DescItem{Label: "已打印", Value: "111", Tone: "ok"},
			),
			previewNote("统计口径：今日 00:00 起，示例数据。"),
		)),
		Scrollable: false,
	})

	historyRow := func(id, no, status string) ui.TableRow {
		return ui.TableRow{
			ID: id,
			Cells: map[string]fyne.CanvasObject{
				"no":     previewBTextLabel(no),
				"status": previewBStatusTag(status, "", true),
				"action": ui.NewCyButton(ui.CyButtonOptions{Text: "重打", Kind: "reprint", Size: "xs"}),
			},
		}
	}
	historyCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:        "clock",
		Title:       "已完成 / 已拦截",
		Subtitle:    "「重新打印」移回队列",
		HeaderTools: container.NewHBox(previewBStatusTag("", "12 条", true)),
		Body: container.NewPadded(ui.NewCyDataTable(ui.CyDataTableOptions{
			Dense:      true,
			ShowHeader: true,
			Columns: []ui.TableColumn{
				{Key: "no", Title: "发货单号", Weight: 1},
				{Key: "status", Title: "状态", Width: 60},
				{Key: "action", Title: "操作", Width: 56},
			},
			Rows: []ui.TableRow{
				historyRow("h1", "SF-20261217-0091", "printed"),
				historyRow("h2", "SF-20261217-0088", "blocked"),
				historyRow("h3", "SF-20261217-0082", "printed"),
			},
		})),
		BodyMinHeight: 140,
		Scrollable:    true,
	})

	view := ui.NewB03TasksView(ui.B03TasksOptions{
		CurrentCard:  currentCard,
		ReceivedCard: receivedCard,
		QueueCard:    queueCard,
		StatsCard:    statsCard,
		HistoryCard:  historyCard,
	})
	return previewSurface(view)
}

// ---------------- B04 CyB04DeviceView ----------------

func buildB04Preview(pc *previewContext) fyne.CanvasObject {
	bannerBody := container.NewBorder(
		nil, nil,
		container.NewPadded(ui.NewCyIcon("printer", 28, ui.TokenColor(ui.Primary))),
		container.NewVBox(
			container.NewHBox(
				previewBStatusTag("online", "", false),
				previewBStatusTag("", "CUPS 驱动", false),
			),
			ui.NewCyButton(ui.CyButtonOptions{Text: "模拟断开", Icon: "alert", Kind: "ghost", Size: "xs"}),
		),
		container.NewVBox(
			previewNote("当前识别设备"),
			previewBHeading("EPSON LQ-630KII"),
			previewNote("EPSON · USB · 自 08:30 在线"),
		),
	)
	bannerCard := ui.NewCyCard(ui.CyCardOptions{
		Body:       bannerBody,
		Scrollable: false,
	})

	summaryCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:     "device",
		Title:    "设备状态摘要",
		Subtitle: "设备模块信息 · 单屏总览",
		Footer:   container.NewHBox(ui.NewCyButton(ui.CyButtonOptions{Text: "参数配置", Kind: "primary", Size: "sm"})),
		Body: container.NewPadded(previewBDescList("kv",
			ui.KVRow{Label: "识别设备", Value: "EPSON LQ-630KII", Mono: true},
			ui.KVRow{Label: "设备状态", Value: "在线", Tone: "ok"},
			ui.KVRow{Label: "纸张规格", Value: "三联二等分"},
			ui.KVRow{Label: "任务数据源", Value: "有效", Tone: "ok"},
			ui.KVRow{Label: "CUPS 作业", Value: "3 个"},
			ui.KVRow{Label: "运行模式", Value: "自动运行", Tone: "ok"},
		)),
		Scrollable: false,
	})

	identityCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:     "shield",
		Title:    "设备身份信息",
		Subtitle: "唯一标识与驱动信息",
		Body: container.NewPadded(previewBDescList("kv-mono",
			ui.KVRow{Label: "设备厂商", Value: "EPSON"},
			ui.KVRow{Label: "设备型号", Value: "LQ-630KII"},
			ui.KVRow{Label: "序列号 S/N", Value: "X5XY001234"},
			ui.KVRow{Label: "固件版本", Value: "1.0.4"},
			ui.KVRow{Label: "设备 URI", Value: "usb://EPSON/LQ-630KII"},
			ui.KVRow{Label: "连接端口", Value: "USB001"},
			ui.KVRow{Label: "驱动程序", Value: "ESC/P 2"},
			ui.KVRow{Label: "在线起始", Value: "2026-12-18 08:30:00"},
		)),
		Scrollable: false,
	})

	cupsRow := func(id, job, status string) ui.TableRow {
		return ui.TableRow{
			ID: id,
			Cells: map[string]fyne.CanvasObject{
				"id":     widget.NewLabel(id),
				"job":    previewBTextLabel(job),
				"status": previewBStatusTag(status, "", true),
			},
		}
	}
	cupsCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:        "tasks",
		Title:       "CUPS 打印队列",
		Subtitle:    "系统打印服务作业列表",
		HeaderTools: container.NewHBox(previewBStatusTag("", "3 个作业", true)),
		Body: container.NewPadded(ui.NewCyDataTable(ui.CyDataTableOptions{
			Dense:      true,
			ShowHeader: true,
			Columns: []ui.TableColumn{
				{Key: "id", Title: "作业 ID", Width: 88},
				{Key: "job", Title: "作业名称", Weight: 1},
				{Key: "status", Title: "状态", Width: 76},
			},
			Rows: []ui.TableRow{
				cupsRow("cups-2041", "RB-2026-001234 广州华辰物流", "running"),
				cupsRow("cups-2040", "RB-2026-001235 深圳前海仓储", "queued"),
				cupsRow("cups-2039", "RB-2026-001230 东莞华南电子", "printed"),
			},
		})),
		Scrollable: false,
	})

	sysInfoCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:     "activity",
		Title:    "当前系统信息",
		Subtitle: "12:00:00 采集 · 每 5 秒自动刷新",
		HeaderTools: container.NewHBox(ui.NewCyButton(ui.CyButtonOptions{
			Text: "刷新", Icon: "refresh", Kind: "ghost", Size: "sm",
		})),
		Body: container.NewPadded(container.NewVBox(
			previewBHeading("操作系统"),
			previewBDescGrid(2, "boxed", "compact",
				ui.DescItem{Label: "系统", Value: "Linux"},
				ui.DescItem{Label: "内核", Value: "5.15.0", Mono: true},
				ui.DescItem{Label: "架构", Value: "x86_64", Mono: true},
				ui.DescItem{Label: "主机名", Value: "print-terminal-01"},
			),
			previewBHeading("实时内存"),
			previewBDescGrid(2, "boxed", "compact",
				ui.DescItem{Label: "总内存", Value: "3948 MB"},
				ui.DescItem{Label: "已用", Value: "1240 MB"},
				ui.DescItem{Label: "可用", Value: "2708 MB"},
				ui.DescItem{Label: "使用率", Value: "31%", Tone: "ok"},
			),
			ui.NewCyProgressBar(ui.CyProgressBarOptions{Value: 31, Max: 100, Tone: "auto"}),
			previewBHeading("运行环境信息"),
			previewBDescGrid(2, "boxed", "compact",
				ui.DescItem{Label: "Go 版本", Value: "go1.23.4", Mono: true},
				ui.DescItem{Label: "Fyne 版本", Value: "v2.6.1", Mono: true},
				ui.DescItem{Label: "CUPS 版本", Value: "2.4.2"},
				ui.DescItem{Label: "图形服务", Value: "X11 / Wayland"},
				ui.DescItem{Label: "GTK 版本", Value: "3.24.41"},
				ui.DescItem{Label: "采集方式", Value: "本地采样"},
			),
		)),
		Scrollable: false,
	})

	view := ui.NewB04DeviceView(ui.B04DeviceOptions{
		BannerCard:   bannerCard,
		SummaryCard:  summaryCard,
		IdentityCard: identityCard,
		CupsCard:     cupsCard,
		SysInfoCard:  sysInfoCard,
	})
	return previewSurface(container.NewVScroll(view))
}

// ---------------- B05 CyB05SettingsView ----------------

func buildB05Preview(pc *previewContext) fyne.CanvasObject {
	defaultPrinterCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:        "printer",
		Title:       "默认打印机设备",
		Subtitle:    "当前已设置并启用的输出设备",
		HeaderTools: container.NewHBox(previewBStatusTag("enabled", "", false)),
		Body: container.NewPadded(previewBDescGrid(2, "boxed", "compact",
			ui.DescItem{Label: "设备名称", Value: "EPSON LQ-630KII"},
			ui.DescItem{Label: "设备型号", Value: "LQ-630KII", Mono: true},
			ui.DescItem{Label: "设备 URI", Value: "usb://EPSON/LQ-630KII", Mono: true},
			ui.DescItem{Label: "连接端口", Value: "USB001"},
			ui.DescItem{Label: "驱动程序", Value: "EPSON LQ Series"},
			ui.DescItem{Label: "当前状态", Value: "在线", Tone: "ok"},
		)),
		Scrollable: false,
	})

	runtimeCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:          "link",
		Title:         "运行与接收配置",
		Subtitle:      "任务接收协议 · 接收模式 · 状态推送接口",
		HeaderTools:   container.NewHBox(previewBStatusTag("", "全量接收", false)),
		Body:          container.NewPadded(previewBConfigBlock(nil)),
		BodyMinHeight: 150,
		Scrollable:    true,
	})

	paperTag := previewBStatusTag("", "三联二等分", false)
	paperCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:        "printer",
		Title:       "打印机与纸张配置",
		Subtitle:    "类型联动纸张设置 · 触摸选择即时生效",
		HeaderTools: container.NewHBox(paperTag),
		Body: container.NewPadded(container.NewVBox(
			previewBTextLabel("打印机类型"),
			ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
				Value: "dotmatrix",
				Options: []ui.OptionItem{
					{Value: "dotmatrix", Label: "针式打印机", Icon: "printer", ActiveIcon: "check"},
					{Value: "normal", Label: "普通打印机", Icon: "printer", ActiveIcon: "check"},
				},
			}),
			ui.NewCyAlert(ui.CyAlertOptions{
				Type:        "info",
				Title:       "针式打印机参考型号",
				Description: "EPSON LQ-630KII；普通打印机固定为 A4 纸张规格。",
			}),
			widget.NewSeparator(),
			previewBTextLabel("联数类型"),
			ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
				Value:   "3",
				Columns: 3,
				Options: []ui.OptionItem{
					{Value: "2", Label: "二联"},
					{Value: "3", Label: "三联"},
					{Value: "4", Label: "四联"},
					{Value: "5", Label: "五联"},
					{Value: "6", Label: "六联"},
					{Value: "7", Label: "七联"},
				},
			}),
			previewBTextLabel("纸张规格"),
			ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
				Value:   "second",
				Columns: 3,
				Options: []ui.OptionItem{
					{Value: "first", Label: "一等分"},
					{Value: "second", Label: "二等分"},
					{Value: "third", Label: "三等分"},
				},
			}),
			previewBTextLabel("当前纸张规格：三联二等分"),
			previewNote("纸张配置触摸选择即时生效；存在未保存更改时显示「保存设置」。"),
		)),
		Footer: container.NewHBox(
			ui.NewCyButton(ui.CyButtonOptions{Text: "保存设置", Icon: "save", Kind: "primary", Size: "sm"}),
			ui.NewCyButton(ui.CyButtonOptions{Text: "恢复默认", Kind: "ghost", Size: "sm"}),
		),
		BodyMinHeight: 240,
		Scrollable:    true,
	})

	userCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:     "user",
		Title:    "当前登录用户",
		Subtitle: "企业微信扫码认证 · 本次会话",
		HeaderTools: container.NewHBox(ui.NewCyButton(ui.CyButtonOptions{
			Text: "退出", Icon: "logout", Kind: "ghost", Size: "sm",
		})),
		Body: container.NewPadded(container.NewHBox(
			ui.NewCyAvatar(ui.CyAvatarOptions{Text: "张", Size: 56, Tone: "primary"}),
			container.NewVBox(
				container.NewHBox(
					previewBHeading("张伟"),
					previewBStatusTag("authed", "已认证", false),
				),
				previewNote("生产运营部 · 企微号 zhangwei"),
				previewNote("登录时间 08:30:12 · 企业微信扫码认证"),
			),
		)),
		Scrollable: false,
	})

	formCard := ui.NewCyCard(ui.CyCardOptions{
		Icon:     "link",
		Title:    "打印任务数据获取接口",
		Subtitle: "打印任务页加载前校验任务地址，未设置或无效时显示提示",
		Body: container.NewPadded(container.NewVBox(
			ui.NewCyAlert(ui.CyAlertOptions{
				Type:        "warn",
				Title:       "任务地址未配置",
				Description: "请填写任务地址并保存；未通过校验前打印任务页不拉取数据。",
			}),
			ui.NewCyInput(ui.CyInputOptions{
				Key:         "taskUrl",
				Label:       "任务地址",
				Required:    true,
				PrefixIcon:  "link",
				Value:       "http://192.168.1.100:8080/api/print/tasks",
				Placeholder: "http://host:port/api/print/tasks",
				MinHeight:   46,
			}),
			previewBTextLabel("请求方式"),
			ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
				Value:   "GET",
				Columns: 2,
				Options: []ui.OptionItem{
					{Value: "GET", Label: "GET", Icon: "link", ActiveIcon: "check"},
					{Value: "POST", Label: "POST", Icon: "link", ActiveIcon: "check"},
				},
			}),
			previewBTextLabel("鉴权方式"),
			ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
				Value:   "none",
				Columns: 3,
				Options: []ui.OptionItem{
					{Value: "none", Label: "无鉴权"},
					{Value: "token", Label: "Token"},
					{Value: "key", Label: "API Key"},
				},
			}),
			container.NewGridWithColumns(2,
				ui.NewCyInput(ui.CyInputOptions{
					Key: "pollInterval", Label: "轮询间隔（秒）", Kind: "number",
					Value: "30", Min: 5, Max: 600, MinHeight: 46,
				}),
				ui.NewCyInput(ui.CyInputOptions{
					Key: "timeout", Label: "请求超时（秒）", Kind: "number",
					Value: "5", Min: 1, Max: 60, MinHeight: 46,
				}),
			),
			ui.NewCySwitch(ui.CySwitchOptions{
				Key: "autoSync", Label: "自动同步（按轮询间隔拉取）", Checked: true,
			}),
			container.NewHBox(
				ui.NewCyButton(ui.CyButtonOptions{Text: "测试连接", Icon: "link", Kind: "ghost", Size: "sm"}),
				ui.NewCyButton(ui.CyButtonOptions{Text: "清空地址", Kind: "dangerGhost", Size: "sm"}),
				ui.NewCyButton(ui.CyButtonOptions{Text: "保存设置", Icon: "save", Kind: "primary", Size: "sm"}),
			),
		)),
		BodyMinHeight: 220,
		Scrollable:    true,
	})

	view := ui.NewB05SettingsView(ui.B05SettingsOptions{
		DefaultPrinterCard: defaultPrinterCard,
		RuntimeCard:        runtimeCard,
		PaperCard:          paperCard,
		UserCard:           userCard,
		FormCard:           formCard,
	})
	return previewSurface(view)
}

// ---------------- B06 CyB06LogsView ----------------

func previewB06QueryBody(tab string) fyne.CanvasObject {
	tabLabel := "接收日志"
	if tab == "print" {
		tabLabel = "打印日志"
	}
	ranges := ui.NewCyChipGroup(ui.CyChipGroupOptions{
		Options: []ui.ChipOption{
			{Value: "today", Label: "今天"},
			{Value: "3d", Label: "近 3 天"},
			{Value: "7d", Label: "近 7 天"},
			{Value: "all", Label: "全部时间"},
		},
		Value: "all",
		Size:  "sm",
	})
	search := ui.NewCyInput(ui.CyInputOptions{
		Key:         "keyword",
		Placeholder: "搜索发货单号 / 客户名称 / 收件人 / 联系方式",
		PrefixIcon:  "search",
		MinHeight:   46,
	})
	filters := container.NewVBox(
		previewBTextLabel(tabLabel+" · 时间维度筛选"),
		container.NewHBox(
			widget.NewLabel("时间字段：全部时间"),
			previewNote("起始日期：2026-12-12"),
			previewNote("结束日期：2026-12-18"),
		),
		ranges,
		search,
		container.NewHBox(
			ui.NewCyButton(ui.CyButtonOptions{Text: "查询", Icon: "search", Kind: "primary", Size: "sm"}),
			ui.NewCyButton(ui.CyButtonOptions{Text: "模拟扫码", Icon: "barcode", Kind: "ghost", Size: "sm"}),
			ui.NewCyButton(ui.CyButtonOptions{Text: "重置条件", Kind: "ghost", Size: "sm"}),
		),
	)
	row := func(id, timeText, code, customer, status string) ui.TableRow {
		return ui.TableRow{
			ID: id,
			Cells: map[string]fyne.CanvasObject{
				"time":     widget.NewLabel(timeText),
				"code":     previewBTextLabel(code),
				"customer": previewBTextLabel(customer),
				"status":   previewBStatusTag(status, "", true),
			},
		}
	}
	table := ui.NewCyDataTable(ui.CyDataTableOptions{
		Dense:      true,
		ShowHeader: true,
		Columns: []ui.TableColumn{
			{Key: "time", Title: tabLabel + "时间", Width: 132},
			{Key: "code", Title: "发货单号", Weight: 1},
			{Key: "customer", Title: "客户名称", Weight: 1.2},
			{Key: "status", Title: "状态", Width: 84},
		},
		Rows: []ui.TableRow{
			row("r1", "2026-12-18 08:42:16", "SF-20261218-0012", "广州华辰物流", "received"),
			row("r2", "2026-12-18 08:40:03", "SF-20261218-0011", "深圳前海仓储", "received"),
			row("r3", "2026-12-17 17:55:48", "SF-20261217-0091", "东莞华南电子", "printed"),
		},
	})
	return container.NewPadded(container.NewVBox(
		filters,
		widget.NewSeparator(),
		previewNote("共 3 条匹配记录（示例数据；行点击由控制器打开 B07 详情弹层）。"),
		table,
	))
}

func previewB06OperationBody() fyne.CanvasObject {
	types := ui.NewCyChipGroup(ui.CyChipGroupOptions{
		Options: []ui.ChipOption{
			{Value: "all", Label: "全部"},
			{Value: "auto", Label: "自动"},
			{Value: "priority", Label: "优先"},
			{Value: "block", Label: "拦截"},
			{Value: "reprint", Label: "重打"},
			{Value: "printer", Label: "打印机设置"},
			{Value: "auth", Label: "登录退出"},
		},
		Value:   "all",
		Variant: "outline",
		Wrap:    true,
	})
	row := func(id, timeText, typ, content, operator, record string, tone string) ui.TableRow {
		typeTag := previewBStatusTag("", typ, true)
		typeTag.SetTone(tone)
		return ui.TableRow{
			ID: id,
			Cells: map[string]fyne.CanvasObject{
				"time":     widget.NewLabel(timeText),
				"type":     typeTag,
				"content":  previewBTextLabel(content),
				"operator": widget.NewLabel(operator),
				"record":   widget.NewLabel(record),
			},
		}
	}
	table := ui.NewCyDataTable(ui.CyDataTableOptions{
		Dense:      true,
		ShowHeader: true,
		Columns: []ui.TableColumn{
			{Key: "time", Title: "操作时间", Width: 132},
			{Key: "type", Title: "类型", Width: 72},
			{Key: "content", Title: "操作内容", Weight: 1.5},
			{Key: "operator", Title: "操作人", Width: 72},
			{Key: "record", Title: "记录编号", Width: 92},
		},
		Rows: []ui.TableRow{
			row("o1", "2026-12-18 08:42:10", "自动", "接收发货任务 3 单并生成打印任务", "系统", "OP-20261218-001", "info"),
			row("o2", "2026-12-18 08:31:05", "登录", "企业微信扫码登录成功", "张伟", "OP-20261218-002", "done"),
			row("o3", "2026-12-17 17:55:48", "重打", "历史记录重新打印移回队列", "张伟", "OP-20261217-014", "warn"),
		},
	})
	return container.NewPadded(container.NewVBox(
		previewBTextLabel("操作日志 · 时间范围与类型筛选"),
		types,
		previewNote("共 3 条记录（示例数据）"),
		widget.NewSeparator(),
		table,
	))
}

func buildB06Preview(pc *previewContext) fyne.CanvasObject {
	var card *ui.CyCard
	bodyFor := func(tab string) fyne.CanvasObject {
		if tab == "operation" {
			return previewB06OperationBody()
		}
		return previewB06QueryBody(tab)
	}
	tabs := ui.NewCySegmentedTabs(ui.CySegmentedTabsOptions{
		Items: []ui.TabItem{
			{Value: "receive", Label: "接收日志"},
			{Value: "print", Label: "打印日志"},
			{Value: "operation", Label: "操作日志"},
		},
		Value:     "receive",
		MinHeight: 40,
		OnChanged: func(v string) {
			if card != nil {
				card.SetBody(bodyFor(v))
			}
		},
	})
	card = ui.NewCyCard(ui.CyCardOptions{
		Icon:          "log",
		Title:         "系统日志",
		Subtitle:      "接收 / 打印 / 操作全量记录 · 支持时间、模糊与扫码查询",
		HeaderTools:   tabs,
		Body:          bodyFor("receive"),
		BodyMinHeight: 260,
		Scrollable:    true,
	})
	view := ui.NewB06LogsView(ui.B06LogsOptions{LogsCard: card})
	return previewSurface(view)
}

// ---------------- B07 CyB07DetailDialog ----------------

func previewB07Body() fyne.CanvasObject {
	shipment := previewBDescGrid(2, "boxed", "compact",
		ui.DescItem{Label: "发货单号", Value: "SF-20261218-0012", Mono: true},
		ui.DescItem{Label: "创盈编码", Value: "CY-88213", Mono: true},
		ui.DescItem{Label: "客户订单号", Value: "SO-20261218-0088"},
		ui.DescItem{Label: "客户名称", Value: "广州华辰物流"},
		ui.DescItem{Label: "客服代表", Value: "李娜"},
		ui.DescItem{Label: "订单类型", Value: "普通订单"},
		ui.DescItem{Label: "快递方式", Value: "顺丰标快"},
		ui.DescItem{Label: "优先级", Value: "优先", Tone: "warn"},
		ui.DescItem{Label: "执行状态", Value: "打印中"},
		ui.DescItem{Label: "发货日期", Value: "2026-12-18"},
		ui.DescItem{Label: "接收时间", Value: "2026-12-18 08:42:10"},
		ui.DescItem{Label: "回签标识", Value: "需要回签"},
		ui.DescItem{Label: "备注", Value: "轻拿轻放，避免折损", Span: 2},
	)
	receiver := previewBDescGrid(2, "boxed", "compact",
		ui.DescItem{Label: "收件人", Value: "王敏"},
		ui.DescItem{Label: "联系方式", Value: "138****0000", Mono: true},
		ui.DescItem{Label: "省份", Value: "广东省"},
		ui.DescItem{Label: "城市", Value: "广州市"},
		ui.DescItem{Label: "完整地址", Value: "天河区珠江新城华夏路 30 号 12 楼", Span: 2},
	)
	printExec := previewBDescGrid(2, "boxed", "compact",
		ui.DescItem{Label: "打印任务 ID", Value: "RB-2026-001234", Mono: true},
		ui.DescItem{Label: "当前状态", Value: "打印中", Tone: "ok"},
		ui.DescItem{Label: "打印份数", Value: "3"},
		ui.DescItem{Label: "纸张规格", Value: "三联二等分"},
		ui.DescItem{Label: "打印时间", Value: "2026-12-18 08:52:10"},
		ui.DescItem{Label: "打印机", Value: "EPSON LQ-630KII"},
		ui.DescItem{Label: "拦截原因", Value: "—"},
		ui.DescItem{Label: "操作人", Value: "李娜"},
	)
	product := ui.NewCyDataTable(ui.CyDataTableOptions{
		Dense:      true,
		ShowHeader: true,
		Columns: []ui.TableColumn{
			{Key: "idx", Title: "序号", Width: 44},
			{Key: "code", Title: "产品编码", Weight: 1},
			{Key: "name", Title: "产品名称", Weight: 1.4},
			{Key: "part", Title: "客户料号", Weight: 1},
			{Key: "loc", Title: "库位", Width: 70},
			{Key: "qty", Title: "数量", Width: 48, Align: "right", HeaderAlign: "right"},
			{Key: "unit", Title: "单位", Width: 48},
			{Key: "note", Title: "备注", Weight: 1},
		},
		Rows: []ui.TableRow{
			{ID: "p1", Cells: map[string]fyne.CanvasObject{
				"idx":  widget.NewLabel("1"),
				"code": widget.NewLabel("P-100231"),
				"name": previewBTextLabel("控制主板 A2"),
				"part": widget.NewLabel("CUST-88213-A"),
				"loc":  widget.NewLabel("A-03-12"),
				"qty":  widget.NewLabel("2"),
				"unit": widget.NewLabel("件"),
				"note": previewBTextLabel("防静电包装"),
			}},
			{ID: "p2", Cells: map[string]fyne.CanvasObject{
				"idx":  widget.NewLabel("2"),
				"code": widget.NewLabel("P-100245"),
				"name": previewBTextLabel("电源模块 24V"),
				"part": widget.NewLabel("CUST-88213-B"),
				"loc":  widget.NewLabel("B-01-08"),
				"qty":  widget.NewLabel("1"),
				"unit": widget.NewLabel("件"),
				"note": previewBTextLabel(""),
			}},
		},
	})
	return container.NewPadded(container.NewVBox(
		previewBHeading("发货单信息"),
		shipment,
		previewBHeading("收件信息"),
		receiver,
		previewBHeading("打印执行信息"),
		printExec,
		previewBHeading("产品明细"),
		product,
	))
}

func previewB07Footer(src string, status *widget.Label) fyne.CanvasObject {
	action := func(text, icon, kind string) *ui.CyButton {
		return ui.NewCyButton(ui.CyButtonOptions{
			Text: text, Icon: icon, Kind: kind, Size: "sm",
			OnTapped: func() {
				status.SetText("动作「" + text + "」已触发：控制器应先关闭详情，再进入对应流程（预览仅更新文案）。")
			},
		})
	}
	closeBtn := ui.NewCyButton(ui.CyButtonOptions{
		Text: "关闭", Kind: "ghost", Size: "sm",
		OnTapped: func() {
			status.SetText("「关闭」按钮已触发：OnClose 由控制器负责移除详情弹层（预览仅更新文案）。")
		},
	})
	switch src {
	case "queue":
		return container.NewHBox(
			action("设为优先", "top", "top"),
			action("拦截该任务", "block", "block"),
			closeBtn,
		)
	case "history":
		return container.NewHBox(
			action("重新打印", "reprint", "reprint"),
			closeBtn,
		)
	default:
		return container.NewHBox(closeBtn)
	}
}

func buildB07Preview(pc *previewContext) fyne.CanvasObject {
	status := previewNote("切换来源可查看默认标题与底栏动作组合；点击「关闭」或动作按钮观察回调文案。")
	src := "shipments"
	holder := container.NewStack()

	rebuild := func() {
		dlg := ui.NewB07DetailDialog(ui.B07DetailOptions{
			Src:      src,
			Subtitle: "SF-20261218-0012 · 广州华辰物流 · 创盈编码 CY-88213",
			Body:     previewB07Body(),
			Footer:   previewB07Footer(src, status),
			OnClose: func() {
				status.SetText("OnClose 回调已触发：控制器应移除详情弹层（预览仅更新文案）。")
			},
		})
		holder.Objects = []fyne.CanvasObject{previewBModalStage(dlg)}
		holder.Refresh()
	}

	srcSelect := widget.NewSelect([]string{"shipments", "queue", "history"}, func(s string) {
		src = s
		rebuild()
	})
	srcSelect.SetSelected(src)
	rebuild()

	controls := previewSurface(container.NewVBox(
		previewTitle("B07 DetailDialog 单条数据详情弹层"),
		container.NewHBox(widget.NewLabel("Src（来源）"), srcSelect),
		status,
		previewNote("Title 为空时按 Src 取默认标题；Body 由控制器用 C12 键值网格 + C16 产品明细表装配。"),
	))
	return container.NewBorder(controls, nil, nil, nil, holder)
}

// ---------------- B08 CyB08HelpDialog ----------------

func previewB08Page(objs ...fyne.CanvasObject) fyne.CanvasObject {
	return container.NewPadded(container.NewVBox(objs...))
}

func previewB08Pages() []ui.HelpPage {
	return []ui.HelpPage{
		{
			Key:   "overview",
			Title: "概览",
			Content: previewB08Page(
				previewBHeading("创盈云枢 · 云印控制台"),
				previewBTextLabel("本终端用于云印打印任务的接收、排队、执行与拦截，覆盖发货任务、打印队列、设备状态与历史记录。"),
				previewBDescGrid(2, "boxed", "compact",
					ui.DescItem{Label: "登录方式", Value: "企业微信扫码登录"},
					ui.DescItem{Label: "页面数量", Value: "5 个主页面"},
					ui.DescItem{Label: "布局档位", Value: "Wide / Medium / Compact"},
					ui.DescItem{Label: "刷新间隔", Value: "系统信息每 5 秒"},
				),
				ui.NewCyAlert(ui.CyAlertOptions{
					Type:        "info",
					Title:       "单屏控制台",
					Description: "顶栏展示设备、打印服务与任务状态；页面切换与操作记录由控制器统一维护。",
				}),
			),
		},
		{
			Key:   "login",
			Title: "登录",
			Content: previewB08Page(
				previewBHeading("登录与启动自检"),
				previewBTextLabel("首次登录展示全屏登录层，唯一登录方式为企业微信扫码；演示环境可通过「直接进入」跳过扫码。"),
				previewBDescList("kv",
					ui.KVRow{Label: "登录方式", Value: "企业微信扫码登录"},
					ui.KVRow{Label: "登录层", Value: "B01 LoginView（全屏覆盖）"},
					ui.KVRow{Label: "启动自检", Value: "B02 SelfCheckDialog（5 项）"},
					ui.KVRow{Label: "强制自检", Value: "首次登录不可跳过"},
				),
			),
		},
		{
			Key:   "tasks",
			Title: "打印任务",
			Content: previewB08Page(
				previewBHeading("打印任务页（V1）"),
				previewBTextLabel("三列加权网格固定装配 5 张卡片：左列当前正在执行 + 已接收发货任务，中列即将执行的打印队列，右列统计信息 + 已完成 / 已拦截。"),
				previewBDescList("kv",
					ui.KVRow{Label: "当前正在执行", Value: "设备实时处理与进度"},
					ui.KVRow{Label: "已接收发货任务", Value: "接口拉取并自动生成打印任务"},
					ui.KVRow{Label: "即将执行的打印队列", Value: "强调卡，行内「优先 / 拦截」"},
					ui.KVRow{Label: "统计信息", Value: "发货 / 打印中 / 待打印 / 已打印"},
					ui.KVRow{Label: "已完成 / 已拦截", Value: "支持重新打印移回队列"},
				),
			),
		},
		{
			Key:   "device",
			Title: "设备状态",
			Content: previewB08Page(
				previewBHeading("设备状态页（V2）"),
				previewBTextLabel("唯一允许整页滚动的页面：横幅卡跨两列，下方左列三卡、右列系统信息卡。"),
				previewBDescGrid(2, "boxed", "compact",
					ui.DescItem{Label: "横幅卡", Value: "当前识别设备与模拟断开"},
					ui.DescItem{Label: "设备状态摘要", Value: "设备模块信息总览"},
					ui.DescItem{Label: "设备身份信息", Value: "唯一标识与驱动信息"},
					ui.DescItem{Label: "CUPS 打印队列", Value: "系统打印服务作业列表"},
					ui.DescItem{Label: "当前系统信息", Value: "7 分区 · 每 5 秒刷新", Span: 2},
				),
			),
		},
		{
			Key:   "settings",
			Title: "系统设置",
			Content: previewB08Page(
				previewBHeading("系统设置页（V3）"),
				previewBTextLabel("三列加权网格承载 5 张卡片：纸张配置触摸选择即时生效，任务数据获取接口保存前校验地址。"),
				previewBDescList("kv",
					ui.KVRow{Label: "默认打印机设备", Value: "6 项设备信息"},
					ui.KVRow{Label: "运行与接收配置", Value: "接收协议 / 接收模式 / 推送接口"},
					ui.KVRow{Label: "打印机与纸张配置", Value: "类型联动联数与规格"},
					ui.KVRow{Label: "当前登录用户", Value: "企业微信认证信息"},
					ui.KVRow{Label: "打印任务数据获取接口", Value: "地址校验与请求参数"},
				),
			),
		},
		{
			Key:   "logs",
			Title: "系统日志",
			Content: previewB08Page(
				previewBHeading("系统日志页（V4）"),
				previewBTextLabel("单卡满屏布局，卡片头右侧为分段标签「接收日志 / 打印日志 / 操作日志」。"),
				previewBDescList("kv",
					ui.KVRow{Label: "接收日志", Value: "按时间维度筛选与模糊搜索"},
					ui.KVRow{Label: "打印日志", Value: "查询区与结果表"},
					ui.KVRow{Label: "操作日志", Value: "工具栏 + 结果表"},
					ui.KVRow{Label: "模拟扫码", Value: "填入示例码执行精确查询"},
				),
			),
		},
		{
			Key:   "toolbar",
			Title: "工具栏",
			Content: previewB08Page(
				previewBHeading("顶栏与底栏"),
				previewBTextLabel("顶栏展示当前页面标题、设备与打印服务状态、自动刷新胶囊与帮助入口；底栏承载视图切换与退出登录。"),
				previewBDescGrid(2, "boxed", "compact",
					ui.DescItem{Label: "顶栏高度", Value: "76px"},
					ui.DescItem{Label: "告警条", Value: "任务地址未配置等提示"},
					ui.DescItem{Label: "自动刷新", Value: "运行态胶囊开关"},
					ui.DescItem{Label: "帮助入口", Value: "打开本说明文档（O8）", Span: 2},
				),
			),
		},
		{
			Key:   "common",
			Title: "其他",
			Content: previewB08Page(
				previewBHeading("其他说明"),
				previewBTextLabel("弹层均挂载在 C30 弹层宿主之上，层级由宿主统一管理；关闭后不保留滚动位置与筛选条件。"),
				ui.NewCyAlert(ui.CyAlertOptions{
					Type:        "warn",
					Title:       "示例提示",
					Description: "任务地址未配置或无效时，打印任务页不会拉取数据，并在接口卡与顶栏给出提示。",
				}),
				ui.NewCyAlert(ui.CyAlertOptions{
					Type:        "ok",
					Title:       "示例成功",
					Description: "配置保存成功后写入操作日志并刷新相关卡片。",
				}),
			),
		},
	}
}

func buildB08Preview(pc *previewContext) fyne.CanvasObject {
	dlg := ui.NewB08HelpDialog(ui.B08HelpOptions{
		Pages: previewB08Pages(),
		Page:  0,
	})
	return previewBModalStage(dlg)
}
