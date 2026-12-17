package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// B03 TasksView 打印任务页装配（规格 §6.4 / 开发文档 §4、§5）。
//
// 视图只持有 5 张 C05 CyCard 引用并完成三列加权网格装配，不持有业务状态、
// 不监听事件、不修改卡片内部；数据与交互全部由控制器驱动各卡片子组件。

const (
	b03LogPrefix = "[B03] "

	// 三列列宽权重（规格 §6.4 / §6.9）：.92fr : 1.5fr : .92fr。
	b03ColWeightLeft   float32 = 0.92
	b03ColWeightCenter float32 = 1.5
	b03ColWeightRight  float32 = 0.92

	// 网格间距与左/右列首行高（规格 §6.4 / §6.9）。
	b03GapWide         float32 = 12
	b03GapCompact      float32 = 9
	b03FirstRowWide    float32 = 256
	b03FirstRowCompact float32 = 242
	b03QueueRowWeight  float32 = 1
	b03FirstRowFixed   float32 = 0
)

// B03TasksOptions 是 B03 TasksView 的构造参数（同源规格附录 A / 使用说明 §5.1）。
type B03TasksOptions struct {
	CurrentCard  *CyCard // A 当前正在执行（左列 Row0）
	ReceivedCard *CyCard // B 已接收发货任务（左列 Row1）
	QueueCard    *CyCard // C 即将执行的打印队列（中列，跨满整列）
	StatsCard    *CyCard // D 统计信息（右列 Row0，按内容高）
	HistoryCard  *CyCard // E 已完成 / 已拦截（右列 Row1）
	Compact      bool    // ≤1400 断点：Gap 9、首行高 242
}

// B03TasksView 是 V1 打印任务页的三列复合视图（B03）。
type B03TasksView struct {
	widget.BaseWidget

	compact      bool
	currentCard  *CyCard
	receivedCard *CyCard
	queueCard    *CyCard
	statsCard    *CyCard
	historyCard  *CyCard

	root     *CyRatioGridLayout
	leftCol  *CyRatioGridLayout
	rightCol *CyRatioGridLayout

	appliedGap    float32
	appliedTopH   float32
	breakpointSet bool
}

// NewB03TasksView 构造打印任务页视图；nil 卡片对应的网格单元留空并记 [B03] 调试日志。
func NewB03TasksView(o B03TasksOptions) *B03TasksView {
	if o.CurrentCard == nil {
		log.Printf("%sCurrentCard is nil, corresponding grid cell left empty", b03LogPrefix)
	}
	if o.ReceivedCard == nil {
		log.Printf("%sReceivedCard is nil, corresponding grid cell left empty", b03LogPrefix)
	}
	if o.QueueCard == nil {
		log.Printf("%sQueueCard is nil, corresponding grid cell left empty", b03LogPrefix)
	}
	if o.StatsCard == nil {
		log.Printf("%sStatsCard is nil, corresponding grid cell left empty", b03LogPrefix)
	}
	if o.HistoryCard == nil {
		log.Printf("%sHistoryCard is nil, corresponding grid cell left empty", b03LogPrefix)
	}

	gap := b03GapWide
	topH := b03FirstRowWide
	if o.Compact {
		gap = b03GapCompact
		topH = b03FirstRowCompact
	}

	v := &B03TasksView{
		compact:       o.Compact,
		currentCard:   o.CurrentCard,
		receivedCard:  o.ReceivedCard,
		queueCard:     o.QueueCard,
		statsCard:     o.StatsCard,
		historyCard:   o.HistoryCard,
		appliedGap:    gap,
		appliedTopH:   topH,
		breakpointSet: true,
	}

	leftCells := make([]CyGridCell, 0, 2)
	if o.CurrentCard != nil {
		leftCells = append(leftCells, CyGridCell{Row: 0, Col: 0, Content: o.CurrentCard})
	}
	if o.ReceivedCard != nil {
		leftCells = append(leftCells, CyGridCell{Row: 1, Col: 0, Content: o.ReceivedCard})
	}
	v.leftCol = NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1},
		Rows: []CyGridRow{
			{Kind: "fixed", Value: topH},
			{Kind: "weight", Value: b03QueueRowWeight},
		},
		Gap:   gap,
		Cells: leftCells,
	})

	rightCells := make([]CyGridCell, 0, 2)
	if o.StatsCard != nil {
		rightCells = append(rightCells, CyGridCell{Row: 0, Col: 0, Content: o.StatsCard})
	}
	if o.HistoryCard != nil {
		rightCells = append(rightCells, CyGridCell{Row: 1, Col: 0, Content: o.HistoryCard})
	}
	v.rightCol = NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1},
		Rows: []CyGridRow{
			{Kind: "fixed", Value: b03FirstRowFixed}, // 行 0 按内容高（auto）
			{Kind: "weight", Value: b03QueueRowWeight},
		},
		Gap:   gap,
		Cells: rightCells,
	})

	rootCells := make([]CyGridCell, 0, 3)
	if len(leftCells) > 0 {
		rootCells = append(rootCells, CyGridCell{Row: 0, Col: 0, Content: v.leftCol})
	}
	if o.QueueCard != nil {
		rootCells = append(rootCells, CyGridCell{Row: 0, Col: 1, Content: o.QueueCard})
	}
	if len(rightCells) > 0 {
		rootCells = append(rootCells, CyGridCell{Row: 0, Col: 2, Content: v.rightCol})
	}
	v.root = NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{b03ColWeightLeft, b03ColWeightCenter, b03ColWeightRight},
		Rows:    []CyGridRow{{Kind: "weight", Value: b03QueueRowWeight}},
		Gap:     gap,
		Cells:   rootCells,
	})

	v.ExtendBaseWidget(v)
	return v
}

