package ui

import (
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C24 CyOptionButtonGroup 选项按钮组（规格 §5 C24 / 附录 A C24）。

const (
	cyOptionBtnDefaultMinHeight = float32(46)
	cyOptionBtnMinMinHeight     = float32(40)
	cyOptionBtnMaxMinHeight     = float32(52)
	cyOptionBtnDefaultGap       = float32(8)
	cyOptionBtnMinGap           = float32(6)
	cyOptionBtnMaxGap           = float32(12)
	cyOptionBtnRadius           = float32(9)
	cyOptionBtnInnerInset       = float32(2)
	cyOptionBtnFont             = float32(14)
	cyOptionBtnGridFont         = float32(13.5)
	cyOptionBtnFontCompact      = float32(12.5)
	cyOptionBtnIconSize         = float32(17)
	cyOptionBtnIconGap          = float32(7)
	cyOptionBtnPadH             = float32(10)
	cyOptionBtnMaxColumns       = 4
)

// OptionItem 是选项按钮组的单个选项（与附录 A C24 冻结字段一致）。
type OptionItem struct{ Value, Label, Icon, ActiveIcon string }

// CyOptionButtonGroupOptions 是 CyOptionButtonGroup 的构造参数（与附录 A 同名同类型）。
type CyOptionButtonGroupOptions struct {
	Options   []OptionItem
	Value     string
	Columns   int
	MinHeight float32
	Gap       float32
	OnChanged func(value string)
}

// CyOptionButtonGroup 选项按钮组：等高按钮单选，可带前置图标并在选中时切换。
// 无 setter：Value/Options/Columns 更新由控制器重建实例。
type CyOptionButtonGroup struct {
	widget.BaseWidget

	options   []OptionItem
	value     string
	columns   int
	minHeight float32
	gap       float32
	onChanged func(value string)
	selected  int // -1 表示无选中项

	buttons []*cyOptionBtn
	rend    *cyOptionButtonGroupRenderer
}

func cyOptionBtnNormalizeColumns(columns int) int {
	if columns < 0 {
		log.Printf("[C24] Columns %d negative, treated as 0 (single row)", columns)
		return 0
	}
	if columns > cyOptionBtnMaxColumns {
		log.Printf("[C24] Columns %d above maximum %d, clamped", columns, cyOptionBtnMaxColumns)
		return cyOptionBtnMaxColumns
	}
	return columns
}

func cyOptionBtnNormalizeMinHeight(h float32) float32 {
	if h == 0 {
		return cyOptionBtnDefaultMinHeight
	}
	if math.IsNaN(float64(h)) {
		log.Printf("[C24] invalid MinHeight %v, fallback to %v", h, cyOptionBtnDefaultMinHeight)
		return cyOptionBtnDefaultMinHeight
	}
	if h < cyOptionBtnMinMinHeight {
		log.Printf("[C24] MinHeight %v below minimum %v, clamped", h, cyOptionBtnMinMinHeight)
		return cyOptionBtnMinMinHeight
	}
	if h > cyOptionBtnMaxMinHeight {
		log.Printf("[C24] MinHeight %v above maximum %v, clamped", h, cyOptionBtnMaxMinHeight)
		return cyOptionBtnMaxMinHeight
	}
	return h
}

func cyOptionBtnNormalizeGap(gap float32) float32 {
	if gap == 0 {
		return cyOptionBtnDefaultGap
	}
	if math.IsNaN(float64(gap)) {
		log.Printf("[C24] invalid Gap %v, fallback to %v", gap, cyOptionBtnDefaultGap)
		return cyOptionBtnDefaultGap
	}
	if gap < cyOptionBtnMinGap {
		log.Printf("[C24] Gap %v below minimum %v, clamped", gap, cyOptionBtnMinGap)
		return cyOptionBtnMinGap
	}
	if gap > cyOptionBtnMaxGap {
		log.Printf("[C24] Gap %v above maximum %v, clamped", gap, cyOptionBtnMaxGap)
		return cyOptionBtnMaxGap
	}
	return gap
}

func cyOptionBtnNormalizeIcon(name, field string) string {
	if name == "" {
		return ""
	}
	if !cyIsIconName(name) {
		log.Printf("[C24] unknown %s %q, rendered as empty", field, name)
		return ""
	}
	return name
}

// fontSize 返回当前布局与断点下的按钮字号：紧凑 12.5 优先；网格 13.5；单行 14。
func (g *CyOptionButtonGroup) fontSize() float32 {
	if cyIsCompact() {
		return cyOptionBtnFontCompact
	}
	if g.columns > 0 {
		return cyOptionBtnGridFont
	}
	return cyOptionBtnFont
}

// NewCyOptionButtonGroup 构造选项按钮组。
func NewCyOptionButtonGroup(o CyOptionButtonGroupOptions) *CyOptionButtonGroup {
	g := &CyOptionButtonGroup{
		options:   make([]OptionItem, len(o.Options)),
		value:     o.Value,
		columns:   cyOptionBtnNormalizeColumns(o.Columns),
		minHeight: cyOptionBtnNormalizeMinHeight(o.MinHeight),
		gap:       cyOptionBtnNormalizeGap(o.Gap),
		onChanged: o.OnChanged,
		selected:  -1,
	}
	copy(g.options, o.Options)
	for i := range g.options {
		g.options[i].Icon = cyOptionBtnNormalizeIcon(g.options[i].Icon, "Icon")
		g.options[i].ActiveIcon = cyOptionBtnNormalizeIcon(g.options[i].ActiveIcon, "ActiveIcon")
	}
	for i, it := range g.options {
		if it.Value == g.value {
			g.selected = i
			break
		}
	}
	if g.selected < 0 {
		log.Printf("[C24] Value %q not found in Options, rendered with no selection", g.value)
	}
	g.buttons = make([]*cyOptionBtn, 0, len(g.options))
	for i, it := range g.options {
		btn := &cyOptionBtn{item: it, index: i, group: g}
		btn.ExtendBaseWidget(btn)
		g.buttons = append(g.buttons, btn)
	}
	g.ExtendBaseWidget(g)
	return g
}

func (g *CyOptionButtonGroup) handleTap(index int) {
	if index < 0 || index >= len(g.options) {
		return
	}
	if index == g.selected {
		return
	}
	g.selected = index
	g.value = g.options[index].Value
	g.Refresh()
	if g.onChanged != nil {
		g.onChanged(g.options[index].Value)
	}
}

// selectedValue 返回当前选中值（包内测试/查询用）。
func (g *CyOptionButtonGroup) selectedValue() string {
	if g.selected < 0 || g.selected >= len(g.options) {
		return ""
	}
	return g.options[g.selected].Value
}

// cyOptionBtn 是单个选项按钮：整块为热区，自绘圆角底/描边 + 居中图标与文字。
type cyOptionBtn struct {
	widget.BaseWidget

	item     OptionItem
	index    int
	group    *CyOptionButtonGroup
	selected bool
	rend     *cyOptionBtnRenderer
}

var _ fyne.Tappable = (*cyOptionBtn)(nil)

func (b *cyOptionBtn) Tapped(*fyne.PointEvent) {
	if b.group != nil {
		b.group.handleTap(b.index)
	}
}

func (b *cyOptionBtn) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyOptionBtnRenderer{
		btn:   b,
		bg:    canvas.NewRectangle(TokenColor(Surface)),
		inner: canvas.NewRectangle(color.Transparent),
		text:  canvas.NewText(b.item.Label, TokenColor(Text2)),
	}
	if b.item.Icon != "" || b.item.ActiveIcon != "" {
		initial := b.item.Icon
		if initial == "" {
			initial = b.item.ActiveIcon
		}
		r.icon = NewCyIcon(initial, cyOptionBtnIconSize, TokenColor(Text2))
	}
	r.rebuildObjects()
	b.rend = r
	r.paint(b.Size())
	return r
}

