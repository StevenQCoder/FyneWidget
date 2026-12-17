package ui

import (
	"image/color"
	"log"
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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
		empty = NewCyEmpty(CyEmptyOptions{Icon: "box", Title: "暂无数据"})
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

func (t *CyDataTable) rowHeightFor(row TableRow) float32 {
	_, padV := t.cellPadding()
	var maxCellH float32
	for _, col := range t.columns {
		if cell := row.Cells[col.Key]; cell != nil {
			if mh := cell.MinSize().Height; mh > maxCellH {
				maxCellH = mh
			}
		}
	}
	h := t.effectiveRowMinHeight()
	if content := maxCellH + 2*padV; content > h {
		h = content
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

// cyColumnsLayout 是行/表头共用的列布局（实现 fyne.Layout），每列按 Align/HeaderAlign 对齐。
type cyColumnsLayout struct {
	columns []TableColumn
	padH    float32
	padV    float32
	header  bool
}

func (l *cyColumnsLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	widths := cyTableColumnWidths(l.columns, size.Width)
	x := float32(0)
	for i, col := range l.columns {
		w := widths[i]
		if i < len(objects) && objects[i] != nil {
			obj := objects[i]
			min := obj.MinSize()
			contentW := w - 2*l.padH
			if contentW < 0 {
				contentW = 0
			}
			cellX := x + l.padH
			align := col.Align
			if l.header {
				align = col.HeaderAlign
			}
			ox := cellX
			switch align {
			case "right":
				ox = cellX + contentW - min.Width
			case "center":
				ox = cellX + (contentW-min.Width)/2
			}
			contentH := size.Height - 2*l.padV
			oy := l.padV + (contentH-min.Height)/2
			if oy < l.padV {
				oy = l.padV
			}
			obj.Move(fyne.NewPos(ox, oy))
			obj.Resize(min)
		}
		x += w
	}
}

func (l *cyColumnsLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for i, col := range l.columns {
		if col.Width > 0 {
			cw := col.Width
			if cw < cyTableFixedMinWidth {
				cw = cyTableFixedMinWidth
			}
			w += cw
		} else {
			w += cyTableWeightMinWidth
		}
		if i < len(objects) && objects[i] != nil {
			m := objects[i].MinSize()
			if m.Height > h {
				h = m.Height
			}
		}
	}
	return fyne.NewSize(w, h)
}

// ---------------- 行组件 ----------------

type cyTableRow struct {
	widget.BaseWidget

	table       *CyDataTable
	id          string
	index       int
	cells       []fyne.CanvasObject
	highlighted bool
	showDivider bool
	pressed     bool
	onTapped    func(string)

	rend *cyTableRowRenderer
}

var _ fyne.Tappable = (*cyTableRow)(nil)

func newCyTableRow(t *CyDataTable, row TableRow, index int, highlighted, last bool) *cyTableRow {
	cells := make([]fyne.CanvasObject, len(t.columns))
	for i, col := range t.columns {
		if row.Cells != nil {
			cells[i] = row.Cells[col.Key]
		}
	}
	r := &cyTableRow{
		table:       t,
		id:          row.ID,
		index:       index,
		cells:       cells,
		highlighted: highlighted,
		showDivider: !last,
		onTapped:    t.onRowTapped,
	}
	r.ExtendBaseWidget(r)
	return r
}

// Tapped 在行非交互区域点击时触发 OnRowTapped(id) 一次；行内按钮由子控件优先消费。
func (r *cyTableRow) Tapped(*fyne.PointEvent) {
	if r.onTapped != nil {
		r.onTapped(r.id)
	}
}

func (r *cyTableRow) CreateRenderer() fyne.WidgetRenderer {
	r.ExtendBaseWidget(r)
	rr := &cyTableRowRenderer{
		row:     r,
		bg:      canvas.NewRectangle(TokenColor(Surface)),
		divider: canvas.NewRectangle(cyTableRowDivider),
	}
	rr.objects = append(rr.objects, rr.bg, rr.divider)
	for _, c := range r.cells {
		if c != nil {
			rr.objects = append(rr.objects, c)
		}
	}
	r.rend = rr
	rr.Refresh()
	return rr
}

type cyTableRowRenderer struct {
	row     *cyTableRow
	bg      *canvas.Rectangle
	divider *canvas.Rectangle

	objects []fyne.CanvasObject
}

func cyTableRowFill(highlighted, pressed bool) color.Color {
	if pressed {
		if highlighted {
			return cyTableRowHighlightPressedBg
		}
		return cyTableRowPressedBg
	}
	if highlighted {
		return cyTableRowHighlightBg
	}
	return TokenColor(Surface)
}

func (rr *cyTableRowRenderer) Refresh() {
	r := rr.row
	bg := cyTableRowFill(r.highlighted, r.pressed)
	if bg == nil {
		bg = color.White
	}
	rr.bg.FillColor = bg
	rr.bg.StrokeWidth = 0
	rr.bg.CornerRadius = 0
	if r.showDivider {
		rr.divider.FillColor = cyTableRowDivider
		rr.divider.Show()
	} else {
		rr.divider.Hide()
	}
	rr.bg.Refresh()
	rr.divider.Refresh()
}

func (rr *cyTableRowRenderer) Layout(size fyne.Size) {
	r := rr.row
	rr.bg.Move(fyne.NewPos(0, 0))
	rr.bg.Resize(size)
	if r.showDivider && size.Height >= 1 {
		rr.divider.Move(fyne.NewPos(0, size.Height-1))
		rr.divider.Resize(fyne.NewSize(size.Width, 1))
	} else {
		rr.divider.Move(fyne.NewPos(0, size.Height))
		rr.divider.Resize(fyne.NewSize(size.Width, 0))
	}
	rr.applyCellDensity()
	padH, padV := r.table.cellPadding()
	layout := &cyColumnsLayout{columns: r.table.columns, padH: padH, padV: padV}
	layout.Layout(r.cells, size)
}

// applyCellDensity 把表格 Dense/紧凑字号同步给 cyCellLine 单元格。
func (rr *cyTableRowRenderer) applyCellDensity() {
	dense := rr.row.table.dense
	for _, c := range rr.row.cells {
		if line, ok := c.(*cyTableCellLine); ok {
			line.applyTableDensity(dense)
		}
	}
}

func (rr *cyTableRowRenderer) MinSize() fyne.Size {
	r := rr.row
	rr.applyCellDensity()
	_, padV := r.table.cellPadding()
	var maxCellH float32
	for _, c := range r.cells {
		if c != nil {
			if h := c.MinSize().Height; h > maxCellH {
				maxCellH = h
			}
		}
	}
	h := r.table.effectiveRowMinHeight()
	if content := maxCellH + 2*padV; content > h {
		h = content
	}
	return fyne.NewSize(0, h)
}

func (rr *cyTableRowRenderer) Objects() []fyne.CanvasObject { return rr.objects }
func (rr *cyTableRowRenderer) Destroy()                     {}

// ---------------- 行容器 ----------------

type cyTableBody struct {
	widget.BaseWidget
	rows []*cyTableRow
	rend *cyTableBodyRenderer
}

func newCyTableBody(rows []*cyTableRow) *cyTableBody {
	b := &cyTableBody{rows: rows}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyTableBody) SetRows(rows []*cyTableRow) {
	b.rows = rows
	if b.rend != nil {
		b.rend.rebuild()
		if b.Size().Width > 0 || b.Size().Height > 0 {
			b.rend.Layout(b.Size())
		}
	}
	b.Refresh()
}

func (b *cyTableBody) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyTableBodyRenderer{body: b}
	r.rebuild()
	b.rend = r
	return r
}

type cyTableBodyRenderer struct {
	body    *cyTableBody
	objects []fyne.CanvasObject
}

func (r *cyTableBodyRenderer) rebuild() {
	r.objects = make([]fyne.CanvasObject, 0, len(r.body.rows))
	for _, row := range r.body.rows {
		if row != nil {
			r.objects = append(r.objects, row)
		}
	}
}

func (r *cyTableBodyRenderer) Layout(size fyne.Size) {
	y := float32(0)
	for _, row := range r.body.rows {
		if row == nil {
			continue
		}
		h := row.MinSize().Height
		row.Move(fyne.NewPos(0, y))
		row.Resize(fyne.NewSize(size.Width, h))
		y += h
	}
}

func (r *cyTableBodyRenderer) MinSize() fyne.Size {
	var h float32
	for _, row := range r.body.rows {
		if row != nil {
			h += row.MinSize().Height
		}
	}
	return fyne.NewSize(0, h)
}

func (r *cyTableBodyRenderer) Refresh() {
	// 行对象变化由 rebuild 处理，这里保持当前对象列表。
}

func (r *cyTableBodyRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyTableBodyRenderer) Destroy()                     {}

// ---------------- 表格渲染器 ----------------

func (t *CyDataTable) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := &cyDataTableRenderer{
		table:        t,
		headerBg:     canvas.NewRectangle(TokenColor(Surface2)),
		headerBorder: canvas.NewRectangle(TokenColor(Border)),
		empty:        t.emptyView,
	}
	r.headerTexts = make([]*canvas.Text, len(t.columns))
	for i, col := range t.columns {
		ht := canvas.NewText(col.Title, TokenColor(Text3))
		ht.TextSize = cyTableHeaderFontSize
		ht.TextStyle = fyne.TextStyle{Bold: true}
		ht.Alignment = cyTableTextAlign(col.HeaderAlign)
		r.headerTexts[i] = ht
	}
	r.objects = append(r.objects, r.headerBg, r.headerBorder)
	for _, ht := range r.headerTexts {
		r.objects = append(r.objects, ht)
	}
	t.body = newCyTableBody(t.rowWidgets)
	r.body = t.body
	t.scroll = container.NewVScroll(t.body)
	t.scroll.Direction = container.ScrollVerticalOnly
	r.scroll = t.scroll
	r.objects = append(r.objects, r.scroll)
	if r.empty != nil {
		r.objects = append(r.objects, r.empty)
	}
	t.rend = r
	r.Refresh()
	return r
}

type cyDataTableRenderer struct {
	table *CyDataTable

	headerBg     *canvas.Rectangle
	headerBorder *canvas.Rectangle
	headerTexts  []*canvas.Text
	scroll       *container.Scroll
	body         *cyTableBody
	empty        fyne.CanvasObject

	objects []fyne.CanvasObject
}

func (r *cyDataTableRenderer) Refresh() {
	t := r.table
	r.headerBg.FillColor = TokenColor(Surface2)
	if r.headerBg.FillColor == nil {
		r.headerBg.FillColor = color.White
	}
	r.headerBorder.FillColor = TokenColor(Border)
	if r.headerBorder.FillColor == nil {
		r.headerBorder.FillColor = color.Black
	}
	for i, ht := range r.headerTexts {
		if i < len(t.columns) {
			ht.Text = t.columns[i].Title
			ht.Alignment = cyTableTextAlign(t.columns[i].HeaderAlign)
		}
		ht.Color = TokenColor(Text3)
		if ht.Color == nil {
			ht.Color = color.Black
		}
		ht.TextSize = cyTableHeaderFontSize
		ht.TextStyle = fyne.TextStyle{Bold: true}
		ht.Refresh()
	}
	if r.empty != nil && r.empty != t.emptyView {
		r.empty = t.emptyView
	}
	if r.body != nil {
		r.body.SetRows(t.rowWidgets)
		r.body.Refresh()
	}
	if r.scroll != nil {
		r.scroll.Refresh()
	}
	if t.Size().Width > 0 || t.Size().Height > 0 {
		r.Layout(t.Size())
	}
}

func (r *cyDataTableRenderer) Layout(size fyne.Size) {
	t := r.table
	// 规格 §5 C16：空数据时 EmptyView 整体替代（连表头一起不渲染，与 DEMO 空态一致）。
	if len(t.rowWidgets) == 0 {
		r.headerBg.Hide()
		r.headerBorder.Hide()
		for _, ht := range r.headerTexts {
			ht.Hide()
		}
		if r.scroll != nil {
			r.scroll.Hide()
		}
		if r.empty != nil {
			r.empty.Show()
			r.empty.Move(fyne.NewPos(0, 0))
			r.empty.Resize(size)
		}
		return
	}
	if r.empty != nil {
		r.empty.Hide()
	}
	y := float32(0)
	if t.showHeader {
		hh := t.headerHeight
		r.headerBg.Show()
		r.headerBg.Move(fyne.NewPos(0, 0))
		r.headerBg.Resize(fyne.NewSize(size.Width, hh))
		r.headerBorder.Show()
		r.headerBorder.Move(fyne.NewPos(0, hh-1))
		r.headerBorder.Resize(fyne.NewSize(size.Width, 1))
		padH, _ := t.cellPadding()
		hl := &cyColumnsLayout{columns: t.columns, padH: padH, padV: 0, header: true}
		headerObjs := make([]fyne.CanvasObject, len(r.headerTexts))
		for i, ht := range r.headerTexts {
			headerObjs[i] = ht
		}
		hl.Layout(headerObjs, fyne.NewSize(size.Width, hh))
		for _, ht := range r.headerTexts {
			ht.Show()
		}
		y = hh
	} else {
		r.headerBg.Hide()
		r.headerBorder.Hide()
		for _, ht := range r.headerTexts {
			ht.Hide()
		}
	}
	bodyH := size.Height - y
	if bodyH < 0 {
		bodyH = 0
	}
	if r.scroll != nil {
		r.scroll.Show()
		r.scroll.Move(fyne.NewPos(0, y))
		r.scroll.Resize(fyne.NewSize(size.Width, bodyH))
	}
}

func cyTableMinWidth(columns []TableColumn) float32 {
	var w float32
	for _, c := range columns {
		if c.Width > 0 {
			if c.Width < cyTableFixedMinWidth {
				w += cyTableFixedMinWidth
			} else {
				w += c.Width
			}
		} else {
			w += cyTableWeightMinWidth
		}
	}
	return w
}

func (r *cyDataTableRenderer) MinSize() fyne.Size {
	t := r.table
	w := cyTableMinWidth(t.columns)
	var h float32
	if len(t.rowWidgets) == 0 {
		if r.empty != nil {
			h = r.empty.MinSize().Height
		}
		return fyne.NewSize(w, h)
	}
	if t.showHeader {
		h += t.headerHeight
	}
	for _, rw := range t.rowWidgets {
		h += rw.MinSize().Height
	}
	return fyne.NewSize(w, h)
}

func (r *cyDataTableRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyDataTableRenderer) Destroy()                     {}

// ---------------- 单元格辅助（内部非导出，规格 §5 C16 实现要点） ----------------

// cyCellLine 生成两行式单元格文本组：主文（默认 13.5px，粗/等宽可配）+ 副文（默认 12px text3，可省略）。
// secondaryStyle 可选，用于指定副文是否粗体/等宽；主/副文为空时自动省略对应行。
// 放入 Dense 表格时由行按规格缩放为 12.5/11.5，≤1400 紧凑断点再各减 1。
func cyCellLine(primary string, primaryStyle fyne.TextStyle, secondary string, secondaryStyle ...fyne.TextStyle) fyne.CanvasObject {
	sec := fyne.TextStyle{}
	if len(secondaryStyle) > 0 {
		sec = secondaryStyle[0]
	}
	w := &cyTableCellLine{
		primary:        primary,
		secondary:      secondary,
		primaryStyle:   fyne.TextStyle{Bold: primaryStyle.Bold, Monospace: primaryStyle.Monospace},
		secondaryStyle: fyne.TextStyle{Bold: sec.Bold, Monospace: sec.Monospace},
	}
	w.ExtendBaseWidget(w)
	return w
}

const (
	cyCellLinePrimarySize   float32 = 13.5
	cyCellLineSecondarySize float32 = 12
	cyCellLineGap           float32 = 2
)

type cyTableCellLine struct {
	widget.BaseWidget
	primary        string
	secondary      string
	primaryStyle   fyne.TextStyle
	secondaryStyle fyne.TextStyle
	primarySize    float32
	secondarySize  float32
	rend           *cyTableCellLineRenderer
}

// effectiveCellSizes 返回当前字号（未设置时回退默认值）。
func (c *cyTableCellLine) effectiveCellSizes() (p, s float32) {
	p, s = c.primarySize, c.secondarySize
	if p <= 0 {
		p = cyCellLinePrimarySize
	}
	if s <= 0 {
		s = cyCellLineSecondarySize
	}
	return p, s
}

// applyTableDensity 按表格 Dense 与紧凑断点调整两行式文本字号（规格 §5 C16 参数表/断点行为）。
func (c *cyTableCellLine) applyTableDensity(dense bool) {
	p, s := float32(13.5), float32(12)
	if dense {
		p, s = 12.5, 11.5
	}
	if cyIsCompact() {
		p -= 1
		s -= 1
	}
	if c.primarySize == p && c.secondarySize == s {
		return
	}
	c.primarySize, c.secondarySize = p, s
	if c.rend != nil {
		c.rend.Refresh()
		if sz := c.Size(); sz.Width > 0 || sz.Height > 0 {
			c.rend.Layout(sz)
		}
	}
}

func (c *cyTableCellLine) CreateRenderer() fyne.WidgetRenderer {
	c.ExtendBaseWidget(c)
	r := &cyTableCellLineRenderer{cell: c}
	if c.primary != "" {
		r.primary = canvas.NewText(c.primary, TokenColor(Text))
		r.objects = append(r.objects, r.primary)
	}
	if c.secondary != "" {
		r.secondary = canvas.NewText(c.secondary, TokenColor(Text3))
		r.objects = append(r.objects, r.secondary)
	}
	c.rend = r
	r.Refresh()
	return r
}

type cyTableCellLineRenderer struct {
	cell      *cyTableCellLine
	primary   *canvas.Text
	secondary *canvas.Text
	objects   []fyne.CanvasObject
}

func (r *cyTableCellLineRenderer) Refresh() {
	c := r.cell
	ps, ss := c.effectiveCellSizes()
	if r.primary != nil {
		r.primary.Text = c.primary
		r.primary.Color = TokenColor(Text)
		r.primary.TextSize = ps
		r.primary.TextStyle = c.primaryStyle
		r.primary.Refresh()
	}
	if r.secondary != nil {
		r.secondary.Text = c.secondary
		r.secondary.Color = TokenColor(Text3)
		r.secondary.TextSize = ss
		r.secondary.TextStyle = c.secondaryStyle
		r.secondary.Refresh()
	}
}

func (r *cyTableCellLineRenderer) Layout(size fyne.Size) {
	y := float32(0)
	ps, ss := r.cell.effectiveCellSizes()
	if r.primary != nil {
		m := fyne.MeasureText(r.primary.Text, ps, r.cell.primaryStyle)
		r.primary.Move(fyne.NewPos(0, y))
		r.primary.Resize(m)
		y += m.Height + cyCellLineGap
	}
	if r.secondary != nil {
		m := fyne.MeasureText(r.secondary.Text, ss, r.cell.secondaryStyle)
		r.secondary.Move(fyne.NewPos(0, y))
		r.secondary.Resize(m)
	}
}

func (r *cyTableCellLineRenderer) MinSize() fyne.Size {
	var w, h float32
	ps, ss := r.cell.effectiveCellSizes()
	if r.cell.primary != "" {
		m := fyne.MeasureText(r.cell.primary, ps, r.cell.primaryStyle)
		if m.Width > w {
			w = m.Width
		}
		h += m.Height
	}
	if r.cell.secondary != "" {
		m := fyne.MeasureText(r.cell.secondary, ss, r.cell.secondaryStyle)
		if m.Width > w {
			w = m.Width
		}
		if r.cell.primary != "" {
			h += cyCellLineGap
		}
		h += m.Height
	}
	return fyne.NewSize(w, h)
}

func (r *cyTableCellLineRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyTableCellLineRenderer) Destroy()                     {}

// cyIndexBadge 生成 30×28 圆角 7 序号块：首行琥珀底、其余灰蓝底。
func cyIndexBadge(n int, first bool) fyne.CanvasObject {
	w := &cyIndexBadgeWidget{n: n, first: first}
	w.ExtendBaseWidget(w)
	return w
}

type cyIndexBadgeWidget struct {
	widget.BaseWidget
	n     int
	first bool
	rend  *cyIndexBadgeRenderer
}

func (b *cyIndexBadgeWidget) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyIndexBadgeRenderer{
		badge: b,
		bg:    canvas.NewRectangle(TokenColor(StatusQueuedBg)),
		text:  canvas.NewText(strconv.Itoa(b.n), TokenColor(StatusQueued)),
	}
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.TextSize = 12
	r.objects = []fyne.CanvasObject{r.bg, r.text}
	b.rend = r
	r.Refresh()
	return r
}

