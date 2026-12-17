package ui

import (
	"log"
	"math"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

const (
	cyRatioGridDefaultGap     float32 = 12
	cyRatioGridMinGap         float32 = 0
	cyRatioGridMaxGap         float32 = 24
	cyRatioGridMaxColumns             = 4
	cyRatioGridDefaultWeight  float32 = 1
	cyRatioGridBreakpointWait         = 100 * time.Millisecond
)

// CyGridRow 描述网格的一行：Kind 为 "fixed"（固定 px，Value=0 表示按内容自适应）
// 或 "weight"（按权重分配剩余高度，Value>0）。
type CyGridRow struct {
	Kind  string
	Value float32
}

// CyGridCell 描述一个网格单元格：行列从 0 起，RowSpan/ColSpan 为跨度，Content 为内容对象。
type CyGridCell struct {
	Row, Col, RowSpan, ColSpan int
	Content                    fyne.CanvasObject
}

// CyRatioGridLayoutOptions 是 CyRatioGridLayout 的构造参数。
type CyRatioGridLayoutOptions struct {
	Columns      []float32
	Rows         []CyGridRow
	Gap          float32
	Cells        []CyGridCell
	OnBreakpoint func(Breakpoint)
}

type cyRatioGridCellEntry struct {
	index      int
	row        int
	col        int
	rowSpan    int
	colSpan    int
	content    fyne.CanvasObject
	oobLogged  bool
	clippedLog bool
	overlapLog bool
}

type cyRatioGridBreakpointState struct {
	mu           sync.Mutex
	hasBaseline  bool
	lastNotified Breakpoint
	pendingBP    Breakpoint
	timer        *time.Timer
	generation   uint64
	callback     func(Breakpoint)
}

// CyRatioGridLayout 是按列权重与行规则分配空间的加权网格容器（C04）。
type CyRatioGridLayout struct {
	widget.BaseWidget

	columns []float32
	rows    []CyGridRow
	gap     float32
	entries []cyRatioGridCellEntry
	objects []fyne.CanvasObject
	bp      cyRatioGridBreakpointState
}

// NewCyRatioGridLayout 创建加权网格布局容器。
// Columns 为空回退单列权重 1，长度超过 4 截断；Rows 为空回退单行权重 1；
// 构造时 Gap 为 0 视为默认 12，越界夹取到 [0,24]；单元格行列越界在布局时忽略并记录一次调试日志。
func NewCyRatioGridLayout(o CyRatioGridLayoutOptions) *CyRatioGridLayout {
	g := &CyRatioGridLayout{
		columns: cyRatioGridNormalizeColumns(o.Columns),
		rows:    cyRatioGridNormalizeRows(o.Rows),
		gap:     cyRatioGridInitialGap(o.Gap),
	}
	g.bp.callback = o.OnBreakpoint

	g.entries = make([]cyRatioGridCellEntry, 0, len(o.Cells))
	g.objects = make([]fyne.CanvasObject, 0, len(o.Cells))
	for i, c := range o.Cells {
		rs := c.RowSpan
		if rs <= 0 {
			cyRatioGridLogf("cell %d rowSpan %d <= 0, fallback to 1", i, c.RowSpan)
			rs = 1
		}
		cs := c.ColSpan
		if cs <= 0 {
			cyRatioGridLogf("cell %d colSpan %d <= 0, fallback to 1", i, c.ColSpan)
			cs = 1
		}
		g.entries = append(g.entries, cyRatioGridCellEntry{
			index:   i,
			row:     c.Row,
			col:     c.Col,
			rowSpan: rs,
			colSpan: cs,
			content: c.Content,
		})
		if c.Content != nil {
			g.objects = append(g.objects, c.Content)
		}
	}

	g.ExtendBaseWidget(g)
	return g
}

func cyRatioGridLogf(format string, args ...any) {
	log.Printf("[C04] "+format, args...)
}

func cyRatioGridNormalizeColumns(cols []float32) []float32 {
	if len(cols) == 0 {
		return []float32{cyRatioGridDefaultWeight}
	}
	limit := len(cols)
	if limit > cyRatioGridMaxColumns {
		cyRatioGridLogf("columns length %d exceeds %d, truncated", len(cols), cyRatioGridMaxColumns)
		limit = cyRatioGridMaxColumns
	}
	out := make([]float32, 0, limit)
	for i := 0; i < limit; i++ {
		w := cols[i]
		if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) || w <= 0 {
			cyRatioGridLogf("columns[%d]=%v is invalid, fallback to %v", i, cols[i], cyRatioGridDefaultWeight)
			w = cyRatioGridDefaultWeight
		}
		out = append(out, w)
	}
	if len(out) == 0 {
		return []float32{cyRatioGridDefaultWeight}
	}
	return out
}