type cyOptionBtnRenderer struct {
	btn     *cyOptionBtn
	bg      *canvas.Rectangle
	inner   *canvas.Rectangle
	icon    *CyIcon
	text    *canvas.Text
	objects []fyne.CanvasObject
	pressed bool

	iconName  string
	iconShown bool
	fontSize  float32
}

func (r *cyOptionBtnRenderer) rebuildObjects() {
	objs := make([]fyne.CanvasObject, 0, 4)
	objs = append(objs, r.bg, r.inner)
	if r.icon != nil {
		objs = append(objs, r.icon)
	}
	objs = append(objs, r.text)
	r.objects = objs
}

func (r *cyOptionBtnRenderer) currentIconName() string {
	b := r.btn
	if b.selected {
		return b.item.ActiveIcon
	}
	return b.item.Icon
}

func (r *cyOptionBtnRenderer) paint(size fyne.Size) {
	b := r.btn
	g := b.group
	pal := cyOptionBoxPaletteFor(b.selected, false, r.pressed)

	r.bg.FillColor = pal.fill
	r.bg.StrokeColor = pal.border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cyOptionBtnRadius
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.bg.Refresh()

	if pal.innerVisible && size.Width > 2*cyOptionBtnInnerInset+2 && size.Height > 2*cyOptionBtnInnerInset+2 {
		r.inner.Show()
		r.inner.FillColor = color.Transparent
		r.inner.StrokeColor = pal.inner
		r.inner.StrokeWidth = 1
		r.inner.CornerRadius = cyOptionBtnRadius - cyOptionBtnInnerInset
		r.inner.Move(fyne.NewPos(cyOptionBtnInnerInset, cyOptionBtnInnerInset))
		r.inner.Resize(fyne.NewSize(size.Width-2*cyOptionBtnInnerInset, size.Height-2*cyOptionBtnInnerInset))
		r.inner.Refresh()
	} else {
		r.inner.Hide()
	}

	r.fontSize = g.fontSize()
	r.text.Text = b.item.Label
	r.text.Color = pal.text
	r.text.TextSize = r.fontSize
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.Refresh()

	r.iconName = r.currentIconName()
	r.iconShown = r.icon != nil && r.iconName != ""
	if r.icon != nil {
		if r.iconShown {
			r.icon.Show()
			r.icon.SetName(r.iconName)
			r.icon.SetColor(pal.text)
			r.icon.SetSize(cyOptionBtnIconSize)
		} else {
			r.icon.Hide()
		}
	}

	// 内容整体居中：图标 17 + 间距 7 + 文字。
	textM := fyne.MeasureText(b.item.Label, r.fontSize, fyne.TextStyle{Bold: true})
	contentW := textM.Width
	if r.iconShown {
		contentW += cyOptionBtnIconSize + cyOptionBtnIconGap
	}
	startX := (size.Width - contentW) / 2
	if r.iconShown {
		r.icon.Resize(fyne.NewSize(cyOptionBtnIconSize, cyOptionBtnIconSize))
		r.icon.Move(fyne.NewPos(startX, (size.Height-cyOptionBtnIconSize)/2))
		startX += cyOptionBtnIconSize + cyOptionBtnIconGap
	}
	r.text.Move(fyne.NewPos(startX, (size.Height-textM.Height)/2))
}