type cyIndexBadgeRenderer struct {
	badge   *cyIndexBadgeWidget
	bg      *canvas.Rectangle
	text    *canvas.Text
	objects []fyne.CanvasObject
}

func (r *cyIndexBadgeRenderer) Refresh() {
	b := r.badge
	if b.first {
		r.bg.FillColor = TokenColor(StatusPriorityBg)
		r.text.Color = TokenColor(StatusPriority)
	} else {
		r.bg.FillColor = TokenColor(StatusQueuedBg)
		r.text.Color = TokenColor(StatusQueued)
	}
	if r.bg.FillColor == nil {
		r.bg.FillColor = color.White
	}
	if r.text.Color == nil {
		r.text.Color = color.Black
	}
	r.bg.StrokeWidth = 0
	r.bg.CornerRadius = 7
	r.text.Text = strconv.Itoa(b.n)
	r.text.TextSize = 12
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.bg.Refresh()
	r.text.Refresh()
}

func (r *cyIndexBadgeRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	m := fyne.MeasureText(r.text.Text, r.text.TextSize, r.text.TextStyle)
	r.text.Move(fyne.NewPos((size.Width-m.Width)/2, (size.Height-m.Height)/2))
	r.text.Resize(m)
}

func (r *cyIndexBadgeRenderer) MinSize() fyne.Size {
	return fyne.NewSize(30, 28)
}

