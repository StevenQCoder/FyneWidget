package ui

import (
	"math"

	"fyne.io/fyne/v2"
)

// cySpanCell 是跨列网格中的单元格：Span 为占列数（1..Columns），Wide=true 占满整行。
type cySpanCell struct {
	Object fyne.CanvasObject
	Span   int
	Wide   bool
}

// cySpanGridLayout 支持 Span/Wide 与横纵间距的等宽列网格布局（C12/C29 共用）。
// 所有列等宽；Span 超出剩余列时换行，Span>=Columns 或 Wide 独占一行。
type cySpanGridLayout struct {
	columns   int
	columnGap float32
	rowGap    float32
	cells     []cySpanCell

	// 最近一次 Layout 的布局结果，供同包测试与后续查询。
	placements []cySpanPlacement
	totalH     float32
}

type cySpanPlacement struct {
	Index int
	Row   int
	Col   int
	Span  int
	X     float32
	Y     float32
	W     float32
	H     float32
}

// newCySpanGridLayout 创建跨列网格布局；Columns 钳制 1–6，间距负值归零。
func newCySpanGridLayout(columns int, columnGap, rowGap float32, cells []cySpanCell) *cySpanGridLayout {
	l := &cySpanGridLayout{}
	l.SetColumns(columns)
	l.columnGap = cySpanGridNormalizeGap(columnGap)
	l.rowGap = cySpanGridNormalizeGap(rowGap)
	l.cells = append([]cySpanCell(nil), cells...)
	return l
}

func cySpanGridNormalizeGap(v float32) float32 {
	if v < 0 || math.IsNaN(float64(v)) {
		return 0
	}
	return v
}

func cySpanGridClampColumns(n int) int {
	if n < 1 {
		return 1
	}
	if n > 6 {
		return 6
	}
	return n
}

// SetColumns 更新列数（越界钳制 1–6）。
func (l *cySpanGridLayout) SetColumns(n int) {
	l.columns = cySpanGridClampColumns(n)
}

// SetCells 更新单元格集合，调用方随后应触发 Refresh。
func (l *cySpanGridLayout) SetCells(cells []cySpanCell) {
	l.cells = append([]cySpanCell(nil), cells...)
}

// SetGaps 更新列间距与行间距（负值归零）。
func (l *cySpanGridLayout) SetGaps(columnGap, rowGap float32) {
	l.columnGap = cySpanGridNormalizeGap(columnGap)
	l.rowGap = cySpanGridNormalizeGap(rowGap)
}

func (l *cySpanGridLayout) columnsForWidth() int {
	return cySpanGridClampColumns(l.columns)
}

// place 计算所有单元格的位置与行高；仅在 Layout/MinSize 时调用。
func (l *cySpanGridLayout) place(size fyne.Size) {
	cols := l.columnsForWidth()
	cg := l.columnGap
	rg := l.rowGap
	colW := float32(0)
	if cols > 0 {
		colW = (size.Width - cg*float32(cols-1)) / float32(cols)
		if colW < 0 {
			colW = 0
		}
	}

	type rowInfo struct {
		items []int
		span  []int
	}
	var rows []rowInfo
	cur := rowInfo{}
	col := 0
	flush := func() {
		if len(cur.items) > 0 {
			rows = append(rows, cur)
			cur = rowInfo{}
			col = 0
		}
	}
	for i, cell := range l.cells {
		if cell.Object == nil {
			continue
		}
		span := cell.Span
		if span <= 0 {
			span = 1
		}
		if cell.Wide || span >= cols {
			span = cols
			flush()
			cur.items = append(cur.items, i)
			cur.span = append(cur.span, span)
			flush()
			continue
		}
		if col+span > cols {
			flush()
		}
		cur.items = append(cur.items, i)
		cur.span = append(cur.span, span)
		col += span
	}
	flush()

	placements := make([]cySpanPlacement, 0, len(l.cells))
	y := float32(0)
	for r, row := range rows {
		rowH := float32(0)
		for _, idx := range row.items {
			m := l.cells[idx].Object.MinSize()
			if m.Height > rowH {
				rowH = m.Height
			}
		}
		xCol := 0
		for k, idx := range row.items {
			span := row.span[k]
			x := float32(xCol)*colW + float32(xCol)*cg
			w := float32(span)*colW + float32(span-1)*cg
			placements = append(placements, cySpanPlacement{
				Index: idx,
				Row:   r,
				Col:   xCol,
				Span:  span,
				X:     x,
				Y:     y,
				W:     w,
				H:     rowH,
			})
			xCol += span
		}
		y += rowH
		if r < len(rows)-1 {
			y += rg
		}
	}
	l.placements = placements
	l.totalH = y
}

// Layout 按给定尺寸放置单元格（调用方传入的对象顺序需与 cells 一致，仅用于兼容 fyne.Layout）。
func (l *cySpanGridLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	l.place(size)
	for _, p := range l.placements {
		obj := l.cells[p.Index].Object
		if obj == nil {
			continue
		}
		obj.Move(fyne.NewPos(p.X, p.Y))
		obj.Resize(fyne.NewSize(p.W, p.H))
	}
}

// MinSize 估算最小尺寸：列宽取单列单元格最大 MinSize 宽，高度按行累加。
func (l *cySpanGridLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	cols := l.columnsForWidth()
	colW := float32(0)
	maxH := float32(0)
	for _, cell := range l.cells {
		if cell.Object == nil {
			continue
		}
		m := cell.Object.MinSize()
		span := cell.Span
		if span <= 0 {
			span = 1
		}
		if cell.Wide || span >= cols {
			span = cols
		}
		perCol := (m.Width - l.columnGap*float32(span-1)) / float32(span)
		if perCol > colW {
			colW = perCol
		}
		if m.Height > maxH {
			maxH = m.Height
		}
	}
	width := colW*float32(cols) + l.columnGap*float32(cols-1)
	if width < 0 {
		width = 0
	}
	return fyne.NewSize(width, maxH)
}

// Placement 返回最近一次布局中指定索引单元格的位置信息。
func (l *cySpanGridLayout) Placement(index int) (cySpanPlacement, bool) {
	for _, p := range l.placements {
		if p.Index == index {
			return p, true
		}
	}
	return cySpanPlacement{}, false
}

// CellCount 返回单元格总数。
func (l *cySpanGridLayout) CellCount() int { return len(l.cells) }