func (r *cyOptionBtnRenderer) Refresh() {
	r.paint(r.btn.Size())
}

func (r *cyOptionBtnRenderer) MinSize() fyne.Size {
	b := r.btn
	g := b.group
	font := g.fontSize()
	m := fyne.MeasureText(b.item.Label, font, fyne.TextStyle{Bold: true})
	w := m.Width + cyOptionBtnPadH*2
	iconName := r.currentIconName()
	if iconName != "" {
		w += cyOptionBtnIconSize + cyOptionBtnIconGap
	}
	return fyne.NewSize(w, g.minHeight)
}

func (r *cyOptionBtnRenderer) Layout(size fyne.Size) {
	r.paint(size)
}

func (r *cyOptionBtnRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyOptionBtnRenderer) Destroy() {}

func (g *CyOptionButtonGroup) CreateRenderer() fyne.WidgetRenderer {
	g.ExtendBaseWidget(g)
	r := &cyOptionButtonGroupRenderer{group: g}
	r.objects = make([]fyne.CanvasObject, 0, len(g.buttons))
	for _, b := range g.buttons {
		r.objects = append(r.objects, b)
	}
	g.rend = r
	r.Refresh()
	return r
}

type cyOptionBtnPlacement struct {
	Index int
	Row   int
	Col   int
	X     float32
	Y     float32
	W     float32
	H     float32
}

