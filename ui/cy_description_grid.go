package ui

import (
	"image/color"
	"log"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C12 CyDescriptionGrid 键值网格（规格 §5 C12 / 附录 A C12 / 确认结论 CONF-C12-01）。
//
// 多列键值网格：把若干「标签/值」按 Columns 等权列排布，Span 允许跨列（Span>=Columns 通栏），
// 支持 boxed（独立圆角块）与 grid（白底格 + 1px border 间隙拼合）两种外观及 compact/normal 密度。
// 纯展示、只读、无事件；空 Value 渲染「—」，值按字符换行不省略。

const (
	cyDescGridStyleBoxed = "boxed"
	cyDescGridStyleGrid  = "grid"

	cyDescGridSizeCompact = "compact"
	cyDescGridSizeNormal  = "normal"

	cyDescGridDefaultColumns int     = 2 // 规格默认值；零值越界按 TC-C12-03 归 1 并记日志
	cyDescGridMinColumns     int     = 1
	cyDescGridMaxColumns     int     = 6
	cyDescGridBoxedRadius    float32 = 8
	cyDescGridBoxedGapNorm   float32 = 7
	cyDescGridBoxedGapSmall  float32 = 6
	cyDescGridGridGap        float32 = 1

	cyDescGridEmptyValue = "—"
)

// DescItem 是 C12 键值网格的条目（确认结论 CONF-C12-01 冻结字段）。
// Value 为空时渲染「—」；Span 为占列数（0/1 默认 1，超过 Columns 越界按 1 处理并记日志）；
// Tone 控制值颜色：""（默认 text）/ ok / warn / err。
type DescItem struct {
	Label string
	Value string
	Mono  bool
	Span  int
	Tone  string
}

// CyDescriptionGridOptions 是 C12 CyDescriptionGrid 的构造参数（使用说明 §5.1）。
type CyDescriptionGridOptions struct {
	Columns   int
	Items     []DescItem
	Style     string
	Size      string
	LabelTone color.Color
}

// CyDescriptionGrid 是键值网格组件。
type CyDescriptionGrid struct {
	widget.BaseWidget

	columns   int
	items     []DescItem
	style     string
	size      string
	labelTone color.Color // nil → text3

	rend *cyDescGridRenderer
}

// NewCyDescriptionGrid 创建键值网格；越界 Columns/Style/Size 按规格回退或钳制并记 [C12] 日志。
func NewCyDescriptionGrid(o CyDescriptionGridOptions) *CyDescriptionGrid {
	g := &CyDescriptionGrid{
		columns:   cyDescGridNormalizeColumns(o.Columns),
		items:     append([]DescItem(nil), o.Items...),
		style:     cyDescGridNormalizeStyle(o.Style),
		size:      cyDescGridNormalizeSize(o.Size),
		labelTone: o.LabelTone,
	}
	g.ExtendBaseWidget(g)
	return g
}

func cyDescGridNormalizeColumns(n int) int {
	if n < cyDescGridMinColumns {
		log.Printf("[C12] CyDescriptionGrid: Columns %d below minimum %d, clamped", n, cyDescGridMinColumns)
		return cyDescGridMinColumns
	}
	if n > cyDescGridMaxColumns {
		log.Printf("[C12] CyDescriptionGrid: Columns %d above maximum %d, clamped", n, cyDescGridMaxColumns)
		return cyDescGridMaxColumns
	}
	return n
}

func cyDescGridNormalizeStyle(style string) string {
	switch style {
	case "":
		return cyDescGridStyleBoxed
	case cyDescGridStyleBoxed, cyDescGridStyleGrid:
		return style
	default:
		log.Printf("[C12] CyDescriptionGrid: unknown style %q, fallback to %q", style, cyDescGridStyleBoxed)
		return cyDescGridStyleBoxed
	}
}

func cyDescGridNormalizeSize(size string) string {
	switch size {
	case "":
		return cyDescGridSizeCompact
	case cyDescGridSizeCompact, cyDescGridSizeNormal:
		return size
	default:
		log.Printf("[C12] CyDescriptionGrid: unknown size %q, fallback to %q", size, cyDescGridSizeCompact)
		return cyDescGridSizeCompact
	}
}

// cyDescGridNormalizeSpan 归一占列数：0 取默认 1；<1 或 >Columns 越界按 1 并记日志。
func cyDescGridNormalizeSpan(span, columns int) int {
	if span == 0 {
		return 1
	}
	if span < 1 || span > columns {
		log.Printf("[C12] CyDescriptionGrid: Span %d out of range [1,%d], fallback to 1", span, columns)
		return 1
	}
	return span
}

func cyDescGridNormalizeItemTone(tone string) string {
	switch tone {
	case "", "ok", "warn", "err":
		return tone
	default:
		log.Printf("[C12] CyDescriptionGrid: unknown item tone %q, fallback to default", tone)
		return ""
	}
}

// SetItems 替换全部条目并重排（不重建 CyDescriptionGrid 对象）。
func (g *CyDescriptionGrid) SetItems(items []DescItem) {
	g.items = append([]DescItem(nil), items...)
	if g.rend != nil {
		g.rend.rebuild()
	}
	g.Refresh()
}

// SetColumns 更新列数（钳制 1–6，越界记 [C12] 日志）并重排。
func (g *CyDescriptionGrid) SetColumns(n int) {
	normalized := cyDescGridNormalizeColumns(n)
	if normalized == g.columns {
		return
	}
	g.columns = normalized
	if g.rend != nil {
		g.rend.rebuild()
	}
	g.Refresh()
}

// CreateRenderer 创建键值网格渲染器。
func (g *CyDescriptionGrid) CreateRenderer() fyne.WidgetRenderer {
	g.ExtendBaseWidget(g)
	r := &cyDescGridRenderer{
		g:     g,
		outer: canvas.NewRectangle(TokenColor(Border)),
	}
	g.rend = r
	r.rebuild()
	r.Refresh()
	return r
}

type cyDescGridRenderer struct {
	g       *CyDescriptionGrid
	outer   *canvas.Rectangle
	grid    *cySpanGridLayout
	cells   []*cyDescCell
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyDescGridRenderer)(nil)

func (r *cyDescGridRenderer) boxed() bool { return r.g.style == cyDescGridStyleBoxed }

func (r *cyDescGridRenderer) columnGap() float32 {
	if r.g.style == cyDescGridStyleGrid {
		return cyDescGridGridGap
	}
	if cyIsCompact() {
		return cyDescGridBoxedGapSmall
	}
	return cyDescGridBoxedGapNorm
}

func (r *cyDescGridRenderer) rowGap() float32 { return r.columnGap() }

// rebuild 依据当前 Columns/Items/Style/Size 重建单元格子项（保留网格布局与渲染器对象）。
func (r *cyDescGridRenderer) rebuild() {
	g := r.g
	compact := g.size == cyDescGridSizeCompact
	cells := make([]cySpanCell, 0, len(g.items))
	r.cells = make([]*cyDescCell, 0, len(g.items))
	for _, raw := range g.items {
		item := raw
		if item.Value == "" {
			item.Value = cyDescGridEmptyValue
		}
		item.Tone = cyDescGridNormalizeItemTone(raw.Tone)
		span := cyDescGridNormalizeSpan(raw.Span, g.columns)
		c := newCyDescCell(item, span, g.style, compact, g.labelTone)
		r.cells = append(r.cells, c)
		cells = append(cells, cySpanCell{Object: c, Span: span})
	}
	if r.grid == nil {
		r.grid = newCySpanGridLayout(g.columns, r.columnGap(), r.rowGap(), cells)
	} else {
		r.grid.SetColumns(g.columns)
		r.grid.SetGaps(r.columnGap(), r.rowGap())
		r.grid.SetCells(cells)
	}

	objs := make([]fyne.CanvasObject, 0, len(r.cells)+1)
	if g.style == cyDescGridStyleGrid {
		objs = append(objs, r.outer)
	}
	for _, c := range r.cells {
		objs = append(objs, c)
	}
	r.objects = objs
	r.Layout(g.Size())
}

func (r *cyDescGridRenderer) Refresh() {
	g := r.g
	if r.grid == nil {
		return
	}
	// 断点切换可能改变 boxed 间隙：同步布局间距。
	r.grid.SetGaps(r.columnGap(), r.rowGap())
	if g.style == cyDescGridStyleGrid {
		r.outer.FillColor = TokenColor(Border)
		r.outer.StrokeWidth = 0
		r.outer.Refresh()
	}
	for _, c := range r.cells {
		c.Refresh()
	}
	r.Layout(g.Size())
	canvas.Refresh(g)
}

func (r *cyDescGridRenderer) Layout(size fyne.Size) {
	g := r.g
	if r.grid == nil {
		return
	}
	cols := g.columns
	gap := r.columnGap()
	colW := float32(0)
	if cols > 0 {
		colW = (size.Width - float32(cols-1)*gap) / float32(cols)
		if colW < 0 {
			colW = 0
		}
	}
	// 预先按各自占列宽设置单元格排版宽度，供其 MinSize 计算换行行高。
	for _, c := range r.cells {
		c.layoutW = float32(c.span)*colW + float32(c.span-1)*gap
	}
	r.grid.Layout(nil, size)
	if g.style == cyDescGridStyleGrid {
		r.outer.Move(fyne.NewPos(0, 0))
		r.outer.Resize(fyne.NewSize(size.Width, r.grid.totalH))
	}
}

func (r *cyDescGridRenderer) MinSize() fyne.Size {
	if r.grid == nil || len(r.cells) == 0 {
		return fyne.NewSize(0, 0)
	}
	// 自然宽度下按未换行高度估算总高。
	for _, c := range r.cells {
		c.layoutW = 0
	}
	ms := r.grid.MinSize(nil)
	r.grid.place(fyne.NewSize(ms.Width, 0))
	h := r.grid.totalH
	// 恢复为尺寸布局前的未约束状态；随后的 Layout 会重新设置。
	return fyne.NewSize(ms.Width, h)
}

func (r *cyDescGridRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyDescGridRenderer) Destroy() {}

// ---- 单元格 ----

type cyDescCellMetrics struct {
	padV      float32
	padH      float32
	labelSize float32
	valueSize float32
	monoSize  float32
	labelGap  float32
}

// cyDescGridCellMetrics 返回单元格内边距与字号（使用说明 §5.1 Size / 开发文档 §6）。
func cyDescGridCellMetrics(style string, compact bool) cyDescCellMetrics {
	if style == cyDescGridStyleGrid {
		if compact {
			return cyDescCellMetrics{padV: 8, padH: 10, labelSize: 11, valueSize: 13, monoSize: 12, labelGap: 3}
		}
		return cyDescCellMetrics{padV: 12, padH: 14, labelSize: 11.5, valueSize: 13.5, monoSize: 12.5, labelGap: 4}
	}
	if compact {
		return cyDescCellMetrics{padV: 6, padH: 8, labelSize: 11, valueSize: 13, monoSize: 12, labelGap: 2}
	}
	return cyDescCellMetrics{padV: 8, padH: 10, labelSize: 11.5, valueSize: 13.5, monoSize: 12.5, labelGap: 3}
}

type cyDescCell struct {
	widget.BaseWidget

	item      DescItem // Value 已归一（空→「—」）、Tone 已归一
	span      int
	style     string
	compact   bool
	labelTone color.Color

	// layoutW 为网格在排版前分配的可用宽度（0 表示未约束，用于 MinSize 计算）。
	layoutW float32
	// lineCount 为最近一次布局的数值行数（测试与同包查询用）。
	lineCount int
}

func newCyDescCell(item DescItem, span int, style string, compact bool, labelTone color.Color) *cyDescCell {
	c := &cyDescCell{
		item:      item,
		span:      span,
		style:     style,
		compact:   compact,
		labelTone: labelTone,
	}
	c.ExtendBaseWidget(c)
	return c
}

func (c *cyDescCell) CreateRenderer() fyne.WidgetRenderer {
	c.ExtendBaseWidget(c)
	r := &cyDescCellRenderer{
		cell:  c,
		bg:    canvas.NewRectangle(TokenColor(Surface2)),
		label: canvas.NewText(c.item.Label, TokenColor(Text3)),
	}
	r.objects = []fyne.CanvasObject{r.bg, r.label}
	r.Refresh()
	return r
}

type cyDescCellRenderer struct {
	cell       *cyDescCell
	bg         *canvas.Rectangle
	label      *canvas.Text
	valueTexts []*canvas.Text
	lines      []string
	lineH      float32
	objects    []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyDescCellRenderer)(nil)

func (r *cyDescCellRenderer) labelColor() color.Color {
	if r.cell.labelTone != nil {
		return r.cell.labelTone
	}
	return TokenColor(Text3)
}

func (r *cyDescCellRenderer) valueFont(m cyDescCellMetrics) (float32, fyne.TextStyle) {
	if r.cell.item.Mono {
		return m.monoSize, fyne.TextStyle{Monospace: true}
	}
	return m.valueSize, fyne.TextStyle{Bold: true}
}

func (r *cyDescCellRenderer) valueColor() color.Color {
	switch r.cell.item.Tone {
	case "ok":
		return TokenColor(StatusDone)
	case "warn":
		return TokenColor(StatusPriority)
	case "err":
		return TokenColor(StatusBlocked)
	default:
		return TokenColor(Text)
	}
}

func (r *cyDescCellRenderer) Refresh() {
	c := r.cell
	if c.style == cyDescGridStyleBoxed {
		r.bg.FillColor = TokenColor(Surface2)
		r.bg.StrokeColor = TokenColor(Border)
		r.bg.StrokeWidth = 1
		r.bg.CornerRadius = cyDescGridBoxedRadius
	} else {
		r.bg.FillColor = TokenColor(Surface)
		r.bg.StrokeColor = color.Transparent
		r.bg.StrokeWidth = 0
		r.bg.CornerRadius = 0
	}
	r.bg.Refresh()
	r.Layout(c.Size())
	canvas.Refresh(c)
}

func (r *cyDescCellRenderer) ensureValueTexts(n int) {
	for len(r.valueTexts) < n {
		t := canvas.NewText("", TokenColor(Text))
		r.valueTexts = append(r.valueTexts, t)
		r.objects = append(r.objects, t)
	}
}

func (r *cyDescCellRenderer) Layout(size fyne.Size) {
	c := r.cell
	m := cyDescGridCellMetrics(c.style, c.compact)
	w := fyne.Max(size.Width, 0)
	h := fyne.Max(size.Height, 0)

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))

	innerW := fyne.Max(w-2*m.padH, 0)

	labelStyle := fyne.TextStyle{}
	labelLineH := cyDescGridLineHeight(m.labelSize, labelStyle)
	labelH := float32(0)
	if c.item.Label != "" {
		labelH = labelLineH
		r.label.Text = cyDescGridEllipsis(c.item.Label, m.labelSize, labelStyle, innerW)
		r.label.Color = r.labelColor()
		r.label.TextSize = m.labelSize
		r.label.TextStyle = labelStyle
		r.label.Alignment = fyne.TextAlignLeading
		r.label.Move(fyne.NewPos(m.padH, m.padV))
		r.label.Resize(fyne.NewSize(innerW, labelH))
		r.label.Show()
		r.label.Refresh()
	} else {
		r.label.Hide()
		r.label.Move(fyne.NewPos(m.padH, m.padV))
		r.label.Resize(fyne.NewSize(0, 0))
	}

	valueSize, valueStyle := r.valueFont(m)
	valueColor := r.valueColor()
	lineH := cyDescGridLineHeight(valueSize, valueStyle)
	lines := cyDescGridWrapLines(c.item.Value, valueSize, valueStyle, innerW)
	if len(lines) == 0 {
		lines = []string{""}
	}
	r.lines = lines
	r.lineH = lineH
	c.lineCount = len(lines)

	valueY := m.padV + labelH
	if c.item.Label != "" {
		valueY += m.labelGap
	}

	r.ensureValueTexts(len(lines))
	for i, line := range lines {
		t := r.valueTexts[i]
		t.Text = line
		t.Color = valueColor
		t.TextSize = valueSize
		t.TextStyle = valueStyle
		t.Alignment = fyne.TextAlignLeading
		t.Move(fyne.NewPos(m.padH, valueY+float32(i)*lineH))
		t.Resize(fyne.NewSize(innerW, lineH))
		t.Show()
		t.Refresh()
	}
	for i := len(lines); i < len(r.valueTexts); i++ {
		r.valueTexts[i].Hide()
	}
}