// applyBreakpoint 按规格 §6.4/§6.9 调整三列网格间距、嵌套行间距与左列首行高：
// Compact（Compact 参数或宽度 ≤1400）Gap 9 / 首行 242；Medium（1401–1500）首行 242；
// Wide（>1500）Gap 12 / 首行 256。仅在参数变化时调用 C04 Set*。
func (v *B03TasksView) applyBreakpoint(width float32) {
	if v == nil || v.root == nil || v.leftCol == nil || v.rightCol == nil {
		return
	}
	compact := v.compact
	if !compact && width > 0 && width <= cyCompactMaxWidth {
		compact = true
	}
	gap := b03GapWide
	if compact {
		gap = b03GapCompact
	}
	topH := b03FirstRowWide
	if compact || (width > 0 && width <= cyMediumMaxWidth) {
		topH = b03FirstRowCompact
	}

	if !v.breakpointSet || v.appliedGap != gap {
		v.appliedGap = gap
		v.root.SetGap(gap)
		v.leftCol.SetGap(gap)
		v.rightCol.SetGap(gap)
	}
	if !v.breakpointSet || v.appliedTopH != topH {
		v.appliedTopH = topH
		v.leftCol.SetRows([]CyGridRow{
			{Kind: "fixed", Value: topH},
			{Kind: "weight", Value: b03QueueRowWeight},
		})
	}
	v.breakpointSet = true
}

// CreateRenderer 创建只承载根网格的渲染器。
func (v *B03TasksView) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &cyB03TasksViewRenderer{view: v}
	r.Refresh()
	return r
}

type cyB03TasksViewRenderer struct {
	view *B03TasksView
}

var _ fyne.WidgetRenderer = (*cyB03TasksViewRenderer)(nil)

func (r *cyB03TasksViewRenderer) Layout(size fyne.Size) {
	r.view.applyBreakpoint(size.Width)
	r.view.root.Resize(size)
}

func (r *cyB03TasksViewRenderer) MinSize() fyne.Size {
	return r.view.root.MinSize()
}

func (r *cyB03TasksViewRenderer) Refresh() {
	r.view.applyBreakpoint(r.view.Size().Width)
	r.view.root.Refresh()
}

func (r *cyB03TasksViewRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.view.root}
}

func (r *cyB03TasksViewRenderer) Destroy() {}
