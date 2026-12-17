package ui

import (
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C22 CySegmentedTabs 分段标签页（规格 §5 C22 / 附录 A C22）。

const (
	cySegTabsDefaultMinHeight = float32(40)
	cySegTabsMinMinHeight     = float32(36)
	cySegTabsMaxMinHeight     = float32(44)
	cySegTabsPadding          = float32(4)
	cySegTabsGap              = float32(6)
	cySegTabsRadius           = float32(9)
	cySegTabsTabRadius        = float32(7)
	cySegTabsFont             = float32(13.5)
	cySegTabsFontCompact      = float32(12.5)
	cySegTabsPadH             = float32(18)
	cySegTabsPadHCompact      = float32(12)
)

// TabItem 是分段标签页的单个标签（规格 §5 C22 参数表：{Value, Label}）。
type TabItem struct{ Value, Label string }

// CySegmentedTabsOptions 是 CySegmentedTabs 的构造参数（与附录 A 同名同类型）。
type CySegmentedTabsOptions struct {
	Items     []TabItem
	Value     string
	MinHeight float32
	OnChanged func(value string)
}

// CySegmentedTabs 分段标签页控件：灰底容器 + 内嵌主色胶囊选中态。
type CySegmentedTabs struct {
	widget.BaseWidget

	items     []TabItem
	value     string
	minHeight float32
	onChanged func(value string)
	selected  int // -1 表示无激活项（Items 为空）

	tabs []*cySegTab
	rend *cySegmentedTabsRenderer
}

// cySegTab 是单个标签胶囊：透明底/主色底 + 文字，整体为热区，实现 fyne.Tappable。
type cySegTab struct {
	widget.BaseWidget

	item     TabItem
	index    int
	group    *CySegmentedTabs
	selected bool
	rend     *cySegTabRenderer
}

var _ fyne.Tappable = (*cySegTab)(nil)

func cySegTabsNormalizeMinHeight(h float32) float32 {
	if h == 0 {
		return cySegTabsDefaultMinHeight
	}
	if math.IsNaN(float64(h)) {
		log.Printf("[C22] invalid MinHeight %v, fallback to %v", h, cySegTabsDefaultMinHeight)
		return cySegTabsDefaultMinHeight
	}
	if h < cySegTabsMinMinHeight {
		log.Printf("[C22] MinHeight %v below minimum %v, clamped", h, cySegTabsMinMinHeight)
		return cySegTabsMinMinHeight
	}
	if h > cySegTabsMaxMinHeight {
		log.Printf("[C22] MinHeight %v above maximum %v, clamped", h, cySegTabsMaxMinHeight)
		return cySegTabsMaxMinHeight
	}
	return h
}

// tabFont 返回当前断点下的标签字号。
func (t *CySegmentedTabs) tabFont() float32 {
	if cyIsCompact() {
		return cySegTabsFontCompact
	}
	return cySegTabsFont
}

// tabPadH 返回当前断点下的标签水平内边距。
func (t *CySegmentedTabs) tabPadH() float32 {
	if cyIsCompact() {
		return cySegTabsPadHCompact
	}
	return cySegTabsPadH
}

// NewCySegmentedTabs 构造分段标签页；Value 不在 Items 中时按首项渲染并记调试日志。
func NewCySegmentedTabs(o CySegmentedTabsOptions) *CySegmentedTabs {
	t := &CySegmentedTabs{
		items:     append([]TabItem(nil), o.Items...),
		value:     o.Value,
		minHeight: cySegTabsNormalizeMinHeight(o.MinHeight),
		onChanged: o.OnChanged,
		selected:  -1,
	}
	for i, it := range t.items {
		if it.Value == t.value {
			t.selected = i
			break
		}
	}
	if t.selected < 0 {
		if len(t.items) > 0 {
			log.Printf("[C22] Value %q not found in Items, fallback to first item %q", t.value, t.items[0].Value)
			t.selected = 0
			t.value = t.items[0].Value
		} else {
			log.Printf("[C22] Items is empty, rendered as empty container")
		}
	}
	t.tabs = make([]*cySegTab, 0, len(t.items))
	for i, it := range t.items {
		tab := &cySegTab{item: it, index: i, group: t}
		tab.ExtendBaseWidget(tab)
		t.tabs = append(t.tabs, tab)
	}
	t.ExtendBaseWidget(t)
	return t
}

// SetValue 设置激活项并重绘；不触发 OnChanged。未知值记录调试日志并忽略。
func (t *CySegmentedTabs) SetValue(value string) {
	idx := -1
	for i, it := range t.items {
		if it.Value == value {
			idx = i
			break
		}
	}
	if idx < 0 {
		log.Printf("[C22] SetValue unknown value %q ignored", value)
		return
	}
	if idx == t.selected {
		return
	}
	t.selected = idx
	t.value = t.items[idx].Value
	t.Refresh()
}

// selectedValue 返回当前激活值（包内测试/查询用）。
func (t *CySegmentedTabs) selectedValue() string {
	if t.selected < 0 || t.selected >= len(t.items) {
		return ""
	}
	return t.items[t.selected].Value
}

func (t *CySegmentedTabs) handleTabTap(index int) {
	if index < 0 || index >= len(t.items) {
		return
	}
	if index == t.selected {
		return
	}
	t.selected = index
	t.value = t.items[index].Value
	t.Refresh()
	if t.onChanged != nil {
		t.onChanged(t.items[index].Value)
	}
}

// Tapped 在标签热区内完成一次点击。
func (tab *cySegTab) Tapped(*fyne.PointEvent) {
	if tab.group != nil {
		tab.group.handleTabTap(tab.index)
	}
}

func (tab *cySegTab) CreateRenderer() fyne.WidgetRenderer {
	tab.ExtendBaseWidget(tab)
	r := &cySegTabRenderer{
		tab:     tab,
		bg:      canvas.NewRectangle(TokenColor(Surface2)),
		text:    canvas.NewText(tab.item.Label, TokenColor(Text2)),
		objects: nil,
	}
	r.objects = []fyne.CanvasObject{r.bg, r.text}
	tab.rend = r
	r.Refresh()
	return r
}

type cySegTabRenderer struct {
	tab     *cySegTab
	bg      *canvas.Rectangle
	text    *canvas.Text
	objects []fyne.CanvasObject
	pressed bool
}

func (r *cySegTabRenderer) Refresh() {
	tab := r.tab
	g := tab.group
	var bg, border color.Color = color.Transparent, color.Transparent
	fg := TokenColor(Text2)
	if tab.selected {
		bg = TokenColor(Primary)
		border = TokenColor(Primary)
		fg = TokenColor(Surface) // 选中态白字（规格 §5 C22）
	}
	if r.pressed {
		if tab.selected {
			bg = TokenColor(PrimaryDark)
			border = TokenColor(PrimaryDark)
		} else {
			bg = TokenColor(Border)
		}
	}
	r.bg.FillColor = bg
	r.bg.StrokeColor = border
	r.bg.StrokeWidth = 0
	r.bg.CornerRadius = cySegTabsTabRadius
	r.text.Text = tab.item.Label
	r.text.Color = fg
	r.text.TextSize = g.tabFont()
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.bg.Refresh()
	r.text.Refresh()
}

func (r *cySegTabRenderer) MinSize() fyne.Size {
	tab := r.tab
	g := tab.group
	font := g.tabFont()
	m := fyne.MeasureText(tab.item.Label, font, fyne.TextStyle{Bold: true})
	return fyne.NewSize(m.Width+g.tabPadH()*2, g.minHeight)
}

func (r *cySegTabRenderer) Layout(size fyne.Size) {
	tab := r.tab
	g := tab.group
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	m := fyne.MeasureText(tab.item.Label, g.tabFont(), fyne.TextStyle{Bold: true})
	x := (size.Width - m.Width) / 2
	if x < 0 {
		x = 0
	}
	y := (size.Height - m.Height) / 2
	if y < 0 {
		y = 0
	}
	r.text.Move(fyne.NewPos(x, y))
}

func (r *cySegTabRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cySegTabRenderer) Destroy() {}

func (t *CySegmentedTabs) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := &cySegmentedTabsRenderer{
		group: t,
		bg:    canvas.NewRectangle(TokenColor(Surface2)),
	}
	r.objects = make([]fyne.CanvasObject, 0, len(t.tabs)+1)
	r.objects = append(r.objects, r.bg)
	for _, tab := range t.tabs {
		r.objects = append(r.objects, tab)
	}
	t.rend = r
	r.Refresh()
	return r
}