func cyRatioGridNormalizeRows(rows []CyGridRow) []CyGridRow {
	if len(rows) == 0 {
		return []CyGridRow{{Kind: "weight", Value: cyRatioGridDefaultWeight}}
	}
	out := make([]CyGridRow, len(rows))
	for i, r := range rows {
		kind := r.Kind
		val := r.Value
		switch kind {
		case "fixed":
			if math.IsNaN(float64(val)) || math.IsInf(float64(val), 0) || val < 0 {
				cyRatioGridLogf("rows[%d] fixed value %v is invalid, fallback to 0", i, r.Value)
				val = 0
			}
		case "weight":
			if math.IsNaN(float64(val)) || math.IsInf(float64(val), 0) || val <= 0 {
				cyRatioGridLogf("rows[%d] weight value %v is invalid, fallback to %v", i, r.Value, cyRatioGridDefaultWeight)
				val = cyRatioGridDefaultWeight
			}
		default:
			cyRatioGridLogf("rows[%d] kind %q is invalid, fallback to weight", i, r.Kind)
			kind = "weight"
			if math.IsNaN(float64(val)) || math.IsInf(float64(val), 0) || val <= 0 {
				cyRatioGridLogf("rows[%d] weight value %v is invalid, fallback to %v", i, r.Value, cyRatioGridDefaultWeight)
				val = cyRatioGridDefaultWeight
			}
		}
		out[i] = CyGridRow{Kind: kind, Value: val}
	}
	return out
}

func cyRatioGridInitialGap(gap float32) float32 {
	if math.IsNaN(float64(gap)) {
		cyRatioGridLogf("gap NaN, fallback to default %v", cyRatioGridDefaultGap)
		return cyRatioGridDefaultGap
	}
	if gap == 0 {
		return cyRatioGridDefaultGap
	}
	return cyRatioGridClampGap(gap)
}

func cyRatioGridClampGap(gap float32) float32 {
	if math.IsNaN(float64(gap)) {
		cyRatioGridLogf("gap NaN, clamped to %v", cyRatioGridMinGap)
		return cyRatioGridMinGap
	}
	if gap < cyRatioGridMinGap {
		cyRatioGridLogf("gap %v below %v, clamped", gap, cyRatioGridMinGap)
		return cyRatioGridMinGap
	}
	if gap > cyRatioGridMaxGap {
		cyRatioGridLogf("gap %v above %v, clamped", gap, cyRatioGridMaxGap)
		return cyRatioGridMaxGap
	}
	return gap
}

// SetColumns 更新列权重并触发重排，不重建子对象。
func (g *CyRatioGridLayout) SetColumns(cols []float32) {
	g.columns = cyRatioGridNormalizeColumns(cols)
	g.Refresh()
}

// SetRows 更新行规则并触发重排，不重建子对象。
func (g *CyRatioGridLayout) SetRows(rows []CyGridRow) {
	g.rows = cyRatioGridNormalizeRows(rows)
	g.Refresh()
}

// SetGap 更新行列间距（允许显式 0，范围 0–24，越界夹取）并触发重排。
func (g *CyRatioGridLayout) SetGap(gap float32) {
	g.gap = cyRatioGridClampGap(gap)
	g.Refresh()
}

