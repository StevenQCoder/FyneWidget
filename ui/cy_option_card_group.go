package ui

import (
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C23 CyOptionCardGroup 大选项卡组（规格 §5 C23 / 附录 A C23）。

const (
	cyOptionCardRadius               = float32(9)
	cyOptionCardMinHeight            = float32(66)
	cyOptionCardMinHeightCompact     = float32(54)
	cyOptionCardPadV                 = float32(9)
	cyOptionCardPadH                 = float32(12)
	cyOptionCardPadVCompact          = float32(6)
	cyOptionCardPadHCompact          = float32(8)
	cyOptionCardTitleSize            = float32(14)
	cyOptionCardTitleSizeCompact     = float32(12.5)
	cyOptionCardNoteSize             = float32(11.5)
	cyOptionCardNoteSizeCompact      = float32(10.5)
	cyOptionCardGap                  = float32(9)
	cyOptionCardGapCompact           = float32(6)
	cyOptionCardTitleNoteGap         = float32(3)
	cyOptionCardBadgeFont            = float32(10.5)
	cyOptionCardBadgeHeight          = float32(19)
	cyOptionCardBadgePadH            = float32(7)
	cyOptionCardBadgeRadius          = float32(9.5)
	cyOptionCardBadgeTitleGap        = float32(6)
	cyOptionCardInnerInset           = float32(2)
	cyOptionCardDisabledOpacity      = float32(0.66)
	cyOptionCardDisabledBadgeDefault = "二期迭代"
	cyOptionCardCurrentBadgeLabel    = "当前"
)

// 组件私有色值（均来自规格 §5 C23 状态变化）。
var (
	cyOptionCardDisabledBg      = color.NRGBA{R: 0xf6, G: 0xf7, B: 0xf9, A: 0xff}
	cyOptionCardCurrentBadgeBg  = color.NRGBA{R: 0xdc, G: 0xe9, B: 0xff, A: 0xff}
	cyOptionCardDisabledBadgeBg = color.NRGBA{R: 0xec, G: 0xef, B: 0xf3, A: 0xff}
	cyOptionCardPressedFill     = color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf9, A: 0xff}
)

// OptionCard 是大选项卡组的单个选项（与附录 A C23 冻结字段一致）。
type OptionCard struct {
	Value, Label, Note, CompactNote string
	Disabled                        bool
	DisabledBadge                   string
}

// CyOptionCardGroupOptions 是 CyOptionCardGroup 的构造参数（与附录 A 同名同类型）。
type CyOptionCardGroupOptions struct {
	Items     []OptionCard
	Value     string
	Columns   int
	Compact   bool
	OnChanged func(value string)
}

// CyOptionCardGroup 大选项卡组（卡片式单选）；无 setter，更新由控制器重建实例。
type CyOptionCardGroup struct {
	widget.BaseWidget

	items     []OptionCard
	value     string
	columns   int
	compact   bool
	onChanged func(value string)
	selected  int // -1 表示无可用选中项

	cards []*cyOptionCard
	rend  *cyOptionCardGroupRenderer
}

// cyOptionBoxPalette 是选项卡片/选项按钮共用的圆角底与描边配色（C23/C24 复用）。
type cyOptionBoxPalette struct {
	fill         color.Color
	border       color.Color
	inner        color.Color
	innerVisible bool
	text         color.Color
	opacity      float32
	disabled     bool
}