type cyOptionButtonGroupRenderer struct {
	group      *CyOptionButtonGroup
	objects    []fyne.CanvasObject
	placements []cyOptionBtnPlacement
	cellWidth  float32
}

func (r *cyOptionButtonGroupRenderer) Refresh() {
	g := r.group
	for i, b := range g.buttons {
		b.selected = i == g.selected
		b.Refresh()
	}
	if sz := g.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *cyOptionButtonGroupRenderer) MinSize() fyne.Size {
	g := r.group
	n := len(g.buttons)
	if n == 0 {
		return fyne.Size{}
	}
	if g.columns == 0 {
		var w float32
		for i, b := range g.buttons {
			if i > 0 {
				w += g.gap
			}
			w += b.MinSize().Width
		}
		return fyne.NewSize(w, g.minHeight)
	}
	cols := g.columns
	colW := make([]float32, cols)
	for i, b := range g.buttons {
		w := b.MinSize().Width
		col := i % cols
		if w > colW[col] {
			colW[col] = w
		}
	}
	var w float32
	for i, cw := range colW {
		if i > 0 {
			w += g.gap
		}
		w += cw
	}
	rows := (n + cols - 1) / cols
	h := float32(rows)*g.minHeight + g.gap*float32(rows-1)
	return fyne.NewSize(w, h)
}

func (r *cyOptionButtonGroupRenderer) Layout(size fyne.Size) {
	g := r.group
	n := len(g.buttons)
	if n == 0 {
		r.placements = nil
		r.cellWidth = 0
		return
	}
	r.placements = r.placements[:0]
	if g.columns == 0 {
		cellW := (size.Width - g.gap*float32(n-1)) / float32(n)
		if cellW < 0 {
			cellW = 0
		}
		r.cellWidth = cellW
		for i, b := range g.buttons {
			x := float32(i) * (cellW + g.gap)
			b.Move(fyne.NewPos(x, 0))
			b.Resize(fyne.NewSize(cellW, g.minHeight))
			r.placements = append(r.placements, cyOptionBtnPlacement{
				Index: i, Row: 0, Col: i, X: x, Y: 0, W: cellW, H: g.minHeight,
			})
		}
		return
	}
	cols := g.columns
	cellW := (size.Width - g.gap*float32(cols-1)) / float32(cols)
	if cellW < 0 {
		cellW = 0
	}
	r.cellWidth = cellW
	for i, b := range g.buttons {
		row := i / cols
		col := i % cols
		x := float32(col) * (cellW + g.gap)
		y := float32(row) * (g.minHeight + g.gap)
		b.Move(fyne.NewPos(x, y))
		b.Resize(fyne.NewSize(cellW, g.minHeight))
		r.placements = append(r.placements, cyOptionBtnPlacement{
			Index: i, Row: row, Col: col, X: x, Y: y, W: cellW, H: g.minHeight,
		})
	}
}

func (r *cyOptionButtonGroupRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyOptionButtonGroupRenderer) Destroy() {}
