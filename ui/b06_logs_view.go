package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// B06 LogsView 系统日志页（规格 §6.7 / 附录 A B06）。
//
// 单卡满屏复合视图：内部使用 C04 CyRatioGridLayout（Columns:[1], Rows:[1], Gap:12）
// 承载控制器注入的一张 C05 CyCard。视图不持有业务状态、不监听事件、不装配查询区或结果表。

const (
	b06LogsLogPrefix = "[B06] "
	b06LogsGridGap   = float32(12)
)

// B06LogsOptions 是 B06LogsView 的构造参数（规格附录 A B06 / 开发文档 §4）。
type B06LogsOptions struct {
	// LogsCard 为系统日志卡（HeaderTools=C22，Body 随 Tab 由控制器更新）。
	LogsCard *CyCard
}

// B06LogsView 是 V4 系统日志页：单卡满屏布局容器。
type B06LogsView struct {
	widget.BaseWidget

	card *CyCard
	grid *CyRatioGridLayout
	rend *b06LogsViewRenderer
}

// NewB06LogsView 构造系统日志页视图；LogsCard 为 nil 时返回空容器并记录调试日志。
func NewB06LogsView(o B06LogsOptions) *B06LogsView {
	v := &B06LogsView{card: o.LogsCard}
	if o.LogsCard == nil {
		log.Printf("%sLogsCard is nil, view is an empty container", b06LogsLogPrefix)
		v.ExtendBaseWidget(v)
		return v
	}
	v.grid = NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1},
		Rows:    []CyGridRow{{Kind: "weight", Value: 1}},
		Gap:     b06LogsGridGap,
		Cells: []CyGridCell{{
			Row:     0,
			Col:     0,
			RowSpan: 1,
			ColSpan: 1,
			Content: o.LogsCard,
		}},
	})
	v.ExtendBaseWidget(v)
	return v
}

// CreateRenderer 创建视图渲染器：仅承载单列网格（nil 卡时为空对象列表）。
func (v *B06LogsView) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &b06LogsViewRenderer{view: v, grid: v.grid}
	if v.grid != nil {
		r.objects = []fyne.CanvasObject{v.grid}
	}
	v.rend = r
	return r
}

type b06LogsViewRenderer struct {
	view    *B06LogsView
	grid    *CyRatioGridLayout
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b06LogsViewRenderer)(nil)

// Layout 让 C04 单列网格占满视图；网格按 1fr 分配将日志卡铺满可用区域。
func (r *b06LogsViewRenderer) Layout(size fyne.Size) {
	if r.grid == nil {
		return
	}
	r.grid.Move(fyne.NewPos(0, 0))
	r.grid.Resize(size)
}

func (r *b06LogsViewRenderer) MinSize() fyne.Size {
	if r.grid == nil {
		return fyne.Size{}
	}
	return r.grid.MinSize()
}

func (r *b06LogsViewRenderer) Refresh() {
	if r.grid != nil {
		r.grid.Refresh()
	}
}

func (r *b06LogsViewRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *b06LogsViewRenderer) Destroy() {}