type cySegmentedTabsRenderer struct {
	group   *CySegmentedTabs
	bg      *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *cySegmentedTabsRenderer) Refresh() {
	g := r.group
	r.bg.FillColor = TokenColor(Surface2)
	r.bg.StrokeColor = TokenColor(Border)
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cySegTabsRadius
	r.bg.Refresh()
	for i, tab := range g.tabs {
		tab.selected = i == g.selected
		tab.Refresh()
	}
	if sz := g.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *cySegmentedTabsRenderer) MinSize() fyne.Size {
	g := r.group
	h := g.minHeight + cySegTabsPadding*2
	if len(g.tabs) == 0 {
		return fyne.NewSize(cySegTabsPadding*2, h)
	}
	var w float32
	for i, tab := range g.tabs {
		if i > 0 {
			w += cySegTabsGap
		}
		w += tab.MinSize().Width
	}
	return fyne.NewSize(w+cySegTabsPadding*2, h)
}

func (r *cySegmentedTabsRenderer) Layout(size fyne.Size) {
	g := r.group
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	x := cySegTabsPadding
	y := cySegTabsPadding
	for _, tab := range g.tabs {
		m := tab.MinSize()
		tab.Move(fyne.NewPos(x, y))
		tab.Resize(fyne.NewSize(m.Width, g.minHeight))
		x += m.Width + cySegTabsGap
	}
}

func (r *cySegmentedTabsRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cySegmentedTabsRenderer) Destroy() {}
