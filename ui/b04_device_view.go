package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// B04 DeviceView 设备状态页装配（规格 §6.5 / 开发文档 §4、§5）。
//
// 视图只持有 5 张 C05 CyCard 引用并完成两列内容驱动网格装配：Row0 横幅卡跨两列，
// Row1 左列纵向三卡、右列系统信息卡。不持有业务状态，不采样、不启停定时器、
// 不管理弹层；采样刷新与模拟断开/恢复均由控制器驱动卡片子组件完成。

const (
	b04LogPrefix = "[B04] "

	// 两列列宽权重（规格 §6.5 / §6.9）：1fr : 1.15fr。
	b04ColWeightLeft  float32 = 1
	b04ColWeightRight float32 = 1.15

	// 卡片间距（规格 §6.9）：Wide/Medium 12，Compact 9。
	b04GapWide    float32 = 12
	b04GapCompact float32 = 9
)

// B04DeviceOptions 是 B04 DeviceView 的构造参数（同源规格附录 A / 使用说明 §5.1）。
type B04DeviceOptions struct {
	BannerCard   *CyCard // Row0 跨两列：当前识别设备横幅卡（隐藏卡头）
	SummaryCard  *CyCard // Row1 左列第 1 卡：设备状态摘要
	IdentityCard *CyCard // Row1 左列第 2 卡：设备身份信息
	CupsCard     *CyCard // Row1 左列第 3 卡：CUPS 打印队列
	SysInfoCard  *CyCard // Row1 右列：当前系统信息（7 分区）
}

// B04DeviceView 是 V2 设备状态页的两列复合视图（B04）。
type B04DeviceView struct {
	widget.BaseWidget

	bannerCard   *CyCard
	summaryCard  *CyCard
	identityCard *CyCard
	cupsCard     *CyCard
	sysInfoCard  *CyCard

	root    *CyRatioGridLayout
	leftCol *CyRatioGridLayout

	appliedGap    float32
	breakpointSet bool
}

// NewB04DeviceView 构造设备状态页视图；nil 卡片对应的网格单元留空并记 [B04] 调试日志。
func NewB04DeviceView(o B04DeviceOptions) *B04DeviceView {
	if o.BannerCard == nil {
		log.Printf("%sBannerCard is nil, corresponding grid cell left empty", b04LogPrefix)
	}
	if o.SummaryCard == nil {
		log.Printf("%sSummaryCard is nil, corresponding grid cell left empty", b04LogPrefix)
	}
	if o.IdentityCard == nil {
		log.Printf("%sIdentityCard is nil, corresponding grid cell left empty", b04LogPrefix)
	}
	if o.CupsCard == nil {
		log.Printf("%sCupsCard is nil, corresponding grid cell left empty", b04LogPrefix)
	}
	if o.SysInfoCard == nil {
		log.Printf("%sSysInfoCard is nil, corresponding grid cell left empty", b04LogPrefix)
	}

	gap := b04GapWide
	if cyIsCompact() {
		gap = b04GapCompact
	}
	v := &B04DeviceView{
		bannerCard:    o.BannerCard,
		summaryCard:   o.SummaryCard,
		identityCard:  o.IdentityCard,
		cupsCard:      o.CupsCard,
		sysInfoCard:   o.SysInfoCard,
		appliedGap:    gap,
		breakpointSet: true,
	}

	leftCells := make([]CyGridCell, 0, 3)
	if o.SummaryCard != nil {
		leftCells = append(leftCells, CyGridCell{Row: 0, Col: 0, Content: o.SummaryCard})
	}
	if o.IdentityCard != nil {
		leftCells = append(leftCells, CyGridCell{Row: 1, Col: 0, Content: o.IdentityCard})
	}
	if o.CupsCard != nil {
		leftCells = append(leftCells, CyGridCell{Row: 2, Col: 0, Content: o.CupsCard})
	}
	// 左列纵向三卡：行高全部按内容（auto），卡片间距 12（Compact 9）。
	v.leftCol = NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1},
		Rows: []CyGridRow{
			{Kind: "fixed", Value: 0},
			{Kind: "fixed", Value: 0},
			{Kind: "fixed", Value: 0},
		},
		Gap:   gap,
		Cells: leftCells,
	})

	rootRows := []CyGridRow{
		{Kind: "fixed", Value: 0}, // Row0 横幅卡：按内容高
		{Kind: "fixed", Value: 0}, // Row1 左列三卡 / 右列系统信息：按内容高
	}
	rootCells := make([]CyGridCell, 0, 3)
	if o.BannerCard != nil {
		rootCells = append(rootCells, CyGridCell{Row: 0, Col: 0, ColSpan: 2, Content: o.BannerCard})
	}
	if len(leftCells) > 0 {
		rootCells = append(rootCells, CyGridCell{Row: 1, Col: 0, Content: v.leftCol})
	}
	if o.SysInfoCard != nil {
		rootCells = append(rootCells, CyGridCell{Row: 1, Col: 1, Content: o.SysInfoCard})
	}
	v.root = NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{b04ColWeightLeft, b04ColWeightRight},
		Rows:    rootRows,
		Gap:     gap,
		Cells:   rootCells,
	})

	v.ExtendBaseWidget(v)
	return v
}

// applyBreakpoint 按规格 §6.9 调整卡片间距：Compact（主题紧凑或宽度 ≤1400）9，其余 12；
// 两列权重与内容驱动行高固定不变。仅在间距变化时调用 C04 SetGap。
func (v *B04DeviceView) applyBreakpoint(width float32) {
	if v == nil || v.root == nil || v.leftCol == nil {
		return
	}
	compact := cyIsCompact() || (width > 0 && width <= cyCompactMaxWidth)
	gap := b04GapWide
	if compact {
		gap = b04GapCompact
	}
	if !v.breakpointSet || v.appliedGap != gap {
		v.appliedGap = gap
		v.root.SetGap(gap)
		v.leftCol.SetGap(gap)
	}
	v.breakpointSet = true
}

// CreateRenderer 创建只承载根网格的渲染器。
func (v *B04DeviceView) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &cyB04DeviceViewRenderer{view: v}
	r.Refresh()
	return r
}

type cyB04DeviceViewRenderer struct {
	view *B04DeviceView
}

var _ fyne.WidgetRenderer = (*cyB04DeviceViewRenderer)(nil)

func (r *cyB04DeviceViewRenderer) Layout(size fyne.Size) {
	r.view.applyBreakpoint(size.Width)
	r.view.root.Resize(size)
}

func (r *cyB04DeviceViewRenderer) MinSize() fyne.Size {
	return r.view.root.MinSize()
}

func (r *cyB04DeviceViewRenderer) Refresh() {
	r.view.applyBreakpoint(r.view.Size().Width)
	r.view.root.Refresh()
}

func (r *cyB04DeviceViewRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.view.root}
}

func (r *cyB04DeviceViewRenderer) Destroy() {}
