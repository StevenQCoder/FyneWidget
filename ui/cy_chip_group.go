package ui

import (
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C21 CyChipGroup 单选筛选胶囊组（规格 §5 C21 / 附录 A C21）。

const (
	cyChipSizeSM          = "sm"
	cyChipSizeMD          = "md"
	cyChipVariantChip     = "chip"
	cyChipVariantOutline  = "outline"
	cyChipDefaultGap      = float32(6)
	cyChipMinGap          = float32(4)
	cyChipMaxGap          = float32(8)
	cyChipMinHeight       = float32(30)
	cyChipMaxHeight       = float32(46)
	cyChipRadius          = float32(7)
	cyChipHeightSM        = float32(36)
	cyChipHeightSMCompact = float32(34)
	cyChipHeightMD        = float32(44)
	cyChipHeightMDCompact = float32(42)
	cyChipFontSM          = float32(12.5)
	cyChipFontMD          = float32(13)
	cyChipPadHSM          = float32(11)
	cyChipPadHMD          = float32(13)
	cyChipOutlineFont     = float32(12.5)
	cyChipOutlineHeight   = float32(36)
	cyChipOutlineCompactH = float32(34)
	cyChipOutlinePadH     = float32(11)
)

// ChipOption 是胶囊组的单个选项（规格 §5 C21 参数表：{Value, Label}）。
type ChipOption struct{ Value, Label string }

// CyChipGroupOptions 是 CyChipGroup 的构造参数（与附录 A / 使用说明 §5.1 同名同类型）。
type CyChipGroupOptions struct {
	Options   []ChipOption
	Value     string
	Size      string
	Height    float32
	Gap       float32
	Variant   string
	Wrap      bool
	OnChanged func(value string)
}

// CyChipGroup 单选筛选胶囊组：水平单行互斥选项，选中项以主色浅底 + 主色文字标识。
// 无 setter：切换值由控制器重建实例（确认结论 CONF-AUTO-02 / C21）。
type CyChipGroup struct {
	widget.BaseWidget

	options   []ChipOption
	value     string
	sizeName  string
	variant   string
	gap       float32
	height    float32 // 0=按 Size / 断点；非 0 为已钳制到 30–46 的显式高度
	wrap      bool
	onChanged func(value string)
	selected  int // -1 表示无选中项

	chips []*cyChip
	rend  *cyChipGroupRenderer
}

// cyChipStyle 是当前生效的胶囊度量。
type cyChipStyle struct {
	height   float32
	fontSize float32
	padH     float32
	radius   float32
}

// cyChip 是单个胶囊子项：整体热区、自绘圆角底 + 居中文本，实现 fyne.Tappable。
type cyChip struct {
	widget.BaseWidget

	option   ChipOption
	index    int
	group    *CyChipGroup
	selected bool
	rend     *cyChipRenderer
}

var _ fyne.Tappable = (*cyChip)(nil)

func cyChipNormalizeSize(size string) string {
	switch size {
	case "", cyChipSizeSM:
		return cyChipSizeSM
	case cyChipSizeMD:
		return cyChipSizeMD
	default:
		log.Printf("[C21] unknown Size %q, fallback to %q", size, cyChipSizeSM)
		return cyChipSizeSM
	}
}

func cyChipNormalizeVariant(variant string) string {
	switch variant {
	case "", cyChipVariantChip:
		return cyChipVariantChip
	case cyChipVariantOutline:
		return cyChipVariantOutline
	default:
		log.Printf("[C21] unknown Variant %q, fallback to %q", variant, cyChipVariantChip)
		return cyChipVariantChip
	}
}

func cyChipNormalizeHeight(h float32) float32 {
	if h == 0 {
		return 0
	}
	if math.IsNaN(float64(h)) {
		log.Printf("[C21] invalid Height %v, fallback to Size default", h)
		return 0
	}
	if h < cyChipMinHeight {
		log.Printf("[C21] Height %v below minimum %v, clamped", h, cyChipMinHeight)
		return cyChipMinHeight
	}
	if h > cyChipMaxHeight {
		log.Printf("[C21] Height %v above maximum %v, clamped", h, cyChipMaxHeight)
		return cyChipMaxHeight
	}
	return h
}

func cyChipNormalizeGap(gap float32) float32 {
	if math.IsNaN(float64(gap)) {
		log.Printf("[C21] invalid Gap %v, fallback to %v", gap, cyChipDefaultGap)
		return cyChipDefaultGap
	}
	if gap == 0 {
		return cyChipDefaultGap
	}
	if gap < cyChipMinGap {
		log.Printf("[C21] Gap %v below minimum %v, clamped", gap, cyChipMinGap)
		return cyChipMinGap
	}
	if gap > cyChipMaxGap {
		log.Printf("[C21] Gap %v above maximum %v, clamped", gap, cyChipMaxGap)
		return cyChipMaxGap
	}
	return gap
}

// chipStyle 按 Size / Variant / 断点 / 显式 Height 解析当前度量。
func (g *CyChipGroup) chipStyle() cyChipStyle {
	compact := cyIsCompact()
	if g.variant == cyChipVariantOutline {
		h := g.height
		if h == 0 {
			h = cyChipOutlineHeight
			if compact {
				h = cyChipOutlineCompactH
			}
		}
		return cyChipStyle{height: h, fontSize: cyChipOutlineFont, padH: cyChipOutlinePadH, radius: cyChipRadius}
	}
	if g.sizeName == cyChipSizeMD {
		h := g.height
		if h == 0 {
			h = cyChipHeightMD
			if compact {
				h = cyChipHeightMDCompact
			}
		}
		return cyChipStyle{height: h, fontSize: cyChipFontMD, padH: cyChipPadHMD, radius: cyChipRadius}
	}
	h := g.height
	if h == 0 {
		h = cyChipHeightSM
		if compact {
			h = cyChipHeightSMCompact
		}
	}
	return cyChipStyle{height: h, fontSize: cyChipFontSM, padH: cyChipPadHSM, radius: cyChipRadius}
}

// NewCyChipGroup 构造单选筛选胶囊组。
func NewCyChipGroup(o CyChipGroupOptions) *CyChipGroup {
	g := &CyChipGroup{
		options:   append([]ChipOption(nil), o.Options...),
		value:     o.Value,
		sizeName:  cyChipNormalizeSize(o.Size),
		variant:   cyChipNormalizeVariant(o.Variant),
		gap:       cyChipNormalizeGap(o.Gap),
		height:    cyChipNormalizeHeight(o.Height),
		wrap:      o.Wrap,
		onChanged: o.OnChanged,
		selected:  -1,
	}
	for i, opt := range g.options {
		if opt.Value == g.value {
			g.selected = i
			break
		}
	}
	if g.selected < 0 {
		log.Printf("[C21] Value %q not found in Options, rendered with no selection", g.value)
	}
	g.chips = make([]*cyChip, 0, len(g.options))
	for i, opt := range g.options {
		chip := &cyChip{option: opt, index: i, group: g}
		chip.ExtendBaseWidget(chip)
		g.chips = append(g.chips, chip)
	}
	g.ExtendBaseWidget(g)
	return g
}

// handleChipTap 处理子项点击：单选互斥，点击已选项不触发回调。
func (g *CyChipGroup) handleChipTap(index int) {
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

// selectedValue 返回当前选中值（测试与包内查询用）。
func (g *CyChipGroup) selectedValue() string {
	if g.selected < 0 || g.selected >= len(g.options) {
		return ""
	}
	return g.options[g.selected].Value
}

// Tapped 在整个胶囊热区内触发一次点击。
func (c *cyChip) Tapped(*fyne.PointEvent) {
	if c.group != nil {
		c.group.handleChipTap(c.index)
	}
}

func (c *cyChip) CreateRenderer() fyne.WidgetRenderer {
	c.ExtendBaseWidget(c)
	r := &cyChipRenderer{
		chip:    c,
		bg:      canvas.NewRectangle(TokenColor(Surface2)),
		text:    canvas.NewText(c.option.Label, TokenColor(Text2)),
		objects: nil,
	}
	r.objects = []fyne.CanvasObject{r.bg, r.text}
	c.rend = r
	r.Refresh()
	return r
}

type cyChipRenderer struct {
	chip    *cyChip
	bg      *canvas.Rectangle
	text    *canvas.Text
	objects []fyne.CanvasObject
	pressed bool
}

func (r *cyChipRenderer) Refresh() {
	c := r.chip
	g := c.group
	st := g.chipStyle()

	bg := TokenColor(Surface2)
	border := TokenColor(Border)
	fg := TokenColor(Text2)
	if g.variant == cyChipVariantOutline {
		bg = TokenColor(Surface)
		border = TokenColor(BorderStrong)
	}
	if c.selected {
		bg = TokenColor(PrimarySoft)
		border = TokenColor(PrimaryBorderSoft)
		fg = TokenColor(Primary)
	}
	if r.pressed {
		// 按下瞬时：底色相对常态加深/变浅一档，抬起后回到选中或未选态。
		if c.selected {
			bg = TokenColor(PrimaryBorderSoft)
		} else if g.variant == cyChipVariantOutline {
			bg = TokenColor(PrimarySoft)
		} else {
			bg = TokenColor(Border)
		}
	}
	r.bg.FillColor = bg
	r.bg.StrokeColor = border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = st.radius
	r.text.Text = c.option.Label
	r.text.Color = fg
	r.text.TextSize = st.fontSize
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.bg.Refresh()
	r.text.Refresh()
}

func (r *cyChipRenderer) MinSize() fyne.Size {
	c := r.chip
	st := c.group.chipStyle()
	m := fyne.MeasureText(c.option.Label, st.fontSize, fyne.TextStyle{Bold: true})
	return fyne.NewSize(m.Width+st.padH*2, st.height)
}

func (r *cyChipRenderer) Layout(size fyne.Size) {
	c := r.chip
	st := c.group.chipStyle()
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	m := fyne.MeasureText(c.option.Label, st.fontSize, fyne.TextStyle{Bold: true})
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

func (r *cyChipRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyChipRenderer) Destroy() {}

func (g *CyChipGroup) CreateRenderer() fyne.WidgetRenderer {
	g.ExtendBaseWidget(g)
	r := &cyChipGroupRenderer{group: g}
	r.objects = make([]fyne.CanvasObject, 0, len(g.chips))
	for _, c := range g.chips {
		r.objects = append(r.objects, c)
	}
	g.rend = r
	r.Refresh()
	return r
}

type cyChipGroupRenderer struct {
	group   *CyChipGroup
	objects []fyne.CanvasObject
}

func (r *cyChipGroupRenderer) Refresh() {
	g := r.group
	for i, c := range g.chips {
		c.selected = i == g.selected
		c.Refresh()
	}
	if sz := g.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *cyChipGroupRenderer) MinSize() fyne.Size {
	g := r.group
	if len(g.chips) == 0 {
		return fyne.Size{}
	}
	var w, h float32
	for i, c := range g.chips {
		m := c.MinSize()
		if i > 0 {
			w += g.gap
		}
		w += m.Width
		if m.Height > h {
			h = m.Height
		}
	}
	return fyne.NewSize(w, h)
}

func (r *cyChipGroupRenderer) Layout(size fyne.Size) {
	g := r.group
	x := float32(0)
	for _, c := range g.chips {
		m := c.MinSize()
		c.Move(fyne.NewPos(x, 0))
		c.Resize(fyne.NewSize(m.Width, m.Height))
		x += m.Width + g.gap
	}
}

func (r *cyChipGroupRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyChipGroupRenderer) Destroy() {}
