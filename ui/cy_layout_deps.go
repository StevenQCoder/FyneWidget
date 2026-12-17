package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// 本文件提供 02 布局分组（C03–C06）编译与运行所需的最小依赖壳：
// C07 CyTopBar、C30 CyOverlayHost 的接口与规格附录 A 保持一致，
// 待其所属分组实现后由对应组件文件替换/扩展。布局组件不得修改本文件。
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

// ---------------- C30 CyOverlayHost（最小依赖壳） ----------------

type CyOverlayHostOptions struct {
	MaxWidthRatio  float32
	MaxHeightRatio float32
}

type CyOverlayHost struct {
	widget.BaseWidget
}

func NewCyOverlayHost(o CyOverlayHostOptions) *CyOverlayHost {
	h := &CyOverlayHost{}
	h.ExtendBaseWidget(h)
	return h
}

func (h *CyOverlayHost) CreateRenderer() fyne.WidgetRenderer {
	h.ExtendBaseWidget(h)
	return widget.NewSimpleRenderer(container.NewStack())
}