// SetOnBreakpoint 更新断点回调并触发刷新；nil 安全。
func (g *CyRatioGridLayout) SetOnBreakpoint(fn func(Breakpoint)) {
	g.bp.mu.Lock()
	g.bp.callback = fn
	g.bp.mu.Unlock()
	g.Refresh()
}

// Refresh 重新布局并刷新容器，不重建子对象。
func (g *CyRatioGridLayout) Refresh() {
	g.BaseWidget.Refresh()
}

// CreateRenderer 创建仅暴露单元格内容的渲染器。
func (g *CyRatioGridLayout) CreateRenderer() fyne.WidgetRenderer {
	g.ExtendBaseWidget(g)
	return &cyRatioGridRenderer{
		grid:    g,
		layout:  cyRatioGridLayout{grid: g},
		objects: g.objects,
	}
}

type cyRatioGridRenderer struct {
	grid    *CyRatioGridLayout
	layout  cyRatioGridLayout
	objects []fyne.CanvasObject
	last    fyne.Size
	hasLast bool
}

func (r *cyRatioGridRenderer) Layout(size fyne.Size) {
	r.last = size
	r.hasLast = true
	r.layout.Layout(r.objects, size)
}

func (r *cyRatioGridRenderer) MinSize() fyne.Size {
	return r.layout.MinSize(r.objects)
}

func (r *cyRatioGridRenderer) Refresh() {
	size := r.last
	if !r.hasLast {
		size = r.grid.Size()
	}
	r.layout.Layout(r.objects, size)
}

func (r *cyRatioGridRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *cyRatioGridRenderer) Destroy() {}

// cyRatioGridLayout 实现 fyne.Layout，按当前 Columns/Rows/Gap 实时计算列宽与行高。
type cyRatioGridLayout struct {
	grid *CyRatioGridLayout
}

var _ fyne.Layout = cyRatioGridLayout{}

