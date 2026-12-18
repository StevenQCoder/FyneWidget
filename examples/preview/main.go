package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/StevenQCoder/FyneWidget/ui"
)

// previewContext 保存预览程序共享的应用与主题实例。
type previewContext struct {
	app   fyne.App
	theme *ui.CyTheme
}

// previewEntry 描述一个可在预览程序中查看的组件。
type previewEntry struct {
	layer string
	id    string
	name  string
	desc  string
	build func(*previewContext) fyne.CanvasObject
}

// previewEntries 按分层列出全部 43 个组件（C01–C35、B01–B08）。
func previewEntries() []previewEntry {
	return []previewEntry{
		{
			layer: "01 基础",
			id:    "C01",
			name:  "CyTheme 主题",
			desc:  "全局主题对象：颜色令牌、字体与字号、断点与紧凑档位；切换断点可实时查看令牌响应。",
			build: buildC01Preview,
		},
		{
			layer: "01 基础",
			id:    "C02",
			name:  "CyIcon 矢量图标",
			desc:  "32 个内置 24×24 线性图标：可调整尺寸、线宽与颜色，并支持运行时 Set* 更新。",
			build: buildC02Preview,
		},
		{
			layer: "02 布局",
			id:    "C03",
			name:  "CyKioskShell 单屏外壳",
			desc:  "应用根容器：顶栏 76px、告警条占位、主内容区、叠层宿主与全屏登录层。",
			build: buildC03Preview,
		},
		{
			layer: "02 布局",
			id:    "C04",
			name:  "CyRatioGridLayout 加权网格布局",
			desc:  "按权重分配列宽、按固定/权重/内容分配行高的加权网格，支持跨行跨列与断点回调。",
			build: buildC04Preview,
		},
		{
			layer: "02 布局",
			id:    "C05",
			name:  "CyCard 卡片容器",
			desc:  "统一卡头（图标 + 标题 + 副标题 + 工具区）、主体与可选底栏，支持强调、渐变与内部滚动。",
			build: buildC05Preview,
		},
		{
			layer: "02 布局",
			id:    "C06",
			name:  "CyDivider 分割线",
			desc:  "一维装饰分割线：支持横向/竖向与 1–2px 粗细，颜色跟随主题 border 令牌。",
			build: buildC06Preview,
		},
		{
			layer: "03 导航",
			id:    "C07",
			name:  "CyTopBar 顶部栏",
			desc:  "应用顶部品牌区、时钟与操作按钮，支持自动运行/来源状态与导航角标。",
			build: buildC07Preview,
		},
		{
			layer: "03 导航",
			id:    "C08",
			name:  "CyAutoStatusPill 自动状态胶囊",
			desc:  "展示手动模式/无人值守运行状态、最近自动推进时间与点击入口。",
			build: buildC08Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C09",
			name:  "CyStatusTag 状态标签",
			desc:  "16 种业务状态标签，支持文案、色调与尺寸切换。",
			build: buildC09Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C10",
			name:  "CyStatTile 统计磁贴",
			desc:  "带图标与色调的统计数值磁贴，支持 SetValue 更新。",
			build: buildC10Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C11",
			name:  "CyProgressBar 进度条",
			desc:  "支持主色/完成/警告/错误色调与 450ms 动画的进度条。",
			build: buildC11Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C12",
			name:  "CyDescriptionGrid 描述网格",
			desc:  "按列权重排布的描述项网格，支持跨列与等宽数值样式。",
			build: buildC12Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C13",
			name:  "CyDescriptionList 描述列表",
			desc:  "kv/boxed/summary/chip 多形态描述列表，支持行分隔与标签宽度。",
			build: buildC13Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C14",
			name:  "CyEmpty 空状态",
			desc:  "带图标、标题与描述的只读空状态占位，支持紧凑模式。",
			build: buildC14Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C15",
			name:  "CyAlert 提示条",
			desc:  "info/ok/warn/error 多类型提示条，支持摘要与动作按钮。",
			build: buildC15Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C16",
			name:  "CyDataTable 数据表格",
			desc:  "列宽加权分配的数据表格，支持高亮行、空态与长表告警。",
			build: buildC16Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C17",
			name:  "CyAvatar 头像",
			desc:  "文本首字或图标头像，支持尺寸与主/弱色调。",
			build: buildC17Preview,
		},
		{
			layer: "04 数据展示",
			id:    "C18",
			name:  "CyQrCode 二维码",
			desc:  "确定性演示矩阵二维码，支持尺寸、颜色与点击回调。",
			build: buildC18Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C19",
			name:  "CyButton 文字按钮",
			desc:  "primary/ghost/danger 等七种按钮形态，支持图标、尺寸与禁用态。",
			build: buildC19Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C20",
			name:  "CyIconButton 图标按钮",
			desc:  "八种图标按钮样式，支持选中态、角标与禁用态。",
			build: buildC20Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C21",
			name:  "CyChipGroup 筛选芯片组",
			desc:  "单值互斥筛选芯片组，支持数量/高度/间距与可选样式。",
			build: buildC21Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C22",
			name:  "CySegmentedTabs 分段标签页",
			desc:  "分段式互斥标签切换，支持 SetValue 与换行布局。",
			build: buildC22Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C23",
			name:  "CyOptionCardGroup 选项卡片组",
			desc:  "可跨列的选项卡片组，支持说明、禁用与选中标记。",
			build: buildC23Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C24",
			name:  "CyOptionButtonGroup 选项按钮组",
			desc:  "支持图标与多列等宽排布的选项按钮组。",
			build: buildC24Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C25",
			name:  "CyInput 输入框",
			desc:  "带标签、帮助、错误与校验函数的输入框，实现 CyField/CyValueField。",
			build: buildC25Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C26",
			name:  "CySelect 下拉选择",
			desc:  "带占位与字段错误态的下拉选择，实现 CyField。",
			build: buildC26Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C27",
			name:  "CySwitch 开关",
			desc:  "可带动画的开关控件，支持 SetChecked 与字段错误态。",
			build: buildC27Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C28",
			name:  "CyDateTrigger 日期触发器",
			desc:  "显示日期值的触发器，支持 sm/md/xs 尺寸与点击打开日历。",
			build: buildC28Preview,
		},
		{
			layer: "05 交互表单",
			id:    "C29",
			name:  "CyForm 表单",
			desc:  "基于跨列网格的表单容器，支持字段校验汇总、动作栏与全量错误清理。",
			build: buildC29Preview,
		},
		{
			layer: "06 反馈弹层",
			id:    "C30",
			name:  "CyOverlayHost 弹层宿主",
			desc:  "按 Z 序管理页面弹层与遮罩，支持按 ID 移除、前缀清除与点击遮罩回调。",
			build: buildC30Preview,
		},
		{
			layer: "06 反馈弹层",
			id:    "C31",
			name:  "CyDialog 通用弹窗",
			desc:  "带头部渐变、主体滚动与页脚操作区的通用弹窗。",
			build: buildC31Preview,
		},
		{
			layer: "06 反馈弹层",
			id:    "C32",
			name:  "CyConfirmDialog 确认弹窗",
			desc:  "危险/主色/成功确认弹窗，支持说明、信息行与双按钮动作。",
			build: buildC32Preview,
		},
		{
			layer: "06 反馈弹层",
			id:    "C33",
			name:  "CyChoiceDialog 选项弹窗",
			desc:  "单选选项弹窗，支持图标、选项描述与当前选中标记。",
			build: buildC33Preview,
		},
		{
			layer: "06 反馈弹层",
			id:    "C34",
			name:  "CyCalendarPicker 日历选择器",
			desc:  "周一起始的月历选择器，支持跨月切换、今天/清空与已选状态。",
			build: buildC34Preview,
		},
		{
			layer: "06 反馈弹层",
			id:    "C35",
			name:  "CyToastHost Toast 宿主",
			desc:  "右上角堆叠 Message Toast，支持类型、时长、操作按钮与自动消失。",
			build: buildC35Preview,
		},
		{
			layer: "07 业务",
			id:    "B01",
			name:  "LoginView 登录视图",
			desc:  "深色渐变全屏登录面板，含二维码登录、直接进入与演示入口显隐。",
			build: buildB01Preview,
		},
		{
			layer: "07 业务",
			id:    "B02",
			name:  "SelfCheckDialog 开机自检弹窗",
			desc:  "强制/非强制自检弹窗，展示检查项、摘要与接收端配置。",
			build: buildB02Preview,
		},
		{
			layer: "07 业务",
			id:    "B03",
			name:  "TasksView 任务页视图",
			desc:  "三列任务首页装配：当前任务、已接收、队列、统计与历史卡片。",
			build: buildB03Preview,
		},
		{
			layer: "07 业务",
			id:    "B04",
			name:  "DeviceView 设备页视图",
			desc:  "设备信息两列装配：横幅、摘要、身份、耗材与系统信息卡片。",
			build: buildB04Preview,
		},
		{
			layer: "07 业务",
			id:    "B05",
			name:  "SettingsView 设置页视图",
			desc:  "三列设置页装配：默认打印机、运行参数、纸张、用户与表单卡片。",
			build: buildB05Preview,
		},
		{
			layer: "07 业务",
			id:    "B06",
			name:  "LogsView 日志页视图",
			desc:  "单列日志页视图，配合分段标签在接收/打印/操作日志间切换。",
			build: buildB06Preview,
		},
		{
			layer: "07 业务",
			id:    "B07",
			name:  "DetailDialog 详情弹窗",
			desc:  "900 宽详情弹窗，按来源映射默认标题并提供长正文滚动。",
			build: buildB07Preview,
		},
		{
			layer: "07 业务",
			id:    "B08",
			name:  "HelpDialog 帮助弹窗",
			desc:  "两栏帮助弹窗：左侧目录、右侧正文滚动、底部分页器。",
			build: buildB08Preview,
		},
	}
}

