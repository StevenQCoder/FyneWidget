package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/triwin/TriwinFyneWidget/ui"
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

// previewEntries 按分层列出已完成的 01-basic 与 02-layout 组件。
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
	sideSub := widget.NewLabel("01 基础 · 02 布局（C01–C06）")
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