func (l cyRatioGridLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	g := l.grid
	if g == nil {
		return
	}
	g.observeBreakpoint(size.Width)

	cols := g.columns
	rows := g.rows
	gap := g.gap
	nCols := len(cols)
	nRows := len(rows)
	if nCols == 0 || nRows == 0 {
		return
	}

	cellMins := make([]fyne.Size, len(g.entries))
	for i := range g.entries {
		if g.entries[i].content != nil {
			cellMins[i] = g.entries[i].content.MinSize()
		}
	}

	// 行高：固定行 / 自适应行先定高，权重行分剩余高度。
	rowHeights := make([]float32, nRows)
	fixedSum := float32(0)
	weightSum := float32(0)
	for ri, row := range rows {
		if row.Kind == "weight" {
			weightSum += row.Value
			continue
		}
		if row.Value > 0 {
			rowHeights[ri] = row.Value
			fixedSum += row.Value
			continue
		}
		h := cyRatioGridRowContentHeight(g.entries, cellMins, nCols, nRows, ri)
		rowHeights[ri] = h
		fixedSum += h
	}
	totalGapV := gap * float32(nRows-1)
	if totalGapV < 0 {
		totalGapV = 0
	}
	remaining := size.Height - totalGapV - fixedSum
	if remaining < 0 {
		remaining = 0
	}
	if weightSum > 0 && remaining > 0 {
		for ri, row := range rows {
			if row.Kind == "weight" {
				rowHeights[ri] = remaining * row.Value / weightSum
			}
		}
	}

	// 列宽：扣除列间距后按权重比例分配。
	colWidths := make([]float32, nCols)
	totalColWeight := float32(0)
	for _, w := range cols {
		totalColWeight += w
	}
	if totalColWeight <= 0 {
		totalColWeight = float32(nCols)
	}
	availW := size.Width - gap*float32(nCols-1)
	if availW < 0 {
		availW = 0
	}
	for ci, w := range cols {
		colWidths[ci] = availW * w / totalColWeight
	}

	colX := make([]float32, nCols)
	x := float32(0)
	for i := 0; i < nCols; i++ {
		colX[i] = x
		x += colWidths[i] + gap
	}
	rowY := make([]float32, nRows)
	y := float32(0)
	for i := 0; i < nRows; i++ {
		rowY[i] = y
		y += rowHeights[i] + gap
	}

	occupied := make([]bool, nRows*nCols)
	for i := range g.entries {
		e := &g.entries[i]
		if e.content == nil {
			continue
		}
		if e.row < 0 || e.row >= nRows || e.col < 0 || e.col >= nCols {
			if !e.oobLogged {
				e.oobLogged = true
				cyRatioGridLogf("cell %d at row=%d col=%d is out of bounds (rows=%d cols=%d), ignored", e.index, e.row, e.col, nRows, nCols)
			}
			continue
		}
		rs := e.rowSpan
		if rs <= 0 {
			rs = 1
		}
		cs := e.colSpan
		if cs <= 0 {
			cs = 1
		}
		if e.row+rs > nRows || e.col+cs > nCols {
			if !e.clippedLog {
				e.clippedLog = true
				cyRatioGridLogf("cell %d spans beyond grid (row=%d rowSpan=%d col=%d colSpan=%d), clipped", e.index, e.row, rs, e.col, cs)
			}
			if maxR := nRows - e.row; rs > maxR {
				rs = maxR
			}
			if maxC := nCols - e.col; cs > maxC {
				cs = maxC
			}
		}
		if rs <= 0 || cs <= 0 {
			continue
		}

		overlap := false
		for rr := e.row; rr < e.row+rs; rr++ {
			for cc := e.col; cc < e.col+cs; cc++ {
				if occupied[rr*nCols+cc] {
					overlap = true
				}
			}
		}
		for rr := e.row; rr < e.row+rs; rr++ {
			for cc := e.col; cc < e.col+cs; cc++ {
				occupied[rr*nCols+cc] = true
			}
		}
		if overlap && !e.overlapLog {
			e.overlapLog = true
			cyRatioGridLogf("cell %d overlaps an earlier cell at row=%d col=%d; later cell takes precedence", e.index, e.row, e.col)
		}

		cw := float32(0)
		for j := e.col; j < e.col+cs; j++ {
			cw += colWidths[j]
		}
		if cs > 1 {
			cw += gap * float32(cs-1)
		}
		ch := float32(0)
		for rj := e.row; rj < e.row+rs; rj++ {
			ch += rowHeights[rj]
		}
		if rs > 1 {
			ch += gap * float32(rs-1)
		}
		if cw < 0 {
			cw = 0
		}
		if ch < 0 {
			ch = 0
		}
		e.content.Move(fyne.NewPos(colX[e.col], rowY[e.row]))
		e.content.Resize(fyne.NewSize(cw, ch))
	}
}

