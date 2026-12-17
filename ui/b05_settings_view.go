package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// B05 SettingsView 系统设置页装配（规格 §6.6 / §6.9 / 开发文档 B05）。
//
// 根 C04 三列加权网格（Wide .8:1.05:1.05，Compact .75:1.12:1.05，Rows [1fr]，
// Gap 12 / Compact 9）：左列两卡等分高度（默认打印机设备、运行与接收配置），
// 中列单卡满高（打印机与纸张配置），右列两卡纵向（用户卡按内容高、表单卡占余量）。
// 视图只持有控制器注入的 5 张 C05 CyCard 引用，不持有业务状态、不监听事件、
// 不执行联动与校验；nil 卡片对应的槽位留空并记录 [B05] 调试日志。

const (
	b05LogPrefix = "[B05] "

	// 三列列宽权重（规格 §6.6 / §6.9）：Wide .8fr : 1.05fr : 1.05fr。
	b05ColWeightLeftWide   float32 = 0.8
	b05ColWeightCenterWide float32 = 1.05
	b05ColWeightRightWide  float32 = 1.05

	// Compact（≤1400）：.75fr : 1.12fr : 1.05fr。
	b05ColWeightLeftCompact   float32 = 0.75
	b05ColWeightCenterCompact float32 = 1.12
	b05ColWeightRightCompact  float32 = 1.05

	// 卡片间距：Wide 12 / Compact 9。
	b05GapWide    float32 = 12
	b05GapCompact float32 = 9

	b05RowWeight float32 = 1
)

// B05SettingsOptions 是 B05 SettingsView 的构造参数（规格附录 A / 使用说明 §5.1）。
type B05SettingsOptions struct {
	DefaultPrinterCard *CyCard // 左列 1：默认打印机设备
	RuntimeCard        *CyCard // 左列 2：运行与接收配置
	PaperCard          *CyCard // 中列：打印机与纸张配置
	UserCard           *CyCard // 右列 1：当前登录用户（按内容高）
	FormCard           *CyCard // 右列 2：打印任务数据获取接口（占余量）
	Compact            bool    // ≤1400 列宽比与间距
}

// B05SettingsView 是 V3 系统设置页的三列复合视图（B05）。
type B05SettingsView struct {
	widget.BaseWidget

	compact            bool
	defaultPrinterCard *CyCard
	runtimeCard        *CyCard
	paperCard          *CyCard
	userCard           *CyCard
	formCard           *CyCard

	root     *CyRatioGridLayout
	leftCol  *CyRatioGridLayout
	rightCol *CyRatioGridLayout

	appliedCompact bool
	bpInitialized  bool
	rend           *b05SettingsViewRenderer
}