func (r *cyDescCellRenderer) MinSize() fyne.Size {
	c := r.cell
	m := cyDescGridCellMetrics(c.style, c.compact)

	labelW := float32(0)
	labelH := float32(0)
	if c.item.Label != "" {
		labelW = fyne.MeasureText(c.item.Label, m.labelSize, fyne.TextStyle{}).Width
		labelH = cyDescGridLineHeight(m.labelSize, fyne.TextStyle{})
	}

	valueSize, valueStyle := r.valueFont(m)
	valueM := fyne.MeasureText(c.item.Value, valueSize, valueStyle)
	contentW := fyne.Max(labelW, valueM.Width)

	lines := 1
	if c.layoutW > 0 {
		innerW := c.layoutW - 2*m.padH
		if innerW > 0 {
			if n := len(cyDescGridWrapLines(c.item.Value, valueSize, valueStyle, innerW)); n > 0 {
				lines = n
			}
		}
	}
	lineH := cyDescGridLineHeight(valueSize, valueStyle)
	height := 2*m.padV + labelH + float32(lines)*lineH
	if c.item.Label != "" {
		height += m.labelGap
	}
	return fyne.NewSize(2*m.padH+contentW, height)
}

func (r *cyDescCellRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyDescCellRenderer) Destroy() {}

