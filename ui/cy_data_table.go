package ui

import (
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// C16 CyDataTable 数据表格（规格 §5 C16 / 附录 A C16）。
//
// 固定表头 + 可滚动行区（非虚拟化），行高 ≥42；支持列宽/权重/对齐、Dense、
// 首行高亮、行内任意组件（Cells）与整行点击；空行集合渲染 EmptyView。

const (
	cyTableHeaderHeightDefault float32 = 34
	cyTableHeaderHeightMin     float32 = 28
	cyTableRowMinHeightDefault float32 = 40
	cyTableRowMinHeightMin     float32 = 36
	cyTableRowMinHeightMax     float32 = 64
	cyTableRowTouchMin         float32 = 42
	cyTableRowLimit            int     = 100
	cyTableFixedMinWidth       float32 = 32
	cyTableWeightMinWidth      float32 = 80
	cyTableHeaderFontSize      float32 = 12
)

// 规格 §5 C16 声明的组件私有色值（集中声明，禁止散落硬编码）。
var (
	cyTableRowHighlightBg        = color.NRGBA{R: 0xff, G: 0xfa, B: 0xf2, A: 0xff} // 首行浅琥珀底 #fffaf2
	cyTableRowHighlightPressedBg = color.NRGBA{R: 0xff, G: 0xf6, B: 0xe8, A: 0xff} // 高亮行按下 #fff6e8
	cyTableRowPressedBg          = color.NRGBA{R: 0xe6, G: 0xf0, B: 0xff, A: 0xff} // 行按压态 #e6f0ff
	cyTableRowHoverBg            = color.NRGBA{R: 0xf2, G: 0xf8, B: 0xff, A: 0xff} // 行 hover 态 #f2f8ff（DEMO .row-click:hover）
	cyTableRowDivider            = color.NRGBA{R: 0xee, G: 0xf1, B: 0xf6, A: 0xff} // 行底分隔 #eef1f6
)

// TableColumn 是列定义（附录 A 冻结）。
type TableColumn struct {
	Key, Title         string
	Width, Weight      float32
	Align, HeaderAlign string
}

// TableRow 是行数据（附录 A 冻结）；Cells 的 key 对应列 Key，值可为任意组件。
type TableRow struct {
	ID        string
	Cells     map[string]fyne.CanvasObject
	Highlight bool
}

// CyDataTableOptions 是 C16 CyDataTable 的构造参数（使用说明 §5.1）。
//
// 说明：Go 布尔零值为 false；Dense 默认 true 与 ShowHeader 默认 true 需由调用方显式传入
// （与 C05 CyCard.Scrollable 的处理一致，不增删冻结字段）。
type CyDataTableOptions struct {
	Columns         []TableColumn
	Rows            []TableRow
	OnRowTapped     func(id string)
	Dense           bool
	HeaderHeight    float32
	RowMinHeight    float32
	ShowHeader      bool
	HighlightTopRow bool
	EmptyView       fyne.CanvasObject
	A11yLabel       string
}

// CyDataTable 是数据表格组件。
type CyDataTable struct {
	widget.BaseWidget

	columns         []TableColumn
	rows            []TableRow
	onRowTapped     func(id string)
	dense           bool
	headerHeight    float32
	rowMinHeight    float32
	showHeader      bool
	highlightTopRow bool
	emptyView       fyne.CanvasObject
	a11yLabel       string

	rowWidgets []*cyTableRow
	body       *cyTableBody
	scroll     *container.Scroll
	rend       *cyDataTableRenderer
}

// NewCyDataTable 构造数据表格。
func NewCyDataTable(o CyDataTableOptions) *CyDataTable {
	columns := cyTableNormalizeColumns(o.Columns)
	empty := o.EmptyView
	if empty == nil {
		empty = NewCyEmpty(CyEmptyOptions{Icon: "box", Title: cyTr("table.empty")})
	}
	t := &CyDataTable{
		columns:         columns,
		onRowTapped:     o.OnRowTapped,
		dense:           o.Dense,
		headerHeight:    cyTableNormalizeHeaderHeight(o.HeaderHeight),
		rowMinHeight:    cyTableNormalizeRowMinHeight(o.RowMinHeight),
		showHeader:      o.ShowHeader,
		highlightTopRow: o.HighlightTopRow,
		emptyView:       empty,
		a11yLabel:       o.A11yLabel,
	}
	t.ExtendBaseWidget(t)
	t.applyRows(o.Rows)
	return t
}

// SetRows 替换数据行并重建行容器；空集合渲染 EmptyView；超过 100 行仅告警并全量渲染，不截断。
// 数据变化后滚动位置重置到顶部。
func (t *CyDataTable) SetRows(rows []TableRow) {
	t.applyRows(rows)
	if t.scroll != nil {
		t.scroll.Offset = fyne.NewPos(0, 0)
		t.scroll.Refresh()
	}
	t.Refresh()
}

func (t *CyDataTable) applyRows(rows []TableRow) {
	t.rows = append([]TableRow(nil), rows...)
	if len(t.rows) > cyTableRowLimit {
		log.Printf("[C16] warning: %d rows exceed %d; rendering all rows without truncation (non-virtualized)",
			len(t.rows), cyTableRowLimit)
	}
	t.rowWidgets = make([]*cyTableRow, len(t.rows))
	for i, row := range t.rows {
		highlighted := row.Highlight || (i == 0 && t.highlightTopRow)
		t.rowWidgets[i] = newCyTableRow(t, row, i, highlighted, i == len(t.rows)-1)
	}
	if t.body != nil {
		t.body.SetRows(t.rowWidgets)
	}
}

func cyTableNormalizeColumns(cols []TableColumn) []TableColumn {
	out := make([]TableColumn, len(cols))
	for i, c := range cols {
		if c.Width < 0 {
			log.Printf("[C16] column %q negative Width %v, treated as weight column", c.Key, c.Width)
			c.Width = 0
		}
		if c.Width == 0 {
			if c.Weight < 0 {
				log.Printf("[C16] column %q negative Weight %v, fallback to 1", c.Key, c.Weight)
				c.Weight = 1
			}
			if c.Weight == 0 {
				c.Weight = 1
			}
		}
		alignRaw := c.Align
		c.Align = cyTableNormalizeAlign(alignRaw, c.Key, "Align")
		if c.HeaderAlign == "" {
			c.HeaderAlign = c.Align
		} else {
			c.HeaderAlign = cyTableNormalizeAlign(c.HeaderAlign, c.Key, "HeaderAlign")
		}
		out[i] = c
	}
	return out
}

func cyTableNormalizeAlign(align, key, field string) string {
	switch align {
	case "", "left":
		return "left"
	case "right", "center":
		return align
	default:
		log.Printf("[C16] column %q invalid %s %q, fallback to %q", key, field, align, "left")
		return "left"
	}
}

func cyTableNormalizeHeaderHeight(h float32) float32 {
	if h == 0 {
		return cyTableHeaderHeightDefault
	}
	if math.IsNaN(float64(h)) || h < cyTableHeaderHeightMin {
		log.Printf("[C16] invalid HeaderHeight %v, fallback to %v", h, cyTableHeaderHeightDefault)
		return cyTableHeaderHeightDefault
	}
	return h
}

func cyTableNormalizeRowMinHeight(h float32) float32 {
	if h == 0 {
		return cyTableRowMinHeightDefault
	}
	if math.IsNaN(float64(h)) {
		log.Printf("[C16] invalid RowMinHeight %v, fallback to %v", h, cyTableRowMinHeightDefault)
		return cyTableRowMinHeightDefault
	}
	if h < cyTableRowMinHeightMin {
		log.Printf("[C16] RowMinHeight %v below minimum %v, clamped", h, cyTableRowMinHeightMin)
		return cyTableRowMinHeightMin
	}
	if h > cyTableRowMinHeightMax {
		log.Printf("[C16] RowMinHeight %v above maximum %v, clamped", h, cyTableRowMinHeightMax)
		return cyTableRowMinHeightMax
	}
	return h
}

// cellPadding 返回单元格左右/上下内边距（规格 §5 C16 样式与断点行为）。
func (t *CyDataTable) cellPadding() (padH, padV float32) {
	compact := cyIsCompact()
	if t.dense {
		if compact {
			return 6, 6
		}
		return 10, 7
	}
	if compact {
		return 10, 7
	}
	return 14, 9
}

// effectiveRowMinHeight 触摸友好下限：行高 ≥42（规格 §5 C16 验收）。
func (t *CyDataTable) effectiveRowMinHeight() float32 {
	h := t.rowMinHeight
	if h < cyTableRowTouchMin {
		h = cyTableRowTouchMin
	}
	return h
}

func cyTableTextAlign(align string) fyne.TextAlign {
	switch align {
	case "right":
		return fyne.TextAlignTrailing
	case "center":
		return fyne.TextAlignCenter
	default:
		return fyne.TextAlignLeading
	}
}

// cyTableColumnWidths 列宽算法：固定 Width 列先分走；若固定总宽 > 总宽则按比例压缩（最小 32）；
// 剩余宽度按 Weight 比例分给权重列（Weight 缺省 1）。
func cyTableColumnWidths(columns []TableColumn, total float32) []float32 {
	widths := make([]float32, len(columns))
	if len(columns) == 0 {
		return widths
	}
	if total < 0 {
		total = 0
	}
	hasFixed := make([]bool, len(columns))
	var sumFixed float32
	for i, c := range columns {
		if c.Width > 0 {
			hasFixed[i] = true
			sumFixed += c.Width
		}
	}
	remaining := total
	if sumFixed > 0 {
		scale := float32(1)
		compress := sumFixed > total
		if compress && sumFixed > 0 {
			scale = total / sumFixed
		}
		for i, c := range columns {
			if !hasFixed[i] {
				continue
			}
			w := c.Width * scale
			if compress && w < cyTableFixedMinWidth {
				w = cyTableFixedMinWidth
			}
			widths[i] = w
			remaining -= w
		}
	}
	if remaining < 0 {
		remaining = 0
	}
	var weightSum float32
	for i, c := range columns {
		if hasFixed[i] {
			continue
		}
		w := c.Weight
		if w <= 0 {
			w = 1
		}
		weightSum += w
	}
	if weightSum > 0 {
		for i, c := range columns {
			if hasFixed[i] {
				continue
			}
			w := c.Weight
			if w <= 0 {
				w = 1
			}
			widths[i] = remaining * w / weightSum
		}
	}
	return widths
}