// NewB05SettingsView 构造系统设置页视图；nil 卡片对应的网格槽位留空并记 [B05] 调试日志。
func NewB05SettingsView(o B05SettingsOptions) *B05SettingsView {
	if o.DefaultPrinterCard == nil {
		log.Printf("%sDefaultPrinterCard is nil, corresponding grid cell left empty", b05LogPrefix)
	}
	if o.RuntimeCard == nil {
		log.Printf("%sRuntimeCard is nil, corresponding grid cell left empty", b05LogPrefix)
	}
	if o.PaperCard == nil {
		log.Printf("%sPaperCard is nil, corresponding grid cell left empty", b05LogPrefix)
	}
	if o.UserCard == nil {
		log.Printf("%sUserCard is nil, corresponding grid cell left empty", b05LogPrefix)
	}
	if o.FormCard == nil {
		log.Printf("%sFormCard is nil, corresponding grid cell left empty", b05LogPrefix)
	}

	compact := o.Compact || cyIsCompact()
	cols, gap := b05Columns(compact)
	v := &B05SettingsView{
		compact:            o.Compact,
		defaultPrinterCard: o.DefaultPrinterCard,
		runtimeCard:        o.RuntimeCard,
		paperCard:          o.PaperCard,
		userCard:           o.UserCard,
		formCard:           o.FormCard,
		appliedCompact:     compact,
		bpInitialized:      true,
	}

	// 左列：两张卡各占 1fr，均分可用高度。
	leftCells := make([]CyGridCell, 0, 2)
	if o.DefaultPrinterCard != nil {
		leftCells = append(leftCells, CyGridCell{Row: 0, Col: 0, RowSpan: 1, ColSpan: 1, Content: o.DefaultPrinterCard})
	}
	if o.RuntimeCard != nil {
		leftCells = append(leftCells, CyGridCell{Row: 1, Col: 0, RowSpan: 1, ColSpan: 1, Content: o.RuntimeCard})
	}
	v.leftCol = NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1},
		Rows: []CyGridRow{
			{Kind: "weight", Value: b05RowWeight},
			{Kind: "weight", Value: b05RowWeight},
		},
		Gap:   gap,
		Cells: leftCells,
	})

	// 右列：用户卡按内容高（fixed 0），表单卡占余量（weight）。
	rightCells := make([]CyGridCell, 0, 2)
	if o.UserCard != nil {
		rightCells = append(rightCells, CyGridCell{Row: 0, Col: 0, RowSpan: 1, ColSpan: 1, Content: o.UserCard})
	}
	if o.FormCard != nil {
		rightCells = append(rightCells, CyGridCell{Row: 1, Col: 0, RowSpan: 1, ColSpan: 1, Content: o.FormCard})
	}
	v.rightCol = NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1},
		Rows: []CyGridRow{
			{Kind: "fixed", Value: 0},
			{Kind: "weight", Value: b05RowWeight},
		},
		Gap:   gap,
		Cells: rightCells,
	})

	// 根网格：三列单行 1fr，左列 / 中列 / 右列按顺序装配。
	rootCells := make([]CyGridCell, 0, 3)
	if len(leftCells) > 0 {
		rootCells = append(rootCells, CyGridCell{Row: 0, Col: 0, RowSpan: 1, ColSpan: 1, Content: v.leftCol})
	}
	if o.PaperCard != nil {
		rootCells = append(rootCells, CyGridCell{Row: 0, Col: 1, RowSpan: 1, ColSpan: 1, Content: o.PaperCard})
	}
	if len(rightCells) > 0 {
		rootCells = append(rootCells, CyGridCell{Row: 0, Col: 2, RowSpan: 1, ColSpan: 1, Content: v.rightCol})
	}
	v.root = NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: cols,
		Rows:    []CyGridRow{{Kind: "weight", Value: b05RowWeight}},
		Gap:     gap,
		Cells:   rootCells,
	})

	v.ExtendBaseWidget(v)
	return v
}

func b05Columns(compact bool) (cols []float32, gap float32) {
	if compact {
		return []float32{
			b05ColWeightLeftCompact,
			b05ColWeightCenterCompact,
			b05ColWeightRightCompact,
		}, b05GapCompact
	}
	return []float32{
		b05ColWeightLeftWide,
		b05ColWeightCenterWide,
		b05ColWeightRightWide,
	}, b05GapWide
}

// applyBreakpoint 按规格 §6.6/§6.9 切换断点：Compact（Compact 参数、主题紧凑或宽度 ≤1400）
// 使用 .75/1.12/1.05 与 Gap 9，其余使用 .8/1.05/1.05 与 Gap 12。
// 仅在断点变化时更新 C04 SetColumns/SetGap，不重建子对象。
func (v *B05SettingsView) applyBreakpoint(width float32) {
	if v == nil || v.root == nil || v.leftCol == nil || v.rightCol == nil {
		return
	}
	compact := v.compact || cyIsCompact() || (width > 0 && width <= cyCompactMaxWidth)
	if v.bpInitialized && v.appliedCompact == compact {
		return
	}
	v.appliedCompact = compact
	v.bpInitialized = true
	cols, gap := b05Columns(compact)
	v.root.SetColumns(cols)
	v.root.SetGap(gap)
	v.leftCol.SetGap(gap)
	v.rightCol.SetGap(gap)
}

// CreateRenderer 创建只承载根网格的渲染器。
func (v *B05SettingsView) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &b05SettingsViewRenderer{view: v}
	v.rend = r
	return r
}

type b05SettingsViewRenderer struct {
	view    *B05SettingsView
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b05SettingsViewRenderer)(nil)

func (r *b05SettingsViewRenderer) Layout(size fyne.Size) {
	r.view.applyBreakpoint(size.Width)
	r.view.root.Move(fyne.NewPos(0, 0))
	r.view.root.Resize(size)
}

func (r *b05SettingsViewRenderer) MinSize() fyne.Size {
	return r.view.root.MinSize()
}

func (r *b05SettingsViewRenderer) Refresh() {
	r.view.applyBreakpoint(r.view.Size().Width)
	r.view.root.Refresh()
}

func (r *b05SettingsViewRenderer) Objects() []fyne.CanvasObject {
	if len(r.objects) != 1 || r.objects[0] != r.view.root {
		r.objects = []fyne.CanvasObject{r.view.root}
	}
	return r.objects
}

func (r *b05SettingsViewRenderer) Destroy() {}