// cyDescGridLineHeight 返回单行文本行高：等宽字取 "M"，其余取全角 "国"（与布局计算保持一致）。
func cyDescGridLineHeight(size float32, style fyne.TextStyle) float32 {
	sample := "国"
	if style.Monospace {
		sample = "M"
	}
	return fyne.MeasureText(sample, size, style).Height
}

// cyDescGridWrapLines 按可用宽度逐字符换行（等价 word-break: break-all），保留显式换行。
func cyDescGridWrapLines(text string, size float32, style fyne.TextStyle, maxW float32) []string {
	if text == "" {
		return nil
	}
	paragraphs := strings.Split(text, "\n")
	var out []string
	for _, para := range paragraphs {
		if para == "" {
			out = append(out, "")
			continue
		}
		if maxW <= 0 || fyne.MeasureText(para, size, style).Width <= maxW {
			out = append(out, para)
			continue
		}
		runes := []rune(para)
		start := 0
		for i := 1; i <= len(runes); i++ {
			if fyne.MeasureText(string(runes[start:i]), size, style).Width > maxW && i-1 > start {
				out = append(out, string(runes[start:i-1]))
				start = i - 1
			}
		}
		if start < len(runes) {
			out = append(out, string(runes[start:]))
		}
	}
	return out
}

// cyDescGridEllipsis 单行标签超宽时按字符截断并追加「…」。
func cyDescGridEllipsis(text string, size float32, style fyne.TextStyle, maxW float32) string {
	if maxW <= 0 {
		return ""
	}
	if fyne.MeasureText(text, size, style).Width <= maxW {
		return text
	}
	const ellipsis = "…"
	ellipsisW := fyne.MeasureText(ellipsis, size, style).Width
	runes := []rune(text)
	n := len(runes)
	for n > 0 && fyne.MeasureText(string(runes[:n]), size, style).Width+ellipsisW > maxW {
		n--
	}
	if n <= 0 {
		return ellipsis
	}
	return string(runes[:n]) + ellipsis
}