func (l cyRatioGridLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	g := l.grid
	if g == nil {
		return fyne.Size{}
	}
	cols := g.columns
	rows := g.rows
	gap := g.gap
	nCols := len(cols)
	nRows := len(rows)
	if nCols == 0 || nRows == 0 {
		return fyne.Size{}
	}

	cellMins := make([]fyne.Size, len(g.entries))
	for i := range g.entries {
		if g.entries[i].content != nil {
			cellMins[i] = g.entries[i].content.MinSize()
		}
	}

	totalWeight := float32(0)
	for _, w := range cols {
		totalWeight += w
	}
	if totalWeight <= 0 {
		totalWeight = float32(nCols)
	}

	colMin := make([]float32, nCols)
	for i := range g.entries {
		e := &g.entries[i]
		if e.content == nil || e.row < 0 || e.row >= nRows || e.col < 0 || e.col >= nCols {
			continue
		}
		cs := e.colSpan
		if cs <= 0 {
			cs = 1
		}
		if e.col+cs > nCols {
			cs = nCols - e.col
		}
		if cs == 1 && cellMins[i].Width > colMin[e.col] {
			colMin[e.col] = cellMins[i].Width
		}
	}
	// 跨列单元格：所跨列最小宽之和不小于内容最小宽（扣除跨列间 gap）。
	for i := range g.entries {
		e := &g.entries[i]
		if e.content == nil || e.row < 0 || e.row >= nRows || e.col < 0 || e.col >= nCols {
			continue
		}
		cs := e.colSpan
		if cs <= 0 {
			cs = 1
		}
		if e.col+cs > nCols {
			cs = nCols - e.col
		}
		if cs <= 1 {
			continue
		}
		sum := float32(0)
		spanWeight := float32(0)
		for j := e.col; j < e.col+cs; j++ {
			sum += colMin[j]
			spanWeight += cols[j]
		}
		need := cellMins[i].Width - gap*float32(cs-1)
		if need > sum && need > 0 {
			deficit := need - sum
			if spanWeight <= 0 {
				spanWeight = float32(cs)
			}
			for j := e.col; j < e.col+cs; j++ {
				colMin[j] += deficit * cols[j] / spanWeight
			}
		}
	}

	reqAvail := float32(0)
	for j := 0; j < nCols; j++ {
		if colMin[j] <= 0 || cols[j] <= 0 {
			continue
		}
		needAvail := colMin[j] * totalWeight / cols[j]
		if needAvail > reqAvail {
			reqAvail = needAvail
		}
	}
	width := reqAvail + gap*float32(nCols-1)
	if width < 0 {
		width = 0
	}

	height := float32(0)
	for ri, row := range rows {
		var h float32
		if row.Kind == "fixed" && row.Value > 0 {
			h = row.Value
		} else {
			h = cyRatioGridRowContentHeight(g.entries, cellMins, nCols, nRows, ri)
		}
		if h > 0 {
			height += h
		}
	}
	height += gap * float32(nRows-1)
	if height < 0 {
		height = 0
	}
	return fyne.NewSize(width, height)
}

// cyRatioGridRowContentHeight 计算覆盖某一行的所有有效单元格的内容最小高度最大值。
func cyRatioGridRowContentHeight(entries []cyRatioGridCellEntry, mins []fyne.Size, nCols, nRows, row int) float32 {
	best := float32(0)
	for i := range entries {
		e := &entries[i]
		if e.content == nil || e.row < 0 || e.row >= nRows || e.col < 0 || e.col >= nCols {
			continue
		}
		rs := e.rowSpan
		if rs <= 0 {
			rs = 1
		}
		if e.row+rs > nRows {
			rs = nRows - e.row
		}
		if row < e.row || row >= e.row+rs {
			continue
		}
		if mins[i].Height > best {
			best = mins[i].Height
		}
	}
	return best
}

func (g *CyRatioGridLayout) observeBreakpoint(width float32) {
	bp := cyBreakpointForWidth(width)
	st := &g.bp
	st.mu.Lock()
	defer st.mu.Unlock()

	if !st.hasBaseline {
		st.hasBaseline = true
		st.lastNotified = bp
		return
	}
	if bp == st.lastNotified {
		// 在防抖窗口内回到已通知断点：取消待回调，避免误回调错误档位。
		if st.timer != nil {
			st.timer.Stop()
			st.timer = nil
		}
		st.generation++
		st.pendingBP = ""
		return
	}
	if st.timer != nil && st.pendingBP == bp {
		return
	}
	if st.timer != nil {
		st.timer.Stop()
	}
	st.generation++
	gen := st.generation
	st.pendingBP = bp
	st.timer = time.AfterFunc(cyRatioGridBreakpointWait, func() {
		g.fireBreakpoint(gen)
	})
}

func (g *CyRatioGridLayout) fireBreakpoint(gen uint64) {
	st := &g.bp
	st.mu.Lock()
	if gen != st.generation || st.timer == nil {
		st.mu.Unlock()
		return
	}
	target := st.pendingBP
	st.timer = nil
	st.pendingBP = ""
	st.lastNotified = target
	st.mu.Unlock()

	cyRatioGridRunOnMain(func() {
		st.mu.Lock()
		cb := st.callback
		st.mu.Unlock()
		if cb != nil {
			cb(target)
		}
	})
}

func cyRatioGridRunOnMain(fn func()) {
	app := fyne.CurrentApp()
	if app == nil {
		fn()
		return
	}
	drv := app.Driver()
	if drv == nil {
		fn()
		return
	}
	drv.DoFromGoroutine(fn, false)
}