func main() {
	a := app.New()
	th := ui.NewCyTheme(ui.CyThemeOptions{})
	a.Settings().SetTheme(th)

	pc := &previewContext{app: a, theme: th}
	w := a.NewWindow("TriwinFyneWidget · ui 组件预览")
	w.SetContent(buildPreviewUI(pc))
	w.Resize(fyne.NewSize(1366, 768))
	w.ShowAndRun()
}

// buildPreviewUI 组装左侧组件导航与右侧预览区。
func buildPreviewUI(pc *previewContext) fyne.CanvasObject {
	entries := previewEntries()

	sideTitle := widget.NewLabelWithStyle("ui 组件预览", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	sideSub := widget.NewLabel("组件 C01–C35 · 业务 B01–B08（共 43 项）")
	sideSub.Importance = widget.LowImportance

	list := widget.NewList(
		func() int { return len(entries) },
		func() fyne.CanvasObject { return widget.NewLabel("预览项") },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			e := entries[i]
			o.(*widget.Label).SetText(fmt.Sprintf("%s · %s  %s", e.layer, e.id, e.name))
		},
	)

	header := widget.NewLabelWithStyle("请选择组件", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	desc := widget.NewLabel("")
	desc.Wrapping = fyne.TextWrapWord
	desc.Importance = widget.LowImportance

	holder := container.NewStack()
	list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(entries) {
			return
		}
		e := entries[id]
		header.SetText(fmt.Sprintf("%s · %s  %s", e.layer, e.id, e.name))
		desc.SetText(e.desc)
		holder.Objects = []fyne.CanvasObject{container.NewPadded(e.build(pc))}
		holder.Refresh()
	}

	sidebar := container.NewBorder(
		container.NewVBox(sideTitle, sideSub, widget.NewSeparator()),
		nil, nil, nil,
		list,
	)
	left := container.NewStack(
		canvas.NewRectangle(ui.TokenColor(ui.Surface)),
		container.NewPadded(sidebar),
	)

	right := container.NewBorder(
		container.NewPadded(container.NewVBox(header, desc, widget.NewSeparator())),
		nil, nil, nil,
		holder,
	)

	split := container.NewHSplit(left, right)
	split.SetOffset(0.24)
	root := container.NewStack(
		canvas.NewRectangle(ui.TokenColor(ui.Bg)),
		split,
	)
	list.Select(0)
	return root
}
