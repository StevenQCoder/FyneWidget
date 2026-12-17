package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// 本文件提供 02 布局分组（C03–C06）编译与运行所需的 C07 CyTopBar 最小依赖壳，
// 待 C07 实现后由 ui/cy_top_bar.go 替换并删除本文件。C30 CyOverlayHost 已正式实现。
// C02 CyIcon 已由 ui/cy_icon.go 正式实现。

// ---------------- C07 CyTopBar（最小依赖壳） ----------------

type CyTopBarState struct {
	AutoRun     bool
	LastAutoAt  string
	SourceText  string
	SourceTone  string
	PrinterText string
	ActiveView  string
	NavBadge    map[string]int
}

type CyTopBarOptions struct {
	BrandLogo   fyne.CanvasObject
	BrandName   string
	BrandSub    string
	AutoRun     bool
	LastAutoAt  string
	SourceText  string
	SourceTone  string
	PrinterText string
	ClockText   string
	ActiveView  string
	NavBadge    int
	ShowMeta    bool
	OnAction    func(key string)
}

type CyTopBar struct {
	widget.BaseWidget
}

func NewCyTopBar(o CyTopBarOptions) *CyTopBar {
	b := &CyTopBar{}
	b.ExtendBaseWidget(b)
	return b
}

func (b *CyTopBar) SetState(s CyTopBarState) {}

func (b *CyTopBar) SetClockText(text string) {}

func (b *CyTopBar) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	rect := canvas.NewRectangle(TokenColor(Bar))
	rect.SetMinSize(fyne.NewSize(0, 76))
	return widget.NewSimpleRenderer(rect)
}