// cyOptionFade 按整体不透明度缩放颜色 alpha（Fyne 无控件级 opacity，逐色近似）。
func cyOptionFade(c color.Color, opacity float32) color.Color {
	if c == nil {
		return nil
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = uint8(float32(n.A)*opacity + 0.5)
	return n
}

// cyOptionBoxPaletteFor 解析选项卡片（C23）与选项按钮（C24）的选中/未选/按下/禁用配色。
func cyOptionBoxPaletteFor(selected, disabled, pressed bool) cyOptionBoxPalette {
	if disabled {
		return cyOptionBoxPalette{
			fill:     cyOptionFade(cyOptionCardDisabledBg, cyOptionCardDisabledOpacity),
			border:   cyOptionFade(TokenColor(BorderStrong), cyOptionCardDisabledOpacity),
			inner:    cyOptionFade(TokenColor(BorderStrong), cyOptionCardDisabledOpacity),
			text:     cyOptionFade(TokenColor(Text3), cyOptionCardDisabledOpacity),
			opacity:  cyOptionCardDisabledOpacity,
			disabled: true,
		}
	}
	if selected {
		fill := TokenColor(PrimarySoft)
		if pressed {
			fill = TokenColor(PrimaryBorderSoft)
		}
		return cyOptionBoxPalette{
			fill:         fill,
			border:       TokenColor(PrimaryBorder),
			inner:        TokenColor(PrimaryBorderSoft),
			innerVisible: true,
			text:         TokenColor(Primary),
			opacity:      1,
		}
	}
	fill := TokenColor(Surface)
	if pressed {
		fill = cyOptionCardPressedFill
	}
	return cyOptionBoxPalette{
		fill:    fill,
		border:  TokenColor(BorderStrong),
		inner:   TokenColor(BorderStrong),
		text:    TokenColor(Text2),
		opacity: 1,
	}
}

func cyOptionCardNormalizeColumns(columns int) int {
	if columns < 1 {
		log.Printf("[C23] Columns %d out of range 1-4, clamped to 1", columns)
		return 1
	}
	if columns > 4 {
		log.Printf("[C23] Columns %d out of range 1-4, clamped to 4", columns)
		return 4
	}
	return columns
}

// noteText 返回当前样式下应显示的说明文本：Note 为空回退 Label；紧凑样式优先 CompactNote。
func (c OptionCard) noteText(compact bool) string {
	if compact {
		if c.CompactNote != "" {
			return c.CompactNote
		}
		if c.Note != "" {
			return c.Note
		}
		return c.Label
	}
	if c.Note != "" {
		return c.Note
	}
	return c.Label
}

// badgeText 返回当前状态下的徽标文本：禁用取 DisabledBadge（默认「二期迭代」），选中为「当前」。
func (c OptionCard) badgeText(selected bool) string {
	if c.Disabled {
		if c.DisabledBadge != "" {
			return c.DisabledBadge
		}
		return cyOptionCardDisabledBadgeDefault
	}
	if selected {
		return cyOptionCardCurrentBadgeLabel
	}
	return ""
}

type cyOptionCardMetrics struct {
	padV, padH float32
	titleSize  float32
	noteSize   float32
	gap        float32
	minHeight  float32
}

func (g *CyOptionCardGroup) metrics() cyOptionCardMetrics {
	if g.compact {
		return cyOptionCardMetrics{
			padV:      cyOptionCardPadVCompact,
			padH:      cyOptionCardPadHCompact,
			titleSize: cyOptionCardTitleSizeCompact,
			noteSize:  cyOptionCardNoteSizeCompact,
			gap:       cyOptionCardGapCompact,
			minHeight: cyOptionCardMinHeightCompact,
		}
	}
	return cyOptionCardMetrics{
		padV:      cyOptionCardPadV,
		padH:      cyOptionCardPadH,
		titleSize: cyOptionCardTitleSize,
		noteSize:  cyOptionCardNoteSize,
		gap:       cyOptionCardGap,
		minHeight: cyOptionCardMinHeight,
	}
}

// NewCyOptionCardGroup 构造大选项卡组。
func NewCyOptionCardGroup(o CyOptionCardGroupOptions) *CyOptionCardGroup {
	g := &CyOptionCardGroup{
		items:     append([]OptionCard(nil), o.Items...),
		value:     o.Value,
		columns:   cyOptionCardNormalizeColumns(o.Columns),
		compact:   o.Compact,
		onChanged: o.OnChanged,
		selected:  -1,
	}
	for i, it := range g.items {
		if !it.Disabled && it.Value == g.value {
			g.selected = i
			break
		}
	}
	if g.selected < 0 {
		firstEnabled := -1
		for i, it := range g.items {
			if !it.Disabled {
				firstEnabled = i
				break
			}
		}
		if firstEnabled >= 0 {
			log.Printf("[C23] Value %q is not an enabled item, fallback to first enabled %q", g.value, g.items[firstEnabled].Value)
			g.selected = firstEnabled
			g.value = g.items[firstEnabled].Value
		} else {
			log.Printf("[C23] Value %q not found and no enabled item available", g.value)
		}
	}
	g.cards = make([]*cyOptionCard, 0, len(g.items))
	for i, it := range g.items {
		card := &cyOptionCard{card: it, index: i, group: g}
		card.ExtendBaseWidget(card)
		g.cards = append(g.cards, card)
	}
	g.ExtendBaseWidget(g)
	return g
}

func (g *CyOptionCardGroup) handleCardTap(index int) {
	if index < 0 || index >= len(g.items) {
		return
	}
	it := g.items[index]
	if it.Disabled {
		return
	}
	if index == g.selected {
		return
	}
	g.selected = index
	g.value = it.Value
	g.Refresh()
	if g.onChanged != nil {
		g.onChanged(it.Value)
	}
}

// selectedValue 返回当前选中值（包内测试/查询用）。
func (g *CyOptionCardGroup) selectedValue() string {
	if g.selected < 0 || g.selected >= len(g.items) {
		return ""
	}
	return g.items[g.selected].Value
}

// cyOptionWrapText 按像素宽度把文本拆为多行（按 rune 断行，适配中文）。
func cyOptionWrapText(text string, fontSize float32, style fyne.TextStyle, maxWidth float32) []string {
	if text == "" {
		return nil
	}
	if maxWidth <= 0 || fyne.MeasureText(text, fontSize, style).Width <= maxWidth {
		return []string{text}
	}
	runes := []rune(text)
	lines := make([]string, 0, 2)
	start := 0
	for i := 1; i <= len(runes); i++ {
		if fyne.MeasureText(string(runes[start:i]), fontSize, style).Width > maxWidth && i-1 > start {
			lines = append(lines, string(runes[start:i-1]))
			start = i - 1
		}
	}
	if start < len(runes) {
		lines = append(lines, string(runes[start:]))
	}
	if len(lines) == 0 {
		lines = []string{text}
	}
	return lines
}

// cyOptionCard 是单张选项卡：整块启用时为热区，禁用时 Tapped 直接返回。
type cyOptionCard struct {
	widget.BaseWidget

	card     OptionCard
	index    int
	group    *CyOptionCardGroup
	selected bool
	rend     *cyOptionCardRenderer
}

var _ fyne.Tappable = (*cyOptionCard)(nil)

func (c *cyOptionCard) Tapped(*fyne.PointEvent) {
	if c.card.Disabled {
		return
	}
	if c.group != nil {
		c.group.handleCardTap(c.index)
	}
}

func (c *cyOptionCard) CreateRenderer() fyne.WidgetRenderer {
	c.ExtendBaseWidget(c)
	r := &cyOptionCardRenderer{
		card:      c,
		bg:        canvas.NewRectangle(TokenColor(Surface)),
		inner:     canvas.NewRectangle(color.Transparent),
		badgeBg:   canvas.NewRectangle(TokenColor(PrimarySoft)),
		badgeText: canvas.NewText("", TokenColor(Primary)),
	}
	c.rend = r
	r.paint(c.Size())
	return r
}

type cyOptionCardRenderer struct {
	card      *cyOptionCard
	bg        *canvas.Rectangle
	inner     *canvas.Rectangle
	badgeBg   *canvas.Rectangle
	badgeText *canvas.Text

	titleTexts []*canvas.Text
	noteTexts  []*canvas.Text
	objects    []fyne.CanvasObject
	pressed    bool

	// 最近一次绘制/布局后的可观测度量（供同包测试断言）。
	padV, padH     float32
	titleSize      float32
	noteSize       float32
	titleLines     []string
	noteLines      []string
	contentH       float32
	opacity        float32
	badgeLabel     string
	badgeW         float32
	badgeX, badgeY float32
	titleY         float32
	noteY          []float32
}

func (r *cyOptionCardRenderer) styleFor() (titleColor, noteColor, badgeBg, badgeTextColor color.Color) {
	c := r.card
	if c.card.Disabled {
		fadedTitle := cyOptionFade(TokenColor(Text3), cyOptionCardDisabledOpacity)
		fadedNote := cyOptionFade(TokenColor(Text3), cyOptionCardDisabledOpacity)
		return fadedTitle, fadedNote, cyOptionFade(cyOptionCardDisabledBadgeBg, cyOptionCardDisabledOpacity), fadedTitle
	}
	if c.selected {
		return TokenColor(Primary), TokenColor(Text2), cyOptionCardCurrentBadgeBg, TokenColor(Primary)
	}
	return TokenColor(Text), TokenColor(Text2), nil, nil
}

func (r *cyOptionCardRenderer) paint(size fyne.Size) {
	c := r.card
	g := c.group
	m := g.metrics()
	r.padV, r.padH = m.padV, m.padH
	r.titleSize, r.noteSize = m.titleSize, m.noteSize

	pal := cyOptionBoxPaletteFor(c.selected, c.card.Disabled, r.pressed)
	r.opacity = pal.opacity
	titleColor, noteColor, badgeBgColor, badgeTextColor := r.styleFor()

	// 圆角底 + 外描边
	r.bg.FillColor = pal.fill
	r.bg.StrokeColor = pal.border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cyOptionCardRadius
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.bg.Refresh()

	// 选中内描边
	if pal.innerVisible && size.Width > 2*cyOptionCardInnerInset+2 && size.Height > 2*cyOptionCardInnerInset+2 {
		r.inner.Show()
		r.inner.FillColor = color.Transparent
		r.inner.StrokeColor = pal.inner
		r.inner.StrokeWidth = 1
		r.inner.CornerRadius = cyOptionCardRadius - cyOptionCardInnerInset
		r.inner.Move(fyne.NewPos(cyOptionCardInnerInset, cyOptionCardInnerInset))
		r.inner.Resize(fyne.NewSize(size.Width-2*cyOptionCardInnerInset, size.Height-2*cyOptionCardInnerInset))
		r.inner.Refresh()
	} else {
		r.inner.Hide()
	}

	// 徽标（禁用徽标 / 选中「当前」）
	r.badgeLabel = c.card.badgeText(c.selected)
	showBadge := r.badgeLabel != ""
	badgeW := float32(0)
	if showBadge {
		bm := fyne.MeasureText(r.badgeLabel, cyOptionCardBadgeFont, fyne.TextStyle{Bold: true})
		badgeW = bm.Width + cyOptionCardBadgePadH*2
		r.badgeBg.Show()
		r.badgeText.Show()
		r.badgeBg.FillColor = badgeBgColor
		r.badgeBg.StrokeWidth = 0
		r.badgeBg.CornerRadius = cyOptionCardBadgeRadius
		r.badgeText.Text = r.badgeLabel
		r.badgeText.TextSize = cyOptionCardBadgeFont
		r.badgeText.TextStyle = fyne.TextStyle{Bold: true}
		r.badgeText.Color = badgeTextColor
		r.badgeBg.Refresh()
		r.badgeText.Refresh()
	} else {
		r.badgeBg.Hide()
		r.badgeText.Hide()
	}
	r.badgeW = badgeW

	innerW := size.Width - 2*m.padH
	if innerW < 0 {
		innerW = 0
	}
	titleStyle := fyne.TextStyle{Bold: true}
	noteStyle := fyne.TextStyle{}
	titleLineH := fyne.MeasureText("国", m.titleSize, titleStyle).Height
	noteLineH := fyne.MeasureText("国", m.noteSize, noteStyle).Height
	titleMaxW := innerW
	if showBadge {
		titleMaxW = innerW - badgeW - cyOptionCardBadgeTitleGap
		if titleMaxW < 0 {
			titleMaxW = 0
		}
	}
	r.titleLines = cyOptionWrapText(c.card.Label, m.titleSize, titleStyle, titleMaxW)
	r.noteLines = cyOptionWrapText(c.card.noteText(g.compact), m.noteSize, noteStyle, innerW)

	// 徽标置于标题行右上（与首行垂直居中对齐）。
	if showBadge {
		badgeY := m.padV + (titleLineH-cyOptionCardBadgeHeight)/2
		if badgeY < m.padV {
			badgeY = m.padV
		}
		r.badgeY = badgeY
		r.badgeX = size.Width - m.padH - badgeW
		r.badgeBg.Move(fyne.NewPos(r.badgeX, badgeY))
		r.badgeBg.Resize(fyne.NewSize(badgeW, cyOptionCardBadgeHeight))
		bm := fyne.MeasureText(r.badgeLabel, cyOptionCardBadgeFont, fyne.TextStyle{Bold: true})
		r.badgeText.Move(fyne.NewPos(r.badgeX+cyOptionCardBadgePadH, badgeY+(cyOptionCardBadgeHeight-bm.Height)/2))
		r.badgeBg.Refresh()
		r.badgeText.Refresh()
	}

	// 标题行（可换行）+ 说明（单行或按宽换行）。
	r.titleTexts = r.ensureTexts(r.titleTexts, len(r.titleLines))
	y := m.padV
	r.titleY = y
	for i, line := range r.titleLines {
		t := r.titleTexts[i]
		t.Text = line
		t.Color = titleColor
		t.TextSize = m.titleSize
		t.TextStyle = titleStyle
		t.Move(fyne.NewPos(m.padH, y+float32(i)*titleLineH))
		t.Refresh()
	}
	y += float32(len(r.titleLines)) * titleLineH
	if len(r.titleLines) > 0 && len(r.noteLines) > 0 {
		y += cyOptionCardTitleNoteGap
	}
	r.noteY = r.noteY[:0]
	noteStartY := y
	r.noteTexts = r.ensureTexts(r.noteTexts, len(r.noteLines))
	for i, line := range r.noteLines {
		t := r.noteTexts[i]
		t.Text = line
		t.Color = noteColor
		t.TextSize = m.noteSize
		t.TextStyle = noteStyle
		ny := noteStartY + float32(i)*noteLineH
		t.Move(fyne.NewPos(m.padH, ny))
		t.Refresh()
		r.noteY = append(r.noteY, ny)
	}
	y = noteStartY + float32(len(r.noteLines))*noteLineH
	r.contentH = y + m.padV

	// 重建对象列表（背景 -> 内描边 -> 徽标 -> 文本行）。
	objs := make([]fyne.CanvasObject, 0, 4+len(r.titleTexts)+len(r.noteTexts))
	objs = append(objs, r.bg, r.inner, r.badgeBg, r.badgeText)
	for _, t := range r.titleTexts {
		objs = append(objs, t)
	}
	for _, t := range r.noteTexts {
		objs = append(objs, t)
	}
	r.objects = objs
}

func (r *cyOptionCardRenderer) ensureTexts(existing []*canvas.Text, n int) []*canvas.Text {
	for len(existing) < n {
		existing = append(existing, canvas.NewText("", TokenColor(Text)))
	}
	if len(existing) > n {
		existing = existing[:n]
	}
	return existing
}

func (r *cyOptionCardRenderer) Refresh() {
	r.paint(r.card.Size())
}

func (r *cyOptionCardRenderer) MinSize() fyne.Size {
	c := r.card
	g := c.group
	m := g.metrics()
	titleStyle := fyne.TextStyle{Bold: true}
	noteStyle := fyne.TextStyle{}
	titleM := fyne.MeasureText(c.card.Label, m.titleSize, titleStyle)
	noteM := fyne.MeasureText(c.card.noteText(g.compact), m.noteSize, noteStyle)
	badgeW := float32(0)
	if label := c.card.badgeText(c.selected); label != "" {
		badgeW = fyne.MeasureText(label, cyOptionCardBadgeFont, fyne.TextStyle{Bold: true}).Width + cyOptionCardBadgePadH*2 + cyOptionCardBadgeTitleGap
	}
	w := titleM.Width + badgeW
	if noteM.Width > w {
		w = noteM.Width
	}
	w += m.padH * 2
	h := m.padV*2 + fyne.MeasureText("国", m.titleSize, titleStyle).Height +
		cyOptionCardTitleNoteGap + fyne.MeasureText("国", m.noteSize, noteStyle).Height
	if h < m.minHeight {
		h = m.minHeight
	}
	return fyne.NewSize(w, h)
}

func (r *cyOptionCardRenderer) Layout(size fyne.Size) {
	r.paint(size)
}

func (r *cyOptionCardRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyOptionCardRenderer) Destroy() {}

func (g *CyOptionCardGroup) CreateRenderer() fyne.WidgetRenderer {
	g.ExtendBaseWidget(g)
	r := &cyOptionCardGroupRenderer{group: g}
	r.objects = make([]fyne.CanvasObject, 0, len(g.cards))
	for _, c := range g.cards {
		r.objects = append(r.objects, c)
	}
	g.rend = r
	r.Refresh()
	return r
}

type cyOptionCardPlacement struct {
	Index int
	Row   int
	Col   int
	X     float32
	Y     float32
	W     float32
	H     float32
}

type cyOptionCardGroupRenderer struct {
	group      *CyOptionCardGroup
	objects    []fyne.CanvasObject
	placements []cyOptionCardPlacement
	rowHeights []float32
	cardWidth  float32
}

func (r *cyOptionCardGroupRenderer) Refresh() {
	g := r.group
	for i, card := range g.cards {
		card.selected = i == g.selected
		card.Refresh()
	}
	if sz := g.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *cyOptionCardGroupRenderer) MinSize() fyne.Size {
	g := r.group
	if len(g.cards) == 0 {
		return fyne.Size{}
	}
	m := g.metrics()
	maxCardW := float32(0)
	maxCardH := m.minHeight
	for _, card := range g.cards {
		cm := card.MinSize()
		if cm.Width > maxCardW {
			maxCardW = cm.Width
		}
		if cm.Height > maxCardH {
			maxCardH = cm.Height
		}
	}
	cols := g.columns
	rows := (len(g.cards) + cols - 1) / cols
	w := float32(cols)*maxCardW + m.gap*float32(cols-1)
	h := float32(rows)*maxCardH + m.gap*float32(rows-1)
	return fyne.NewSize(w, h)
}

func (r *cyOptionCardGroupRenderer) Layout(size fyne.Size) {
	g := r.group
	if len(g.cards) == 0 {
		r.placements = nil
		r.rowHeights = nil
		r.cardWidth = 0
		return
	}
	m := g.metrics()
	cols := g.columns
	gap := m.gap
	cellW := (size.Width - gap*float32(cols-1)) / float32(cols)
	if cellW < 0 {
		cellW = 0
	}
	r.cardWidth = cellW
	rows := (len(g.cards) + cols - 1) / cols
	rowH := make([]float32, rows)
	for i, card := range g.cards {
		row := i / cols
		h := card.MinSize().Height
		if h < m.minHeight {
			h = m.minHeight
		}
		if h > rowH[row] {
			rowH[row] = h
		}
	}
	r.rowHeights = rowH
	r.placements = r.placements[:0]
	y := float32(0)
	for row := 0; row < rows; row++ {
		h := rowH[row]
		if h < m.minHeight {
			h = m.minHeight
			rowH[row] = h
		}
		for col := 0; col < cols; col++ {
			i := row*cols + col
			if i >= len(g.cards) {
				break
			}
			card := g.cards[i]
			x := float32(col) * (cellW + gap)
			card.Move(fyne.NewPos(x, y))
			card.Resize(fyne.NewSize(cellW, h))
			r.placements = append(r.placements, cyOptionCardPlacement{
				Index: i, Row: row, Col: col, X: x, Y: y, W: cellW, H: h,
			})
		}
		y += h + gap
	}
}

func (r *cyOptionCardGroupRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyOptionCardGroupRenderer) Destroy() {}