func (r *cyIndexBadgeRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyIndexBadgeRenderer) Destroy()                     {}

// cyActionRow 生成右对齐、间距 8（紧凑 6）的行内操作区。
func cyActionRow(buttons ...fyne.CanvasObject) fyne.CanvasObject {
	filtered := make([]fyne.CanvasObject, 0, len(buttons))
	for _, b := range buttons {
		if b != nil {
			filtered = append(filtered, b)
		}
	}
	return container.New(&cyActionRowLayout{}, filtered...)
}

type cyActionRowLayout struct{}

func cyActionRowGap() float32 {
	if cyIsCompact() {
		return 6
	}
	return 8
}

func (l *cyActionRowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	gap := cyActionRowGap()
	var totalW float32
	n := 0
	for _, o := range objects {
		if o == nil {
			continue
		}
		if n > 0 {
			totalW += gap
		}
		totalW += o.MinSize().Width
		n++
	}
	x := size.Width - totalW
	if x < 0 {
		x = 0
	}
	first := true
	for _, o := range objects {
		if o == nil {
			continue
		}
		if !first {
			x += gap
		}
		first = false
		m := o.MinSize()
		o.Move(fyne.NewPos(x, (size.Height-m.Height)/2))
		o.Resize(m)
		x += m.Width
	}
}

func (l *cyActionRowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	gap := cyActionRowGap()
	var w, h float32
	n := 0
	for _, o := range objects {
		if o == nil {
			continue
		}
		if n > 0 {
			w += gap
		}
		m := o.MinSize()
		w += m.Width
		if m.Height > h {
			h = m.Height
		}
		n++
	}
	return fyne.NewSize(w, h)
}
